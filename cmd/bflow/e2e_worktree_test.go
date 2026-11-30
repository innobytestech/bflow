package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

// Con vcs.worktrees la tarea vive en su propio worktree: el árbol principal no
// cambia de rama, el estado (.bflow/) es uno solo y los comandos con el ID
// trabajan sobre el worktree desde cualquier árbol.
func TestWorktreePerTask(t *testing.T) {
	wtBase := testutil.TempDir(t)
	yaml := "stack: go\nvcs: { base_branch: dev, worktrees: true, worktree_dir: \"" + filepath.ToSlash(wtBase) + "/{id_lower}\" }\n" +
		"check:\n  steps:\n    - { name: ok, run: \"go version\" }\n"
	r, _ := gitRepo(t, yaml)
	id := r.ok("task", "add", "Validación por campo").Data["id"].(string)
	r.ok("start", id, "--lane", "light")
	r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
	spec := "specs/" + id + "-validacion-por-campo/spec.md"
	if _, err := os.Stat(filepath.Join(r.dir, filepath.FromSlash(spec))); err != nil {
		t.Fatalf("la spec nace en el árbol principal: %v", err)
	}

	// Lo que haya sin commitear en el árbol principal no le estorba al worktree.
	if err := os.WriteFile(filepath.Join(r.dir, "internal", "a.go"), []byte("package a // sucio\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.ok("approve", id)
	wt := filepath.Join(wtBase, strings.ToLower(id))
	branch := "feature/" + id + "-validacion-por-campo"
	if cur := git(t, r.dir, "rev-parse", "--abbrev-ref", "HEAD"); cur != "dev" {
		t.Errorf("el árbol principal cambió a %q", cur)
	}
	if cur := git(t, wt, "rev-parse", "--abbrev-ref", "HEAD"); cur != branch {
		t.Fatalf("rama del worktree %q, want %q", cur, branch)
	}
	if last := git(t, wt, "log", "-1", "--format=%s", "--name-only"); last != "docs: "+id+" spec\n\n"+spec {
		t.Errorf("commit de la spec en el worktree:\n%s", last)
	}
	if _, err := os.Stat(filepath.Join(r.dir, filepath.FromSlash(spec))); !os.IsNotExist(err) {
		t.Errorf("la spec sin versionar no se queda en el árbol principal: %v", err)
	}
	if up := gitMaybe(wt, "rev-parse", "--abbrev-ref", branch+"@{upstream}"); up != "" {
		t.Errorf("la rama nueva no sigue a la base (un sync la empujaría a dev): %q", up)
	}

	// El agente recibe la carpeta del worktree.
	st := r.ok("status", id)
	if len(st.Next.Agents) == 0 || st.Next.Agents[0].Args["worktree"] != wt {
		t.Errorf("spawn sin worktree: %+v", st.Next.Agents)
	}

	// Desde el worktree se ve el mismo estado y la tarea activa sale de la rama.
	in := &repo{t: t, dir: wt}
	if task, _ := in.ok("status").Data["task"].(map[string]any); task["id"] != id {
		t.Errorf("tarea activa desde el worktree: %v", task)
	}

	// Trabajo en el worktree; check y DONE desde el árbol principal, sin ID: la
	// única tarea en curso es esta y sus comandos van a su worktree.
	if err := os.WriteFile(filepath.Join(wt, "internal", "b.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	specAbs := filepath.Join(wt, filepath.FromSlash(spec))
	b, _ := os.ReadFile(specAbs)
	doc := strings.Replace(string(b), "## Tasks\n", "## Tasks\n\n- [x] T1 validar RFC\n", 1)
	if err := os.WriteFile(specAbs, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, wt, "add", ".")
	git(t, wt, "commit", "-m", "feat: validación")
	head := git(t, wt, "rev-parse", "HEAD")
	if env := r.ok("check"); env.Data["sha"] != head {
		t.Errorf("el check corre sobre el worktree: sha %v, want %s", env.Data["sha"], head)
	}
	if env := r.ok("report", "--agent", "implementer", "--verdict", "DONE"); env.Data["phase"] != "quality" {
		t.Errorf("DONE verificado contra el worktree: %v", env.Data)
	}
	// Un reporte desde el worktree (la tarea sale de la rama) escribe en el
	// estado del árbol principal; el worktree nunca tiene .bflow propio.
	if env := in.ok("report", "--agent", "reviewer", "--verdict", "APPROVED"); env.Data["phase"] != "documenting" {
		t.Errorf("reviewer desde el worktree: %v", env.Data)
	}
	if _, err := os.Stat(filepath.Join(wt, ".bflow")); !os.IsNotExist(err) {
		t.Errorf("el worktree no tiene .bflow propio: %v", err)
	}
}

// gitMaybe corre git y devuelve "" si falla.
func gitMaybe(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
