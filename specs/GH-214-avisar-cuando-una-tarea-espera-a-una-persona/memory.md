# Memoria GH-214

## Mapa del repo
- internal/cli/notify.go: `waitingFor`, `notifyViews` (núcleo puro), `notifyAll` (envoltura, variable para pruebas) y el estado `cache/notified.json` como mapa por ID.
- internal/config/config.go: `UI.NotifyRemind`, `UI.RemindEvery` y `DefaultNotifyRemind`; `Validate` los revisa.
- internal/cli/hookcmds.go: comando `hook notify` (`runHookNotify`).
- internal/cli/watch.go: throttle de 30 s del aviso dentro de `runWatch`; "otras" en `watchOthers`.
- adapters/claude/settings.json y adapters/opencode/plugin.js, plugin2/index.js: disparadores de hooks.

## Convenciones
- Los hooks de Claude se fusionan en `install.go`; las entradas de bflow empiezan con `bflow ` y se reemplazan.
- Cambios de adapters exigen `bflow render` para regenerar `.opencode/plugins/`.

## Trampas
- El plugin de OpenCode tiene tope de líneas en una prueba (120): una llamada nueva va en una sola línea.
- Una prueba de `install_test.go` asume que PreToolUse trae una sola entrada; hoy trae tres.

## Decisiones
- Recordatorios sin demonio: solo corren cuando algo de bflow se ejecuta (hook o `bflow watch`).
- Una notificación por tarea, sin título de la tarea en el cuerpo.
- `notified.json` con formato viejo se ignora y se reescribe como mapa.
