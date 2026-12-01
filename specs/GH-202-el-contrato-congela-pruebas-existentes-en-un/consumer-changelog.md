# Cambios para consumidores: GH-202

## Rompe compatibilidad

Un `report` de `CONTRACT_READY` en el carril `full` puede ahora ser rechazado con código `contract_existing_tests` (exit 2). Pasa cuando el contrato modificó una prueba que ya existía en la base y `contract.md` no declara su estado. Quien automatiza el reporte del implementer debe agregar esa sección antes de reportar de nuevo.

## Cambios

### Rechazo nuevo: `contract_existing_tests`

- **Cuándo:** `bflow report <ID> --agent implementer --verdict CONTRACT_READY` con pruebas existentes modificadas (archivos de `guard.test_patterns` que ya estaban en la base y cambiaron en la rama) que no aparecen en `contract.md`, o que aparecen sin estado.
- **Respuesta:** exit 2, sin congelar y sin cambiar de fase. El motivo lista cada archivo como `<ruta> (falta)` o `<ruta> (sin estado)`.
- **Qué hacer:** agregar a `contract.md` la sección `## Pruebas existentes modificadas` con una línea por archivo:

  ```markdown
  ## Pruebas existentes modificadas

  - internal/modulo/pruebas_test.go · estado final (rojo)
  - internal/otro/otra_test.go · solo compatibilidad
  ```

  `estado final (rojo)`: la prueba se reescribió al comportamiento final de la spec y queda en rojo. `solo compatibilidad`: solo se ajustó para que compile (firmas, fixtures, providers). Sin pruebas existentes modificadas no hay que agregar nada.
- **Luego:** reportar `CONTRACT_READY` otra vez.

### Campo `warnings` del report

- Al aceptarse `CONTRACT_READY` con pruebas existentes modificadas, `warnings` incluye una entrada nueva: `pruebas existentes modificadas (se congelan): <ruta> · estado final; <ruta> · solo compatibilidad`.
- El campo ya existía; solo aparece una entrada más en estos casos. Quien filtra `warnings` por texto debe tolerarla.
