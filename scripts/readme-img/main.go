// Command readme-img genera las imágenes SVG del README en docs/img/.
//
// Uso (desde la raíz del repo): go run ./scripts/readme-img [-bflow bflow] [-out docs/img]
//
// Escribe un juego por idioma (docs/img/es y docs/img/en). El banner se lee
// de internal/cli/banner.go y se dibuja celda por celda con rectángulos, sin
// fuentes; los carriles salen de flow.DefaultConfig, la terminal de
// terminal.json (salida real de `bflow status <ID> --json` en la gate plan,
// recortada) y las métricas de `bflow stats --json`.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"innobytes.tech/bflow/internal/flow"
)

const (
	bg      = "#0d1117"
	fg      = "#e6edf3"
	dim     = "#8b949e"
	colFrom = "#1B2CF2"
	colTo   = "#38B6FF"
	font    = "ui-monospace,SFMono-Regular,Menlo,Consolas,monospace"
)

func main() {
	bin := "bflow"
	out := filepath.Join("docs", "img")
	for i := 1; i+1 < len(os.Args); i += 2 {
		switch os.Args[i] {
		case "-bflow":
			bin = os.Args[i+1]
		case "-out":
			out = os.Args[i+1]
		}
	}
	if err := run(bin, out); err != nil {
		fmt.Fprintln(os.Stderr, "readme-img:", err)
		os.Exit(1)
	}
}

type lang struct {
	dir                                         string
	lanesTitle, termTitle                       string
	metTitle, metSub, metOnlyDone               string
	total, agent, human, tokens, withRejections string
	tasksWord                                   string
}

var langs = []lang{
	{"es", "Carriles y fases", "Salida de bflow en la gate plan",
		"bflow construyendo bflow", "mediana por tarea", "solo tareas en done",
		"Tiempo total", "Agente", "Persona", "Tokens nuevos por tarea", "Tareas con rechazos o rondas", "tareas"},
	{"en", "Lanes and phases", "bflow output at the plan gate",
		"bflow building bflow", "median per task", "done tasks only",
		"Total time", "Agent", "Human", "New tokens per task", "Tasks with rejections or rounds", "tasks"},
}

