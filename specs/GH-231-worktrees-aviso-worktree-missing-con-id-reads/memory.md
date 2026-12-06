## Mapa del repo
- `internal/cli/hookcmds.go`: `restoreFrozenPost` recrea el worktree ausente o bloquea la tarea; `runGuardPost` decide el código de salida (`worktree_missing`, `worktree_recreated`, `frozen_test`).
- `internal/engine/worktree.go`: `RecreateWorktree` usa `RestoreWorktree` si el adaptador lo implementa; si no, cae a `EnsureWorktree`.
- `internal/adapters/vcs/git/git.go`: `RestoreWorktree` nunca crea ramas; `EnsureWorktree` y `RestoreWorktree` hacen `worktree prune` y un fetch acotado a 20 s.
- `internal/vcs/vcs.go`: interfaz opcional `WorktreeRestorer`.
- `cmd/bflow/e2e_worktree_followup_test.go`: e2e del hook real para worktree borrado, bloqueo y reads en ambos árboles.

## Convenciones

## Trampas
- Si `Block` falla tras no recrear el worktree, el aviso se repite en cada Bash: no hay prueba de ese camino.
- Si `RecreateWorktree` falla, `EnsureWorktree` puede dejar creada la carpeta padre del worktree (`MkdirAll` antes de saber si la rama existe).
- `EnsureWorktree` y `RestoreWorktree` corren `worktree prune` antes de buscar la rama: un worktree borrado a mano no hace parecer ocupada una rama que sí está libre.

## Decisiones
- Un worktree registrado y borrado se recrea desde su rama; si no se puede, la tarea pasa a `blocked` y el aviso sale una vez.
- Una recreación exitosa sin pruebas congeladas que restaurar sale con `worktree_recreated` (exit 2) una vez, para que el agente revise su trabajo.
- Los Read del checkout principal con worktree activo se registran con prefijo `main:` en `reads-all.jsonl`.
