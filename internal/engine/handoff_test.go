package engine

import (
	"reflect"
	"strings"
	"testing"
)

func TestClassifyTasks(t *testing.T) {
	tasks := "\n- [x] T1 hecha\n" +
		"  - [ ] T2 abierta\n" +
		"- [ ] T3 navegador (requiere: sesión principal)\n" +
		"- [x] T4 ya hecha (requiere: persona)\n" +
		"- [ ] T5 vacía (requiere: )\n" +
		"- [ ] T6 mayúsculas (REQUIERE: Persona)\n" +
		"- [ ] T7 sin dos puntos (requiere sesión)\n" +
		"texto - [ ] suelto (requiere: x)\n"
	open, handoff := classifyTasks(tasks)
	wantOpen := []string{"- [ ] T2 abierta", "- [ ] T5 vacía (requiere: )", "- [ ] T7 sin dos puntos (requiere sesión)"}
	wantHandoff := []string{"- [ ] T3 navegador (requiere: sesión principal)", "- [ ] T6 mayúsculas (REQUIERE: Persona)"}
	if !reflect.DeepEqual(open, wantOpen) {
		t.Errorf("open = %q, want %q", open, wantOpen)
	}
	if !reflect.DeepEqual(handoff, wantHandoff) {
		t.Errorf("handoff = %q, want %q", handoff, wantHandoff)
	}
}

func TestFlipHandoff(t *testing.T) {
	spec := "# S\n\n## Design\n\n- [ ] fuera (requiere: x)\n\n## Tasks\n\n- [x] T1 a\n- [ ] T2 b\n- [ ] T3 c (requiere: sesión principal)\n  - [ ] T4 d (requiere: persona)\n\n## Notes\n\n- [ ] otra (requiere: y)\n"
	got, n := flipHandoff(spec, "")
	want := "# S\n\n## Design\n\n- [ ] fuera (requiere: x)\n\n## Tasks\n\n- [x] T1 a\n- [ ] T2 b\n- [x] T3 c (requiere: sesión principal)\n  - [x] T4 d (requiere: persona)\n\n## Notes\n\n- [ ] otra (requiere: y)\n"
	if n != 2 || got != want {
		t.Errorf("n=%d\n%s", n, got)
	}

	got, n = flipHandoff(spec, " (descartada)")
	if n != 2 || !strings.Contains(got, "- [x] T3 c (requiere: sesión principal) (descartada)\n") || !strings.Contains(got, "- [x] T4 d (requiere: persona) (descartada)\n") || strings.Contains(got, "T2 b (descartada)") {
		t.Errorf("sufijo: n=%d\n%s", n, got)
	}

	crlf := "## Tasks\r\n\r\n- [ ] T1 a (requiere: persona)\r\n- [ ] T2 b\r\n"
	got, n = flipHandoff(crlf, "")
	if n != 1 || !strings.Contains(got, "- [x] T1 a (requiere: persona)\n") || !strings.Contains(got, "- [ ] T2 b") {
		t.Errorf("CRLF: n=%d %q", n, got)
	}

	if same, n := flipHandoff("## Tasks\n\n- [ ] T1\n", ""); n != 0 || same != "## Tasks\n\n- [ ] T1\n" {
		t.Errorf("sin marcadas no cambia nada: %d %q", n, same)
	}
}

func TestClassifyAndFlipSkipHTMLComments(t *testing.T) {
	spec := "## Tasks\n\n- [ ] T1 real (requiere: persona)\n<!-- - [ ] T2 vieja (requiere: x) -->\n<!--\n- [ ] T3 oculta (requiere: y)\n-->\n- [ ] T4 abierta\n"
	_, h := classifyTasks(spec)
	if len(h) != 1 || !strings.Contains(h[0], "T1") {
		t.Fatalf("handoff = %q", h)
	}
	got, n := flipHandoff(spec, "")
	if n != 1 || !strings.Contains(got, "- [ ] T3 oculta") || !strings.Contains(got, "<!-- - [ ] T2") || !strings.Contains(got, "- [x] T1 real") {
		t.Errorf("n=%d\n%s", n, got)
	}
}
