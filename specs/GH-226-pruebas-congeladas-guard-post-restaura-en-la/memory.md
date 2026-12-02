# Memoria GH-226

## Mapa del repo
- `internal/cli/hookcmds.go`: `restoreFrozenPost` arma el engine y llama `UseTask(id)` antes de `RestoreFrozen`.
- `internal/engine/freeze.go`: `RestoreFrozen` y `testHash` leen y escriben en `e.Cfg.Root`.
- `internal/engine/worktree.go`: `useWorktree` reapunta `Cfg.Root` al worktree; `here()` es el árbol de origen.
- `cmd/bflow/e2e_frozen_worktree_test.go`: e2e de `guard --post` desde main y desde el worktree.

## Convenciones
- Un hook que toca archivos de la tarea llama `UseTask(id)` antes de operar sobre `Cfg.Root`.

## Trampas
- Varios hooks en `internal/cli/hookcmds.go` siguen con `c.Build(cfg.Root)` sin `UseTask` (según scout, líneas 69, 142, 148, 272, 330 y 460); revisar cuáles tocan archivos de la tarea. (GH-226)
- `FrozenChanged` y `testHash` usan `Cfg.Root`; tras `UseTask` hay que compararlas con el worktree, no con el checkout principal. (GH-226)
- Si el worktree registrado no existe, `useWorktree` deja `Cfg.Root` en el checkout principal (`internal/engine/worktree.go:72`). (GH-226)

## Decisiones
- `guard --post` restaura en el worktree de la tarea; sin worktree o con worktree inexistente, se mantiene el comportamiento anterior. (GH-226)
