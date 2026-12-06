package agents

import (
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/testutil"
)

func catalogBodies(t *testing.T) map[string]string {
	t.Helper()
	specs, err := Build(allCatalogConfig(), nil, testutil.TempDir(t))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, s := range specs {
		out[s.Name] = s.Body
	}
	return out
}

func TestContract_DocumenterWritesMemory(t *testing.T) {
	doc := catalogBodies(t)["documenter"]
	for _, want := range []string{"path received in `memory`", "## Mapa del repo", "## Convenciones", "## Trampas", "## Decisiones", "≤20 bullets of ≤200 characters"} {
		if !strings.Contains(doc, want) {
			t.Errorf("el contrato del documenter no dice %q", want)
		}
	}
	if impl := catalogBodies(t)["implementer"]; strings.Contains(impl, "path received in `memory`") || strings.Contains(impl, "ruta que recibes en `memory`") {
		t.Error("solo el documenter escribe el fragmento")
	}
}

func TestScoutContract_ReadsMemory(t *testing.T) {
	scout := catalogBodies(t)["scout"]
	for _, want := range []string{"`bflow show memory`", "You do not write files"} {
		if !strings.Contains(scout, want) {
			t.Errorf("el contrato del scout no dice %q", want)
		}
	}
}

func TestContract_ShowMemoryListed(t *testing.T) {
	specs, err := Build(flow.DefaultConfig(), nil, testutil.TempDir(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range specs {
		if !strings.Contains(s.Body, "`bflow show memory [--section trampas]`") {
			t.Errorf("el contrato de %s no lista bflow show memory", s.Name)
		}
	}
}
