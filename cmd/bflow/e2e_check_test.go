package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoneRequiresVigentCheck(t *testing.T) {
	yaml := "stack: go\ncheck:\n  steps:\n    - { name: vet, run: \"go vet ./...\" }\n    - { name: test, run: \"go test -count=1 ./...\" }\n"
	r, _ := gitRepo(t, yaml)
	if err := os.WriteFile(filepath.Join(r.dir, "go.mod"), []byte("module demo\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "internal", "a_test.go"), []byte("package a\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { t.Fatal(\"rojo\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "add", ".")
	git(t, r.dir, "commit", "-m", "base")
	id := r.ok("task", "add", "Demo").Data["id"].(string)
	r.ok("start", id, "--lane", "hotfix")
	if err := os.WriteFile(filepath.Join(r.dir, "internal", "a_test.go"), []byte("package a\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) { t.Fatal(\"rojo\") } // reproduce\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "commit", "-am", "test: reproduce")

	env := r.run("report", "--agent", "implementer", "--verdict", "DONE")
	if env.exit != 2 || env.Code != "check_required" || !strings.Contains(env.Data["reason"].(string), "no hay check") {
		t.Fatalf("sin check: %d %s %v", env.exit, env.Code, env.Data)
	}
	env = r.run("check")
	if env.exit != 1 || env.Data["result"] != "FAIL" || !strings.Contains(strings.Join([]string{env.Data["failed"].([]any)[0].(map[string]any)["tail"].(string)}, ""), "rojo") {
		t.Fatalf("check rojo: %d %v", env.exit, env.Data)
	}
	if env = r.run("report", "--agent", "implementer", "--verdict", "DONE"); env.Code != "check_required" {
		t.Fatalf("con check rojo: %v", env.Data)
	}

	if err := os.WriteFile(filepath.Join(r.dir, "internal", "a_test.go"), []byte("package a\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if env = r.run("check"); env.Data["sha"] != "DIRTY" {
		t.Fatalf("sin commitear el sha es DIRTY: %v", env.Data)
	}
	git(t, r.dir, "commit", "-am", "fix")
	if env = r.ok("check"); env.Data["result"] != "PASS" {
		t.Fatalf("check verde: %v", env.Data)
	}
	if v := r.ok("check", "--verify"); v.Data["ok"] != true {
		t.Fatalf("verify: %v", v.Data)
	}
	if md := r.ok("show", id, "check").Data["content"].(string); !strings.Contains(md, "result: PASS") {
		t.Errorf("show check:\n%s", md)
	}

	// Cambio de código después del check: DONE vuelve a rechazarse.
	if err := os.WriteFile(filepath.Join(r.dir, "internal", "b.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "add", ".")
	git(t, r.dir, "commit", "-m", "otro")
	env = r.run("report", "--agent", "implementer", "--verdict", "DONE")
	if env.Code != "check_required" || !strings.Contains(env.Data["reason"].(string), "internal/b.go") {
		t.Fatalf("cambios posteriores: %v", env.Data)
	}
	r.ok("check")
	if env = r.ok("report", "--agent", "implementer", "--verdict", "DONE"); env.Data["phase"] != "quality" {
		t.Fatalf("con check vigente avanza: %v", env.Data)
	}
}

// env_first exige lo que usan las pruebas (puertos y variables), no el API.
func TestCheckEnvFirstIgnoresAPIHealth(t *testing.T) {
	r, _ := gitRepo(t, `check:
  env_first: true
  steps: [{ name: ok, run: "go version" }]
env:
  api_url: http://127.0.0.1:1
  health_paths: [/api/health]
  require_env: { BFLOW_TEST_DSN: ":5433" }
`)
	t.Setenv("BFLOW_TEST_DSN", "postgres://localhost:5432/dev")
	if env := r.run("check"); env.Code != "env_not_ready" {
		t.Errorf("con la variable apuntando a otro lado el check no corre: %s", env.Code)
	}
	t.Setenv("BFLOW_TEST_DSN", "postgres://localhost:5433/test")
	if env := r.run("check"); env.Code == "env_not_ready" {
		t.Errorf("el API caído no debe impedir el check: %v", env.Data)
	}
}

func TestVerifyFailsOnNarrativeComment(t *testing.T) {
	r, _ := gitRepo(t, "stack: go\nvcs: { base_branch: dev }\ncheck:\n  steps:\n    - { name: ok, run: \"go version\" }\n")
	id := r.ok("task", "add", "Demo").Data["id"].(string)
	r.ok("start", id, "--lane", "hotfix")

	_ = os.WriteFile(filepath.Join(r.dir, "internal", "c.go"), []byte("package a\n\n"+"// el proveedor corta a 50 ids por llamada\nvar C = 1\n"), 0o644)
	git(t, r.dir, "add", ".")
	git(t, r.dir, "commit", "-m", "por que")
	r.ok("check")
	if v := r.ok("check", "--verify"); v.Data["ok"] != true {
		t.Fatalf("un comentario del por qué pasa: %v", v.Data)
	}

	_ = os.WriteFile(filepath.Join(r.dir, "internal", "d.go"), []byte("package a\n\n"+"// T3: según R4\nvar D = 1\n"), 0o644)
	git(t, r.dir, "add", ".")
	git(t, r.dir, "commit", "-m", "narra")
	// La revisión previa corta el check en segundos: no corre los pasos ni guarda resultado.
	pre := r.run("check")
	if pre.exit == 0 || pre.Code != "preflight" || !strings.Contains(fmt.Sprint(pre.Data["preflight"]), "internal/d.go:3") {
		t.Fatalf("check con comentario narrativo: %d %s %v", pre.exit, pre.Code, pre.Data)
	}
	v := r.run("check", "--verify")
	if v.exit == 0 || v.Code != "not_verified" {
		t.Fatalf("verify con comentario narrativo: %d %s %v", v.exit, v.Code, v.Data)
	}
	// Sin check vigente (la revisión previa no lo dejó correr) el DONE tampoco pasa.
	if env := r.run("report", "--agent", "implementer", "--verdict", "DONE"); env.exit != 2 || (env.Code != "check_required" && env.Code != "narrative_comment") {
		t.Errorf("DONE: %d %s %v", env.exit, env.Code, env.Data)
	}
}

// --tests corre solo el paso de pruebas; guarda el rojo (evidencia del contrato
// o del hotfix) y nunca un verde parcial, que no debe pasar por check completo.
func TestCheckTestsOnlySavesRed(t *testing.T) {
	cfg := "stack: go\nvcs: { base_branch: dev }\ncheck:\n  test_step: test\n  steps:\n    - { name: vet, run: \"go run ./no-existe-vet\" }\n    - { name: test, run: \"go run ./no-existe-test\" }\n"
	r, _ := gitRepo(t, cfg)
	id := r.ok("task", "add", "Demo").Data["id"].(string)
	r.ok("start", id, "--lane", "hotfix")

	red := r.run("check", "--tests")
	if red.exit == 0 || red.Data["result"] != "FAIL" {
		t.Fatalf("el paso de pruebas falla: %d %v", red.exit, red.Data)
	}
	saved, err := os.ReadFile(filepath.Join(r.dir, ".bflow", "tasks", id, "check.json"))
	if err != nil || !strings.Contains(string(saved), `"only":"test"`) || strings.Contains(string(saved), `"name":"vet"`) {
		t.Fatalf("guarda el rojo parcial, solo con el paso de pruebas: %v %s", err, saved)
	}
	if v := r.run("check", "--verify"); v.exit == 0 {
		t.Errorf("un check parcial no verifica: %v", v.Data)
	}

	green := strings.Replace(cfg, "go run ./no-existe-test", "go version", 1)
	if err := os.WriteFile(filepath.Join(r.dir, "bflow.yaml"), []byte(green), 0o644); err != nil {
		t.Fatal(err)
	}
	pass := r.run("check", "--tests")
	if pass.exit != 0 || pass.Data["result"] != "PASS" {
		t.Fatalf("verde parcial: %d %v", pass.exit, pass.Data)
	}
	after, _ := os.ReadFile(filepath.Join(r.dir, ".bflow", "tasks", id, "check.json"))
	if string(after) != string(saved) {
		t.Errorf("un verde parcial no se guarda:\n%s", after)
	}
}
