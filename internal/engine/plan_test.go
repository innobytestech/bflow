package engine

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/flow"
)

func planTask(t *testing.T) (*env, string, string) {
	t.Helper()
	v := newEnv(t, "")
	id := v.task(t, "Cambio claro")
	mustT(t)(v.e.Start(context.Background(), id, flow.LanePlan, "", ""))
	rec, err := v.e.Store.Load(id)
	if err != nil || rec.Flow.Phase != flow.Plan || rec.Flow.Gate == nil || rec.Flow.Gate.Name != flow.GatePlan {
		t.Fatalf("la tarea debe esperar el plan: %+v %v", rec.Flow, err)
	}
	return v, id, filepath.Join(v.e.Cfg.Root, flow.PlanPath(id, rec.Flow.Slug))
}

func TestApprovePlanWritesFile(t *testing.T) {
	v, id, path := planTask(t)
	plan := "# Plan\n1. cambiar X\n"
	mustT(t)(v.e.Approve(context.Background(), id, ApproveOpts{Gate: "plan", Attachment: plan}))
	b, err := os.ReadFile(path)
	if err != nil || string(b) != plan {
		t.Fatalf("plan.md: %q %v", b, err)
	}
	if got := phaseOf(t, v, id); got != flow.Implementing {
		t.Errorf("fase: %s", got)
	}
}

func TestApprovePlanFailKeepsNoFile(t *testing.T) {
	v, id, path := planTask(t)
	_, err := v.e.Approve(context.Background(), id, ApproveOpts{Gate: "plan", Attachment: " \n "})
	if rejectionCode(err) != "plan_empty" {
		t.Fatalf("error: %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("un approve rechazado no deja plan.md")
	}
	if got := phaseOf(t, v, id); got != flow.Plan {
		t.Errorf("la fase no cambia: %s", got)
	}
}

func TestPlanInSpecFiles(t *testing.T) {
	v, id, path := planTask(t)
	rec, _ := v.e.Store.Load(id)
	rel := flow.PlanPath(id, rec.Flow.Slug)
	if slices.Contains(v.e.specFiles(rec.Flow), rel) {
		t.Error("sin plan.md en disco no se commitea")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# Plan"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := v.e.specFiles(rec.Flow); rel == "" || !slices.Contains(got, rel) {
		t.Errorf("specFiles debe llevar %q: %v", rel, got)
	}
}

func TestShowPlan(t *testing.T) {
	v, id, _ := planTask(t)
	ctx := context.Background()
	out, err := v.e.Show(ctx, id, "plan", "")
	if err == nil && !strings.Contains(out, "todavía no tiene plan") {
		t.Errorf("sin plan: %q", out)
	}
	if err != nil && !strings.Contains(err.Error(), "todavía no tiene plan") {
		t.Errorf("sin plan: %v", err)
	}
	mustT(t)(v.e.Approve(ctx, id, ApproveOpts{Gate: "plan", Attachment: "# Plan\n- paso\n"}))
	if out, err := v.e.Show(ctx, id, "plan", ""); err != nil || out != "# Plan\n- paso\n" {
		t.Errorf("show plan: %q %v", out, err)
	}
}
