# Changelog para consumidores: GH-240

## Cambios que rompen compatibilidad

- **Ninguno en la forma de la salida JSON ni en comandos.** Hay dos cambios de comportamiento que pueden hacer rechazar un reporte que antes pasaba (ver abajo).

## Cambios

### El reviewer no aprueba con código de lógica sin abrir

- Antes: `bflow report <id> --agent reviewer --verdict APPROVED` solo rechazaba si quedaba sin abrir una viñeta 🔴, o cualquier archivo si el repo tenía `flow.review_coverage: all`.
- Ahora: también rechaza si queda sin abrir un archivo de código del diff que no sea prueba, doc, generado ni binario, aunque el repo no pida `review_coverage: all`.
- Error: código `review_incomplete`, motivo que lista los archivos. Sale con código 2.
- Qué hacer: abrir los archivos listados (`Read` o `git diff <base>...HEAD -- <ruta>`) y volver a reportar `APPROVED`.
- Las pruebas y docs sin abrir no bloquean; siguen en la cobertura del walkthrough.

### El review-map rechaza patrones en `## Docs`

- Antes: una ruta con `*`, `|`, `?` o `[` en `## Docs` pasaba al reviewer y después rechazaba el DONE del documenter.
- Ahora: el reporte del reviewer con `APPROVED` rechaza esas rutas con `review_incomplete`, nombrando cada patrón.
- Qué hacer: listar cada archivo con su ruta literal en backticks, una por viñeta. Las rutas literales no cambian de comportamiento.

### `bflow doctor` ya no relanza el binario de pruebas

- Antes: en un binario de `go test` (`*.test`, `*.test.exe`) el doctor medía el arranque relanzándolo, y dejaba procesos vivos.
- Ahora: ese chequeo se omite en binarios de pruebas. Con `BFLOW_AS_CLI=1` se mide como antes.
- La salida de `bflow doctor` para el binario normal no cambia.
