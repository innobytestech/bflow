# GH-214 · Avisar cuando una tarea espera a una persona

## Brief

**Objetivo:** toda tarea en curso que espere a una persona (gate, bloqueo o `freeze_allow`) avisa con una notificación del sistema al entrar a la espera y la recuerda cada 30 min, aunque no sea la tarea activa y sin importar si la sesión es de Claude Code u OpenCode.

**Entra**
- El aviso recorre todas las tareas en curso, no solo la activa (hoy `notifyActive` solo mira `e.Active`).
- Un aviso al entrar a cada espera y un recordatorio cada `ui.notify_remind` (30m por defecto, `0` lo apaga). `ui.notify: false` sigue apagando todo.
- Disparadores: el fin de turno que ya existe (Stop en Claude, `session.idle`/`session.execution.*` en OpenCode); el momento en que la sesión principal pregunta a la persona (PreToolUse de `AskUserQuestion` y hook `Notification` en Claude; `question` en OpenCode); y `bflow watch` abierto, como máximo cada 30 s.
- Comando nuevo `bflow hook notify`: el disparador común, silencioso, que nunca falla.
- `bflow watch` marca en "otras" qué tareas esperan y desde hace cuánto; `bflow status` sin ID cambia "gate X" por "espera X hace <dur>".
- Docs es/en y CHANGELOG.

**No entra**
- La tabla de sesiones y el color por tarea de `bflow status` (GH-212). Esta tarea solo agrega el helper `waitingFor`, que GH-212 debe reusar.
- Un proceso de fondo propio, avisos por correo o chat, y cambios en `bflow panel`/SLA.

**Decisiones nuevas**
- [N] Avisar también cuando la sesión principal pregunta. Hoy el leader pregunta con `AskUserQuestion`/`question` y el turno no termina, así que el Stop no llega hasta que la persona contesta: el aviso actual casi nunca sale. Se descarta quedarse solo con Stop.
- [N] Recordatorio sin demonio: solo corre cuando algo de bflow se ejecuta (un hook de cualquier sesión o `bflow watch`). Se descarta lanzar un proceso suelto o una tarea programada del sistema, porque dejaría procesos huérfanos. Consecuencia: sin sesiones activas ni watch abierto no hay recordatorio.
- [N] El hook `Notification` de Claude llama al mismo `bflow hook notify`. No distingue entre motivos: deduplica por espera y solo avisa de esperas de bflow, no de permisos de herramientas.
- [N] `.bflow/cache/notified.json` pasa a ser un mapa por ID con la última hora de aviso, protegido con lock. El formato viejo (un objeto) se ignora; a lo más se repite un aviso.
- [N] Una notificación por tarea (título `bflow · <ID>`), con la acción en palabras llanas; sin el título de la tarea.

**Riesgos**
- El PreToolUse de `AskUserQuestion` espera a que salga el toast (1–2 s en Windows) antes de mostrar la pregunta. Tope de 15 s en el hook.
- Varias sesiones y watch a la vez compiten por `notified.json`. El lock y la deduplicación evitan avisos dobles; si el lock está ocupado, no se avisa en esa pasada.
- OpenCode 2.x (plugin2) tiene otro modelo de eventos. Si no expone la herramienta `question` en `execute.before`, queda solo el fin de ejecución.
- Choca con GH-212 en `runStatus`; se coordina con el helper común.

**Tamaño:** M. Toca cli (notify, hook, watch, status), config, adapters de Claude y OpenCode, docs y CHANGELOG.

## Discovery

# Discovery GH-214

## Alcance
- Toda tarea en curso que entre a una gate humana (cualquier gate que espere a una persona: spec, decision, questions, walkthrough, handoff, freeze_allow, etc.) avisa con su ID y qué espera, aunque no sea la tarea activa (worktrees en paralelo).
- Un aviso al entrar a la espera y un recordatorio cada 30 min mientras siga esperando. Configurable en bflow.yaml (p. ej. `ui.notify_remind: 30m`; 0 = sin recordatorio). Se mantiene `ui.notify` para apagar todo.
- Mismo aviso en Claude Code y OpenCode (agnóstico al proveedor): Claude Code por sus hooks; OpenCode por el evento de sesión inactiva del plugin.
- Se reusa lo que ya existe: internal/cli/notify.go (notifyWaiting, sendNotification, toast de Windows/osascript/notify-send) y GateSince.