func run(bin, out string) error {
	logo, word, err := bannerRows(filepath.Join("internal", "cli", "banner.go"))
	if err != nil {
		return err
	}
	term, err := os.ReadFile(filepath.Join("scripts", "readme-img", "terminal.json"))
	if err != nil {
		return err
	}
	stats, err := exec.Command(bin, "stats", "--json").Output()
	if err != nil {
		return fmt.Errorf("bflow stats --json: %w", err)
	}
	m, err := computeMetrics(stats)
	if err != nil {
		return err
	}
	for _, l := range langs {
		termSVG, err := terminalSVG(term, l.termTitle)
		if err != nil {
			return err
		}
		files := map[string]string{
			"banner.svg":   bannerSVG(logo, word),
			"carriles.svg": lanesSVG(flow.DefaultConfig(), l),
			"terminal.svg": termSVG,
			"metricas.svg": metricsSVG(m, l, m.Date),
		}
		dir := filepath.Join(out, l.dir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		for name, body := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func esc(s string) string { return html.EscapeString(s) }

func svgOpen(w, h int, title string) string {
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`+"\n"+
		`<rect width="%d" height="%d" rx="10" fill="%s"/>`+"\n", w, h, w, h, esc(title), w, h, bg)
}

// bannerRows lee bannerLogo y bannerWord de banner.go: ahí manda el banner.
func bannerRows(path string) (logo, word []string, err error) {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return nil, nil, err
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, sp := range g.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 {
				continue
			}
			if n := vs.Names[0].Name; n != "bannerLogo" && n != "bannerWord" {
				continue
			}
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			var rows []string
			for _, e := range lit.Elts {
				bl, ok := e.(*ast.BasicLit)
				if !ok {
					rows = nil
					break
				}
				s, err := strconv.Unquote(bl.Value)
				if err != nil {
					return nil, nil, err
				}
				rows = append(rows, s)
			}
			switch vs.Names[0].Name {
			case "bannerLogo":
				logo = rows
			case "bannerWord":
				word = rows
			}
		}
	}
	if len(logo) == 0 || len(logo) != len(word) {
		return nil, nil, fmt.Errorf("%s: no encontré bannerLogo y bannerWord", path)
	}
	return logo, word, nil
}

// bannerSVG dibuja cada carácter del banner como una celda de 10x20, igual
// que el PixelBanner del sitio: bloques llenos, puntos, estelas y líneas
// dobles del contorno, todo con rectángulos y trazos (sin texto).
func bannerSVG(logo, word []string) string {
	const W, H = 10.0, 20.0
	rows := make([][]rune, len(word))
	cols := 0
	for i := range word {
		rows[i] = []rune(logo[i] + word[i])
		cols = max(cols, len(rows[i]))
	}
	w, h := float64(cols)*W, float64(len(rows))*H
	a, bb, t, u := W*0.35, W*0.65, H*0.4, H*0.6
	box := map[rune]func(x, y float64) string{
		'═': func(x, y float64) string { return fmt.Sprintf("M%g %gH%gM%g %gH%g", x, y+t, x+W, x, y+u, x+W) },
		'║': func(x, y float64) string { return fmt.Sprintf("M%g %gV%gM%g %gV%g", x+a, y, y+H, x+bb, y, y+H) },
		'╔': func(x, y float64) string {
			return fmt.Sprintf("M%g %gH%gV%gM%g %gH%gV%g", x+W, y+t, x+a, y+H, x+W, y+u, x+bb, y+H)
		},
		'╗': func(x, y float64) string {
			return fmt.Sprintf("M%g %gH%gV%gM%g %gH%gV%g", x, y+t, x+bb, y+H, x, y+u, x+a, y+H)
		},
		'╚': func(x, y float64) string {
			return fmt.Sprintf("M%g %gV%gH%gM%g %gV%gH%g", x+a, y, y+u, x+W, x+bb, y, y+t, x+W)
		},
		'╝': func(x, y float64) string {
			return fmt.Sprintf("M%g %gV%gH%gM%g %gV%gH%g", x+bb, y, y+u, x, x+a, y, y+t, x)
		},
	}
	var trails, dots, blocks, lines strings.Builder
	for r, row := range rows {
		y := float64(r) * H
		run := -1
		flush := func(end int) {
			fmt.Fprintf(&trails, `<rect x="%g" y="%g" width="%g" height="%g"/>`+"\n", float64(run)*W, y+H*0.42, float64(end-run)*W, H*0.16)
			run = -1
		}
		for c, ch := range row {
			x := float64(c) * W
			switch {
			case ch == '█':
				fmt.Fprintf(&blocks, `<rect x="%g" y="%g" width="%g" height="%g"/>`+"\n", x, y, W+0.4, H+0.4)
			case ch == '•':
				fmt.Fprintf(&dots, `<rect x="%g" y="%g" width="%g" height="%g"/>`+"\n", x+W*0.3, y+H*0.4, W*0.4, H*0.2)
			case box[ch] != nil:
				lines.WriteString(box[ch](x, y))
			}
			if ch == '━' && run < 0 {
				run = c
			}
			if ch != '━' && run >= 0 {
				flush(c)
			}
		}
		if run >= 0 {
			flush(len(row))
		}
	}
	pad := 24.0
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g" viewBox="%g %g %g %g" role="img" aria-label="bflow" shape-rendering="crispEdges">`+"\n",
		w+2*pad, h+2*pad, -pad, -pad, w+2*pad, h+2*pad)
	fmt.Fprintf(&b, `<rect x="%g" y="%g" width="%g" height="%g" rx="10" fill="%s"/>`+"\n", -pad, -pad, w+2*pad, h+2*pad, bg)
	fmt.Fprintf(&b, `<defs><linearGradient id="g" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="%g" y2="0"><stop offset="0" stop-color="#3346ff"/><stop offset="1" stop-color="#1e9be6"/></linearGradient></defs>`+"\n", w)
	b.WriteString(`<g fill="url(#g)">` + "\n" + trails.String() + dots.String() + blocks.String() + "</g>\n")
	fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="url(#g)" stroke-width="1.1" stroke-linecap="square"/>`+"\n", lines.String())
	b.WriteString("</svg>\n")
	return b.String()
}

func lanesSVG(cfg flow.Config, l lang) string {
	order := flow.LaneOrder(cfg)
	const left, top, rowH, boxW, boxH, gap = 30, 70, 56, 112, 28, 10
	maxN := 0
	for _, l := range order {
		maxN = max(maxN, len(cfg.Lanes[l]))
	}
	w, h := left+90+maxN*(boxW+gap)+20, top+len(order)*rowH+10
	var b strings.Builder
	b.WriteString(svgOpen(w, h, l.lanesTitle))
	fmt.Fprintf(&b, `<g font-family="%s" font-size="13">`+"\n", font)
	fmt.Fprintf(&b, `<text x="%d" y="38" font-size="18" font-weight="bold" fill="%s">%s</text>`+"\n", left, fg, esc(l.lanesTitle))
	for i, ln := range order {
		y := top + i*rowH
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-weight="bold" fill="%s">%s</text>`+"\n", left, y+19, colTo, esc(string(ln)))
		for j, p := range cfg.Lanes[ln] {
			x := left + 90 + j*(boxW+gap)
			fill := "#161b22"
			if p == flow.Done {
				fill = colFrom
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="6" fill="%s" stroke="%s"/>`+"\n", x, y, boxW, boxH, fill, colTo)
			fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" fill="%s">%s</text>`+"\n", x+boxW/2, y+19, fg, esc(string(p)))
		}
	}
	b.WriteString("</g>\n</svg>\n")
	return b.String()
}

