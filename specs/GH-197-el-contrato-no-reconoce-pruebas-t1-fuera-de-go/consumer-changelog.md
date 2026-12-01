# Changelog para consumidores · GH-197

Cambios de comportamiento y de salida que puede notar quien usa bflow con `guard.test_patterns` o lee `bflow doctor` o el motivo de rechazo del contrato.

## Cambios de comportamiento

### 1. Un patrón con `/` ahora coincide con la ruta completa (puede congelar archivos nuevos)

- Antes: un patrón con `/` (p. ej. `src/tests/modTest*.bas`) se comparaba contra el nombre del archivo y nunca coincidía.
- Ahora: se compara contra la ruta relativa completa, con `path.Match`. `*` no cruza carpetas. `dir/**` sigue significando cualquier cosa bajo `dir`.
- Efecto: archivos que antes no eran T1 ni se congelaban ahora sí. Revisa tus patrones con `/`.
- Qué hacer: si un patrón con `/` congela archivos que no quieres, cámbialo a un patrón sin `/` o ajusta la ruta.

### 2. El contrato ya no se rechaza cuando ningún archivo de la tarea es T1

- Antes: si ningún archivo de la tarea coincidía con `guard.test_patterns`, `CONTRACT_READY` se rechazaba con `contract_green`.
- Ahora: el reporte se acepta sin validar, la tarea abre la gate `contract` y no se congela nada. Una persona aprueba la gate y la tarea pasa a `implementing`.
- Qué hacer: si tu flujo esperaba el rechazo `contract_green` en ese caso, trátalo como una espera de aprobación en la gate `contract`.

### 3. Fuera de Go, una línea de fallo cuenta como T1 si nombra el archivo sin extensión

- Antes: solo contaban las rutas de los archivos T1 que no son Go.
- Ahora: también cuenta una línea de fallo que nombre la raíz del archivo (nombre sin extensión), seguida de `.`, `:` o un separador. Ejemplo: `--- FAIL: modTestOrderQuote.Test_X` cuenta para `src/tests/modTestOrderQuote.bas`.
- Qué hacer: nada, salvo que una raíz genérica (p. ej. `test`) pueda aparecer en líneas que no son fallos de prueba.

## Cambios en la salida

### 4. `bflow doctor` tiene un ítem nuevo `test-patterns`

- Estado `ok`: "N archivos coinciden con guard.test_patterns (<patrones>)".
- Estado `warn`: "ningún archivo coincide con guard.test_patterns (<patrones>): el contrato no podrá validar T1; configúralo en bflow.yaml".
- No aparece si git no puede listar los archivos versionados.
- Qué hacer: si tu script de `doctor` espera un conjunto fijo de ítems, acepta `test-patterns`.

### 5. El motivo de `contract_green` tiene una línea nueva

- El motivo agrega: `Los archivos T1 salen de guard.test_patterns (vigentes: <patrones>); ver docs/es/configuracion.md.`
- El resto del texto no cambia. Si parseas el motivo, busca la primera línea y no dependas del final del texto.

## Documentación

- `guard.test_patterns` está documentado en `docs/es/configuracion.md` y `docs/en/configuration.md`: formato, comparación por nombre frente a ruta, y que reemplaza los valores del stack (go, angular, node) en vez de sumarse a ellos.
