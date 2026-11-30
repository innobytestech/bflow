package check

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/config"
)

// pkgsAt arma paquetes con Dir bajo root, como los da go list.
func pkgsAt(root string, specs ...string) []GoPackage {
	var out []GoPackage
	for _, s := range specs {
		dir, db := strings.CutSuffix(s, ":db")
		out = append(out, GoPackage{ImportPath: "m/" + dir, Dir: filepath.Join(root, filepath.FromSlash(dir)), DB: db})
	}
	return out
}

func TestAffectedChangedAndDependents(t *testing.T) {
	root := t.TempDir()
	pkgs := pkgsAt(root, "internal/a", "internal/b", "internal/c", "internal/repo:db")
	deps := map[string][]string{
		"m/internal/b":    {"m/internal/a"},
		"m/internal/c":    {"fmt"},
		"m/internal/repo": {"m/internal/b", "m/internal/a"},
	}
	set, all, why := Affected(root, pkgs, deps, []string{"internal/a/x.go", "README.md", "docs/api.json"}, nil, nil)
	if all {
		t.Fatalf("no debía correr todo: %s", why)
	}
	for _, p := range []string{"m/internal/a", "m/internal/b", "m/internal/repo"} {
		if !set[p] {
			t.Errorf("%s depende de lo cambiado y no quedó afectado: %v", p, set)
		}
	}
	if set["m/internal/c"] {
		t.Errorf("c no depende de a y quedó afectado")
	}

	// testdata y archivos embebidos son del paquete que los contiene.
	set, all, _ = Affected(root, pkgs, deps, []string{"internal/c/testdata/caso.json"}, nil, nil)
	if all || !set["m/internal/c"] || set["m/internal/a"] {
		t.Errorf("testdata de c afecta solo a c: all=%v %v", all, set)
	}
}

func TestAffectedFallsBackToAll(t *testing.T) {
	root := t.TempDir()
	pkgs := pkgsAt(root, ".", "internal/a")
	for _, tc := range []struct{ file, why string }{
		{"go.mod", "go.mod"},
		{"go.sum", "go.sum"},
		{"harness/tools/testdb.mjs", "no pertenece"},
		{"internal/persistence/migrations/000300.sql", "no pertenece"},
	} {
		_, all, why := Affected(root, pkgs, nil, []string{tc.file}, nil, nil)
		if !all || !strings.Contains(why, tc.why) {
			t.Errorf("%s debía obligar a correr todo (%q): all=%v why=%q", tc.file, tc.why, all, why)
		}
	}
	// La raíz del módulo es dueña solo de lo que está directo en ella.
	if set, all, _ := Affected(root, pkgs, nil, []string{"main.go"}, nil, nil); all || !set["m/."] {
		t.Errorf("main.go en la raíz es del paquete raíz: all=%v %v", all, set)
	}
	// affected_all fuerza todo aunque la ruta sí tenga paquete.
	if _, all, why := Affected(root, pkgs, nil, []string{"internal/a/x.go"}, nil, []string{"internal/a/"}); !all || !strings.Contains(why, "affected_all") {
		t.Errorf("affected_all: all=%v why=%q", all, why)
	}
	// affected_ignore la saca del cálculo.
	if set, all, _ := Affected(root, pkgs, nil, []string{"harness/ops.json"}, []string{"harness/"}, nil); all || len(set) != 0 {
		t.Errorf("affected_ignore: all=%v %v", all, set)
	}
}

func TestBasePkgNormalizesTestVariants(t *testing.T) {
	for in, want := range map[string]string{
		"m/a":                 "m/a",
		"m/a.test":            "m/a",
		"m/a_test":            "m/a",
		"m/a [m/a.test]":      "m/a",
		"m/a_test [m/a.test]": "m/a",
	} {
		if got := basePkg(in); got != want {
			t.Errorf("basePkg(%q) = %q, want %q", in, got, want)
		}
	}
}

