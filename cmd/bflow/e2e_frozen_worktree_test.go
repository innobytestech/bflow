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
