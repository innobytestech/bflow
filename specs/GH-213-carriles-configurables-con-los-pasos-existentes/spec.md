# GH-213 · Carriles configurables con los pasos existentes; los actuales quedan por defecto

## Brief

**Objetivo:** que un equipo arme carriles propios en `flow.lanes` de bflow.yaml con las fases que ya existen más una fase nueva `plan` (carril sin SDD), sin que full, light y hotfix cambien.

**Entra**
- Validación completa al cargar: fases conocidas, orden, repetidas, obligatorias, contract requiere spec, plan excluye spec y contract, nombre `[a-z][a-z0-9-]*`.
- `start`/`new`, banner, watch, la UI y el rechazo `not_started` dejan la lista fija full|light|hotfix y muestran los carriles configurados.
- `doctor` lista cada carril con sus fases y lo marca `propio` o `redefinido`.
- Fase `plan` (va después de discovery) con su gate: el plan llega por `approve --gate plan --stdin` y se guarda en `specs/<ID>-<slug>/plan.md`, versionado como la spec.
- Skill `plan` en el adaptador (modo plan de la herramienta si existe; si no, el agente nuevo `bflow-planner`, de solo lectura). Reviewer, implementer y documenter reciben `plan` cuando no hay spec.
- Carril por defecto nuevo `plan`: plan, implementing, quality, documenting, walkthrough, in_review, done.
- Docs es/en de `flow.lanes` con ejemplo; e2e de un carril propio y del carril plan.

**No entra:** el walkthrough socrático (issue aparte); reglas de hotfix (rama `hotfix/`, `--fixes`, `--no-repro`, prueba de reproducción) en carriles propios: siguen atadas al nombre `hotfix`.

**Decisiones nuevas**
- [N1] plan.md se escribe antes de aplicar el approve, junto a la spec, para que la creación de rama y worktree lo copie y lo commitee como hace con la spec. Descartado: escribirlo después del apply (en un worktree quedaría fuera de la rama).
- [N2] Approve del gate plan con plan vacío se rechaza (`plan_empty`) en la máquina de estados. Descartado: aceptarlo y dejar al reviewer sin nada que rastrear.
- [N3] Walkthrough, rondas de calidad y decisiones ofrecen "Volver a plan" en los carriles con plan, igual que hoy "Volver a spec". Descartado: sin regreso (habría que retirar la tarea).
- [N4] La ayuda estática (`Summary`) dice `--lane <carril>`; los mensajes que corren con config (uso incompleto, banner, watch, `not_started`) listan los carriles reales. Descartado: cargar config al registrar comandos.
- [N5] `bflow-planner` se genera solo si algún carril tiene plan (por defecto sí, por el carril `plan`); no reporta a bflow, devuelve el plan como respuesta. Modelo por defecto sonnet, configurable en `agents.planner`.
- [N6] `plan` también acepta `bflow pause` y `flow.budget`, como discovery.

**Riesgos**
- Las pruebas que comparan la lista completa de carriles (opciones del gate lane, intake, `unknown_lane`) cambian por el carril `plan` nuevo. El comportamiento de full, light y hotfix no cambia.
- La skill depende de que la sesión pase el plan completo por stdin. Si lo resume, el reviewer rastrea contra un plan pobre.

**Tamaño:** grande (≈20 archivos en flow, config, engine, cli, agents, adapters y docs; 9 tareas).

## Discovery

# Discovery GH-213

## Alcance
- Carriles configurables en `flow.lanes` de bflow.yaml (mapa nombre -> lista ordenada de fases). El mecanismo ya existe (Flow.Core mezcla con DefaultLanes); se completa:
  - `config.Validate` usa la validación completa de `flow.validLane` (fases conocidas, orden, repetidas, obligatorias, contract requiere spec) para que el error salga al cargar la config.
  - Nombres de carril: `[a-z][a-z0-9-]*`.
  - Ayuda y mensajes de `new`/`start --lane` y banner salen de los carriles configurados (no la lista escrita a mano full|light|hotfix).
  - `doctor` lista los carriles con sus fases y marca como "redefinido" un carril por defecto que bflow.yaml cambió.
  - Docs (`docs/es/configuracion.md`): `flow.lanes`, reglas y ejemplo de carril propio.
