package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

func postBash(dir string) string {
	b, _ := json.Marshal(map[string]any{"hook_event_name": "PostToolUse", "cwd": dir, "tool_name": "Bash",
		"tool_input": map[string]any{"command": "echo"}, "tool_response": map[string]any{"stdout": "", "stderr": ""}})
	return string(b)
}

// Con worktrees, una prueba congelada que cambia se restaura en el worktree y
// el árbol principal no se toca, se corra el hook desde donde se corra.
func TestGuardPostRestoresInWorktree(t *testing.T) {
	for _, from := range []string{"main", "worktree"} {
		t.Run(from, func(t *testing.T) {
			wtBase := testutil.TempDir(t)
			yaml := "vcs: { base_branch: dev, worktrees: true, worktree_dir: \"" + filepath.ToSlash(wtBase) + "/{id_lower}\" }\n" +
				"guard: { test_patterns: [\"*_test.go\"] }\n"
			r, _ := gitRepo(t, yaml)
			id := r.ok("task", "add", "Demo").Data["id"].(string)
			r.ok("start", id, "--lane", "full")
			if err := os.WriteFile(filepath.Join(r.dir, "d.md"), []byte("d"), 0o644); err != nil {
				t.Fatal(err)
			}
			r.ok("approve", id, "--file", "d.md")
			r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
			git(t, r.dir, "add", ".")
			git(t, r.dir, "commit", "-m", "spec")
			r.ok("approve", id)
			wt := filepath.Join(wtBase, strings.ToLower(id))
			test := filepath.Join(wt, "internal", "cas_test.go")
			if err := os.WriteFile(test, []byte("package a\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			r.ok("report", id, "--agent", "implementer", "--verdict", "CONTRACT_READY")
			r.ok("approve", id)
			before := git(t, r.dir, "status", "--porcelain")

			if err := os.WriteFile(test, []byte("package a // debilitada\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			dir := r.dir
			if from == "worktree" {
				dir = wt
			}
			_, _, code := (&repo{t: t, dir: dir}).hook(postBash(dir), "guard", "--post")
			if code != 2 {
				t.Fatalf("guard --post debe avisar (exit 2): %d", code)
			}
			if b, _ := os.ReadFile(test); string(b) != "package a\n" {
				t.Errorf("la prueba no se restauró en el worktree: %q", b)
			}
			if after := git(t, r.dir, "status", "--porcelain"); after != before {
				t.Errorf("el árbol principal cambió:\nantes:\n%s\ndespués:\n%s", before, after)
			}
			if _, err := os.Stat(filepath.Join(r.dir, "internal", "cas_test.go")); err == nil {
				t.Errorf("la prueba apareció en el árbol principal")
			}
		})
	}
}

// frozenWorktree deja una tarea full con su worktree y una prueba congelada.
func frozenWorktree(t *testing.T) (r *repo, id, wt, test string) {
	t.Helper()
	wtBase := testutil.TempDir(t)
	yaml := "vcs: { base_branch: dev, worktrees: true, worktree_dir: \"" + filepath.ToSlash(wtBase) + "/{id_lower}\" }\n" +
		"guard: { test_patterns: [\"*_test.go\"] }\n"
	r, _ = gitRepo(t, yaml)
	id = r.ok("task", "add", "Demo").Data["id"].(string)
	r.ok("start", id, "--lane", "full")
	if err := os.WriteFile(filepath.Join(r.dir, "d.md"), []byte("d"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.ok("approve", id, "--file", "d.md")
	r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
	git(t, r.dir, "add", ".")
	git(t, r.dir, "commit", "-m", "spec")
	r.ok("approve", id)
	wt = filepath.Join(wtBase, strings.ToLower(id))
	test = filepath.Join(wt, "internal", "cas_test.go")
	if err := os.WriteFile(test, []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.ok("report", id, "--agent", "implementer", "--verdict", "CONTRACT_READY")
	r.ok("approve", id)
	return r, id, wt, test
}

// Con el worktree registrado pero borrado, guard --post no restaura en el
// árbol principal y avisa.
func TestGuardPostWorktreeMissing(t *testing.T) {
	r, _, wt, _ := frozenWorktree(t)
	mainTest := filepath.Join(r.dir, "internal", "cas_test.go")
	if err := os.MkdirAll(filepath.Dir(mainTest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mainTest, []byte("package a // principal\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := git(t, r.dir, "status", "--porcelain")
	if err := os.RemoveAll(wt); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := r.hook(postBash(r.dir), "guard", "--post")
	if code != 2 || !strings.Contains(errOut, "no existe") {
		t.Fatalf("debe avisar (exit 2, 'no existe'): %d %q", code, errOut)
	}
	if b, _ := os.ReadFile(mainTest); string(b) != "package a // principal\n" {
		t.Errorf("el archivo del principal cambió: %q", b)
	}
	if after := git(t, r.dir, "status", "--porcelain"); after != before {
		t.Errorf("el árbol principal cambió:\nantes:\n%sdespués:\n%s", before, after)
	}
}

// Editar una prueba congelada por su ruta dentro del worktree se rechaza igual
// se corra el hook desde el principal o desde el worktree.
func TestGuardBlocksFrozenEditInWorktree(t *testing.T) {
	r, _, wt, test := frozenWorktree(t)
	for name, dir := range map[string]string{"main": r.dir, "worktree": wt} {
		_, errOut, code := (&repo{t: t, dir: dir}).hook(preToolUse(dir, "Edit", map[string]any{"file_path": test}), "guard")
		if code != 2 || !strings.Contains(errOut, "congelad") {
			t.Errorf("%s: la edición debe rechazarse: %d %q", name, code, errOut)
		}
	}
}

// Un Read de un archivo del worktree desde la sesión principal se registra con
// la ruta relativa al worktree.
func TestGuardRecordsReadInWorktree(t *testing.T) {
	r, id, wt, _ := frozenWorktree(t)
	f := filepath.Join(wt, "internal", "a.go")
	if err := os.WriteFile(f, []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := r.hook(preToolUse(r.dir, "Read", map[string]any{"file_path": f}), "guard", "--reads"); code != 0 {
		t.Fatalf("un Read no se rechaza: %d %q", code, errOut)
	}
	b, _ := os.ReadFile(filepath.Join(r.dir, ".bflow", "tasks", id, "reads-all.jsonl"))
	if !strings.Contains(string(b), `"path":"internal/a.go"`) {
		t.Errorf("falta el Read del worktree: %s", b)
	}
}
