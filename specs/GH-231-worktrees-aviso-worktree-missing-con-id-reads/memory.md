## Mapa del repo
- `internal/cli/hookcmds.go`: `restoreFrozenPost` recrea el worktree ausente o bloquea la tarea; `recordReads` y `runGuardPost` también.
- `internal/engine/worktree.go`: `RecreateWorktree` reusa `EnsureWorktree` con la rama y la carpeta registradas.
- `internal/adapters/vcs/git/git.go`: `EnsureWorktree` corre `git worktree prune` antes de buscar el worktree de la rama.
- `cmd/bflow/e2e_worktree_followup_test.go`: e2e del hook real para worktree borrado y reads en ambos árboles.

## Convenciones

## Trampas
- `EnsureWorktree` corre `git fetch` sin timeout; desde un hook un remoto lento cuelga el guard (context.Background()).
- Si `Block` falla tras no recrear el worktree, el aviso se repite en cada Bash: no hay prueba de ese camino.
- `prepareWorktree` descarta sus advertencias al recrear el worktree; un worktree recreado no avisa que pudo perder cambios sin commit.
- Si `RecreateWorktree` falla, `EnsureWorktree` puede dejar creada la carpeta padre del worktree.

## Decisiones
- Un worktree registrado y borrado se recrea desde su rama; si no se puede, la tarea pasa a `blocked` y el aviso sale una vez.
- Los Read del checkout principal con worktree activo se registran con prefijo `main:` en `reads-all.jsonl`.
