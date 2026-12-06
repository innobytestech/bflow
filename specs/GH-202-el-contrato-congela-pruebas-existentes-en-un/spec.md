# GH-202 · El contrato congela pruebas existentes en un estado intermedio que contradice la spec

## Brief

**Objetivo:** que el contrato no congele en silencio una prueba existente a medio camino: el implementer la deja al estado final de la spec o declara que solo la ajustó para compilar, y bflow lo exige y lo muestra al aceptar CONTRACT_READY.

**Entra**
- Oficio del implementer (`internal/agents/craft/implementer.md`): regla para pruebas existentes en contract y sección obligatoria "Pruebas existentes modificadas" en `contract.md`. Se corre `bflow render`.
- bflow detecta con git las pruebas que ya existían en la base y la rama modificó, y rechaza CONTRACT_READY (exit 2, `contract_existing_tests`) si alguna falta en esa sección o no dice su estado.
- Al aceptar CONTRACT_READY, el report lista esas pruebas con su estado.

**No entra**
- Cambiar qué se congela (sigue: nuevas y modificadas). Gate nueva de revisión humana (GH-153 las quitó). Pruebas existentes borradas o renombradas. Comprobar que una prueba declarada "estado final" de verdad falle (eso ya lo mira el check de las T1).

**Decisiones nuevas**
- [N] La lista sale en `warnings` del report, no en `next.display`. Descartado `display`: solo se arma e imprime cuando `next` es una pregunta, y tras CONTRACT_READY `next` es lanzar al implementer; `warnings` ya sale en JSON y en texto (ahí va hoy "N prueba(s) congelada(s)").
- [N] Detección solo sobre lo commiteado (`git diff --diff-filter=M --no-renames base...HEAD`). Descartado sumar lo no commiteado: `git status` no separa nuevo de existente sin otra consulta, y el contrato ya debe ir commiteado (`contract_stale`).
- [N] Una línea de la sección cuenta si nombra la ruta (con límites de ruta, como `contractT1.failed`) y dice "estado final" o "compatibilidad"; si dice las dos o ninguna, cuenta como sin estado.
- [N] La validación corre antes de `contractCheck` y aunque el repo no pueda validar el contrato con el check.

**Riesgos**
- Un repo sin `vcs.base_branch` no detecta nada (igual que `taskTests` hoy): no rechaza ni avisa.
- Una prueba renombrada y editada no se detecta como existente.
- La validación obliga a declarar, no juzga si la declaración es cierta: el prompt sigue siendo la defensa principal.

**Tamaño:** S-M. Un método nuevo en `vcs.Git` (adaptador y 3 fakes), un archivo en `internal/engine`, texto del oficio y render.

## Discovery

# Discovery GH-202

## Alcance
- Prompt base del implementer (internal/agents/craft/implementer.md, fase contract): si la spec cambia un comportamiento que ya cubre una prueba existente, reescribirla al comportamiento final de la spec y dejarla en rojo; nunca ajustarla a un estado intermedio para que siga en verde, porque se congela al aceptarse el contrato. Ajustar una prueba existente solo para que compile (providers, fixtures, firmas) sí está permitido.
- contract.md: sección obligatoria "Pruebas existentes modificadas", archivo por archivo, con estado "estado final (rojo)" o "solo compatibilidad".
- Display del report CONTRACT_READY: bflow lista esas pruebas existentes modificadas y su estado antes de congelar.
- Correr bflow render tras cambiar el oficio.

## Validación
- bflow detecta con git las pruebas existentes modificadas (archivos de prueba modificados, no agregados, contra la base).
- Si alguna no aparece en la sección de contract.md, o no dice "estado final" o "compatibilidad", rechaza CONTRACT_READY con motivo claro (código 2) listando las que faltan.
- Si no hay pruebas existentes modificadas, la sección puede omitirse o decir "ninguna"; no se rechaza.

## Revisión humana
- Sin gate nueva: se congela como hoy (GH-153 quitó las gates de contrato). El display es informativo. freeze --allow sigue siendo la salida si algo quedó mal.

## Restricciones
- No cambiar qué se congela (sigue congelando nuevas y modificadas).
- Pruebas en internal/engine (contract_*, freeze_*) y agents_test.go.

## Requirements

