package engine

import (
	"testing"

	"innobytes.tech/bflow/internal/flow"
)

// okMemory escribe un fragmento válido (vacío) para la tarea, para las pruebas
// que reportan el DONE del documenter sin ocuparse de la memoria.
func okMemory(t *testing.T, v *env, id string) {
	t.Helper()
	rec, err := v.e.Store.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	writeFragment(t, v, flow.MemoryPath(id, rec.Flow.Slug), "## Trampas\n")
}
