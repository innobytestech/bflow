## Mapa del repo
- Formato, validación y armado de la memoria: internal/memory/memory.go (tope 150 líneas, 20 viñetas, 200 caracteres).
- Orden por fecha de commit, comando `show memory` y medición del scout: internal/engine/memory.go y internal/metrics/scoutmemory.go.
- Rechazos del DONE del documenter por fragmento: internal/engine/engine.go (memoryInvalid), después de changelogRequired.
## Convenciones
- Los agentes y sus oficios se generan: tocar internal/agents/craft/ y correr render; no editar .claude/ ni .opencode/ a mano.
## Trampas
- El DONE del documenter exige specs/<ID>-<slug>/memory.md también en hotfix; sin spec, la carpeta igual se crea.
- Un repo que sigue el contrato viejo sin el fragmento recibe memory_missing al reportar DONE; el aviso va en el changelog.
## Decisiones
- El fragmento lo escribe el documenter (no bflow) y el reviewer no lo revisa, porque corre en quality, antes de documenting.
- Al armar la memoria se corta en la primera viñeta que no cabe; no se salta a viñetas más cortas.