- Nueva fase `plan` (carril sin SDD):
  - Va en `flow.Order` después de discovery. Excluyente con spec: un carril lleva plan o spec, no los dos; plan no admite contract (las pruebas se escriben en implementing).
  - Gate `plan`: el núcleo es agnóstico; recibe el plan como texto por stdin (`bflow approve <id> --gate plan --stdin`) y lo guarda en `specs/<id>/plan.md`.
  - Adaptador (`bflow render`): la skill indica usar el modo plan de la herramienta si existe (plan mode en Claude Code, agente plan en OpenCode); si no, lanzar el agente nuevo `bflow-planner` (solo lectura, cualquier modelo).
  - Reviewer y walkthrough rastrean contra plan.md cuando no hay spec.
  - Nuevo carril por defecto `plan`: plan, implementing, quality, documenting, walkthrough, in_review, done.
- Full, light y hotfix se comportan igual que antes sin configurar nada.

## Decisiones
- Redefinir full/light/hotfix en bflow.yaml se permite, con la misma validación; doctor lo marca como redefinido.
- Reglas propias de hotfix (rama hotfix/, --no-repro) van solo con el nombre `hotfix`; los carriles propios usan rama feature/ y prueba de reproducción normal. Se documenta.
- Reglas de seguridad: bastan las actuales (quality obligatoria = check verde antes del PR; contract requiere spec y congela pruebas). Se documentan.
- La fase plan entra en GH-213; el walkthrough socrático va en un issue aparte.

## Errores
- Config inválida (fase desconocida, fuera de orden, falta obligatoria, plan+spec, plan+contract, nombre inválido): error al cargar con el carril y el motivo.
- `--lane` desconocido: rechazo `unknown_lane` con la lista de carriles configurados.

## Cómo sé que terminó
- Un carril propio en bflow.yaml corre de punta a punta (prueba e2e), y el carril plan también.
- full, light y hotfix sin cambios: las pruebas actuales pasan sin tocarlas.

## Requirements

**Carriles configurables**
- R1 [D] CUANDO bflow.yaml no define `flow.lanes`, el sistema DEBE recorrer full, light y hotfix con las mismas fases, gates, rama y reglas de hotfix que antes.
- R2 [D] CUANDO `flow.lanes` define un carril con nombre nuevo, el sistema DEBE sumarlo a los carriles por defecto. `start`/`new --lane <nombre>` DEBEN aceptarlo y la tarea DEBE recorrer sus fases en orden hasta done.
- R3 [D] CUANDO `flow.lanes` redefine full, light, hotfix o plan, el sistema DEBE usar las fases del yaml con la misma validación.
- R4 [D] CUANDO un carril tiene una fase desconocida, fases fuera de orden o repetidas, o le falta implementing, quality, walkthrough, in_review o done, cargar la config DEBE fallar con un error que nombre el carril y el motivo.
- R5 [D] CUANDO un carril lleva contract sin spec, plan junto con spec o plan junto con contract, cargar la config DEBE fallar con un error que nombre el carril y el motivo.
- R6 [D] CUANDO el nombre de un carril no cumple `^[a-z][a-z0-9-]*$`, cargar la config DEBE fallar con `flow.lanes.<nombre>: nombre inválido`.
- R7 [D] CUANDO `start` o `new` reciben un carril que no existe, el sistema DEBE rechazar con `unknown_lane` y listar los carriles configurados.
- R8 [D] CUANDO falta `--lane`, o el banner, watch, la UI o `not_started` sugieren cómo empezar, el texto DEBE listar los carriles configurados o decir `<carril>`, nunca la lista fija `full|light|hotfix`.
- R9 [D] CUANDO corre `bflow doctor`, el sistema DEBE mostrar una línea por carril con sus fases en orden. La línea DEBE marcar `propio` si el carril no es de los de por defecto y `redefinido` si es uno de ellos con otras fases.
- R10 [D] CUANDO la tarea va en un carril distinto de `hotfix`, el sistema DEBE crear la rama con el prefijo de feature, rechazar `--fixes` con `fixes_needs_hotfix` y no exigir la prueba de reproducción de hotfix.

