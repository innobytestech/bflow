package cli

import (
	"os/exec"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/tracker/trackertest"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestSetupMissingProfileYesFails(t *testing.T) {
	env := ghEnv(t, "profile: acme\n", trackertest.NewMemory())
	t.Setenv("BFLOW_PROFILE", "")
	gitIn(t, env.Dir, "init", "-q")
	code, out, raw := runJSON(t, env, "setup", "--yes", "--no-git")
	if code == 0 || out["code"] != "profile_missing" {
		t.Fatalf("sin perfil ni shared_profile, --yes falla: %d %s", code, raw)
	}
	for _, want := range []string{"bflow profile import <archivo>", "bflow profile add <p>"} {
		if !strings.Contains(raw, want) {
			t.Errorf("el error debe decir %q: %s", want, raw)
		}
	}
	if ps, _ := config.LoadProfiles(); len(ps) != 0 {
		t.Errorf("no inventa un perfil: %v", ps)
	}
}

func TestVersioned(t *testing.T) {
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	writeIn(t, dir, "bflow.yaml", "stack: go\n")
	if versioned(dir, "bflow.yaml") {
		t.Error("un bflow.yaml sin commit no está versionado")
	}
	gitIn(t, dir, "add", "bflow.yaml")
	if !versioned(dir, "bflow.yaml") {
		t.Error("tras git add está versionado")
	}
	if versioned(dir, "otro.yaml") {
		t.Error("un archivo que no existe no está versionado")
	}
	if versioned(t.TempDir(), "bflow.yaml") {
		t.Error("sin git no hay versionado")
	}
}
