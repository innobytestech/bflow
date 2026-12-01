package engine

import (
	"slices"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/check"
	"innobytes.tech/bflow/internal/flow"
)

const (
	oldTest = "internal/viejo_test.go"
	oldSrc  = "package internal\n\nimport \"testing\"\n\nfunc TestViejo(t *testing.T) {\n\tif Viejo() != 2 {\n\t\tt.Fatal(\"viejo\")\n\t}\n}\n"
)

func TestExistingStates(t *testing.T) {
	const a, b = "internal/a_test.go", "pkg/b_test.go"
	cases := []struct {
		name    string
		md      string
		files   []string
		states  map[string]existingState
		missing []string
	}{
		{"estado final", "## Pruebas existentes modificadas\n- " + a + " · estado final (rojo)\n", []string{a},
			map[string]existingState{a: existingFinal}, nil},
		{"compatibilidad", "## Pruebas existentes modificadas\n- " + a + " · solo compatibilidad\n", []string{a},
			map[string]existingState{a: existingCompat}, nil},
		{"falta", "## Pruebas existentes modificadas\n- " + a + " · estado final\n", []string{a, b},
			map[string]existingState{a: existingFinal}, []string{b + " (falta)"}},
		{"sin estado", "## Pruebas existentes modificadas\n- " + a + " · hecho\n", []string{a},
			map[string]existingState{}, []string{a + " (sin estado)"}},
		{"las dos", "## Pruebas existentes modificadas\n- " + a + " · estado final y solo compatibilidad\n", []string{a},
			map[string]existingState{}, []string{a + " (sin estado)"}},
		{"barra y comillas", "## Pruebas existentes modificadas\n- `pkg\\b_test.go` · SOLO Compatibilidad\n", []string{b},
			map[string]existingState{b: existingCompat}, nil},
		{"límite de ruta", "## Pruebas existentes modificadas\n- x" + a + " · estado final\n", []string{a},
			map[string]existingState{}, []string{a + " (falta)"}},
		{"termina en el siguiente encabezado", "## Pruebas existentes modificadas\nninguna\n## Otra\n- " + a + " · estado final\n", []string{a},
			map[string]existingState{}, []string{a + " (falta)"}},
		{"otro nivel", "### Pruebas existentes modificadas\n- " + a + " · estado final\n#### Detalle\n- " + b + " · solo compatibilidad\n## Fin\n- " + b + " · estado final\n", []string{a, b},
			map[string]existingState{a: existingFinal, b: existingCompat}, nil},
		{"sin sección", "# Contrato\n- " + a + " · estado final\n", []string{a},
			map[string]existingState{}, []string{a + " (falta)"}},
	}
	for _, c := range cases {
		st, miss := existingStates(c.md, c.files)
		if len(st) != len(c.states) {
			t.Errorf("%s: estados %v, quiero %v", c.name, st, c.states)
		}
		for f, s := range c.states {
			if st[f] != s {
				t.Errorf("%s: %s = %q, quiero %q", c.name, f, st[f], s)
			}
		}
		if !slices.Equal(miss, c.missing) {
			t.Errorf("%s: missing %v, quiero %v", c.name, miss, c.missing)
		}
	}
}

func existingEnv(t *testing.T, yaml string, md string) (*env, string) {
	t.Helper()
	res := &check.Result{SHA: "abc", Result: "FAIL", Steps: steps("pass", "fail", "skip", "--- FAIL: TestSuma (0.00s)")}
	v, id := contractEnv(t, yaml, &fakeContract{res: res, fresh: true})
	g := v.e.Git.(*fakeGit)
	g.diff = []string{t1File, oldTest}
	g.modified = []string{oldTest}
	put(t, v, oldTest, []byte(oldSrc))
	if md != "" {
		if err := v.e.Store.WriteFile(id, "contract.md", []byte(md)); err != nil {
			t.Fatal(err)
		}
	}
	return v, id
}

func assertRejectedExisting(t *testing.T, v *env, id, want string) {
	t.Helper()
	_, err := contractReady(v, id)
	rj := rejectionOf(t, err)
	if rj.Code != "contract_existing_tests" || !strings.Contains(rj.Reason, want) {
		t.Fatalf("%s %q", rj.Code, rj.Reason)
	}
	if phaseOf(t, v, id) != flow.Contract {
		t.Error("debe seguir en contract")
	}
	if len(v.e.Frozen(id)) != 0 {
		t.Errorf("no debe congelar: %v", v.e.Frozen(id))
	}
}

func TestContractReadyRejectsUndeclaredExisting(t *testing.T) {
	v, id := existingEnv(t, contractYAML, "")
	assertRejectedExisting(t, v, id, oldTest)
	if err := v.e.Store.WriteFile(id, "contract.md", []byte("## Pruebas existentes modificadas\n- otro_test.go · estado final\n")); err != nil {
		t.Fatal(err)
	}
	assertRejectedExisting(t, v, id, oldTest)
}

func TestContractReadyRejectsExistingWithoutState(t *testing.T) {
	v, id := existingEnv(t, contractYAML, "## Pruebas existentes modificadas\n- "+oldTest+" · ajustada\n")
	assertRejectedExisting(t, v, id, oldTest+" (sin estado)")
}

func TestContractReadyWarnsExistingStates(t *testing.T) {
	v, id := existingEnv(t, contractYAML, "## Pruebas existentes modificadas\n- `"+oldTest+"` · estado final (rojo)\n")
	o, err := contractReady(v, id)
	if err != nil {
		t.Fatal(err)
	}
	if o.To != flow.Implementing || !hasWarning(o, oldTest+" · estado final") {
		t.Fatalf("debe avanzar con aviso: %+v %v", o, o.Warnings)
	}
	if fr := v.e.Frozen(id); !slices.Contains(fr, t1File) || !slices.Contains(fr, oldTest) {
		t.Errorf("deben congelarse nuevas y existentes: %v", fr)
	}
}

func TestContractReadyNoExistingSkipsSection(t *testing.T) {
	v, id := existingEnv(t, contractYAML, "")
	v.e.Git.(*fakeGit).modified = nil
	o, err := contractReady(v, id)
	if err != nil {
		t.Fatal(err)
	}
	if hasWarning(o, "pruebas existentes modificadas") {
		t.Errorf("sin modificadas no hay aviso: %v", o.Warnings)
	}
}

func TestContractExistingIgnoresNonTests(t *testing.T) {
	v, id := existingEnv(t, contractYAML, "")
	v.e.Git.(*fakeGit).modified = []string{"internal/codigo.go", "README.md"}
	if _, err := contractReady(v, id); err != nil {
		t.Fatalf("un archivo que no es prueba no se exige: %v", err)
	}
}

func TestContractExistingWithoutBase(t *testing.T) {
	v, id := existingEnv(t, contractYAML, "")
	v.e.Cfg.VCS.BaseBranch, v.e.Cfg.VCS.Remote = "", ""
	_, err := contractReady(v, id)
	if rj, ok := err.(*flow.Rejection); ok && rj.Code == "contract_existing_tests" {
		t.Fatalf("sin base no se rechaza por esta regla: %q", rj.Reason)
	}
}

func TestContractExistingWhenUnverifiable(t *testing.T) {
	v, id := existingEnv(t, "stack: go\ncheck:\n  steps:\n    - { name: vet, run: \"go vet ./...\" }\n", "")
	assertRejectedExisting(t, v, id, oldTest)
}
