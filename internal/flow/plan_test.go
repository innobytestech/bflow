package flow

import (
	"slices"
	"strings"
	"testing"
)

func planStarted(t *testing.T, cfg Config) State {
	t.Helper()
	res, err := Apply(cfg, New("T-1", "demo"), start(LanePlan))
	if err != nil {
		t.Fatalf("start plan: %v", err)
	}
	return res.State
}

func atPlanGate(t *testing.T) State {
	t.Helper()
	s := planStarted(t, testConfig())
	if s.Phase != Plan || gateName(s) != GatePlan {
		t.Fatalf("estado en plan: %s[%s]", s.Phase, gateName(s))
	}
	return s
}

func TestPlanGateOpensOnEnter(t *testing.T) {
	s := planStarted(t, testConfig())
	if s.Phase != Plan || gateName(s) != GatePlan {
		t.Errorf("entrar a plan abre su gate: %s[%s]", s.Phase, gateName(s))
	}
}

func TestPlanGateWaitsForScout(t *testing.T) {
	cfg := scoutConfig()
	s := planStarted(t, cfg)
	if s.Phase != Plan || s.Gate != nil || s.Scout != ScoutPending {
		t.Fatalf("con el scout pendiente no hay gate: %s[%s] %q", s.Phase, gateName(s), s.Scout)
	}
	s = apply(t, cfg, s, scoutDone())
	if gateName(s) != GatePlan {
		t.Errorf("el reporte del scout abre el gate plan: %s[%s]", s.Phase, gateName(s))
	}
}

func TestPlanNextAsksStdin(t *testing.T) {
	cfg := testConfig()
	n := NextFor(cfg, atPlanGate(t))
	if n.Action != "ask" || n.Gate != "plan" || n.Skill != "plan" {
		t.Fatalf("next: %+v", n)
	}
	if len(n.Options) != 1 || n.Options[0].ID != "approve" ||
		!strings.Contains(n.Options[0].Command, "approve T-1 --gate plan --stdin") {
		t.Errorf("opciones: %+v", n.Options)
	}
}

func TestApprovePlanEmptyRejected(t *testing.T) {
	cfg := testConfig()
	s := atPlanGate(t)
	for _, att := range []string{"", "  \n\t "} {
		if code := rejectionCode(t, cfg, s, approveWith(att)); code != "plan_empty" {
			t.Errorf("adjunto %q: código %q", att, code)
		}
	}
}

func TestApprovePlanAdvances(t *testing.T) {
	cfg := testConfig()
	s := apply(t, cfg, atPlanGate(t), approveWith("# Plan\n1. cambiar X\n"))
	if s.Phase != Implementing || s.Gate != nil {
		t.Errorf("tras aprobar el plan: %s[%s]", s.Phase, gateName(s))
	}
}

func TestPlanSpawnArgs(t *testing.T) {
	cfg := testConfig()
	s := apply(t, cfg, atPlanGate(t), approveWith("# Plan"))
	n := NextFor(cfg, s)
	if len(n.Agents) != 1 {
		t.Fatalf("next: %+v", n)
	}
	want := PlanPath("T-1", "demo")
	if want == "" || !strings.HasSuffix(want, "/plan.md") {
		t.Fatalf("PlanPath: %q", want)
	}
	if got := n.Agents[0].Args["plan"]; got != want {
		t.Errorf("arg plan: %q, want %q", got, want)
	}
	if _, ok := n.Agents[0].Args["spec"]; ok {
		t.Error("sin spec en el carril no hay arg spec")
	}
	full := NextFor(cfg, stateFor(row{lane: Full, from: Implementing}))
	if _, ok := full.Agents[0].Args["plan"]; ok {
		t.Error("full no lleva arg plan")
	}
}

func TestBackToPlan(t *testing.T) {
	cfg := testConfig()
	for _, g := range []struct {
		from Phase
		gate Gate
	}{{Walkthrough, GateWalkthrough}, {Implementing, GateRounds}, {Implementing, GateDecision}} {
		s := stateFor(row{lane: LanePlan, from: g.from, gate: g.gate})
		if !slices.Contains(optIDs(NextFor(cfg, s)), "plan") {
			t.Errorf("%s: sin opción 'Volver a plan': %v", g.gate, optIDs(NextFor(cfg, s)))
		}
		got := apply(t, cfg, s, rejTo(Plan))
		if got.Phase != Plan || gateName(got) != GatePlan {
			t.Errorf("%s: volver a plan: %s[%s]", g.gate, got.Phase, gateName(got))
		}
	}
	// Los carriles sin plan no lo ofrecen.
	s := stateFor(row{lane: Full, from: Walkthrough, gate: GateWalkthrough})
	if slices.Contains(optIDs(NextFor(cfg, s)), "plan") {
		t.Error("full no ofrece volver a plan")
	}
}

func TestPlanPauseAndUpcoming(t *testing.T) {
	cfg := testConfig()
	s := apply(t, cfg, atPlanGate(t), Event{Kind: EvPause})
	if !s.PauseRequested {
		t.Error("plan acepta pause")
	}
	if !slices.Contains(BudgetPhases, Plan) {
		t.Error("plan acepta flow.budget")
	}
	if up := Upcoming(cfg, atPlanGate(t)); up.Phase != Implementing {
		t.Errorf("con el gate plan abierto sigue implementing: %+v", up)
	}
	cfg.Lanes["disc-plan"] = []Phase{Discovery, Plan, Implementing, Quality, Documenting, Walkthrough, InReview, Done}
	d := stateFor(row{lane: "disc-plan", from: Discovery, gate: GateDiscovery})
	if up := Upcoming(cfg, d); up.Phase != Plan || up.Gate != GatePlan {
		t.Errorf("tras discovery viene la parada humana plan: %+v", up)
	}
}
