# GH-197 · El contrato no reconoce pruebas T1 fuera de Go/JS: rechazo sin salida y guard.test_patterns sin documentar

## Brief

**Objetivo:** que un repo de cualquier lenguaje pueda pasar el contrato del carril full configurando `guard.test_patterns`, y que, si no hay T1 detectables, la tarea salga por la gate `contract` y no por un rechazo sin salida.

**Entra**
- `guard.MatchesTest`: un patrón con `/` se compara contra la ruta relativa completa (hoy se compara contra el nombre base y nunca coincide). Así `src/tests/modTest*.bas` funciona.
- `contractCheck`: si ninguno de los archivos de la tarea coincide con `guard.test_patterns`, no rechaza `contract_green`: devuelve "sin validar" y se abre la gate `contract`; al aprobarla se pasa a `implementing` (eso ya funciona hoy).
- T1 que no son de Go: además de la ruta, una línea de fallo cuenta si nombra la *raíz* del archivo (nombre sin extensión, p. ej. `modTestOrderQuote` en `--- FAIL: modTestOrderQuote.Test_X`), seguida de `.`, `:` o un separador.
- Mensaje `contract_green`: agrega una línea que nombra `guard.test_patterns`, los patrones vigentes y el enlace a la doc.
- `bflow doctor`: ítem `test-patterns` en `warn` si ningún archivo versionado coincide con los patrones.
- Documentación de `guard.test_patterns` en `docs/es/configuracion.md` y `docs/en/configuration.md`: formato, base frente a ruta, y que reemplaza los valores por defecto.

