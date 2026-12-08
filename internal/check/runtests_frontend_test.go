package check

import (
	"context"
	"testing"

	"innobytes.tech/bflow/internal/config"
)

// Con frontend en una subcarpeta, --tests corre todos los pasos de pruebas
// (test y test:frontend) y ninguno más.
func TestRunTestsRunsEveryTestStep(t *testing.T) {
	fx := &fakeExec{results: map[string]struct {
		out  string
		exit int
	}{"npm": {" FAIL  src/app/a.spec.ts > A > hace algo", 1}}}
	r := runner(t, []config.Step{
		{Name: "vet", Run: "go vet ./..."},
		{Name: "test", Run: "go test ./..."},
		{Name: "build", Run: "go build ./..."},
		{Name: "test:frontend", Run: "npm --prefix frontend test"},
		{Name: "build:frontend", Run: "npm --prefix frontend run build"},
	}, fx, &fakeGit{sha: "abc"})
	res, err := r.RunTests(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Steps) != 2 || res.Steps[0].Name != "test" || res.Steps[1].Name != "test:frontend" {
		t.Fatalf("solo los pasos de pruebas: %+v", res.Steps)
	}
	if len(fx.calls) != 2 || fx.calls[0][1] != "test" || fx.calls[1][0] != "npm" {
		t.Errorf("llamadas: %v", fx.calls)
	}
	if res.Result != "FAIL" || res.Only != "test" || res.Steps[1].Status != "fail" {
		t.Errorf("resultado parcial: %+v", res)
	}
}

// Sin un paso llamado test pero con test:frontend, basta con este último.
func TestRunTestsOnlyFrontendStep(t *testing.T) {
	fx := &fakeExec{}
	r := runner(t, []config.Step{
		{Name: "vet", Run: "go vet ./..."},
		{Name: "test:frontend", Run: "npm --prefix frontend test"},
	}, fx, &fakeGit{sha: "abc"})
	res, err := r.RunTests(context.Background())
	if err != nil || len(res.Steps) != 1 || res.Steps[0].Name != "test:frontend" {
		t.Fatalf("%v %+v", err, res)
	}
}