## Datos clave
- El recordatorio necesita algo que corra mientras la persona no está: la spec debe decidir el disparador (p. ej. `bflow watch` si está abierto, y/o el siguiente hook de cualquier sesión) sin dejar procesos huérfanos.
- `bflow status` sin ID ya marca "espera <gate> Nh"; GH-212 lo convierte en tabla (coordinar, no duplicar).

## Errores
- Si el sistema no tiene notificaciones (sin toast/notify-send) o CI=1: no falla, no avisa.

## Restricciones
- Sin emojis; texto plano.
- Sin coste de tokens: los avisos los manda bflow, no el agente.
- Docs es/en y CHANGELOG.

## Requirements

- **R1 [D]** CUANDO cualquier tarea en curso (no solo la activa) espera a una persona (tiene `Blocked`, una gate en `Gate`, o su `next` es `ask` con `Gate`, como `freeze_allow` o `budget`), y se corre un disparador (R6–R8), el sistema DEBE mandar una notificación con título `bflow · <ID>` y cuerpo `Espera tu decisión: <acción>`.
- **R2 [D]** CUANDO ya se avisó de una espera (misma tarea, mismo motivo y mismo inicio) y no se cumplió el intervalo de recordatorio, el sistema NO DEBE repetir el aviso.
- **R3 [D]** CUANDO una espera ya avisada sigue abierta y desde el último aviso pasó al menos `ui.notify_remind` (30m por defecto), el sistema DEBE mandar un recordatorio con cuerpo `Sigue esperando (hace <dur>): <acción>` y anotar la nueva hora.
- **R4 [D]** CUANDO `ui.notify_remind` es `0`, el sistema NO DEBE mandar recordatorios, aunque sí el primer aviso. CUANDO es una duración inválida o negativa, cargar la config DEBE fallar con un mensaje que dé un ejemplo válido.
- **R5 [D]** CUANDO `ui.notify` es `false`, no hay escritorio o `CI` está definido, el sistema NO DEBE avisar, y el disparador DEBE terminar sin error ni salida.
- **R6 [D]** CUANDO termina el turno de la sesión principal (`bflow hook tokens`, Claude u OpenCode), el sistema DEBE correr el aviso sobre todas las tareas (reemplaza a `notifyActive`).
- **R7 [N]** CUANDO la sesión principal está por preguntar a la persona (Claude: PreToolUse con matcher `AskUserQuestion` y el evento `Notification`; OpenCode: `tool.execute.before` de `question`), el adapter DEBE correr `bflow hook notify`.
- **R8 [N]** MIENTRAS `bflow watch` está abierto, el sistema DEBE correr el aviso como máximo una vez cada 30 s.
- **R9 [N]** CUANDO una tarea deja de esperar o ya no está en curso, el sistema DEBE borrar su entrada de `notified.json`, para que una espera nueva avise de inmediato.
- **R10 [N]** CUANDO otro proceso tiene el lock de `notified.json` por más de 2 s, el disparador NO DEBE avisar en esa pasada ni fallar.
- **R11 [D]** CUANDO `bflow watch` muestra otras tareas, cada una que espera DEBE llevar `espera <acción> · hace <dur>`.
- **R12 [D]** CUANDO `bflow status` sin ID lista varias tareas, cada una que espera DEBE llevar `espera <gate|blocked> hace <dur>` en lugar de `gate <gate>`.
- **R13 [N]** `bflow hook notify` DEBE leer y descartar su stdin, no imprimir nada, salir con código 0 siempre y no gastar tokens del agente.
- **R14 [D]** Las docs es/en (Paneles y notificaciones, `ui.notify_remind`, disparadores, límite sin demonio) y el CHANGELOG DEBEN describir el cambio, incluido que hay que correr `bflow install`/`render` para recibir los hooks nuevos.

## Design

### Qué es "esperar a una persona" (internal/cli/notify.go)

