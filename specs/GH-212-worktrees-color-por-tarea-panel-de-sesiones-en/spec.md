# GH-212 · Worktrees: color por tarea, panel de sesiones en el leader, limpieza al cerrar el PR y artefactos en el .bflow principal

## Brief

**Objetivo:** que varias tareas en worktrees se puedan seguir y cerrar sin trabajo a mano: los artefactos de los agentes llegan siempre al `.bflow/` principal, el worktree se borra al cerrar la tarea, y cada tarea se distingue por ID y color.

**Entra**
- Arg `task_dir` (carpeta absoluta de la tarea en el `.bflow/` principal) en cada agente; el contrato de los agentes dice que escriben ahí.
- Rescate: al reportar y al cerrar, bflow mueve al `.bflow/` principal lo que un agente dejó en `<worktree>/.bflow/tasks/<ID>/`, y avisa. Rescate = mover el archivo y borrar la copia del worktree.
- Guard: niega escribir en `.bflow/tasks/` de un worktree, con la ruta buena en el mensaje.
- Limpieza al cerrar la tarea (merge, cierre fuera de bflow por tracker o PR, `bflow drop`): quita el worktree y su carpeta. Con cambios sin commitear no borra y avisa con la ruta. Si falla, avisa y la tarea se cierra igual.
- `bflow status` sin ID con 2+ tareas: tabla de sesiones (ID, carril, fase, turno, espera, desde, worktree). En `--json`, `next` es un `ask` con esa tabla en `display` para el leader.
- Color estable por ID en la salida de texto; con 2+ tareas en curso, cada línea de una salida de tarea lleva `[ID]`. `bflow panel` deja los emojis por texto en color.

**No entra**
- Colores en el chat del leader (el chat no muestra ANSI): ahí se distingue por `[ID]`.
- Statusline y `bflow watch` (siguen igual).
- Sacar `.bflow/evals/` del repo versionado.
- Borrar la rama al cerrar.
- Limpiar con un PR cerrado sin merge si la tarea sigue abierta (solo el aviso de hoy).

**Decisiones nuevas**
- [N] `task_dir` va siempre, con o sin worktree. Descartado: solo con worktree (dos contratos distintos para el agente).
- [N] Rescate central (al reportar y al cerrar) en lugar de leer de los dos `.bflow/`; se quita el respaldo de GH-202 en `existingTestsCheck`. Descartado: leer de ambos lados en cada lector (el review-map viejo de GH-212 venía de ahí). El rescate cubre repos que aún no corrieron `bflow render`.
- [N] Si el archivo existe en los dos lados, gana el más nuevo por fecha de modificación.
- [N] Color = hash FNV del ID sobre una paleta fija de 6 colores (256). Descartado: color por orden de tareas abiertas (cambia al cerrar una). Dos tareas pueden compartir color; el `[ID]` las separa.
- [N] `bflow drop` también quita el worktree (la rama queda). Descartado: dejarlo (es la carpeta que hoy queda suelta).
- [N] Tras `git worktree remove` sin error, si la carpeta sigue (archivos bloqueados en Windows), se borra con `os.RemoveAll`, con protecciones de ruta.

**Riesgos:** borrar una carpeta equivocada (mitigado: solo `rec.Worktree`, nunca el árbol principal, el de la sesión ni un ancestro suyo; solo después de que git lo quitó). Cambia `vcs.Worktrees` (se agrega un método) y el texto del contrato de los agentes (hay que correr `bflow render`).

**Tamaño:** L (engine, cli, guard, agents, adaptador git, skill del leader).

## Discovery

# Discovery GH-212

