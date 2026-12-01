# GH-203 · El implementer marca [x] una tarea que no hizo y DONE se acepta

## Brief

**Objetivo:** que una tarea que el implementer no pudo hacer (p. ej. verificación en navegador) quede en `[ ]` con una marca explícita y bflow la convierta en una pregunta a la persona antes de quality, en vez de aceptar un `[x]` con nota.

**Entra**
- Oficio del implementer: no marcar `[x]` lo que no se hizo completo; dejar `- [ ] ... (requiere: sesión principal)` y decirlo en el reporte. `bflow render` para las copias.
- Gate DONE de implementing: las `- [ ]` con la marca `(requiere: ...)` no rechazan con `tasks_open`; si las hay, se abre la gate nueva `handoff` (tareas que el agente entrega a la sesión principal o a una persona).
- Gate `handoff` con tres salidas, todas con `--note` obligatoria y registradas en `decisions.md`:
  - Hecha: `approve --gate handoff --note` -> bflow marca `[x]` esas líneas y sigue a quality (o paused).
  - Relanzar implementer: `reject --gate handoff --note` -> vuelve a implementing con la nota.
  - Descartar: `reject --gate handoff --to quality --note` -> bflow marca `[x] ... (descartada)` y sigue a quality.
- El motivo de `tasks_open` deja de sugerir "márcala con el motivo" (hoy empuja al `[x]` con nota) y apunta a la marca.
- Docs de gates (es/en).

**No entra**
- Volver obligatoria una tarea de navegador con `flow.ui: true`.
- Cambios en `bflow check --verify`.
- Heurística que detecte `[x]` con nota: solo la regla del prompt.
- Carril hotfix (no tiene spec ni tasks).

**Decisiones nuevas**
- [N] Descartar se expresa como `reject --to quality`, sin flag nuevo. Descartado: `approve --discard` (flag nuevo) o `--choice` (hoy exclusivo de decision).
- [N] Al descartar, la línea queda `- [x] ... (descartada)`; si quedara `[ ]`, la gate se reabriría en cada DONE de rondas posteriores. Descartado: un estado `(descartada:` que el parser ignore, porque el agente podría escribirlo él mismo para saltarse la gate.
- [N] bflow no hace commit de la spec al cerrar la gate: ya la commitea al abrir el PR (`commitSpec` en pr.go). Descartado: commit inmediato (commit extra después del check verde).
- [N] La marca acepta cualquier quién: `(requiere: <texto no vacío>)`.

**Riesgos**
- Un agente puede seguir marcando `[x]` sin hacerlo; esto quita el incentivo, no lo detecta.
- Un agente con shell podría correr `bflow approve --gate handoff` él mismo: el mismo riesgo que en las demás gates hoy.

**Tamaño:** M (flow + engine + prompt + docs; ~10 archivos).

## Discovery

# Discovery GH-203

## Alcance
- Oficio del implementer (internal/agents/craft/implementer.md): no marcar [x] una tarea que no se hizo completa. Si la tarea la tiene que hacer la sesión principal o una persona (p. ej. verificación en navegador), dejarla `- [ ] ... (requiere: sesión principal)` y decirlo en el reporte. Correr bflow render.
- Marca en la línea de la tarea, en la sección tasks de la spec: `(requiere: sesión principal)`.

## Gate DONE
- DONE se acepta si las únicas tareas abiertas llevan la marca `requiere`. Una `- [ ]` sin marca sigue rechazando con tasks_open.
- Si hay tareas con la marca, antes de pasar a quality bflow emite un `next` ask (gate nueva) listando esas tareas.

## Cierre (gate ask)
- "Hecha": la sesión principal o la persona la hizo; nota obligatoria con qué se verificó; bflow marca [x] en la spec y sigue a quality.
- "Relanzar implementer": nota obligatoria con qué falló; vuelve a implementing con la nota.
- "Descartar": nota obligatoria con el motivo; queda en decisions.md y sigue a quality.
- Las notas van a decisions.md como las demás gates.

## Detección
- Sin heurística de texto sobre [x] con nota; solo la regla en el prompt.

## Fuera de alcance
- No hacer obligatoria una tarea de verificación en navegador con flow.ui: true.
- bflow check --verify no cambia.

## Pruebas
- e2e de DONE con tarea marcada (cmd/bflow/e2e_vcs_test.go), unidad del parser de tareas (openTasks), gate nueva y sus tres salidas.

## Requirements

