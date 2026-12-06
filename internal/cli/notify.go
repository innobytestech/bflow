package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"

	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/store"
)

// Aviso al humano cuando una tarea espera su decisión. Corre al terminar el
// turno de la sesión principal (hook Stop): si Claude pregunta algo y la
// persona está en otra ventana, la notificación del sistema la trae de vuelta.
// Un aviso por espera; nunca en CI ni sin escritorio.

// gateAction es lo que la persona tiene que hacer en cada gate, en palabras
// llanas (el panel y las notificaciones).
var gateAction = map[string]string{
	string(flow.GateLane):        "elegir el carril",
	string(flow.GateDiscovery):   "cerrar el discovery",
	string(flow.GateSpec):        "aprobar la spec",
	string(flow.GateSplit):       "decidir si se divide la feature",
	string(flow.GateContract):    "aprobar el contrato (pruebas y firmas)",
	string(flow.GateDecision):    "tomar una decisión que pidió el agente",
	string(flow.GatePause):       "dar permiso para la revisión",
	string(flow.GateRounds):      "decidir tras varias rondas de calidad rechazadas",
	string(flow.GateQuestions):   "contestar las preguntas de producto",
	string(flow.GateWalkthrough): "recorrer el cambio y aprobar el PR",
	"freeze_allow":               "correr bflow freeze --allow",
	"budget":                     "decidir sobre el presupuesto",
}

// humanAction dice qué espera la tarea de la persona ("" si nada).
func humanAction(v engine.View) string {
	switch {
	case v.Blocked != "":
		return "desbloquear la tarea: " + truncate(v.Blocked, 80)
	case v.Gate != "":
		return gateText(v.Gate)
	case v.Next.Action == output.ActionAsk && v.Next.Gate != "":
		return gateText(v.Next.Gate)
	}
	return ""
}

func gateText(g string) string {
	if a, ok := gateAction[g]; ok {
		return a
	}
	return "decidir la gate " + g
}

// notifyCmd arma el comando que muestra la notificación. El texto va en
// variables de entorno, nunca dentro del script: así no hay que escaparlo.
func notifyCmd(goos string, getenv func(string) string, lookPath func(string) (string, error)) ([]string, error) {
	if getenv("CI") != "" {
		return nil, fmt.Errorf("%w: CI", errNoDesktop)
	}
	switch goos {
	case "windows":
		// Toast de Windows con el AppID de Windows PowerShell (5.1 trae WinRT).
		const ps = `[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] > $null
$x = New-Object Windows.Data.Xml.Dom.XmlDocument
$t = [Security.SecurityElement]::Escape($env:BFLOW_TITLE); $b = [Security.SecurityElement]::Escape($env:BFLOW_BODY)
$x.LoadXml("<toast><visual><binding template='ToastGeneric'><text>$t</text><text>$b</text></binding></visual></toast>")
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe').Show([Windows.UI.Notifications.ToastNotification]::new($x))`
		return []string{"powershell.exe", "-NoProfile", "-NonInteractive", "-Command", ps}, nil
	case "darwin":
		if getenv("SSH_CONNECTION") != "" {
			return nil, fmt.Errorf("%w: sesión SSH", errNoDesktop)
		}
		return []string{"osascript", "-e", `display notification (system attribute "BFLOW_BODY") with title (system attribute "BFLOW_TITLE")`}, nil
	}
	if getenv("DISPLAY") == "" && getenv("WAYLAND_DISPLAY") == "" {
		return nil, fmt.Errorf("%w: no hay DISPLAY ni WAYLAND_DISPLAY", errNoDesktop)
	}
	if _, err := lookPath("notify-send"); err != nil {
		return nil, fmt.Errorf("%w: falta notify-send", errNoDesktop)
	}
	return []string{"sh", "-c", `exec notify-send -a bflow "$BFLOW_TITLE" "$BFLOW_BODY"`}, nil
}

// waiting describe una espera de una persona; lo usan aviso, watch y status.
type waiting struct {
	Gate   string    // nombre de la gate, "freeze_allow", "budget" o "blocked"
	Action string    // humanAction en palabras llanas
	Since  time.Time // GateSince; si es cero, *v.Since (bloqueo, freeze_allow)
}

// age es "<pref><dur>" desde que empezó la espera; vacío si no se sabe cuándo.
func (w waiting) age(now time.Time, pref string) string {
	if w.Since.IsZero() {
		return ""
	}
	return pref + dur(now.Sub(w.Since))
}

// waitingFor dice si la tarea espera a una persona y desde cuándo.
func waitingFor(v engine.View) (waiting, bool) {
	w := waiting{Action: humanAction(v), Since: v.GateSince}
	switch {
	case w.Action == "":
		return waiting{}, false
	case v.Blocked != "":
		w.Gate = "blocked"
	case v.Gate != "":
		w.Gate = v.Gate
	default:
		w.Gate = v.Next.Gate
	}
	if w.Since.IsZero() && v.Since != nil {
		w.Since = *v.Since
	}
	return w, true
}

// notified recuerda, por tarea, la última espera avisada y el último aviso.
type notified struct {
	What  string    `json:"what"`  // Gate + "|" + Blocked
	Since time.Time `json:"since"` // inicio de la espera
	Last  time.Time `json:"last"`  // último aviso o recordatorio
}

