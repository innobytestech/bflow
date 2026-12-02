package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"innobytes.tech/bflow/internal/check"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/guard"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/store"
	"innobytes.tech/bflow/internal/vcs"
)

// DefaultWorktreeDir es dónde va el worktree de una tarea, relativo al árbol principal.
const DefaultWorktreeDir = "../{repo}-{id_lower}"

// here es el árbol desde donde se corrió bflow, aunque UseTask haya apuntado
// el engine al worktree de la tarea.
func (e *Engine) here() string {
	if e.Here != "" {
		return e.Here
	}
	return e.Cfg.Root
}

// stateRoot es la raíz donde vive .bflow/ (el árbol principal).
func (e *Engine) stateRoot() string {
	if e.Store != nil && e.Store.Root != "" {
		return e.Store.Root
	}
	return e.Cfg.Root
}

// WorktreeDir es la carpeta del worktree de la tarea s.
func (e *Engine) WorktreeDir(s flow.State) string {
	tpl := e.Cfg.VCS.WorktreeDir
	if tpl == "" {
		tpl = DefaultWorktreeDir
	}
	root := e.stateRoot()
	dir := strings.NewReplacer("{repo}", filepath.Base(root), "{id}", s.ID, "{id_lower}", strings.ToLower(s.ID), "{slug}", s.Slug).Replace(tpl)
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, filepath.FromSlash(dir))
	}
	return filepath.Clean(dir)
}

// UseTask apunta el engine al worktree de la tarea id, si tiene uno: git, el
// check y las rutas del repo (spec, pruebas) pasan a esa carpeta; .bflow/ se
// queda en el árbol principal. Sin worktree, o si ya se está ahí, no cambia nada.
func (e *Engine) UseTask(id string) {
	if e.Store == nil || id == "" {
		return
	}
	rec, err := e.Store.Load(id)
	if err != nil {
		return
	}
	e.useWorktree(rec.Worktree)
}

func (e *Engine) useWorktree(dir string) {
	if dir == "" || sameDir(dir, e.Cfg.Root) {
		return
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return
	}
	if e.Here == "" {
		e.Here = e.Cfg.Root
	}
	cfg := *e.Cfg
	cfg.Root = dir
	if cfg.StateRoot == "" {
		cfg.StateRoot = e.stateRoot()
	}
	e.Cfg = &cfg
	if e.Rebind != nil {
		e.Rebind(dir)
	}
}

// sameDir compara carpetas por identidad en disco si existen: en Windows la misma
// puede llegar con su nombre corto 8.3 o el largo, y el texto no coincide.
func sameDir(a, b string) bool {
	if sa, err := os.Stat(a); err == nil {
		if sb, err := os.Stat(b); err == nil {
			return os.SameFile(sa, sb)
		}
	}
	n := func(p string) string {
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		return strings.ToLower(filepath.Clean(p))
	}
	return n(a) == n(b)
}

// createWorktree saca la rama de la tarea en su propio worktree, le lleva la
// spec (que el spec-author escribió en el árbol principal) y la commitea ahí.
func (e *Engine) createWorktree(ctx context.Context, rec *store.Record, wt vcs.Worktrees, name, base string) ([]string, error) {
	mainRoot := e.Cfg.Root
	want := e.WorktreeDir(rec.Flow)
	_, statErr := os.Stat(want)
	how, dir, err := wt.EnsureWorktree(ctx, want, name, base)
	if err != nil {
		return nil, fmt.Errorf("git: %w", err)
	}
	rec.Worktree = dir
	var warns []string
	moved, err := e.carrySpec(ctx, wt, rec.Flow, mainRoot, dir)
	if err != nil {
		warns = append(warns, "no se pudo llevar la spec al worktree ("+err.Error()+"); cópiala a mano")
	}
	// Recién creado (la carpeta no existía): le falta lo que git no trae.
	fresh := os.IsNotExist(statErr) && sameDir(dir, want)
	warns = append(warns, e.prepareWorktree(ctx, wt, mainRoot, dir, fresh)...)
	e.useWorktree(dir)
	if head, err := e.Git.HeadSHA(ctx); err == nil {
		rec.StartSHA = head
	}
	if how != "created" {
		if mb, err := e.Git.MergeBase(ctx, base); err == nil && mb != "" {
			rec.StartSHA = mb
		}
	}
	warns = append(warns, fmt.Sprintf("rama %s (%s) en el worktree %s", name, how, dir))
	if len(moved) > 0 {
		warns = append(warns, "spec llevada al worktree: "+strings.Join(moved, " "))
	}
	return append(warns, e.commitSpec(ctx, rec.Flow, "spec")...), nil
}