## Alcance
1. Artefactos en el .bflow principal: bflow pasa en los args de cada agente la carpeta absoluta de la tarea en el .bflow principal (p. ej. `task_dir`) y el oficio de cada agente escribe ahí reportes, contract.md, walkthrough.md, review-map.md y docs.md. bflow lee solo del .bflow principal (se quita el respaldo de leer del worktree que metió GH-202 o queda solo como transición documentada). Agnóstico al proveedor.
2. Limpieza: el worktree y su carpeta física se borran al mergear el PR y también al cerrarlo sin merge (panel/closeOutside). Si tiene cambios sin commitear no se borra: avisa con la ruta.
3. Color por tarea: cada ID tiene un color estable (derivado del ID) en la salida de texto de bflow (status, panel, banners, report). Texto en color, nunca emojis; respeta NO_COLOR y salidas sin TTY. Aplica también a la salida de `bflow panel` que hoy usa emojis.
4. Panel de sesiones en el leader: `bflow status` sin ID muestra una tabla sencilla por tarea: ID (en su color), fase, qué espera (gate o agente), desde cuándo, worktree. Pensada para varias tareas en paralelo.

## Datos clave
- La gate questions debe mostrar las preguntas del review-map vigente (hoy salían viejas porque el review-map nuevo quedaba en el .bflow del worktree); se arregla con el punto 1.

## Errores
- Falla al borrar el worktree: aviso, la tarea se cierra igual.

## Restricciones
- Menos tokens: la tabla compacta; --json sin colores.
- Windows primero (rutas con espacios, junctions no se usan).
- Docs es/en y CHANGELOG.

## Requirements

**Artefactos**
- R1 [D] CUANDO bflow pide lanzar un agente de una tarea, el sistema DEBE incluir en sus `args` la clave `task_dir` con la ruta absoluta de `<árbol principal>/.bflow/tasks/<ID>`, haya worktree o no.
- R2 [D] CUANDO `bflow render` genera los agentes, el contrato DEBE decir que los artefactos (`contract.md`, `walkthrough.md`, `reports/*.md`) se escriben bajo la ruta de `task_dir`, y no nombrar `.bflow/tasks/<id>/` relativo.
- R3 [N] CUANDO una tarea con worktree recibe `bflow report`, el sistema DEBE, antes de validar el reporte, mover al `.bflow/` principal cada artefacto de agente que exista en `<worktree>/.bflow/tasks/<ID>/` y que falte en el principal o sea más nuevo que el del principal, borrar la copia del worktree y agregar un aviso con las rutas movidas.
- R4 [N] CUANDO el artefacto del worktree es igual de nuevo o más viejo que el del principal, el sistema DEBE conservar el del principal y borrar el del worktree.
- R5 [D] El sistema DEBE leer contract.md, walkthrough.md y los reportes solo del `.bflow/` principal (se quita el respaldo del worktree en `existingTestsCheck`).
- R6 [N] CUANDO un agente intenta editar o escribir una ruta bajo `.bflow/tasks/` de un árbol que no es el principal, el guard DEBE negarlo con la regla `bflow_in_worktree` y un mensaje que nombre la ruta equivalente en el `.bflow/` principal.

**Limpieza**
- R7 [D] CUANDO una tarea se cierra por merge (`Merged`), por cierre fuera de bflow (`closeOutside`, motivo `tracker` o `pr`) o por `bflow drop`, el sistema DEBE intentar quitar su worktree.
- R8 [D] SI el worktree tiene cambios sin commitear (modificados o sin seguimiento, sin contar los ignorados), ENTONCES el sistema NO DEBE quitarlo y DEBE avisar con la ruta y hasta 5 archivos.
- R9 [D] CUANDO `git worktree remove` termina sin error y la carpeta sigue existiendo, el sistema DEBE borrarla; si no puede, DEBE avisar con la ruta.
- R10 [N] El sistema NO DEBE borrar una carpeta que sea el árbol principal, el árbol desde donde corre bflow, un ancestro de alguno de ellos o la raíz de un volumen.
- R11 [D] SI quitar el worktree falla, ENTONCES la tarea DEBE quedar cerrada igual y el fallo DEBE ir como aviso.
- R12 [N] Antes de comprobar si hay cambios, el sistema DEBE rescatar los artefactos del worktree (R3) para no perderlos al borrar.

