package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Un archivo versionado y modificado sale primero en git status como " M ruta":
// el espacio inicial es parte del formato y no puede comerse la ruta.
func TestUncommittedKeepsFirstPath(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(p, s string) {
		t.Helper()
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")
	write(".claude/agents/a.md", "a\n")
	write("bflow.yaml", "stack: go\n")
	git("add", ".")
	git("commit", "-q", "-m", "init")

	write(".claude/agents/a.md", "b\n")
	write("AGENTS.md", "nuevo\n")
	write("otro.txt", "no lo gestiona setup\n")

	got := uncommitted(dir)
	want := []string{".claude/agents/a.md", "AGENTS.md"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("uncommitted = %q, quiero %q", got, want)
	}
}

func TestSetupEnvelopeJoinedWarnDoctorIsReady(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	c := &Ctx{Env: &Env{Dir: dir}}
	steps := []setupStep{{Step: "doctor", Status: "warn", Detail: "arranque lento"}}
	env := setupEnvelope(c, steps, true, []string{"claude"})
	if env.ExitCode() != 0 || !strings.Contains(env.Text, "sin cambios en archivos versionados") || !strings.Contains(env.Text, "listo:") {
		t.Errorf("un warn del doctor no impide el listo: %q", env.Text)
	}
}
