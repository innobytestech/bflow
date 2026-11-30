package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// share push publica .bflow/ en refs/bflow/<persona> sin secretos ni salidas
// de pruebas; --dry-run solo lista.
func TestSharePush(t *testing.T) {
	r, remote := gitRepo(t, "stack: go\nvcs: { base_branch: dev, remote: origin }\nshare: { redact: [\"CLIENTE-[0-9]+\"] }\n")
	id := r.ok("task", "add", "Demo").Data["id"].(string)
	r.ok("start", id, "--lane", "hotfix")
	task := filepath.Join(r.dir, ".bflow", "tasks", id)
	if err := os.WriteFile(filepath.Join(task, "decisions.md"), []byte("usa postgres://app:hunter2@db/x para CLIENTE-42\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(task, "check.md"), []byte("salida con secretos"), 0o644); err != nil {
		t.Fatal(err)
	}

	dry := r.ok("share", "push", "--dry-run")
	if dry.Code != "share_dry_run" || dry.Data["redacted"].(float64) < 2 {
		t.Fatalf("dry-run: %v", dry.Data)
	}
	if out := git(t, r.dir, "ls-remote", remote, "refs/bflow/*"); out != "" {
		t.Fatalf("dry-run no publica: %s", out)
	}

	pub := r.ok("share", "push")
	if pub.Data["ref"] != "refs/bflow/dev" {
		t.Fatalf("ref: %v", pub.Data)
	}
	if out := git(t, r.dir, "ls-remote", remote, "refs/bflow/dev"); !strings.Contains(out, pub.Data["commit"].(string)) {
		t.Fatalf("el remoto tiene la ref: %q", out)
	}
	dec := git(t, r.dir, "show", "refs/bflow/dev:tasks/"+id+"/decisions.md")
	if strings.Contains(dec, "hunter2") || strings.Contains(dec, "CLIENTE-42") || !strings.Contains(dec, "postgres://app:[REDACTED]@db/x") {
		t.Errorf("decisions publicado: %q", dec)
	}
	if tree := git(t, r.dir, "ls-tree", "-r", "--name-only", "refs/bflow/dev"); strings.Contains(tree, "check.md") || !strings.Contains(tree, "tasks/"+id+"/state.json") {
		t.Errorf("árbol publicado:\n%s", tree)
	}
}

// share pull trae el estado de los demás y stats --team los resume por persona.
func TestSharePullTeamStats(t *testing.T) {
	r, remote := gitRepo(t, "stack: go\nvcs: { base_branch: dev, remote: origin }\n")
	bob := &repo{t: t, dir: filepath.Join(filepath.Dir(remote), "bob")}
	git(t, filepath.Dir(remote), "clone", remote, bob.dir)
	git(t, bob.dir, "config", "user.name", "t")
	git(t, bob.dir, "config", "user.email", "t@t")

	t.Setenv("BFLOW_USER", "Bob Pérez")
	id := bob.ok("task", "add", "De bob").Data["id"].(string)
	bob.ok("start", id, "--lane", "hotfix")
	bob.ok("share", "push")

	t.Setenv("BFLOW_USER", "dev")
	if env := r.ok("stats", "--team"); len(env.Data["people"].([]any)) != 1 {
		t.Fatalf("antes del pull solo yo: %v", env.Data)
	}
	pull := r.ok("share", "pull")
	if people := pull.Data["people"].([]any); len(people) != 1 || people[0] != "bob-perez" {
		t.Fatalf("pull: %v", pull.Data)
	}
	env := r.ok("stats", "--team")
	people := env.Data["people"].([]any)
	if len(people) != 2 {
		t.Fatalf("stats --team: %v", env.Data)
	}
	b := people[1].(map[string]any)
	if b["person"] != "bob-perez" || b["tasks"].(float64) != 1 {
		t.Errorf("fila de bob: %v", b)
	}
	if _, err := os.Stat(filepath.Join(r.dir, ".bflow", "team", "bob-perez", "tasks", id, "state.json")); err != nil {
		t.Errorf("materializado en .bflow/team: %v", err)
	}
	// Lo del equipo nunca se vuelve a publicar como propio.
	r.ok("share", "push")
	if tree := git(t, r.dir, "ls-tree", "-r", "--name-only", "refs/bflow/dev"); strings.Contains(tree, "team/") {
		t.Errorf("el estado del equipo se republicó:\n%s", tree)
	}
}
