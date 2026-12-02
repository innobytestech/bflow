package cli

import (
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/tracker/trackertest"
)

// blockedTask arranca una tarea y la bloquea: espera a una persona.
func blockedTask(t *testing.T, yaml string) (*Env, *trackertest.Memory, string) {
	t.Helper()
	setHome(t)
	tr := trackertest.NewMemory()
	env := ghEnv(t, yaml, tr)
	task, err := tr.Create(t.Context(), "Algo", "")
	if err != nil {
		t.Fatal(err)
	}
	if c, _, raw := runJSON(t, env, "start", task.ID, "--lane", "light"); c != 0 {
		t.Fatalf("start: %s", raw)
	}
	if c, _, raw := runJSON(t, env, "block", task.ID, "--reason", "falta acceso a la BD"); c != 0 {
		t.Fatalf("block: %s", raw)
	}
	return env, tr, task.ID
}

func TestHookNotifyQuiet(t *testing.T) {
	n := countNotify(t)
	env, _, _ := blockedTask(t, "tracker: { adapter: local }\n")
	code, out, errOut := hookRun(t, env, `{"hook_event_name":"Notification"}`, "hook", "notify", "--tool", "claude")
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("el hook es silencioso y sale 0: %d %q %q", code, out, errOut)
	}
	if *n != 1 {
		t.Errorf("hook notify corre el aviso sobre todas las tareas: %d", *n)
	}
	if code, out, _ = hookRun(t, env, "", "hook", "notify"); code != 0 || out != "" {
		t.Errorf("sin stdin ni --tool también sale 0 sin salida: %d %q", code, out)
	}
}

func TestHookNotifyUINotify(t *testing.T) {
	var sent []string
	orig := notifySend
	notifySend = func(title, body string) error { sent = append(sent, title+" | "+body); return nil }
	t.Cleanup(func() { notifySend = orig })

	off, _, _ := blockedTask(t, "tracker: { adapter: local }\nui: { notify: false }\n")
	hookRun(t, off, "", "hook", "notify")
	if len(sent) != 0 {
		t.Fatalf("con ui.notify false no se avisa: %v", sent)
	}
	on, _, id := blockedTask(t, "tracker: { adapter: local }\n")
	code, out, errOut := hookRun(t, on, "", "hook", "notify")
	if code != 0 || out != "" || errOut != "" {
		t.Fatalf("silencioso: %d %q %q", code, out, errOut)
	}
	if len(sent) != 1 || sent[0] != "bflow · "+id+" | Espera tu decisión: desbloquear la tarea: falta acceso a la BD" {
		t.Errorf("avisa de la tarea bloqueada: %v", sent)
	}
}

func TestWatchOthersWaiting(t *testing.T) {
	since := time.Now().Add(-(3*time.Hour + 5*time.Minute + 30*time.Second))
	others := []engine.View{
		{ID: "A-1", Phase: flow.Contract, Gate: "contract", GateSince: since},
		{ID: "A-2", Phase: flow.Implementing, Since: &since},
	}
	var b strings.Builder
	watchOthers(&b, bannerPlain, others)
	got := b.String()
	if !strings.Contains(got, "A-1 · contract · espera aprobar el contrato (pruebas y firmas) · hace 3h05m") {
		t.Errorf("la que espera lleva acción y hace <dur>: %q", got)
	}
	if strings.Contains(got, "A-2 · implementing · espera") || !strings.Contains(got, "A-2 · implementing · ") {
		t.Errorf("la que no espera sigue con su siguiente paso: %q", got)
	}
}

func TestStatusListWaitingSince(t *testing.T) {
	env, tr, id := blockedTask(t, "tracker: { adapter: local }\n")
	other, err := tr.Create(t.Context(), "Otra", "")
	if err != nil {
		t.Fatal(err)
	}
	if c, _, raw := runJSON(t, env, "start", other.ID, "--lane", "light"); c != 0 {
		t.Fatalf("start: %s", raw)
	}
	code, out, _ := hookRun(t, env, "", "status")
	if code != 0 || !strings.Contains(out, "2 tareas en curso") {
		t.Fatalf("lista de varias tareas: %d %q", code, out)
	}
	// Con 2+ tareas, status muestra la tabla de sesiones (GH-212):
	// ID CARRIL FASE TURNO ESPERA DESDE WORKTREE.
	var mine, theirs []string
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case id:
			mine = f
		case other.ID:
			theirs = f
		}
	}
	if len(mine) < 7 || mine[3] != "TÚ" || mine[len(mine)-2] == "-" {
		t.Errorf("la que espera lleva turno TÚ, qué espera y desde cuándo: %q", mine)
	}
	if len(theirs) < 7 || theirs[3] != "AGENTE" {
		t.Errorf("la que no espera a la persona va con turno AGENTE: %q", theirs)
	}
}