// carrySpec copia al worktree los archivos de la spec que existen en el árbol
// principal y no en el worktree, y los borra del principal si no están
// versionados ahí (así no se quedan sueltos en dev).
func (e *Engine) carrySpec(ctx context.Context, wt vcs.Worktrees, s flow.State, from, to string) ([]string, error) {
	var moved []string
	for _, rel := range e.specFiles(s) {
		src := filepath.Join(from, filepath.FromSlash(rel))
		dst := filepath.Join(to, filepath.FromSlash(rel))
		b, err := os.ReadFile(src)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return moved, err
		}
		if _, err := os.Stat(dst); err == nil {
			continue // el worktree ya la trae (rama retomada): manda la suya
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return moved, err
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return moved, err
		}
		if !wt.Tracked(ctx, rel) {
			_ = os.Remove(src)
			_ = os.Remove(filepath.Dir(src)) // la carpeta de la spec, si quedó vacía
		}
		moved = append(moved, rel)
	}
	return moved, nil
}

// dropWorktree quita el worktree de una tarea terminada si no tiene cambios y
// borra la carpeta que git deje. Nunca falla: todo problema vuelve como aviso.
func (e *Engine) dropWorktree(ctx context.Context, rec store.Record) []string {
	wt, ok := e.Git.(vcs.Worktrees)
	if !ok || rec.Worktree == "" {
		return nil
	}
	if _, err := os.Stat(rec.Worktree); err != nil {
		return nil
	}
	if sameDir(rec.Worktree, e.here()) {
		return []string{"el worktree " + rec.Worktree + " sigue: bflow corre dentro de él; quítalo con git worktree remove"}
	}
	warns := e.rescueArtifacts(rec)
	dirty, err := wt.WorktreeDirty(ctx, rec.Worktree)
	if err != nil {
		return append(warns, "el worktree "+rec.Worktree+" no se borró: no se pudo saber si tiene cambios ("+err.Error()+")")
	}
	if len(dirty) > 0 {
		shown := dirty[:min(len(dirty), 5)]
		list := strings.Join(shown, ", ")
		if len(dirty) > len(shown) {
			list += fmt.Sprintf(" y %d más", len(dirty)-len(shown))
		}
		return append(warns, "el worktree "+rec.Worktree+" tiene cambios sin commitear ("+list+"); no se borró")
	}
	if err := wt.RemoveWorktree(ctx, rec.Worktree); err != nil {
		return append(warns, "el worktree "+rec.Worktree+" no se quitó ("+err.Error()+"); revísalo y quítalo con git worktree remove")
	}
	if _, err := os.Stat(rec.Worktree); err == nil && e.safeToRemove(rec.Worktree) {
		if err := os.RemoveAll(rec.Worktree); err != nil {
			return append(warns, "git quitó el worktree pero la carpeta "+rec.Worktree+" quedó ("+err.Error()+"); bórrala a mano")
		}
	}
	if _, err := os.Stat(rec.Worktree); err == nil {
		return append(warns, "git quitó el worktree pero la carpeta "+rec.Worktree+" quedó; bórrala a mano")
	}
	return append(warns, "worktree quitado: "+rec.Worktree)
}

// rescueArtifacts mueve al .bflow principal los artefactos de agente que el
// agente dejó en el .bflow del worktree, y devuelve un aviso por cada uno.
// Gana el más nuevo por fecha de modificación; con empate manda el principal.
// La copia del worktree se borra siempre.
func (e *Engine) rescueArtifacts(rec store.Record) []string {
	if rec.Worktree == "" || e.Store == nil {
		return nil
	}
	id := rec.Flow.ID
	mainDir, err := e.Store.Path(id, "")
	if err != nil {
		return nil
	}
	wtDir := filepath.Join(rec.Worktree, ".bflow", "tasks", id)
	if sameDir(wtDir, mainDir) {
		return nil
	}
	var warns []string
	_ = filepath.WalkDir(wtDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		r, err := filepath.Rel(wtDir, p)
		if err != nil {
			return nil
		}
		rel := filepath.ToSlash(r)
		if !flow.IsAgentArtifact(rel) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		dst, err := e.Store.Path(id, rel)
		if err != nil {
			return nil
		}
		if mi, err := os.Stat(dst); err == nil && !info.ModTime().After(mi.ModTime()) {
			_ = os.Remove(p)
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		if err := e.Store.WriteFile(id, rel, b); err != nil {
			warns = append(warns, "no se pudo mover "+rel+" al .bflow principal: "+err.Error())
			return nil
		}
		_ = os.Chtimes(dst, info.ModTime(), info.ModTime())
		_ = os.Remove(p)
		warns = append(warns, "movido al .bflow principal: "+rel+" (el agente lo escribió en el worktree)")
		return nil
	})
	return warns
}

