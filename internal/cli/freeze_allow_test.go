package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/tracker/trackertest"
)

func TestFreezeAllowRepeatedFlag(t *testing.T) {
	ctx := context.Background()
	tr := trackertest.NewMemory()
	env := ghEnv(t, "flow: { scout: false }\n", tr)
	var out bytes.Buffer
	env.Stdout = &out
	e, err := env.Build(env.Dir)
	if err != nil {
		t.Fatal(err)
	}
	task, err := tr.Create(ctx, "Demo", "d")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Start(ctx, task.ID, flow.Hotfix, "", ""); err != nil {
		t.Fatal(err)
	}
	opt := "Aprobar `bflow freeze --allow internal/a_test.go` y `bflow freeze --allow internal/b_test.go`"
	if _, err := e.Report(ctx, task.ID, engine.ReportOpts{Agent: "implementer", Verdict: flow.NeedsDecision, Note: "n", Options: []string{opt, "B"}}); err != nil {
		t.Fatal(err)
	}
	if err := e.Store.WriteFile(task.ID, engine.FrozenFile, []byte(`{"internal/a_test.go":"h","internal/b_test.go":"h"}`)); err != nil {
		t.Fatal(err)
	}

	if code := Run([]string{"freeze", task.ID, "--allow", "internal/zz_test.go", "--json"}, env); code == output.ExitOK || !strings.Contains(out.String(), "not_frozen") {
		t.Errorf("ajeno: exit=%d out=%s", code, out.String())
	}
	out.Reset()
	if code := Run([]string{"freeze", task.ID, "--allow", "internal/a_test.go", "--allow", "internal/b_test.go", "--json"}, env); code != output.ExitOK {
		t.Fatalf("exit=%d out=%s", code, out.String())
	}
	got := out.String()
	if !strings.Contains(got, "internal/a_test.go") || !strings.Contains(got, "internal/b_test.go") || !strings.Contains(got, `"files"`) || !strings.Contains(got, `"spawn"`) {
		t.Errorf("ambos archivos y el next: %s", got)
	}
	// Ya no queda gate pendiente: --choice no tiene a qué aplicarse.
	out.Reset()
	if code := Run([]string{"freeze", task.ID, "--allow", "internal/a_test.go", "--choice", "1", "--json"}, env); code == output.ExitOK || !strings.Contains(out.String(), `"usage"`) {
		t.Errorf("--choice sin gate decision: exit=%d out=%s", code, out.String())
	}
}

func pendingAllow(t *testing.T, opts ...string) (env *Env, out *bytes.Buffer, id string) {
	t.Helper()
	ctx := context.Background()
	tr := trackertest.NewMemory()
	env = ghEnv(t, "flow: { scout: false }\n", tr)
	out = &bytes.Buffer{}
	env.Stdout = out
	e, err := env.Build(env.Dir)
	if err != nil {
		t.Fatal(err)
	}
	task, err := tr.Create(ctx, "Demo", "d")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Start(ctx, task.ID, flow.Hotfix, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Report(ctx, task.ID, engine.ReportOpts{Agent: "implementer", Verdict: flow.NeedsDecision, Note: "n", Options: opts}); err != nil {
		t.Fatal(err)
	}
	if err := e.Store.WriteFile(task.ID, engine.FrozenFile, []byte(`{"internal/a_test.go":"h","internal/b_test.go":"h"}`)); err != nil {
		t.Fatal(err)
	}
	return env, out, task.ID
}

func TestFreezeAllowNotInOptionCode(t *testing.T) {
	env, out, id := pendingAllow(t, "Aprobar `bflow freeze --allow internal/a_test.go`", "B")
	if code := Run([]string{"freeze", id, "--allow", "internal/b_test.go", "--json"}, env); code == output.ExitOK || !strings.Contains(out.String(), "allow_not_in_option") {
		t.Errorf("archivo que ninguna opción lista: exit=%d out=%s", code, out.String())
	}
}

func TestFreezeAllowAmbiguousCode(t *testing.T) {
	env, out, id := pendingAllow(t, "Aprobar `bflow freeze --allow internal/a_test.go`", "Otra vía `bflow freeze --allow internal/a_test.go`")
	if code := Run([]string{"freeze", id, "--allow", "internal/a_test.go", "--json"}, env); code == output.ExitOK || !strings.Contains(out.String(), "allow_ambiguous") {
		t.Errorf("dos opciones listan el archivo: exit=%d out=%s", code, out.String())
	}
}

func TestFreezeAllowFilesNormalized(t *testing.T) {
	env, out, id := pendingAllow(t, "Aprobar `bflow freeze --allow internal/a_test.go`", "B")
	if code := Run([]string{"freeze", id, "--allow", `internal\a_test.go`, "--allow", "internal/a_test.go", "--json"}, env); code != output.ExitOK {
		t.Fatalf("exit=%d out=%s", code, out.String())
	}
	if got := out.String(); strings.Contains(got, `\\`) || strings.Count(got, `"internal/a_test.go"`) != 1 {
		t.Errorf("files con barras y sin duplicados: %s", got)
	}
}
