package engine

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/guard"
)

const contractFailLines = 10

var goTestFunc = regexp.MustCompile(`(?m)^func (Test\w+)\(`)

// contractCheck valida el contrato antes de aceptar CONTRACT_READY. verified
// es true si el último check confirma que las pruebas del contrato fallan contra los stubs; false
// sin rechazo significa que no se pudo validar y decide la gate contract.
func (e *Engine) contractCheck(ctx context.Context, id string) (verified bool, rej *flow.Rejection) {
	files := e.taskTests(ctx)
	if hollow := hollowTests(e.Cfg.Root, files); len(hollow) > 0 {
		return false, &flow.Rejection{Code: "contract_hollow", Reason: "el contrato tiene pruebas que se saltan siempre o no tienen cuerpo; al aprobarlo se congelan y ya no se pueden completar:" + "\n" +
			strings.Join(hollow, "\n") + "\n" + "Escribe su cuerpo real (preparar, actuar, verificar contra las firmas) para que fallen contra los stubs, y reporta otra vez."}
	}
	if len(files) == 0 {
		return false, nil
	}
	if !e.contractValidable() {
		return false, nil
	}
	res, fresh, detail, err := e.Contract.Last(ctx, id)
	if err != nil {
		detail = err.Error()
		fresh = false
	}
	if !fresh {
		return false, &flow.Rejection{Code: "contract_stale", Reason: "CONTRACT_READY exige el contrato commiteado y un check vigente sobre él: " + detail +
			"\nHaz commit del contrato, corre `bflow check " + id + "` (las T1 deben fallar) y reporta otra vez."}
	}
	for _, s := range res.Steps {
		if e.Cfg.Check.IsTestStep(s.Name) {
			break
		}
		if s.Status == "fail" {
			return false, &flow.Rejection{Code: "contract_broken", Reason: fmt.Sprintf("el paso %q del check falló antes de las pruebas: el contrato debe compilar y pasar lo previo, y fallar solo en las T1.\n%s\nCorrígelo, haz commit, corre `bflow check %s` y reporta otra vez.",
				s.Name, strings.Join(failLines(s.Fails, s.Tail, contractFailLines), "\n"), id)}
		}
	}
	t1 := contractTestNames(e.Cfg.Root, files, e.Cfg.Guard.TestPatterns)
	names := t1.names()
	if len(names) == 0 {
		return false, nil
	}
	// Las pruebas del contrato pueden vivir en cualquier paso de pruebas (test,
	// test:frontend…): basta con que alguna falle por una T1. Si un paso no
	// llegó a correr y ninguno nombra una T1, no se puede validar.
	unrunnable := false
	var testSteps []string
	for _, s := range res.Steps {
		if !e.Cfg.Check.IsTestStep(s.Name) {
			continue
		}
		testSteps = append(testSteps, strconv.Quote(s.Name))
		if s.Status != "fail" {
			continue
		}
		lines := failLines(s.Fails, s.Tail, -1)
		if buildFailed(lines) {
			unrunnable = true
			continue
		}
		if slices.ContainsFunc(lines, t1.failed) {
			return true, nil
		}
	}
	if unrunnable {
		return false, nil
	}
	return false, &flow.Rejection{Code: "contract_green", Reason: fmt.Sprintf("los pasos de pruebas (%s) no fallan por ninguna prueba T1 (%s): las T1 deben fallar contra los stubs; si pasan no verifican nada.\nAjusta las pruebas, haz commit, corre `bflow check %s --tests` y reporta otra vez.\nLos archivos T1 salen de guard.test_patterns (vigentes: %s); ver docs/es/configuracion.md.",
		strings.Join(testSteps, ", "), strings.Join(firstN(names, 5), ", "), id, strings.Join(e.Cfg.Guard.TestPatterns, ", "))}
}

// failLines son las líneas de fallo del paso: Fails, o las del Tail si no hay.
func failLines(fails []string, tail string, max int) []string {
	out := fails
	if len(out) == 0 {
		for _, l := range strings.Split(tail, "\n") {
			if strings.TrimSpace(l) != "" {
				out = append(out, l)
			}
		}
	}
	if max > 0 && len(out) > max {
		out = out[:max]
	}
	return out
}

