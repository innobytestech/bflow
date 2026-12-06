package leader

import (
	"os"
	"strings"
	"testing"
)

func TestLeaderRender(t *testing.T) {
	head := []byte("---\ndescription: prueba\n---\n\n")
	raw, err := os.ReadFile("bflow.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "{{ask_tool}}") {
		t.Fatal("el cuerpo común nombra la herramienta de preguntas con {{ask_tool}}")
	}

	got, err := Render(head, map[string]string{"ask_tool": "la herramienta X"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := string(head) + strings.ReplaceAll(strings.ReplaceAll(string(raw), "{{ask_tool}}", "la herramienta X"), "{{plan_mode}}", defaultPlanMode)
	if string(got) != want {
		t.Errorf("head + cuerpo con el marcador reemplazado:\n%s", got)
	}
	if strings.Contains(string(got), "{{") {
		t.Error("no queda ningún marcador")
	}

	if _, err := Render(head, nil); err == nil || !strings.Contains(err.Error(), "ask_tool") {
		t.Errorf("un marcador sin valor falla y lo nombra: %v", err)
	}
	if _, err := Render(head, map[string]string{"ask_tool": "x", "sobra": "y"}); err == nil || !strings.Contains(err.Error(), "sobra") {
		t.Errorf("una variable que el cuerpo no usa falla y la nombra: %v", err)
	}
	if _, err := Render([]byte("{{otro}}\n"), map[string]string{"ask_tool": "x", "otro": "y"}); err != nil {
		t.Errorf("los marcadores también se reemplazan en head: %v", err)
	}
}

func TestSkillReglaClear(t *testing.T) {
	raw, err := os.ReadFile("bflow.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	for _, w := range []string{"clear", "/clear", "sesión nueva", "--note"} {
		if !strings.Contains(s, w) {
			t.Errorf("la skill no menciona %q", w)
		}
	}
}

func TestSkillReglaSubagenteFalla(t *testing.T) {
	for _, v := range []string{"AskUserQuestion", "la herramienta `question`"} {
		b, err := Render([]byte("---\n---\n\n"), map[string]string{"ask_tool": v})
		if err != nil {
			t.Fatal(err)
		}
		out := string(b)
		for _, w := range []string{"falla sin reportar", "no hagas su trabajo", "tal cual", "models.opencode", "bflow render", "bflow doctor", "cuenta o región del proveedor", v} {
			if !strings.Contains(out, w) {
				t.Errorf("con ask_tool %q falta %q", v, w)
			}
		}
	}
}

func TestUniversalHasNoAdapterSyntax(t *testing.T) {
	u := string(Universal())
	for _, bad := range []string{"!`", "$ARGUMENTS", "{{", "subagente `subagent`", "AskUserQuestion", "hook de inicio"} {
		if strings.Contains(u, bad) {
			t.Errorf("el protocolo universal trae %q", bad)
		}
	}
	for _, want := range []string{"bflow status --json", "`prompt`", "## Sin adaptador", "bflow install git", "## walkthrough"} {
		if !strings.Contains(u, want) {
			t.Errorf("falta %q", want)
		}
	}
}

func TestSkillPlanSection(t *testing.T) {
	raw, err := os.ReadFile("bflow.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	i := strings.Index(s, "\n## plan\n")
	if i < 0 {
		t.Fatal("la skill trae la sección ## plan")
	}
	sec := s[i+1:]
	if j := strings.Index(sec[len("## plan\n"):], "\n## "); j >= 0 {
		sec = sec[:len("## plan\n")+j]
	}
	for _, w := range []string{"{{plan_mode}}", "bflow-planner", "stdin"} {
		if !strings.Contains(sec, w) {
			t.Errorf("la sección plan no menciona %q:\n%s", w, sec)
		}
	}
}

func TestSkillWalkthroughSection(t *testing.T) {
	raw, err := os.ReadFile("bflow.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	i := strings.Index(s, "\n## walkthrough\n")
	if i < 0 {
		t.Fatal("la skill trae la sección ## walkthrough")
	}
	sec := s[i+1:]
	if j := strings.Index(sec[len("## walkthrough\n"):], "\n## "); j >= 0 {
		sec = sec[:len("## walkthrough\n")+j]
	}
	for _, w := range []string{
		"antes de mostrar el hunk",
		"No digas qué hace el código hasta que responda",
		"respuestas de la persona que difieren del review-map",
		"hasta 2 preguntas guía",
		"dímelo",
	} {
		if !strings.Contains(sec, w) {
			t.Errorf("la sección walkthrough no menciona %q:\n%s", w, sec)
		}
	}
	if strings.Contains(sec, "señala dónde sus respuestas difieren") {
		t.Errorf("la sección walkthrough aún manda señalar primero las diferencias:\n%s", sec)
	}
}

func TestSkillDisplayTagRule(t *testing.T) {
	bodies := map[string][]byte{"universal": Universal()}
	r, err := Render([]byte("---\n---\n\n"), map[string]string{"ask_tool": "x"})
	if err != nil {
		t.Fatal(err)
	}
	bodies["render"] = r
	for name, b := range bodies {
		s := string(b)
		if !strings.Contains(s, "display_tag") || !strings.Contains(s, "una sola vez") {
			t.Errorf("%s: falta la regla de display_tag", name)
		}
		if strings.Contains(s, "`[<task>]`") {
			t.Errorf("%s: sigue la regla vieja [<task>]", name)
		}
	}
}
