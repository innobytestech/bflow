# Memoria GH-243

## Mapa del repo
- `scripts/readme-img/`: genera docs/img/{es,en}/*.svg con `go run ./scripts/readme-img`; lee banner.go (por AST), flow.DefaultConfig, terminal.json y `bflow stats --json`.
- `scripts/readme-img/terminal.json`: fuente fija de terminal.svg (salida de next en JSON y una gate).
- `docs/img/{es,en}/`: SVG generados; no editar a mano.

## Convenciones
- Un juego de imágenes por idioma; los rótulos van en el idioma del juego. La pregunta de gate del terminal queda en español en ambos.

## Trampas
- metricas.svg toma la fecha de time.Now(): regenerar otro día cambia la fecha sin datos nuevos.
- strings.Fields en wrapJSON colapsa espacios dobles dentro de cadenas JSON largas.
- TestRunWritesOneSetPerLanguage se omite en Windows: el camino de `bflow stats` que falla no corre en esa máquina.
- El degradado del banner está escrito a mano en main.go; coincide con gradFrom/gradTo de banner.go pero no se lee de ahí.

## Decisiones
- Imágenes generadas por programa, no a mano, para que no se desfasen en cada versión.
- Banner manda internal/cli/banner.go; el sitio innobytes va en PR aparte tras publicar v0.3.0.
- Al regenerar cifras.md, la sección de producción conserva su corte (2026-11-30).
