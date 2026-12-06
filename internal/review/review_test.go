package review

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"innobytes.tech/bflow/internal/guard"
)

var now = time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)

// R4: todas las formas de escribir una ruta caen en la misma ruta relativa.
func TestNormalize(t *testing.T) {
	cases := []struct {
		root, cwd, in string
		want          string
		ok            bool
	}{
		{"/repo", "/repo", "internal/a.go", "internal/a.go", true},
		{"/repo", "/repo/internal", "a.go", "internal/a.go", true},
		{"/repo", "/repo/internal", "./a.go", "internal/a.go", true},
		{"/repo", "/repo/internal", "../x/b.go", "x/b.go", true},
		{"/repo", "/", "/repo/x/y.go", "x/y.go", true},
		{"/repo", "/repo", "/etc/passwd", "", false},
		{"/repo", "/repo/internal", "../../outside.go", "", false},
		{"/repo", "/repo", "/repository/a.go", "", false}, // prefijo de texto, no carpeta
		{`C:\repo`, `C:\repo`, `internal\a.go`, "internal/a.go", true},
		{`C:\repo`, `C:\repo\internal`, `a.go`, "internal/a.go", true},
		{`C:\repo`, `C:\repo`, `C:\repo\x\y.go`, "x/y.go", true},
		{`C:\repo`, `C:\repo`, `c:\repo\x\y.go`, "x/y.go", true},
		{`C:\repo`, `C:\repo`, `C:/repo/x/y.go`, "x/y.go", true},
		{`C:\repo`, `C:\repo`, `/c/repo/x/y.go`, "x/y.go", true},
		{`C:\repo`, `C:\repo`, `D:\otro\a.go`, "", false},
		{`C:\repo`, `C:\repo`, `C:\Users\x\.claude\f.md`, "", false},
	}
	for _, c := range cases {
		got, ok := Normalize(c.root, c.cwd, c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("Normalize(%q, %q, %q) = %q, %v; quiero %q, %v", c.root, c.cwd, c.in, got, ok, c.want, c.ok)
		}
	}
}