**Panel de sesiones**
- R13 [D] CUANDO `bflow status` corre sin ID, hay 2+ tareas en curso y ninguna corresponde a la rama actual, el sistema DEBE mostrar una tabla con una fila por tarea: ID, carril, fase, turno (`TÚ` o `AGENTE`), espera, desde (duración) y worktree (nombre de la carpeta o `-`).
- R14 [N] Cada `View` de `status_list` en `--json` DEBE traer `turn` (`human`|`agent`), `waiting`, `waiting_since` y `worktree`.
- R15 [N] CUANDO se da R13 con `--json`, `next` DEBE ser `ask` con `skill: "sessions"`, la tabla sin color en `display`, la pregunta "¿Con qué tarea sigues?" y hasta 4 opciones (primero las de turno `human`, luego de la más antigua a la más nueva) con el comando `bflow status <ID>`.
- R16 [N] CUANDO hay 2+ tareas en curso, el `next` de una tarea DEBE traer `task: "<ID>"`, y la skill del leader DEBE decir que, si `next` trae `task`, el mensaje al humano empieza con `[<ID>]`.

**Color e ID**
- R17 [D] El color de un ID DEBE ser siempre el mismo para el mismo ID (hash FNV-1a de 32 bits sobre una paleta fija).
- R18 [D] CUANDO la salida es texto, en una terminal, sin `NO_COLOR` y con `TERM` distinto de `dumb`, el ID DEBE ir en su color; en otro caso, en texto plano. `--json` nunca lleva secuencias de color.
- R19 [D] CUANDO un comando de una tarea (status `<ID>`, report, approve, reject, block, unblock, check, drop, merged) responde en texto y hay 2+ tareas en curso, cada línea de su texto DEBE empezar con `[<ID>] `.
- R20 [D] `bflow panel` NO DEBE usar emojis: los estados van como palabras en color (`cerrada` verde, `ESPERA` amarillo, `SLA`/`VENCIDA` rojo, `aviso:`).

## Design

### Artefactos (R1-R6, R12)
- `internal/engine/worktree.go`: `withWorktree(rec, n)` pasa a `withTaskArgs(rec store.Record, taskDir string, n output.Next) output.Next`. Agrega `task_dir` siempre y `worktree` si `rec.Worktree != ""`. La llama `withDisplay` (display.go) como hoy, con `taskDir = filepath.Join(e.stateRoot(), ".bflow", "tasks", id)`; mejor `e.Store.Path(id, "")` para respetar `Store.Base`.
- Nueva `func (e *Engine) rescueArtifacts(rec store.Record) []string` en worktree.go. Recorre `<rec.Worktree>/.bflow/tasks/<ID>/` y solo toma lo que cumple `flow.IsAgentArtifact(rel)`. Mueve con `Store.WriteFile` + `os.Remove`, regla de mtime de R3/R4, y devuelve avisos `"movido al .bflow principal: <rel> (el agente lo escribió en el worktree)"`. Sin worktree o sin la carpeta, devuelve nil. No sigue symlinks (`d.Type().IsRegular()`).
- `Engine.Report` (commands.go:210): carga el record y llama `rescueArtifacts` antes de `apply`; sus avisos van a `Outcome.Warnings`.
- `existingTestsCheck(ctx, id string)`: pierde el parámetro `worktree` y la rama que leía del worktree (engine.go:144 se ajusta).
- `internal/agents/agents.go` `contract()`: el texto de escritura pasa a ``Escribes `<task_dir>/contract.md` y `<task_dir>/reports/impl.md` (`task_dir` llega en tus args: es la carpeta de la tarea en el `.bflow/` del árbol principal, aunque trabajes en un worktree)``. La viñeta de "Recibes" agrega `task_dir`. `craft/documenter.md:14` dice `<task_dir>` en vez de `.bflow/tasks/<ID>/`. Después, `bflow render` regenera `.claude/` y `.opencode/` (no se editan a mano).
- `adapters/leader/universal_tail.md`: la viñeta de `worktree` agrega que `task_dir` es donde se escriben los artefactos.
- Guard (`internal/guard/guard.go`): `Context` gana `StateRoot string` (raíz con `.bflow/`), que se copia a `ct` en `Evaluate`. En `edit`, si `StateRoot != ""`, `!sameDir(c.Root, c.StateRoot)` y `p` empieza con `.bflow/tasks/`, devuelve `deny("bflow_in_worktree", "%s está en el .bflow del worktree: bflow no lo lee. Escríbelo en %s (arg task_dir).", p, filepath.Join(StateRoot, p))`. Esta regla va antes de `bflow_state`. Quien arma el `Context` del guard (cli/hookcmds.go) llena `StateRoot` con `config.MainRoot`.

