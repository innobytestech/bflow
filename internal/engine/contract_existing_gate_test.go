package engine

import (
	"testing"

	"innobytes.tech/bflow/internal/flow"
)

func TestContractReadyWarnsExistingWhenGateOpens(t *testing.T) {
	v, id := existingEnv(t, contractYAML+"  test_step: integracion\n", "## Pruebas existentes modificadas\n- "+oldTest+" · solo compatibilidad\n")
	o, err := contractReady(v, id)
	if err != nil {
		t.Fatal(err)
	}
	if o.Phase != flow.Contract || o.Gate != string(flow.GateContract) {
		t.Fatalf("debe abrir la gate contract: %+v", o)
	}
	if !hasWarning(o, oldTest+" · solo compatibilidad") {
		t.Errorf("la gate también trae el aviso: %v", o.Warnings)
	}
}
