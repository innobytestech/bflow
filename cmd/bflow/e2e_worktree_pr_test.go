package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

// Con worktrees, todo el carril hasta el PR y el merge se maneja desde el árbol
// principal: el push y el PR salen de la rama del worktree, lo sin commitear de
// la spec (en el worktree) llega al PR, y al mergear el worktree se quita.
func TestWorktreeThroughPRAndMerge(t *testing.T) {
	gh := &ghFake{prs: map[int]map[string]any{}}
	srv := httptest.NewServer(gh)
	defer srv.Close()
	t.Setenv("GH_TOKEN", "tok")
	wtBase := testutil.TempDir(t)
	r, remote := gitRepo(t, "stack: go\nvcs: { host: github, repo: acme/app, base_branch: dev, api_url: "+srv.URL+
		", worktrees: true, worktree_dir: \""+filepath.ToSlash(wtBase)+"/{id_lower}\" }\n")

	id := r.ok("task", "add", "Validación por campo").Data["id"].(string)
	r.ok("start", id, "--lane", "light")
	r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
	r.ok("approve", id)
	wt := filepath.Join(wtBase, strings.ToLower(id))
	branch := "feature/" + id + "-validacion-por-campo"
	if cur := git(t, wt, "rev-parse", "--abbrev-ref", "HEAD"); cur != branch {
		t.Fatalf("rama del worktree %q", cur)
	}

	// El implementer trabaja en el worktree y marca las tareas de la spec sin commitearla.
	if err := os.WriteFile(filepath.Join(wt, "internal", "b.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, wt, "add", "internal")
	git(t, wt, "commit", "-m", "feat: validación")
	spec := filepath.Join(wt, "specs", id+"-validacion-por-campo", "spec.md")
	b, err := os.ReadFile(spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(spec, []byte(strings.Replace(string(b), "## Tasks\n", "## Tasks\n\n- [x] T1 validar RFC\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}

	// Todo desde el árbol principal y con ID (TestWorktreePerTask cubre sin ID).
	r.ok("report", id, "--agent", "implementer", "--verdict", "DONE")
	r.ok("report", id, "--agent", "reviewer", "--verdict", "APPROVED")
	mem := filepath.Join(wt, "specs", id+"-validacion-por-campo", "memory.md")
	if err := os.WriteFile(mem, []byte("## Trampas\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, wt, "add", mem)
	git(t, wt, "commit", "-m", "memoria")
	r.ok("report", id, "--agent", "documenter", "--verdict", "DONE")
	r.ok("approve", id, "--gate", "questions")
	env := r.ok("approve", id, "--gate", "walkthrough")
	if pr, _ := env.Data["pr"].(map[string]any); pr == nil || gh.get(41, "head") == nil {
		t.Fatalf("PR: %v", env.Data)
	}
	if head, _ := gh.get(41, "head").(string); !strings.Contains(head, branch) {
		t.Errorf("el PR sale de la rama del worktree: %v", head)
	}
	if log := git(t, remote, "log", branch, "--format=%s"); !strings.Contains(log, "feat: validación") || !strings.Contains(log, "docs: "+id+" actualiza la spec") {
		t.Errorf("commits del worktree en el remoto:\n%s", log)
	}
	if cur := git(t, r.dir, "rev-parse", "--abbrev-ref", "HEAD"); cur != "dev" {
		t.Errorf("el árbol principal sigue en dev: %q", cur)
	}

	// Merge en GitHub → panel cierra la tarea y quita el worktree limpio.
	gh.mu.Lock()
	gh.prs[41]["state"], gh.prs[41]["merged"] = "closed", true
	gh.mu.Unlock()
	if closed, _ := r.ok("panel").Data["closed"].([]any); len(closed) != 1 || closed[0] != id {
		t.Fatalf("panel no cerró %s", id)
	}
	if ph := r.ok("status", id).Data["task"].(map[string]any)["phase"]; ph != "done" {
		t.Errorf("fase %v", ph)
	}
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("el worktree limpio se quita al mergear: %v", err)
	}
	if strings.Contains(git(t, r.dir, "worktree", "list"), wt) {
		t.Error("git todavía lista el worktree")
	}
}
