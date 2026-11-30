package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitTry corre git y devuelve la salida combinada y si falló.
func gitTry(dir string, args ...string) (string, bool) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	return string(out), err != nil
}

// bflow install git pone el guard en los hooks de git: vale para cualquier
// herramienta (y persona) que commitee, con o sin adaptador.
func TestGitHooksGuard(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(binary)+string(os.PathListSeparator)+os.Getenv("PATH"))
	r, _ := gitRepo(t, "stack: go\nvcs: { base_branch: dev, protected_branches: [main, dev] }\nguard: { forbid_coauthor: true }\n")
	hooks := filepath.Join(r.dir, ".git", "hooks")
	old := filepath.Join(r.dir, "viejo-corrio")
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\ntouch \""+filepath.ToSlash(old)+"\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	inst := r.ok("install", "git")
	if ch := inst.Data["chained"].([]any); len(ch) != 1 || ch[0] != "pre-commit" {
		t.Fatalf("el hook ajeno se encadena: %v", inst.Data)
	}
	if again, _ := r.ok("install", "git").Data["chained"].([]any); len(again) != 0 {
		t.Errorf("reinstalar no vuelve a encadenar: %v", again)
	}

	id := r.ok("task", "add", "Demo").Data["id"].(string)
	r.ok("start", id, "--lane", "hotfix") // hotfix: rama creada y fase implementing
	write := func(rel, s string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(r.dir, filepath.FromSlash(rel)), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rejects := func(what, reason string, args ...string) {
		t.Helper()
		out, failed := gitTry(r.dir, args...)
		if !failed || !strings.Contains(out, "bflow guard: ") || !strings.Contains(out, reason) {
			t.Errorf("%s: git %v debía rechazarse por %q:\n%s", what, args, reason, out)
		}
	}

	write("internal/c.go", "package a\n")
	git(t, r.dir, "add", "internal/c.go")
	rejects("Co-Authored-By", "Co-Authored-By", "commit", "-m", "feat: c\n\nCo-Authored-By: Bot <b@b>")
	git(t, r.dir, "commit", "-m", "feat: c")
	if _, err := os.Stat(old); err != nil {
		t.Errorf("el hook anterior siguió corriendo: %v", err)
	}

	_ = os.Remove(old)
	git(t, r.dir, "add", "-f", ".bflow/tasks/"+id+"/state.json")
	rejects(".bflow forzado", "es estado de bflow", "commit", "-m", "x")
	if _, err := os.Stat(old); err == nil {
		t.Error("si el nuestro rechaza, el hook anterior no corre")
	}
	git(t, r.dir, "rm", "-q", "--cached", ".bflow/tasks/"+id+"/state.json")

	write(".env", "DB_PASSWORD=x\n")
	git(t, r.dir, "add", "-f", ".env")
	rejects(".env", "puede tener secretos", "commit", "-m", "x")
	git(t, r.dir, "rm", "-q", "--cached", ".env")

	// Prueba congelada de la tarea activa (la de la rama).
	write("internal/a_test.go", "package a\n")
	git(t, r.dir, "add", "internal/a_test.go")
	git(t, r.dir, "commit", "-m", "test: a")
	write(".bflow/tasks/"+id+"/frozen-tests.json", `{"internal/a_test.go":"h"}`)
	write("internal/a_test.go", "package a\n// cambio\n")
	git(t, r.dir, "add", "internal/a_test.go")
	rejects("prueba congelada", "prueba congelada", "commit", "-m", "x")
	write(".bflow/tasks/"+id+"/frozen-tests.json", `{"internal/a_test.go":"allow"}`)
	git(t, r.dir, "commit", "-m", "test: aceptado con freeze --allow")

	// En otra rama, la tarea no está activa: sus pruebas congeladas no aplican
	// aunque sea la única en curso.
	branch := git(t, r.dir, "rev-parse", "--abbrev-ref", "HEAD")
	write(".bflow/tasks/"+id+"/frozen-tests.json", `{"internal/a_test.go":"h"}`)
	git(t, r.dir, "checkout", "-q", "-b", "otra")
	write("internal/a_test.go", "package a\n// otra rama\n")
	git(t, r.dir, "add", "internal/a_test.go")
	git(t, r.dir, "commit", "-m", "test: en otra rama")
	git(t, r.dir, "checkout", "-q", branch)

	rejects("push a dev", "no se empuja a dev", "push", "origin", "HEAD:dev")
	git(t, r.dir, "push", "origin", branch)
	git(t, r.dir, "commit", "--amend", "-m", "test: reescrito")
	rejects("push forzado", "push forzado", "push", "-f", "origin", branch)
}

// Con core.hooksPath, los hooks van a esa carpeta (la que git corre) y el que
// había se encadena; si la carpeta es de husky, avisa que husky la reescribe.
func TestGitHooksRespectHooksPath(t *testing.T) {
	t.Setenv("PATH", filepath.Dir(binary)+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, hp := range []string{"githooks", ".husky/_"} {
		t.Run(hp, func(t *testing.T) {
			r, _ := gitRepo(t, "stack: go\nvcs: { base_branch: dev, protected_branches: [main, dev] }\nguard: { forbid_coauthor: true }\n")
			git(t, r.dir, "config", "core.hooksPath", hp)
			dir := filepath.Join(r.dir, filepath.FromSlash(hp))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			old := filepath.Join(r.dir, "suyo-corrio")
			if err := os.WriteFile(filepath.Join(dir, "commit-msg"), []byte("#!/bin/sh\ntouch \""+filepath.ToSlash(old)+"\"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			inst := r.ok("install", "git")
			if _, err := os.Stat(filepath.Join(r.dir, ".git", "hooks", "pre-commit")); err == nil {
				t.Error("no instala en .git/hooks si core.hooksPath apunta a otra carpeta")
			}
			warns := strings.Join(toStrings(inst.Data["warnings"]), " ")
			if husky := strings.HasPrefix(hp, ".husky"); husky != strings.Contains(warns, "husky reescribe") {
				t.Errorf("aviso de husky en %s: %q", hp, warns)
			}
			if err := os.WriteFile(filepath.Join(r.dir, "x.txt"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			git(t, r.dir, "add", "x.txt")
			if out, failed := gitTry(r.dir, "commit", "-m", "x\n\nCo-Authored-By: B <b@b>"); !failed || !strings.Contains(out, "Co-Authored-By") {
				t.Errorf("el guard corre desde %s:\n%s", hp, out)
			}
			git(t, r.dir, "commit", "-m", "x")
			if _, err := os.Stat(old); err != nil {
				t.Errorf("el hook que había en %s sigue corriendo: %v", hp, err)
			}
		})
	}
}

func toStrings(v any) []string {
	var out []string
	l, _ := v.([]any)
	for _, x := range l {
		out = append(out, fmt.Sprint(x))
	}
	return out
}
