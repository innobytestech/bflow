package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/store"
	"innobytes.tech/bflow/internal/testutil"
	"innobytes.tech/bflow/internal/tracker"
)

type fakeWT struct {
	fakeGit
	removed []string
	failRm  error
	// dirty y dirtyErr son lo que responde WorktreeDirty.
	dirty    []string
	dirtyErr error
}

func (g *fakeWT) EnsureWorktree(_ context.Context, dir, _, _ string) (string, string, error) {
	return "created", dir, os.MkdirAll(dir, 0o755)
}
func (g *fakeWT) RemoveWorktree(_ context.Context, dir string) error {
	if g.failRm != nil {
		return g.failRm
	}
	g.removed = append(g.removed, dir)
	return nil
}
func (g *fakeWT) WorktreeDirty(context.Context, string) ([]string, error) {
	return g.dirty, g.dirtyErr
}
func (g *fakeWT) Tracked(context.Context, string) bool { return false }

func joined(w []string) string { return strings.Join(w, "\n") }

func writeAt(t *testing.T, p, body string, mod time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func TestDropWorktree(t *testing.T) {
	root := testutil.TempDir(t)
	wt := filepath.Join(testutil.TempDir(t), "app-x1")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	g := &fakeWT{}
	e := &Engine{Cfg: &config.Config{Root: root}, Store: store.Open(root), Git: g}
	rec := store.Record{Worktree: wt}

	if w := e.dropWorktree(context.Background(), rec); !strings.Contains(joined(w), "quitado") || len(g.removed) != 1 {
		t.Errorf("se quita al mergear: %q %v", w, g.removed)
	}
	// El fake no borra la carpeta y bflow sí; se vuelve a crear para los demás casos.
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	g.removed, g.failRm = nil, errors.New("contains modified files")
	if w := e.dropWorktree(context.Background(), rec); !strings.Contains(joined(w), "no se quitó") {
		t.Errorf("si git se niega, avisa: %q", w)
	}
	g.failRm = nil
	e.Cfg.Root = wt
	if w := e.dropWorktree(context.Background(), rec); !strings.Contains(joined(w), "corre dentro") || len(g.removed) != 0 {
		t.Errorf("no quita el árbol donde corre bflow: %q %v", w, g.removed)
	}
	if w := e.dropWorktree(context.Background(), store.Record{}); len(w) != 0 || len(g.removed) != 0 {
		t.Errorf("sin worktree no hace nada: %q", w)
	}
}

func dropEnv(t *testing.T) (*Engine, *fakeWT, string) {
	t.Helper()
	root := testutil.TempDir(t)
	wt := filepath.Join(testutil.TempDir(t), "app x1") // con espacio, como en Windows
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	g := &fakeWT{}
	return &Engine{Cfg: &config.Config{Root: root}, Store: store.Open(root), Git: g}, g, wt
}

// Con cambios sin commitear el worktree no se toca, y el aviso nombra la ruta y
// hasta 5 archivos; el rescate de artefactos va antes para no perderlos.
func TestDropWorktreeDirtyKeeps(t *testing.T) {
	e, g, wt := dropEnv(t)
	g.dirty = []string{"a.go", "b.go", "c.go", "d.go", "e.go", "f.go", "g.go"}
	writeAt(t, filepath.Join(wt, ".bflow", "tasks", "X-1", "reports", "impl.md"), "impl", time.Now())
	rec := store.Record{Flow: flow.State{ID: "X-1"}, Worktree: wt}

	w := joined(e.dropWorktree(context.Background(), rec))
	if len(g.removed) != 0 {
		t.Errorf("no se debe quitar con cambios: %v", g.removed)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("la carpeta debe seguir: %v", err)
	}
	if !strings.Contains(w, "sin commitear") || !strings.Contains(w, wt) || !strings.Contains(w, "e.go") || strings.Contains(w, "f.go") {
		t.Errorf("aviso con ruta y hasta 5 archivos: %q", w)
	}
	if b, err := e.Store.ReadFile("X-1", "reports/impl.md"); err != nil || string(b) != "impl" {
		t.Errorf("el artefacto se rescata antes de revisar cambios: %v %q", err, b)
	}

	g.dirty, g.dirtyErr = nil, errors.New("status roto")
	w = joined(e.dropWorktree(context.Background(), rec))
	if len(g.removed) != 0 || !strings.Contains(w, "status roto") {
		t.Errorf("si no se sabe si hay cambios, no se borra y se avisa: %v %q", g.removed, w)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("la carpeta debe seguir: %v", err)
	}
}

// git worktree remove puede dejar la carpeta (archivos ignorados): se borra.
func TestDropWorktreeRemovesLeftoverDir(t *testing.T) {
	e, g, wt := dropEnv(t)
	if err := os.WriteFile(filepath.Join(wt, "ignorado.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	w := joined(e.dropWorktree(context.Background(), store.Record{Flow: flow.State{ID: "X-1"}, Worktree: wt}))
	if len(g.removed) != 1 {
		t.Fatalf("git debe quitarlo: %v", g.removed)
	}
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("la carpeta sobrante se borra: %v", err)
	}
	if !strings.Contains(w, "worktree quitado") {
		t.Errorf("aviso: %q", w)
	}
}

// Nunca se borra el árbol principal, el de bflow, un ancestro ni la raíz del volumen.
func TestDropWorktreeRefusesStateRoot(t *testing.T) {
	base := testutil.TempDir(t)
	root := filepath.Join(base, "main")
	here := filepath.Join(base, "otro", "aqui")
	other := filepath.Join(base, "libre")
	for _, d := range []string{root, here, other} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	e := &Engine{Cfg: &config.Config{Root: root}, Store: store.Open(root), Here: here}
	for name, dir := range map[string]string{
		"ancestro del principal": base,
		"el principal":           root,
		"ancestro de here":       filepath.Join(base, "otro"),
		"here":                   here,
		"raíz del volumen":       filepath.VolumeName(base) + string(filepath.Separator),
	} {
		if e.safeToRemove(dir) {
			t.Errorf("%s: no debe poder borrarse (%s)", name, dir)
		}
	}
	if !e.safeToRemove(other) {
		t.Error("una carpeta ajena sí se puede borrar")
	}

	e.Git = &fakeWT{}
	w := e.dropWorktree(context.Background(), store.Record{Flow: flow.State{ID: "X-1"}, Worktree: base})
	if _, err := os.Stat(root); err != nil {
		t.Errorf("el árbol principal sigue: %v (%v)", err, w)
	}
	if strings.Contains(joined(w), "worktree quitado") {
		t.Errorf("no se puede decir que se quitó: %v", w)
	}
}

// Cerrar desde afuera (tracker en done) también quita el worktree.
func TestCloseOutsideDropsWorktree(t *testing.T) {
	v := newEnv(t, "vcs: { base_branch: dev }\n")
	v.e.Host = newHost()
	ctx := context.Background()
	id := v.task(t, "Traspaso")
	toDecision(t, v, id)
	wt := filepath.Join(testutil.TempDir(t), "app-x1")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error { r.Worktree = wt; return nil }); err != nil {
		t.Fatal(err)
	}
	g := &fakeWT{}
	v.e.Git = g
	_ = v.tr.Transition(ctx, id, flow.Done, tracker.Patch{})

	rep, err := v.e.Panel(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.ClosedOutside) != 1 || len(g.removed) != 1 || g.removed[0] != wt {
		t.Fatalf("debe quitar el worktree: %+v %v", rep.ClosedOutside, g.removed)
	}
	if !strings.Contains(joined(rep.Warnings), "worktree quitado") {
		t.Errorf("avisos: %v", rep.Warnings)
	}
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("la carpeta se borra: %v", err)
	}
}

