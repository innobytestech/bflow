package cli

import (
	"strings"
	"testing"
)

// El bloque de AGENTS.md es la entrada de las herramientas sin adaptador
// (Codex, Antigravity, Cursor): les dice cómo tomar el protocolo.
func TestAgentsMDBlockPointsToUniversalProtocol(t *testing.T) {
	doc := upsertBlock("# Repo\n\nnotas propias\n", nil)
	for _, want := range []string{"bflow status --json", "bflow prompt leader", "`prompt`", "notas propias"} {
		if !strings.Contains(doc, want) {
			t.Errorf("AGENTS.md sin %q:\n%s", want, doc)
		}
	}
	if again := upsertBlock(doc, nil); again != doc {
		t.Errorf("reescribir el bloque no lo duplica:\n%s", again)
	}
}