```go
// waiting describe una espera de una persona; lo usan aviso, watch y status (y GH-212).
type waiting struct {
	Gate   string    // nombre de la gate, "freeze_allow", "budget" o "blocked"
	Action string    // humanAction en palabras llanas
	Since  time.Time // GateSince; si es cero, *v.Since (bloqueo, freeze_allow)
}
func waitingFor(v engine.View) (waiting, bool)
```
Orden: `v.Blocked != ""` (Gate `blocked`), luego `v.Gate != ""`, y al final `v.Next.Action == output.ActionAsk && v.Next.Gate != ""` (las pseudo-gates de `withDisplay`). `humanAction` se amplía para cubrir `freeze_allow` ("correr bflow freeze --allow") y `budget` ("decidir sobre el presupuesto"); una gate desconocida sigue con "decidir la gate X".

### Estado de avisos

```go
type notified struct {
	What  string    `json:"what"`  // Gate + "|" + Blocked
	Since time.Time `json:"since"` // inicio de la espera
	Last  time.Time `json:"last"`  // último aviso o recordatorio
}
// .bflow/cache/notified.json: map[string]notified por ID. El store es el del
// árbol principal (StateRoot), así que lo comparten todos los worktrees.
```

### Núcleo puro y envoltura

```go
// notifyViews decide y manda los avisos de views; devuelve los cuerpos enviados.
// remind <= 0 apaga los recordatorios. Toma el lock notified.json.lock (2 s).
func notifyViews(storeDir string, views []engine.View, remind time.Duration, now time.Time,
	send func(title, body string) error) []string

// notifyAll reemplaza a notifyActive. Es variable para las pruebas (countNotify).
// Respeta ui.notify; arma las vistas con e.Views y e.Status por ID (para ver las
// pseudo-gates de withDisplay) y llama a notifyViews con time.Now().
var notifyAll = func(e *engine.Engine)
```
Reglas de `notifyViews`: para cada vista en espera, si no hay entrada o `What`/`Since` cambiaron, manda `Espera tu decisión: <acción>`. Si coinciden y `remind > 0 && now.Sub(Last) >= remind`, manda `Sigue esperando (hace <dur>): <acción>`, con `dur` redondeado a minutos. Solo si `send` no falla se actualiza `Last`. Se borran las entradas cuyo ID no esté en espera. Se escribe con `store.WriteAtomic`.

### Config (internal/config/config.go)

```go
type UI struct { ...; NotifyRemind string `yaml:"notify_remind,omitempty"` }
const DefaultNotifyRemind = 30 * time.Minute
func (u UI) RemindEvery() (time.Duration, error) // "" -> 30m; "0" -> 0; resto ParseDuration > 0
```
`Validate` llama a `RemindEvery` y rechaza con `ui.notify_remind: "<x>" no es una duración válida (p. ej. 30m, 1h, o 0 para apagarlo)`. Va en la config global, como el resto de `ui:`.

### Disparadores

- `runHookTokens`: los dos `defer notifyActive(e)` pasan a `defer notifyAll(e)` (R6).
- Comando nuevo `hook notify` (internal/cli/hookcmds.go). Su Summary: "hook de aviso: notifica las tareas que esperan a una persona". Hace `io.Copy(io.Discard, stdin)`, `engineFor`, `notifyAll` y devuelve `Envelope{OK: true, Code: "notify", Quiet: true}`. Cualquier error se traga (R13). Acepta `--tool` y lo ignora, por simetría.
- `adapters/claude/settings.json`: en PreToolUse, entrada nueva `{"matcher": "AskUserQuestion", "hooks": [{"command": "bflow hook notify", "timeout": 15}]}` y `"Notification": [{"hooks": [{"command": "bflow hook notify", "timeout": 15}]}]`. `mergeSettings` ya reconoce las entradas `bflow ` y conserva las del usuario.
- `adapters/opencode/plugin.js`: en `tool.execute.before`, antes del filtro `GUARDED`, `if (input.tool === "question") run(["hook", "notify", "--tool", "opencode"], { sessionID: input.sessionID, cwd: directory })`, sin esperar el resultado. `plugin2/index.js` hace lo mismo en `execute.before` si `x.tool === "question"`.
- `runWatch`: guarda `lastNotify time.Time` en el loop y, si `storeDir != ""` y `now.Sub(lastNotify) >= watchNotifyEvery` (const 30 s), llama `notifyAll(e)` en una goroutine con su propio engine, para no frenar el repintado; una a la vez, con un `atomic.Bool` (R8).

