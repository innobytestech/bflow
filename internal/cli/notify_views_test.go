package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/store"
	"innobytes.tech/bflow/internal/testutil"
)

var t0 = time.Date(2026, 9, 29, 13, 26, 0, 0, time.UTC)

func contractView(id string) engine.View {
	return engine.View{ID: id, Phase: flow.Contract, Gate: "contract", GateSince: t0}
}

type sink struct {
	mu   sync.Mutex
	sent []string
}

// send ordena lo recibido: los avisos salen en paralelo.
func (s *sink) send(title, body string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sent = append(s.sent, title+" | "+body)
	sort.Strings(s.sent)
	return nil
}

func TestWaitingFor(t *testing.T) {
	w, ok := waitingFor(contractView("A-1"))
	if !ok || w.Gate != "contract" || w.Action != "aprobar el contrato (pruebas y firmas)" || !w.Since.Equal(t0) {
		t.Errorf("gate: %+v %v", w, ok)
	}
	since := t0.Add(time.Hour)
	w, ok = waitingFor(engine.View{ID: "A-2", Phase: flow.Implementing, Blocked: "falta acceso a la BD", Since: &since})
	if !ok || w.Gate != "blocked" || w.Action != "desbloquear la tarea: falta acceso a la BD" || !w.Since.Equal(since) {
		t.Errorf("blocked: %+v %v", w, ok)
	}
	w, ok = waitingFor(engine.View{ID: "A-3", Phase: flow.Contract, Since: &since,
		Next: output.Next{Action: output.ActionAsk, Gate: "freeze_allow"}})
	if !ok || w.Gate != "freeze_allow" || w.Action != "correr bflow freeze --allow" || !w.Since.Equal(since) {
		t.Errorf("freeze_allow por next: %+v %v", w, ok)
	}
	w, ok = waitingFor(engine.View{ID: "A-4", Phase: flow.Implementing, Since: &since, Next: output.Next{Action: output.ActionAsk, Gate: "budget"}})
	if !ok || w.Action != "decidir sobre el presupuesto" {
		t.Errorf("budget por next: %+v %v", w, ok)
	}
	if _, ok := waitingFor(engine.View{ID: "A-5", Phase: flow.Implementing, Since: &since}); ok {
		t.Error("una tarea sin espera no espera")
	}
}

func TestNotifyViewsEveryWaitingTask(t *testing.T) {
	dir := testutil.TempDir(t)
	var s sink
	views := []engine.View{contractView("A-1"), {ID: "A-2", Phase: flow.Implementing}, contractView("A-3")}
	got := notifyViews(dir, views, 30*time.Minute, t0, s.send)
	if len(got) != 2 || got[0] != "Espera tu decisión: aprobar el contrato (pruebas y firmas)" {
		t.Fatalf("cuerpos: %v", got)
	}
	if len(s.sent) != 2 || !strings.HasPrefix(s.sent[0], "bflow · A-1 | ") || !strings.HasPrefix(s.sent[1], "bflow · A-3 | ") {
		t.Errorf("un aviso por tarea que espera, no por la activa: %v", s.sent)
	}
}

func TestNotifyViewsOncePerWait(t *testing.T) {
	dir := testutil.TempDir(t)
	var s sink
	v := contractView("API-7")
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0, s.send); len(got) != 1 {
		t.Fatalf("primer aviso: %v", got)
	}
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(5*time.Minute), s.send); len(got) != 0 {
		t.Errorf("la misma espera no se avisa dos veces: %v", got)
	}
	v.Gate, v.GateSince = "decision", t0.Add(3*time.Minute)
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(6*time.Minute), s.send); len(got) != 1 || !strings.Contains(got[0], "tomar una decisión") {
		t.Errorf("gate nueva avisa de inmediato: %v", got)
	}
	v.Gate, v.Blocked = "", "falta acceso a la BD"
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(7*time.Minute), s.send); len(got) != 1 || got[0] != "Espera tu decisión: desbloquear la tarea: falta acceso a la BD" {
		t.Errorf("bloqueada: %v", got)
	}
	if len(s.sent) != 3 {
		t.Errorf("enviados: %v", s.sent)
	}
}

func TestNotifyViewsRemind(t *testing.T) {
	dir := testutil.TempDir(t)
	var s sink
	v := contractView("API-7")
	notifyViews(dir, []engine.View{v}, 30*time.Minute, t0, s.send)
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(29*time.Minute), s.send); len(got) != 0 {
		t.Errorf("antes del intervalo no recuerda: %v", got)
	}
	got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(31*time.Minute), s.send)
	if len(got) != 1 || got[0] != "Sigue esperando (hace 31m): aprobar el contrato (pruebas y firmas)" {
		t.Errorf("recordatorio: %v", got)
	}
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(50*time.Minute), s.send); len(got) != 0 {
		t.Errorf("el intervalo corre desde el último aviso: %v", got)
	}
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(62*time.Minute), s.send); len(got) != 1 {
		t.Errorf("segundo recordatorio: %v", got)
	}

	dir2 := testutil.TempDir(t)
	if got := notifyViews(dir2, []engine.View{v}, 0, t0, s.send); len(got) != 1 {
		t.Fatalf("con remind 0 sí hay primer aviso: %v", got)
	}
	if got := notifyViews(dir2, []engine.View{v}, 0, t0.Add(10*time.Hour), s.send); len(got) != 0 {
		t.Errorf("con remind 0 no hay recordatorios: %v", got)
	}
}

func readNotified(t *testing.T, dir string) map[string]notified {
	t.Helper()
	m := map[string]notified{}
	b, err := os.ReadFile(filepath.Join(dir, "cache", "notified.json"))
	if err != nil {
		return m
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("notified.json: %v\n%s", err, b)
	}
	return m
}