// safeToRemove dice si dir se puede borrar sin llevarse el árbol principal, el
// árbol desde donde corre bflow, un ancestro de ellos o la raíz de un volumen.
func (e *Engine) safeToRemove(dir string) bool {
	if dir == "" || filepath.Dir(filepath.Clean(dir)) == filepath.Clean(dir) {
		return false
	}
	for _, keep := range []string{e.stateRoot(), e.here()} {
		if keep == "" {
			continue
		}
		if sameDir(dir, keep) || isAncestor(dir, keep) {
			return false
		}
	}
	return true
}

// isAncestor dice si anc contiene a p, sin distinguir mayúsculas.
func isAncestor(anc, p string) bool {
	n := func(s string) string {
		if abs, err := filepath.Abs(s); err == nil {
			s = abs
		}
		return strings.ToLower(filepath.Clean(s))
	}
	rel, err := filepath.Rel(n(anc), n(p))
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// Trees son los árboles que el guard protege además del actual: el principal,
// si se corre en un worktree, y el worktree de cada tarea abierta con su fase y
// sus pruebas congeladas.
func (e *Engine) Trees() []guard.Tree {
	var out []guard.Tree
	if root := e.stateRoot(); !sameDir(root, e.Cfg.Root) {
		out = append(out, guard.Tree{Root: root})
	}
	recs, err := e.Store.List()
	if err != nil {
		return out
	}
	for _, r := range recs {
		if r.Worktree == "" || r.Flow.Phase == flow.Done || r.Flow.Phase == flow.Dropped {
			continue
		}
		out = append(out, guard.Tree{Root: r.Worktree, Phase: r.Flow.Phase, Frozen: e.Frozen(r.Flow.ID)})
	}
	return out
}

// withTaskArgs le dice a cada agente dónde está el código de la tarea (worktree)
// y dónde escribe sus artefactos (task_dir, siempre en el .bflow principal). El
// subagente hereda la carpeta de la sesión principal, así que sin esto editaría
// y commitearía en la rama equivocada.
func withTaskArgs(rec store.Record, taskDir string, n output.Next) output.Next {
	agents := make([]output.AgentCall, len(n.Agents))
	for i, a := range n.Agents {
		args := make(map[string]string, len(a.Args)+1)
		for k, v := range a.Args {
			args[k] = v
		}
		args["task_dir"] = taskDir
		if rec.Worktree != "" {
			args["worktree"] = rec.Worktree
		}
		a.Args = args
		agents[i] = a
	}
	n.Agents = agents
	return n
}

// setupTimeout corta un worktree_setup colgado (un npm ci sin red).
var setupTimeout = 15 * time.Minute

// prepareWorktree copia al worktree lo de vcs.worktree_copy que falte y, si es
// nuevo, corre vcs.worktree_setup. Sin configuración, avisa de lo que se nota
// que falta (.env*, node_modules). Nada de esto aborta: la rama ya existe.
func (e *Engine) prepareWorktree(ctx context.Context, wt vcs.Worktrees, from, to string, fresh bool) []string {
	var warns, copied []string
	for _, pat := range e.Cfg.VCS.WorktreeCopy {
		matches, _ := filepath.Glob(filepath.Join(from, filepath.FromSlash(pat)))
		if len(matches) == 0 {
			warns = append(warns, "vcs.worktree_copy: "+pat+" no existe en el árbol principal")
		}
		for _, m := range matches {
			rel, err := filepath.Rel(from, m)
			if err != nil || strings.HasPrefix(rel, "..") {
				continue
			}
			n, err := copyTree(m, filepath.Join(to, rel))
			if err != nil {
				warns = append(warns, "no se pudo copiar "+rel+" al worktree: "+err.Error())
			} else if n > 0 {
				copied = append(copied, filepath.ToSlash(rel))
			}
		}
	}
	if len(copied) > 0 {
		warns = append(warns, "copiado al worktree: "+strings.Join(copied, " "))
	}
	if len(e.Cfg.VCS.WorktreeCopy) == 0 {
		var envs []string
		if ms, _ := filepath.Glob(filepath.Join(from, ".env*")); len(ms) > 0 {
			for _, m := range ms {
				rel := filepath.Base(m)
				if _, err := os.Stat(filepath.Join(to, rel)); err != nil && !wt.Tracked(ctx, rel) {
					envs = append(envs, rel)
				}
			}
		}
		if len(envs) > 0 {
			warns = append(warns, "el worktree no tiene "+strings.Join(envs, ", ")+" (git no los trae): agrégalos a vcs.worktree_copy en bflow.yaml")
		}
	}
	setup := strings.TrimSpace(e.Cfg.VCS.WorktreeSetup)
	if setup == "" {
		if st, err := os.Stat(filepath.Join(from, "node_modules")); err == nil && st.IsDir() {
			if _, err := os.Stat(filepath.Join(to, "node_modules")); err != nil {
				warns = append(warns, "el worktree no tiene node_modules: pon vcs.worktree_setup (p. ej. `npm ci`) en bflow.yaml o instálalo ahí")
			}
		}
		return warns
	}
	if !fresh {
		return warns
	}
	sctx, cancel := context.WithTimeout(ctx, setupTimeout)
	defer cancel()
	out, code, err := check.OSExec(sctx, to, nil, setup)
	if err != nil || code != 0 {
		lines := strings.Split(strings.TrimSpace(out), "\n")
		tail := strings.Join(lines[max(0, len(lines)-10):], "\n")
		if err != nil {
			tail = err.Error() + "\n" + tail
		}
		return append(warns, fmt.Sprintf("vcs.worktree_setup (%s) falló con código %d en %s; córrelo a mano ahí:\n%s", setup, code, to, tail))
	}
	return append(warns, "vcs.worktree_setup: "+setup+" listo")
}

// copyTree copia un archivo o una carpeta sin pisar lo que ya exista en dst.
// Devuelve cuántos archivos copió.
func copyTree(src, dst string) (int, error) {
	n := 0
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if _, err := os.Stat(target); err == nil {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, b, info.Mode().Perm()); err != nil {
			return err
		}
		n++
		return nil
	})
	return n, err
}

