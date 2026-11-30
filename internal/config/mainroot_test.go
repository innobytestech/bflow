package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// En un worktree enlazado .bflow/ vive en el árbol principal: todos los
// worktrees del repo comparten un solo estado.
func TestMainRootOfLinkedWorktree(t *testing.T) {
	base := testutil.TempDir(t)
	main := filepath.Join(base, "app")
	wt := filepath.Join(base, "app-x1")
	if err := os.MkdirAll(main, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, main, "init", "-b", "dev")
	if err := os.WriteFile(filepath.Join(main, "bflow.yaml"), []byte("stack: go\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, main, "add", ".")
	gitIn(t, main, "commit", "-m", "inicio")
	gitIn(t, main, "worktree", "add", "-b", "feature/x", wt)

	same := func(a, b string) bool {
		ea, _ := filepath.EvalSymlinks(a)
		eb, _ := filepath.EvalSymlinks(b)
		return strings.EqualFold(filepath.Clean(ea), filepath.Clean(eb))
	}
	if got := MainRoot(wt); !same(got, main) {
		t.Errorf("MainRoot(worktree) = %q, want %q", got, main)
	}
	if got := MainRoot(main); !same(got, main) {
		t.Errorf("MainRoot(principal) = %q, want %q", got, main)
	}
	c, err := Load(filepath.Join(wt))
	if err != nil {
		t.Fatal(err)
	}
	if !same(c.Root, wt) || !same(c.StateDir(), main) {
		t.Errorf("Load en el worktree: Root=%q StateDir=%q", c.Root, c.StateDir())
	}

	// Un .git que no es de worktree (sin commondir: submódulo) no cambia la raíz.
	sub := filepath.Join(base, "sub")
	if err := os.MkdirAll(filepath.Join(base, "modules", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, ".git"), []byte("gitdir: ../modules/sub\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := MainRoot(sub); got != sub {
		t.Errorf("MainRoot(submódulo) = %q, want %q", got, sub)
	}
}
