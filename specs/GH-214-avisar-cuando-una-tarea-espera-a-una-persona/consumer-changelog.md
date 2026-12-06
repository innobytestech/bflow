# Changelog para consumidores: GH-214

## Resumen

bflow avisa de todas las tareas que esperan a una persona (no solo la activa), con un recordatorio periódico, y cambia el texto de dos salidas de espera.

## Cambios que rompen compatibilidad

- **Salida de `bflow status` sin ID.** Una tarea en espera ya no muestra `gate <gate>`. Ahora muestra `espera <gate|blocked> hace <dur>`.
  - Antes: `GH-12 · implementing · gate decision`
  - Después: `GH-12 · implementing · espera decision hace 2h`
  - Si tu script busca `gate <nombre>` en esa línea, cámbialo a `espera <nombre>`.
  - Una tarea sin inicio de espera conocido no muestra `hace`.
- **Línea "otras" de `bflow watch`.** Una tarea en espera pasa de `ID · fase · <siguiente paso>` a `ID · fase · espera <acción> · hace <dur>`.
  - Ejemplo: `GH-12 · implementing · espera decidir la gate spec · hace 2h`
  - Las tareas sin espera no cambian.

## Cambios nuevos

- **Config `ui.notify_remind`** (global, en `ui:`). Intervalo de recordatorio de una espera ya avisada. Valores: duración de Go (`30m`, `1h`) o `0` para apagarlo. Por defecto `30m`.
  - Un valor inválido o negativo (`x`, `-5m`) hace fallar la carga de la config: todos los comandos devuelven error hasta corregirlo. Mensaje: `ui.notify_remind: "<valor>" no es una duración válida (p. ej. 30m, 1h, o 0 para apagarlo)`.
  - `ui: { notify: false }` sigue apagando todas las notificaciones.
- **Comando `bflow hook notify`.** Hook silencioso: lee y descarta stdin, no imprime nada y siempre sale con código 0. Acepta `--tool` y lo ignora. Lo llama el hook de Claude y el plugin de OpenCode; no hace falta llamarlo a mano.
- **Hooks de Claude Code** en `<repo>/.claude/settings.json`: `PreToolUse` con matcher `AskUserQuestion` y el evento `Notification`, ambos con `bflow hook notify` (timeout 15 s).
  - Para recibirlos corre `bflow install claude` (o `bflow setup`). Sin eso, no hay aviso al preguntar.
- **Plugin de OpenCode** (`.opencode/plugins/bflow.js` y `bflow2/index.js`): al llamar a la herramienta `question` corre `bflow hook notify` sin esperar. Corre `bflow render` para regenerarlo.

## Qué esperar

- Una notificación por tarea, con título `bflow · <ID>` y cuerpo `Espera tu decisión: <acción>` al entrar en la espera.
- Recordatorio con cuerpo `Sigue esperando (hace <dur>): <acción>` cada `ui.notify_remind`.
- Los avisos salen cuando corre algo de bflow: fin de turno, pregunta de la sesión principal o `bflow watch` abierto (como máximo cada 30 s). No hay proceso en segundo plano: sin sesión ni `bflow watch`, no hay recordatorio.
- Si el sistema no tiene notificaciones, o `CI` está definido, no se avisa y no hay error.
- Qué hacer: corre `bflow install` (o `bflow render`) en cada repo y en cada máquina para recibir los hooks y el plugin nuevos. Revisa scripts que lean la salida de `bflow status` o `bflow watch`.
