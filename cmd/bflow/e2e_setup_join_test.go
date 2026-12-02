package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// text corre bflow en modo texto (lo que lee la persona) y devuelve salida y código.
func (r *repo) text(stdin string, args ...string) (string, int) {
	r.t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Dir = r.dir
	cmd.Stdin = strings.NewReader(stdin)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	return out.String(), code
}

const joinerYAML = `profile: acme
stack: go
agent: [claude]
shared_profile:
  tracker: {adapter: local}
  vcs: {base_branch: dev}
  agent: [claude]
`

// Quien se suma a un repo con bflow.yaml versionado y sin su perfil global
// queda listo sin teclear nada del tracker.
func TestSetupJoinerSharedProfile(t *testing.T) {
	r := setupRepo(t)
	if err := os.WriteFile(filepath.Join(r.dir, "bflow.yaml"), []byte(joinerYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "add", "bflow.yaml")
	git(t, r.dir, "commit", "-q", "-m", "chore: bflow.yaml")
	if ps, _ := r.run("profile", "list").Data["profiles"].([]any); len(ps) != 0 {
		t.Fatalf("la persona no tiene perfiles: %v", ps)
	}

	env := r.run("setup", "--yes")
	steps := setupSteps(t, env)
	if status(steps["perfil"]) != "changed" || !strings.Contains(steps["perfil"], "acme") {
		t.Errorf("el perfil se crea desde bflow.yaml: %q", steps["perfil"])
	}
	if env.Data["joined"] != true {
		t.Errorf("data.joined: %v", env.Data["joined"])
	}
	if ps, _ := r.run("profile", "list").Data["profiles"].([]any); len(ps) != 1 || ps[0] != "acme" {
		t.Errorf("perfil global guardado: %v", ps)
	}
	for _, f := range []string{".claude/settings.json", ".claude/agents/bflow-implementer.md", ".git/hooks/pre-commit"} {
		if _, err := os.Stat(filepath.Join(r.dir, filepath.FromSlash(f))); err != nil {
			t.Errorf("falta %s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("HOME"), ".claude", "skills", "bflow", "SKILL.md")); err != nil {
		t.Errorf("la skill va a la carpeta de usuario: %v", err)
	}
	if got := git(t, r.dir, "status", "--porcelain", "bflow.yaml"); got != "" {
		t.Errorf("bflow.yaml no se toca: %q", got)
	}
}

// Quien clona un repo ya configurado: setup no deja nada pendiente y lo dice.
func TestSetupJoinerNoVersionedChanges(t *testing.T) {
	first := setupRepo(t)
	first.run("setup", "--yes") // el doctor puede fallar por el arranque lento del antivirus
	git(t, first.dir, "add", "-A")
	git(t, first.dir, "commit", "-q", "-m", "chore: bflow")

	clone := filepath.Join(t.TempDir(), "clon")
	git(t, filepath.Dir(clone), "clone", "-q", first.dir, clone)
	joiner := &repo{t: t, dir: clone}

	out, _ := joiner.text("", "setup", "--yes") // el exit depende del doctor (arranque lento en Windows)
	for _, want := range []string{"sin cambios en archivos versionados", "listo: abre Claude Code y usa /bflow"} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "commitea para que el equipo") {
		t.Errorf("no hay nada que commitear:\n%s", out)
	}
	env := joiner.run("setup", "--yes")
	if env.Data["joined"] != true || env.Data["commit"] != nil {
		t.Errorf("data: %v", env.Data)
	}
	if got := git(t, clone, "status", "--porcelain"); got != "" {
		t.Errorf("el clon queda limpio: %q", got)
	}
}

// Un bflow.yaml sin commit es "soy el primero": setup se comporta como siempre.
func TestSetupNotVersionedIsFirst(t *testing.T) {
	r := setupRepo(t)
	if err := os.WriteFile(filepath.Join(r.dir, "bflow.yaml"), []byte("stack: go\nagent: [claude]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := r.run("setup", "--yes", "--no-git")
	if joined, ok := env.Data["joined"]; !ok || joined != false {
		t.Errorf("sin versionar, data.joined=false: %v", env.Data)
	}
	if env.Data["commit"] == nil {
		t.Errorf("sigue diciendo qué commitear: %v", env.Data)
	}
}
