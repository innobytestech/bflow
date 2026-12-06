package cli

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/i18n"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/tracker/trackertest"
)

func TestUIHandler(t *testing.T) {
	since := time.Date(2026, 9, 29, 13, 0, 0, 0, time.UTC)
	v := engine.View{ID: "API-7", Lane: flow.Light, Phase: flow.Spec, Gate: "spec", GateSince: since, Since: &since,
		Phases: flow.DefaultLanes()[flow.Light], Upcoming: flow.Step{Phase: flow.Implementing, Agents: []string{"implementer"}},
		Next: output.Next{Action: output.ActionAsk}}
	var asked string
	h := uiHandler([]string{"127.0.0.1:7719"}, func(key string) (panelState, error) {
		asked = key
		return buildPanel("dev", watchData{Repo: "api", Active: &v}, since.Add(time.Minute)), nil
	})
	get := func(host, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := get("evil.example:7719", "/api/state"); w.Code != http.StatusForbidden {
		t.Errorf("Host ajeno (DNS rebinding): %d", w.Code)
	}
	if w := get("127.0.0.1:7719", "/"); w.Code != 200 || !strings.Contains(w.Body.String(), "Avisarme cuando me toque") || w.Header().Get("Content-Security-Policy") == "" {
		t.Errorf("página: %d %v", w.Code, w.Header())
	}
	if w := get("127.0.0.1:7719", "/fonts/Jersey10.woff2"); w.Code != 200 || w.Body.Len() < 1000 {
		t.Errorf("fuente: %d", w.Code)
	}
	w := get("127.0.0.1:7719", "/api/state?repo=ab12cd34")
	if asked != "ab12cd34" {
		t.Errorf("repo pedido: %q", asked)
	}
	var ps panelState
	if err := json.Unmarshal(w.Body.Bytes(), &ps); err != nil {
		t.Fatal(err)
	}
	tk := ps.Task
	if tk == nil || !tk.Waiting || tk.Now == nil || !tk.Now.Human || tk.Now.Text != "aprobar la spec" || tk.Next.Text != "implementer implementa las tareas de la spec" {
		t.Fatalf("estado: %+v", tk)
	}
	if p := tk.Phases; p[0].State != "current" || !p[0].Stop || p[1].State != "pending" || p[1].Stop || len(p) != 6 {
		t.Errorf("fases: %+v", tk.Phases)
	}
	if w := get("127.0.0.1:7719", "/otra"); w.Code != http.StatusNotFound {
		t.Errorf("ruta desconocida: %d", w.Code)
	}
}

// La página dibuja el mismo banner que la terminal.
func TestUIPageBanner(t *testing.T) {
	for _, l := range bannerWord {
		if !strings.Contains(string(uiPage), `"`+l+`"`) {
			t.Errorf("la página no tiene la línea del banner %q", l)
		}
	}
}

// R18 (GH-46): la página cabe en una pantalla, con ventana de detalle y sidebar de repos.
func TestUIPageOneScreen(t *testing.T) {
	page := string(uiPage)
	for _, want := range []string{"100dvh", `<dialog id="calls"`, `id="repos"`, `id="shell"`} {
		if !strings.Contains(page, want) {
			t.Errorf("la página debe tener %q", want)
		}
	}
	for _, bad := range []string{"<details", `id="foot"`, `id="net"`} {
		if strings.Contains(page, bad) {
			t.Errorf("la página no debe tener %q", bad)
		}
	}
}

// R1, R15, R16, R17, R19: sidebar de repos en lugar de la tira de chips.
func TestUIPageSidebar(t *testing.T) {
	page := string(uiPage)
	for _, want := range []string{`<aside class="side`, `id="repos"`, `id="repo-list"`, `id="repos-collapse"`,
		`id="repos-open"`, `id="repos-close"`, "bflow.sidebar-collapsed", "position: sticky", "(hover: none)"} {
		if !strings.Contains(page, want) {
			t.Errorf("la página debe tener %q", want)
		}
	}
	for _, bad := range []string{`<nav class="repos"`, `class="chip`} {
		if strings.Contains(page, bad) {
			t.Errorf("la página no debe tener %q", bad)
		}
	}
}

// R7-R14: ocultar repos, deshacer, lista de ocultos y estado de todos ocultos.
func TestUIPageHiddenRepos(t *testing.T) {
	page := string(uiPage)
	for _, want := range []string{"bflow.hidden-repos", `id="hidden-toggle"`, "aria-expanded", `id="hidden-list"`,
		`id="undo"`, `role="status"`, "Deshacer", "Mostrar", "Quitar", "UNDO_MS = 6000", `id="all-hidden"`,
		"function loadHidden", "function saveHidden", "function repoRank", "function sortRepos",
		"function ensureVisibleSelection"} {
		if !strings.Contains(page, want) {
			t.Errorf("la página debe tener %q", want)
		}
	}
}

// R12: todo acceso a localStorage va en try/catch, incluidas las claves nuevas.
func TestUIPageStorageGuarded(t *testing.T) {
	var hidden, collapsed bool
	for _, line := range strings.Split(string(uiPage), "\n") {
		if !strings.Contains(line, "localStorage.") {
			continue
		}
		if !strings.Contains(line, "try {") {
			t.Errorf("localStorage sin try/catch: %s", strings.TrimSpace(line))
		}
		hidden = hidden || strings.Contains(line, "HIDDEN_KEY")
		collapsed = collapsed || strings.Contains(line, "COLLAPSED_KEY")
	}
	if !hidden || !collapsed {
		t.Errorf("faltan accesos protegidos a HIDDEN_KEY (%v) o COLLAPSED_KEY (%v)", hidden, collapsed)
	}
}

func TestBrowserCmd(t *testing.T) {
	if c, err := browserCmd("windows", env(), "http://127.0.0.1:7719/"); err != nil || c[0] != "rundll32" {
		t.Errorf("windows: %v %v", c, err)
	}
	if c, err := browserCmd("linux", env("DISPLAY", ":0"), "u"); err != nil || c[0] != "xdg-open" {
		t.Errorf("linux: %v %v", c, err)
	}
	if _, err := browserCmd("darwin", env("CI", "1"), "u"); !errors.Is(err, errNoDesktop) {
		t.Errorf("CI: %v", err)
	}
}

func TestRenderPanelClosedOutside(t *testing.T) {
	loc := i18n.DefaultBundle().New("es")
	got := renderPanel(engine.PanelReport{ClosedOutside: []engine.ClosedOutside{
		{ID: "GH-13", From: flow.Implementing, Reason: "tracker"},
		{ID: "GH-14", From: flow.Implementing, Reason: "pr", PR: 30},
	}}, bannerOff, loc)
	for _, want := range []string{"GH-13 cerrada: terminada fuera de esta copia (tracker)", "GH-14 cerrada: terminada fuera de esta copia (PR #30 mergeado)"} {
		if !strings.Contains(got, want) {
			t.Errorf("falta %q en:\n%s", want, got)
		}
	}
}

// GH-52: el panel avisa cuando el binario instalado cambió tras arrancar.
func TestStaleCheck(t *testing.T) {
	cur := "a"
	s := newStaleCheck(func() string { return cur })
	if s.Stale() {
		t.Error("recién arrancado no está viejo")
	}
	cur = "b"
	if !s.Stale() {
		t.Error("el binario cambió: debe avisar")
	}
	cur = ""
	if s.Stale() {
		t.Error("sin bflow en el PATH no se avisa")
	}
	var none *staleCheck
	if none.Stale() {
		t.Error("sin chequeo no se avisa")
	}
}

func TestPanelStaleInState(t *testing.T) {
	cur := "a"
	s := &uiServer{stale: newStaleCheck(func() string { return cur })}
	ps := buildPanel("dev", watchData{Repo: "api"}, time.Now())
	ps.Stale = s.stale.Stale()
	b, _ := json.Marshal(ps)
	if strings.Contains(string(b), `"stale"`) {
		t.Errorf("sin cambio no debe salir stale: %s", b)
	}
	cur = "b"
	ps.Stale = s.stale.Stale()
	b, _ = json.Marshal(ps)
	if !strings.Contains(string(b), `"stale":true`) {
		t.Errorf("con cambio debe salir stale: %s", b)
	}
}

func TestRenderWatchStale(t *testing.T) {
	out := renderWatch(bannerOff, "dev", watchData{Repo: "api", Stale: true}, time.Now(), 0)
	if !strings.Contains(out, "restart the panel") {
		t.Errorf("watch no avisa: %s", out)
	}

	b, _ := i18n.Load()
	outEs := renderWatch(bannerOff, "dev", watchData{Repo: "api", Stale: true}, time.Now(), 0, b.New("es"))
	if !strings.Contains(outEs, "reinicia el panel") {
		t.Errorf("watch es no avisa: %s", outEs)
	}
}

func TestHumanStopContract(t *testing.T) {
	if !humanStop(flow.Contract, true) {
		t.Error("con gate contract es parada humana")
	}
	if humanStop(flow.Contract, false) {
		t.Error("sin gate contract no es parada")
	}
	if !humanStop(flow.Spec, false) || humanStop(flow.Implementing, true) {
		t.Error("las demás paradas no cambian")
	}
}

func stripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func sessionViews(now time.Time) []engine.View {
	a, b := now.Add(-2*time.Hour), now.Add(-90*time.Second)
	return []engine.View{
		{ID: "GH-3", Lane: flow.Full, Phase: flow.Implementing, Turn: "human", Waiting: "gate questions", WaitingSince: &a, Worktree: `C:\work\app-gh-3`},
		{ID: "GH-212", Lane: flow.Light, Phase: flow.Quality, Turn: "agent", Waiting: "agentes: reviewer", WaitingSince: &b},
	}
}

func TestRenderSessionsTable(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	plain := renderSessions(sessionViews(now), bannerOff, now)
	lines := strings.Split(strings.TrimRight(plain, "\n"), "\n")
	if len(lines) != 4 || lines[0] != "bflow: 2 tareas en curso" {
		t.Fatalf("primera línea y una fila por tarea:\n%s", plain)
	}
	hdr := strings.Fields(lines[1])
	if strings.Join(hdr, " ") != "ID CARRIL FASE TURNO ESPERA DESDE WORKTREE" {
		t.Errorf("encabezado: %q", lines[1])
	}
	for _, want := range [][]string{
		{"GH-3", "full", "implementing", "TÚ", "gate questions", "2h00m", "app-gh-3"},
		{"GH-212", "light", "quality", "AGENTE", "agentes: reviewer", "1m", "-"},
	} {
		row := lines[2]
		if want[0] == "GH-212" {
			row = lines[3]
		}
		for _, w := range want {
			if !strings.Contains(row, w) {
				t.Errorf("la fila de %s no trae %q: %q", want[0], w, row)
			}
		}
	}
	// columnas alineadas por el ancho del texto sin color
	col := strings.Index(lines[1], "CARRIL")
	if strings.Index(lines[2], "full") != col || strings.Index(lines[3], "light") != col {
		t.Errorf("columnas desalineadas:\n%s", plain)
	}
	color := renderSessions(sessionViews(now), bannerColor, now)
	if !strings.Contains(color, "\x1b["+taskColor("GH-3")+"mGH-3") {
		t.Errorf("el ID va en su color: %q", color)
	}
	if stripANSI(color) != plain {
		t.Errorf("con color alinea igual que sin color:\n%s\n%s", stripANSI(color), plain)
	}
	if strings.Contains(plain, "\x1b") {
		t.Error("sin color no hay secuencias")
	}
}

func TestStatusListSessionsJSON(t *testing.T) {
	tr := trackertest.NewMemory()
	env := ghEnv(t, "tracker: { adapter: local }\n", tr)
	var ids []string
	for _, title := range []string{"Uno", "Dos"} {
		task, _ := tr.Create(context.Background(), title, "")
		if c, _, _ := runJSON(t, env, "start", task.ID, "--lane", "light"); c != 0 {
			t.Fatalf("start %s: %d", task.ID, c)
		}
		ids = append(ids, task.ID)
	}
	code, out, raw := runJSON(t, env, "status")
	if code != 0 || out["code"] != "status_list" {
		t.Fatalf("code %d: %s", code, raw)
	}
	if strings.Contains(raw, "\x1b") {
		t.Errorf("--json nunca lleva secuencias de color: %q", raw)
	}
	next, _ := out["next"].(map[string]any)
	if next["action"] != "ask" || next["skill"] != "sessions" || next["question"] != "¿Con qué tarea sigues?" {
		t.Fatalf("next: %v", next)
	}
	display, _ := next["display"].(string)
	opts, _ := next["options"].([]any)
	if len(opts) != 2 {
		t.Fatalf("opciones: %v", opts)
	}
	for _, o := range opts {
		m := o.(map[string]any)
		id, _ := m["id"].(string)
		if m["command"] != "bflow status "+id || !slices.Contains(ids, id) || !strings.Contains(display, id) {
			t.Errorf("opción %v", m)
		}
	}
	tasks, _ := out["data"].(map[string]any)["tasks"].([]any)
	for _, tk := range tasks {
		m := tk.(map[string]any)
		if m["turn"] != "agent" && m["turn"] != "human" || m["waiting"] == "" || m["waiting_since"] == nil {
			t.Errorf("la vista trae turn, waiting y waiting_since: %v", m)
		}
	}
}

// El panel va con palabras en color, sin emojis.
func TestRenderPanelNoEmojis(t *testing.T) {
	rep := engine.PanelReport{
		Closed:        []string{"GH-1"},
		ClosedOutside: []engine.ClosedOutside{{ID: "GH-2", From: flow.Implementing, Reason: "tracker"}},
		Items: []engine.PanelItem{
			{ID: "GH-3", Title: "espera", Phase: flow.Implementing, Gate: "questions", Hours: 3},
			{ID: "GH-4", Title: "sla", Phase: flow.Quality, SLA: true},
			{ID: "GH-5", Title: "vencida", Phase: flow.Quality, Overdue: true, Due: "2026-11-01"},
		},
		More:     2,
		Reminded: []string{"GH-4"},
		Warnings: []string{"algo pasó"},
	}
	loc := i18n.DefaultBundle().New("es")
	plain := renderPanel(rep, bannerOff, loc)
	for _, r := range plain {
		if r >= 0x2600 {
			t.Errorf("emoji o símbolo %q en:\n%s", r, plain)
			break
		}
	}
	for _, want := range []string{"cerrada", "ESPERA", "SLA", "VENCIDA", "aviso: algo pasó", "GH-3"} {
		if !strings.Contains(plain, want) {
			t.Errorf("falta %q en:\n%s", want, plain)
		}
	}
	color := renderPanel(rep, bannerColor, loc)
	for _, want := range []string{"\x1b[" + cDone + "mcerrada", "\x1b[" + cHuman + "mESPERA", "\x1b[1;31mSLA", "\x1b[1;31mVENCIDA", "\x1b[" + taskColor("GH-3") + "mGH-3"} {
		if !strings.Contains(color, want) {
			t.Errorf("falta %q en el panel con color:\n%q", want, color)
		}
	}
	if stripANSI(color) != plain {
		t.Errorf("el color no cambia el texto")
	}
}
