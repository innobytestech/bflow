package main

import (
	"os"
	"testing"
)

func TestE2EHandoffStaleSpec(t *testing.T) {
	for _, tc := range []struct{ name, args string }{
		{"approve", "approve"}, {"discard", "reject"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, _, specAbs := handoffRepo(t, "- [x] T1 validar\n- [ ] T3 navegador (requiere: persona)\n")
			r.ok("report", "--agent", "implementer", "--verdict", "DONE")
			b, _ := os.ReadFile(specAbs)
			doc := string(b) + "- [ ] T9 nueva (requiere: sesión principal)\n"
			if err := os.WriteFile(specAbs, []byte(doc), 0o644); err != nil {
				t.Fatal(err)
			}
			args := []string{tc.args, "--gate", "handoff", "--note", "x"}
			if tc.args == "reject" {
				args = append(args, "--to", "quality")
			}
			env := r.run(args...)
			if env.exit != 2 || env.Code != "handoff_stale" {
				t.Fatalf("exit %d %s", env.exit, env.Code)
			}
			if after, _ := os.ReadFile(specAbs); string(after) != doc {
				t.Error("el rechazo no toca la spec")
			}
		})
	}
}
