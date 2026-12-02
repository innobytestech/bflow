# Changelog para consumidores: GH-212

Cambios que ven quien consume la salida de bflow (`--json`, texto de los comandos, `args` de los agentes y el panel). Lo que rompe compatibilidad va primero.

## Rompe compatibilidad

### 1. `bflow status` sin ID con 2 o más tareas en curso: `next` es una pregunta

Con 2 o más tareas en curso y ninguna en la rama actual, `status` sin ID ya no devuelve el paso de una sola tarea: `next.action` es `ask`, con la tabla de sesiones y hasta 4 opciones.

Respuesta (`status --json`, recortada):

```json
{
  "ok": true,
  "code": "status_list",
  "data": {
    "tasks": [
      {"id": "GH-101", "turn": "human", "waiting": "approve de la spec", "waiting_since": "2026-12-01T10:12:00-06:00", "worktree": "repo-gh-101"},
      {"id": "GH-98", "turn": "agent", "waiting": "implementer", "waiting_since": "2026-12-01T09:40:00-06:00"}
    ]
  },
  "next": {
    "action": "ask",
    "skill": "sessions",
    "question": "¿Con qué tarea sigues?",
    "display": "(tabla de sesiones, sin color)",
    "options": [
      {"id": "GH-101", "label": "GH-101 · approve de la spec", "command": "bflow status GH-101"},
      {"id": "GH-98", "label": "GH-98 · implementer", "command": "bflow status GH-98"}
    ]
  }
}
```

Qué hacer: si tu cliente espera `next.action` de un paso concreto sin ID, pasa siempre el ID (`bflow status <ID>`) o maneja `action: "ask"` con `skill: "sessions"`. Con una sola tarea, o con la tarea de la rama actual, nada cambia.

### 2. Texto con 2 o más tareas lleva prefijo `[ID]`

Con 2 o más tareas en curso, cada línea de texto de bflow y del leader empieza con `[<ID>] ` (por ejemplo `[GH-101] ...`). Las respuestas de rechazo (código 2) todavía no lo llevan. El color es solo para terminales. `--json` nunca lleva prefijo ni color.

Qué hacer: si parseas el texto por posición, busca la línea por contenido o usa `--json`. Con una sola tarea no hay cambio.

### 3. El worktree y su carpeta se borran al cerrar la tarea

`drop <ID>`, el merge y el cierre del PR fuera de bflow quitan el worktree y también la carpeta física. Antes la carpeta podía quedar. Si el worktree tiene cambios sin commitear (sin contar lo ignorado), no se borra y bflow avisa con la ruta y hasta 5 archivos.

Qué hacer: no guardes rutas de worktrees de tareas cerradas. Si necesitas algo de ese worktree, haz commit antes de cerrar.

## Compatible hacia atrás

### 4. `args` de los agentes traen `task_dir`

Cada agente de una tarea recibe `task_dir` con la ruta absoluta de `<árbol principal>/.bflow/tasks/<ID>`, con o sin worktree. Los artefactos (`contract.md`, `walkthrough.md`, `reports/*.md`) van ahí.

Qué hacer: nada, salvo que tu cliente valide las claves de `args`; `task_dir` es nueva.

### 5. `status --json` agrega campos por tarea en `data.tasks`

Cada elemento de `data.tasks` trae `turn` (`human` o `agent`), `waiting`, `waiting_since` (fecha y hora con zona) y `worktree` (nombre de la carpeta). Los campos vacíos se omiten. `next.task` trae el ID cuando hay 2 o más tareas en curso.

Qué hacer: ignora los campos que no uses.

### 6. Comportamientos nuevos que pueden fallar

- Guard, regla `bflow_in_worktree`: editar o escribir una ruta bajo `.bflow/tasks/` desde un worktree se niega con un mensaje que nombra la ruta equivalente en el `.bflow/` principal. Es un rechazo de la herramienta de edición, no un código de bflow. Las escrituras por comandos de shell (Bash) no pasan por esta regla; `bflow report` las mueve al principal después.
- `bflow report` rescata artefactos del worktree antes de validar. Si el report se rechaza (código 2), los archivos ya movidos quedan en el principal y el rechazo trae los avisos con sus rutas (`warnings` en el envelope).

### 7. Panel sin emojis

`bflow panel` marca los estados con palabras en color: `cerrada`, `ESPERA`, `SLA`, `VENCIDA`, `aviso:`. Si buscabas emojis en la salida, cambia el texto.

### 8. Configuración

No hay claves nuevas. `vcs.worktrees` sigue igual; solo cambia qué se borra al cerrar (punto 3).
