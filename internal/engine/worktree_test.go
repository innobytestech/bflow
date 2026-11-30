package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/store"
	"innobytes.tech/bflow/internal/testutil"
)

type fakeWT struct {
	fakeGit
	removed []string
	failRm  error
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
func (g *fakeWT) Tracked(context.Context, string) bool { return false }

func TestDropWorktree(t *testing.T) {
	root := testutil.TempDir(t)
	wt := filepath.Join(testutil.TempDir(t), "app-x1")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	g := &fakeWT{}
	e := &Engine{Cfg: &config.Config{Root: root}, Store: store.Open(root), Git: g}
	rec := store.Record{Worktree: wt}

	if w := e.dropWorktree(context.Background(), rec); !strings.Contains(w, "quitado") || len(g.removed) != 1 {
		t.Errorf("se quita al mergear: %q %v", w, g.removed)
	}
	g.removed, g.failRm = nil, errors.New("contains modified files")
	if w := e.dropWorktree(context.Background(), rec); !strings.Contains(w, "no se quitó") {
		t.Errorf("con cambios avisa: %q", w)
	}
	g.failRm = nil
	e.Cfg.Root = wt
	if w := e.dropWorktree(context.Background(), rec); !strings.Contains(w, "corre dentro") || len(g.removed) != 0 {
		t.Errorf("no quita el árbol donde corre bflow: %q %v", w, g.removed)
	}
	if w := e.dropWorktree(context.Background(), store.Record{}); w != "" || len(g.removed) != 0 {
		t.Errorf("sin worktree no hace nada: %q", w)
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

	n := withWorktree(store.Record{Worktree: wt}, output.Next{Agents: []output.AgentCall{{Agent: "implementer", Args: map[string]string{"id": "X-1"}}}})
	if n.Agents[0].Args["worktree"] != wt || n.Agents[0].Args["id"] != "X-1" {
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
