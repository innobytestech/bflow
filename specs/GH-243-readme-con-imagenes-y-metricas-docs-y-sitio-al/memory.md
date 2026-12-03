# Memoria GH-243

## Mapa del repo
- `scripts/readme-img/`: genera docs/img/{es,en}/*.svg con `go run ./scripts/readme-img`; lee banner.go (por AST), flow.DefaultConfig, terminal.json y `bflow stats --json`.
- `scripts/readme-img/terminal.json`: fuente fija de terminal.svg (salida de next en JSON y una gate).
- `docs/img/{es,en}/`: SVG generados; no editar a mano.

## Convenciones
- Un juego de imágenes por idioma; los rótulos van en el idioma del juego. La pregunta de gate del terminal queda en español en ambos hasta #201.

## Trampas
- La fecha de metricas.svg sale de `done_at` de la última tarea done (bflow stats --json), no del reloj: regenerar sin datos nuevos no la cambia.
- Sin tareas done las medianas quedan en cero y se conservan en la imagen; una tarea que cuenta rechazos y rondas cuenta una sola vez.
- TestRunWritesOneSetPerLanguage se omite en Windows (usa un script sh como bflow falso); el camino de error de run sí tiene prueba en Linux/macOS.
- El degradado del banner está escrito a mano en main.go; coincide con gradFrom/gradTo de banner.go pero no se lee de ahí.

## Decisiones
- Imágenes generadas por programa, no a mano, para que no se desfasen en cada versión.
- Banner manda internal/cli/banner.go; el sitio ya tiene rama y PR aparte.
- Al regenerar cifras.md, la sección de producción conserva su corte (2026-11-30).