// trimmedKeys son campos de data.task que solo aportan ruido a la imagen
// (marcas de tiempo y estado interno); el resto del JSON queda tal cual.
var trimmedKeys = []string{"since", "waiting_since", "started", "turn", "waiting"}

// terminalSVG muestra la salida real de `bflow status <ID> --json` guardada
// en terminal.json, con los campos de trimmedKeys quitados y el JSON con sangría.
func terminalSVG(raw []byte, title string) (string, error) {
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", fmt.Errorf("terminal.json: %w", err)
	}
	data, _ := m["data"].(map[string]any)
	task, _ := data["task"].(map[string]any)
	next, _ := m["next"].(map[string]any)
	if task == nil || next == nil || next["action"] != "ask" {
		return "", fmt.Errorf("terminal.json: se esperaba data.task y un next ask")
	}
	id, _ := task["id"].(string)
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, raw, "", "  "); err != nil {
		return "", err
	}
	src := dropKeys(strings.Split(strings.TrimRight(pretty.String(), "\n"), "\n"), trimmedKeys)
	type line struct{ text, color string }
	lines := []line{{"$ bflow status " + id + " --json", dim}}
	for _, l := range src {
		for _, w := range wrapJSON(l, 100) {
			lines = append(lines, line{w, fg})
		}
	}
	const cw, lh = 8, 20
	cols := 0
	for _, l := range lines {
		cols = max(cols, len([]rune(l.text)))
	}
	w, h := cols*cw+60, len(lines)*lh+40
	var b strings.Builder
	b.WriteString(svgOpen(w, h, title))
	fmt.Fprintf(&b, `<g font-family="%s" font-size="13" xml:space="preserve">`+"\n", font)
	for i, l := range lines {
		fmt.Fprintf(&b, `<text x="30" y="%d" fill="%s">%s</text>`+"\n", 32+i*lh, l.color, esc(l.text))
	}
	b.WriteString("</g>\n</svg>\n")
	return b.String(), nil
}

// dropKeys quita las líneas de un JSON con sangría cuya clave está en keys
// (valores escalares en una línea) y arregla la coma del elemento anterior si
// el quitado era el último.
func dropKeys(lines, keys []string) []string {
	var out []string
	for _, l := range lines {
		drop := false
		for _, k := range keys {
			if strings.HasPrefix(strings.TrimSpace(l), `"`+k+`":`) {
				drop = true
			}
		}
		if drop {
			continue
		}
		if t := strings.TrimSpace(l); (strings.HasPrefix(t, "}") || strings.HasPrefix(t, "]")) && len(out) > 0 {
			out[len(out)-1] = strings.TrimSuffix(out[len(out)-1], ",")
		}
		out = append(out, l)
	}
	return out
}

// wrapJSON parte una línea larga por palabras, conservando la sangría y
// sumando dos espacios a las continuaciones.
func wrapJSON(s string, n int) []string {
	if len([]rune(s)) <= n {
		return []string{s}
	}
	indent := s[:len(s)-len(strings.TrimLeft(s, " "))]
	var out []string
	cur := ""
	for _, w := range strings.Fields(s) {
		if cur != "" && len([]rune(cur))+1+len([]rune(w)) > n {
			out = append(out, cur)
			cur = ""
		}
		switch {
		case cur != "":
			cur += " " + w
		case len(out) == 0:
			cur = indent + w
		default:
			cur = indent + "  " + w
		}
	}
	return append(out, cur)
}

type metrics struct {
	Tasks                     int
	TotalNs, AgentNs, HumanNs int64
	NewTokens                 int64
	WithRejections            int
	// Date es el día de la última tarea done que entra en las medianas; vacío sin tareas.
	Date string
}