**Fase plan**
- R11 [D] La fase `plan` DEBE ir en `flow.Order` justo después de discovery y antes de spec.
- R12 [D] CUANDO una tarea entra a plan y el scout no está pendiente, el sistema DEBE abrir el gate `plan`. Si el scout está pendiente, DEBE abrirlo cuando el scout reporte.
- R13 [D] CUANDO el gate plan está abierto, `next` DEBE pedir a la sesión `ask` con skill `plan` y la opción `bflow approve <ID> --gate plan --stdin`.
- R14 [D] CUANDO se aprueba el gate plan con texto por stdin o `--file`, el sistema DEBE guardarlo en `specs/<ID>-<slug>/plan.md` y avanzar a la fase siguiente del carril. La creación de rama (con worktree o sin él) DEBE commitear plan.md.
- R15 [N] CUANDO se aprueba el gate plan sin texto o solo con espacios, el sistema DEBE rechazar con `plan_empty` y dejar el estado igual, sin escribir plan.md.
- R16 [D] CUANDO `approve --stdin` llega con un gate distinto de discovery o plan, o el texto pasa de 64 KiB, el sistema DEBE rechazar como hoy (`bad_attachment`, `discovery_too_long`).
- R17 [D] CUANDO el carril tiene plan, los agentes lanzados DEBEN recibir el arg `plan` con la ruta de plan.md. `bflow show <ID> plan` DEBE devolver su contenido.
- R18 [D] CUANDO el carril tiene plan y no spec, el reviewer DEBE rastrear contra plan.md, y el implementer y el documenter DEBEN tomarlo como su referencia (su oficio lo dice).
- R19 [D] CUANDO algún carril configurado tiene plan, `bflow render` DEBE generar el agente `bflow-planner` (herramientas Read y Bash, sin Write) con un oficio que no escribe archivos y devuelve el plan como respuesta.
- R20 [D] La skill de la sesión principal DEBE traer la sección `plan`: usar el modo plan de la herramienta si existe (Claude Code: plan mode; OpenCode: agente plan); si no, lanzar `bflow-planner`. Al aprobar, DEBE pasar el plan completo por stdin.
- R21 [D] Sin configurar nada, DEBE existir el carril `plan` con plan, implementing, quality, documenting, walkthrough, in_review y done.
- R22 [N] CUANDO el carril tiene plan, el walkthrough, el gate de rondas y las decisiones DEBEN ofrecer "Volver a plan". Al volver, DEBE reabrirse el gate plan y un nuevo approve DEBE sobrescribir plan.md.
- R23 [N] La fase plan DEBE aceptar `bflow pause` y `flow.budget`. Tracker, etiqueta de GitHub y `Upcoming` DEBEN conocerla como parada humana.
- R24 [D] La documentación (es y en) DEBE explicar `flow.lanes`, las reglas de validación, las reglas que solo tiene hotfix, la fase plan y un ejemplo de carril propio.

## Design

### Núcleo (`internal/flow`)
- `types.go`: `Plan Phase = "plan"`; `Order = {Discovery, Plan, Spec, Contract, Implementing, Paused, Quality, Documenting, Walkthrough, InReview, Done}`. `LanePlan Lane = "plan"`; el nombre `Plan` ya lo usa la fase. `GatePlan Gate = "plan"`.
- `next.go`: `PlanPath(id, slug string) string` = `path.Dir(SpecPath(id, slug)) + "/plan.md"`, igual que `MemoryPath`.
- `config.go`:
  - `DefaultLanes()` suma `LanePlan: {Plan, Implementing, Quality, Documenting, Walkthrough, InReview, Done}`; full, light y hotfix quedan igual (R1, R21).
  - `validLane` suma `plan y spec son excluyentes` y `plan no admite contract` (R5).
  - `BudgetPhases` suma `Plan` (R23).
  - Nuevo `func (c Config) HasPhase(p Phase) bool`: algún carril tiene p.
- `machine.go`:
  - `enter(Plan)`: si `s.Scout != ScoutPending`, abre `GatePlan`. `scoutReport` también abre `GatePlan` cuando `s.Phase == Plan` (R12).
  - `approve` caso `GatePlan`: si `strings.TrimSpace(ev.Attachment) == ""`, rechaza con `plan_empty` y el motivo "el plan llega por stdin o --file y no puede ir vacío" (R15). Si trae texto, `t.enter(t.cfg.after(s.Lane, Plan))`.
  - `pause` acepta `Plan` (R23).
  - `rejectTargets`: `GatePlan: {Plan}`, `GateRounds: {Spec, Plan}`, `GateWalkthrough: {Implementing, Spec, Plan}`. `decisionTargets` recorre `{Contract, Spec, Plan}` (R22).
  - `laneNames` pasa a ser `LaneNames(cfg Config) []string`, ordenado; el rechazo `unknown_lane` lo une con ", " (R7).
