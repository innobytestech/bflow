package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"innobytes.tech/bflow/internal/store"
)

type failingModified struct {
	*fakeGit
	err error
}

func (g failingModified) DiffModified(context.Context, string) ([]string, error) {
	return nil, g.err
}

func TestContractExistingWarnsWhenDiffModifiedFails(t *testing.T) {
	v, id := existingEnv(t, contractYAML, "")
	v.e.Git = failingModified{fakeGit: v.e.Git.(*fakeGit), err: errors.New("boom git")}
	o, err := contractReady(v, id)
	if err != nil {
		t.Fatalf("no se rechaza: %v", err)
	}
	if !hasWarning(o, "no se pudieron verificar las pruebas existentes modificadas: boom git") {
		t.Errorf("falta el aviso: %v", o.Warnings)
	}
}

func TestContractExistingReadsContractFromWorktree(t *testing.T) {
	v, id := existingEnv(t, contractYAML, "")
	wt := t.TempDir()
	dir := filepath.Join(wt, ".bflow", "tasks", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	md := "## Pruebas existentes modificadas\n- " + oldTest + " · estado final (rojo)\n"
	if err := os.WriteFile(filepath.Join(dir, "contract.md"), []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error { r.Worktree = wt; return nil }); err != nil {
		t.Fatal(err)
	}
	o, err := contractReady(v, id)
	if err != nil {
		t.Fatalf("debe leer el contrato del worktree: %v", err)
	}
	if !hasWarning(o, oldTest+" · estado final") {
		t.Errorf("falta el estado: %v", o.Warnings)
	}
}
