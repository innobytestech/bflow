package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

// Con el worktree registrado borrado, guard --post lo recrea y restaura la
// prueba congelada ahí; el árbol principal no cambia.
func TestGuardPostRecreatesMissingWorktree(t *testing.T) {
	r, _, wt, test := frozenWorktree(t)
	before := git(t, r.dir, "status", "--porcelain")
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := r.hook(postBash(r.dir), "guard", "--post")
	if code != 2 || (!strings.Contains(errOut, "congelad") && !strings.Contains(errOut, "frozen")) {
		t.Fatalf("debe restaurar y avisar (exit 2): %d %q", code, errOut)
	}
	if b, err := os.ReadFile(test); err != nil || string(b) != "package a\n" {
		t.Errorf("la prueba no se restauró en el worktree recreado: %q %v", b, err)
	}
	if after := git(t, r.dir, "status", "--porcelain"); after != before {
		t.Errorf("el árbol principal cambió:\nantes:\n%sdespués:\n%s", before, after)
	}
}

// Si recrear el worktree falla, avisa con el ID y bflow status <ID> una sola
// vez y la tarea pasa a blocked.
func TestGuardPostWorktreeUnrecoverableBlocks(t *testing.T) {
	r, id, wt, _ := frozenWorktree(t)
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wt, []byte("estorbo"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := r.hook(postBash(r.dir), "guard", "--post")
	if code != 2 || !strings.Contains(errOut, id) || !strings.Contains(errOut, "bflow status "+id) {
		t.Fatalf("el aviso debe nombrar la tarea y bflow status <ID> (exit 2): %d %q", code, errOut)
	}
	st := r.ok("status", id).Data["task"].(map[string]any)
	if st["phase"] != "blocked" {
		t.Errorf("la tarea debe quedar blocked: %v", st["phase"])
	}
	if _, errOut, code := r.hook(postBash(r.dir), "guard", "--post"); code != 0 || errOut != "" {
		t.Errorf("el segundo aviso sobra: %d %q", code, errOut)
	}
}

// Con worktree activo, un Read del checkout principal y otro del worktree se
// registran, cada uno con su árbol distinguible.
func TestGuardRecordsReadsInBothTrees(t *testing.T) {
	r, id, wt, _ := frozenWorktree(t)
	inWt := filepath.Join(wt, "internal", "a.go")
	inMain := filepath.Join(r.dir, "internal", "m.go")
	for _, f := range []string{inWt, inMain} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("package a\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{inWt, inMain} {
		if _, errOut, code := r.hook(preToolUse(r.dir, "Read", map[string]any{"file_path": f}), "guard", "--reads"); code != 0 {
			t.Fatalf("un Read no se rechaza: %d %q", code, errOut)
		}
	}
	// Ruta relativa desde el checkout principal.
	if _, _, code := r.hook(preToolUse(r.dir, "Read", map[string]any{"file_path": "internal/m.go"}), "guard", "--reads"); code != 0 {
		t.Fatal("Read relativo rechazado")
	}
	b, _ := os.ReadFile(filepath.Join(r.dir, ".bflow", "tasks", id, "reads-all.jsonl"))
	s := string(b)
	if !strings.Contains(s, `"path":"internal/a.go"`) {
		t.Errorf("falta el Read del worktree: %s", s)
	}
	if n := strings.Count(s, `"path":"main:internal/m.go"`); n != 2 {
		t.Errorf("faltan los Reads del principal con prefijo main: (%d): %s", n, s)
	}
}

// Si la rama de la tarea también se perdió, no se inventa otra desde la base:
// se avisa y la tarea queda blocked.
func TestGuardPostLostBranchBlocksWithoutCreating(t *testing.T) {
	r, id, wt, _ := frozenWorktree(t)
	branch := git(t, wt, "rev-parse", "--abbrev-ref", "HEAD")
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "worktree", "prune")
	git(t, r.dir, "branch", "-D", branch)
	_, errOut, code := r.hook(postBash(r.dir), "guard", "--post")
	if code != 2 || !strings.Contains(errOut, id) || !strings.Contains(errOut, "bflow status "+id) {
		t.Fatalf("debe avisar con el ID (exit 2): %d %q", code, errOut)
	}
	if _, err := os.Stat(wt); err == nil {
		t.Errorf("no debe recrear el worktree si la rama se perdió")
	}
	if out := git(t, r.dir, "branch", "--list", branch); strings.TrimSpace(out) != "" {
		t.Errorf("la rama no debe crearse desde la base: %q", out)
	}
	if st := r.ok("status", id).Data["task"].(map[string]any); st["phase"] != "blocked" {
		t.Errorf("la tarea debe quedar blocked: %v", st["phase"])
	}
}

