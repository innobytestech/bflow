package flow

import "testing"

func TestPlanRejectKeepsGateOpen(t *testing.T) {
	cfg := testConfig()
	s := apply(t, cfg, atPlanGate(t), rej("falta detalle"))
	if s.Phase != Plan || gateName(s) != GatePlan {
		t.Fatalf("rechazar el gate plan lo mantiene abierto: %s[%s]", s.Phase, gateName(s))
	}
	if s.Note != "falta detalle" {
		t.Errorf("nota: %q", s.Note)
	}
	s = apply(t, cfg, s, approveWith("plan listo"))
	if s.Phase != Implementing {
		t.Errorf("aprobar tras rechazo avanza: %s", s.Phase)
	}
}
