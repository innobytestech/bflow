package engine

import (
	"slices"
	"testing"

	"innobytes.tech/bflow/internal/check"
	"innobytes.tech/bflow/internal/flow"
)

// Repo con backend en Go y frontend en una subcarpeta: las pruebas del frontend
// corren en un paso propio (test:frontend), con la salida de vitest.
const (
	frontendT1   = "frontend/src/app/scan/scan.spec.ts"
	frontendYAML = "stack: go\nguard:\n  test_patterns: [\"*_test.go\", \"*.spec.ts\"]\ncheck:\n  steps:\n" +
		"    - { name: vet, run: \"go vet ./...\" }\n" +
		"    - { name: test, run: \"go test ./...\" }\n" +
		"    - { name: build, run: \"go build ./...\" }\n" +
		"    - { name: test:frontend, run: \"npm --prefix frontend test -- --watch=false\" }\n" +
		"    - { name: build:frontend, run: \"npm --prefix frontend run build\" }\n"
)

func frontendSteps(goTest, frontendTest string, frontendFails ...string) []check.StepResult {
	return []check.StepResult{
		{Name: "vet", Status: "pass"},
		{Name: "test", Status: goTest},
		{Name: "build", Status: "pass"},
		{Name: "test:frontend", Status: frontendTest, Fails: frontendFails},
		{Name: "build:frontend", Status: "pass"},
	}
}

func frontendEnv(t *testing.T, yaml string, steps []check.StepResult) (*env, string) {
	t.Helper()
	res := &check.Result{SHA: "abc", Result: "FAIL", Steps: steps}
	v, id := contractEnv(t, yaml, &fakeContract{res: res, fresh: true})
	v.e.Git = &fakeGit{branch: "feature/T-1", diff: []string{frontendT1}}
	put(t, v, frontendT1, []byte("it('escanea', () => { expect(1).toBe(2) })"))
	return v, id
}

// Lo que imprime vitest en la línea FAIL de una prueba del contrato. La ruta va
// relativa al directorio de trabajo del paso (frontend/), no a la raíz del repo.
var vitestFailLines = map[string]string{
	"vitest 2, ruta relativa":               " FAIL  src/app/scan/scan.spec.ts > ScanService > escanea la red",
	"vitest 2, con proyecto entre barras":   " FAIL  |frontend| src/app/scan/scan.spec.ts > ScanService > escanea la red",
	"vitest 3, con proyecto entre corchete": " FAIL  [frontend] src/app/scan/scan.spec.ts > ScanService > escanea la red",
	"vitest 4, nombre del proyecto":         " FAIL   frontend  src/app/scan/scan.spec.ts > ScanService > escanea la red",
	"fallo del archivo entero":              " FAIL   frontend  src/app/scan/scan.spec.ts [ src/app/scan/scan.spec.ts ]",
	"ruta desde la raíz del repo":           " FAIL  frontend/src/app/scan/scan.spec.ts > ScanService > escanea la red",
	"ruta absoluta":                         " FAIL  C:/repo/frontend/src/app/scan/scan.spec.ts > ScanService > escanea la red",
}

func TestContractFrontendStepRedAccepted(t *testing.T) {
	for name, line := range vitestFailLines {
		t.Run(name, func(t *testing.T) {
			v, id := frontendEnv(t, frontendYAML, frontendSteps("pass", "fail", line))
			o, err := contractReady(v, id)
			if err != nil {
				t.Fatalf("las T1 fallan en test:frontend, debe aceptarse: %v", err)
			}
			if o.To != flow.Implementing || !slices.Contains(v.e.Frozen(id), frontendT1) {
				t.Fatalf("debe pasar a implementing y congelar %s: %+v %v", frontendT1, o, v.e.Frozen(id))
			}
		})
	}
}

func TestContractFrontendStepUnrelatedRedIsGreen(t *testing.T) {
	for name, line := range map[string]string{
		"otra prueba del frontend": " FAIL  src/app/other/other.spec.ts > Other > hace algo",
		"nombre parecido":          " FAIL  src/app/scan/scan-extra.spec.ts > Extra > hace algo",
	} {
		t.Run(name, func(t *testing.T) {
			v, id := frontendEnv(t, frontendYAML, frontendSteps("pass", "fail", line))
			_, err := contractReady(v, id)
			if rj := rejectionOf(t, err); rj.Code != "contract_green" {
				t.Fatalf("una falla ajena a las T1 no verifica el contrato: %s %q", rj.Code, rj.Reason)
			}
		})
	}
}

func TestContractFrontendAllGreenRejected(t *testing.T) {
	v, id := frontendEnv(t, frontendYAML, frontendSteps("pass", "pass"))
	_, err := contractReady(v, id)
	rj := rejectionOf(t, err)
	if rj.Code != "contract_green" {
		t.Fatalf("si todo pasa, las T1 no verifican nada: %s %q", rj.Code, rj.Reason)
	}
}

// El paso Go también falla (otro paquete) pero las T1 del frontend sí: cuenta.
func TestContractFrontendRedWithGoRedElsewhere(t *testing.T) {
	steps := frontendSteps("fail", "fail", vitestFailLines["vitest 2, ruta relativa"])
	steps[1].Fails = []string{"--- FAIL: TestOtraCosa (0.00s)"}
	v, id := frontendEnv(t, frontendYAML, steps)
	if _, err := contractReady(v, id); err != nil {
		t.Fatalf("las T1 del frontend fallan: %v", err)
	}
}

