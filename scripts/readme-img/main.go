// Command readme-img genera las imágenes SVG del README en docs/img/.
//
// Uso (desde la raíz del repo): go run ./scripts/readme-img [-bflow bflow] [-out docs/img]
//
// El banner se lee del código de internal/cli/banner.go, los carriles de
// flow.DefaultLanes, la terminal de terminal.json (salida de `bflow status
// <ID> --json` en una tarea del carril plan esperando la gate plan) y las
// métricas de `bflow stats --json`.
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

func run(bin, out string) error {
	logo, word, err := bannerRows(filepath.Join("internal", "cli", "banner.go"))
	if err != nil {
		return err
	}
	term, err := os.ReadFile(filepath.Join("scripts", "readme-img", "terminal.json"))
	if err != nil {
		return err
	}
	termSVG, err := terminalSVG(term)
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
	files := map[string]string{
		"banner.svg":   bannerSVG(logo, word),
		"carriles.svg": lanesSVG(flow.DefaultConfig()),
		"terminal.svg": termSVG,
		"metricas.svg": metricsSVG(m),
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(out, name), []byte(body), 0o644); err != nil {
			return err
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

func bannerSVG(logo, word []string) string {
	const cw, lh = 12, 22
	cols := 0
	for i := range logo {
		cols = max(cols, len([]rune(logo[i]+word[i])))
	}
	w, h := cols*cw+60, len(logo)*lh+90
	var b strings.Builder
	b.WriteString(svgOpen(w, h, "bflow by innobytes.tech"))
	fmt.Fprintf(&b, `<defs><linearGradient id="g" gradientUnits="userSpaceOnUse" x1="30" y1="0" x2="%d" y2="0"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient></defs>`+"\n", w-30, colFrom, colTo)
	fmt.Fprintf(&b, `<g font-family="%s" font-size="20" fill="url(#g)" xml:space="preserve">`+"\n", font)
	for i := range logo {
		line := strings.TrimRight(logo[i]+word[i], " ")
		fmt.Fprintf(&b, `<text x="30" y="%d" textLength="%d" lengthAdjust="spacing">%s</text>`+"\n", 40+i*lh, len([]rune(line))*cw, esc(line))
	}
	b.WriteString("</g>\n")
	fmt.Fprintf(&b, `<text x="30" y="%d" font-family="%s" font-size="15" fill="%s">by innobytes.tech · flow engine Spec-Driven Development</text>`+"\n", h-24, font, fg)
	b.WriteString("</svg>\n")
	return b.String()
}

func lanesSVG(cfg flow.Config) string {
	order := flow.LaneOrder(cfg)
	const left, top, rowH, boxW, boxH, gap = 30, 70, 56, 112, 28, 10
	maxN := 0
	for _, l := range order {
		maxN = max(maxN, len(cfg.Lanes[l]))
	}
	w, h := left+90+maxN*(boxW+gap)+20, top+len(order)*rowH+10
	var b strings.Builder
	b.WriteString(svgOpen(w, h, "Carriles de bflow y sus fases"))
	fmt.Fprintf(&b, `<g font-family="%s" font-size="13">`+"\n", font)
	fmt.Fprintf(&b, `<text x="%d" y="38" font-size="18" font-weight="bold" fill="%s">Carriles y fases</text>`+"\n", left, fg)
	for i, l := range order {
		y := top + i*rowH
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-weight="bold" fill="%s">%s</text>`+"\n", left, y+19, colTo, esc(string(l)))
		for j, p := range cfg.Lanes[l] {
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

type nextMsg struct {
	Data struct {
		Task struct {
			ID    string `json:"id"`
			Lane  string `json:"lane"`
			Phase string `json:"phase"`
			Gate  string `json:"gate"`
		} `json:"task"`
	} `json:"data"`
	Next struct {
		Action   string `json:"action"`
		Gate     string `json:"gate"`
		Question string `json:"question"`
		Options  []struct {
			Label   string `json:"label"`
			Command string `json:"command"`
		} `json:"options"`
	} `json:"next"`
}

func terminalSVG(raw []byte) (string, error) {
	var m nextMsg
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", err
	}
	if m.Next.Action != "ask" || len(m.Next.Options) == 0 {
		return "", fmt.Errorf("terminal.json: se esperaba un next ask con opciones")
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, raw); err != nil {
		return "", err
	}
	id := m.Data.Task.ID
	lines := []struct{ text, color string }{
		{"$ bflow status " + id + " --json", dim},
		{fmt.Sprintf("tarea %s · carril %s · fase %s · gate %s", id, m.Data.Task.Lane, m.Data.Task.Phase, m.Data.Task.Gate), fg},
		{"next.action  " + m.Next.Action + " (gate " + m.Next.Gate + ")", colTo},
	}
	for _, q := range wrap("pregunta  "+m.Next.Question, 86) {
		lines = append(lines, struct{ text, color string }{q, fg})
	}
	for _, o := range m.Next.Options {
		lines = append(lines, struct{ text, color string }{"-> " + o.Label + ":  " + o.Command, "#7ee787"})
	}
	const cw, lh = 8, 22
	cols := 0
	for _, l := range lines {
		cols = max(cols, len([]rune(l.text)))
	}
	w, h := cols*cw+60, len(lines)*lh+50
	var b strings.Builder
	b.WriteString(svgOpen(w, h, "Salida de bflow en la gate plan"))
	fmt.Fprintf(&b, `<g font-family="%s" font-size="13.5" xml:space="preserve">`+"\n", font)
	for i, l := range lines {
		fmt.Fprintf(&b, `<text x="30" y="%d" fill="%s">%s</text>`+"\n", 38+i*lh, l.color, esc(l.text))
	}
	b.WriteString("</g>\n</svg>\n")
	return b.String(), nil
}

func wrap(s string, n int) []string {
	var out []string
	cur := ""
	for _, w := range strings.Fields(s) {
		if cur != "" && len(cur)+1+len(w) > n {
			out = append(out, cur)
			cur = "          " + w
			continue
		}
		if cur != "" {
			cur += " "
		}
		cur += w
	}
	return append(out, cur)
}

type metrics struct {
	Tasks               int
	TotalNs, AgentNs    int64
	HumanNs, NewTokens  int64
	TotalNew, TotalCach int64
}

type statsOut struct {
	Data struct {
		Tasks []struct {
			Phase   string `json:"phase"`
			AgentNs int64  `json:"agent_ns"`
			HumanNs int64  `json:"human_ns"`
			TotalNs int64  `json:"total_ns"`
			Tokens  struct {
				Input      int64 `json:"input"`
				Output     int64 `json:"output"`
				CacheWrite int64 `json:"cache_write"`
			} `json:"tokens"`
		} `json:"tasks"`
	} `json:"data"`
}

// computeMetrics saca medianas de las tareas en done; los tokens nuevos son
// entrada, salida y escritura de caché, como en bflow stats.
func computeMetrics(raw []byte) (metrics, error) {
	var s statsOut
	if err := json.Unmarshal(raw, &s); err != nil {
		return metrics{}, err
	}
	var total, agent, human, tok []int64
	for _, t := range s.Data.Tasks {
		if t.Phase != "done" {
			continue
		}
		total = append(total, t.TotalNs)
		agent = append(agent, t.AgentNs)
		human = append(human, t.HumanNs)
		tok = append(tok, t.Tokens.Input+t.Tokens.Output+t.Tokens.CacheWrite)
	}
	if len(total) == 0 {
		return metrics{}, fmt.Errorf("stats: no hay tareas en done")
	}
	return metrics{Tasks: len(total), TotalNs: median(total), AgentNs: median(agent), HumanNs: median(human), NewTokens: median(tok)}, nil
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

func metricsSVG(m metrics) string {
	const left, barMax = 30, 360
	rows := []struct {
		label string
		ns    int64
		color string
	}{
		{"Agente", m.AgentNs, colFrom},
		{"Persona", m.HumanNs, colTo},
	}
	top := max(m.AgentNs, m.HumanNs, 1)
	w, h := 640, 230
	var b strings.Builder
	b.WriteString(svgOpen(w, h, "Medianas por tarea de bflow construyendo bflow"))
	fmt.Fprintf(&b, `<g font-family="%s" font-size="13">`+"\n", font)
	fmt.Fprintf(&b, `<text x="%d" y="36" font-size="18" font-weight="bold" fill="%s">bflow construyendo bflow</text>`+"\n", left, fg)
	fmt.Fprintf(&b, `<text x="%d" y="58" fill="%s">mediana por tarea · %d tareas terminadas · %s</text>`+"\n", left, dim, m.Tasks, time.Now().Format("2006-01-02"))
	for i, r := range rows {
		y := 84 + i*40
		bw := int(float64(barMax) * float64(r.ns) / float64(top))
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s">%s</text>`+"\n", left, y+16, fg, r.label)
		fmt.Fprintf(&b, `<rect x="110" y="%d" width="%d" height="24" rx="4" fill="%s"/>`+"\n", y, max(bw, 2), r.color)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s">%s</text>`+"\n", 110+max(bw, 2)+10, y+16, fg, fmtDur(r.ns))
	}
	fmt.Fprintf(&b, `<text x="%d" y="190" fill="%s">Tiempo total: %s · Tokens nuevos por tarea: %s</text>`+"\n", left, fg, fmtDur(m.TotalNs), fmtTok(m.NewTokens))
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
