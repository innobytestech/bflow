package cli

import (
	"bytes"
	"context"
	gitvcs "innobytes.tech/bflow/internal/adapters/vcs/git"
	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/tracker/trackertest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Con 2+ tareas en curso, el texto de drop, block y check sale con el [ID] por delante.
func TestCommandsTagTextWithManyOpenTasks(t *testing.T) {
	ctx := context.Background()
	tr := trackertest.NewMemory()
	env := ghEnv(t, "", tr)
	os.Remove(filepath.Join(env.Dir, "bflow.yaml"))
	var out bytes.Buffer
	env.Stdout = &out
	e, err := env.Build(env.Dir)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, name := range []string{"Uno", "Dos", "Tres"} {
		task, err := tr.Create(ctx, name, "d")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.Start(ctx, task.ID, flow.Hotfix, "", ""); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, task.ID)
	}
	for _, a := range [][]string{{"init", "-q"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "x"}} {
		cmd := exec.Command("git", a...)
		cmd.Dir = env.Dir
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, b)
		}
	}
	build := env.Build
	env.Build = func(d string) (*engine.Engine, error) {
		e, err := build(d)
		if e != nil {
			e.Git = gitvcs.New(d)
		}
		return e, err
	}
	for _, args := range [][]string{
		{"block", ids[0], "--reason", "x"},
		{"check", ids[0]},
		{"drop", ids[1], "--note", "fuera"},
	} {
		out.Reset()
		Run(args, env)
		id := args[1]
		if !strings.HasPrefix(out.String(), "["+id+"] ") {
			t.Errorf("%s: sin prefijo [%s]: %q", args[0], id, out.String())
		}
	}
	out.Reset()
	Run([]string{"drop", ids[2], "--note", "fuera", "--json"}, env)
	if strings.Contains(out.String(), "["+ids[2]+"] ") {
		t.Errorf("--json no lleva prefijo: %q", out.String())
	}
}

// Con exactamente 2 tareas, el drop de una lleva su [ID] aunque después quede 1 sola.
func TestDropTagsWhenTwoWereOpenBefore(t *testing.T) {
	ctx := context.Background()
	tr := trackertest.NewMemory()
	env := ghEnv(t, "", tr)
	os.Remove(filepath.Join(env.Dir, "bflow.yaml"))
	var out bytes.Buffer
	env.Stdout = &out
	e, err := env.Build(env.Dir)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, name := range []string{"Uno", "Dos"} {
		task, err := tr.Create(ctx, name, "d")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.Start(ctx, task.ID, flow.Hotfix, "", ""); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, task.ID)
	}
	Run([]string{"drop", ids[0], "--note", "fuera"}, env)
	if !strings.HasPrefix(out.String(), "["+ids[0]+"] ") {
		t.Errorf("drop sin prefijo [%s]: %q", ids[0], out.String())
	}
}

// Un rechazo conserva los avisos del rescate de artefactos.
func TestWithWarningsKeepsRescueNotesOnRejection(t *testing.T) {
	env := withWarnings(fail(&flow.Rejection{Code: "x", Reason: "no"}), []string{"movido a /main/.bflow/a.md"})
	if !strings.Contains(env.Text, "movido a /main/.bflow/a.md") || env.Data["warnings"] == nil {
		t.Errorf("faltan avisos: %q %v", env.Text, env.Data)
	}
	if got := withWarnings(fail(&flow.Rejection{Code: "x", Reason: "no"}), nil); strings.Contains(got.Text, "aviso") {
		t.Errorf("sin avisos no debe agregar nada: %q", got.Text)
	}
}
