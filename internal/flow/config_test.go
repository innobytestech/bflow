package flow

import (
	"slices"
	"strings"
	"testing"
)

func TestDefaultLanesUnchanged(t *testing.T) {
	l := DefaultLanes()
	want := map[Lane][]Phase{
		Full:     {Discovery, Spec, Contract, Implementing, Quality, Documenting, Walkthrough, InReview, Done},
		Light:    {Spec, Implementing, Quality, Documenting, Walkthrough, InReview, Done},
		Hotfix:   {Implementing, Quality, Documenting, Walkthrough, InReview, Done},
		LanePlan: {Plan, Implementing, Quality, Documenting, Walkthrough, InReview, Done},
	}
	if len(l) != len(want) {
		t.Errorf("carriles por defecto: %v", LaneNames(DefaultConfig()))
	}
	for lane, phases := range want {
		if !slices.Equal(l[lane], phases) {
			t.Errorf("%s: %v, want %v", lane, l[lane], phases)
		}
	}
	if !DefaultConfig().HasPhase(Plan) || DefaultConfig().HasPhase(Paused) {
		t.Error("HasPhase: plan sí, paused no")
	}
	if i := slices.Index(Order, Plan); i < 0 || Order[i-1] != Discovery || Order[i+1] != Spec {
		t.Errorf("plan va entre discovery y spec en Order: %v", Order)
	}
}

func TestValidLanePlanRules(t *testing.T) {
	tail := []Phase{Implementing, Quality, Walkthrough, InReview, Done}
	cases := []struct {
		name   string
		phases []Phase
		want   string
	}{
		{"plan y spec", append([]Phase{Plan, Spec}, tail...), "excluyentes"},
		{"plan y contract", append([]Phase{Spec, Contract}, tail...), ""},
		{"plan fuera de orden", append([]Phase{Spec, Plan}, tail...), "fuera de orden"},
		{"plan válido", append([]Phase{Discovery, Plan}, tail...), ""},
	}
	cases[1].phases = append([]Phase{Plan, Contract}, tail...)
	cases[1].want = "plan no admite contract"
	for _, c := range cases {
		cfg := DefaultConfig()
		cfg.Lanes = map[Lane][]Phase{"x": c.phases}
		err := cfg.Validate()
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "x")):
			t.Errorf("%s: %v (quería %q con el nombre del carril)", c.name, err, c.want)
		}
	}
}