- `next.go`:
  - `gateNext` caso `GatePlan`: `Skill: "plan"`, pregunta "Arma el plan con el humano (modo plan de tu herramienta o bflow-planner). Cuando lo apruebe, pásalo completo por stdin." y una opción `approve` con `cmd("approve", id, "--gate", "plan", "--stdin")` (R13).
  - GateWalkthrough, GateRounds y GateDecision agregan `rejectOpt(..., "plan", "Volver a plan", Plan)` si `cfg.has(s.Lane, Plan)`. En GateRounds, la opción "Volver a spec" pasa `--to spec` explícito (R22).
  - `spawnNext` agrega `args["plan"] = PlanPath(...)` si `cfg.has(s.Lane, Plan)` (R17).
  - `laneHelp[LanePlan]` = "Cambio claro sin spec: un plan aprobado con el humano y directo a implementar; la compuerta de calidad no se salta." `laneOptions` ordena full, light, plan, hotfix y después los propios, por nombre (hoy salen en el orden del mapa).
  - `Upcoming`: `enter(Plan)` devuelve `Step{Phase: Plan, Gate: GatePlan}`; con `GatePlan` pendiente devuelve `enter(cfg.after(s.Lane, Plan))` (R23).

### Config (`internal/config/config.go`)
- `Validate`, bloque `flow.lanes`: antes de revisar las fases, comprueba el nombre con `laneNameRe = regexp.MustCompile("^[a-z][a-z0-9-]*$")` y reporta `flow.lanes.%s: nombre inválido (usa minúsculas, dígitos y guiones; empieza con letra)` (R6). El orden, las fases obligatorias y los pares excluyentes ya los revisa `core.Validate()` con `validLane`, con el mensaje `flow: carril X: motivo` (R4, R5).
- Excepción en el chequeo "agents.%s no trabaja en ninguna fase": `planner` cuando `core.HasPhase(flow.Plan)`, como hoy con scout (R19).

### Engine
- `commands.go Approve`: si el gate pendiente es `GatePlan` y `strings.TrimSpace(o.Attachment) != ""`, escribe plan.md en `filepath.Join(e.Cfg.Root, PlanPath)` con `MkdirAll` y `store.WriteAtomic` **antes** de `e.apply` [N1]. Si apply falla, borra el archivo solo si no existía antes; si ya existía (al volver a plan), restaura el contenido anterior (R14, R15).
- `engine.go`:
  - `commitSpec` corre si el carril tiene Spec o Plan.
  - `specFiles` agrega `PlanPath` si el archivo existe. Así `createWorktree` (que copia `specFiles`) y la creación de rama sin worktree lo llevan y lo commitean (R14).
- `pr.go`: el cuerpo del PR cita `Plan: \`<ruta>\`` cuando el carril tiene plan y no spec.
- `spec.go Show`: `what == "plan"` lee `PlanPath`. Si no existe, responde "<ID> todavía no tiene plan". La lista de "disponibles" suma `plan` (R17).
- `engine.go:125` (`not_started`): `--lane <carril>` en vez de la lista fija (R8).
- Sin cambios: `engine.go:214` (repro solo con `Lane == Hotfix`), `branchName` (prefijo de hotfix solo con `Hotfix`) y `machine.go` `fixes_needs_hotfix` (R10).

### CLI
- `flowcmds.go`:
  - `Summary` de start/new dice `--lane <carril>`.
  - `falta --lane` y los mensajes de uso listan `flow.LaneNames(e.flowCfg())` cuando hay engine (R8).
  - approve: la ayuda de `--stdin` pasa a "el discovery o el plan llega por stdin". La comprobación acepta `discovery` y `plan`; otro gate → `bad_attachment` "--stdin solo aplica a los gates discovery y plan". El tope de 64 KiB y su código no cambian (R16).
- `banner.go:177`, `watch.go:347` y `ui/index.html:733`: `--lane <carril>`. Banner y watch agregan `(carriles: a, b, …)` cuando tienen config (R8).
- `ui.go humanStops`: suma `flow.Plan`.
- `setupcmds.go runDoctor`: después de `config`, llama a `doctorLanes(core flow.Config, yaml map[string][]string, add)`. Emite una línea por carril, ordenadas como `laneOptions`, con área `carril` y detalle `<nombre>: fase > fase > …`. Agrega ` · propio` si el nombre no está en `flow.DefaultLanes()` y ` · redefinido` si está con otras fases. Estado `ok` (R9).