### Limpieza (R7-R12)
- `internal/vcs/vcs.go` `Worktrees` gana `WorktreeDirty(ctx context.Context, dir string) ([]string, error)`. Git: `git -C <dir> status --porcelain --untracked-files=all` con el mismo parseo que `Dirty`; los ignorados no cuentan.
- `dropWorktree(ctx, rec) []string` (antes devolvía `string`), en este orden:
  1. Sin `vcs.Worktrees`, sin `rec.Worktree` o sin la carpeta: nil.
  2. Si `sameDir(rec.Worktree, e.Cfg.Root)`: el aviso de hoy.
  3. `rescueArtifacts`.
  4. `WorktreeDirty`: si hay archivos, `"el worktree <ruta> tiene cambios sin commitear (<≤5 archivos>); no se borró"`. Si `WorktreeDirty` falla, avisa y no borra.
  5. `RemoveWorktree`: si falla, el aviso de hoy.
  6. Si la carpeta sigue y `safeToRemove(dir)`, `os.RemoveAll`. Si falla, `"git quitó el worktree pero la carpeta <ruta> quedó (<err>); bórrala a mano"`.
  7. Si todo salió bien, `"worktree quitado: <ruta>"`.
- `safeToRemove(dir string) bool`: falso si `dir` es o contiene a `e.stateRoot()` o a `e.here()` (comparación con `sameDir` y prefijo de ruta limpia, sin distinguir mayúsculas en Windows), o si `filepath.Dir(dir) == dir`.
- Llamadas:
  - `Merged`: ya llama a `dropWorktree`.
  - `closeOutside` (panel.go): cuando cierra (`co == true`) llama `dropWorktree(ctx, rec)` y sus avisos se suman a los de su retorno (`string` → se unen con `"; "`, o pasa a `[]string` si es más limpio).
  - `Drop` (commands.go): llama a `dropWorktree` después de `apply`.

### Panel de sesiones (R13-R16)
- `View` (commands.go:300) gana: `Turn string json:"turn,omitempty"`, `Waiting string json:"waiting,omitempty"`, `WaitingSince *time.Time json:"waiting_since,omitempty"` y `Worktree string json:"worktree,omitempty"`.
- `e.view` los llena con `func waitingFor(v View) (turn, waiting string, since time.Time)`:
  - Gate: `human`, `"gate <name>"`, `GateSince`.
  - Bloqueada: `human`, `"desbloquear"`, `Since`.
  - Spawn: `agent`, `"agentes: a, b"`, `Since`.
  - `in_review`: `human`, `"merge del PR #n"` o `"merge"`, `Since`.
  - `paused`: `human`, `"reanudar"`, `Since`.
  - `wait` u otro: `agent`, `Next.Reason` recortado a 40 runas, `Since`.
  - `nextLabel` de metricscmds.go se reemplaza por `Waiting` donde se use.
