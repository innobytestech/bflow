# GH-216 · Memoria: descartar al fusionar las entradas que citan rutas que ya no existen

## Brief

**Objetivo:** al armar la memoria (`bflow show memory`), descartar las viñetas cuyas rutas citadas ya no existen todas, listarlas aparte y marcar las que citan rutas en parte inexistentes.

**Entra**
- Extraer de cada viñeta las rutas de archivo que cita y comprobarlas contra la raíz del repo (`e.Cfg.Root`) con la regla de GH-177: cuenta solo el archivo regular; un directorio o algo que no existe no cuenta.
- Viñeta con rutas y ninguna existe: no sale en la memoria, no consume líneas del tope de 150 y se lista como descartada.
- Viñeta con varias rutas, algunas inexistentes: se conserva con un marcador.
- Viñeta sin rutas: se conserva igual que hoy.

**No entra**
- Validar números de línea, detectar convenciones obsoletas, reescribir o borrar los `memory.md` en disco, y cambiar el DONE del documenter.

**Decisiones nuevas**
- [N] La comprobación corre al armar la memoria, en cada `Engine.Memory`, porque los fragmentos se fusionan al leerlos y no hay un paso de fusión persistente. Descartado: comprobar en el DONE del documenter, porque la ruta puede borrarse después en otra tarea.
- [N] Una ruta es un token con al menos un `/` cuyo último segmento lleva extensión (`internal/memory/memory.go`). Se ignoran las rutas absolutas, las que tienen `..`, las URLs, los directorios (`internal/agents/craft/`) y las plantillas con `<...>`. Descartado: contar también nombres sueltos como `go.mod`, porque daría falsos positivos con versiones (`v0.1.0`) y abreviaturas.
- [N] El listado de descartadas va después del envoltorio `</bflow-memory>`, en una línea por viñeta con el ID y las rutas que faltan, pero sin el texto de la viñeta para no volver a mostrar la información falsa. No cuenta contra el tope ni en `lines`. Descartado: ponerlo dentro del envoltorio, porque se mezclaría con los datos que el agente toma como vigentes.
- [N] Marcador de las parciales: ` [no existe: a.go, b.go]` antes del ` (ID)`. Descartado: quitar de la viñeta las rutas que faltan, porque deja la prosa incoherente.
- [N] El listado respeta `--section`: solo muestra las descartadas de esa sección.
- [N] La lógica vive en `internal/memory` como función pura que recibe un callback `exists`; el engine le pasa la comprobación de archivo regular. Así el paquete sigue sin depender del engine.

**Riesgos**
- Una viñeta que nombre una ruta solo como ejemplo, sin que el archivo deba existir, se descartaría. Es aceptable porque el formato pide rutas reales.
- Si la memoria se lee desde un worktree, las rutas se resuelven contra ese checkout. Es lo correcto, porque el agente trabaja sobre él.

**Tamaño:** S. Son unas 120 líneas en `internal/memory/memory.go` y `internal/engine/memory.go`, más las pruebas.

## Discovery

<!-- Discovery completo; lo escribe bflow al cerrar el gate discovery. No lo edites. -->

## Requirements

<!-- Criterios EARS numerados R1..Rn, cada uno [D] (del discovery) o [N] (nuevo). -->

## Design

<!-- Estructuras, firmas, decisiones tomadas y descartadas, superficie de seguridad. -->

## Tasks

- [x] T1 · `internal/memory/memory.go`: agregar `func Paths(text string) []string`, que devuelve las rutas citadas sin repetir y en orden de aparición, con la regla de ruta del Brief. Agregar también `type Dropped struct{ ID, Key string; Missing []string }` y `func Prune(frags []Fragment, exists func(rel string) bool) ([]Fragment, []Dropped)`, que es pura y no modifica `frags`.
  - CUANDO una viñeta cita una o más rutas y `exists` es falso para todas, Prune DEBE quitarla del fragmento devuelto y agregar un `Dropped{ID, Key, Missing}`.
  - CUANDO cita varias rutas y solo algunas faltan, DEBE conservarla con el texto `<texto> [no existe: <r1>, <r2>]`, con las rutas en orden de aparición.
  - CUANDO no cita ninguna ruta, o todas existen, DEBE conservarla sin cambios.
  - Paths NO DEBE devolver rutas absolutas (`/x/y.go`, `C:/x.go`), rutas con un segmento `..`, partes de una URL (`https://host/a/b.go`), tokens que terminan en `/` ni rutas con plantilla (`specs/<ID>-<slug>/memory.md`).
  - Pruebas nuevas en `internal/memory/memory_test.go`: `TestPaths_Extracts`, `TestPaths_IgnoresNonPaths`, `TestPrune_DropsWhenAllMissing`, `TestPrune_MarksPartial` y `TestPrune_KeepsWithoutPaths`.
- [x] T2 · `internal/memory/memory.go`: agregar `func DroppedText(d []Dropped, section string) string`. Si no hay descartadas en la sección pedida devuelve `""`. Si las hay devuelve `Descartadas por rutas que ya no existen:` y luego una línea `- <ID>: <r1>, <r2>` por cada una, filtradas por `Key` cuando `section != ""`.
  - Prueba nueva: `TestDroppedText_FiltersSection`.
- [x] T3 · `internal/engine/memory.go`: en `Engine.Memory`, después de `Parse` y antes de `Assemble`, llamar a `memory.Prune` con un `exists` que sea archivo regular bajo `e.Cfg.Root`. Para eso, cambiar `fileExists` o agregar `regularFile(rel)` con `os.Stat` + `Mode().IsRegular()`, y rechazar `rel` vacía o con `..`. Si `DroppedText` no es vacío, añadirlo a `text` después del envoltorio, separado por una línea en blanco. `lines` sigue siendo lo que devuelve `Assemble`.
  - CUANDO el humano corre `bflow show memory` y una viñeta cita solo rutas inexistentes, la salida NO DEBE mostrarla dentro de `<bflow-memory>` y DEBE listarla en `Descartadas...`.
  - CUANDO la memoria queda vacía porque se descartó todo, DEBE mostrar `memory.Empty` y también el listado.
  - El evento `scout_memory` sigue midiendo solo `lines`, así que las descartadas no cuentan.
  - Pruebas nuevas en `internal/engine/memory_test.go`: `TestMemory_DropsMissingPaths`, `TestMemory_MarksPartialPaths`, `TestMemory_DirectoryIsNotAFile` y `TestMemory_DroppedRespectsSection`. Las pruebas `TestMemory_*` que ya existen deben seguir pasando sin cambios.
