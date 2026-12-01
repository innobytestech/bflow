package engine

import (
	"context"

	"innobytes.tech/bflow/internal/flow"
)

const existingSection = "pruebas existentes modificadas"

type existingState string

const (
	existingFinal  existingState = "estado final"
	existingCompat existingState = "solo compatibilidad"
)

// existingTests lista las pruebas que ya existían en la base y que la rama modificó.
func (e *Engine) existingTests(ctx context.Context) []string {
	return nil
}

// existingStates lee de contract.md el estado declarado por archivo; missing
// lleva "<ruta> (falta)" o "<ruta> (sin estado)".
func existingStates(md string, files []string) (states map[string]existingState, missing []string) {
	return nil, nil
}

// existingTestsCheck rechaza CONTRACT_READY si una prueba existente modificada
// no declara su estado en contract.md.
func (e *Engine) existingTestsCheck(ctx context.Context, id string) (lines []string, rej *flow.Rejection) {
	return nil, nil
}
