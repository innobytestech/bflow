package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/flow"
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
}

// humanAction dice qué espera la tarea de la persona ("" si nada).
func humanAction(v engine.View) string {
	switch {
	case v.Blocked != "":
		return "desbloquear la tarea: " + truncate(v.Blocked, 80)
	case v.Gate != "":
		if a, ok := gateAction[v.Gate]; ok {
			return a
		}
		return "decidir la gate " + v.Gate
	}
	return ""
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

// waitingFor dice si la tarea espera a una persona y desde cuándo.
func waitingFor(v engine.View) (waiting, bool) {
	return waiting{}, false
}

// notified recuerda, por tarea, la última espera avisada y el último aviso.
type notified struct {
	What  string    `json:"what"`  // Gate + "|" + Blocked
	Since time.Time `json:"since"` // inicio de la espera
	Last  time.Time `json:"last"`  // último aviso o recordatorio
}

// notifyViews decide y manda los avisos de views; devuelve los cuerpos enviados.
// remind <= 0 apaga los recordatorios. Toma el lock notified.json.lock (2 s).
func notifyViews(storeDir string, views []engine.View, remind time.Duration, now time.Time,
	send func(title, body string) error) []string {
	return nil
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

// notifyAll avisa de todas las tareas que esperan a una persona si ui.notify no
// está apagado. Es variable para que las pruebas vean cuándo se llama.
var notifyAll = func(e *engine.Engine) {}