**No entra**
- Stacks nuevos en `internal/config/stacks.go` ni en la detección de `bflow init` (Python, C#, Java, Ruby, Pester, VBA). Con `doctor` y la doc basta para descubrir la clave; se abre una issue aparte si se pide.
- Cambiar cómo la gate `decision` con `--choice` o `--manual` reanuda en `contract`. Con la gate `contract` abierta, ese ciclo ya no se da en este caso.

**Decisiones nuevas**
- [N] `guard.test_patterns` sigue **reemplazando** los valores del stack; no se suman. Se descarta sumar porque cambia el significado de configuraciones existentes y no permitiría quitar un patrón por defecto.
- [N] Sin T1 detectables se abre la gate y no se rechaza. Se descarta rechazar con un mensaje mejor: el humano igual quedaría sin camino hasta tocar la configuración.
- [N] Se compara por la raíz del archivo para lenguajes sin nombres de función conocidos. Se descarta parsear `Sub Test_*`/`def test_*` por lenguaje: es más código y cubre menos.
- [N] Un patrón con `/` usa `path.Match` sobre la ruta completa, donde `*` no cruza `/`. Se descarta `**` a mitad del patrón: ya existe `dir/**`.

**Riesgos**
- La comparación por raíz puede dar un falso positivo si la raíz es genérica (`test.py` y una línea con `test.`). Se mitiga porque solo aplica a archivos de la tarea y exige que la raíz esté delimitada.
- El matcher también decide qué se congela (`freeze.go`). Un patrón con `/` que antes no coincidía con nada ahora congela archivos: es el efecto buscado y queda documentado.

**Tamaño:** S-M. Son unos 5 archivos de código y 2 de docs, sin cambios en la máquina de estados.

## Discovery

<!-- Discovery completo; lo escribe bflow al cerrar el gate discovery. No lo edites. -->

## Requirements

<!-- Criterios EARS numerados R1..Rn, cada uno [D] (del discovery) o [N] (nuevo). -->

## Design

<!-- Estructuras, firmas, decisiones tomadas y descartadas, superficie de seguridad. -->

## Tasks

- [x] **T1 Contrato.** Pruebas que fallan contra el código actual:
  - `internal/guard/guard_test.go: TestMatchesTestPathPattern`: `src/tests/modTest*.bas` coincide con `src/tests/modTestA.bas` y no con `otro/modTestA.bas`; `test_*.py` coincide con `pkg/test_a.py`; `dir/**` sin cambios.
  - `internal/engine/contract_test.go: TestContractNoT1FilesOpensGate`: tarea sin archivos que coincidan con los patrones y check con `test` en rojo; CONTRACT_READY se acepta sin rechazo, deja la gate `contract` y no congela nada; al aprobar la gate se llega a `implementing`.
  - `internal/engine/contract_test.go: TestContractStemMatch`: con `guard.test_patterns: ["modTest*.bas"]`, un T1 `src/tests/modTestOrderQuote.bas` y la línea `--- FAIL: modTestOrderQuote.Test_CreateQuoteForOrder_LigaAmbosLados` → verificado y congelado. La línea `--- FAIL: modTestOrderQuoteX.Y` no cuenta.
  - `internal/engine/contract_test.go: TestContractGreenMentionsPatterns`: el motivo de `contract_green` contiene `guard.test_patterns`.
  - `internal/cli/setupcmds_test.go` (o el archivo de pruebas de doctor que ya exista): `TestDoctorTestPatternsNoMatch`: repo sin archivos que coincidan → ítem `test-patterns` en `warn`; con uno que coincide → `ok`.
- [x] **T2 Matcher** (R: patrón con `/`). En `guard.MatchesTest`, si `pat` contiene `/` y no termina en `/**`, comparar con `path.Match(pat, p)` (ruta ya normalizada a `/`). Si no, el comportamiento actual. Criterio: CUANDO un patrón contiene `/`, el sistema DEBE compararlo contra la ruta relativa completa.
- [x] **T3 Sin T1 → gate.** En `contractCheck`, después de `hollowTests`, si `len(files) == 0` devolver `(false, nil)`. Criterio: CUANDO ningún archivo de la tarea coincide con `guard.test_patterns`, el sistema DEBE aceptar CONTRACT_READY sin validar y abrir la gate `contract`.
- [x] **T4 Raíz del archivo.** `contractT1` gana `Stems []string`: el nombre base sin extensión de cada ruta que no es `.go`. `failed` acepta una línea donde la raíz aparece con delante un byte que no es de ruta (o el inicio) y detrás `.`, `:`, el final o un byte que no es de ruta, sin cruzar letras ni dígitos. `names()` no cambia. Criterio: CUANDO una línea de fallo del paso de pruebas nombra la raíz de un archivo T1 que no es de Go, el sistema DEBE contarla como fallo T1.
- [x] **T5 Mensaje.** El `Reason` de `contract_green` agrega: `Los archivos T1 salen de guard.test_patterns (vigentes: <patrones>); ver docs/es/configuracion.md.` Criterio: CUANDO se rechaza con `contract_green`, el motivo DEBE nombrar `guard.test_patterns` y sus valores.
- [x] **T6 Doctor.** En `runDoctor`, con git disponible, listar los archivos versionados (`git ls-files` vía el adaptador vcs; si no hay método, agregar `TrackedFiles(ctx)`) y agregar el ítem `test-patterns`: `ok` con el número de archivos que coinciden, `warn` si son 0, con el texto "ningún archivo coincide con guard.test_patterns (<patrones>): el contrato no podrá validar T1; configúralo en bflow.yaml". Criterio: CUANDO ningún archivo versionado coincide, `doctor` DEBE avisar.
- [x] **T7 Docs.** En `docs/es/configuracion.md` y `docs/en/configuration.md`, una entrada `guard.test_patterns`: lista de globs; sin `/` se compara con el nombre del archivo; con `/`, con la ruta relativa (`*` no cruza carpetas); `dir/**` es cualquier cosa bajo `dir`; reemplaza los valores del stack (go, angular, node); define qué es T1 y qué se congela. Agregar ejemplos (`modTest*.bas`, `test_*.py`, `*Tests.cs`, `*.Tests.ps1`) y explicar que sin T1 detectables el contrato se aprueba en la gate `contract`. Más una línea en el changelog.
