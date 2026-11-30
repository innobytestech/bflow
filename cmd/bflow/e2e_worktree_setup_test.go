package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

func approveInWorktree(t *testing.T, extra string, prepare func(dir string)) (r *repo, wt string, warns string) {
	t.Helper()
	wtBase := testutil.TempDir(t)
	yaml := "stack: go\nvcs: { base_branch: dev, worktrees: true, worktree_dir: \"" + filepath.ToSlash(wtBase) + "/{id_lower}\"" + extra + " }\n"
	r, _ = gitRepo(t, yaml)
	prepare(r.dir)
	id := r.ok("task", "add", "Demo").Data["id"].(string)
	r.ok("start", id, "--lane", "light")
	r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
	env := r.ok("approve", id)
	return r, filepath.Join(wtBase, strings.ToLower(id)), fmt.Sprint(env.Data["warnings"])
}

func put(t *testing.T, dir, rel, s string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Lo que git no trae (.env, certificados) se copia y el setup corre dentro del
// worktree nuevo.
func TestWorktreeCopyAndSetup(t *testing.T) {
	_, wt, warns := approveInWorktree(t, `, worktree_copy: [".env", "certs"], worktree_setup: "git branch --show-current > setup.txt"`, func(dir string) {
		put(t, dir, ".env", "DB=local\n")
		put(t, dir, "certs/dev.pem", "cert\n")
	})
	if b, _ := os.ReadFile(filepath.Join(wt, ".env")); string(b) != "DB=local\n" {
		t.Errorf(".env en el worktree: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(wt, "certs", "dev.pem")); string(b) != "cert\n" {
		t.Errorf("certs/ en el worktree: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(wt, "setup.txt")); !strings.HasPrefix(strings.TrimSpace(string(b)), "feature/") {
		t.Errorf("el setup corre dentro del worktree: %q", b)
	}
	if !strings.Contains(warns, "copiado al worktree") || !strings.Contains(warns, "worktree_setup") {
		t.Errorf("avisos: %s", warns)
	}
}

// Sin configuración, bflow avisa de lo que se nota que falta; un setup que
// falla avisa y no aborta (la rama ya existe).
func TestWorktreeWarnsWhatIsMissing(t *testing.T) {
	_, wt, warns := approveInWorktree(t, "", func(dir string) {
		put(t, dir, ".env.local", "X=1\n")
		put(t, dir, "node_modules/x/index.js", "")
	})
	if !strings.Contains(warns, ".env.local") || !strings.Contains(warns, "node_modules") {
		t.Errorf("avisa de .env.local y node_modules: %s", warns)
	}
	if _, err := os.Stat(filepath.Join(wt, ".env.local")); !os.IsNotExist(err) {
		t.Errorf("sin worktree_copy no se copia nada: %v", err)
	}

	_, wt, warns = approveInWorktree(t, `, worktree_setup: "git no-existe-este-comando"`, func(string) {})
	if !strings.Contains(warns, "falló con código") || !strings.Contains(warns, "córrelo a mano") {
		t.Errorf("setup fallido: %s", warns)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Errorf("el worktree queda aunque el setup falle: %v", err)
	}
}