- R1 [D] El oficio del implementer DEBE decir: no marques `[x]` una tarea que no hiciste completa; si la tiene que hacer la sesión principal o una persona, déjala `- [ ] ... (requiere: sesión principal)` y dilo en el reporte. Las copias generadas (`.claude/agents/`, `.opencode/agents/`) DEBEN coincidir tras `bflow render`.
- R2 [D] Una línea de la sección Tasks es tarea de handoff CUANDO, tras quitar espacios, empieza con `- [ ]` y contiene `(requiere: X)` con X no vacío (`requiere` sin distinguir mayúsculas). Una línea `- [x]` con la marca no es tarea abierta.
- R3 [D] CUANDO el implementer reporta DONE en implementing y queda alguna `- [ ]` sin la marca, el sistema DEBE rechazar con `tasks_open` listando solo las tareas sin marca (máx. 5).
- R4 [D] CUANDO el implementer reporta DONE en implementing, pasan las demás validaciones del DONE y las únicas tareas abiertas llevan la marca, el sistema DEBE dejar la tarea en implementing con la gate `handoff` pendiente y la lista completa de esas tareas en la nota de la gate; NO DEBE entrar a quality ni a paused.
- R5 [N] CUANDO el DONE no deja tareas con la marca, el sistema DEBE comportarse como hoy (fase siguiente o gate `repro`).
- R6 [D] CUANDO la gate `handoff` está pendiente, `bflow next` DEBE devolver `ask` con gate `handoff`, una pregunta que lista las tareas y tres opciones con `needs_note`: `done` (`approve --gate handoff --note`), `relaunch` (`reject --gate handoff --note`) y `discard` (`reject --gate handoff --to quality --note`; solo si el carril tiene quality).
- R7 [D] CUANDO se aprueba la gate `handoff` sin `--note` (o en blanco), el sistema DEBE rechazar con `note_required` sin cambiar estado ni spec.
- R8 [D] CUANDO se aprueba la gate `handoff` con nota, el sistema DEBE cambiar `- [ ]` por `- [x]` en cada línea de Tasks con la marca, entrar a la fase que sigue a implementing (paused si se pidió pausa) y agregar a `decisions.md` una línea `gate handoff: hecha: <nota>`.
- R9 [D] CUANDO se rechaza la gate `handoff` con nota y sin `--to` (o `--to implementing`), el sistema DEBE quedarse en implementing sin gate, con `resume` y la nota para el agente, sin tocar la spec, y agregar a `decisions.md` `gate handoff: relanzar implementer: <nota>`.
- R10 [D] CUANDO se rechaza la gate `handoff` con `--to quality` y nota, el sistema DEBE cambiar cada línea marcada a `- [x] ... (descartada)`, entrar a la fase que sigue a implementing y agregar a `decisions.md` `gate handoff: descartada: <nota>`.
- R11 [D] Un rechazo de `handoff` sin nota DEBE fallar con `note_required` (comportamiento actual de reject).
- R12 [N] El motivo de `tasks_open` NO DEBE sugerir marcar `[x]` con motivo; DEBE decir que una tarea que el agente no puede hacer va `- [ ] ... (requiere: sesión principal)`.
- R13 [N] El aviso (nudge) al implementer DEBE listar solo las tareas abiertas sin marca.
- R14 [N] Las notas escritas en `decisions.md` DEBEN pasar por `oneLine`; la spec solo recibe texto fijo (`[x]`, ` (descartada)`), nunca la nota.

## Design

**Marca y parser** (internal/engine/nudge.go)
- `var HandoffRe = regexp.MustCompile(`(?i)\(requiere:\s*[^)\s][^)]*\)`)`
- `func classifyTasks(tasks string) (open, handoff []string)`: puro; por línea, `strings.TrimSpace`; si empieza con `- [ ]`, va a `handoff` si `HandoffRe` coincide, si no a `open`. Sin tope.
- `openTasks(e, rec)` conserva firma y tope de 5, pero devuelve solo `open`. `handoffTasks(e *Engine, rec store.Record) []string` devuelve `handoff` completo.
- `func flipHandoff(spec, suffix string) (string, int)`: puro; dentro de la sección `## Tasks` (hasta el siguiente `## `) cambia `- [ ]` por `- [x]` en las líneas marcadas y les agrega `suffix` al final; devuelve el texto y cuántas cambió. Normaliza `\r\n` igual que `fillSection`.
- `func (e *Engine) markHandoff(rec store.Record, suffix string) (int, error)`: lee `specAbs`, aplica `flipHandoff`, escribe.

**Flujo** (internal/flow)
- types.go: `GateHandoff Gate = "handoff" // tareas que el agente entrega a la sesión principal o a una persona`; `Event.Handoff []string` con tag `json:"handoff,omitempty"` (report DONE en implementing: tareas marcadas).
- machine.go `report`, caso Implementing: tras `CheckOK` y el bloque `NoRepro`, si `len(ev.Handoff) > 0` -> `s.Gate = &PendingGate{Name: GateHandoff, Agent: ev.Agent, Note: strings.Join(ev.Handoff, "\n")}` y return. Hotfix no tiene spec: repro y handoff no coinciden.
- `approve`, `case GateHandoff`: nota vacía -> `reject("note_required", ...)`; si no, comentario `**Tareas de handoff hechas:** <nota>` y `t.afterImplementing()`.
- `rejectTargets[GateHandoff] = {Implementing, Quality}`. En `reject`, antes del `switch` final: si `g.Name == GateHandoff && to == Quality` -> comentario `**Tareas de handoff descartadas:** <nota>`, `t.afterImplementing()`, return (sin `s.Note`). Con `to == Implementing` usa la rama existente `case to == s.Phase` (gate nil, resume, nota).
- next.go `gateNext`, `case GateHandoff`: `Question = g.Agent + " dejó tareas que un agente no puede hacer:\n" + g.Note + "\nHazlas o decide qué pasa con ellas."`; opciones `done`, `relaunch`, `discard` (R6).

