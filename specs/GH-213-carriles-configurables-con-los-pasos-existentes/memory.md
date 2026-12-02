## Mapa del repo
- `internal/flow/types.go`: fases (`Order`), carriles (`LanePlan`) y gates (`GatePlan`); `flow.PlanPath` da la ruta de plan.md.
- `internal/flow/config.go` y `internal/flow/machine.go`: validación de carriles (`validLane`) y transiciones de la fase plan.
- `internal/flow/next.go`: opciones del gate plan, "Volver a plan" y `LaneOrder` (carriles configurados).
- `internal/engine/commands.go`: `writePlan` y `restore` para el approve de plan.
- `internal/engine/engine.go`: `specFiles` y `versionsDocs` tratan plan.md como la spec.
- `internal/config/config.go`: validación del nombre de carril y excepción de `agents.planner`.
- `internal/agents/agents.go`: `plannerSpec` y el agente `bflow-planner` (solo lectura).
- `internal/cli/setupcmds.go`: `doctorLanes` lista carriles con `propio`/`redefinido`.

## Convenciones
- Los mensajes de carril se generan con `LaneNames`/`LaneOrder`, nunca con la lista escrita a mano full|light|hotfix.
- Las reglas de hotfix dependen del nombre `hotfix`, no de la fase; los carriles propios no las heredan.

## Trampas
- `GateRounds` sin `--to` en el carril plan toma Spec como destino y responde `invalid_target`; `next` pasa `--to plan` explícito.
- Volver a plan tras crear la rama deja plan.md modificado sin commitear hasta el PR; el reviewer de esa ronda no lo ve en el diff.
- Si `apply` falla después de que `carrySpec` movió plan.md al worktree, `restore` no limpia la copia del worktree.
- `restore` borra plan.md si `ReadFile` falla por otro motivo que "no existe" (no lo repone).
- La skill `plan` depende de que la sesión pase el plan completo por stdin; un resumen empobrece el reviewer.
- En `leader_test.go` la sección `## plan` de la skill no tiene prueba ejecutable (R20 sin código).

## Decisiones
- [N1] plan.md se escribe antes del apply, junto a la spec, para que la rama y el worktree lo copien y commiteen.
- [N2] Aprobar el gate plan con texto vacío se rechaza con `plan_empty` en la máquina de estados.
- [N5] `bflow-planner` se genera si algún carril tiene plan (por defecto sí); devuelve el plan como respuesta, sin reportar a bflow.
- Un carril lleva plan o spec, no ambos; plan no admite contract (las pruebas se escriben en implementing).