- R1 [D] CUANDO el implementer está en la fase contract, su oficio DEBE decirle que una prueba existente cuyo comportamiento cambia la spec se reescribe al comportamiento final y queda en rojo, que no se ajusta a un estado intermedio para seguir en verde porque se congela al aceptarse el contrato, y que ajustarla solo para que compile (providers, fixtures, firmas) sí está permitido.
- R2 [D] El oficio del implementer DEBE pedir en `contract.md` la sección `## Pruebas existentes modificadas`, una línea por archivo con su ruta y "estado final (rojo)" o "solo compatibilidad", y "ninguna" si no tocó pruebas existentes.
- R3 [D] CUANDO se reporta CONTRACT_READY en contract, bflow DEBE calcular las pruebas existentes modificadas: archivos que coinciden con `guard.test_patterns`, que existían en la base y que la rama modificó (ni agregados ni borrados), comparando `diffBase()...HEAD`.
- R4 [D] CUANDO hay pruebas existentes modificadas y alguna no aparece en esa sección de `contract.md` (o `contract.md` no existe, o no tiene la sección), bflow DEBE rechazar CONTRACT_READY con código `contract_existing_tests` (exit 2), sin congelar ni cambiar de fase, listando cada archivo que falta y el formato esperado.
- R5 [D] CUANDO una prueba existente modificada aparece en la sección pero su línea no dice "estado final" ni "compatibilidad" (o dice las dos), bflow DEBE rechazar igual que en R4, marcando ese archivo como sin estado.
- R6 [D] CUANDO no hay pruebas existentes modificadas, bflow NO DEBE exigir la sección ni leer su contenido.
- R7 [D] CUANDO bflow acepta CONTRACT_READY y hay pruebas existentes modificadas, el resultado del report DEBE incluir en `warnings` cada archivo con su estado ("estado final" o "solo compatibilidad"), tanto si congeló como si abrió la gate contract.
- R8 [D] Lo que se congela NO DEBE cambiar: siguen congelándose las pruebas nuevas y las modificadas (`taskTests`).
- R9 [N] CUANDO `diffBase()` está vacío o git falla al listar, bflow NO DEBE rechazar por esta regla (no hay base contra la cual saber qué existía).
- R10 [N] La validación de R4 y R5 DEBE correr también cuando el repo no puede validar el contrato con el check (`contractValidable` falso).
- R11 [N] Al comparar rutas, bflow DEBE normalizar `\` a `/`, aceptar la ruta con o sin comillas invertidas y exigir límites de ruta (`a_test.go` no cuenta como `xa_test.go`); "estado final" y "compatibilidad" se buscan sin distinguir mayúsculas.

## Design

**vcs (`internal/vcs/vcs.go`, interfaz `Git`)**
- `DiffModified(ctx context.Context, base string) ([]string, error)`: archivos que ya existían en base y que HEAD modificó, triple punto, sin renombres. Adaptador (`internal/adapters/vcs/git/git.go`): `git diff --name-only --diff-filter=M --no-renames <base>...HEAD`.
- Fakes a completar: `internal/engine/vcs_test.go` (campo nuevo `modified []string`), `internal/check/check_test.go` e `internal/check/integration_test.go` (devuelven nil).
- Descartado: interfaz opcional aparte (como `vcs.Worktrees`). Es un diff más, como `DiffKept`; con una opcional, un adaptador que no la implemente se saltaría la regla en silencio.

**engine (archivo nuevo `internal/engine/contract_existing.go`)**
- `const existingSection = "pruebas existentes modificadas"`.
- `type existingState string` con `existingFinal existingState = "estado final"` y `existingCompat existingState = "solo compatibilidad"`.
- `func (e *Engine) existingTests(ctx context.Context) []string`: `e.Git.DiffModified(ctx, e.diffBase())` filtrado con `guard.MatchesTest(e.Cfg.Guard.TestPatterns, f)`, rutas con `/`, sin duplicados. `nil` si `e.Git == nil`, base vacía o error (R9).
- `func existingStates(md string, files []string) (states map[string]existingState, missing []string)`: busca el primer encabezado (`#` de cualquier nivel) cuyo texto contiene `existingSection` sin distinguir mayúsculas; la sección termina en el siguiente encabezado de nivel igual o menor. Por archivo, la primera línea de la sección que lo nombra con límites de ruta (reusar `pathByte`) da el estado (R5, R11). `missing` lleva `"<ruta> (falta)"` o `"<ruta> (sin estado)"`, en el orden de `files`.
- `func (e *Engine) existingTestsCheck(ctx context.Context, id string) (lines []string, rej *flow.Rejection)`: sin archivos devuelve `nil, nil` sin leer `contract.md` (R6). Lee `e.Store.ReadFile(id, "contract.md")`; si no existe, todos faltan. Con `missing` devuelve `&flow.Rejection{Code: "contract_existing_tests", Reason: ...}`; si no, `lines` = `"<ruta> · <estado>"`.
- Texto del rechazo: "el contrato modificó pruebas que ya existían y contract.md no dice a qué estado quedaron (al aceptarse se congelan):\n<missing, una por línea>\nAgrega a contract.md `## Pruebas existentes modificadas` con una línea por archivo: `- <ruta> · estado final (rojo)` si la reescribiste al comportamiento final de la spec, o `- <ruta> · solo compatibilidad` si solo la ajustaste para compilar. Luego reporta otra vez."
- `engine.go`, `applyWith`, bloque de CONTRACT_READY: llamar `existingTestsCheck` antes de `contractCheck` (R10); si rechaza, `return rej`. Tras `flow.Apply` sin error, si hay `lines`, agregar a `out.Warnings` `"pruebas existentes modificadas (se congelan): " + strings.Join(lines, "; ")` (R7). `freezeTests` y `taskTests` no cambian (R8).