type statsOut struct {
	Data struct {
		Tasks []struct {
			Phase      string    `json:"phase"`
			DoneAt     time.Time `json:"done_at"`
			AgentNs    int64     `json:"agent_ns"`
			HumanNs    int64     `json:"human_ns"`
			TotalNs    int64     `json:"total_ns"`
			Rejections int       `json:"rejections"`
			Rounds     int       `json:"rounds"`
			Tokens     struct {
				Input      int64 `json:"input"`
				Output     int64 `json:"output"`
				CacheWrite int64 `json:"cache_write"`
			} `json:"tokens"`
		} `json:"tasks"`
	} `json:"data"`
}

// computeMetrics saca medianas de las tareas en done; los tokens nuevos son
// entrada, salida y escritura de caché, como en bflow stats. Sin tareas en
// done devuelve ceros, no un error.
func computeMetrics(raw []byte) (metrics, error) {
	var s statsOut
	if err := json.Unmarshal(raw, &s); err != nil {
		return metrics{}, fmt.Errorf("stats: %w", err)
	}
	var total, agent, human, tok []int64
	var m metrics
	var latest time.Time
	for _, t := range s.Data.Tasks {
		if t.Phase != "done" {
			continue
		}
		if t.DoneAt.After(latest) {
			latest = t.DoneAt
		}
		total = append(total, t.TotalNs)
		agent = append(agent, t.AgentNs)
		human = append(human, t.HumanNs)
		tok = append(tok, t.Tokens.Input+t.Tokens.Output+t.Tokens.CacheWrite)
		if t.Rejections > 0 || t.Rounds > 0 {
			m.WithRejections++
		}
	}
	if len(total) == 0 {
		return m, nil
	}
	if !latest.IsZero() {
		m.Date = latest.UTC().Format("2006-01-02")
	}
	m.Tasks, m.TotalNs, m.AgentNs, m.HumanNs, m.NewTokens = len(total), median(total), median(agent), median(human), median(tok)
	return m, nil
}

func median(v []int64) int64 {
	v = slices.Clone(v)
	slices.Sort(v)
	n := len(v)
	if n%2 == 1 {
		return v[n/2]
	}
	return (v[n/2-1] + v[n/2]) / 2
}

func metricsSVG(m metrics, l lang, date string) string {
	const left, barMax = 30, 340
	rows := []struct {
		label string
		ns    int64
		color string
	}{
		{l.total, m.TotalNs, "#6e7681"},
		{l.agent, m.AgentNs, colFrom},
		{l.human, m.HumanNs, colTo},
	}
	top := max(m.TotalNs, m.AgentNs, m.HumanNs, 1)
	w, h := 640, 290
	var b strings.Builder
	b.WriteString(svgOpen(w, h, l.metTitle))
	fmt.Fprintf(&b, `<g font-family="%s" font-size="13">`+"\n", font)
	fmt.Fprintf(&b, `<text x="%d" y="36" font-size="18" font-weight="bold" fill="%s">%s</text>`+"\n", left, fg, esc(l.metTitle))
	fmt.Fprintf(&b, `<text x="%d" y="58" fill="%s">%s · %s · %d %s · %s</text>`+"\n", left, dim, esc(l.metSub), esc(l.metOnlyDone), m.Tasks, esc(l.tasksWord), date)
	for i, r := range rows {
		y := 80 + i*38
		bw := max(int(float64(barMax)*float64(r.ns)/float64(top)), 2)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s">%s</text>`+"\n", left, y+16, fg, esc(r.label))
		fmt.Fprintf(&b, `<rect x="120" y="%d" width="%d" height="24" rx="4" fill="%s"/>`+"\n", y, bw, r.color)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s">%s</text>`+"\n", 120+bw+10, y+16, fg, fmtDur(r.ns))
	}
	fmt.Fprintf(&b, `<text x="%d" y="214" fill="%s">%s: <tspan font-weight="bold">%s</tspan></text>`+"\n", left, fg, esc(l.tokens), fmtTok(m.NewTokens))
	fmt.Fprintf(&b, `<text x="%d" y="240" fill="%s">%s: <tspan font-weight="bold">%d / %d</tspan></text>`+"\n", left, fg, esc(l.withRejections), m.WithRejections, m.Tasks)
	b.WriteString("</g>\n</svg>\n")
	return b.String()
}

func fmtDur(ns int64) string {
	d := time.Duration(ns).Truncate(time.Minute)
	if d >= time.Hour {
		return fmt.Sprintf("%dh%02dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dm", int(d.Minutes()))
}

func fmtTok(n int64) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return strconv.FormatInt(n, 10)
}