// Al recrear con éxito el aviso dice que el worktree se recreó y que pudo
// perder cambios sin commit.
func TestGuardPostRecreateWarnsPossibleLoss(t *testing.T) {
	r, id, wt, _ := frozenWorktree(t)
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	_, errOut, _ := r.hook(postBash(r.dir), "guard", "--post")
	if !strings.Contains(errOut, id) || !strings.Contains(errOut, "se recreó") || !strings.Contains(errOut, "commit") {
		t.Errorf("falta el aviso de recreación: %q", errOut)
	}
}

// La rama solo existe en el remoto: se recrea con seguimiento y se restaura la
// prueba congelada.
func TestGuardPostRecreatesFromRemoteOnlyBranch(t *testing.T) {
	r, _, wt, test := frozenWorktree(t)
	branch := git(t, wt, "rev-parse", "--abbrev-ref", "HEAD")
	git(t, r.dir, "push", "origin", branch)
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "worktree", "prune")
	git(t, r.dir, "branch", "-D", branch)
	_, errOut, code := r.hook(postBash(r.dir), "guard", "--post")
	if code != 2 || !strings.Contains(errOut, "se recreó") {
		t.Fatalf("debe recrear y avisar (exit 2): %d %q", code, errOut)
	}
	if b, err := os.ReadFile(test); err != nil || string(b) != "package a\n" {
		t.Errorf("la prueba no se restauró: %q %v", b, err)
	}
	if up := strings.TrimSpace(git(t, wt, "rev-parse", "--abbrev-ref", branch+"@{upstream}")); up != "origin/"+branch {
		t.Errorf("la rama recreada debe seguir al remoto: %q", up)
	}
}

// Si no se pudo recrear ni bloquear la tarea, el aviso lo dice.
func TestGuardPostWarnsWhenBlockFails(t *testing.T) {
	r, id, wt, _ := frozenWorktree(t)
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wt, []byte("estorbo"), 0o644); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(r.dir, ".bflow", "tasks", id, ".lock")
	if err := os.WriteFile(lock, []byte("pid 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := r.hook(postBash(r.dir), "guard", "--post")
	if code != 2 || !strings.Contains(errOut, "Tampoco pude bloquear la tarea") || !strings.Contains(errOut, "bflow status "+id) {
		t.Errorf("debe avisar que no pudo bloquear (exit 2): %d %q", code, errOut)
	}
}

// El worktree_setup no corre dentro del hook: se recrea sin correrlo y se avisa
// con qué comando y dónde.
func TestGuardPostRecreateSkipsSetupInHook(t *testing.T) {
	wtBase := testutil.TempDir(t)
	yaml := "vcs: { base_branch: dev, worktrees: true, worktree_dir: \"" + filepath.ToSlash(wtBase) + "/{id_lower}\", worktree_setup: \"git branch --show-current > setup.txt\" }\n" +
		"guard: { test_patterns: [\"*_test.go\"] }\n"
	r, id, wt, _ := frozenWorktreeWith(t, wtBase, yaml)
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	_, errOut, _ := r.hook(postBash(r.dir), "guard", "--post")
	if _, err := os.Stat(filepath.Join(wt, "setup.txt")); err == nil {
		t.Errorf("el setup no debe correr dentro del hook")
	}
	if !strings.Contains(errOut, id) || !strings.Contains(errOut, "git branch --show-current > setup.txt") || !strings.Contains(errOut, wt) {
		t.Errorf("falta el aviso con el comando y la carpeta: %q", errOut)
	}
}