**Oficio (`internal/agents/craft/implementer.md`)**: en la viñeta "Contrato (T1, carril full)" agregar:
> Si la spec cambia un comportamiento que ya cubre una prueba existente, reescribe esa prueba al comportamiento final de la spec y déjala en rojo. No la ajustes a un estado intermedio para que siga en verde: al aceptarse el contrato se congela. Ajustar una prueba existente solo para que compile (providers, fixtures, firmas) sí está bien. En `contract.md`, la sección `## Pruebas existentes modificadas` lista cada una: `- <ruta> · estado final (rojo)` o `- <ruta> · solo compatibilidad` ("ninguna" si no tocaste pruebas existentes); bflow rechaza CONTRACT_READY si falta alguna.

Luego `bflow render` regenera `.claude/agents/bflow-implementer.md` y `.opencode/agents/bflow-implementer.md`.

**Seguridad**
- Authz: sin cambios; la salida para una prueba mal congelada sigue siendo `freeze --allow`, que el guard reserva a personas.
- Validación: `contract.md` es texto del agente; solo se busca por subcadenas, nunca se ejecuta ni se usa como ruta. Las rutas vienen de git, no de `contract.md`.
- Errores: un fallo de git no bloquea por esta regla (R9); `contract.md` ausente con pruebas existentes modificadas sí rechaza (R4); otro error de lectura se trata como ausente.
- Datos sensibles: el aviso y el rechazo solo muestran rutas de pruebas del repo.

## Tasks

- [x] T1 Contrato: `DiffModified` en `vcs.Git` con stub en el adaptador y en los 3 fakes (`modified` en el fake de engine); stubs de `existingTests`, `existingStates` y `existingTestsCheck` en `internal/engine/contract_existing.go`; `contract.md`. Pruebas en rojo:
  - `internal/adapters/vcs/git/git_test.go`: `TestDiffModified` (repo real: lista el existente modificado; no lista el agregado, el borrado ni el renombrado). R3
  - `internal/engine/contract_existing_test.go`: `TestExistingStates` (tabla: estado final, compatibilidad, falta, sin estado, las dos, `\` y comillas invertidas, límite de ruta, sección que termina en el siguiente encabezado, otro nivel de encabezado) R5 R11; `TestContractReadyRejectsUndeclaredExisting` (sin `contract.md` y con sección incompleta: code `contract_existing_tests`, lista el archivo, sigue en contract, sin `frozen-tests.json`) R4; `TestContractReadyRejectsExistingWithoutState` R5; `TestContractReadyWarnsExistingStates` (declaradas: avanza, congela nuevas y existentes, warning con ruta y estado) R7 R8; `TestContractReadyNoExistingSkipsSection` (sin modificadas y sin `contract.md`: avanza sin ese warning) R6; `TestContractExistingIgnoresNonTests` (un archivo modificado que no es prueba no se exige) R3; `TestContractExistingWithoutBase` (base vacía: no rechaza) R9; `TestContractExistingWhenUnverifiable` (sin paso test: rechaza igual) R10.
  - `internal/agents/agents_test.go`: `TestImplementerCraftExistingTests` (el cuerpo del implementer dice "Pruebas existentes modificadas", "estado final (rojo)", "solo compatibilidad" y "estado intermedio") R1 R2.
- [x] T2 `DiffModified` en el adaptador git. R3
- [x] T3 `existingTests` y `existingStates`. R3 R5 R6 R9 R11
- [x] T4 `existingTestsCheck` y su llamada en `applyWith` antes de `contractCheck`, con el warning tras aceptar. R4 R5 R6 R7 R8 R10
- [x] T5 Oficio del implementer y `bflow render` (archivos generados de Claude y OpenCode commiteados). R1 R2