// bflow drop también limpia, y si limpiar falla la tarea queda cerrada igual.
func TestDropTaskDropsWorktree(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	mk := func(title, dir string) string {
		id := v.task(t, title)
		mustT(t)(v.e.Start(ctx, id, flow.Light, "", ""))
		wt := filepath.Join(testutil.TempDir(t), dir)
		if err := os.MkdirAll(wt, 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error { r.Worktree = wt; return nil }); err != nil {
			t.Fatal(err)
		}
		return id
	}
	id1, id2 := mk("Demo", "app-x1"), mk("Otra", "app-x2")
	g := &fakeWT{failRm: errors.New("locked")}
	v.e.Git = g
	o := mustT(t)(v.e.Drop(ctx, id1, "ya no"))
	if o.To != flow.Dropped || !hasWarning(o, "locked") {
		t.Fatalf("cierra igual y avisa el fallo: to=%s %v", o.To, o.Warnings)
	}
	g.failRm = nil
	o = mustT(t)(v.e.Drop(ctx, id2, "ya no"))
	rec, _ := v.e.Store.Load(id2)
	if len(g.removed) != 1 || g.removed[0] != rec.Worktree || !hasWarning(o, "worktree quitado") {
		t.Errorf("drop quita el worktree: %v %v", g.removed, o.Warnings)
	}
}