func TestNotifyViewsForgetsResolved(t *testing.T) {
	dir := testutil.TempDir(t)
	var s sink
	v := contractView("API-7")
	notifyViews(dir, []engine.View{v, contractView("API-8")}, 30*time.Minute, t0, s.send)
	if len(readNotified(t, dir)) != 2 {
		t.Fatalf("dos esperas anotadas: %v", readNotified(t, dir))
	}
	notifyViews(dir, []engine.View{{ID: "API-7", Phase: flow.Implementing}}, 30*time.Minute, t0.Add(time.Minute), s.send)
	if m := readNotified(t, dir); len(m) != 0 {
		t.Errorf("la que ya no espera y la que ya no está en curso se olvidan: %v", m)
	}
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(2*time.Minute), s.send); len(got) != 1 {
		t.Errorf("una espera nueva avisa de inmediato: %v", got)
	}
}

func TestNotifyViewsSendFails(t *testing.T) {
	dir := testutil.TempDir(t)
	v := contractView("API-7")
	got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0, func(string, string) error { return errNoDesktop })
	if len(got) != 0 {
		t.Errorf("si el envío falla no se cuenta: %v", got)
	}
	if n, ok := readNotified(t, dir)["API-7"]; ok && !n.Last.IsZero() {
		t.Errorf("si el envío falla no se anota Last: %+v", n)
	}
	var s sink
	if got := notifyViews(dir, []engine.View{v}, 30*time.Minute, t0.Add(time.Minute), s.send); len(got) != 1 || !strings.HasPrefix(got[0], "Espera tu decisión") {
		t.Errorf("tras un envío fallido se vuelve a intentar como primer aviso: %v", got)
	}
}

func TestNotifyViewsLockBusy(t *testing.T) {
	dir := testutil.TempDir(t)
	lock := filepath.Join(dir, "cache", "notified.json.lock")
	if err := store.EnsureDirFor(lock); err != nil {
		t.Fatal(err)
	}
	unlock, err := store.LockFile(lock, time.Second, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	var s sink
	start := time.Now()
	got := notifyViews(dir, []engine.View{contractView("API-7")}, 30*time.Minute, t0, s.send)
	if len(got) != 0 || len(s.sent) != 0 {
		t.Errorf("con el lock ocupado no avisa en esa pasada: %v %v", got, s.sent)
	}
	if d := time.Since(start); d < time.Second || d > 5*time.Second {
		t.Errorf("espera el lock unos 2 s y sigue: %v", d)
	}
}

func TestNotifyViewsOldFormat(t *testing.T) {
	dir := testutil.TempDir(t)
	p := filepath.Join(dir, "cache", "notified.json")
	if err := store.EnsureDirFor(p); err != nil {
		t.Fatal(err)
	}
	old := `{"id":"API-7","what":"contract|","since":"2026-09-29T13:26:00Z"}`
	if err := os.WriteFile(p, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	var s sink
	if got := notifyViews(dir, []engine.View{contractView("API-7")}, 30*time.Minute, t0, s.send); len(got) != 1 {
		t.Errorf("el formato viejo (un solo objeto) se ignora y se avisa: %v", got)
	}
	if n := readNotified(t, dir)["API-7"]; n.Last.IsZero() {
		t.Errorf("se reescribe en el formato nuevo (mapa por ID): %+v", n)
	}
}

func TestNotifyViewsSlowSenderBoundedAndUnlocked(t *testing.T) {
	dir := testutil.TempDir(t)
	release := make(chan struct{})
	defer close(release)
	slow := func(string, string) error { <-release; return nil }
	views := []engine.View{contractView("A-1"), contractView("A-2"), contractView("A-3")}
	start := time.Now()
	got := notifyViews(dir, views, 30*time.Minute, t0, slow)
	if el := time.Since(start); el > 8*time.Second {
		t.Errorf("tardó %v con tres tareas y sender lento", el)
	}
	if len(got) != 0 {
		t.Errorf("los avisos que vencen no cuentan como enviados: %v", got)
	}
	unlock, err := store.LockFile(filepath.Join(dir, "cache", "notified.json.lock"), 200*time.Millisecond, time.Minute)
	if err != nil {
		t.Fatalf("el lock quedó tomado: %v", err)
	}
	unlock()
}

func TestNotifyViewsSendsWithoutLock(t *testing.T) {
	dir := testutil.TempDir(t)
	var lockErr error
	send := func(string, string) error {
		u, err := store.LockFile(filepath.Join(dir, "cache", "notified.json.lock"), 100*time.Millisecond, time.Minute)
		if err != nil {
			lockErr = err
			return nil
		}
		u()
		return nil
	}
	notifyViews(dir, []engine.View{contractView("A-1")}, 30*time.Minute, t0, send)
	if lockErr != nil {
		t.Errorf("se mandó con el lock tomado: %v", lockErr)
	}
}

func TestNotifyThrottle(t *testing.T) {
	var th notifyThrottle
	release := make(chan struct{})
	ran := make(chan struct{}, 4)
	run := func() { ran <- struct{}{}; <-release }
	if !th.fire(t0, run) {
		t.Fatal("la primera vez corre")
	}
	<-ran
	if th.fire(t0.Add(watchNotifyEvery+time.Second), run) {
		t.Error("no corre mientras hay uno en curso")
	}
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for th.busy.Load() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if th.fire(t0.Add(watchNotifyEvery-time.Second), run) {
		t.Error("antes de 30 s no corre")
	}
	if !th.fire(t0.Add(watchNotifyEvery+time.Second), func() {}) {
		t.Error("pasados 30 s y libre, corre")
	}
}
