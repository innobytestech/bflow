# GH-211 · Freeze en un paso: el approve de la persona libera la prueba y relanza al implementer

## Brief

**Objetivo:** liberar una prueba congelada pide un solo comando humano, `bflow freeze <ID> --allow <archivo>...`, que da el permiso, cierra la gate `decision` con la opción que lo pedía y deja el `next` con el spawn del implementer.

**Entra**
- `bflow freeze` acepta `--allow` repetible y `--choice <n>`. Con una gate `decision` pendiente, valida los archivos contra la opción, da el permiso y aprueba esa opción en el mismo paso. La respuesta trae el `next`.
- La opción de la gate `decision` que pide `freeze --allow` trae como `command` el comando listo para copiar (todos sus archivos y `--choice`) y se marca `human: true`. La sesión principal no la corre: se la muestra a la persona y le sugiere `! <comando>` en el chat.
- La gate `freeze_allow` (aparece si alguien aprobó la opción con `approve`) ya no ofrece "Ya lo corrí". Muestra el comando exacto y ofrece "Liberar" (`human`) y "Dejarlo para después".
- Textos del contrato del implementer, del guard y de los rechazos; el adapter de la sesión principal; docs es/en; CHANGELOG.

**No entra**
- Que `approve` dé el permiso: sigue igual que en GH-81.
- Cambios en el guard: sigue negando `bflow freeze` a todo agente y a la sesión principal.
- Cambios en el formato de `frozen-tests.json`, en `bflow freeze` sin `--allow` o en cuándo se gasta el permiso (solo con un DONE aceptado, GH-152).

**Decisiones nuevas**
- [N] El paso único es `freeze`, no `approve`. Se descarta "approve da el permiso" porque lo corre la sesión principal y podría saltarse a la persona (decisión de GH-81).
- [N] Campo nuevo `human` en `output.Option`: la opción la corre una persona. Se descarta dejar el comando en `description` con `approve` en `command`, porque la sesión correría `approve` y volveríamos a los dos pasos.
- [N] `--choice` es opcional. Sin él, bflow busca la única opción cuyos archivos incluyen los pedidos; si hay ninguna o más de una, rechaza sin cambiar nada. Se descarta exigirlo siempre, porque complica escribir el comando a mano.
- [N] Validar todo antes de escribir: o se liberan todos los archivos y se aprueba la opción, o no cambia nada.

**Riesgos**
- Una sesión principal con el adapter viejo intenta correr la opción `human`. El guard la bloquea con un mensaje que explica qué hacer. Mitigación: aviso en el CHANGELOG para que corran `bflow render`/`install`.
- `! comando` existe en Claude Code; en OpenCode la persona usa su terminal. Los textos nombran las dos vías.

**Tamaño:** M. Toca engine (freeze/display), flow (next), cli (freeze), output, adapter, textos y docs.

## Discovery

# Discovery GH-211

## Alcance
- Un solo comando humano libera y relanza: `bflow freeze <ID> --allow <archivos>` da el permiso, cierra la gate de decisión (o freeze_allow) que lo pedía y deja el `next` con el spawn del implementer.
- Se respeta la decisión de seguridad de GH-81: `approve` NO da el permiso. El guard sigue negando `bflow freeze` a agentes y a la sesión principal; la persona lo corre en su terminal o en el chat con `! bflow freeze ...`.
- La opción que pide freeze --allow muestra el comando listo para copiar (con todos los archivos) y la sugerencia de `!`.
- Si la opción lista varias pruebas, un solo comando libera todas las listadas.
- La opción "Ya lo corrí" de la gate freeze_allow desaparece: el freeze avanza solo. Si la gate se queda abierta porque no se ha corrido, el texto dice qué comando correr.

## Datos clave
- El permiso se sigue gastando solo con DONE aceptado (GH-152).
- Sin cambiar el formato de frozen-tests.json más allá de lo necesario.

## Errores
- freeze --allow de un archivo que no está congelado o no estaba en la opción: rechazo claro, sin cambiar la gate.
- freeze --allow sin gate pendiente: se comporta como hoy (solo da el permiso).

## Restricciones
- Seguridad primero: nada que permita a un agente liberar una prueba.
- Menos tokens: el relanzar no debe requerir que la sesión principal relea la spec.
- Docs es/en, CHANGELOG y textos del contrato del implementer actualizados.

