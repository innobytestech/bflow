## Mapa del repo
- internal/memory/memory.go: Paths, Prune y DroppedText; poda las viñetas con rutas inexistentes.
- internal/engine/memory.go: Engine.Memory llama a memory.Prune con regularFile antes de Assemble.

## Convenciones
- Las pruebas de la poda van en internal/memory/memory_test.go (funciones puras) y internal/engine/memory_test.go (extremo a extremo con archivos reales).

## Trampas
- Paths quita el sufijo :N de la ruta (a.go:12 cuenta como a.go); los directorios no cuentan como ruta existente.

## Decisiones
- La poda corre en cada Engine.Memory y no en el DONE del documenter: una ruta puede borrarse después en otra tarea.
- Una ruta es un token con "/" y extensión en el último segmento; absolutas, "..", URLs y plantillas <...> se ignoran.