### Tracker
- `internal/tracker/states.go`: `flow.Plan: {[]string{"Plan", "Spec pendiente", "Spec"}, "unstarted", "#818CF8"}`.
- `internal/adapters/tracker/github/setup.go`: `flow.Plan: "BLUE"` (R23).

### Agentes y adaptadores
- `internal/agents/agents.go`:
  - `catalog["planner"]` = {"Lee el repo y propone un plan de implementación para aprobar con el humano.", "sonnet", "medium", nil, …}.
  - `Build` agrega `plannerSpec(conf["planner"], root)` si `fc.HasPhase(flow.Plan)`. Se arma como `scoutSpec`: `Tools: {Read, Bash}`, contrato fijo `plannerContract()`: recibe `id`, lee `bflow show <id> task|scout` y `bflow show memory`, no escribe archivos ni corre `bflow report`, y su respuesta final es solo el plan en markdown (R19).
  - `contract()`: la línea "Recibes…" suma `plan` (ruta del plan, en carriles sin spec).
- `internal/agents/craft/planner.md` (nuevo, ≤15 líneas): objetivo, archivos a tocar con ruta, pasos en orden, pruebas que demuestran cada paso, riesgos y lo que no entra. Sin código.
- Oficios (R18):
  - `reviewer.md`: "Sin spec, la trazabilidad es contra el plan (`plan`): cada paso tiene su cambio y su prueba."
  - `implementer.md`: "Con `plan` en vez de spec, implementas el plan; no hay contrato y las pruebas se escriben en implementing."
  - `documenter.md`: "o el plan".
- `adapters/leader/bflow.md` nueva sección `## plan`: "Usa {{plan_mode}}; si no hay, lanza el subagente `bflow-planner` con `id`. Muestra el plan completo, ajústalo con el humano y, cuando lo apruebe, pásalo completo por stdin al comando de la opción; no lo resumas ni lo guardes en un archivo." (R20).
- Valores de `plan_mode` por adaptador:
  - Claude (`adapters/claude/embed.go`): "el plan mode de Claude Code (EnterPlanMode; el plan queda al salir con ExitPlanMode)".
  - OpenCode (`adapters/opencode/embed.go`): "el agente `plan` de OpenCode (pídele al humano que cambie con Tab)".
  - Universal (`adapters/leader/universal.go`): "el modo plan de tu herramienta, si lo tiene".
- Plan mode: modo de Claude Code en el que la sesión solo lee y propone un plan antes de editar.

### Docs
- `docs/es/configuracion.md` y `docs/en/configuration.md`, sección "Carriles": `flow.lanes`, fases válidas en orden, obligatorias, pares excluyentes, nombre, carriles por defecto (incluido plan), reglas que solo tiene `hotfix` y un ejemplo:
  ```yaml
  flow:
    lanes:
      docs: [spec, implementing, quality, walkthrough, in_review, done]
  ```
- `docs/{es,en}/comandos.md|commands.md`: `--lane <carril>`, `approve --gate plan --stdin`, `show <ID> plan`. `conceptos.md|concepts.md`: la fase plan.

### Decisiones descartadas
- Modelar "check verde antes del PR" y "pruebas congeladas" como reglas nuevas: ya las cubren quality obligatoria y contract-requiere-spec (discovery).
- Validar los carriles en `config.Validate` con una copia de `validLane`: `core.Validate()` ya corre al cargar. Duplicarla separaría los mensajes.
- Guardar el plan en `.bflow/tasks/<ID>/plan.md`: no llegaría al PR ni al worktree.

### Seguridad
- Authz: ninguna superficie nueva; `approve` sigue siendo de la persona o de la sesión.
- Validación:
  - El plan por stdin se limita a 64 KiB.
  - La ruta del plan sale de `PlanPath(ID, slug)`; el slug ya está validado. No se aceptan rutas del usuario, así que no hay escritura fuera de `specs/`.
  - El nombre del carril se valida con regex y nunca se usa como ruta.
- Errores:
  - `plan_empty`, `bad_attachment` y `unknown_lane` salen con código 2.
  - Un approve fallido no deja plan.md nuevo.
- Datos sensibles: plan.md es versionado. La skill y el oficio del planner piden no copiar secretos ni valores de `.env`.

## Tasks

