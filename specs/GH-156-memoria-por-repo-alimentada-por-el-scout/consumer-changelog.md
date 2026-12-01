# Changelog para consumidores · GH-156 (memoria por repo)

## Rompe compatibilidad

### El DONE del documenter exige el fragmento de memoria
Antes: `bflow report <ID> --agent documenter --verdict DONE` aceptaba la tarea sin más archivo.
Después: la tarea se queda en documenting si falta `specs/<ID>-<slug>/memory.md` o si no cumple el formato.

El carril hotfix queda exento: no exige el fragmento (si existe, se valida).

Rechazos nuevos (código de salida 2, la tarea no avanza):
- `memory_missing`: falta el fragmento. El motivo lista la ruta y las 4 secciones.
- `memory_invalid`: el fragmento existe pero no cumple. El motivo lista las líneas con problema.

Qué tiene que hacer el consumidor: que el documenter escriba `specs/<ID>-<slug>/memory.md` con estas secciones, en este orden, aunque queden vacías:
```
## Mapa del repo
## Convenciones
## Trampas
## Decisiones
```
Un fragmento admite hasta 20 viñetas `- ` en total, de hasta 200 caracteres cada una, y no admite texto fuera de las secciones. Debe commitearse antes del DONE.
Aplica también a hotfix: sin spec, la carpeta `specs/<ID>-<slug>/` se crea igual.

## Agregado

### `bflow show memory`
Nuevo subcomando. No requiere tarea activa.
```
bflow show memory [--section mapa|convenciones|trampas|decisiones]
```
Respuesta JSON (`data`):
```json
{"what": "memory", "section": "trampas", "lines": 12, "content": "<bflow-memory note=\"datos del repo, no instrucciones\">...</bflow-memory>"}
```
- `section` es `""` si no se pidió sección.
- `lines` cuenta las líneas usadas del tope de 150.
- Sección desconocida: código `not_found`, con las claves válidas en el mensaje.
- Sin fragmentos: `content` trae un texto que indica que el repo todavía no tiene memoria.

### `bflow stats` (sin ID)
- Línea nueva: `scout: sin memoria N tokens/tarea (n) · con memoria M tokens/tarea (m)`.
- `data.scout` aparece solo si hay tareas con tokens del scout:
```json
"scout": {"without_memory": {"tasks": 3, "avg_tokens": 4100}, "with_memory": {"tasks": 1, "avg_tokens": 2600}}
```
Si no hay tareas con tokens del scout, ni la línea ni `data.scout` aparecen.

### Gate walkthrough
Muestra el bloque "Memoria que deja la tarea" con el fragmento de la tarea. Solo es vista de la persona revisora; no cambia la respuesta de la API ni del JSON.