// GoTestDeps con go list real: una prueba externa que importa otro paquete
// hace que ese paquete cuente como dependencia.
func TestGoTestDepsRealModule(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("sin go en el PATH")
	}
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module m\n\ngo 1.21\n")
	write("a/a.go", "package a\n\nfunc A() int { return 1 }\n")
	write("b/b.go", "package b\n\nimport \"m/a\"\n\nfunc B() int { return a.A() }\n")
	write("c/c.go", "package c\n\nfunc C() int { return 3 }\n")
	write("c/c_test.go", "package c_test\n\nimport (\n\t\"testing\"\n\n\t\"m/a\"\n)\n\nfunc TestC(t *testing.T) { _ = a.A() }\n")
	write("d/d.go", "package d\n\nfunc D() int { return 4 }\n")

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	deps, err := GoTestDeps(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(deps["m/b"], "m/a") {
		t.Errorf("b importa a: %v", deps["m/b"])
	}
	if !slices.Contains(deps["m/c"], "m/a") {
		t.Errorf("la prueba externa de c importa a: %v", deps["m/c"])
	}
	if slices.Contains(deps["m/d"], "m/a") {
		t.Errorf("d no importa a: %v", deps["m/d"])
	}
	pkgs, err := GoPackages(ctx, root, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	set, all, why := Affected(root, pkgs, deps, []string{"a/a.go"}, nil, nil)
	if all {
		t.Fatalf("todo: %s", why)
	}
	if !set["m/a"] || !set["m/b"] || !set["m/c"] || set["m/d"] {
		t.Errorf("cambiar a afecta a, b y c, no d: %v", set)
	}
}

func TestAffectedPlaceholders(t *testing.T) {
	fx := &fakeExec{}
	g := &fakeGit{sha: "a", diff: []string{"internal/a/x.go"}}
	r := runner(t, []config.Step{
		{Name: "db", Run: "go test -p 1 {pkgs_db_affected}"},
		{Name: "nodb", Run: "go test {pkgs_nodb_affected}"},
	}, fx, g)
	r.Packages = func(context.Context) ([]GoPackage, error) {
		return pkgsAt(r.Root, "internal/a", "internal/c", "internal/repo:db", "internal/other:db"), nil
	}
	r.Deps = func(context.Context) (map[string][]string, error) {
		return map[string][]string{"m/internal/repo": {"m/internal/a"}}, nil
	}
	res, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range fx.calls {
		got = append(got, strings.Join(c, " "))
	}
	want := []string{"go test -p 1 m/internal/repo", "go test m/internal/a"}
	if !slices.Equal(got, want) {
		t.Errorf("comandos %q, want %q", got, want)
	}
	if res.Result != "PASS" {
		t.Errorf("result %s", res.Result)
	}

	// Sin paquetes afectados el paso se salta (no falla).
	fx = &fakeExec{}
	g.diff = []string{"internal/c/x.go"}
	r2 := runner(t, []config.Step{{Name: "db", Run: "go test {pkgs_db_affected}"}}, fx, g)
	r2.Packages, r2.Deps = r.Packages, r.Deps
	r2.Packages = func(context.Context) ([]GoPackage, error) {
		return pkgsAt(r2.Root, "internal/a", "internal/c", "internal/repo:db"), nil
	}
	res, _ = r2.Run(context.Background())
	if res.Steps[0].Status != "skip" || len(fx.calls) != 0 {
		t.Errorf("sin afectados se salta: %+v calls=%v", res.Steps[0], fx.calls)
	}

	// Lo que no se puede ligar a un paquete corre todo y lo dice.
	fx = &fakeExec{}
	g.diff = []string{"go.mod"}
	r3 := runner(t, []config.Step{{Name: "db", Run: "go test {pkgs_db_affected}"}}, fx, g)
	r3.Deps = r.Deps
	r3.Packages = func(context.Context) ([]GoPackage, error) {
		return pkgsAt(r3.Root, "internal/a", "internal/repo:db", "internal/other:db"), nil
	}
	res, _ = r3.Run(context.Background())
	if len(fx.calls) != 1 || strings.Join(fx.calls[0], " ") != "go test m/internal/repo m/internal/other" {
		t.Errorf("go.mod corre todos los de BD: %v", fx.calls)
	}
	if !slices.ContainsFunc(res.Degraded, func(s string) bool { return strings.Contains(s, "go.mod") }) {
		t.Errorf("avisa por qué corren todas: %v", res.Degraded)
	}

	// Los cambios sin commitear también cuentan.
	fx = &fakeExec{}
	g.diff, g.dirty = nil, []string{"internal/a/y.go"}
	r4 := runner(t, []config.Step{{Name: "db", Run: "go test {pkgs_db_affected}"}}, fx, g)
	r4.Deps = r.Deps
	r4.Packages = func(context.Context) ([]GoPackage, error) {
		return pkgsAt(r4.Root, "internal/a", "internal/repo:db"), nil
	}
	_, _ = r4.Run(context.Background())
	if len(fx.calls) != 1 || strings.Join(fx.calls[0], " ") != "go test m/internal/repo" {
		t.Errorf("lo sin commitear cuenta: %v", fx.calls)
	}
}

func TestStepTimeoutCutsHungStep(t *testing.T) {
	hang := func(ctx context.Context, _ string, _ []string, _ string) (string, int, error) {
		<-ctx.Done()
		return "corriendo pruebas...", -1, ctx.Err()
	}
	r := runner(t, []config.Step{{Name: "test", Run: "npm test", Timeout: "50ms"}, {Name: "build", Run: "npm run build"}}, &fakeExec{}, &fakeGit{sha: "a"})
	r.Exec = func(ctx context.Context, dir string, argv []string, shell string) (string, int, error) {
		if argv != nil && argv[0] == "npm" && argv[1] == "test" {
			return hang(ctx, dir, argv, shell)
		}
		return "ok", 0, nil
	}
	start := time.Now()
	res, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("el timeout no cortó el paso")
	}
	s := res.Steps[0]
	if s.Status != "fail" || s.Exit != 124 || len(s.Fails) == 0 || !strings.Contains(s.Fails[0], "se cortó") {
		t.Errorf("paso colgado: %+v", s)
	}
	if res.Steps[1].Status != "pass" || res.Result != "FAIL" {
		t.Errorf("los demás pasos siguen y el check queda en FAIL: %+v", res)
	}
}

