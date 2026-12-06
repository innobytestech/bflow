package main

import (
	"strings"
	"testing"
)

func TestE2ETasksOpenReasonTeachesHandoff(t *testing.T) {
	r, _, _ := handoffRepo(t, "- [x] T1 validar\n- [ ] T2 mensaje\n")
	env := r.run("report", "--agent", "implementer", "--verdict", "DONE")
	reason, _ := env.Data["reason"].(string)
	if env.Code != "tasks_open" || !strings.Contains(reason, "(requiere: sesión principal)") || strings.Contains(reason, "márcala con el motivo") {
		t.Fatalf("el motivo indica dejar la tarea con requiere: %s", reason)
	}
}
