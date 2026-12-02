package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func has(p string) bool { _, err := os.Stat(p); return err == nil }

// configuredRepo deja un repo con lo que la persona ya tenía (settings, AGENTS.md, .gitignore, un hook
// de git) y corre setup encima.
func configuredRepo(t *testing.T) (r *repo, userHook string) {
	t.Helper()
	r = setupRepo(t)
	write(t, filepath.Join(r.dir, ".claude", "settings.json"), "{\n  \"model\": \"opus\"\n}\n")
	write(t, filepath.Join(r.dir, "AGENTS.md"), "# Mi proyecto\n\nreglas mías\n")
	write(t, filepath.Join(r.dir, ".gitignore"), "node_modules/\n")
	userHook = "#!/bin/sh\necho hook del usuario\n"
	write(t, filepath.Join(r.dir, ".git", "hooks", "pre-commit"), userHook)
	git(t, r.dir, "add", "-A")
	git(t, r.dir, "commit", "-q", "-m", "chore: base")
	r.run("setup", "--yes") // el doctor puede fallar por el arranque lento del antivirus
	write(t, filepath.Join(r.dir, ".bflow", "tasks", "X", "state.json"), "{}")
	if !has(filepath.Join(r.dir, ".git", "hooks", "pre-commit.pre-bflow")) {
		t.Fatal("setup debía guardar el hook del usuario como pre-commit.pre-bflow")
	}
	return r, userHook
}

func reposJSON() string {
	b, _ := os.ReadFile(filepath.Join(os.Getenv("BFLOW_CONFIG_HOME"), "repos.json"))
	return string(b)
}

func TestUninstallRepo(t *testing.T) {
	r, userHook := configuredRepo(t)
	if !strings.Contains(reposJSON(), filepath.Base(r.dir)) {
		t.Fatalf("setup recuerda el repo: %s", reposJSON())
	}

	out, code := r.text("n\n", "uninstall", "--repo")
	if code == 0 || !has(filepath.Join(r.dir, "bflow.yaml")) {
		t.Fatalf("con n no se borra nada: %d\n%s", code, out)
	}
	env := r.ok("uninstall", "--repo", "--yes")
	if env.Code != "uninstalled" {
		t.Errorf("código: %s", env.Code)
	}
	for _, gone := range []string{"bflow.yaml", ".claude/agents/bflow-implementer.md"} {
		if has(filepath.Join(r.dir, filepath.FromSlash(gone))) {
			t.Errorf("%s debe borrarse", gone)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(r.dir, ".claude", "settings.json")); !strings.Contains(string(b), `"model": "opus"`) ||
		strings.Contains(string(b), "bflow") {
		t.Errorf("settings.json conserva lo del usuario y pierde lo de bflow:\n%s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(r.dir, "AGENTS.md")); !strings.Contains(string(b), "reglas mías") || strings.Contains(string(b), "bflow:inicio") {
		t.Errorf("AGENTS.md conserva lo del usuario y pierde el bloque:\n%s", b)
	}
	hook := filepath.Join(r.dir, ".git", "hooks", "pre-commit")
	if b, _ := os.ReadFile(hook); string(b) != userHook || has(hook+".pre-bflow") {
		t.Errorf("el hook del usuario vuelve a su lugar: %q", b)
	}
	if !has(filepath.Join(r.dir, ".bflow", "tasks", "X", "state.json")) {
		t.Error("sin --purge se conserva .bflow/")
	}
	if b, _ := os.ReadFile(filepath.Join(r.dir, ".gitignore")); !strings.Contains(string(b), ".bflow/") {
		t.Errorf("sin --purge se conserva la línea de .gitignore:\n%s", b)
	}
	if strings.Contains(reposJSON(), filepath.Base(r.dir)) {
		t.Errorf("el repo sale de repos.json: %s", reposJSON())
	}
	if out, code := r.text("", "uninstall", "--repo", "--yes"); code != 0 || !strings.Contains(out, "nada que quitar") {
		t.Errorf("repetirlo: %d\n%s", code, out)
	}
}

func TestUninstallRepoPurge(t *testing.T) {
	r, _ := configuredRepo(t)
	r.ok("uninstall", "--repo", "--purge", "--yes")
	if has(filepath.Join(r.dir, ".bflow")) {
		t.Error("--purge borra .bflow/")
	}
	b, _ := os.ReadFile(filepath.Join(r.dir, ".gitignore"))
	if !strings.Contains(string(b), "node_modules/") || strings.Contains(string(b), ".bflow/") || strings.Contains(string(b), "estado local de bflow") {
		t.Errorf("--purge quita solo las dos líneas de bflow de .gitignore:\n%s", b)
	}
	if !has(filepath.Join(r.dir, "go.mod")) {
		t.Error("el código del repo no se toca")
	}
}

func TestUninstallMachine(t *testing.T) {
	r := setupRepo(t)
	home := os.Getenv("HOME")
	r.ok("profile", "add", "acme", "--tracker", "plane", "--url", "https://plane.acme.dev", "--workspace", "w")
	write(t, filepath.Join(r.dir, "bflow.yaml"), "stack: go\nagent: [claude]\ntracker: { adapter: plane, url: \"http://127.0.0.1:1\", workspace: w, project: P }\n")
	r.run("setup", "--yes", "--no-git")
	opencodeCmd := filepath.Join(home, ".config", "opencode", "commands", "bflow.md")
	write(t, opencodeCmd, "comando")
	otherSkill := filepath.Join(home, ".claude", "skills", "otra", "SKILL.md")
	write(t, otherSkill, "no es de bflow")
	skill := filepath.Join(home, ".claude", "skills", "bflow")
	cfg := os.Getenv("BFLOW_CONFIG_HOME")
	if !has(skill) || !has(cfg) {
		t.Fatalf("preparación: skill %v config %v", has(skill), has(cfg))
	}

	out, code := r.text("", "uninstall", "--machine", "--dry-run")
	if code != 0 {
		t.Fatalf("dry-run: %d\n%s", code, out)
	}
	for _, want := range []string{skill, opencodeCmd, cfg, "plane:plane.acme.dev", "plane:127.0.0.1:1", binary} {
		if !strings.Contains(strings.ToLower(out), strings.ToLower(want)) {
			t.Errorf("la lista dice %q:\n%s", want, out)
		}
	}
	if !has(skill) || !has(cfg) {
		t.Fatal("--dry-run no borra nada")
	}

	env := r.ok("uninstall", "--machine", "--yes")
	if env.Code != "uninstalled" {
		t.Errorf("código: %s", env.Code)
	}
	for _, gone := range []string{skill, opencodeCmd, cfg} {
		if has(gone) {
			t.Errorf("debe borrarse %s", gone)
		}
	}
	if !has(otherSkill) {
		t.Error("las skills de otras herramientas se quedan")
	}
	if !has(binary) {
		t.Error("el binario no se borra")
	}
	if !has(filepath.Join(r.dir, "bflow.yaml")) {
		t.Error("--machine no toca el repo")
	}
}
