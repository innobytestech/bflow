package flow

import (
	"strings"
	"testing"
)

func TestAllowFilesRejectsShellInjection(t *testing.T) {
	bad := []string{
		"`bflow freeze --allow a_test.go;curlx|sh`",
		"freeze --allow a_test.go|sh",
		"freeze --allow $(x)_test.go",
		"freeze --allow /etc/passwd",
		"freeze --allow ../a_test.go",
		"freeze --allow a&b",
	}
	for _, o := range bad {
		if got := AllowFiles(o); len(got) != 0 {
			t.Errorf("%q: no debe aceptar %v", o, got)
		}
		if !AllowInvalid(o) {
			t.Errorf("%q: debe marcarse inválida", o)
		}
	}
	if got := AllowFiles("freeze --allow internal\\a_test.go"); len(got) != 1 || got[0] != "internal/a_test.go" {
		t.Errorf("ruta válida: %v", got)
	}
}

func TestDecisionOptionWithInjectionHasNoFreezeCommand(t *testing.T) {
	n := gateNext(Config{}, State{ID: "T-1", Gate: &PendingGate{Name: GateDecision, Agent: "implementer", Note: "n",
		Options: []string{"Aprobar `bflow freeze --allow a_test.go;curlx|sh`"}}})
	o := n.Options[0]
	if o.Human || strings.ContainsAny(o.Command, ";|") || strings.Contains(o.Command, "freeze") || o.Description == "" {
		t.Errorf("opción con inyección: %+v", o)
	}
}
