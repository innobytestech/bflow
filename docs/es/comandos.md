> 🌐 **Idioma / Language:** **Español** · [English](../en/commands.md)

# Comandos

`bflow help` lista todos. Cualquier comando acepta `--json` y responde con el mismo envelope (ver [`next`](conceptos.md#el-contrato-con-el-agente-next)). Códigos de salida: `0` bien, `1` error, `2` rechazo del flujo. Los corchetes son opcionales; si omites `ID`, se usa la tarea activa.

## Flujo

| Comando | Qué hace |
|---|---|
| `status [ID] [--brief]` | Estado y siguiente paso. |
| `new --lane <carril> --title "t" [--file idea.md] [--slug s]` | Crea una tarea y la arranca. |
| `start <ID> --lane <carril> [--slug s] [--fixes ID]` | Empieza una tarea en un carril; `--fixes` liga un hotfix a la feature que corrige. |
| `approve [ID] [--gate g] [--choice n] [--note t] [--file f \| --stdin]` | Aprueba el gate pendiente. Con `--gate budget`, "Sí" sigue la fase. `--stdin` (solo gates discovery y plan) recibe el texto completo por stdin, hasta 64 KiB: el discovery va a `## Discovery` de la spec y, con `--gate plan`, el plan a `specs/<ID>-<slug>/plan.md` (no puede ir vacío). `--file` sigue funcionando. |
| `reject [ID] --note "motivo" [--gate g] [--to fase]` | Rechaza el gate pendiente. Con `--gate budget`, "No" bloquea la tarea con la nota y no avanza la fase. En `quality` y `documenting`, sin gate pendiente, regresa la tarea a `implementing` (`--note` obligatorio). Con `--gate handoff` (tareas `(requiere: ...)`): `approve` las marca hechas, `reject` relanza al implementer y `reject --to quality` las descarta; `--note` obligatorio. |
| `report [ID] --agent a --verdict V [--note] [--file] [--option o]... [--stdin] [--no-repro "motivo"]` | Un agente reporta su veredicto. Si dejó `contract.md`, `walkthrough.md` o `reports/*.md` en su worktree, bflow los mueve al `.bflow/` principal antes de validar (gana el más nuevo y avisa las rutas) (`--stdin`: reporte del scout). `--no-repro`: solo `DONE` del implementer en hotfix; cierra sin prueba de reproducción y abre el gate humano `repro` (`approve --gate repro` acepta; `reject --gate repro --note` pide la prueba). |
| `block [ID] --reason "motivo"` | Bloquea la tarea. |
| `unblock [ID] [--note t] [--no-changelog]` | Desbloquea la tarea y vuelve a su fase. Con `--no-changelog` (exige `--note`) exime al documenter del changelog cuando el diff toca `flow.public_paths`; el motivo queda en la bitácora. Solo una persona. |
| `pause [ID]` | Pide parar antes de quality: al terminar implementing se abre la gate `pause` para que pruebes. Se puede repetir; en quality o después sale `pause_late`. Solo una persona. |
| `drop <ID> --note "motivo"` | Retira una tarea sin terminarla. |
| `freeze [ID] [--allow <archivo>]... [--choice n]` | Vuelve a congelar las pruebas del contrato tal como están; con `--allow` (repetible) deja cambiar esas pruebas una vez y, si hay una gate `decision` pendiente, aprueba la opción que las listaba (`--choice n` la fija) y relanza al implementer. Solo una persona. |
| `show [ID] task\|brief\|spec\|contract\|review-map\|questions\|decisions\|discovery\|plan\|check\|scout [--section s]` | Muestra un artefacto. |
| `show memory [--section mapa\|convenciones\|trampas\|decisiones]` | Muestra la memoria del repo, armada de `specs/*/memory.md` (150 líneas como máximo). Descarta las viñetas cuyas rutas ya no existen y las lista aparte; marca las que citan rutas en parte inexistentes. Funciona sin tarea activa. |
| `task add "título" [--description t]` | Crea una tarea (trackers que lo permiten, como local). |
| `task list` | Lista las tareas abiertas del tracker. |
| `sync [ID]` | Reintenta los cambios pendientes con el tracker. |
| `import --from harness [--dir ruta] [--state-only] [--dry-run]` | Importa el harness anterior una vez. |

## Agentes

| Comando | Qué hace |
|---|---|
| `render [--check]` | Genera los agentes de bflow para la herramienta del repo; con `--check` falla si no coinciden con la configuración. |
| `install claude\|opencode [--skill-only]` | Instala la skill (o el comando) y los hooks de bflow para tu herramienta. |
| `install git` | Pone el guard en los hooks de git (`pre-commit`, `commit-msg`, `pre-push`): vale para cualquier herramienta y persona. Un hook que ya existía se encadena. |
| `prompt leader` | El protocolo de la sesión principal en texto, para una herramienta sin adaptador (Codex, Antigravity, Gemini, Cursor…). |
| `prompt <agente> [ID]` | El contrato y el oficio del agente; con ID, también su encargo (`args` y `report`). Falla con `not_expected` si bflow no espera a ese agente ahora. |

## Git y PR

| Comando | Qué hace |
|---|---|
| `pr [ID]` | Publica la rama y abre o actualiza el PR de una tarea en `in_review`. |
| `panel [--sla]` | Compromisos: cierra lo mergeado o terminado en el tracker, aunque esté en otra fase, sincroniza y avisa de gates vencidos. |

## Calidad

| Comando | Qué hace |
|---|---|
| `check [ID] [--quick pkg] [--tests] [--verify]` | Compuerta determinista. |
| `env check [--quiet]` | Verifica API, puertos y variables del entorno local. |
| `guard` | Hook PreToolUse: lee la acción por stdin y la bloquea (exit 2) si rompe una regla. |
| `eval reviewer [--craft ref] [--case c]... [--abort] [--from-fixes]` | Mide qué defectos conocidos atrapa el reviewer. Corre un caso a la vez con el agente `bflow-eval-reviewer` y escribe `.bflow/evals/<fecha>.json` con atrapados, no atrapados, posibles falsos positivos, tokens y tiempo. Sin flags, retoma la corrida abierta. |
| `eval reviewer report <caso> --verdict APPROVED\|REJECTED [--note t]` | Lo usa el agente del eval para reportar su caso; no se corre a mano. |

`eval reviewer`:

- `--craft <ref>`: lee el oficio del reviewer de ese ref git (vacío = el árbol). Sirve para comparar oficios: corre el eval con el de cada versión.
- `--case <nombre>`: corre solo ese caso (se puede repetir).
- `--abort`: cancela la corrida abierta y quita sus worktrees y carpeta. No escribe resultado.
- `--from-fixes`: crea un esqueleto `draft: true` en `.bflow/evals/reviewer/` por cada hotfix con `start --fixes`, con `base` y `head` ya llenos cuando se puede. Completa `defects` y quita `draft` a mano.

Los casos viven en `.bflow/evals/reviewer/<caso>/case.yaml`: `base` y `head` (commits), `defects` (`file`, `lines` como `N` o `N-M`, `what`) y `spec` opcional. Un caso mal formado rechaza la corrida con `case_invalid` y sin crear nada. El puntaje cuenta un defecto como atrapado si un hallazgo del mismo archivo cae a ±5 líneas. Las carpetas `.bflow/evals/` se versionan; el resto de `.bflow/` no.

## Métricas

| Comando | Qué hace |
|---|---|
| `stats [ID] [--calls] [--reads] [--team]` | Tiempo por fase (agente, humano, bloqueada), iteraciones y tokens. Sin ID, una línea por tarea; con `--team`, una por persona (la tuya y las que trajo `share pull`). Sin ID, también una línea `scout: sin memoria … · con memoria …` con el promedio de tokens del scout, si hay tareas medidas. |
| `share push [--dry-run]` | Publica tu `.bflow/` en `refs/bflow/<tú>` del remoto: solo la lista blanca y con secretos y correos tapados. `--dry-run` lista lo que saldría sin publicar. |
| `share pull` | Trae el estado del equipo a `.bflow/team/<persona>/` (de solo lectura; se reescribe en cada pull). |
| `statusline` | Una línea para la barra de estado (lee una caché: milisegundos). |
| `watch [--interval 2s] [--once] [--open] [--web]` | Panel en vivo de la tarea. |
| `ui [--port 7719] [--no-open]` | El panel en el navegador, con todos tus repos. |

`stats` con ID, además:

- `--calls`: tabla de llamadas al modelo por corrida (agente o sesión principal), con contexto nuevo y caché reutilizada en cada llamada. Sirve para ver dónde se repite contexto o si el prefijo varía entre corridas.
- `--reads`: qué archivos se leyeron y cuántas veces, cuántos agentes distintos los tocaron y qué porcentaje fueron relecturas. Sin `reads-all.jsonl`, avisa "sin registro de lecturas".

`share` usa refs de git, no ramas: no aparecen en la lista de ramas, no disparan CI y no se clonan por defecto. Ver [qué sale y qué no](configuracion.md#estado-compartido).

## Configuración

| Comando | Qué hace |
|---|---|
| `setup [--yes] [--no-git] [--agent a]` | Deja el repo listo o lo pone al día en un paso: `init` si falta, `.bflow/` en `.gitignore`, credenciales, estados del tracker, cada herramienta, hooks de git y `doctor`. Ver [instalación](instalacion.md#dejar-listo-un-repo). |
| `init [--yes] [--profile p] [--tracker local\|plane\|github] [--project P] [--lang en\|es]` | Crea `bflow.yaml` detectando stack, remoto, rama base y pasos de check (con github, `--project owner/N`). |
| `doctor` | Valida config, herramientas, conexiones, entorno y hooks. |
| `connect plane\|github [--token t] [--url u] [--workspace w] [--from-gh]` | Guarda una credencial en el llavero tras validarla. |
| `profile add <nombre> [--tracker --url --workspace --host --base --agent]` | Crea o completa un perfil global. |
| `profile list` | Lista los perfiles globales. |
| `profile use <nombre> [--share]` | Usa un perfil en este repo; con `--share` escribe en `bflow.yaml` un `shared_profile` con sus datos no secretos. |
| `profile import <archivo> [--name n] [--force]` | Importa un perfil desde un `bflow.yaml` (toma `shared_profile`) o un YAML con las claves del perfil (exige `--name`). Falla con `profile_exists` si ya existe con otros valores, salvo `--force`; no acepta URL. |
| `tracker setup [--dry-run]` | Crea en el tracker los estados que las fases necesitan. |
| `tracker states` | Estados del tracker y la fase con la que bflow los lee y escribe (solo lectura). |

## Hooks

Los instala `bflow install`; no se corren a mano.

| Comando | Qué hace |
|---|---|
| `hook session-start` | Entorno, compromisos y tarea activa en pocas líneas. |
| `hook git pre-commit\|commit-msg\|pre-push` | Lo llaman los hooks de git de `bflow install git`. |
| `hook tokens` | Hook Stop y SubagentStop: suma los tokens nuevos a la fase. En SubagentStop suma también las llamadas nuevas de la sesión principal (sin avisar ni podar marcas); el Stop avisa si la tarea espera a la persona. |
| `hook subagent-stop` | Si un agente de bflow terminó sin reportar, lo hace seguir (máximo 2 veces) y después bloquea la tarea. |

## Mantenimiento

| Comando | Qué hace |
|---|---|
| `update [--check] [--force]` | Actualiza bflow a la última versión publicada. |
| `uninstall --repo [--purge] [--yes] [--dry-run]` | Quita bflow del repo; `--purge` borra también `.bflow/`. Ver [desinstalar](instalacion.md#desinstalar). |
| `uninstall --machine [--yes] [--dry-run]` | Quita la skill, el comando de OpenCode, las credenciales del llavero y la config global. No borra el binario. |
| `version` | Versión de bflow. |
| `help` | Lista los comandos. |

## Worktrees

Con `vcs.worktrees: true` y varias tareas en curso:

- Cada línea de texto de bflow y del leader empieza con `[ID]` en un color fijo por tarea. Sin color con `NO_COLOR`, `TERM=dumb` o `--json`. Con una sola tarea no hay prefijo.
- `bflow status` sin ID y con 2 o más tareas (ninguna en la rama actual) muestra una tabla: tarea, carril, fase, turno (`TÚ` o `AGENTE`), espera, desde y worktree. `--json` trae `turn`, `waiting`, `waiting_since` y `worktree` en cada `View`, y `next` pide elegir con qué tarea seguir.
- `drop <ID>`, el merge y el cierre del PR fuera de bflow quitan el worktree y su carpeta. Si tiene cambios sin commitear, no lo tocan y avisan con la ruta. Ver [configuración](configuracion.md#worktrees).
- En el chat, el `next` de `--json` trae `display_tag` (`**[ID]**`, sin color) y el leader empieza cada mensaje con ella.
