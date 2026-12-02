# Cambios para quien consume bflow: GH-231

## Rompe compatibilidad

No en la forma. Comandos, flags, configuración y la forma de la salida JSON quedan igual; el código `worktree_missing` sigue existiendo. Cambian el texto del motivo, cuándo aparece y el estado de la tarea. Si tu herramienta compara el motivo por texto exacto, hay que cambiarlo.

## Cambio de comportamiento

- **`bflow guard --post` recrea el worktree de la tarea si falta.** Con `vcs.worktrees: true` y la tarea con worktree registrado cuya carpeta ya no existe.
  - Antes: no se restauraba nada y se respondía `worktree_missing` (exit 2) en cada Bash mientras la fase congelara.
  - Ahora: bflow vuelve a sacar la rama de la tarea en su worktree registrado y restaura las pruebas congeladas ahí. El checkout principal no cambia.
  - Si la recreación funciona y no hubo pruebas congeladas que restaurar, el Bash sale con `worktree_recreated` (exit 2), una sola vez; las siguientes respuestas son normales. Si sí hubo pruebas restauradas, sale `frozen_test` (exit 2) con el aviso de recreación delante del motivo.
  - Si no puede recrearlo: no restaura nada, la tarea pasa a `blocked` y se responde `worktree_missing` (exit 2) una sola vez, porque una tarea bloqueada no congela.
- **Una rama perdida no se reinventa.** Si la rama de la tarea no existe ni en local ni en el remoto, bflow no la crea desde la base: cae en el camino de `worktree_missing` y deja la tarea `blocked`.
- **Las lecturas del checkout principal quedan registradas en `reads-all.jsonl`.** Con worktree activo y una sesión en el checkout principal, un Read del archivo principal ya no se pierde.
  - Antes: solo se registraban las lecturas dentro del worktree; las del checkout principal se descartaban.
  - Ahora: las del worktree van con su ruta relativa (sin cambio). Las del checkout principal van con el prefijo `main:` (por ejemplo `main:internal/cli/hookcmds.go`).

## Nuevo código: `worktree_recreated`

Exit 2 en `guard --post`, solo cuando el worktree se recreó con éxito y no hubo pruebas congeladas que restaurar. Sobre `--json`: `"code": "worktree_recreated"`.

Texto:

`el worktree de la tarea <ID> (<ruta>) no existía y se recreó; lo que no estaba en commit se perdió, revisa tu trabajo.`

Si la preparación del worktree trajo advertencias, se añaden al final del texto, separadas por `; `.

## Nueva forma en un campo

`path` de `reads-all.jsonl` puede traer el prefijo `main:` además de la ruta relativa. Si tu herramienta lee ese campo, trata `main:` como el árbol principal y quita el prefijo para comparar con la ruta del repo.

## Nuevo texto de `worktree_missing`

Motivo en stderr y en el sobre `--json` (`"code": "worktree_missing"`), solo cuando no se pudo recrear el worktree:

`el worktree de la tarea <ID> (<ruta>) no existe y no pude recrearlo (<causa>); no restauro pruebas congeladas en el checkout principal. Corre bflow status <ID>.`

Si además no se pudo bloquear la tarea, el motivo añade `Tampoco pude bloquear la tarea: <causa>.`

## Qué tiene que hacer el consumidor

- Si comparas el motivo de `guard` por texto, usa el código `worktree_missing` o `worktree_recreated` en vez del texto.
- Ante `worktree_recreated`, revisa lo que hiciste en el worktree: lo que no estaba en commit no se recupera. Después sigue con el trabajo normal.
- Si lees `reads-all.jsonl`, acepta el prefijo `main:` en `path`.
- Ante `worktree_missing`, corre `bflow status <ID>` y sigue su `next`. Si el motivo no dice que tampoco pudo bloquear la tarea, esta queda en `blocked`.
