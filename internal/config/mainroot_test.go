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

// El ejemplo de share en la documentación carga tal cual.
func TestShareConfigFromDocs(t *testing.T) {
	dir := testutil.TempDir(t)
	t.Setenv("BFLOW_CONFIG_HOME", testutil.TempDir(t))
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "es", "configuracion.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(doc)
	i := strings.Index(s, "```yaml\nshare:")
	if i < 0 {
		t.Fatal("no está el ejemplo de share")
	}
	block := s[i+len("```yaml\n"):]
	block = block[:strings.Index(block, "```")]
	if err := os.WriteFile(filepath.Join(dir, "bflow.yaml"), []byte("stack: go\n"+block), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Share.Redact) != 1 || c.Share.Redact[0] != `\b[A-Z]{4}\d{6}[A-Z0-9]{3}\b` || len(c.Share.Exclude) != 1 {
		t.Errorf("share: %+v", c.Share)
	}
	if err := os.WriteFile(filepath.Join(dir, "bflow.yaml"), []byte("stack: go\nshare: { redact: ['('] }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "share.redact") {
		t.Errorf("una expresión rota no valida: %v", err)
	}
}

// worktree_copy solo copia dentro del repo: una ruta afuera sacaría archivos
// ajenos al worktree (o escribiría fuera de él).
func TestWorktreeCopyStaysInRepo(t *testing.T) {
	t.Setenv("BFLOW_CONFIG_HOME", testutil.TempDir(t))
	for yaml, ok := range map[string]bool{
		`[.env, "certs/*.pem"]`: true,
		`["../otro/.env"]`:      false,
		`["/etc/passwd"]`:       false,
	} {
		dir := testutil.TempDir(t)
		if err := os.WriteFile(filepath.Join(dir, "bflow.yaml"), []byte("stack: go\nvcs: { worktree_copy: "+yaml+" }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := Load(dir)
		if (err == nil) != ok {
			t.Errorf("worktree_copy %s: err=%v, ¿válido?=%v", yaml, err, ok)
		}
	}
}