// task_dir va siempre en los args del agente, con o sin worktree.
func TestNextArgsTaskDir(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	mustT(t)(v.e.Start(ctx, id, flow.Light, "", ""))
	want, err := v.e.Store.Path(id, "")
	if err != nil {
		t.Fatal(err)
	}
	check := func(label, wantWT string) {
		t.Helper()
		sv, err := v.e.Status(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if sv.Next.Action != output.ActionSpawn || len(sv.Next.Agents) == 0 {
			t.Fatalf("%s: se esperaba lanzar un agente: %+v", label, sv.Next)
		}
		for _, a := range sv.Next.Agents {
			if a.Args["task_dir"] != want || !filepath.IsAbs(a.Args["task_dir"]) || a.Args["worktree"] != wantWT {
				t.Errorf("%s: args %v (task_dir %q, worktree %q)", label, a.Args, want, wantWT)
			}
		}
	}
	check("sin worktree", "")
	wt := testutil.TempDir(t)
	if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error { r.Worktree = wt; return nil }); err != nil {
		t.Fatal(err)
	}
	check("con worktree", wt)
}

// Lo que el agente dejó en el .bflow del worktree llega al principal antes de
// validar el reporte, y el worktree queda sin la copia.
func TestReportRescuesWorktreeArtifacts(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	mustT(t)(v.e.Start(ctx, id, flow.Light, "", ""))
	wt := testutil.TempDir(t)
	if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error { r.Worktree = wt; return nil }); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(wt, ".bflow", "tasks", id)
	writeAt(t, filepath.Join(dir, "contract.md"), "contrato", time.Now())
	writeAt(t, filepath.Join(dir, "reports", "impl.md"), "informe", time.Now())
	writeAt(t, filepath.Join(dir, "notes.txt"), "mío", time.Now()) // no es artefacto de agente

	o := mustT(t)(v.e.Report(ctx, id, ReportOpts{Agent: "spec-author", Verdict: flow.Ready}))
	for rel, want := range map[string]string{"contract.md": "contrato", "reports/impl.md": "informe"} {
		if b, err := v.e.Store.ReadFile(id, rel); err != nil || string(b) != want {
			t.Errorf("%s en el principal: %v %q", rel, err, b)
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s: la copia del worktree se borra: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); err != nil {
		t.Errorf("lo que no es artefacto no se toca: %v", err)
	}
	if !hasWarning(o, "contract.md") || !hasWarning(o, "reports/impl.md") {
		t.Errorf("aviso con las rutas movidas: %v", o.Warnings)
	}
}

