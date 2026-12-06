package cli

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/tracker/trackertest"
)

const docsLaneYAML = "tracker: { adapter: local }\nui: { notify: false }\nflow:\n  scout: false\n  lanes:\n    docs: [spec, implementing, quality, walkthrough, in_review, done]\n"

func TestApproveStdinPlan(t *testing.T) {
	tr := trackertest.NewMemory()
	env := ghEnv(t, docsLaneYAML, tr)
	task, err := tr.Create(context.Background(), "Algo", "")
	if err != nil {
		t.Fatal(err)
	}
	if c, _, raw := runJSON(t, env, "start", task.ID, "--lane", "plan"); c != 0 {
		t.Fatalf("start: %s", raw)
	}
	approve := func(stdin string, args ...string) (int, string) {
		env.Stdin = strings.NewReader(stdin)
		env.Stdout = &bytes.Buffer{}
		code := Run(append([]string{"approve", task.ID}, append(args, "--json")...), env)
		return code, env.Stdout.(*bytes.Buffer).String()
	}
	if code, out := approve(strings.Repeat("x", 70<<10), "--gate", "plan", "--stdin"); code != 2 || !strings.Contains(out, "discovery_too_long") {
		t.Errorf("64 KiB: exit %d %s", code, out)
	}
	if code, out := approve("  \n", "--gate", "plan", "--stdin"); code != 2 || !strings.Contains(out, "plan_empty") {
		t.Errorf("vacío: exit %d %s", code, out)
	}
	if code, out := approve("x", "--gate", "spec", "--stdin"); code != 2 || !strings.Contains(out, "bad_attachment") {
		t.Errorf("otro gate: exit %d %s", code, out)
	}
	if code, out := approve("# Plan\n- paso uno\n", "--gate", "plan", "--stdin"); code != 0 {
		t.Fatalf("approve plan: exit %d %s", code, out)
	}
	env.Stdout = &bytes.Buffer{}
	if code := Run([]string{"show", task.ID, "plan"}, env); code != 0 || !strings.Contains(env.Stdout.(*bytes.Buffer).String(), "paso uno") {
		t.Errorf("show plan: exit %d %q", code, env.Stdout)
	}
}

func TestStartMissingLaneListsConfigured(t *testing.T) {
	tr := trackertest.NewMemory()
	env := ghEnv(t, docsLaneYAML, tr)
	task, _ := tr.Create(context.Background(), "Algo", "")
	for _, args := range [][]string{{"start", task.ID}, {"new", "--title", "x"}} {
		code, _, raw := runJSON(t, env, args...)
		if code == 0 || !strings.Contains(raw, "docs") || strings.Contains(raw, "full|light|hotfix") {
			t.Errorf("%v: exit %d, debe listar los carriles configurados:\n%s", args, code, raw)
		}
	}
	code, _, raw := runJSON(t, env, "start", task.ID, "--lane", "nope")
	if code != 2 || !strings.Contains(raw, "unknown_lane") || !strings.Contains(raw, "docs") {
		t.Errorf("carril desconocido: exit %d %s", code, raw)
	}
	var b bytes.Buffer
	env.Stdout = &b
	Run([]string{"status"}, env)
	if strings.Contains(b.String(), "full|light|hotfix") {
		t.Errorf("el banner no usa la lista fija: %s", b.String())
	}
}

func TestDoctorLanes(t *testing.T) {
	core := flow.DefaultConfig()
	core.Lanes["docs"] = []flow.Phase{flow.Spec, flow.Implementing, flow.Quality, flow.Walkthrough, flow.InReview, flow.Done}
	core.Lanes[flow.Light] = []flow.Phase{flow.Spec, flow.Implementing, flow.Quality, flow.Walkthrough, flow.InReview, flow.Done}
	yaml := map[string][]string{"docs": {"spec", "implementing", "quality", "walkthrough", "in_review", "done"}}
	var lines []string
	doctorLanes(core, yaml, func(area, status, format string, a ...any) {
		if area != "carril" || status != "ok" {
			t.Errorf("área/estado: %s/%s", area, status)
		}
		lines = append(lines, fmt.Sprintf(format, a...))
	})
	if len(lines) != len(core.Lanes) {
		t.Fatalf("una línea por carril (%d): %q", len(core.Lanes), lines)
	}
	find := func(name string) string {
		for _, l := range lines {
			if strings.HasPrefix(l, name+":") {
				return l
			}
		}
		t.Errorf("sin línea de %s: %q", name, lines)
		return ""
	}
	if l := find("docs"); !strings.Contains(l, "spec > implementing > quality > walkthrough > in_review > done") || !strings.Contains(l, "propio") || strings.Contains(l, "redefinido") {
		t.Errorf("docs: %q", l)
	}
	if l := find("light"); !strings.Contains(l, "redefinido") || strings.Contains(l, "propio") {
		t.Errorf("light: %q", l)
	}
	if l := find("full"); strings.Contains(l, "propio") || strings.Contains(l, "redefinido") || !strings.Contains(l, "discovery > spec > contract") {
		t.Errorf("full: %q", l)
	}
}
