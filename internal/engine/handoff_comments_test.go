package engine

import (
	"strings"
	"testing"
)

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
