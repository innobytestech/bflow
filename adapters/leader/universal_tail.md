
## Sin adaptador

Este protocolo sirve en cualquier herramienta. Lo único que cambia respecto a un adaptador:

- Al empezar, corre `bflow status --json` (o `bflow status <ID> --json`) y sigue su `next`.
- `spawn`: cada agente trae `prompt`, el comando que imprime su contrato y su oficio con el encargo de esta tarea.
  - Si tu herramienta lanza subagentes o tareas en paralelo, dale a cada uno como instrucciones la salida de su `prompt`, sus `args` y su `report`.
  - Si no, haz tú el rol: corre su `prompt`, síguelo hasta el final (incluido su `report`) y solo entonces vuelve a este protocolo con el `next` de ese `report`. Mientras haces un rol, no decides gates ni le preguntas nada al humano.
  - Si `args` trae `worktree`, el código de la tarea vive en esa carpeta: empieza cada comando con `cd <worktree> &&`. `task_dir` es donde los agentes escriben sus artefactos (el `.bflow/` del árbol principal).
- Las reglas de git (no commitear en ramas protegidas, no tocar pruebas congeladas, sin Co-Authored-By) las aplica `bflow install git` en los hooks de git, sea cual sea la herramienta.
