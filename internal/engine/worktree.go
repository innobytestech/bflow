package engine

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

func sameDir(a, b string) bool {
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
	how, dir, err := wt.EnsureWorktree(ctx, e.WorktreeDir(rec.Flow), name, base)
	if err != nil {
		return nil, fmt.Errorf("git: %w", err)
	}
	rec.Worktree = dir
	var warns []string
	moved, err := e.carrySpec(ctx, wt, rec.Flow, mainRoot, dir)
	if err != nil {
		warns = append(warns, "no se pudo llevar la spec al worktree ("+err.Error()+"); cópiala a mano")
	}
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

// dropWorktree quita el worktree de una tarea terminada si no tiene cambios.
func (e *Engine) dropWorktree(ctx context.Context, rec store.Record) string {
	wt, ok := e.Git.(vcs.Worktrees)
	if !ok || rec.Worktree == "" {
		return ""
	}
	if _, err := os.Stat(rec.Worktree); err != nil {
		return ""
	}
	if sameDir(rec.Worktree, e.Cfg.Root) {
		return "el worktree " + rec.Worktree + " sigue: bflow corre dentro de él; quítalo con git worktree remove"
	}
	if err := wt.RemoveWorktree(ctx, rec.Worktree); err != nil {
		return "el worktree " + rec.Worktree + " no se quitó (" + err.Error() + "); revísalo y quítalo con git worktree remove"
	}
	return "worktree quitado: " + rec.Worktree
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

// withWorktree le dice a cada agente dónde está el código de la tarea. El
// subagente hereda la carpeta de la sesión principal (el árbol principal), así
// que sin esto editaría y commitearía en la rama equivocada.
func withWorktree(rec store.Record, n output.Next) output.Next {
	if rec.Worktree == "" {
		return n
	}
	agents := make([]output.AgentCall, len(n.Agents))
	for i, a := range n.Agents {
		args := make(map[string]string, len(a.Args)+1)
		for k, v := range a.Args {
			args[k] = v
		}
		args["worktree"] = rec.Worktree
		a.Args = args
		agents[i] = a
	}
	n.Agents = agents
	return n
}