- `internal/cli/flowcmds.go`, rama sin ID de `runStatus`: si hay 2+ views, arma `renderSessions(views []engine.View, m bannerMode, now time.Time) string`. La tabla tiene columnas alineadas por el ancho del texto sin color y encabezado `ID CARRIL FASE TURNO ESPERA DESDE WORKTREE`; el turno usa `who(m, human)` de watch.go y el ID `paintTask(m, id)`. Desde = `metrics.Duration(now - WaitingSince)`. Worktree = `filepath.Base` o `-`. Primera línea: `bflow: N tareas en curso`.
- Con 2+ views, `next` = `engine.SessionsNext(views)`, en el engine, sin color:
  - `Action: ask`, `Skill: "sessions"`.
  - `Display: renderSessions(..., bannerOff, now)`.
  - `Question: "¿Con qué tarea sigues?"`.
  - `Options`: `{ID: <ID>, Label: "<ID> · <waiting>", Command: "bflow status <ID>"}`, máximo 4, en el orden de R15.
  - `renderSessions` vive en engine (sin color) y cli le agrega color.
- `output.Next` gana `Task string json:"task,omitempty"`. `withDisplay` lo llena con `rec.Flow.ID` si `e.openCount() >= 2`; `openCount` cuenta los records que no están en done ni dropped.
- `adapters/leader/bflow.md`:
  - Una línea: "Si `next` trae `task`, empieza cada mensaje al humano sobre ese paso con `[<task>]`."
  - Una sección `## sessions`: "Escribe `display` tal cual; pregunta con {{ask_tool}} y corre el `command` elegido."

### Color (R17-R20)
- Nuevo `internal/cli/taskcolor.go`:
  - `var taskPalette = []string{"38;5;39", "38;5;170", "38;5;36", "38;5;172", "38;5;99", "38;5;71"}`.
  - `func taskColor(id string) string`: FNV-1a 32 de `strings.ToUpper(id)`, módulo `len(taskPalette)`.
  - `func paintTask(m bannerMode, id string) string`: `paint(m, taskColor(id), id)`.
  - `func tagLines(m bannerMode, id, text string) string`: antepone `"[" + paintTask(m, id) + "] "` a cada línea no vacía.
  - El modo sale de `bannerFor(c)`: ya respeta TTY, `--json`, `NO_COLOR` y `TERM=dumb`. `bannerOff` y `bannerASCII` dan texto plano.
- `output.Envelope` gana `Tag string json:"-"`. Los envelopes de tarea (`viewEnvelope` y el helper común de Outcome en cli) ponen `Tag = id` solo si `e.OpenCount() >= 2` (se exporta). `emit` (cli.go): si `!asJSON && e.Tag != ""`, `e.Text = tagLines(mode, e.Tag, e.Text)`. `emit` recibe el modo con la misma lógica que `bannerFor`, sobre `env.Stdout`.
- `renderPanel(rep, m bannerMode)`:
  - `✅` → `paint(m, cDone, "cerrada")`.
  - `📋` → texto plano.
  - `🟡` → `paint(m, cHuman, "ESPERA")`.
  - `🔴` → `paint(m, "1;31", "SLA")`, o `VENCIDA` si está vencida.
  - `⚠` → `aviso:`.
  - IDs con `paintTask`.

### Seguridad
- Authz: sin cambios. El guard gana una regla de negación y no relaja ninguna.
- Borrado: solo `rec.Worktree` (de `state.json` local), solo después de que git lo quitó y con `safeToRemove`. `RemoveAll` no se llama si `WorktreeDirty` falló o encontró cambios.
- Rescate: solo nombres que pasan `IsAgentArtifact`; las rutas se arman con `Store.Path` (valida el ID con `ValidID`); no sigue symlinks ni sale de la carpeta de la tarea.
- Datos sensibles: los avisos muestran rutas y nombres de archivo, no contenido.
- `--json` no lleva secuencias ANSI (R18).

### Pruebas existentes que cambian
- `internal/engine/worktree_test.go` `TestDropWorktree`: `fakeWT` gana `WorktreeDirty`; `dropWorktree` devuelve `[]string`; después del primer caso la carpeta ya no existe (R9), así que el caso "con cambios" la vuelve a crear.
- `internal/engine/contract_existing_worktree_test.go` `TestContractExistingReadsContractFromWorktree`: queda y debe pasar por el rescate (R3).
- `internal/agents/agents_test.go` (líneas ~45, 109, 190, 215): textos con `<task_dir>/…`.
- `internal/cli/ui_test.go` y `calls_test.go`, en lo que toque `renderPanel`: sin emojis y con la nueva firma.

