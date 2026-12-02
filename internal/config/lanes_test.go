package config

import (
	"slices"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/flow"
)

const laneTail = "implementing, quality, walkthrough, in_review, done"

func laneYAML(name, phases string) string {
	return "flow:\n  lanes:\n    " + name + ": [" + phases + "]\n"
}

func TestLaneNameInvalid(t *testing.T) {
	for _, name := range []string{"Docs", "1x", "a_b", "-x"} {
		_, err := Load(fixture(t, "", laneYAML(`"`+name+`"`, "spec, "+laneTail)))
		want := "flow.lanes." + name + ": nombre inválido"
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v (quería %q)", name, err, want)
		}
	}
	if _, err := Load(fixture(t, "", laneYAML("docs-2", "spec, "+laneTail))); err != nil {
		t.Errorf("nombre válido: %v", err)
	}
}

func TestLaneRulesAtLoad(t *testing.T) {
	cases := []struct{ name, phases, want string }{
		{"a1", "contract, " + laneTail, "contract requiere spec"},
		{"a2", "plan, spec, " + laneTail, "excluyentes"},
		{"a3", "plan, contract, " + laneTail, "contract"},
		{"a4", "spec, discovery, " + laneTail, "fuera de orden"},
		{"a5", "spec, spec, " + laneTail, "repetidas"},
		{"a6", "spec, coding, " + laneTail, "coding"},
		{"a7", "spec, implementing, walkthrough, in_review, done", "quality"},
	}
	for _, c := range cases {
		_, err := Load(fixture(t, "", laneYAML(c.name, c.phases)))
		if err == nil || !strings.Contains(err.Error(), c.name) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v (quería carril y %q)", c.name, err, c.want)
		}
	}
}

func TestLaneRedefined(t *testing.T) {
	repo := "flow:\n  lanes:\n    light: [plan, " + laneTail + "]\n    docs: [spec, " + laneTail + "]\n    plan: [discovery, plan, " + laneTail + "]\n" +
		"agents:\n  planner: { model: opus }\n"
	cfg, err := Load(fixture(t, "", repo))
	if err != nil {
		t.Fatal(err)
	}
	lanes := cfg.Flow.Core().Lanes
	if got := lanes[flow.Light]; got[0] != flow.Plan || len(got) != 7 {
		t.Errorf("light redefinido: %v", got)
	}
	if got := lanes[flow.LanePlan]; !slices.Equal(got[:2], []flow.Phase{flow.Discovery, flow.Plan}) {
		t.Errorf("plan redefinido: %v", got)
	}
	for _, l := range []flow.Lane{flow.Full, flow.Hotfix, "docs"} {
		if _, ok := lanes[l]; !ok {
			t.Errorf("falta el carril %s", l)
		}
	}
}
