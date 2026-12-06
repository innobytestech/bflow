## Mapa del repo
- `internal/engine/worktree.go`: `MissingWorktree(id)` dice si la carpeta del worktree registrado falta; `useWorktree` no cambia.
- `internal/cli/hookcmds.go`: `restoreFrozenPost` devuelve la carpeta ausente y `runGuardPost` responde `worktree_missing`.

## Convenciones
- Hooks que solo leen o escriben el Store compartido no llaman `UseTask`; se deja un comentario de auditoría.

## Trampas
- `runGuardPost` avisa `worktree_missing` en cada Bash mientras la fase congele y el worktree falte; no es una sola vez.
- `recordReads` con worktree activo: un Read relativo con cwd en el principal ya no se registra. Revisar agentes que lo usen.

## Decisiones
- Con worktree ausente no se restaura en el checkout principal; no se recrea el worktree automáticamente.
