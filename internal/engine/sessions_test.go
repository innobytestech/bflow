package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/store"
	"innobytes.tech/bflow/internal/testutil"
)

func TestViewWaitingFor(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	long := strings.Repeat("x", 60)
	cases := []struct {
		name      string
		v         View
		turn, why string
		since     time.Time
	}{
		{"gate", View{Gate: "questions", GateSince: t0, Since: &t0}, "human", "gate questions", t0},
		{"bloqueada", View{Blocked: "falta acceso", Since: &t0}, "human", "desbloquear", t0},
		{"agentes", View{Next: output.Next{Action: output.ActionSpawn, Agents: []output.AgentCall{{Agent: "reviewer"}, {Agent: "documenter"}}}, Since: &t0}, "agent", "agentes: reviewer, documenter", t0},
		{"merge del PR", View{Phase: flow.InReview, PR: &store.PR{Number: 7}, Since: &t0}, "human", "merge del PR #7", t0},
		{"merge sin PR", View{Phase: flow.InReview, Since: &t0}, "human", "merge", t0},
		{"espera", View{Next: output.Next{Action: output.ActionWait, Reason: long}, Since: &t0}, "agent", strings.Repeat("x", 40), t0},
	}
	for _, c := range cases {
		turn, why, since := waitingFor(c.v)
		if turn != c.turn || !since.Equal(c.since) {
			t.Errorf("%s: turn=%q since=%v", c.name, turn, since)
		}
		if c.name == "espera" {
			// recortada a 40 runas, con o sin elipsis
			if n := len([]rune(why)); n == 0 || n > 40 || !strings.HasPrefix(why, "xxx") {
				t.Errorf("la espera se recorta a 40 runas: %q", why)
			}
		} else if why != c.why {
			t.Errorf("%s: waiting=%q, quería %q", c.name, why, c.why)
		}
	}

	v := newEnv(t, "")
	ctx := context.Background()
	id := v.task(t, "Demo")
	mustT(t)(v.e.Start(ctx, id, flow.Light, "", ""))
	wt := testutil.TempDir(t)
	if _, err := v.e.Store.Update(id, func(r *store.Record, _ bool) error { r.Worktree = wt; return nil }); err != nil {
		t.Fatal(err)
	}
	sv, err := v.e.Status(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if sv.Turn != "agent" || !strings.HasPrefix(sv.Waiting, "agentes: ") || sv.WaitingSince == nil || sv.Worktree != wt {
		t.Errorf("view: turn=%q waiting=%q since=%v worktree=%q", sv.Turn, sv.Waiting, sv.WaitingSince, sv.Worktree)
	}
}

func TestSessionsNextOrder(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	mk := func(id, turn string, ago time.Duration) View {
		s := t0.Add(-ago)
		return View{ID: id, Lane: flow.Full, Phase: flow.Implementing, Turn: turn, Waiting: "espera " + id, WaitingSince: &s}
	}
	views := []View{mk("A-1", "agent", time.Hour), mk("B-2", "human", time.Hour), mk("C-3", "human", 3*time.Hour),
		mk("D-4", "agent", 5*time.Hour), mk("E-5", "human", 2*time.Hour)}

	n := SessionsNext(views, t0)
	if n.Action != output.ActionAsk || n.Skill != "sessions" || n.Question != "¿Con qué tarea sigues?" {
		t.Fatalf("next: %+v", n)
	}
	var got []string
	for _, o := range n.Options {
		if o.Command != "bflow status "+o.ID || !strings.Contains(o.Label, o.ID) {
			t.Errorf("opción: %+v", o)
		}
		got = append(got, o.ID)
	}
	// primero las del humano (la más antigua primero), luego las del agente; máximo 4
	if want := "C-3 E-5 B-2 D-4"; strings.Join(got, " ") != want {
		t.Errorf("orden %v, quería %s", got, want)
	}
	for _, id := range []string{"A-1", "B-2", "C-3", "D-4", "E-5"} {
		if !strings.Contains(n.Display, id) {
			t.Errorf("la tabla no trae %s:\n%s", id, n.Display)
		}
	}
	if strings.Contains(n.Display, "\x1b") {
		t.Errorf("display sin color: %q", n.Display)
	}
}

func TestNextTaskWhenSeveralOpen(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	a, b := v.task(t, "Uno"), v.task(t, "Dos")
	mustT(t)(v.e.Start(ctx, a, flow.Light, "", ""))
	sv, err := v.e.Status(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if sv.Next.Task != "" {
		t.Errorf("con una sola tarea no hace falta etiqueta: %q", sv.Next.Task)
	}
	mustT(t)(v.e.Start(ctx, b, flow.Light, "", ""))
	for _, id := range []string{a, b} {
		sv, err := v.e.Status(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if sv.Next.Task != id {
			t.Errorf("next.task de %s: %q", id, sv.Next.Task)
		}
	}
	if n := v.e.OpenCount(); n != 2 {
		t.Errorf("OpenCount = %d", n)
	}
}

func TestNextDisplayTagWhenSeveralOpen(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	a, b := v.task(t, "Uno"), v.task(t, "Dos")
	mustT(t)(v.e.Start(ctx, a, flow.Light, "", ""))
	sv, err := v.e.Status(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if sv.Next.DisplayTag != "" {
		t.Errorf("con una sola tarea no hay display_tag: %q", sv.Next.DisplayTag)
	}
	mustT(t)(v.e.Start(ctx, b, flow.Light, "", ""))
	for _, env := range [][2]string{{"", ""}, {"NO_COLOR", "1"}, {"TERM", "dumb"}} {
		if env[0] != "" {
			t.Setenv(env[0], env[1])
		}
		for _, id := range []string{a, b} {
			sv, err := v.e.Status(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if sv.Next.DisplayTag != output.ChatTag(id) || sv.Next.Task != id {
				t.Errorf("%s (%v): display_tag=%q task=%q", id, env, sv.Next.DisplayTag, sv.Next.Task)
			}
		}
	}
}

func TestNextDisplayTagDroppedWhenOneLeft(t *testing.T) {
	v := newEnv(t, "")
	ctx := context.Background()
	a, b := v.task(t, "Uno"), v.task(t, "Dos")
	mustT(t)(v.e.Start(ctx, a, flow.Light, "", ""))
	mustT(t)(v.e.Start(ctx, b, flow.Light, "", ""))
	mustT(t)(v.e.Drop(ctx, b, "ya no"))
	sv, err := v.e.Status(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if sv.Next.DisplayTag != "" || sv.Next.Task != "" {
		t.Errorf("queda una sola tarea: display_tag=%q task=%q", sv.Next.DisplayTag, sv.Next.Task)
	}
}

func TestDisplayHasNoTaskTag(t *testing.T) {
	v := newEnv(t, budgetYAML)
	ctx := context.Background()
	id := startImplementing(t, v)
	other := v.task(t, "Otra")
	mustT(t)(v.e.Start(ctx, other, flow.Light, "", ""))
	addTokens(t, v, id, flow.Implementing, 412_000)
	sv, err := v.e.Status(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if sv.Next.Action != output.ActionAsk || sv.Next.Display == "" {
		t.Fatalf("hace falta una gate con display: %+v", sv.Next)
	}
	if sv.Next.DisplayTag != output.ChatTag(id) {
		t.Errorf("display_tag = %q", sv.Next.DisplayTag)
	}
	if strings.Contains(sv.Next.Display, sv.Next.DisplayTag) || strings.HasPrefix(sv.Next.Display, "["+id+"]") {
		t.Errorf("display no lleva la etiqueta: %q", sv.Next.Display)
	}
}
