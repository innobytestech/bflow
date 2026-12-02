package cli

import (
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