func TestStepTimeoutFor(t *testing.T) {
	c := config.Check{}
	if got := c.StepTimeoutFor(config.Step{}); got != config.DefaultStepTimeout {
		t.Errorf("default %v", got)
	}
	if got := c.StepTimeoutFor(config.Step{Timeout: "2m"}); got != 2*time.Minute {
		t.Errorf("del paso %v", got)
	}
	c.StepTimeout = "45m"
	if got := c.StepTimeoutFor(config.Step{}); got != 45*time.Minute {
		t.Errorf("del check %v", got)
	}
	c.StepTimeout = "0"
	if got := c.StepTimeoutFor(config.Step{}); got != 0 {
		t.Errorf("0 lo apaga: %v", got)
	}
	if got := c.StepTimeoutFor(config.Step{Timeout: "0"}); got != 0 {
		t.Errorf("0 en el paso lo apaga: %v", got)
	}
	if _, err := config.ParseTimeout("rápido"); err == nil {
		t.Error("una duración inválida es error")
	}
}

func TestRunTestsOnlyRunsTestStep(t *testing.T) {
	fx := &fakeExec{results: map[string]struct {
		out  string
		exit int
	}{"go test": {"--- FAIL: TestRepro (0.00s)\nFAIL", 1}}}
	r := runner(t, []config.Step{{Name: "vet", Run: "go vet ./..."}, {Name: "tests sin BD", Run: "go test ./..."}, {Name: "build", Run: "go build ./..."}}, fx, &fakeGit{sha: "abc"})
	r.Cfg.TestStep = "tests sin BD"
	res, err := r.RunTests(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(fx.calls) != 1 || fx.calls[0][1] != "test" {
		t.Errorf("solo corre el paso de pruebas: %v", fx.calls)
	}
	if res.Only != "tests sin BD" || res.Result != "FAIL" || len(res.Steps) != 1 || res.SHA != "abc" {
		t.Errorf("resultado parcial: %+v", res)
	}
	// Un resultado parcial nunca verifica, aunque pase.
	res.Result = "PASS"
	if ok, why := Verify(context.Background(), &fakeGit{sha: "abc"}, nil, &res); ok || !strings.Contains(why, "--tests") {
		t.Errorf("un check parcial no verifica: %v %q", ok, why)
	}
	r.Cfg.TestStep = "no-existe"
	if _, err := r.RunTests(context.Background()); err == nil {
		t.Error("test_step desconocido es error")
	}
}
