package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

func warningsText(env envelope) string {
	return fmt.Sprint(env.Data["warnings"])
}

// Cerrar una tarea con worktree real (ruta con espacios incluida) lo quita: al
// retirarla (drop) limpio desaparece la carpeta y git deja de listarlo; con
// cambios sin commitear se queda, con aviso, y la tarea se cierra igual.
func TestE2EWorktreeCleanupOnClose(t *testing.T) {
	wtBase := filepath.Join(testutil.TempDir(t), "mis worktrees")
	r, _ := gitRepo(t, "stack: go\nvcs: { base_branch: dev, worktrees: true, worktree_dir: \""+filepath.ToSlash(wtBase)+"/{id_lower}\" }\n")

	startTask := func(title string) (id, wt string) {
		id = r.ok("task", "add", title).Data["id"].(string)
		r.ok("start", id, "--lane", "light")
		r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
		r.ok("approve", id)
		wt = filepath.Join(wtBase, strings.ToLower(id))
		if _, err := os.Stat(wt); err != nil {
			t.Fatalf("el worktree de %s debe existir: %v", id, err)
		}
		return id, wt
	}

	// Limpio: se quita entero, con su carpeta, y el árbol principal no se toca.
	id1, wt1 := startTask("Primera")
	env := r.ok("drop", id1, "--note", "ya no")
	if _, err := os.Stat(wt1); !os.IsNotExist(err) {
		t.Errorf("el worktree limpio se borra al retirar la tarea: %v", err)
	}
	if strings.Contains(git(t, r.dir, "worktree", "list"), strings.ToLower(id1)) {
		t.Error("git todavía lista el worktree")
	}
	if !strings.Contains(warningsText(env), "worktree quitado") {
		t.Errorf("aviso de limpieza: %v", env.Data["warnings"])
	}
	if _, err := os.Stat(filepath.Join(r.dir, ".bflow")); err != nil {
		t.Errorf("el árbol principal sigue intacto: %v", err)
	}

	// Con cambios sin commitear: se queda y avisa, pero la tarea se cierra.
	id2, wt2 := startTask("Segunda")
	if err := os.WriteFile(filepath.Join(wt2, "sin-commit.txt"), []byte("trabajo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env = r.ok("drop", id2, "--note", "ya no")
	if _, err := os.Stat(filepath.Join(wt2, "sin-commit.txt")); err != nil {
		t.Errorf("el trabajo sin commitear no se pierde: %v", err)
	}
	if w := warningsText(env); !strings.Contains(w, "sin commitear") || !strings.Contains(w, "sin-commit.txt") {
		t.Errorf("aviso con la ruta y el archivo: %v", w)
	}
	if ph := r.ok("status", id2).Data["task"].(map[string]any)["phase"]; ph != "dropped" {
		t.Errorf("la tarea queda cerrada igual: %v", ph)
	}
}
