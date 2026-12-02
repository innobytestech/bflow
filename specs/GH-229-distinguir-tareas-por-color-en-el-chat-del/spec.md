# GH-229 · Distinguir tareas por color en el chat del agente, agnóstico al proveedor

## Brief

**Objetivo:** con 2 o más tareas en curso, el `next` de `--json` trae la etiqueta de chat de la tarea ya armada (`display_tag`, por ejemplo `**[GH-229]**`), y el leader (el mismo texto para Claude Code, OpenCode y la versión sin adaptador) la escribe al inicio de cada mensaje sobre ese paso.

**Entra**
- Campo nuevo `display_tag` en `next`, con la misma regla que `task`: solo con 2 o más tareas en curso.
- Una sola regla en `adapters/leader/bflow.md`, el cuerpo común de la skill de Claude Code, del comando de OpenCode y del protocolo sin adaptador (Codex, Antigravity). Ningún adapter arma la etiqueta ni distingue proveedor.
- Docs (es/en, sección Worktrees) y CHANGELOG, con el aviso de correr `bflow install`.

**No entra**
- Color en el chat (ver [N1]). El color por tarea (`taskColor`) sigue igual en la terminal.
- Etiquetar `display` línea por línea o los mensajes que el agente escribe fuera de un paso de `next`.
- Verificar Codex y Antigravity: reciben la misma etiqueta, pero no se prueban.

**Decisiones nuevas**
- [N1] El chat recibe solo texto: `**[ID]**` (negrita markdown), sin color. Ningún formato con color se ve igual en todos los chats: ANSI llega como caracteres de escape o el modelo lo descarta, `<span style="color">` se ve como etiqueta HTML cruda en los TUI, y `$\color{}$` (LaTeX) solo funciona donde hay KaTeX. Descartado: el color por proveedor, que el discovery prohíbe, y el HTML o LaTeX con color, que dejan basura en el TUI.
- [N2] La etiqueta se calcula en el engine (`withDisplay`, junto a `task`), no en el CLI. Así cada `next` la trae, venga de `status`, de `approve` o de `report`. Descartado: calcularla en el CLI, que solo ve algunos comandos (`tagTask`).
- [N3] `display_tag` va aparte y `display` no se toca. El leader la escribe una sola vez, antes de `display`. Descartado: prefijar `display` línea por línea, que llena el chat de etiquetas y no cubre los mensajes sin `display` (spawn, wait).
- [N4] Se conserva `task` (el ID a secas) por compatibilidad. La regla del leader pasa a usar `display_tag`.

**Riesgos**
- Un chat que no muestre markdown verá `**[GH-229]**` con los asteriscos: se lee igual, pero no es texto limpio.
- Las skills instaladas no cambian solas: hace falta `bflow install` (trampa GH-224).
- Que el agente escriba la etiqueta depende de que siga la skill. bflow solo puede darle la etiqueta lista.

**Tamaño:** S. Un campo, una función pura, dos líneas en el leader, pruebas y docs.

## Discovery

# Discovery GH-229

## Alcance
- La salida `--json` de `next` trae la etiqueta de la tarea lista para el chat (por ejemplo `display_tag`), para que el agente no tenga que armarla ni recordarla.
- Formato (corregido por el humano al cerrar el discovery: agnóstico al proveedor): un solo formato igual para todos. El JSON trae una sola etiqueta y ningún adapter tiene lógica propia de formato ni ramas por proveedor. El piso es la marca de texto `[ID]` (por ejemplo en negrita markdown `**[GH-229]**`). Sin emojis.
- Color solo si es neutral: se usa únicamente si existe un formato con color que se vea en todos los chats, o que en los que no lo soportan quede como `[ID]` legible y sin basura. Si no existe, solo va texto `[ID]` y el color queda para la terminal. Donde haya color, es el mismo color por ID que en la terminal (`taskColor`).
- Cuándo: la misma regla que en la terminal (`tagTask`): solo con 2 o más tareas en curso. Con una sola tarea no hay etiqueta.
- Proveedores que se verifican: Claude Code y OpenCode (skill/leader y plugin/command de cada adapter, para que usen la etiqueta igual). Codex y Antigravity reciben la misma etiqueta de texto en el JSON pero no se verifican.