**Engine**
- engine.go, bloque DONE de implementing: `tasks_open` con el motivo de R12 sobre `openTasks`; `ev.Handoff = handoffTasks(e, *rec)` antes de `flow.Apply`.
- commands.go `Approve`: si `pending.Name == GateHandoff` y el apply salió bien -> `markHandoff(rec, "")` (fallo = warning) y línea `- <fecha> · gate handoff: hecha: <oneLine(nota)> (<user>)`. Excluir `GateHandoff` de la línea genérica de gates con nota para no duplicar.
- commands.go `Reject`: cargar el gate pendiente antes del apply; si era `handoff` y salió bien -> con `o.To == "quality"`: `markHandoff(rec, " (descartada)")` y línea `descartada: <nota>`; si no, línea `relanzar implementer: <nota>`.
- Sin commit de la spec aquí: `pr.go` ya hace `commitSpec` al abrir el PR y `uncommitted` ignora la spec, así que el DONE de documenting no se bloquea.

**Prompt**: internal/agents/craft/implementer.md, viñeta de Implementación: regla de R1. Regenerar con `bflow render`.

**Docs**: docs/es/conceptos.md y docs/en/concepts.md (tabla de gates condicionales de full y light, viñeta `handoff`); docs/es/comandos.md y docs/en/commands.md donde listen gates de approve/reject.

**Descartado**
- Detectar `[x]` con nota por heurística de texto (falsos positivos; fuera por discovery).
- Guardar las tareas en `PendingGate.Options` (semántica de decision; `--choice` no aplica).
- Bloqueo `Manual` con `unblock --note` en lugar de gate: no da las salidas relanzar/descartar.

**Superficie de seguridad**
- Authz: approve/reject son comandos humanos; sin cambio respecto a las demás gates.
- Validación: nota obligatoria en las tres salidas; `--to` solo implementing o quality (`invalid_target` si no); `--choice`/`--manual` siguen rechazados fuera de decision.
- Datos: la nota va a decisions.md, comentario del tracker y log, aplanada con `oneLine`; la spec solo recibe texto fijo (R14).
- Errores: fallo al reescribir la spec o decisions.md = warning, no revierte la transición (mismo patrón que discovery/repro).

## Tasks

- [x] T1 Contrato: `GateHandoff`, `Event.Handoff`, `HandoffRe` y stubs de `classifyTasks`, `flipHandoff`, `handoffTasks`, `markHandoff`; pruebas que fallan: `internal/engine/handoff_test.go`: `TestClassifyTasks` (R2: marcada, sin marca, `[x]` con marca, `(requiere: )` vacío, mayúsculas), `TestFlipHandoff` (R8, R10: solo líneas marcadas de Tasks, sufijo, CRLF, línea igual fuera de Tasks intacta); `internal/flow/handoff_test.go`: `TestHandoffGateOnDone` (R4, R5), `TestHandoffApproveNeedsNote` (R7), `TestHandoffApproveAdvances` (R8, con y sin pausa pedida), `TestHandoffRejectRelaunch` (R9, R11), `TestHandoffRejectDiscard` (R10), `TestHandoffNext` (R6); `cmd/bflow/e2e_handoff_test.go`: `TestE2EDoneHandoff` (R3, R4, R8: DONE con tarea sin marca -> tasks_open; con solo marcadas -> gate handoff; approve -> spec `[x]`, decisions.md, quality) y `TestE2EHandoffDiscard` (R10). (R1-R14)
- [x] T2 Parser y gate DONE: `classifyTasks`, `openTasks`/`handoffTasks`, motivo nuevo de `tasks_open`, `ev.Handoff` en engine.go; nudge solo con las sin marca. (R2, R3, R12, R13)
- [x] T3 Máquina: gate `handoff` en report/approve/reject y `rejectTargets`; `gateNext` con las tres opciones. (R4, R5, R6, R7, R8, R9, R10, R11)
- [x] T4 Engine: `flipHandoff`/`markHandoff`, líneas de decisions.md en Approve y Reject, exclusión de la línea genérica. (R8, R9, R10, R14)
- [x] T5 Oficio del implementer con la regla y la marca; `bflow render` para `.claude/agents/bflow-implementer.md` y `.opencode/agents/bflow-implementer.md`. (R1)
- [x] T6 Docs es/en de la gate `handoff` (conceptos y comandos). (R6, R8, R9, R10)
