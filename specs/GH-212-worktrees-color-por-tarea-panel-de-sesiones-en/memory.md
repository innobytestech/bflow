## Mapa del repo
- `internal/engine/worktree.go`: crear, rescatar artefactos (`rescueArtifacts`) y quitar worktrees (`dropWorktree`, `safeToRemove`).
- `internal/engine/sessions.go`: panel de sesiones (turno, espera, orden) y `SessionsTable` compartida.
- `internal/cli/taskcolor.go`: color y prefijo `[ID]` por tarea; `internal/output/output.go` trae el campo `Tag`.
- `internal/guard/guard.go`: regla `bflow_in_worktree` (solo Edit/Write).
- `docs/{es,en}/comandos.md` y `configuracion.md`: sección Worktrees.

## Convenciones
- Los artefactos de agente van a `task_dir` (ruta absoluta del `.bflow/` principal), nunca a `.bflow/` relativo del worktree.
- Texto de color con `NO_COLOR`, `TERM=dumb` o `--json` fuera: sin secuencias de color.

## Trampas
- Tras `UseTask`, `Cfg.Root` es el worktree: compara con `e.here()` o con el árbol principal, no con `Cfg.Root`.
- `strings.ReplaceAll(x, "", "/")` en `guard.go` (preexistente) usa cadena vacía; `sameDir` falla con separadores mezclados.
- El guard no ve escrituras por Bash en `<worktree>/.bflow/tasks/`; depende del rescate de `report`.

## Decisiones
- `SessionsTable` y `SessionsPaint` viven en engine: una sola tabla, sin color en engine y con color en cli.
- `OpenCount` se mide antes de `drop`: la salida de drop lleva `[ID]` si había 2+ tareas al empezar el comando.
