package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

// setupRepo es un repo git sin bflow.yaml, con la carpeta de usuario aislada
// (setup instala la skill ahí).
func setupRepo(t *testing.T) *repo {
	t.Helper()
	r := newRepo(t)
	home := testutil.TempDir(t)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("BFLOW_NO_KEYRING", "1")
	t.Setenv("PATH", filepath.Dir(binary)+string(os.PathListSeparator)+os.Getenv("PATH"))
	git(t, r.dir, "init", "-q", "-b", "dev")
	git(t, r.dir, "config", "user.name", "t")
	git(t, r.dir, "config", "user.email", "t@t")
	if err := os.WriteFile(filepath.Join(r.dir, "go.mod"), []byte("module x\n\ngo 1.25\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "add", ".")
	git(t, r.dir, "commit", "-q", "-m", "inicio")
	return r
}

func setupSteps(t *testing.T, env envelope) map[string]string {
	t.Helper()
	out := map[string]string{}
	steps, _ := env.Data["steps"].([]any)
	for _, s := range steps {
		m := s.(map[string]any)
		out[m["step"].(string)] = m["status"].(string) + ": " + m["detail"].(string)
	}
	if len(out) == 0 {
		t.Fatalf("setup sin pasos: %v", env.Data)
	}
	return out
}

func status(s string) string { st, _, _ := strings.Cut(s, ":"); return st }

// Un comando deja el repo listo; repetirlo no cambia nada y repara lo que falte.
func TestSetupFromScratchAndIdempotent(t *testing.T) {
	r := setupRepo(t)
	env := r.run("setup", "--yes")
	steps := setupSteps(t, env)
	for _, want := range []string{"bflow.yaml", ".gitignore", "claude", "git hooks"} {
		if status(steps[want]) != "changed" {
			t.Errorf("primera vez, %s: %q", want, steps[want])
		}
	}
	if status(steps["doctor"]) == "" {
		t.Errorf("setup termina con doctor: %v", steps)
	}
	y, _ := os.ReadFile(filepath.Join(r.dir, "bflow.yaml"))
	if !strings.Contains(string(y), "claude") {
		t.Errorf("sin herramienta detectada, --yes elige claude:\n%s", y)
	}
	for _, f := range []string{".claude/settings.json", ".claude/agents/bflow-implementer.md", ".git/hooks/pre-commit"} {
		if _, err := os.Stat(filepath.Join(r.dir, filepath.FromSlash(f))); err != nil {
			t.Errorf("falta %s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("HOME"), ".claude", "skills", "bflow", "SKILL.md")); err != nil {
		t.Errorf("la skill va a la carpeta de usuario: %v", err)
	}
	if gi, _ := os.ReadFile(filepath.Join(r.dir, ".gitignore")); !strings.Contains(string(gi), ".bflow/") {
		t.Errorf(".gitignore: %q", gi)
	}
	pending := strings.Join(toStrings(env.Data["commit"]), " ")
	for _, f := range []string{"bflow.yaml", ".gitignore", ".claude/settings.json", ".claude/agents/bflow-implementer.md"} {
		if !strings.Contains(pending, f) {
			t.Errorf("setup dice qué commitear (%s): %s", f, pending)
		}
	}

	// Otra vez: nada cambia.
	git(t, r.dir, "add", "bflow.yaml", ".gitignore", ".claude")
	git(t, r.dir, "commit", "-q", "-m", "chore: bflow")
	again := r.run("setup", "--yes")
	for step, s := range setupSteps(t, again) {
		if status(s) == "changed" {
			t.Errorf("la segunda vez %s cambió: %s", step, s)
		}
	}
	if p := toStrings(again.Data["commit"]); len(p) != 0 {
		t.Errorf("la segunda vez no hay nada que commitear: %v", p)
	}

	// Un agente borrado (o viejo, tras bflow update) vuelve.
	agent := filepath.Join(r.dir, ".claude", "agents", "bflow-implementer.md")
	if err := os.Remove(agent); err != nil {
		t.Fatal(err)
	}
	fixed := setupSteps(t, r.run("setup", "--yes"))
	if status(fixed["claude"]) != "changed" {
		t.Errorf("repara el agente: %q", fixed["claude"])
	}
	if _, err := os.Stat(agent); err != nil {
		t.Errorf("el agente no volvió: %v", err)
	}
}

// Sin --yes, setup pregunta; las respuestas por un pipe llegan a cada comando
// encadenado (init) sin que uno se coma las del otro.
func TestSetupInteractiveWithoutAdapter(t *testing.T) {
	r := setupRepo(t)
	// 4 = otra herramienta (sin adaptador); el resto, lo que init proponga.
	env := r.runStdin("4\n\n\nmain\n\n\n", "setup", "--no-git") // init: idioma por defecto, tracker por defecto, base main (no la propuesta)
	steps := setupSteps(t, env)
	if status(steps["bflow.yaml"]) != "changed" || status(steps["git hooks"]) != "skip" {
		t.Errorf("pasos: %v", steps)
	}
	if !strings.Contains(steps["agentes"], "bflow prompt leader") {
		t.Errorf("sin adaptador apunta al protocolo universal: %q", steps["agentes"])
	}
	if _, ok := steps["claude"]; ok {
		t.Errorf("sin agent: no instala Claude: %v", steps)
	}
	if _, err := os.Stat(filepath.Join(r.dir, ".git", "hooks", "pre-commit")); err == nil {
		t.Error("--no-git no instala los hooks")
	}
	y, _ := os.ReadFile(filepath.Join(r.dir, "bflow.yaml"))
	if strings.Contains(string(y), "agent:") {
		t.Errorf("otra herramienta: bflow.yaml sin agent:\n%s", y)
	}
	if !strings.Contains(string(y), "base_branch: main") {
		t.Errorf("la respuesta para init llegó por el mismo stdin:\n%s", y)
	}

	if env := r.run("setup", "--dry-run"); env.OK || env.Code != "usage" {
		t.Errorf("setup --dry-run se rechaza y apunta a doctor: %s %v", env.Code, env.Data)
	}
}

// Con GitHub, setup ve si hay token; sin token ni gh autenticado avisa qué correr.
func TestSetupGitHubCredentials(t *testing.T) {
	r := setupRepo(t)
	t.Setenv("GH_CONFIG_DIR", testutil.TempDir(t)) // gh sin sesión: nunca el token real
	r.writeConfig("stack: go\nagent: [claude]\nvcs: { host: github, repo: acme/app, base_branch: dev }\n")

	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	if s := setupSteps(t, r.run("setup", "--yes", "--no-git"))["github"]; status(s) != "warn" || !strings.Contains(s, "bflow connect github") {
		t.Errorf("sin token: %q", s)
	}
	t.Setenv("GH_TOKEN", "tok")
	if s := setupSteps(t, r.run("setup", "--yes", "--no-git"))["github"]; status(s) != "ok" {
		t.Errorf("con GH_TOKEN: %q", s)
	}
}
