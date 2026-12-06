# Changelog para consumidores · GH-216 (memoria: descartar rutas que ya no existen)

## Agregado

### `bflow show memory` descarta viñetas con rutas inexistentes
Antes: la memoria incluía toda viñeta de los `specs/*/memory.md`, aunque citara un archivo que ya no existe.
Después: una viñeta cuyas rutas citadas no existen todas (archivo regular bajo la raíz del repo) no sale dentro de `<bflow-memory>`. Se lista después del envoltorio:
```
Descartadas por rutas que ya no existen:
- GH-156: internal/vieja/x.go
```
Una viñeta que cita varias rutas y solo algunas faltan se conserva, con el marcador ` [no existe: a.go, b.go]` antes de su ID.

Forma de la respuesta: no cambia. `data.content` puede traer el listado al final; `data.lines` no cuenta las descartadas ni el listado, y sigue midiendo solo lo que sale dentro del envoltorio. Con `--section`, el listado solo muestra las descartadas de esa sección.

Qué tiene que hacer el consumidor: nada si solo muestra `content`. Si parsea `content` esperando solo viñetas, ignora las líneas después de `</bflow-memory>`. Para que una ruta vuelva a contar, hay que restaurar el archivo o actualizar la viñeta en su `memory.md`.