// Si el paso de Go no compila pero el frontend sí falla por sus T1, el contrato es válido.
func TestContractFrontendRedWithGoBuildFailure(t *testing.T) {
	steps := frontendSteps("fail", "fail", vitestFailLines["vitest 2, ruta relativa"])
	steps[1].Fails = []string{"FAIL example.com/app [build failed]"}
	v, id := frontendEnv(t, frontendYAML, steps)
	o, err := contractReady(v, id)
	if err != nil || o.To != flow.Implementing {
		t.Fatalf("debe aceptarse: %v %+v", err, o)
	}
}

// Si ningún paso de pruebas llega a correr, no se puede validar: abre la gate.
func TestContractFrontendBuildFailureOpensGate(t *testing.T) {
	steps := frontendSteps("pass", "fail", "FAIL  frontend  src/app/scan/scan.spec.ts [build failed]")
	v, id := frontendEnv(t, frontendYAML, steps)
	o, err := contractReady(v, id)
	if err != nil {
		t.Fatalf("sin rechazo: %v", err)
	}
	if o.Phase != flow.Contract || o.Gate != string(flow.GateContract) {
		t.Fatalf("debe abrir la gate contract: %+v", o)
	}
}

// Un paso previo en rojo sigue siendo contract_broken; los pasos de pruebas no
// se cuentan como «previos» entre sí.
func TestContractFrontendBrokenBeforeTests(t *testing.T) {
	steps := frontendSteps("fail", "fail", vitestFailLines["vitest 2, ruta relativa"])
	steps[0] = check.StepResult{Name: "vet", Status: "fail", Fails: []string{"vet: error"}}
	v, id := frontendEnv(t, frontendYAML, steps)
	_, err := contractReady(v, id)
	if rj := rejectionOf(t, err); rj.Code != "contract_broken" {
		t.Fatalf("%s %q", rj.Code, rj.Reason)
	}
}

// Repo solo con pruebas de frontend: no hace falta un paso llamado «test».
func TestContractOnlyFrontendTestStep(t *testing.T) {
	yaml := "stack: go\nguard:\n  test_patterns: [\"*.spec.ts\"]\ncheck:\n  steps:\n" +
		"    - { name: build:frontend, run: \"npm --prefix frontend run build\" }\n" +
		"    - { name: test:frontend, run: \"npm --prefix frontend test\" }\n"
	steps := []check.StepResult{
		{Name: "build:frontend", Status: "pass"},
		{Name: "test:frontend", Status: "fail", Fails: []string{vitestFailLines["vitest 2, ruta relativa"]}},
	}
	v, id := frontendEnv(t, yaml, steps)
	o, err := contractReady(v, id)
	if err != nil || o.To != flow.Implementing {
		t.Fatalf("debe aceptarse: %v %+v", err, o)
	}
}

// Con check.test_step propio, sus variantes «<paso>:<algo>» también son de pruebas.
func TestContractCustomTestStepFamily(t *testing.T) {
	yaml := "stack: go\nguard:\n  test_patterns: [\"*.spec.ts\"]\ncheck:\n  test_step: unit\n  steps:\n" +
		"    - { name: unit, run: \"go test ./...\" }\n" +
		"    - { name: unit:web, run: \"npm --prefix frontend test\" }\n"
	steps := []check.StepResult{
		{Name: "unit", Status: "pass"},
		{Name: "unit:web", Status: "fail", Fails: []string{vitestFailLines["vitest 2, ruta relativa"]}},
	}
	v, id := frontendEnv(t, yaml, steps)
	if o, err := contractReady(v, id); err != nil || o.To != flow.Implementing {
		t.Fatalf("debe aceptarse: %v %+v", err, o)
	}
}

// Un paso cuyo nombre solo se parece (lint:test, contest) no es un paso de pruebas.
func TestContractLookalikeStepsAreNotTestSteps(t *testing.T) {
	yaml := "stack: go\nguard:\n  test_patterns: [\"*.spec.ts\"]\ncheck:\n  steps:\n" +
		"    - { name: test, run: \"go test ./...\" }\n" +
		"    - { name: lint:test, run: \"npm run lint\" }\n" +
		"    - { name: testdata, run: \"x\" }\n"
	steps := []check.StepResult{
		{Name: "test", Status: "pass"},
		{Name: "lint:test", Status: "fail", Fails: []string{vitestFailLines["vitest 2, ruta relativa"]}},
		{Name: "testdata", Status: "fail", Fails: []string{vitestFailLines["vitest 2, ruta relativa"]}},
	}
	v, id := frontendEnv(t, yaml, steps)
	_, err := contractReady(v, id)
	if rj := rejectionOf(t, err); rj.Code != "contract_green" {
		t.Fatalf("%s %q", rj.Code, rj.Reason)
	}
}

func TestContractFrontendRedMatchRelativePaths(t *testing.T) {
	t1 := contractT1{Paths: []string{frontendT1}, Stems: []string{"scan.spec"}}
	for name, line := range vitestFailLines {
		if !t1.failed(line) {
			t.Errorf("%s: %q debe nombrar %s", name, line, frontendT1)
		}
	}
}