### Docs
El documenter actualiza `docs/es/comandos.md`, `docs/en/commands.md` (status sin ID, panel) y `docs/es/configuracion.md` y `docs/en/configuration.md` (`vcs.worktrees`: limpieza y `task_dir`), y escribe el changelog de la tarea.

## Tasks

- [ ] T1 Contrato (R1-R20):
  - Firmas: `withTaskArgs`, `rescueArtifacts`, `dropWorktree` → `[]string`, `safeToRemove`, `Worktrees.WorktreeDirty` (git y fakes), `View.{Turn,Waiting,WaitingSince,Worktree}`, `output.Next.Task`, `output.Envelope.Tag`, `engine.SessionsNext`, `Engine.OpenCount`, `guard.Context.StateRoot`, `taskColor`, `paintTask`, `tagLines`, `renderSessions` y `renderPanel(rep, m)`. Todas como stubs.
  - Pruebas en rojo:
    - `internal/engine/worktree_test.go`: `TestNextArgsTaskDir`, `TestReportRescuesWorktreeArtifacts`, `TestRescueKeepsNewerMain`, `TestDropWorktreeDirtyKeeps`, `TestDropWorktreeRemovesLeftoverDir`, `TestDropWorktreeRefusesStateRoot`, `TestCloseOutsideDropsWorktree` y `TestDropTaskDropsWorktree`.
    - `internal/engine/sessions_test.go`: `TestViewWaitingFor`, `TestSessionsNextOrder` y `TestNextTaskWhenSeveralOpen`.
    - `internal/guard/guard_test.go`: `TestGuardDeniesBflowTasksInWorktree`.
    - `internal/agents/agents_test.go`: `TestContractWritesTaskDir`.
    - `internal/cli/taskcolor_test.go`: `TestTaskColorStable`, `TestPaintTaskNoColor` y `TestTagLines`.
    - `internal/cli/ui_test.go`: `TestRenderSessionsTable`, `TestStatusListSessionsJSON` (sin `\x1b`) y `TestRenderPanelNoEmojis`.
    - `internal/adapters/vcs/git/git_test.go`: `TestWorktreeDirty`.
    - `cmd/bflow/e2e_worktree_cleanup_test.go`: `TestE2EWorktreeCleanupOnClose`.
  - Ajustes a las pruebas existentes de "Pruebas existentes que cambian".
- [ ] T2 Artefactos (R1, R3-R5, R12):
  - `withTaskArgs` en `withDisplay`.
  - `rescueArtifacts` y su llamada en `Report`.
  - Quitar el respaldo de `existingTestsCheck`.
- [ ] T3 Contrato de agentes y guard (R2, R6):
  - Texto de `contract()`, `craft/documenter.md` y `universal_tail.md`.
  - Regla `bflow_in_worktree` y `StateRoot` en el `Context` del hook.
  - Correr `bflow render`.
- [ ] T4 Limpieza (R7-R11): `WorktreeDirty` en git, `dropWorktree` nuevo con `safeToRemove`, y las llamadas desde `closeOutside` y `Drop`.
- [ ] T5 Panel de sesiones (R13-R16):
  - Campos de `View` y `waitingFor`.
  - `renderSessions` y `SessionsNext` en `runStatus`.
  - `Next.Task` en `withDisplay`.
  - Sección `sessions` y regla `[<task>]` en `adapters/leader/bflow.md`.
- [ ] T6 Color (R17-R20): `taskcolor.go`, `Envelope.Tag` en los envelopes de tarea y en `emit`, y `renderPanel` sin emojis.
- [ ] T7 Check completo en verde; el e2e con worktree real cubre merge y drop en Windows con una ruta con espacios (R7-R10).
