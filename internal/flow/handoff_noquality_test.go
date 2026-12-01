package flow

import (
	"strings"
	"testing"
)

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
