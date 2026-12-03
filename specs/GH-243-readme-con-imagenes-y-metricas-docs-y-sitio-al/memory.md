# Memoria GH-243

## Mapa del repo
- `scripts/readme-img/`: genera docs/img/{es,en}/*.svg con `go run ./scripts/readme-img`; lee banner.go, flow.DefaultLanes, terminal.json y `bflow stats --json`.
- `scripts/readme-img/terminal.json`: fuente fija de terminal.svg (salida de status en carril plan).
- `docs/img/`: SVG generados; no editar a mano.

## Convenciones
- Rótulos de las imágenes en español; un solo juego de imágenes para README.md y README.en.md.

## Trampas
- metricas.svg usa time.Now() como fecha: regenerar otro día cambia la fecha sin datos nuevos.
- wrap mide con len en bytes y strings.Fields colapsa espacios: mal con acentos.
- Los caminos de error del generador (terminal sin ask, stats sin done, banner ilegible) no tienen prueba.

## Decisiones
- Imágenes generadas por programa, no a mano, para que no se desfasen en cada versión.
- Banner manda internal/cli/banner.go; el sitio innobytes va en PR aparte tras publicar v0.3.0.