## Datos clave
- Color y etiqueta hoy: internal/cli/taskcolor.go (taskColor, paintTask, tagLines), tagTask en flowcmds.go, emit en cli.go, modeFor en banner.go.
- Antecedente: specs/GH-212-worktrees-color-por-tarea-panel-de-sesiones-en/.
- Hay que ubicar dónde se arma el JSON de `next` para agregar el campo; se decide en la spec si se calcula en el engine o en el CLI.

## Errores y bordes
- Con NO_COLOR, TERM=dumb o un proveedor sin color, la etiqueta queda en texto plano y nunca se pierde.
- Una tarea que pasa de 2 a 1 en curso deja de etiquetarse (igual que TestDropTagsWhenTwoWereOpenBefore).
- El display que ya trae `[ID]` no debe quedar con la etiqueta duplicada.

## Restricciones
- Agnóstico al proveedor: nada de `if provider == ...` ni formatos distintos por adapter; se degrada a texto plano.
- Sin emojis (texto en color o marcas de texto).
- Actualizar docs/es/comandos.md y docs/en/commands.md (línea ~120) y el CHANGELOG.

## Cómo sé que terminó
Con 2 o más tareas en paralelo, cada mensaje del agente al humano se distingue por tarea en Claude Code y en OpenCode: `[ID]` en todos, con el mismo formato; color solo si es un formato neutral que no se rompe en ningún chat.

## Requirements

- **R1** [D] CUANDO hay 2 o más tareas en curso (`OpenCount() >= 2`) y bflow arma el `next` de una tarea, el sistema DEBE incluir `display_tag` con el valor `**[<ID>]**`, con el mismo ID que `task`.
- **R2** [D] CUANDO hay menos de 2 tareas en curso, el sistema NO DEBE incluir `display_tag` en el JSON (campo omitido, no vacío).
- **R3** [D] CUANDO una tarea se retira o se cierra y quedan menos de 2 en curso, el siguiente `next` NO DEBE traer `display_tag`.
- **R4** [D] El sistema DEBE dar el mismo valor de `display_tag` sin importar el proveedor, la terminal, `NO_COLOR` o `TERM`: solo texto, sin secuencias ANSI, sin HTML y sin emojis.
- **R5** [N] CUANDO `next` trae `display_tag`, `display` NO DEBE contener esa etiqueta ni el prefijo `[<ID>]`: la etiqueta aparece una sola vez en el mensaje.
- **R6** [D] El cuerpo común del leader (`adapters/leader/bflow.md`) DEBE indicar que, si `next` trae `display_tag`, cada mensaje al humano sobre ese paso empiece con `display_tag` tal cual, una sola vez y antes de `display`. Ningún archivo de `adapters/claude`, `adapters/opencode` ni `universal_*.md` DEBE agregar otra regla de formato de etiqueta.
- **R7** [D] La skill de Claude Code, el comando de OpenCode y el protocolo sin adaptador, ya renderizados, DEBEN contener la regla de R6 y NO DEBEN contener la regla vieja `[<task>]`.
- **R8** [N] El sistema DEBE conservar el campo `task` de `next` con su comportamiento actual.
- **R9** [D] La salida de texto en la terminal (`tagLines`, `taskColor`, `modeFor`) NO DEBE cambiar.
- **R10** [D] docs/es/comandos.md, docs/en/commands.md (sección Worktrees) y CHANGELOG.md (Sin publicar → Agregado) DEBEN documentar `display_tag`, que el chat lleva `**[ID]**` sin color y que hace falta `bflow install` para actualizar la skill.

## Design

### Estructuras

- `internal/output/output.go`, en `Next`, justo después de `Task`:
  ```go
  // DisplayTag es la etiqueta de la tarea lista para el chat ("**[ID]**")
  // cuando hay 2+ en curso: la sesión la escribe al inicio de cada mensaje.
  DisplayTag string `json:"display_tag,omitempty"`
  ```
- `internal/output/output.go`, función pura nueva:
  ```go
  // ChatTag es la etiqueta de una tarea en el chat: negrita markdown, sin color.
  func ChatTag(id string) string { return "**[" + id + "]**" }
  ```
  No pasa el ID a mayúsculas: recibe `rec.Flow.ID`, que ya está normalizado, igual que `task`.
