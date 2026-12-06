package engine

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"innobytes.tech/bflow/internal/flow"
)

func TestApprovePlanRejectedRestoresFile(t *testing.T) {
	v, id, path := planTask(t)
	bad := ApproveOpts{Gate: "plan", Attachment: "# Plan nuevo", Choice: 1}

	if _, err := v.e.Approve(context.Background(), id, bad); rejectionCode(err) != "bad_choice" {
		t.Fatalf("error: %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("un approve rechazado no deja plan.md nuevo")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# Plan anterior"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := v.e.Approve(context.Background(), id, bad); rejectionCode(err) != "bad_choice" {
		t.Fatalf("error: %v", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "# Plan anterior" {
		t.Errorf("se repone el plan anterior: %q", b)
	}
	if got := phaseOf(t, v, id); got != flow.Plan {
		t.Errorf("la fase no cambia: %s", got)
	}
}