## Requirements

- R1 [D] CUANDO una persona corre `bflow freeze <ID> --allow <f1> [--allow <f2>...]` con una gate `decision` pendiente cuya opción elegida lista esos archivos con `freeze --allow`, el sistema DEBE marcarlos `allow`, aprobar la gate con esa opción (como `approve --gate decision --choice n`, incluida la línea en decisions.md) y devolver el `next`, que será el spawn del implementer si no queda ningún archivo de la opción por liberar.
- R2 [D] CUANDO la opción elegida lista varios archivos, un solo `bflow freeze` con todos ellos DEBE liberarlos todos. Si se liberan solo algunos, el `next` DEBE ser la gate `freeze_allow` con los que faltan.
- R3 [N] CUANDO `--choice n` viene en el comando, el sistema DEBE usar la opción n. CUANDO no viene y hay una gate `decision` pendiente, DEBE usar la única opción cuyos `AllowFiles` incluyen todos los archivos pedidos.
- R4 [D] CUANDO un archivo pedido no es una prueba congelada de la tarea, o no está en la opción (por `--choice` o porque ninguna opción lo lista), o más de una opción coincide sin `--choice`, el sistema DEBE rechazar con un motivo claro (códigos `not_frozen`, `allow_not_in_option` o `allow_ambiguous`) sin cambiar `frozen-tests.json` ni la gate.
- R5 [D] CUANDO no hay una gate `decision` pendiente (sin gate, con la gate `freeze_allow` retenida o con otra gate), `bflow freeze --allow` DEBE solo dar el permiso, como hoy, y devolver el `next` vigente. `--choice` sin una gate `decision` pendiente DEBE rechazarse con `usage`.
- R6 [D] CUANDO la gate `decision` tiene una opción con `freeze --allow`, esa opción DEBE tener `command` = `bflow freeze <ID> --allow <f1> [--allow <f2>...] --choice <n>` (todos sus archivos), `human: true` y una `description` que diga que la corre una persona en su terminal o en el chat con `! <comando>`, y que relanza al implementer.
- R7 [D] CUANDO el `next` retiene el spawn por archivos pendientes (gate `freeze_allow`), la pregunta DEBE traer el comando exacto con todos los archivos pendientes. Las opciones DEBEN ser `freeze` (`human: true`, ese comando) y `block`, sin "Ya lo corrí".
- R8 [D] El guard DEBE seguir negando `bflow freeze` a todo agente y a la sesión principal, y `approve` NO DEBE dar el permiso.
- R9 [D] El permiso dado por este camino DEBE gastarse solo con un DONE aceptado del implementer (GH-152): sin cambiar `refreezeAllowed`.
- R10 [N] El adapter de la sesión principal DEBE indicar que una opción con `human: true` no se corre: se muestra el `command` a la persona con la sugerencia `! <command>`, y después se sigue con `bflow status <ID>`.
- R11 [D] Los textos que hoy dicen "corre `bflow freeze --allow <archivo>` desde su terminal" (contrato del implementer, `frozenReason`, `frozenRejection`, `FrozenRestoreReason`, deny del guard) DEBEN distinguir dos cosas. (a) Al implementer: en la opción de NEEDS_DECISION escribe una línea `bflow freeze --allow <archivo>` por cada prueba a liberar, para que `AllowFiles` las lea todas. (b) A la persona: libera todas en un paso con un solo comando que repite `--allow` (R2), en su terminal o en el chat con `! <comando>`. Ningún texto dirigido a la persona DEBE sugerir correr un comando por archivo. Docs es/en (guía y comandos) y el CHANGELOG DEBEN describir el flujo nuevo.

## Design

### Contrato público
- `internal/output/output.go`: `Option` gana `Human bool` con tag `json:"human,omitempty"` (opción que corre una persona; la sesión principal no la corre).
- `internal/flow/next.go`: `func AllowCommand(id string, files []string, choice int) string` arma `bflow freeze <id> --allow f1 --allow f2 [--choice n]` (sin `--choice` si es 0). `NextFor`, en el caso `GateDecision`, la usa para las opciones con `AllowFiles(o)` no vacío: `Command = AllowCommand(id, files, i+1)`, `Human = true`.
- `internal/engine/freeze.go`:
  ```go
  type AllowOpts struct { Files []string; Choice int }
  // Allow deja cambiar una vez las pruebas congeladas pedidas y, si hay una gate
  // decision pendiente, la aprueba con la opción que las pedía (GH-211).
  func (e *Engine) Allow(ctx context.Context, id string, o AllowOpts) (Outcome, error)
  ```
  `AllowFrozen(id, file)` se queda (lo usan pruebas) y pasa a delegar en la validación común.
