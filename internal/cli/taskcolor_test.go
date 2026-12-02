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
	"slices"
	"strings"
	"testing"
)

// El color sale de FNV-1a de 32 bits del ID en mayúsculas, módulo la paleta.
func TestTaskColorStable(t *testing.T) {
	want := map[string]int{"GH-1": 2, "GH-3": 0, "GH-4": 5, "GH-6": 3, "GH-7": 4}
	for id, i := range want {
		if got := taskColor(id); got != taskPalette[i] {
			t.Errorf("%s: %q, quería %q", id, got, taskPalette[i])
		}
	}
	if taskColor("gh-3") != taskColor("GH-3") {
		t.Error("mayúsculas y minúsculas dan el mismo color")
	}
	seen := map[string]bool{}
	for _, id := range []string{"GH-1", "GH-2", "GH-3", "GH-4", "GH-5", "GH-6", "GH-7", "GH-8"} {
		c := taskColor(id)
		if !slices.Contains(taskPalette, c) {
			t.Errorf("%s: %q no está en la paleta", id, c)
		}
		seen[c] = true
	}
	if len(seen) < 4 {
		t.Errorf("la paleta se reparte entre los IDs: %v", seen)
	}
}

func TestPaintTaskNoColor(t *testing.T) {
	for _, m := range []bannerMode{bannerOff, bannerASCII, bannerPlain} {
		if got := paintTask(m, "GH-3"); got != "GH-3" {
			t.Errorf("modo %d: %q, quería texto plano", m, got)
		}
	}
	if got, want := paintTask(bannerColor, "GH-3"), "\x1b["+taskColor("GH-3")+"mGH-3\x1b[0m"; got != want {
		t.Errorf("con color: %q, quería %q", got, want)
	}
}

func TestTagLines(t *testing.T) {
	got := tagLines(bannerOff, "GH-3", "uno\n\ndos\n")
	if got != "[GH-3] uno\n\n[GH-3] dos\n" {
		t.Errorf("etiqueta cada línea no vacía: %q", got)
	}
	if c := tagLines(bannerColor, "GH-3", "uno"); !strings.HasPrefix(c, "["+paintTask(bannerColor, "GH-3")+"] uno") {
		t.Errorf("el ID va en su color: %q", c)
	}
}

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