### Vistas

- `watchOthers`: si `waitingFor(o)` da ok, la línea es `ID · fase · espera <acción> · hace <dur>`; si no, sigue con `nextLabel` (R11).
- `runStatus` sin ID: `· gate X` pasa a `· espera X hace <dur>` usando `waitingFor` y `dur` de watch (R12). GH-212 reemplaza esta línea por su tabla con el mismo helper.

### Descartado

- Proceso de fondo o tarea programada para el recordatorio (procesos huérfanos, permisos del sistema).
- Mandar la notificación con un proceso suelto sin esperar: el grupo de procesos del hook la mataría (ya documentado en `sendNotification`).
- Un aviso agrupado para varias tareas: se pierde a cuál ir. Se manda uno por tarea.
- Separar `notify` por tipo de gate: nadie lo pidió; `notify: false` y `notify_remind: 0` bastan.

### Seguridad

- El texto viaja por variables de entorno (`BFLOW_TITLE`/`BFLOW_BODY`) y PowerShell lo escapa con `SecurityElement.Escape`; no cambia. El motivo de bloqueo, que escribe una persona o un agente, se trunca a 80 caracteres y no se interpreta.
- No van títulos ni contenido de la spec en la notificación: solo ID y acción.
- `notified.json` vive en `.bflow/cache/`, fuera de lo que publica `bflow share`.
- `bflow hook notify` no toca el flujo ni el tracker: solo lee el estado y escribe la caché.

## Tasks

- [x] **T1 Contrato** (R1–R13): firmas `waitingFor`, `notifyViews`, `notifyAll`, `UI.RemindEvery`, `DefaultNotifyRemind`, `watchNotifyEvery` y el registro de `hook notify`. Pruebas nuevas, que fallan:
  - internal/cli/notify_test.go: `TestWaitingFor` (gate, blocked, freeze_allow por `next`, nada), `TestNotifyViewsEveryWaitingTask` (dos tareas, avisa las dos), `TestNotifyViewsOncePerWait` (reemplaza `TestNotifyWaitingOncePerWait`), `TestNotifyViewsRemind` (reloj inyectado: recuerda a los 30m y no antes; con remind 0 no recuerda), `TestNotifyViewsForgetsResolved`, `TestNotifyViewsSendFails` (no anota `Last`), `TestNotifyViewsLockBusy`, `TestNotifyViewsOldFormat`.
  - internal/config: `TestUIRemindEvery` (vacío da 30m, "0" da 0, "1h" da 1h; "x" y "-5m" los rechaza `Validate`).
  - internal/cli: `TestHookNotifyQuiet` (código 0, sin salida, llama a `notifyAll`; con `ui.notify: false` no avisa), `TestWatchOthersWaiting`, `TestStatusListWaitingSince`.
  - adapters: `TestClaudeSettingsNotifyHooks` (PreToolUse `AskUserQuestion` y `Notification` con `bflow hook notify`) y `TestOpencodePluginNotifiesOnQuestion` (plugin.js y plugin2).
- [x] **T2 Núcleo** (R1–R5, R9, R10): `waitingFor`, `humanAction` ampliado, `notified` como mapa con lock, `notifyViews`, `notifyAll`. `notifyActive` se quita y `countNotify` (calls_test, opencode_hooks_test) pasa a `notifyAll`. Config `notify_remind` con validación.
- [x] **T3 Disparadores** (R6, R7, R8, R13): `runHookTokens` llama a `notifyAll`; comando `hook notify`; settings.json de Claude; plugin.js y plugin2 de OpenCode; throttle en `runWatch`. `TestHookTokensMidTurnNoNotify` (e2e) sigue en verde.
- [x] **T4 Vistas** (R11, R12): "otras" en `watchOthers` y la lista de `runStatus` sin ID con `waitingFor`.
- [x] **T5 Docs** (R14): docs/es/configuracion.md y docs/en/configuration.md (Paneles y notificaciones: todas las tareas, `ui.notify_remind`, disparadores, sin recordatorio si no hay sesión ni watch) y el README de los adapters de Claude y OpenCode. CHANGELOG con el aviso de correr `bflow install` para los hooks nuevos. El CHANGELOG lo escribe el documenter.
