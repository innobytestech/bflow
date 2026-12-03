package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/flow"
)

func validXML(t *testing.T, name, s string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(s))
	for {
		if _, err := d.Token(); err != nil {
			if err.Error() == "EOF" {
				return
			}
			t.Fatalf("%s no es XML válido: %v", name, err)
		}
	}
}

func TestLanesSVGHasAllLanes(t *testing.T) {
	cfg := flow.DefaultConfig()
	s := lanesSVG(cfg, langs[0])
	validXML(t, "carriles.svg", s)
	for _, l := range []flow.Lane{flow.Full, flow.Light, flow.LanePlan, flow.Hotfix} {
		if !strings.Contains(s, ">"+string(l)+"<") {
			t.Errorf("falta el carril %s", l)
		}
		for _, p := range cfg.Lanes[l] {
			if !strings.Contains(s, ">"+string(p)+"<") {
				t.Errorf("falta la fase %s", p)
			}
		}
	}
}

func TestBannerSVGDrawsCells(t *testing.T) {
	logo, word, err := bannerRows(filepath.Join("..", "..", "internal", "cli", "banner.go"))
	if err != nil {
		t.Fatal(err)
	}
	s := bannerSVG(logo, word)
	validXML(t, "banner.svg", s)
	if strings.Contains(s, "<text") {
		t.Errorf("el banner no debe depender de fuentes")
	}
	blocks := 0
	for _, r := range logo[0] + word[0] {
		if r == '█' {
			blocks++
		}
	}
	if got := strings.Count(s, `height="20.4"`); got < blocks || blocks == 0 {
		t.Errorf("bloques dibujados %d, esperados al menos %d", got, blocks)
	}
	if !strings.Contains(s, "<path") {
		t.Errorf("faltan las líneas dobles del contorno")
	}
}

func TestBannerRowsErrors(t *testing.T) {
	if _, _, err := bannerRows(filepath.Join(t.TempDir(), "no-existe.go")); err == nil {
		t.Errorf("se esperaba error con un archivo inexistente")
	}
	p := filepath.Join(t.TempDir(), "banner.go")
	if err := os.WriteFile(p, []byte("package cli\nvar otra = []string{\"x\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := bannerRows(p); err == nil {
		t.Errorf("se esperaba error sin bannerLogo y bannerWord")
	}
}

func TestTerminalSVGShowsRealJSONTrimmed(t *testing.T) {
	raw, err := os.ReadFile("terminal.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := terminalSVG(raw, "t")
	if err != nil {
		t.Fatal(err)
	}
	validXML(t, "terminal.svg", s)
	for _, want := range []string{"$ bflow status LOCAL-1 --json", "&#34;action&#34;: &#34;ask&#34;", "bflow approve LOCAL-1 --gate plan --stdin", "&#34;skill&#34;: &#34;plan&#34;"} {
		if !strings.Contains(s, want) {
			t.Errorf("falta %q", want)
		}
	}
	for _, gone := range trimmedKeys {
		if strings.Contains(s, "&#34;"+gone+"&#34;") {
			t.Errorf("el campo %s debía recortarse", gone)
		}
	}
}

func TestTerminalSVGErrors(t *testing.T) {
	for name, raw := range map[string]string{
		"no es JSON":   "{",
		"sin next ask": `{"data":{"task":{"id":"X"}},"next":{"action":"run"}}`,
		"sin task":     `{"data":{},"next":{"action":"ask"}}`,
	} {
		if _, err := terminalSVG([]byte(raw), "t"); err == nil {
			t.Errorf("%s: se esperaba error", name)
		}
	}
}

func TestMetrics(t *testing.T) {
	raw := `{"data":{"tasks":[
	{"phase":"done","done_at":"2026-12-01T10:00:00Z","agent_ns":60000000000,"human_ns":120000000000,"total_ns":180000000000,"rejections":1,"tokens":{"input":1,"output":2,"cache_write":3}},
	{"phase":"done","done_at":"2026-12-02T23:30:00Z","agent_ns":180000000000,"human_ns":60000000000,"total_ns":240000000000,"rounds":2,"tokens":{"input":10,"output":20,"cache_write":30}},
	{"phase":"done","agent_ns":120000000000,"human_ns":0,"total_ns":120000000000,"tokens":{"input":100,"output":0,"cache_write":0}},
	{"phase":"implementing","done_at":"2026-12-09T00:00:00Z","agent_ns":999999999999,"human_ns":1,"total_ns":1,"rejections":9,"tokens":{"input":999999}}]}}`
	m, err := computeMetrics([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.Tasks != 3 || m.AgentNs != 120e9 || m.HumanNs != 60e9 || m.TotalNs != 180e9 || m.NewTokens != 60 || m.WithRejections != 2 {
		t.Errorf("medianas inesperadas: %+v", m)
	}
	if m.Date != "2026-12-02" {
		t.Errorf("la fecha debe ser la de la última tarea done: %q", m.Date)
	}
	for _, l := range langs {
		s := metricsSVG(m, l, m.Date)
		if !strings.Contains(s, "2026-12-02") {
			t.Errorf("%s: falta la fecha de la última tarea done", l.dir)
		}
		validXML(t, "metricas.svg", s)
		for _, want := range []string{l.total, l.agent, l.human, l.tokens, l.withRejections, l.metOnlyDone, "2 / 3"} {
			if !strings.Contains(s, want) {
				t.Errorf("%s: falta %q", l.dir, want)
			}
		}
	}
}

func TestMetricsWithoutDoneTasksAreZero(t *testing.T) {
	m, err := computeMetrics([]byte(`{"data":{"tasks":[{"phase":"implementing","total_ns":5}]}}`))
	if err != nil {
		t.Fatalf("sin tareas done no debe fallar: %v", err)
	}
	if m != (metrics{}) {
		t.Errorf("se esperaban ceros: %+v", m)
	}
	m, err = computeMetrics([]byte(`{"data":{}}`))
	if err != nil || m != (metrics{}) {
		t.Errorf("stats vacío: %+v %v", m, err)
	}
	if m.Date != "" || strings.Contains(metricsSVG(m, langs[1], m.Date), "· ·") {
		t.Errorf("sin tareas done no hay fecha")
	}
	validXML(t, "metricas.svg", metricsSVG(m, langs[1], m.Date))
}

func TestMetricsBadJSON(t *testing.T) {
	if _, err := computeMetrics([]byte("no json")); err == nil {
		t.Errorf("se esperaba error con JSON inválido")
	}
}

func TestRunWritesOneSetPerLanguage(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("usa un script sh como bflow falso")
	}
	root := t.TempDir()
	fake := filepath.Join(root, "bflow")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho '{\"data\":{\"tasks\":[]}}'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join("..", ".."))
	out := filepath.Join(root, "img")
	if err := run(fake, out); err != nil {
		t.Fatal(err)
	}
	for _, l := range langs {
		for _, f := range []string{"banner.svg", "carriles.svg", "terminal.svg", "metricas.svg"} {
			if _, err := os.Stat(filepath.Join(out, l.dir, f)); err != nil {
				t.Errorf("falta %s/%s", l.dir, f)
			}
		}
	}
	if err := run(filepath.Join(root, "no-existe"), out); err == nil {
		t.Errorf("se esperaba error si bflow stats falla")
	}
}
