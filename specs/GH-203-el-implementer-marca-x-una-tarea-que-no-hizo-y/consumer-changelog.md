# Cambios para consumidores: GH-203 (gate handoff)

No rompe compatibilidad. Dos cambios en salida pública: un gate nuevo y un texto de rechazo distinto.

## Agregado: gate `handoff`

Cuando el implementer reporta `DONE` con tareas de la spec en `- [ ] ... (requiere: <quién>)`, bflow ya no rechaza con `tasks_open`. Abre el gate `handoff` y la fase sigue en `implementing`.

`bflow next <ID> --json` devuelve una pregunta de tipo `ask` con el gate `handoff`. La pregunta lista las tareas y trae estas opciones:

| `id` | Comando | Nota |
|---|---|---|
| `done` | `bflow approve <ID> --gate handoff --note "<qué se hizo y cómo se verificó>"` | Marca `[x]` las tareas con la marca y sigue a `quality` (o a `paused` si hay pausa). |
| `relaunch` | `bflow reject <ID> --gate handoff --note "<qué falló>"` | Vuelve a `implementing` y relanza el implementer con la nota. |
| `discard` | `bflow reject <ID> --gate handoff --to quality --note "<motivo>"` | Solo en carriles con `quality`. Marca `[x] ... (descartada)` y sigue a `quality`. |

Las tres opciones exigen `--note`. Sin nota, la respuesta es `note_required` y el estado no cambia.

Errores nuevos de `reject` en este gate:

- `note_required` (sin `--note`): el estado no cambia.
- `invalid_target` (`--to` distinto de `quality` y de la fase actual): el estado no cambia.

Para el consumidor no hay cambio de forma en los campos existentes. Adapta el cliente así:

- Si muestras el `kind` o el gate de `next`, agrega el valor `handoff` a tu lista de gates conocidos.
- Si tu cliente automatiza `DONE`, trata `handoff` como una pregunta que requiere una persona o una sesión principal, no como un error.

## Cambiado: motivo de `tasks_open`

Cuando hay tareas abiertas sin la marca `(requiere: ...)`, `DONE` sigue rechazándose con `tasks_open`. El texto ahora dice:

> Márcalas al terminarlas; si una no puedes hacerla tú, déjala '- [ ] ... (requiere: sesión principal)' y no la marques [x].

Antes sugería marcarla `[x]` con el motivo. Si tu cliente parsea ese texto, usa el código `tasks_open`, no el texto.

## Cambiado: cierre del gate en la spec y en `decisions.md`

Al aprobar o rechazar el gate `handoff`, bflow escribe en la spec la línea `- [x]` (o `- [x] ... (descartada)`) y agrega una línea en `decisions.md` con el formato `- <fecha> · gate handoff: <hecha|descartada|relanzar implementer>: <nota> (<usuario>)`. Si esa escritura falla, la transición se aplica igual y `bflow` emite un warning.
