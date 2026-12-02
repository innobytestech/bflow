## Mapa del repo
- `adapters/leader/bflow.md`: skill del leader; la sección `## walkthrough` guía el gate `walkthrough` con preguntas.
- `internal/flow/next.go`: `GateWalkthrough` arma la pregunta del gate (texto en la línea 292).

## Convenciones
- Los textos de prompt (skill, preguntas de gate) se prueban leyendo la sección con `leader_test.go`; el comportamiento del modelo no se ejecuta en pruebas.

## Trampas
- `adapters/claude/adapter_test.go:76` dice "≈40 líneas" con tope de 55; el mensaje no coincide con la prueba.
- Cambiar `adapters/leader/bflow.md` no actualiza la skill instalada: hace falta `bflow install`.

## Decisiones
- El método socrático vive solo en la skill y en el texto de la pregunta del gate (no en `reviewer.md` ni en `display`).
- Tope de 2 preguntas guía por punto; "dímelo" o "explícame" pasa a explicar.