- Errores para el CLI: `ErrNotFrozen`, `ErrAllowNotInOption`, `ErrAllowAmbiguous`, `ErrChoiceWithoutDecision`. El comando `freeze` los mapea a los códigos `not_frozen`, `allow_not_in_option`, `allow_ambiguous` y `usage`.
- `internal/cli/flowcmds.go` comando `freeze`: `fs.Var(&multi{}, "allow", ...)` (repetible, compatible con un solo `--allow`) y `fs.Int("choice", 0, ...)`. Con `--allow` llama a `e.Allow` y responde con `outcomeEnvelope(o)` más `data.files`. El texto dice qué se liberó y qué sigue.
- `internal/engine/display.go` `holdForAllow(id, files)`: la pregunta incluye `flow.AllowCommand(id, files, 0)` y la vía `!`. Opciones: `{ID:"freeze", Label:"Liberar las pruebas (lo corre una persona)", Command: AllowCommand(...), Human:true}` y `{ID:"block", ...}` sin cambios.

### Algoritmo de `Allow`
1. `Store.Load(id)`. Normaliza cada archivo (`filepath.ToSlash(Clean)`, `\` a `/`) y quita los repetidos. Si no hay ninguno: `usage`.
2. `m := readFrozen(id)`. Si algún archivo no está en `m`: `ErrNotFrozen` (el mensaje lista los archivos y remite a `bflow status <ID> --json`).
3. Si `rec.Flow.Gate` es `GateDecision`:
   - con `Choice > 0`: la opción debe existir y sus `AllowFiles` deben incluir todos los archivos; si no, `ErrAllowNotInOption`;
   - con `Choice == 0`: busca las opciones cuyos `AllowFiles` incluyen todos los archivos. Si no hay ninguna, `ErrAllowNotInOption`; si hay más de una, `ErrAllowAmbiguous` (el mensaje pide `--choice`).
   - Sin gate `decision` y con `Choice > 0`: `ErrChoiceWithoutDecision`.
4. Hasta aquí no se escribe nada. Luego marca todos `allowed` con un solo `saveFrozen` y agrega un evento `freeze_allow` por archivo, con la misma forma `{"file": f}` (numbers.md los cuenta).
5. Con gate `decision`: `e.Approve(ctx, id, ApproveOpts{Gate: "decision", Choice: n})`. Escribe decisions.md y, como el permiso ya está marcado, `pendingAllow` queda vacío y el `next` es el spawn. Si `Approve` falla, se devuelve el error; el permiso queda dado y la persona puede aprobar con `approve` sin repetir el freeze, porque el `next` no retiene.
6. Sin gate `decision`: `Outcome{ID, Phase}` con `Next` de `e.Status(ctx, id)`.

### Descartado
- Que `approve` dé el permiso: rompe la frontera persona/sesión de GH-81.
- Un comando nuevo (`bflow allow`): `freeze` ya está negado por el guard a todo agente, y reusarlo no abre una superficie nueva.
- Quitar la gate `freeze_allow`: sigue haciendo falta si alguien aprueba la opción con `approve` (por ejemplo, una sesión con el adapter viejo).

### Seguridad
- Authz: la frontera sigue en el guard (`sub == "freeze"` da deny para todo agente, incluida la sesión principal). `Allow` llama a `Approve` dentro del proceso, no como subcomando, así que no cambia nada de lo que el guard ve. `approve` no toca `frozen-tests.json`.
- Validación: solo se liberan archivos presentes en `frozen-tests.json` (el texto de la opción lo escribió un agente, pero no puede ampliar ese conjunto) y que estén en la opción. La validación es atómica.
- Errores: los rechazos no cambian el estado. El mensaje nombra los archivos, pero no el contenido.
- Datos sensibles: ninguno nuevo. Los eventos guardan solo rutas.

### Textos a tocar
Regla de redacción (R11): "una línea por archivo" es solo el formato en que el implementer escribe la opción de NEEDS_DECISION, para que `AllowFiles` lea cada prueba; lo que corre la persona es un solo comando con `--allow` repetido, que bflow arma en `command`. Los textos no sugieren correr un comando por archivo. Ojo: `AllowRe` exige `freeze --allow <archivo>` seguido (sin ID en medio) y toma un archivo por coincidencia, así que la línea del implementer no lleva ID; `Allow` y `NextFor` leen `AllowFiles` del texto de la opción que escribió el implementer, nunca del `command` que arma `AllowCommand`.

`internal/agents/agents.go` (contract: "en la opción, una línea `bflow freeze --allow <archivo>` por prueba a liberar; la persona las libera todas con un solo comando que bflow arma"), `internal/guard/frozen_bash.go` (`frozenReason`: pedirla con NEEDS_DECISION en el formato anterior), `internal/guard/guard.go` (deny de `freeze`: "lo corre la persona en su terminal o en el chat con `! bflow freeze <ID> --allow <f1> --allow <f2>`"), `internal/engine/freeze.go` (`frozenRejection`, `FrozenRestoreReason`, igual que `frozenReason`), `adapters/leader/bflow.md` (paso 4 de `ask`: regla `human`), `docs/es/guia.md`, `docs/en/guide.md` (filas de freeze_allow y NEEDS_DECISION), `docs/es/comandos.md`, `docs/en/commands.md` (firma `freeze [ID] [--allow <archivo>]... [--choice n]`), `CHANGELOG.md` (Sin publicar, Cambiado). Después, `bflow render` para `.claude/agents` y `.opencode/agents`, sin editarlos a mano.

## Tasks

- [x] T1 Contrato: `Option.Human`, `flow.AllowCommand`, `engine.AllowOpts`, `(*Engine).Allow` (stub), errores `ErrNotFrozen`/`ErrAllowNotInOption`/`ErrAllowAmbiguous`/`ErrChoiceWithoutDecision`, flags `--allow` repetible y `--choice`. Pruebas en rojo:
  - `internal/engine/freeze_test.go`: `TestAllowApprovesDecisionAndSpawns` (R1, R9), `TestAllowSeveralFilesOneCommand` (R2), `TestAllowSubsetHoldsRest` (R2), `TestAllowInfersChoice` (R3), `TestAllowRejectsNotInOption` (R4), `TestAllowRejectsAmbiguous` (R4), `TestAllowRejectsNotFrozenNoChange` (R4), `TestAllowWithoutDecisionOnlyGrants` (R5), `TestAllowChoiceWithoutDecision` (R5), `TestHoldForAllowShowsCommand` (R7).
  - `internal/flow/next_test.go`: `TestDecisionOptionFreezeCommandHuman` (R6), `TestAllowCommand` (R6).
  - `internal/cli`: `TestFreezeAllowRepeatedFlag` (R1, R5).
  - `cmd/bflow/e2e_hook_test.go`: la prueba existente de que el guard bloquea `bflow freeze` sigue en verde (R8).
- [x] T2 `NextFor` caso `GateDecision`: opción con `AllowCommand`, `Human` y la nueva `description` (R6).
- [x] T3 `(*Engine).Allow` con validación atómica y aprobación de la gate `decision`; `AllowFrozen` delega (R1-R5, R9).
- [x] T4 Comando `freeze` en el CLI: `--allow` repetible, `--choice`, mapeo de errores y `outcomeEnvelope` (R1, R4, R5).
- [x] T5 `holdForAllow`: comando exacto, opción `freeze` `human` y quitar "Ya lo corrí". Ajustar `TestDecisionHoldsUntilFreezeAllow` (cuenta de opciones) y `TestDecisionOptionWarnsFreezeAllow` en esta rama (R6, R7).
- [x] T6 Textos: contrato del implementer, `frozenReason`, deny del guard, `frozenRejection`, `FrozenRestoreReason`, `adapters/leader/bflow.md` (regla `human`); `bflow render`. Al implementer se le pide una línea `bflow freeze --allow <archivo>` por prueba dentro de la opción de NEEDS_DECISION (formato que lee `AllowFiles`); a la persona, un solo comando con `--allow` repetido. Ningún texto sugiere correr un comando por archivo (R8, R10, R11).
- [x] T7 Docs es/en (guía y comandos) y CHANGELOG con aviso de correr `bflow render`/`install` (R11).
