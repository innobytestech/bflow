package flow

import (
	"strings"
	"testing"
)

func TestDecisionOptionFreezeCommandHuman(t *testing.T) {
	s := stateFor(row{lane: Light, from: Implementing, gate: GateDecision})
	s.Gate.Options = []string{"Aprobar `bflow freeze --allow internal/x_test.go` y `bflow freeze --allow internal/y_test.go`", "Dejarlo así"}
	n := NextFor(testConfig(), s)
	o := n.Options[0]
	want := "bflow freeze " + s.ID + " --allow internal/x_test.go --allow internal/y_test.go --choice 1"
	if o.Command != want || !o.Human {
		t.Errorf("command=%q human=%v, want %q human", o.Command, o.Human, want)
	}
	if !strings.Contains(o.Description, "terminal") || !strings.Contains(o.Description, "! ") || !strings.Contains(o.Description, "implementer") {
		t.Errorf("description: %q", o.Description)
	}
	if n.Options[1].Human || strings.Contains(n.Options[1].Command, "freeze") {
		t.Errorf("sin archivos sigue siendo approve: %+v", n.Options[1])
	}
}

func TestAllowCommand(t *testing.T) {
	if got := AllowCommand("GH-1", []string{"a_test.go", "b_test.go"}, 2); got != "bflow freeze GH-1 --allow a_test.go --allow b_test.go --choice 2" {
		t.Errorf("con choice: %q", got)
	}
	if got := AllowCommand("GH-1", []string{"a_test.go"}, 0); got != "bflow freeze GH-1 --allow a_test.go" {
		t.Errorf("sin choice: %q", got)
	}
}
