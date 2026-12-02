package engine

import (
	"context"
	"os"
	"testing"

	"innobytes.tech/bflow/internal/store"
)

// En la CLI, UseTask deja Cfg.Root en el worktree de la tarea; aun así la carpeta
// sobrante se borra porque bflow corre desde el árbol principal.
func TestDropWorktreeRemovesLeftoverDirAfterUseTask(t *testing.T) {
	e, g, wt := dropEnv(t)
	if _, err := e.Store.Update("X-1", func(r *store.Record, _ bool) error {
		r.Flow.ID = "X-1"
		r.Worktree = wt
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	e.UseTask("X-1")
	if !sameDir(e.Cfg.Root, wt) {
		t.Fatalf("UseTask debía apuntar Cfg.Root al worktree: %s", e.Cfg.Root)
	}
	rec, err := e.Store.Load("X-1")
	if err != nil {
		t.Fatal(err)
	}
	w := joined(e.dropWorktree(context.Background(), rec))
	if len(g.removed) != 1 {
		t.Fatalf("git debe quitarlo: %v %q", g.removed, w)
	}
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("la carpeta sobrante se borra: %v %q", err, w)
	}
}

func TestMissingWorktree(t *testing.T) {
	e, _, wt := dropEnv(t)
	set := func(dir string) {
		t.Helper()
		if _, err := e.Store.Update("X-1", func(r *store.Record, _ bool) error {
			r.Flow.ID = "X-1"
			r.Worktree = dir
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	set("")
	if got := e.MissingWorktree("X-1"); got != "" {
		t.Errorf("sin worktree: %q", got)
	}
	set(wt)
	if got := e.MissingWorktree("X-1"); got != "" {
		t.Errorf("carpeta existe: %q", got)
	}
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	if got := e.MissingWorktree("X-1"); got != wt {
		t.Errorf("carpeta borrada: %q, quiero %q", got, wt)
	}
}
