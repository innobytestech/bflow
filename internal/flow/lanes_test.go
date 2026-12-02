package flow

import (
	"slices"
	"strings"
	"testing"
)

func docsLaneConfig() Config {
	cfg := testConfig()
	cfg.Lanes["docs"] = []Phase{Spec, Implementing, Quality, Walkthrough, InReview, Done}
	return cfg
}

func TestCustomLaneRunsToDone(t *testing.T) {
	cfg := docsLaneConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	s := apply(t, cfg, New("T-1", "demo"), start("docs"))
	if s.Lane != "docs" || s.Phase != Spec {
		t.Fatalf("arranque: %s %s", s.Lane, s.Phase)
	}
	s = apply(t, cfg, s, rep(sa, Ready))
	s = apply(t, cfg, s, approve())
	if s.Phase != Implementing {
		t.Fatalf("tras la spec: %s", s.Phase)
	}
	s = apply(t, cfg, s, rep(imp, DoneV))
	if s.Phase != Quality {
		t.Fatalf("tras implementing: %s", s.Phase)
	}
	s = apply(t, cfg, s, rep(rv, Approved))
	s = apply(t, cfg, s, rep(sec, Approved))
	if s.Phase != Walkthrough {
		t.Errorf("sin documenting se salta a walkthrough: %s", s.Phase)
	}
}

func TestCustomLaneNoHotfixRules(t *testing.T) {
	cfg := docsLaneConfig()
	ev := Event{Kind: EvStart, Lane: "docs", Fixes: "T-0"}
	if code := rejectionCode(t, cfg, New("T-1", "demo"), ev); code != "fixes_needs_hotfix" {
		t.Errorf("--fixes en carril propio: %q", code)
	}
	res, err := Apply(cfg, New("T-1", "demo"), start("docs"))
	if err != nil {
		t.Fatal(err)
	}
	if res.State.Lane == Hotfix {
		t.Error("el carril propio no es hotfix")
	}
	// Un carril propio sin spec tampoco hereda la prueba de repro de hotfix.
	cfg.Lanes["fast"] = []Phase{Implementing, Quality, Walkthrough, InReview, Done}
	s := apply(t, cfg, New("T-2", "demo"), start("fast"))
	if s.Phase != Implementing || s.Gate != nil {
		t.Errorf("fast: %s[%s]", s.Phase, gateName(s))
	}
}

func TestUnknownLaneListsConfigured(t *testing.T) {
	cfg := docsLaneConfig()
	_, err := Apply(cfg, New("T-1", "demo"), start("nope"))
	if rejCode(err) != "unknown_lane" {
		t.Fatalf("código: %v", err)
	}
	for _, l := range []string{"full", "light", "hotfix", "docs", "plan"} {
		if !strings.Contains(err.Error(), l) {
			t.Errorf("el rechazo no lista %q: %v", l, err)
		}
	}
	names := LaneNames(cfg)
	if !slices.IsSorted(names) || !slices.Contains(names, "docs") || len(names) != len(cfg.Lanes) {
		t.Errorf("LaneNames: %v", names)
	}
}
