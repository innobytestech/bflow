package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/store"
	"innobytes.tech/bflow/internal/tracker/trackertest"
)

func memoryEnv(t *testing.T) *Env {
	t.Helper()
	return ghEnv(t, "tracker: { adapter: local }\nui: { notify: false }\n", trackertest.NewMemory())
}

func writeMemory(t *testing.T, env *Env, rel, content string) {
	t.Helper()
	p := filepath.Join(env.Dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestShowMemory_NoActiveTask(t *testing.T) {
	env := memoryEnv(t)
	if code, out := textOf(t, env, "show", "memory"); code != 0 || !strings.Contains(out, "(el repo todavía no tiene memoria)") {
		t.Errorf("sin fragmentos responde con éxito: %d %q", code, out)
	}
	writeMemory(t, env, "specs/A-1-x/memory.md", "## Mapa del repo\n- `a/`: algo\n## Trampas\n- cuidado con X\n")

	code, out := textOf(t, env, "show", "memory")
	if code != 0 || !strings.Contains(out, "cuidado con X (A-1)") || !strings.Contains(out, "`a/`: algo (A-1)") {
		t.Errorf("sin tarea activa arma todo: %d %q", code, out)
	}
	code, out = textOf(t, env, "show", "memory", "--section", "trampas")
	if code != 0 || !strings.Contains(out, "cuidado con X (A-1)") || strings.Contains(out, "algo (A-1)") {
		t.Errorf("--section trampas: %d %q", code, out)
	}
	code, got, raw := runJSON(t, env, "show", "memory", "--section", "nada")
	if code == 0 || got["code"] != "not_found" || !strings.Contains(raw, "convenciones") || !strings.Contains(raw, "decisiones") {
		t.Errorf("sección inválida: not_found y las válidas: %d %s", code, raw)
	}
	_, got, raw = runJSON(t, env, "show", "memory")
	data, _ := got["data"].(map[string]any)
	if data["what"] != "memory" || data["lines"] == nil || !strings.Contains(raw, "cuidado con X") {
		t.Errorf("data.what, data.lines y data.content: %s", raw)
	}
}

func TestStats_ScoutLine(t *testing.T) {
	env, e, id, _ := tokensEnv(t, true)
	if _, out := textOf(t, env, "stats"); strings.Contains(out, "scout: sin memoria") {
		t.Errorf("sin tokens del scout no hay línea:\n%s", out)
	}
	add := func(ev store.Entry) {
		t.Helper()
		ev.TS, ev.ID, ev.By = time.Now(), id, "dev"
		if err := e.Store.Append(ev); err != nil {
			t.Fatal(err)
		}
	}
	add(store.Entry{Event: "tokens", Agent: "scout", Data: map[string]any{"phase": "discovery", "tool": "claude", "input": 600, "output": 400}})
	add(store.Entry{Event: "scout_memory", Agent: "scout", Data: map[string]any{"lines": 12}})

	_, out := textOf(t, env, "stats")
	if !strings.Contains(out, "scout: sin memoria") || !strings.Contains(out, "con memoria") || !strings.Contains(out, "(1)") {
		t.Errorf("línea del scout:\n%s", out)
	}
	_, got, raw := runJSON(t, env, "stats")
	data, _ := got["data"].(map[string]any)
	sc, _ := data["scout"].(map[string]any)
	with, _ := sc["with_memory"].(map[string]any)
	without, _ := sc["without_memory"].(map[string]any)
	if with["tasks"] != float64(1) || with["avg_tokens"] != float64(1000) || without["tasks"] != float64(0) {
		t.Errorf("data.scout: %s", raw)
	}
}
