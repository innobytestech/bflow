package flow

import (
	"strings"
	"testing"
)

func handoffState() State {
	s := stateFor(row{lane: Full, from: Implementing})
	s.Gate = &PendingGate{Name: GateHandoff, Agent: imp, Note: "- [ ] T7 probar en navegador (requiere: sesión principal)"}
	return s
}

func handoffDone(tasks ...string) Event {
	ev := rep(imp, DoneV)
	ev.Handoff = tasks
	return ev
}

func TestHandoffGateOnDone(t *testing.T) {
	cfg := testConfig()
	tasks := []string{"- [ ] T7 a (requiere: sesión principal)", "- [ ] T8 b (requiere: persona)"}
	res, err := Apply(cfg, stateFor(row{lane: Full, from: Implementing}), handoffDone(tasks...))
	if err != nil {
		t.Fatal(err)
	}
	g := res.State.Gate
	if res.State.Phase != Implementing || g == nil || g.Name != GateHandoff || g.Agent != imp || g.Note != strings.Join(tasks, "\n") {
		t.Fatalf("DONE con tareas marcadas abre handoff sin cambiar de fase: fase %s gate %+v", res.State.Phase, g)
	}
	res, err = Apply(cfg, stateFor(row{lane: Full, from: Implementing}), handoffDone())
	if err != nil || res.State.Phase != Quality || res.State.Gate != nil {
		t.Fatalf("sin marcadas, DONE avanza como hoy: %v %s %+v", err, res.State.Phase, res.State.Gate)
	}
	ev := handoffDone(tasks...)
	ev.CheckOK = false
	if _, err := Apply(cfg, stateFor(row{lane: Full, from: Implementing}), ev); err == nil {
		t.Error("sin check vigente no abre el gate")
	}
}

func TestHandoffApproveNeedsNote(t *testing.T) {
	for _, note := range []string{"", "   "} {
		_, err := Apply(testConfig(), handoffState(), Event{Kind: EvApprove, Note: note})
		if rj, ok := err.(*Rejection); !ok || rj.Code != "note_required" {
			t.Errorf("nota %q: %v, want note_required", note, err)
		}
	}
}

func TestHandoffApproveAdvances(t *testing.T) {
	res, err := Apply(testConfig(), handoffState(), Event{Kind: EvApprove, Note: "probado en Chrome"})
	if err != nil {
		t.Fatal(err)
	}
	if res.State.Phase != Quality || res.State.Gate != nil {
		t.Fatalf("aprobar avanza a quality: %s %+v", res.State.Phase, res.State.Gate)
	}
	var body string
	for _, fx := range res.Effects {
		if fx.Kind == FxComment {
			body = fx.Body
		}
	}
	if !strings.Contains(body, "Tareas de handoff hechas:") || !strings.Contains(body, "probado en Chrome") {
		t.Errorf("comentario al tracker: %q", body)
	}

	s := handoffState()
	s.PauseRequested = true
	res, err = Apply(testConfig(), s, Event{Kind: EvApprove, Note: "ok"})
	if err != nil || res.State.Phase != Paused || res.State.PauseRequested {
		t.Errorf("con pausa pedida entra a paused: %v %s %v", err, res.State.Phase, res.State.PauseRequested)
	}
}

func TestHandoffRejectRelaunch(t *testing.T) {
	for _, to := range []Phase{"", Implementing} {
		res, err := Apply(testConfig(), handoffState(), Event{Kind: EvReject, To: to, Note: "hazlas tú"})
		if err != nil {
			t.Fatal(err)
		}
		s := res.State
		if s.Phase != Implementing || s.Gate != nil || !s.Resume || s.Note != "hazlas tú" {
			t.Fatalf("relanzar (to=%q): %+v", to, s)
		}
	}
	for _, note := range []string{"", "  "} {
		_, err := Apply(testConfig(), handoffState(), Event{Kind: EvReject, Note: note})
		if rj, ok := err.(*Rejection); !ok || rj.Code != "note_required" {
			t.Errorf("rechazo sin nota %q: %v", note, err)
		}
	}
	if _, err := Apply(testConfig(), handoffState(), Event{Kind: EvReject, To: Spec, Note: "x"}); err == nil {
		t.Error("handoff solo rechaza a implementing o quality")
	}
}

func TestHandoffRejectDiscard(t *testing.T) {
	res, err := Apply(testConfig(), handoffState(), Event{Kind: EvReject, To: Quality, Note: "ya no aplica"})
	if err != nil {
		t.Fatal(err)
	}
	s := res.State
	if s.Phase != Quality || s.Gate != nil || s.Resume || s.Note != "" {
		t.Fatalf("descartar entra a quality sin nota para el agente: %+v", s)
	}
	var body string
	for _, fx := range res.Effects {
		if fx.Kind == FxComment {
			body = fx.Body
		}
	}
	if !strings.Contains(body, "Tareas de handoff descartadas:") || !strings.Contains(body, "ya no aplica") {
		t.Errorf("comentario: %q", body)
	}
}

func TestHandoffNext(t *testing.T) {
	n := NextFor(testConfig(), handoffState())
	if n.Action != "ask" || n.Gate != "handoff" || !strings.Contains(n.Question, "T7 probar en navegador") {
		t.Fatalf("next: %+v", n)
	}
	want := map[string]string{"done": "approve", "relaunch": "reject", "discard": "--to quality"}
	if len(n.Options) != 3 {
		t.Fatalf("opciones: %+v", n.Options)
	}
	for _, o := range n.Options {
		w, ok := want[o.ID]
		if !ok || !o.NeedsNote || !strings.Contains(o.Command, w) || !strings.Contains(o.Command, "--gate handoff") {
			t.Errorf("opción %+v", o)
		}
	}
	if strings.Contains(n.Options[1].Command, "--to") {
		t.Errorf("relaunch no lleva --to: %s", n.Options[1].Command)
	}
}

func TestHandoffNextWithoutQualityHasNoDiscard(t *testing.T) {
	cfg := testConfig()
	cfg.Lanes = map[Lane][]Phase{Full: {Implementing, Documenting, Walkthrough, InReview, Done}}
	n := NextFor(cfg, handoffState())
	if n.Gate != "handoff" || len(n.Options) != 2 {
		t.Fatalf("sin quality solo done y relaunch: %+v", n.Options)
	}
	for _, o := range n.Options {
		if o.ID == "discard" || strings.Contains(o.Command, "--to") {
			t.Errorf("opción de descarte sin quality: %+v", o)
		}
	}
}
