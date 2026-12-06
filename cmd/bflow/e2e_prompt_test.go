package main

import (
	"strings"
	"testing"
)

// bflow prompt da a cualquier herramienta, sin adaptador, el protocolo del
// leader y el oficio de cada agente con su encargo.
func TestPromptWithoutAdapter(t *testing.T) {
	r, _ := gitRepo(t, "stack: go\nvcs: { base_branch: dev }\n")
	id := r.ok("task", "add", "Validación por campo").Data["id"].(string)
	r.ok("start", id, "--lane", "light")

	st := r.ok("status", id)
	if len(st.Next.Agents) != 1 || st.Next.Agents[0].Prompt != "bflow prompt spec-author "+id {
		t.Fatalf("el spawn trae el comando prompt: %+v", st.Next.Agents)
	}

	p := r.ok("prompt", "spec-author", id)
	text := p.Data["prompt"].(string)
	for _, want := range []string{"# Tu encargo", "- `id`: " + id, "bflow report " + id + " --agent spec-author"} {
		if !strings.Contains(text, want) {
			t.Errorf("prompt de spec-author sin %q:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "## Contract with bflow") && !strings.Contains(text, "## Contrato con bflow") {
		t.Errorf("prompt de spec-author sin contrato:\n%s", text)
	}

	// Un agente que no tiene encargo ahora no recibe instrucciones para reportar.
	if env := r.run("prompt", "implementer", id); env.exit == 0 || env.Code != "not_expected" {
		t.Errorf("implementer fuera de su fase: %d %s", env.exit, env.Code)
	}
	if env := r.run("prompt", "nadie"); env.exit == 0 || env.Code != "unknown_agent" {
		t.Errorf("agente inexistente: %d %s", env.exit, env.Code)
	}
	// Sin ID: el oficio, sin encargo.
	if text := r.ok("prompt", "reviewer").Data["prompt"].(string); strings.Contains(text, "# Tu encargo") || !strings.Contains(text, "review-map") {
		t.Errorf("prompt de reviewer sin ID:\n%s", text)
	}
	if text := r.ok("prompt", "leader").Data["prompt"].(string); !strings.Contains(text, "## Sin adaptador") {
		t.Errorf("prompt leader:\n%s", text)
	}
}