// notifySendTimeout acota cada aviso y notifyBudget toda la pasada: un sender
// lento no retiene al hook más de notifyBudget.
const (
	notifySendTimeout = 5 * time.Second
	notifyBudget      = 10 * time.Second
)

// notifyViews decide y manda los avisos de views; devuelve los cuerpos enviados.
// remind <= 0 apaga los recordatorios. El lock notified.json.lock (2 s) se toma
// para decidir y otra vez para guardar, nunca mientras se manda: los avisos
// salen en serie, en el orden de views, cada uno con tope de notifySendTimeout y
// todos dentro de notifyBudget; los que no alcanzan quedan para la siguiente pasada.
func notifyViews(storeDir string, views []engine.View, remind time.Duration, now time.Time,
	send func(title, body string) error) []string {
	p := filepath.Join(storeDir, "cache", "notified.json")
	if store.EnsureDirFor(p) != nil {
		return nil
	}
	unlock, err := store.LockFile(p+".lock", 2*time.Second, time.Minute)
	if err != nil {
		return nil
	}
	// Un formato viejo (un solo objeto) no se lee como mapa: se descarta.
	old := map[string]notified{}
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, &old)
	}
	type item struct {
		id, body string
		cur      notified
		same     bool // misma espera que la avisada antes
		prevLast time.Time
		ok       bool
		tried    bool
	}
	var items []*item
	for _, v := range views {
		w, ok := waitingFor(v)
		if !ok {
			continue
		}
		it := &item{id: v.ID, cur: notified{What: w.Gate + "|" + v.Blocked, Since: w.Since}}
		prev, had := old[v.ID]
		it.prevLast = prev.Last
		it.same = had && prev.What == it.cur.What && prev.Since.Equal(it.cur.Since)
		switch {
		case !it.same || prev.Last.IsZero():
			it.body = "Espera tu decisión: " + w.Action
		case remind > 0 && now.Sub(prev.Last) >= remind:
			it.body = "Sigue esperando (hace " + dur(now.Sub(w.Since).Round(time.Minute)) + "): " + w.Action
		}
		items = append(items, it)
	}
	unlock()

	deadline := time.Now().Add(notifyBudget)
	for _, it := range items {
		if it.body == "" {
			continue
		}
		left := time.Until(deadline)
		if left <= 0 {
			break
		}
		it.tried = true
		done := make(chan error, 1)
		go func(it *item) { done <- send("bflow · "+it.id, it.body) }(it)
		select {
		case err := <-done:
			it.ok = err == nil
		case <-time.After(min(notifySendTimeout, left)):
		}
	}

	next := map[string]notified{}
	var sent []string
	for _, it := range items {
		switch {
		case it.body == "":
			it.cur.Last = it.prevLast
		case it.ok && it.tried:
			it.cur.Last = now
			sent = append(sent, it.body)
		case it.same:
			it.cur.Last = it.prevLast
		}
		next[it.id] = it.cur
	}
	unlock, err = store.LockFile(p+".lock", 2*time.Second, time.Minute)
	if err != nil {
		return sent
	}
	defer unlock()
	if b, err := json.Marshal(next); err == nil {
		_ = store.WriteAtomic(p, b)
	}
	return sent
}

// sendNotification muestra la notificación. Espera a que termine (con tope):
// si el hook corre en un grupo de procesos que se cierra al acabar, un
// proceso suelto moriría antes de mostrarla.
func sendNotification(title, body string) error {
	args, err := notifyCmd(goos, os.Getenv, exec.LookPath)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Env = append(os.Environ(), "BFLOW_TITLE="+title, "BFLOW_BODY="+body)
	return cmd.Run()
}

// notifySend manda la notificación; las pruebas lo cambian.
var notifySend = sendNotification

// watchNotifyEvery es cada cuánto bflow watch corre el aviso.
const watchNotifyEvery = 30 * time.Second

// notifyThrottle limita el aviso de bflow watch: uno cada watchNotifyEvery y
// nunca dos a la vez.
type notifyThrottle struct {
	last time.Time
	busy atomic.Bool
}

// fire corre run en segundo plano si toca y no hay otro en curso.
func (t *notifyThrottle) fire(now time.Time, run func()) bool {
	if now.Sub(t.last) < watchNotifyEvery || !t.busy.CompareAndSwap(false, true) {
		return false
	}
	t.last = now
	go func() {
		defer t.busy.Store(false)
		run()
	}()
	return true
}

// notifyAll avisa de todas las tareas que esperan a una persona si ui.notify no
// está apagado. Es variable para que las pruebas vean cuándo se llama.
var notifyAll = func(e *engine.Engine) {
	if n := e.Cfg.UI.Notify; n != nil && !*n {
		return
	}
	remind, err := e.Cfg.UI.RemindEvery()
	if err != nil {
		return
	}
	ctx := context.Background()
	views, err := e.Views(ctx)
	if err != nil {
		return
	}
	// Views no trae las pseudo-gates (freeze_allow, budget): Status sí.
	for i, v := range views {
		if full, err := e.Status(ctx, v.ID); err == nil {
			views[i] = full
		}
	}
	notifyViews(e.Store.Dir(), views, remind, time.Now(), notifySend)
}