- `internal/engine/display.go`, `withDisplay`: dentro del `if e.OpenCount() >= 2` existente, además de `n.Task = rec.Flow.ID`, poner `n.DisplayTag = output.ChatTag(rec.Flow.ID)`. Como `holdForAllow` devuelve un `Next` nuevo antes, el `return holdForAllow(...)` debe copiar `Task` y `DisplayTag` del `n` original (hoy pierde `Task`, y esa tarea en espera también es de una tarea concreta).
- `adapters/leader/bflow.md`: la última oración del párrafo de "código 2" (`Si el next trae task, empieza cada mensaje al humano sobre ese paso con [<task>].`) se reemplaza por:
  > Si el `next` trae `display_tag`, empieza cada mensaje al humano sobre ese paso con `display_tag` tal cual, una sola vez y antes de `display`; no lo repitas en cada línea ni le agregues color.

  Es una línea por otra: no cambia el conteo de líneas que vigila `adapters/claude/adapter_test.go` (tope de 55).

### Flujo

`status|approve|report|… --json` → engine arma `next` → `withDisplay` (engine.go:334 y commands.go:388) agrega `task` y `display_tag` si `OpenCount() >= 2` → el leader los lee. `display` sale de `e.Show` y nunca lleva la etiqueta (R5). `emit` sigue sin tocar el texto con `--json`.

### Decisiones

- Tomadas: [N1]..[N4] del Brief.
- Descartadas: color por proveedor (lo prohíbe el discovery), ANSI, HTML y LaTeX en el chat ([N1]), el campo en el CLI ([N2]), prefijar `display` ([N3]) y quitar `task` ([N4]).

### Seguridad

- No hay superficie nueva: `display_tag` sale del ID de la tarea, que ya viaja en `task`, en `args.id` y en las rutas. No hay datos sensibles ni entrada del usuario sin validar.
- Los IDs vienen del tracker y del store (`GH-229`, `BE-05`); no contienen `*` ni `]`, así que no rompen el markdown. No se escapan.

## Tasks

- [x] **T1 Contrato** (R1-R9). Campo `Next.DisplayTag` y firma `output.ChatTag(id string) string`. Pruebas (en rojo hasta T2/T3):
  - `internal/output/output_test.go`: `TestChatTag` (`ChatTag("GH-229") == "**[GH-229]**"`, sin `\x1b` ni `<`) y `TestNextDisplayTagOmitempty` (sin valor, el JSON no trae `display_tag`).
  - `internal/engine/sessions_test.go`: `TestNextDisplayTagWhenSeveralOpen` (con 1 tarea no hay `DisplayTag`; con 2, cada `Status` trae `ChatTag(id)` y `Task == id`; con `NO_COLOR=1` y `TERM=dumb` el valor es el mismo) y `TestNextDisplayTagDroppedWhenOneLeft` (tras `Drop` de una, el `next` de la otra no trae `DisplayTag`).
  - `internal/engine/sessions_test.go`: `TestDisplayHasNoTaskTag` (en una gate con `display` y 2 tareas, `Display` no contiene `DisplayTag` ni empieza con `[<ID>]`).
  - `adapters/leader/leader_test.go`: `TestSkillDisplayTagRule` (el cuerpo renderizado, `Universal()` incluido, contiene `display_tag` y "una sola vez", y no contiene `` `[<task>]` ``).
  - `adapters/claude/adapter_test.go` y `adapters/opencode/adapter_test.go`: `TestSkillUsesDisplayTag` y `TestCommandUsesDisplayTag` (la skill y el comando contienen la regla; ningún head de adapter menciona `display_tag`).
- [x] **T2 Engine y output** (R1-R5, R8, R9). `ChatTag`, `DisplayTag` y su asignación en `withDisplay`, incluido el camino de `holdForAllow`. `TestNextTaskWhenSeveralOpen` y `internal/cli/taskcolor*_test.go` siguen en verde sin cambios.
- [x] **T3 Leader** (R6, R7). Reemplazar la oración de `[<task>]` en `adapters/leader/bflow.md`; verificar el tope de líneas de `adapters/claude/adapter_test.go` y el de OpenCode.
- [x] **T4 Docs y changelog** (R10). Viñeta en Worktrees de docs/es/comandos.md y docs/en/commands.md: "En el chat, el `next` de `--json` trae `display_tag` (`**[ID]**`, sin color) y el leader empieza cada mensaje con ella". Entrada en CHANGELOG.md (Sin publicar → Agregado) con el aviso de `bflow install`.