func firstN(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// contractT1 son los nombres con que una línea de fallo nombra una prueba del contrato.
type contractT1 struct {
	Funcs []string // funciones Test* de los archivos .go del contrato
	Paths []string // rutas (con /) de los archivos del contrato que no son .go
	Stems []string // nombre sin extensión de esos archivos
}

// contractTestNames separa los archivos del contrato en funciones Test* (Go) y rutas.
func contractTestNames(root string, files []string, patterns []string) contractT1 {
	var out contractT1
	for _, f := range files {
		f = strings.ReplaceAll(f, `\`, "/")
		if !strings.HasSuffix(f, ".go") {
			if dataFile(patterns, f) {
				continue
			}
			if !slices.Contains(out.Paths, f) {
				out.Paths = append(out.Paths, f)
			}
			base := path.Base(f)
			if st := strings.TrimSuffix(base, path.Ext(base)); st != "" && !slices.Contains(out.Stems, st) {
				out.Stems = append(out.Stems, st)
			}
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			continue
		}
		for _, m := range goTestFunc.FindAllSubmatch(b, -1) {
			if n := string(m[1]); !slices.Contains(out.Funcs, n) {
				out.Funcs = append(out.Funcs, n)
			}
		}
	}
	return out
}

// dataFile dice si f solo cae bajo un patrón dir/** (datos como testdata) y no
// bajo un patrón de archivo: no es una prueba que pueda fallar por nombre.
func dataFile(patterns []string, f string) bool {
	data := false
	var others []string
	for _, p := range patterns {
		if dir, ok := strings.CutSuffix(p, "/**"); ok {
			if strings.HasPrefix(f, dir+"/") || strings.Contains(f, "/"+dir+"/") {
				data = true
			}
			continue
		}
		others = append(others, p)
	}
	return data && !guard.MatchesTest(others, f)
}

// names son Funcs y luego Paths, para el mensaje contract_green.
func (c contractT1) names() []string {
	return append(slices.Clone(c.Funcs), c.Paths...)
}

// failed dice si la línea de fallo nombra con exactitud una prueba del contrato.
func (c contractT1) failed(line string) bool {
	t := strings.TrimSpace(line)
	for _, f := range c.Funcs {
		if rest, ok := strings.CutPrefix(t, "--- FAIL: "+f); ok && (rest == "" || rest[0] == ' ' || rest[0] == '/') {
			return true
		}
	}
	n := strings.ReplaceAll(line, `\`, "/")
	for _, st := range c.Stems {
		for from := 0; from <= len(n); {
			i := strings.Index(n[from:], st)
			if i < 0 {
				break
			}
			i += from
			end := i + len(st)
			if (i == 0 || !pathByte(n[i-1])) && (end >= len(n) || n[end] == '.' || n[end] == ':' || !pathByte(n[end])) {
				return true
			}
			from = i + 1
		}
	}
	for _, p := range c.Paths {
		for from := 0; from <= len(n); {
			i := strings.Index(n[from:], p)
			if i < 0 {
				break
			}
			i += from
			end := i + len(p)
			if (i == 0 || !pathByte(n[i-1])) && (end >= len(n) || !pathByte(n[end])) {
				return true
			}
			from = i + 1
		}
	}
	return false
}

func pathByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '.' || b == '-'
}

// buildFailed dice si alguna línea indica que la prueba no llegó a correr.
func buildFailed(lines []string) bool {
	for _, l := range lines {
		if strings.Contains(l, "[build failed]") || strings.Contains(l, "[setup failed]") {
			return true
		}
	}
	return false
}

// contractValidable dice si el repo puede validar el contrato con el último check.
func (e *Engine) contractValidable() bool {
	if e.Contract == nil {
		return false
	}
	return slices.ContainsFunc(e.Cfg.Check.Steps, func(s config.Step) bool { return e.Cfg.Check.IsTestStep(s.Name) })
}

// Pause marca la tarea para parar antes de quality.
func (e *Engine) Pause(ctx context.Context, id string) (Outcome, error) {
	return e.apply(ctx, id, flow.Event{Kind: flow.EvPause}, "")
}