// MissingWorktree devuelve la carpeta del worktree registrado de la tarea id si
// ya no existe; vacío si no tiene worktree o la carpeta está.
func (e *Engine) MissingWorktree(id string) string {
	if e.Store == nil || id == "" {
		return ""
	}
	rec, err := e.Store.Load(id)
	if err != nil || rec.Worktree == "" {
		return ""
	}
	if st, err := os.Stat(rec.Worktree); err != nil || !st.IsDir() {
		return rec.Worktree
	}
	return ""
}

// RecreateWorktree vuelve a sacar la rama de la tarea id en su worktree
// registrado, que se borró de disco. Nunca crea la rama: si se perdió, falla.
// Devuelve la carpeta y las advertencias de la preparación.
func (e *Engine) RecreateWorktree(ctx context.Context, id string) (string, []string, error) {
	wt, ok := e.Git.(vcs.Worktrees)
	if !ok || e.Store == nil {
		return "", nil, errors.New("sin soporte de worktrees")
	}
	rec, err := e.Store.Load(id)
	if err != nil {
		return "", nil, err
	}
	if rec.Worktree == "" || rec.Branch == "" {
		return "", nil, errors.New("la tarea no registra worktree o rama")
	}
	var dir string
	if r, ok := e.Git.(vcs.WorktreeRestorer); ok {
		dir, err = r.RestoreWorktree(ctx, rec.Worktree, rec.Branch)
	} else {
		_, dir, err = wt.EnsureWorktree(ctx, rec.Worktree, rec.Branch, e.Cfg.VCS.BaseBranch)
	}
	if err != nil {
		return "", nil, err
	}
	if !sameDir(dir, rec.Worktree) {
		return "", nil, errors.New("la rama quedó en otro worktree: " + dir)
	}
	// Se llama desde guard --post: el cliente corta los hooks largos, así que
	// el setup (hasta 15 min) no corre aquí; se avisa el comando.
	warns := e.prepareWorktree(ctx, wt, e.stateRoot(), dir, false)
	if setup := strings.TrimSpace(e.Cfg.VCS.WorktreeSetup); setup != "" {
		warns = append(warns, "vcs.worktree_setup no corrió en el hook; córrelo a mano en "+dir+": "+setup)
	}
	return dir, warns, nil
}
