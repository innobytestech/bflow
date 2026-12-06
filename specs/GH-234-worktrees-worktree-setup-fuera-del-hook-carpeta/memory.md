## Mapa del repo
- `internal/engine/worktree.go`: `RecreateWorktree` (lo llama `guard --post`) prepara sin `worktree_setup` y avisa el comando.
- `internal/adapters/vcs/git/git.go`: `RestoreWorktree` valida que la rama exista antes de crear la carpeta padre.

## Convenciones
- Los comandos que corren desde un hook no deben ejecutar setups largos: avisan el comando para correrlo a mano.

## Trampas
- `git worktree add` con `MkdirAll` previo deja la carpeta padre si el `add` falla (ver `git.go`, GH-234 Seguimiento).
- Un aviso de `Block` fallido se repite en cada Bash (`internal/cli/hookcmds.go`).

## Decisiones
- `worktree_setup` no corre dentro del hook de `guard --post`: el tope de tiempo del cliente lo cortaría a mitad.
