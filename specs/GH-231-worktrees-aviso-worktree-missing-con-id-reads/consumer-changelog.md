# Cambios para quien consume bflow: GH-231

## Rompe compatibilidad

No en la forma. Comandos, flags, configuración y la forma de la salida JSON quedan igual; el código `worktree_missing` sigue existiendo. Cambian el texto del motivo, cuándo aparece y el estado de la tarea. Si tu herramienta compara el motivo por texto exacto, hay que cambiarlo.

## Cambio de comportamiento

- **`bflow guard --post` recrea el worktree de la tarea si falta.** Con `vcs.worktrees: true` y la tarea con worktree registrado cuya carpeta ya no existe.
  - Antes: no se restauraba nada y se respondía `worktree_missing` (exit 2) en cada Bash mientras la fase congelara.
  - Ahora: bflow vuelve a sacar la rama de la tarea en su worktree registrado y restaura las pruebas congeladas ahí. El checkout principal no cambia. La respuesta es la normal, sin `worktree_missing`.
  - Si no puede recrearlo: no restaura nada, la tarea pasa a `blocked` y se responde `worktree_missing` (exit 2) una sola vez, porque una tarea bloqueada no congela.
- **Las lecturas del checkout principal quedan registradas en `reads-all.jsonl`.** Con worktree activo y una sesión en el checkout principal, un Read del archivo principal ya no se pierde.
  - Antes: solo se registraban las lecturas dentro del worktree; las del checkout principal se descartaban.
  - Ahora: las del worktree van con su ruta relativa (sin cambio). Las del checkout principal van con el prefijo `main:` (por ejemplo `main:internal/cli/hookcmds.go`).

## Nueva forma en un campo

`path` de `reads-all.jsonl` puede traer el prefijo `main:` además de la ruta relativa. Si tu herramienta lee ese campo, trata `main:` como el árbol principal y quita el prefijo para comparar con la ruta del repo.

## Nuevo texto de `worktree_missing`

Motivo en stderr y en el sobre `--json` (`"code": "worktree_missing"`), solo cuando no se pudo recrear el worktree:

`el worktree de la tarea <ID> (<ruta>) no existe y no pude recrearlo (<causa>); no restauro pruebas congeladas en el checkout principal. Corre bflow status <ID>.`

Si además no se pudo bloquear la tarea, el motivo añade `Tampoco pude bloquear la tarea: <causa>.`

## Qué tiene que hacer el consumidor

- Si comparas el motivo de `guard` por texto, usa el código `worktree_missing` en vez del texto.
- Si lees `reads-all.jsonl`, acepta el prefijo `main:` en `path`.
- Ante `worktree_missing`, corre `bflow status <ID>` y sigue su `next`. Si el motivo no dice que tampoco pudo bloquear la tarea, esta queda en `blocked`.
