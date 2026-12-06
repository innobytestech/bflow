# Cambios para quien consume bflow: GH-228

## Rompe compatibilidad

No. Comandos, flags, configuración y la forma de la salida JSON quedan igual. Solo cambia el código de una razón nueva de `guard --post`.

## Cambio de comportamiento

- **`bflow guard --post` no restaura pruebas congeladas si el worktree de la tarea falta.** Con `vcs.worktrees: true` y la tarea con worktree registrado cuya carpeta ya no existe, la restauración no escribe en el checkout principal.
  - Antes: la restauración caía en el checkout principal.
  - Ahora: no se restaura nada y se responde `worktree_missing` con exit 2 y el motivo en stderr.
  - Con el worktree presente, o sin worktree, el comportamiento no cambia.
- **Las lecturas hechas en el worktree de la tarea quedan registradas aunque la sesión esté en el checkout principal.** `bflow hook` con `recordReads` ahora normaliza las rutas contra el worktree de la tarea.
  - Antes: un Read de un archivo del worktree desde el checkout principal no se registraba.
  - Ahora: se registra con su ruta relativa al worktree.
  - Un Read con ruta relativa y cwd en el checkout principal, con worktree activo, ya no se registra.

## Nueva razón de rechazo

`worktree_missing` (exit 2). Motivo: `el worktree de la tarea (<ruta>) no existe; no restauro pruebas congeladas en el checkout principal. Recréalo o corre bflow status.`

Con `--json` el sobre trae `"code": "worktree_missing"`; sin `--json` solo sale el motivo en stderr.

## Qué tiene que hacer el consumidor

Si tu herramienta lee las razones de `guard`, agrega `worktree_missing` a la lista de razones conocidas. Para recuperar la restauración, recrea el worktree de la tarea (o corre `bflow status <ID>` y sigue el aviso) y vuelve a correr el paso.