- [ ] **T1 · Contrato.** Constantes y firmas con stubs:
  - `flow.Plan`, `flow.LanePlan`, `flow.GatePlan`.
  - `flow.PlanPath(id, slug string) string`, `flow.LaneNames(cfg Config) []string`, `(flow.Config).HasPhase(p Phase) bool`.
  - `cli.doctorLanes(core flow.Config, yaml map[string][]string, add func(area, status, format string, a ...any))`.
  - `agents.plannerSpec(c config.AgentConf, root string) (Spec, error)`.

  Pruebas que deben fallar:
  - `internal/flow/config_test.go`: `TestDefaultLanesUnchanged` (full/light/hotfix idénticos, plan presente; R1, R21), `TestValidLanePlanRules` (plan+spec, plan+contract, plan fuera de orden; R5, R11).
  - `internal/flow/plan_test.go`:
    - `TestPlanGateOpensOnEnter`, `TestPlanGateWaitsForScout` (R12).
    - `TestPlanNextAsksStdin` (R13).
    - `TestApprovePlanEmptyRejected` (R15), `TestApprovePlanAdvances` (R14).
    - `TestPlanSpawnArgs` (R17), `TestBackToPlan` (R22), `TestPlanPauseAndUpcoming` (R23).
  - `internal/flow/lanes_test.go`: `TestCustomLaneRunsToDone` (R2), `TestCustomLaneNoHotfixRules` (R10), `TestUnknownLaneListsConfigured` (R7).
  - `internal/config/config_test.go`: `TestLaneNameInvalid` (R6), `TestLaneRulesAtLoad` (R4, R5), `TestLaneRedefined` (R3).
  - `internal/engine/plan_test.go`:
    - `TestApprovePlanWritesFile` (R14), `TestApprovePlanFailKeepsNoFile` (R15).
    - `TestPlanInSpecFiles` (R14), `TestShowPlan` (R17).
  - `internal/cli/lanes_test.go`: `TestApproveStdinPlan` (R16), `TestStartMissingLaneListsConfigured` (R8), `TestDoctorLanes` (R9).
  - `internal/agents/agents_test.go`: `TestPlannerRenderedWithPlanLane`, `TestPlannerReadOnly` (R19).
  - `adapters/leader/leader_test.go`: `TestSkillPlanSection` (R20).
  - `cmd/bflow/e2e_test.go`: `TestE2ECustomLane` (R2), `TestE2EPlanLane` (R14, R21).
- [ ] **T2 · Núcleo de carriles y fase plan.** types, `validLane`, `DefaultLanes`, `HasPhase`, `LaneNames`, `enter`/`scoutReport`/`approve`/`pause`, rejectTargets, decisionTargets, `Upcoming`, `BudgetPhases` (R1, R2, R5, R7, R10, R11, R12, R15, R21, R22, R23).
- [ ] **T3 · `next` de la fase plan.** `gateNext` (GatePlan y "Volver a plan"), `spawnNext` con `plan`, `laneHelp`, orden de `laneOptions` (R13, R17, R22).
- [ ] **T4 · Config.** Regex del nombre, excepción de `planner`, pruebas de carga (R3, R4, R5, R6).
- [ ] **T5 · Engine.** plan.md antes del apply con restauración, `specFiles`/`commitSpec`, `show plan`, PR, `not_started` (R8, R14, R15, R17).
- [ ] **T6 · CLI y tracker.**
  - `--lane <carril>`, mensajes con carriles reales, `approve --stdin` para plan.
  - banner, watch, UI, `humanStops`, `doctorLanes`.
  - estados del tracker y color de GitHub (R7, R8, R9, R16, R23).
- [ ] **T7 · Agentes y skill.** `planner` en el catálogo y craft, `plannerSpec`, línea `plan` del contrato, oficios de reviewer/implementer/documenter, sección `## plan` y `plan_mode` en los tres adaptadores; correr `bflow render` (R18, R19, R20).
- [ ] **T8 · E2E.** Carril propio sin documenting de punta a punta y carril plan con `approve --gate plan --stdin` hasta el PR. Las pruebas existentes de full, light y hotfix pasan; solo se tocan las que comparan la lista completa de carriles (R1, R2, R14, R21).
- [ ] **T9 · Docs.** `configuracion.md`/`configuration.md`, `comandos.md`/`commands.md`, `conceptos.md`/`concepts.md` (R24).
