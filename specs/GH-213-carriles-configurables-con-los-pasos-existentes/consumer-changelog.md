# Cambios para consumidores · GH-213

Carriles configurables en `flow.lanes` y la fase nueva `plan`.

## Rompe compatibilidad

- **`flow.lanes` se valida completo al cargar la configuración.** Antes, una lista de fases inválida podía pasar hasta el momento de usar el carril. Ahora `bflow` falla al cargar con un error que nombra el carril y el motivo, por ejemplo `flow.lanes.<nombre>: ...`. Qué hacer: revisa cada carril de `flow.lanes` contra estas reglas:
  - Fases válidas, en este orden: `discovery`, `plan`, `spec`, `contract`, `implementing`, `paused`, `quality`, `documenting`, `walkthrough`, `in_review`, `done`. Sin repetir.
  - Obligatorias: `implementing`, `quality`, `walkthrough`, `in_review` y `done`.
  - `contract` requiere `spec`. `plan` y `spec` son excluyentes, y `plan` no admite `contract`.
  - El nombre cumple `^[a-z][a-z0-9-]*$`.
- **`agents.planner` en `bflow.yaml`** deja de ser opcional cuando un carril tiene `plan`: el agente `bflow-planner` se genera siempre que algún carril tenga esa fase. Por defecto el carril `plan` existe, así que el agente se genera en todos los repos. Qué hacer: corre `bflow render` (o `bflow install`) para que aparezca el agente nuevo.

## Cambios

- **Carril por defecto nuevo `plan`.** Fases: `plan`, `implementing`, `quality`, `documenting`, `walkthrough`, `in_review`, `done`. Sin spec: el plan lo aprueba la persona y se guarda en `specs/<ID>-<slug>/plan.md`. Uso: `bflow start <ID> --lane plan` o `bflow new --lane plan --title "..."`.
- **Carriles propios.** `flow.lanes` acepta carriles nuevos o redefine `full`, `light`, `plan` y `hotfix`. `bflow start <ID> --lane <carril>` y `bflow new --lane <carril>` aceptan cualquiera de ellos. Las reglas propias de `hotfix` (rama `hotfix/`, `--fixes`, `--no-repro`) siguen atadas al nombre `hotfix`; un carril propio usa rama `feature/`.
- **Fase `plan` nueva** (entre `discovery` y `spec`). En `bflow status --json`, `phase` puede valer `plan` y el gate puede ser `plan`. Opciones del gate: `approve` (con `--stdin`) y `Volver a plan` en los gates de walkthrough, rondas de calidad y decisiones, cuando el carril tiene `plan`.
- **Aprobar el plan.** `bflow approve <ID> --gate plan --stdin` lee el plan completo por stdin. Errores:
  - Plan vacío: código `plan_empty`; la tarea no cambia.
  - Más de 64 KiB: código `discovery_too_long`.
  - Gate distinto de `discovery` o `plan` con `--stdin`: código `bad_attachment`.
  - Rechazar el gate `plan` con una nota deja la tarea en `plan` con el gate abierto.
- **`bflow show <ID> plan`** muestra el plan aprobado.
- **Carril desconocido.** `unknown_lane` lista los carriles configurados, en orden: los de por defecto y después los propios.
- **Mensajes de uso.** `bflow start` y `bflow new` sin `--lane` (o sin título) listan los carriles configurados entre paréntesis. El texto de ayuda dice `--lane <carril>` en lugar de `full|light|hotfix`.
- **`bflow doctor`** muestra una línea por carril con sus fases y marca `propio` o `redefinido`.
- **Tracker.** La fase `plan` usa el estado `Plan` si el proyecto lo tiene; si no, `Spec pendiente` o `Spec`. Crear el estado `Plan` en el tracker es opcional.
- **Carriles sin spec** incluyen `plan.md` en la rama: el reviewer y el walkthrough lo rastrean como la spec.

## Qué no cambia

- `full`, `light` y `hotfix` se comportan igual sin configurar nada.
- Las reglas de seguridad siguen: `quality` es obligatoria (check verde antes del PR) y un carril con `contract` congela las pruebas.