// Manda el más nuevo; empate o más viejo: gana el principal.
func TestRescueKeepsNewerMain(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	mustT(t)(v.e.Start(ctx, id, flow.Light, "", ""))
	wt := testutil.TempDir(t)
	if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error { r.Worktree = wt; return nil }); err != nil {
		t.Fatal(err)
	}
	old, mid, newer := time.Now().Add(-2*time.Hour), time.Now().Add(-time.Hour), time.Now()
	wdir := filepath.Join(wt, ".bflow", "tasks", id)
	mdir, _ := v.e.Store.Path(id, "")
	writeAt(t, filepath.Join(mdir, "contract.md"), "principal nuevo", newer)
	writeAt(t, filepath.Join(wdir, "contract.md"), "worktree viejo", old)
	writeAt(t, filepath.Join(mdir, "reports", "impl.md"), "principal viejo", old)
	writeAt(t, filepath.Join(wdir, "reports", "impl.md"), "worktree nuevo", newer)
	writeAt(t, filepath.Join(mdir, "walkthrough.md"), "principal igual", mid)
	writeAt(t, filepath.Join(wdir, "walkthrough.md"), "worktree igual", mid)

	rec, _ := v.e.Store.Load(id)
	warns := v.e.rescueArtifacts(rec)
	for rel, want := range map[string]string{"contract.md": "principal nuevo", "reports/impl.md": "worktree nuevo", "walkthrough.md": "principal igual"} {
		if b, err := v.e.Store.ReadFile(id, rel); err != nil || string(b) != want {
			t.Errorf("%s: %v %q, quería %q", rel, err, b, want)
		}
		if _, err := os.Stat(filepath.Join(wdir, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s: la copia del worktree se borra siempre: %v", rel, err)
		}
	}
	if w := joined(warns); strings.Contains(w, "walkthrough.md") || strings.Contains(w, "contract.md") || !strings.Contains(w, "reports/impl.md") {
		t.Errorf("solo se avisa de lo que se movió: %v", warns)
	}
}

// UseTask apunta git y las rutas del repo al worktree; .bflow/ y el árbol de
// la sesión (Here) se quedan donde estaban.
func TestUseTaskRebinds(t *testing.T) {
	root := testutil.TempDir(t)
	wt := testutil.TempDir(t)
	var bound string
	e := &Engine{Cfg: &config.Config{Root: root}, Store: store.Open(root), Rebind: func(d string) { bound = d }}
	if _, err := e.Store.Update("X-1", func(r *store.Record, _ bool) error {
		r.Flow = flow.State{ID: "X-1", Phase: flow.Implementing}
		r.Worktree = wt
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	e.UseTask("X-1")
	if e.Cfg.Root != wt || bound != wt || e.here() != root || e.stateRoot() != root {
		t.Errorf("Root=%s bound=%s here=%s state=%s", e.Cfg.Root, bound, e.here(), e.stateRoot())
	}
	trees := e.Trees()
	if len(trees) != 2 || trees[0].Root != root || trees[1].Root != wt || trees[1].Phase != flow.Implementing {
		t.Errorf("trees: %+v", trees)
	}

	td := filepath.Join(root, ".bflow", "tasks", "X-1")
	n := withTaskArgs(store.Record{Worktree: wt}, td, output.Next{Agents: []output.AgentCall{{Agent: "implementer", Args: map[string]string{"id": "X-1"}}}})
	if n.Agents[0].Args["worktree"] != wt || n.Agents[0].Args["id"] != "X-1" || n.Agents[0].Args["task_dir"] != td {
		t.Errorf("args: %v", n.Agents[0].Args)
	}
}

// Al mergear, el worktree de la tarea se quita (si está limpio).
func TestMergedDropsWorktree(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	mustT(t)(v.e.Start(ctx, id, flow.Light, "", ""))
	wt := filepath.Join(testutil.TempDir(t), "app-x1")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error {
		r.Flow.Phase, r.Flow.Gate, r.Worktree = flow.InReview, nil, wt
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	g := &fakeWT{}
	v.e.Git = g
	o := mustT(t)(v.e.Merged(ctx, id))
	if o.To != flow.Done || len(g.removed) != 1 || g.removed[0] != wt || !hasWarning(o, "worktree quitado") {
		t.Errorf("merged: to=%s removed=%v warns=%v", o.To, g.removed, o.Warnings)
	}
}
