> 🌐 **Idioma / Language:** **Español** · [English](../en/configuration.md)

# Configuración

## `bflow.yaml` y sus capas

Hay tres capas; la última gana:

1. **Global** (`~/.config/bflow/config.yaml`, en Windows `%AppData%\bflow\config.yaml`), con perfiles compartidos entre repos.
2. **Perfil**, el que cada repo referencia.
3. **Repo** (`bflow.yaml`), solo con lo propio de ese repo.

`bflow init` crea el `bflow.yaml`: detecta stack, remoto, rama base y propone los pasos de check. Pregunta solo lo que no pudo detectar; con `--yes` no pregunta nada. Sin `bflow.yaml`, bflow funciona con el tracker local y solo con git.

```bash
bflow init [--yes] [--profile p] [--tracker local|plane|github] [--project P]
bflow doctor       # valida config, herramientas, conexiones y hooks
```

### Perfiles

```bash
bflow profile add acme --tracker plane --url https://plane.example.com --host github --base dev
bflow profile list
bflow profile use acme       # en este repo
```

```yaml
# global
profiles:
  acme:
    tracker: { adapter: plane, url: https://plane.example.com, workspace: acme }
    vcs: { host: github, base_branch: dev }
    agent: claude
```

```yaml
# bflow.yaml del repo (lo genera bflow init)
profile: acme
stack: go
tracker: { project: API }        # identificador legible, nunca UUID
check:
  steps:
    - { name: vet,   run: "go vet ./..." }
    - { name: test,  run: "go test -count=1 {race} ./..." }
    - { name: lint,  run: "golangci-lint run --new-from-rev={base}", needs: golangci-lint }
    - { name: vulns, run: "govulncheck ./...", needs: govulncheck, optional: true }
```

#### Perfil compartido (`shared_profile`)

Para que quien se suma no cree el perfil a mano, `bflow.yaml` puede traer el bloque `shared_profile` con los datos no secretos del perfil. `bflow profile use <p> --share` lo escribe; `bflow profile import <archivo>` lo guarda como perfil global.

```yaml
profile: acme
shared_profile:
  tracker: { adapter: plane, url: https://plane.example.com, workspace: acme }
  vcs: { host: github, base_branch: dev, api_url: https://api.github.com }
  agent: [claude]
```

Solo admite `tracker.adapter`, `tracker.url`, `tracker.workspace`, `vcs.host`, `vcs.base_branch`, `vcs.api_url` y `agent`; cualquier otra clave o un secreto falla con `shared_profile.<clave>`. Si el perfil `acme` no existe en tu config global, bflow usa el bloque como ese perfil sin escribir nada en disco (`bflow setup` lo guarda); si existe, el bloque se ignora. El bloque no lleva `tracker.project`, que va en el `bflow.yaml` del repo.

### Validación

La validación junta todos los problemas en un solo mensaje, indica la línea de los campos desconocidos y rechaza cualquier clave que parezca un secreto.

## Check

`bflow check [ID]` corre los pasos de `check.steps`, resume los fallos en pocas líneas y liga el resultado a un commit; el detalle completo queda en un archivo (`bflow show <ID> check`).