// repoWith crea archivos pequeños y devuelve la raíz.
func repoWith(t *testing.T, files ...string) string {
	t.Helper()
	root := t.TempDir()
	for _, f := range files {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// R1, R2: un Read se guarda con su ruta relativa y de qué hook vino.
func TestFromActionRead(t *testing.T) {
	root := repoWith(t, "internal/a.go")
	abs := filepath.Join(root, "internal", "a.go")
	got := FromAction(guard.Action{Tool: guard.Read, Path: abs, Agent: "bflow-reviewer", Subagent: true}, root, root, true, now)
	if got.Tool != guard.Read || !slices.Equal(got.Paths, []string{"internal/a.go"}) || !got.ReadHook || got.Whole || !got.TS.Equal(now) {
		t.Errorf("Read: %+v", got)
	}
	if r := FromAction(guard.Action{Tool: guard.Read, Path: abs}, root, root, false, now); r.ReadHook {
		t.Errorf("sin --reads, ReadHook es false: %+v", r)
	}
	// Una lectura fuera del repo se guarda igual (R1: aunque no lea nada), sin ruta.
	out := FromAction(guard.Action{Tool: guard.Read, Path: filepath.Join(t.TempDir(), "otro.txt")}, root, root, true, now)
	if out.Tool != guard.Read || len(out.Paths) != 0 || !out.ReadHook {
		t.Errorf("fuera del repo: %+v", out)
	}
}

func TestFromActionBash(t *testing.T) {
	root := repoWith(t, "internal/a.go", "internal/b.go", "docs/guia.md")
	cases := []struct {
		cmd  string
		want []string // rutas leídas, ordenadas
	}{
		{"git diff main...HEAD -- internal/a.go", []string{"internal/a.go"}},
		{"git diff -- internal", []string{"internal"}},
		{"git diff -- docs internal/a.go", []string{"docs", "internal/a.go"}},
		{`git diff -- "internal/b.go"`, []string{"internal/b.go"}},
		{"git -C . --no-pager diff -- internal/a.go", []string{"internal/a.go"}},
		{"git -c core.pager=cat diff -- internal/a.go", []string{"internal/a.go"}},
		{"git show HEAD:internal/a.go", []string{"internal/a.go"}},
		{"git show HEAD -- internal/b.go", []string{"internal/b.go"}},
		{"git diff -- no/existe.go", []string{"no/existe.go"}},
		{"git diff --stat -- internal/a.go", nil},
		{"git diff --numstat -- internal/a.go", nil},
		{"git diff --shortstat -- internal/a.go", nil},
		{"git diff --name-only -- internal/a.go", nil},
		{"git diff --name-status -- internal/a.go", nil},
		{"git diff --dirstat -- internal", nil},
		{"git show HEAD", nil},
		{"cat internal/a.go", []string{"internal/a.go"}},
		{`type internal\a.go`, []string{"internal/a.go"}},
		{"Get-Content internal/a.go", []string{"internal/a.go"}},
		{"head -n 20 internal/a.go", []string{"internal/a.go"}},
		{"tail -20 internal/b.go", []string{"internal/b.go"}},
		{"sed -n 1,20p internal/a.go", []string{"internal/a.go"}},
		{"less internal/a.go", []string{"internal/a.go"}},
		{"more internal/a.go", []string{"internal/a.go"}},
		{"bat internal/a.go", []string{"internal/a.go"}},
		{"nl internal/a.go", []string{"internal/a.go"}},
		{"cat internal/a.go && git diff -- internal/b.go", []string{"internal/a.go", "internal/b.go"}},
		{"cat internal/a.go | head -5", []string{"internal/a.go"}},
		{"cat no/existe.go", nil},
		{"ls internal", nil},
		{"grep -n x internal/a.go", nil},
		{"go test ./...", nil},
	}
	for _, c := range cases {
		r := FromAction(guard.Action{Tool: guard.Bash, Command: c.cmd, Agent: "bflow-reviewer", Subagent: true}, root, root, true, now)
		got := slices.Clone(r.Paths)
		slices.Sort(got)
		if !slices.Equal(got, c.want) || r.Whole || r.Tool != guard.Bash || !r.ReadHook {
			t.Errorf("%q: paths %v whole=%v tool=%s; quiero %v", c.cmd, got, r.Whole, r.Tool, c.want)
		}
	}
}

// R3: solo un git diff (no git show) sin ruta cuenta como diff entero.
func TestFromActionGitWhole(t *testing.T) {
	root := repoWith(t, "internal/a.go")
	cases := map[string]bool{
		"git diff":                                true,
		"git diff main...HEAD":                    true,
		"git diff origin/main...HEAD --":          true,
		"git --no-pager diff":                     true,
		"git -C . diff HEAD~1":                    true,
		"git diff --stat":                         false,
		"git diff --name-only main...HEAD":        false,
		"git diff HEAD~1 --numstat":               false,
		"git diff -- internal/a.go":               false,
		"git show HEAD":                           false,
		"git show --stat HEAD":                    false,
		"git log -p":                              false,
		"go vet ./... && git diff main...HEAD":    true,
		"echo git diff":                           false,
		"git status":                              false,
		"git diff --shortstat && git diff --stat": false,
	}
	for cmd, whole := range cases {
		r := FromAction(guard.Action{Tool: guard.Bash, Command: cmd}, root, root, true, now)
		if r.Whole != whole {
			t.Errorf("%q: Whole = %v, quiero %v", cmd, r.Whole, whole)
		}
	}
}

func TestParseReadsSkipsBadLines(t *testing.T) {
	in := `{"ts":"2026-10-01T09:00:00Z","tool":"read","paths":["internal/a.go"],"read_hook":true}
esto no es json
{"ts":"2026-10-01T09:01:00Z","tool":"bash","whole":true,"read_hook":true}

{"ts":
{"ts":"2026-10-01T09:02:00Z","tool":"bash","paths":["docs"],"read_hook":false}
`
	got := ParseReads(strings.NewReader(in))
	if len(got) != 3 {
		t.Fatalf("tres líneas válidas, hay %d: %+v", len(got), got)
	}
	if got[0].Tool != guard.Read || !slices.Equal(got[0].Paths, []string{"internal/a.go"}) || !got[0].ReadHook {
		t.Errorf("primera: %+v", got[0])
	}
	if !got[1].Whole || got[2].ReadHook || !slices.Equal(got[2].Paths, []string{"docs"}) {
		t.Errorf("resto: %+v", got[1:])
	}
	if len(ParseReads(strings.NewReader(""))) != 0 {
		t.Error("vacío no da lecturas")
	}
}

func TestIsDoc(t *testing.T) {
	for p, want := range map[string]bool{"README.md": true, "a/b.mdx": true, "x.rst": true, "n.txt": true, "g.adoc": true,
		"docs/diagrama.png": true, "docs/a/b.go": true, "internal/a.go": false, "adapters/docs.js": false, "mydocs/a.go": false} {
		if IsDoc(p) != want {
			t.Errorf("IsDoc(%q) = %v", p, !want)
		}
	}
}

const reviewMap = "# Review-map\n\n" +
	"## 🔴 Mirar primero\n" +
	"- `internal/a.go:12`, `internal/b.go#L3-L9`: razón uno\n" +
	"  - caminos: sin ramas nuevas\n" +
	"- `internal/a.go` otra vez, sin duplicar\n" +
	"* `internal/c.go` texto\n" +
	"1. `d/e.go`: numerada\n" +
	"- `p/x.go` `p/y.go`: dos rutas separadas por espacio\n" +
	"- Esta viñeta no empieza con una ruta y es larga larga larga larga larga larga larga larga larga larga larga larga fin\n" +
	"  - `internal/sub.go` anidada: no cuenta\n" +
	"### Detalle\n" +
	"- `z/dentro.go`: un subencabezado sigue dentro de la sección\n" +
	"## 🟡 Revisar\n" +
	"- `x/amarillo.go`\n" +
	"## docs\n" +
	"- `README.md`: tabla de comandos\n" +
	"- `docs/guia.md`\n" +
	"## Otra\n" +
	"- `no/cuenta.md`\n"

func TestParseMap(t *testing.T) {
	m := ParseMap(reviewMap)
	wantRed := []string{"internal/a.go", "internal/b.go", "internal/c.go", "d/e.go", "p/x.go", "p/y.go", "z/dentro.go"}
	if !slices.Equal(m.Red, wantRed) {
		t.Errorf("Red = %v, quiero %v", m.Red, wantRed)
	}
	if len(m.RedNoPath) != 1 || !strings.HasPrefix(m.RedNoPath[0], "Esta viñeta no empieza") || len([]rune(m.RedNoPath[0])) != 80 {
		t.Errorf("RedNoPath = %q (80 runas)", m.RedNoPath)
	}
	if !m.HasDocs || !slices.Equal(m.Docs, []string{"README.md", "docs/guia.md"}) {
		t.Errorf("Docs = %v has=%v", m.Docs, m.HasDocs)
	}

	none := ParseMap("# Review-map\n## 🔴 Primero\n- `a.go`\n## 🟡 Luego\n- `b.go`\n")
	if none.HasDocs || len(none.Docs) != 0 || !slices.Equal(none.Red, []string{"a.go"}) {
		t.Errorf("sin Docs: %+v", none)
	}
	empty := ParseMap("## Docs\n\nsolo texto, sin viñetas\n")
	if !empty.HasDocs || len(empty.Docs) != 0 {
		t.Errorf("Docs vacía existe pero sin rutas: %+v", empty)
	}
	if m := ParseMap(""); m.HasDocs || len(m.Red) != 0 || len(m.RedNoPath) != 0 {
		t.Errorf("vacío: %+v", m)
	}
}

func isTest(p string) bool { return strings.HasSuffix(p, "_test.go") }

func rd(paths ...string) Read { return Read{TS: now, Tool: guard.Read, Paths: paths, ReadHook: true} }

func TestMeasure(t *testing.T) {
	diff := []string{"internal/a.go", "internal/b.go", "internal/c_test.go", "docs/g.md"}
	reads := []Read{rd("internal/a.go"), {TS: now, Tool: guard.Bash, Paths: []string{"docs"}, ReadHook: true}}
	c := Measure(diff, 300, reads, []string{"internal/a.go", "internal/b.go", "gone/x.go"}, isTest, nil)
	if !c.Measured || c.Total != 4 || c.Read != 2 || c.Whole {
		t.Errorf("conteo: %+v", c)
	}
	if !slices.Equal(c.Unread, []string{"internal/b.go"}) || c.UnreadOther != 1 {
		t.Errorf("Unread = %v, UnreadOther = %d (la prueba sin leer no se lista)", c.Unread, c.UnreadOther)
	}
	if !slices.Equal(c.RedMissing, []string{"internal/b.go"}) || !slices.Equal(c.RedOutside, []string{"gone/x.go"}) {
		t.Errorf("rojas: missing %v outside %v", c.RedMissing, c.RedOutside)
	}
	lines := c.Lines()
	if len(lines) == 0 || lines[0] != "el reviewer leyó 2 de 4 archivos del diff" {
		t.Fatalf("Lines[0]: %q", lines)
	}
	all := strings.Join(lines, "\n")
	if !strings.Contains(all, "internal/b.go") || !strings.Contains(all, "gone/x.go") || !strings.Contains(all, "fuera del diff") || strings.Contains(all, "c_test.go") {
		t.Errorf("Lines: %q", all)
	}

	// Una carpeta cubre solo lo que contiene: "internal/a" no es "internal/ab.go".
	if c := Measure([]string{"internal/ab.go"}, 10, []Read{rd("internal/a")}, nil, isTest, nil); c.Read != 0 {
		t.Errorf("prefijo de texto no es carpeta: %+v", c)
	}

	// Lines lista como máximo 20 no leídos y dice cuántos más hay.
	var many []string
	for i := 0; i < 25; i++ {
		many = append(many, fmt.Sprintf("pkg/f%02d.go", i))
	}
	big := Measure(many, 100, []Read{rd("otra/cosa.go")}, nil, isTest, nil)
	if len(big.Unread) != 25 {
		t.Errorf("Unread guarda todos: %d", len(big.Unread))
	}
	text := strings.Join(big.Lines(), "\n")
	if !strings.Contains(text, "pkg/f19.go") || strings.Contains(text, "pkg/f20.go") || !strings.Contains(text, "y 5 más") {
		t.Errorf("tope de 20 y 'y 5 más':\n%s", text)
	}
}

func TestMeasureWholeDiffLimit(t *testing.T) {
	diff := []string{"a.go", "b.go", "c.go"}
	whole := []Read{{TS: now, Tool: guard.Bash, Whole: true, ReadHook: true}}
	c := Measure(diff, WholeDiffMax-1, whole, []string{"a.go"}, isTest, nil)
	if !c.Measured || c.Read != 3 || !c.Whole || len(c.Unread) != 0 || len(c.RedMissing) != 0 {
		t.Errorf("con %d líneas un diff entero cubre todo: %+v", WholeDiffMax-1, c)
	}
	c = Measure(diff, WholeDiffMax, whole, []string{"a.go"}, isTest, nil)
	if !c.Measured || c.Read != 0 || c.Whole || len(c.Unread) != 3 || !slices.Equal(c.RedMissing, []string{"a.go"}) {
		t.Errorf("con %d líneas ya no cubre nada: %+v", WholeDiffMax, c)
	}
}

func TestMeasureDirsRespectLimit(t *testing.T) {
	diff := []string{"internal/a.go", "b.go"}
	rd := func(p string) []Read {
		return []Read{{TS: now, Tool: guard.Bash, Paths: []string{p}, ReadHook: true}}
	}
	for _, p := range []string{".", "internal"} {
		c := Measure(diff, WholeDiffMax-1, rd(p), []string{"internal/a.go"}, isTest, nil)
		if c.Read == 0 || len(c.RedMissing) != 0 {
			t.Errorf("ruta %q bajo el tope cubre: %+v", p, c)
		}
		c = Measure(diff, WholeDiffMax, rd(p), []string{"internal/a.go"}, isTest, nil)
		if c.Read != 0 || !slices.Equal(c.RedMissing, []string{"internal/a.go"}) {
			t.Errorf("ruta %q en el tope no cubre: %+v", p, c)
		}
	}
	c := Measure(diff, 5000, rd("internal/a.go"), nil, isTest, nil)
	if c.Read != 1 {
		t.Errorf("ruta exacta cubre sobre el tope: %+v", c)
	}
}

func TestMeasureUnmeasured(t *testing.T) {
	diff := []string{"a.go", "b.go"}
	for name, reads := range map[string][]Read{
		"sin lecturas": nil,
		"sin hook":     {{TS: now, Tool: guard.Bash, Paths: []string{"a.go"}, ReadHook: false}},
	} {
		c := Measure(diff, 10, reads, []string{"a.go", "gone.go"}, isTest, nil)
		if c.Measured || c.Read != 0 || len(c.RedMissing) != 0 {
			t.Errorf("%s: %+v", name, c)
		}
		if l := c.Lines(); len(l) != 1 || l[0] != "cobertura del reviewer: no medida" {
			t.Errorf("%s: Lines = %q", name, l)
		}
	}
}

func TestDocsPending(t *testing.T) {
	listed := []string{"README.md", "docs/guia.md", "CHANGELOG.md"}
	diff := []string{"README.md", "internal/a.go"}
	report := "# Docs\n" +
		"- `docs/guia.md`: sin cambio: la guía no habla de esto\n" +
		"- `CHANGELOG.md`: sin cambio:   \n"
	if got := DocsPending(listed, diff, report); !slices.Equal(got, []string{"CHANGELOG.md"}) {
		t.Errorf("motivo vacío no vale: %v", got)
	}
	if got := DocsPending(listed, diff, ""); !slices.Equal(got, []string{"docs/guia.md", "CHANGELOG.md"}) {
		t.Errorf("sin reports/docs.md faltan las que no cambiaron: %v", got)
	}
	ok := report + "- `CHANGELOG.md`: sin cambio: no hay API nueva\n"
	if got := DocsPending(listed, diff, ok); len(got) != 0 {
		t.Errorf("todo cumplido: %v", got)
	}
	if got := DocsPending(nil, diff, ""); len(got) != 0 {
		t.Errorf("sin rutas listadas no aplica: %v", got)
	}
	if got := DocsPending([]string{"docs/guia.md"}, diff, "- `docs/otra.md`: sin cambio: x\n"); !slices.Equal(got, []string{"docs/guia.md"}) {
		t.Errorf("el motivo es de otra ruta: %v", got)
	}
}

// R4: solo los lockfiles de la lista fija son generados.
func TestIsGenerated(t *testing.T) {
	yes := []string{"go.sum", "sub/go.sum", "go.work.sum", "package-lock.json", "web/package-lock.json", "npm-shrinkwrap.json",
		"pnpm-lock.yaml", "bun.lockb", "Cargo.lock", "poetry.lock", "a/b/Gemfile.lock"}
	no := []string{"go.mod", "package.json", "internal/a.go", "lock.go", "locks/a.go", "docs/lock", "pnpm-lock.yml"}
	for _, p := range yes {
		if !IsGenerated(p) {
			t.Errorf("%q es un lockfile", p)
		}
	}
	for _, p := range no {
		if IsGenerated(p) {
			t.Errorf("%q no es un lockfile", p)
		}
	}
}

// R4: docs, specs/ y lockfiles son exentos; el código y las pruebas no.
func TestExempt(t *testing.T) {
	for _, p := range []string{"README.md", "docs/guia.md", "specs/GH-1-x/spec.md", "specs/a.go", "go.sum", "web/package-lock.json"} {
		if !Exempt(p) {
			t.Errorf("%q es exento", p)
		}
	}
	for _, p := range []string{"internal/a.go", "internal/a_test.go", "myspecs/a.go", "internal/specs/a.go", "go.mod"} {
		if Exempt(p) {
			t.Errorf("%q no es exento", p)
		}
	}
}

// R1, R3, R4, R5, R6: Pending son el código y las pruebas sin abrir que no son exentos ni binarios.
func TestMeasurePending(t *testing.T) {
	diff := []string{"internal/a.go", "internal/b.go", "internal/c.go", "internal/c_test.go", "docs/g.md", "specs/X/spec.md", "go.sum", "img/logo.png", "internal/d_test.go"}
	reads := []Read{rd("internal/a.go", "internal/d_test.go")}
	c := Measure(diff, 300, reads, []string{"internal/b.go"}, isTest, []string{"img/logo.png"})
	if !slices.Equal(c.Pending, []string{"internal/c.go", "internal/c_test.go"}) {
		t.Errorf("Pending = %v; quiero c.go y c_test.go en orden del diff (b.go va en RedMissing, no se repite)", c.Pending)
	}
	if !slices.Equal(c.RedMissing, []string{"internal/b.go"}) || !slices.Equal(c.Unread, []string{"internal/b.go", "internal/c.go", "go.sum", "img/logo.png"}) || c.UnreadOther != 3 {
		t.Errorf("lo existente no cambia: red %v unread %v other %d", c.RedMissing, c.Unread, c.UnreadOther)
	}
	if c.DiffLines != 300 {
		t.Errorf("DiffLines = %d", c.DiffLines)
	}
	// Sin 🔴, b.go también es pendiente.
	if c := Measure(diff, 300, reads, nil, isTest, []string{"img/logo.png"}); !slices.Equal(c.Pending, []string{"internal/b.go", "internal/c.go", "internal/c_test.go"}) {
		t.Errorf("sin 🔴: %v", c.Pending)
	}
	// Un git diff entero cubre todo con menos de WholeDiffMax; con más, no.
	whole := []Read{{TS: now, Tool: guard.Bash, Whole: true, ReadHook: true}}
	if c := Measure(diff, WholeDiffMax-1, whole, nil, isTest, nil); len(c.Pending) != 0 {
		t.Errorf("diff entero y chico: %v", c.Pending)
	}
	if c := Measure(diff, WholeDiffMax, whole, nil, isTest, []string{"img/logo.png"}); len(c.Pending) != 5 {
		t.Errorf("con %d líneas el diff entero no cubre: %v", WholeDiffMax, c.Pending)
	}
	// Sin medir no hay pendientes.
	if c := Measure(diff, 300, nil, nil, isTest, nil); c.Measured || len(c.Pending) != 0 {
		t.Errorf("sin medir: %+v", c)
	}
}

// R7: lo que va después de -- cuenta como leído aunque el archivo ya no exista.
func TestFromActionGitDeleted(t *testing.T) {
	root := repoWith(t, "internal/a.go")
	cases := []struct {
		cmd  string
		want []string
	}{
		{"git diff origin/main...HEAD -- internal/borrado.go", []string{"internal/borrado.go"}},
		{"git show HEAD -- internal/borrado.go internal/a.go", []string{"internal/borrado.go", "internal/a.go"}},
		{"git diff -- no/existe/", []string{"no/existe"}},
		{"git diff -- ../../fuera.go", nil},
	}
	for _, c := range cases {
		r := FromAction(guard.Action{Tool: guard.Bash, Command: c.cmd}, root, root, true, now)
		if !slices.Equal(r.Paths, c.want) || r.Whole {
			t.Errorf("%q: paths %v whole=%v; quiero %v", c.cmd, r.Paths, r.Whole, c.want)
		}
	}
	// Antes del -- sigue pidiendo que exista.
	r := FromAction(guard.Action{Tool: guard.Bash, Command: "git diff internal/borrado.go"}, root, root, true, now)
	if len(r.Paths) != 0 {
		t.Errorf("sin --, una ruta inexistente no cuenta: %v", r.Paths)
	}
}

func TestParseMapRedNoExits(t *testing.T) {
	md := "## 🔴 Primero\n" +
		"- `a.go`: con sub-viñeta\n  - caminos: a.go:3 return limpia\n" +
		"- `b.go`: misma línea, Caminos: ok\n" +
		"- `c.go`: sin nada\n" +
		"- `d.go`: continuación\n  más texto\n  CAMINOS : d.go:9\n" +
		"- `e.go`: sin caminos aquí\n  - nota\n" +
		"## 🟡 Luego\n- `f.go`\n"
	m := ParseMap(md)
	want := []string{"`c.go`: sin nada", "`e.go`: sin caminos aquí"}
	if !slices.Equal(m.RedNoExits, want) {
		t.Errorf("RedNoExits = %q, quiero %q", m.RedNoExits, want)
	}
	if got := ParseMap("## 🟡 Luego\n- `f.go`\n"); len(got.RedNoExits) != 0 {
		t.Errorf("sin 🔴: %q", got.RedNoExits)
	}
	if got := ParseMap(reviewMap); len(got.RedNoExits) == 0 {
		t.Errorf("las demás viñetas de reviewMap no traen caminos")
	}
	long := ParseMap("## 🔴 X\n- " + strings.Repeat("ñ", 100) + "\n")
	if len(long.RedNoExits) != 1 || len([]rune(long.RedNoExits[0])) != 80 {
		t.Errorf("recorte: %q", long.RedNoExits)
	}
}

// R1: un caminos: vacío o de relleno cuenta como ausente.
func TestParseMapRedNoExitsFiller(t *testing.T) {
	for _, c := range []string{"caminos:", "caminos: ninguno", "caminos: N/A.", "caminos: -", "caminos: …", "CAMINOS: Ninguna", "caminos: ..."} {
		m := ParseMap("## 🔴 X\n- `a.go`: algo\n  - " + c + "\n")
		if len(m.RedNoExits) != 1 {
			t.Errorf("%q debe quedar en RedNoExits: %q", c, m.RedNoExits)
		}
	}
}

// R2 y R3: texto real pasa; basta un caminos: válido en el bloque.
func TestParseMapRedNoExitsConcrete(t *testing.T) {
	for _, c := range []string{
		"caminos: review.go:297-380 flush … reinicia cur/curOK en todas las salidas",
		"caminos: region=false -> sin warn; rechazo anterior al mtime se salta sin estado",
		"caminos: sin ramas nuevas, el diff solo agrega windowsHide:true",
		"caminos: a.go:3 return limpia",
	} {
		if m := ParseMap("## 🔴 X\n- `a.go`: algo\n  - " + c + "\n"); len(m.RedNoExits) != 0 {
			t.Errorf("%q no debe rechazarse: %q", c, m.RedNoExits)
		}
	}
	if m := ParseMap("## 🔴 X\n- `a.go`: algo\n  - caminos: ninguno\n  - caminos: a.go:9 devuelve error\n"); len(m.RedNoExits) != 0 {
		t.Errorf("basta uno válido: %q", m.RedNoExits)
	}
}

func TestPublicTouched(t *testing.T) {
	pats := []string{"internal/cli/", "cmd/*.go", "bflow.yaml", "*.json", "!*_test.go", "!internal/cli/gen/"}
	diff := []string{
		"internal/cli/a.go", `internal\cli\sub\b.go`, "internal/cli/a_test.go", "internal/cli/gen/z.go",
		"cmd/main.go", "cmd/deep/main.go", "bflow.yaml", "docs/x.json", "internal/other/c.go",
	}
	got := PublicTouched(diff, pats)
	want := []string{"internal/cli/a.go", "internal/cli/sub/b.go", "cmd/main.go", "bflow.yaml", "docs/x.json"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if len(PublicTouched(diff, nil)) != 0 {
		t.Error("sin patrones no hay rutas públicas")
	}
}

func TestParseMapEnglishMarkers(t *testing.T) {
	md := "# Review-map\n\n## 🔴 Look first\n- `a.go`: logic\n  - paths: a.go:10 error branch\n- `b.go`: empty\n  - paths: none\n\n## Product questions\n- What happens if empty?\n  - Returns 400\n  - Currently implemented as 500\n  code responds: Returns 400 (a.go:10)\n\n## Docs\n- `README.md`\n"
	m := ParseMap(md)
	if len(m.RedNoExits) != 1 || !strings.Contains(m.RedNoExits[0], "b.go") {
		t.Errorf("RedNoExits = %v", m.RedNoExits)
	}
	if len(m.QuestionTells) != 1 || !strings.Contains(m.QuestionTells[0], "Currently implemented") {
		t.Errorf("QuestionTells = %v", m.QuestionTells)
	}
	if !m.HasDocs {
		t.Error("HasDocs should be true")
	}
	if pending := DocsPending([]string{"README.md", "CHANGELOG.md"}, nil, "- `README.md`: no change: internal only\n"); !slices.Equal(pending, []string{"CHANGELOG.md"}) {
		t.Errorf("DocsPending = %v", pending)
	}
}
