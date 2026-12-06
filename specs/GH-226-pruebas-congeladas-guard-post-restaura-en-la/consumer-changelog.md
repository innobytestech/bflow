# Cambios para quien consume bflow: GH-226

## Rompe compatibilidad

No. Comandos, flags, salida JSON y configuración quedan igual.

## Cambio de comportamiento

- **`bflow guard --post` restaura las pruebas congeladas en el worktree de la tarea.** Con `vcs.worktrees: true` ya no escribe ni hace stage en el checkout principal (`main`). Si una prueba congelada cambió, la restauración ocurre en el worktree donde vive la tarea.
  - Antes: la restauración caía en el checkout principal y las pruebas aparecían en stage ahí.
  - Ahora: solo se toca el worktree de la tarea.
  - Sin worktree (`vcs.worktrees: false`), el comportamiento no cambia.

## Qué tiene que hacer el consumidor

Nada. Si tenías pruebas congeladas en stage en `main` por este motivo, quítalas con `git restore --staged <ruta>` antes de commitear.