- `--quick <paquete>`: solo los pasos rápidos sobre un paquete, para iterar. No registra resultado, así que no cuenta para reportar DONE.
- `check.test_step` (por defecto `test`): el paso cuyo fallo cuenta como reproducción de un hotfix. Cada `bflow check` con ID de tarea guarda su resultado también por commit en `.bflow/tasks/<ID>/checks/<sha>.json` (no con cambios sin commitear).
- `--verify`: no corre los pasos; comprueba que el último check pasó y corresponde al código actual (y que las pruebas congeladas no cambiaron).
- `--tests`: corre solo el paso `check.test_step`, para ver en rojo las T1 del contrato o la prueba de reproducción de un hotfix sin pagar el check completo. Solo se guarda si falla; un resultado parcial nunca vale para DONE ni para `--verify`.
- Antes de correr, `bflow check <ID>` hace una revisión previa de segundos: si hay comentarios que narran la tarea o pruebas congeladas cambiadas (lo que el DONE rechazaría de todos modos), no corre y sale con `preflight`.
- `check.step_timeout` (por defecto `30m`) corta un paso colgado; `timeout` en un paso lo cambia solo para ese paso, y `"0"` lo apaga. El paso cortado falla con exit 124.
- `{pkgs_db_affected}` y `{pkgs_nodb_affected}` (Go): como `{pkgs_db}`/`{pkgs_nodb}`, pero solo los paquetes que el diff de la rama (más lo no commiteado) toca y los que dependen de ellos, también por sus pruebas. Si el diff toca `go.mod`, `go.sum` o un archivo que no cae en ningún paquete, corren todos y el check lo avisa. `check.affected_ignore` lista rutas que no cuentan (además de `*.md`, `docs/`, `specs/`, `.claude/`, `.opencode/`, `.github/`), y `check.affected_all` rutas que obligan a correr todo (p. ej. migraciones que las pruebas con BD ven sin importarlas). Un paquete sin pruebas afectadas no corre: el paso sale `skip`.
- `exclusive: true` en un paso: lo que usa es uno para todos los worktrees (la BD de tests en un puerto fijo). Dos checks no lo corren a la vez; el segundo espera su turno y el check lo avisa.
- Un paso con `needs` depende de una herramienta: si falta y el paso es `optional: true`, se omite con aviso; si no es opcional, falla.
- Un paso de vulnerabilidades marca como preexistentes las que la tarea no tocó (ver la [guía](guia.md#cuando-algo-se-atora)).

## Carriles (`flow.lanes`)

Sin configurar nada existen cuatro carriles: `full`, `light`, `plan` y `hotfix`. `flow.lanes` suma carriles propios o redefine los de por defecto: cada uno es una lista de fases.

```yaml
flow:
  lanes:
    docs: [spec, implementing, quality, walkthrough, in_review, done]
```

`bflow start <ID> --lane docs` lo acepta y la tarea recorre esas fases hasta `done`. Un carril de por defecto solo cambia si lo nombras. `bflow doctor` lista cada carril con sus fases y lo marca `propio` o `redefinido`.

Reglas, que se revisan al cargar la configuración (el error nombra el carril y el motivo):

- Las fases válidas, en este orden: `discovery`, `plan`, `spec`, `contract`, `implementing`, `paused`, `quality`, `documenting`, `walkthrough`, `in_review`, `done`. Sin repetir ni cambiar el orden.
- Obligatorias: `implementing`, `quality`, `walkthrough`, `in_review` y `done`. Ningún carril se salta la revisión de calidad ni el cierre por merge.
- `contract` requiere `spec`. `plan` y `spec` son excluyentes, y `plan` no admite `contract`: las pruebas se escriben en `implementing`.
- El nombre cumple `^[a-z][a-z0-9-]*$`.

Las reglas de hotfix (rama `hotfix/`, `--fixes`, prueba de reproducción y `--no-repro`) siguen atadas al nombre `hotfix`; los carriles propios usan rama `feature/` y la prueba de reproducción no se exige.

**Fase `plan`.** Es un carril sin spec: la sesión arma un plan con la persona (modo plan de la herramienta o el agente `bflow-planner`, de solo lectura) y, al aprobarlo con `bflow approve <ID> --gate plan --stdin`, bflow lo guarda en `specs/<ID>-<slug>/plan.md`, versionado junto al código. El reviewer rastrea contra ese plan y `bflow show <ID> plan` lo muestra. El plan no puede ir vacío ni pasar de 64 KiB, y no debe llevar secretos.

## Pruebas del contrato (`guard.test_patterns`)

`guard.test_patterns` es la lista de globs que dice qué archivos son pruebas. De ahí salen las T1 del contrato del carril full (los archivos de la tarea que coinciden) y lo que se congela al aprobarlo.

- Un patrón sin `/` se compara con el nombre del archivo: `test_*.py` coincide con `pkg/test_a.py`.
- Un patrón con `/` se compara con la ruta relativa completa, y `*` no cruza carpetas: `src/tests/modTest*.bas` coincide con `src/tests/modTestA.bas` y no con `otro/modTestA.bas`.
- `dir/**` es cualquier cosa bajo una carpeta `dir`.
- Si lo defines, **reemplaza** los valores del stack (go, angular, node); no se suman.

```yaml
guard:
  test_patterns: ["modTest*.bas", "test_*.py", "*Tests.cs", "*.Tests.ps1"]
```

Fuera de Go, una línea de fallo cuenta como T1 si nombra la ruta del archivo o su nombre sin extensión (`--- FAIL: modTestOrderQuote.Test_X`), seguido de `.`, `:` o un separador. Si ningún archivo de la tarea coincide, CONTRACT_READY no se rechaza: se abre la gate `contract` y la aprueba una persona. `bflow doctor` avisa (`test-patterns`) cuando ningún archivo versionado coincide.

## Worktrees

Con `vcs.worktrees: true`, al aprobar la spec bflow saca la rama de la tarea en su propio worktree en vez de cambiar la rama del árbol actual. Así corren varias tareas a la vez, cada una en su carpeta.

```yaml
vcs:
  worktrees: true
  worktree_dir: ../{repo}-{id_lower}   # el default; acepta {repo}, {id}, {id_lower} y {slug}
  worktree_copy: [.env, certs]          # sin versionar que el worktree necesita; se copia si falta
  worktree_setup: npm ci                # corre dentro del worktree recién creado
check:
  steps:
    - { name: test, run: "go test {pkgs_db_affected}", exclusive: true }
```

- `.bflow/` es uno solo: vive en el árbol principal y todos los worktrees lo leen y escriben ahí. Un worktree nunca tiene `.bflow/` propio.
- La spec nace en el árbol principal; al crear el worktree, bflow la lleva ahí, la commitea en la rama y la quita del principal si no estaba versionada.
- Los comandos con un ID (o sin ID, si hay una sola tarea en curso) trabajan sobre el worktree de esa tarea desde cualquier árbol: git, el check y las pruebas congeladas van a su carpeta.
- Los agentes reciben `worktree` en sus argumentos: leen y editan con rutas absolutas bajo esa carpeta y empiezan cada comando con `cd <worktree> &&`.
- El guard protege las pruebas congeladas de cada tarea en su worktree y el `.bflow/` del árbol principal, aunque la acción venga de otro árbol.
- Al cerrar la tarea (merge, PR cerrado fuera de bflow o `drop`), bflow quita el worktree y su carpeta. Si tiene cambios sin commitear (sin contar lo ignorado), lo deja, avisa con la ruta y hasta 5 archivos, y no borra nada. Nunca borra el árbol principal ni el árbol desde el que corre bflow.
- Los agentes escriben sus artefactos en el `.bflow/` principal: `task_dir` en sus `args`. Si uno deja `contract.md`, `walkthrough.md` o `reports/*.md` en el worktree, `bflow report` los mueve al principal (gana el más nuevo) y avisa. El guard niega editar `.bflow/tasks/` desde un worktree (`bflow_in_worktree`).
- Lo sin commitear en el árbol principal no impide crear el worktree.
- Git no trae lo que no está versionado. `worktree_copy` (rutas relativas, con comodines) copia del árbol principal lo que falte sin pisar nada; `worktree_setup` corre una vez, al crear el worktree (15 min máximo). Si falla, avisa y el worktree queda: córrelo a mano ahí.  Si el hook recrea un worktree que borraste a mano, `worktree_setup` no corre allí (el hook tiene tope de tiempo): avisa la carpeta y el comando para correrlo a mano. Sin configurarlos, bflow avisa si nota que faltan `.env*` o `node_modules`.
- La rama nueva no sigue a la base (`--no-track`), con o sin worktrees: un "sync" del editor ya no la empuja a `dev`.

## Conectar un tracker

Los tokens se validan antes de guardarse en el llavero del sistema (Credential Manager, Keychain o Secret Service) y nunca se escriben en YAML. En CI se usan variables de entorno: `BFLOW_PLANE_TOKEN`, `GH_TOKEN`.

```bash
bflow connect plane --url https://plane.example.com --workspace mi-workspace
bflow connect github --from-gh      # o --token
bflow tracker states                # cómo se traducen las fases a tus estados (solo lectura)
bflow tracker setup --dry-run       # qué estados faltarían crear
bflow tracker setup                 # crea los que falten
```

### Tracker local

Es el predeterminado: las tareas son archivos en el repo, sin cuenta ni token. `bflow task add "título"` crea `LOCAL-1`, y `bflow task list` lista las abiertas.

### Plane

`tracker.adapter: plane` con la URL y el workspace (del perfil o de `bflow.yaml`). Las fases se traducen a los estados del proyecto con nombres literales; `bflow tracker states` los muestra y `bflow tracker setup` crea los que falten. Las tareas nuevas nacen en el estado de la fase backlog; si el proyecto no lo tiene, `bflow tracker setup` lo crea.

### GitHub Issues y Projects

Las tareas pueden vivir en los issues del repo (`GH-42` es el issue #42), con o sin un Project v2. Exige `vcs.host: github`; de ahí salen el repo, la API (`vcs.api_url`) y el token de `bflow connect github`.

```yaml
vcs: { host: github }
tracker:
  adapter: github
  project: mi-org/7        # opcional; sin él, la fase es una etiqueta bflow:<fase>
  # prefix: GH             # prefijo de los IDs (GH por defecto)
  # start_field: Start date  # campo de fecha del project donde se sella el inicio
```

- **Sin project:** la fase es la etiqueta `bflow:<fase>`. `bflow tracker setup` crea las que falten. Un issue abierto sin etiqueta es backlog; uno cerrado, done. No hay fecha de inicio.
- **Con project:** la fase es una opción del campo de selección única Status, con los mismos nombres que Plane (`tracker.states` los cambia). `bflow tracker setup` agrega las opciones que falten si la API conserva los ids de las existentes; si no, no escribe nada y lista qué crear a mano (`crea a mano en el project mi-org/7, campo Status:`). Al empezar, el issue entra al project y se sella la fecha de inicio si existe el campo.
- Al llegar a done se cierra el issue (bflow nunca reabre uno cerrado) y el PR lleva `Closes #N`.
- **Token:** el mismo de `bflow connect github`. Para Projects de una organización hace falta un token fine-grained con el permiso de organización Projects; para Projects de un usuario, un token clásico con el scope `project`. `bflow doctor` lo revisa.
- `bflow init` ofrece `github` cuando el remoto es de GitHub y deja elegir el project (o ninguno): `bflow init --tracker github --project owner/N`.

## Agentes

`agent:` acepta una herramienta (`agent: claude`) o una lista (`agent: [claude, opencode]`); vacío equivale a `claude`. `bflow init --agent claude,opencode` acepta varias, y detecta `.opencode/`, `opencode.json` y `opencode.jsonc`.

```bash
bflow render           # escribe .claude/agents/bflow-<agente>.md; commitéalos
bflow render --check   # en CI: falla si no coinciden con la configuración
```

Cada agente tiene dos capas. El **contrato** con bflow (qué recibe, qué archivos escribe, qué veredictos puede reportar y cómo) sale del flujo y no se configura. El **oficio** (cómo hace su trabajo) trae un default y cada repo lo complementa:

```yaml
# bflow.yaml
agents:
  implementer:
    model: sonnet
    effort: medium
    read: [docs/architecture/]           # el agente los lee antes de empezar
    extra: docs/bflow/implementer.md     # instrucciones propias, se copian al agente
  documenter: { model: haiku, effort: low }
```

Con `read`, el agente no carga CLAUDE.md (`omit_claude_md: false` lo cambia): las reglas del repo le llegan por esas rutas. Un agente propio se agrega a una fase en `flow.agents` y define su oficio en `extra`; bflow le antepone el contrato. Los agentes generados llevan el prefijo `bflow-` para no chocar con los tuyos; `render` nunca pisa un archivo que no generó. Si el repo tiene `AGENTS.md` (lo leen Codex y OpenCode), `render` mantiene en él un bloque que dice cómo retomar una tarea con bflow. `bflow doctor` avisa si los agentes están desactualizados y si alguna skill instalada parece de proceso (ramas, PR, tracker, specs), porque puede chocar con el flujo; `doctor.ignore_skills` silencia las que no chocan. Más ejemplos de oficio en la [guía](guia.md#ajustar-a-los-agentes).

### Salida pública y changelog

`flow.public_paths` lista las rutas del repo que cambian lo que ve quien usa el producto (comandos, JSON, panel, config). Si el diff las toca y el changelog para consumidores no cambió, bflow rechaza el DONE del documenter con `changelog_required`. Sin la clave, el gate no actúa.

```yaml
# bflow.yaml
flow:
  public_paths: [cmd/, internal/cli/, internal/config/config.go, "!*_test.go"]
```

Una entrada que termina en `/` cubre la carpeta; las demás se comparan con `path.Match` (un patrón sin `/` también contra el nombre base); `!` al inicio excluye. Deben ser rutas del repo: sin `..`, absolutas ni `.bflow/`. Para eximir una tarea: `bflow unblock <ID> --no-changelog --note "motivo"`.

### Comentarios que narran la tarea

`report DONE` del implementer y del documenter, y `bflow check --verify`, miran las líneas de comentario que el diff contra la base agrega dentro de `check.code_paths` (sin los `.md`). Si alguna cita el ID de la tarea, `R<n>`, `T<n>`, `spec`, `según`, `decisión` o `walkthrough`, el DONE sale con código 2 y `narrative_comment`, y `--verify` con `not_verified`. Un comentario es una línea que empieza con `//`, `#`, `/*`, `*`, `-- ` o `<!--`, o que lleva un `//` final fuera de comillas (`"`, `'` y backticks de la misma línea). Las directivas pegadas al `#` (`#include`, `#define`, `#pragma`…) no cuentan. No hay parser por lenguaje.

- `flow.comment_patterns`: lista de expresiones regulares que reemplaza a los patrones fijos. El ID de la tarea se busca siempre.
- `flow.narrative_comments: false`: apaga la regla. Una lista vacía en `comment_patterns` no la apaga: vuelve a los patrones fijos.

```yaml
# bflow.yaml
flow:
  comment_patterns: ['\bR\d+\b', '\bT\d+\b', '(?i)\bwalkthrough\b']  # sin "spec", por los YAML de OpenAPI
  # narrative_comments: false                                                    # o apaga la regla
```

### Presupuesto de tokens y detección de ciclos

`flow.budget` fija un presupuesto de tokens nuevos por fase. Cuando una fase lo supera, `bflow watch` lo marca en ámbar y el siguiente comando (`next`, `report`, etc.) es una pregunta al gate `budget`: "¿Sigue?", "Sigue" continúa, "Bloquear" bloquea con una nota que el implementer verá. No corta el trabajo, solo pide confirmación.

```yaml
flow:
  budget:
    implementing: 200k          # 200,000 tokens nuevos
    quality: 1.5M               # 1,500,000 tokens nuevos
    # La cifra puede ser un entero (200000) o con sufijo k/K (×1e3) o m/M (×1e6).
```

Una fase sin presupuesto en `flow.budget` no genera pregunta. Hasta 1×, 2×, 3× el presupuesto no aparece el gate. Después de responder "No" en un múltiplo, el siguiente múltiplo sí pregunta de nuevo.

`flow.loop_repeats` detecta cuando un subagente repite la misma acción (Bash, Read, Edit, Write con la misma entrada). A la N-ésima repetición idéntica, el guard la rechaza y `bflow watch` muestra el ciclo detectado. Un Edit o Write permitido reinicia la cuenta de Bash y Read (para no frenar relanzamientos de pruebas tras un cambio). `0` apaga la detección; `2` frena a la segunda repetición.

```yaml
flow:
  loop_repeats: 2              # Frena a la segunda repetición idéntica (0 = apagado).
```

## Cualquier herramienta, sin adaptador

Claude Code y OpenCode tienen adaptador (skill, subagentes, hooks, tokens). Cualquier otra (Codex, Antigravity, Gemini, Cursor…) usa bflow sin adaptador, y en un mismo equipo cada quien usa la suya:

1. `bflow prompt leader` imprime el protocolo de la sesión principal. El bloque de bflow en `AGENTS.md` (lo mantiene `bflow render` si el archivo existe) se lo indica a la herramienta.
2. En cada `spawn`, cada agente trae `prompt` (p. ej. `bflow prompt implementer LOCAL-1`): su contrato, su oficio y su encargo. Si la herramienta lanza subagentes, ese texto es su instrucción; si no, la sesión hace el rol, corre su `report` y sigue.
3. `bflow install git` pone el guard en los hooks de git: no versionar `.bflow/` ni `.env`, no tocar pruebas congeladas, el tamaño máximo del diff, sin `Co-Authored-By`, y nada a ramas protegidas ni forzado. Aplica a cualquiera que commitee; `--no-verify` lo salta, como todo hook. Va a la carpeta que git corre (respeta `core.hooksPath`) y encadena el hook que hubiera. Con husky, `core.hooksPath` es `.husky/_` y husky la reescribe en cada `npm install`: bflow avisa, y lo estable es agregar `bflow hook git pre-commit` (y los otros dos) a los archivos de `.husky/`. Las pruebas congeladas son las de la tarea de la rama actual; en otra rama no aplican. Cuesta unos 0.35 s por commit en Windows.

Lo que no hay sin adaptador: el guard sobre cada edición (solo el de git), la cobertura de lecturas del reviewer y los tokens. Las métricas de tiempo, rechazos y rondas sí.

## Claude Code y OpenCode

### Claude Code

`bflow install claude` instala la skill y los hooks (ver [instalación](instalacion.md#instalar-en-tu-herramienta-de-agente)). La skill tiene unas 30 líneas: no contiene reglas del flujo, solo cómo interpretar `next`. Los hooks corren:

- `bflow hook session-start` al abrir la sesión.
- `bflow guard --reads` antes de cada edición, comando o `Read` (de los `Read` solo registra los del reviewer en quality, para medir cuánto del diff abrió).
- `bflow hook tokens` al terminar cada turno y cada subagente (cada uno cuenta solo su transcript).
- `bflow hook subagent-stop` cuando termina un agente de bflow: si no reportó, lo hace seguir hasta 2 veces con lo que le falta y después bloquea la tarea para que decida una persona.
- `bflow statusline`, la barra de estado:

```
API-12 · implementing · 1h42m · ronda 1 · 145.1k nuevos · 2.9M caché
```

Los archivos fuente están en [`adapters/claude/`](../../adapters/claude/).

### OpenCode

Con `opencode` en `agent:`, `bflow render` escribe `.opencode/agents/bflow-<agente>.md` (subagentes con permisos `edit` y `bash` según lo que hace cada agente) y `bflow render --check` cubre los dos conjuntos. También escribe `.opencode/plugins/bflow.js` (OpenCode 1.x) y `.opencode/plugins/bflow2/` (OpenCode 2.x, que además inyecta el estado de la tarea al primer prompt); se commitean y no se editan: el guard antes de bash, edit, write y patch, y los tokens por fase y agente. OpenCode no tiene nudge de subagente; el plugin inyecta `bflow hook session-start` al crear una sesión raíz (sin pedir respuesta), así que un `/clear` no pierde el hilo.

OpenCode pide el modelo como `proveedor/modelo`, así que los alias de los agentes (`opus`, `sonnet`, `haiku`) se traducen con `models.opencode`. Los defaults son `opus` en spec-author y reviewer, `sonnet` en implementer, security-auditor y ux-auditor, y `haiku` en scout y documenter; `agents.<nombre>.model` los cambia. Hay dos lugares, con efectos distintos:

- `bflow.yaml` (equipo): el modelo se escribe en el `model:` de los agentes versionados.

```yaml
models:
  opencode:
    opus: anthropic/claude-opus-4
    sonnet: anthropic/claude-sonnet-4
    haiku: anthropic/claude-haiku-4
```

- `models:` en el nivel superior de la config global (solo tú; este repo no la versiona, ahí mapeas `opus`, `sonnet` y `haiku` con `models: { opencode: { opus: <proveedor/modelo>, ... } }`): nunca entra a los archivos versionados. `bflow render` e `install opencode` lo llevan a `agent.bflow-<agente>.model` de tu `opencode.json` (`$XDG_CONFIG_HOME/opencode` o `~/.config/opencode`), conservando el resto de tu archivo. Si el repo define el alias, gana el repo y no se escribe override. Si solo existe `opencode.jsonc`, o el `opencode.json` no se puede leer, bflow no lo edita: `render` te da el bloque `{"agent": ...}` para pegar. `render --check` no lee ni escribe tu `opencode.json`.
- Los `models` de un perfil se ignoran (`render` y `doctor` lo avisan): ponlos en `bflow.yaml` o en el nivel superior de la global.

Cada `start` guarda en el log el modelo de cada agente. `bflow stats` (línea `modelos:`, y `data.models`) y `bflow doctor` (ítem `veredicto-modelos`) comparan las 3 tareas más recientes con la configuración vigente contra las 3 anteriores: rechazos por gate, rondas y hotfixes. Si algo sube, lo dicen en rojo (solo con color) y nombran el modelo anterior al que volver; para volver, cambia `bflow.yaml` (agents) y corre `bflow render`. bflow nunca lo revierte por su cuenta.

Un valor con `/` se usa tal cual. Un alias sin equivalente en ninguno de los dos deja al agente sin `model:` (usa el de tu OpenCode) y `render` y `bflow doctor` lo avisan; `doctor` también avisa si tu `opencode.json` no está al día (`bflow render`). Los archivos fuente están en [`adapters/opencode/`](../../adapters/opencode/).

## Estado compartido

`.bflow/` es local y nunca entra al repo. `bflow share push` publica una copia limpia en `refs/bflow/<tú>` del remoto (tu nombre de git o `BFLOW_USER` en minúsculas, nunca el correo), y `bflow share pull` trae la de los demás a `.bflow/team/`. Así `bflow stats --team` compara al equipo sin un servidor aparte.

Sale solo una lista blanca:

- `log.jsonl` (eventos del flujo) y `state.json` de cada tarea.
- `walkthrough`, `decisions`, `contract`, `discovery`, `consumer-changelog` y `scout` (.md) y los reportes de los agentes.
- `frozen-tests.json` (rutas y hashes, no el contenido de las pruebas).
- `check.json` y su historial, sin la salida de los pasos (`tail`, `fails`): quedan nombres, resultados y tiempos.
- `calls.jsonl` solo con conteos de tokens, modelo, agente y fecha.

Nunca sale: `check.md`, las copias de las pruebas congeladas, `reads.jsonl`, `cache/`, `evals/`, el tracker local ni `team/`.

Todo lo que sale pasa antes por la redacción: llaves privadas, claves de AWS, GitHub, Slack, Google, Stripe y Mercado Pago, `sk-…`, JWT, `Bearer`/`Basic`, la clave de una URL (`postgres://user:[REDACTED]@host`), variables cuyo nombre termina en `PASSWORD`, `SECRET`, `TOKEN`, `API_KEY`… y correos. En el `.bflow/` de un repo real con 70 tareas tapó un DSN con contraseña y un par de tokens citados en reportes.

```yaml
share:
  redact: ['\b[A-Z]{4}\d{6}[A-Z0-9]{3}\b']   # extra: RFC, CURP, ids de clientes
  exclude: ["tasks/*/discovery.md"]          # rutas de .bflow/ que no salen
```

Corre `bflow share push --dry-run` para ver qué saldría y cuánto se tapó antes de publicar por primera vez. Quien tenga acceso de lectura al remoto puede leer estas refs.

## Paneles y notificaciones

- `bflow watch` es un panel en vivo en otra terminal: quién trabaja y desde cuándo, o qué gate espera tu decisión; lo que sigue; tiempos por fase; tokens por agente; fricción, y los últimos eventos. `bflow watch --open` lo abre en otra pestaña o ventana si no hay uno abierto. Con `ui: { watch: true }`, `bflow start` lo abre solo; nunca en CI ni sin escritorio.
- `bflow ui` muestra el panel en el navegador, en una página local de solo lectura: tablero, línea del carril, métricas y todos tus repos agrupados por perfil. Con `ui: { web: true }`, la ventana también se abre al empezar una tarea; si ya hay una abierta, no abre otra.
- Cuando una tarea espera tu decisión (una gate, un bloqueo, `freeze --allow` o el presupuesto), bflow manda una notificación del sistema por cada tarea que espera, no solo por la activa, y la repite como recordatorio cada `ui.notify_remind` (30m por defecto; `0` lo apaga; `1h`, `45m`...). El aviso corre cuando termina el turno de la sesión principal, cuando Claude u OpenCode van a hacerte una pregunta (hook `bflow hook notify`) y cada 30 s mientras `bflow watch` está abierto. `ui: { notify: false }` apaga todo. No hay demonio: sin sesión abierta ni `bflow watch`, no hay recordatorio. Corre `bflow install` (o `bflow render`) para recibir los hooks nuevos.

Como `watch`, `web` y `notify` son preferencias personales, van en la config global, no en `bflow.yaml`. El primer `bflow init` en cada máquina pregunta qué abrir (panel y navegador, solo el panel o nada) y lo guarda ahí; no vuelve a preguntar, pero puedes cambiarlo editando `ui:`.

`ui.lang` elige el idioma de la interfaz y de los agentes: `en` o `es`. `bflow init` lo fija en `bflow.yaml` (inglés por defecto). Un repo con `bflow.yaml` pero sin `ui.lang` es anterior a i18n: se queda en español para no cambiar de idioma al actualizar, y `bflow doctor` sugiere fijarlo; `BFLOW_LANG=en|es` lo cambia en una corrida. También puedes ponerlo en `ui:` de la config global.
