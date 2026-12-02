package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/engine"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/tracker/trackertest"
)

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
	// Solo data.files: otros campos (task_dir) llevan rutas del sistema.
	var resp struct {
		Data struct {
			Files []string `json:"files"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("salida no es JSON: %v: %s", err, out.String())
	}
	if f := resp.Data.Files; len(f) != 1 || f[0] != "internal/a_test.go" {
		t.Errorf("files con barras y sin duplicados: %v", f)
	}
}
