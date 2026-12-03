package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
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
	s := lanesSVG(cfg)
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

func TestBannerSVGUsesBannerGo(t *testing.T) {
	logo, word, err := bannerRows(filepath.Join("..", "..", "internal", "cli", "banner.go"))
	if err != nil {
		t.Fatal(err)
	}
	s := bannerSVG(logo, word)
	validXML(t, "banner.svg", s)
	if !strings.Contains(s, strings.TrimRight(word[0], " ")) {
		t.Errorf("el banner no trae la primera fila de bannerWord")
	}
}

func TestTerminalSVG(t *testing.T) {
	raw, err := os.ReadFile("terminal.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := terminalSVG(raw)
	if err != nil {
		t.Fatal(err)
	}
	validXML(t, "terminal.svg", s)
	if !strings.Contains(s, "approve") {
		t.Errorf("falta el comando de la opción")
	}
}

func TestMetrics(t *testing.T) {
	raw := `{"data":{"tasks":[
	{"phase":"done","agent_ns":60000000000,"human_ns":120000000000,"total_ns":180000000000,"tokens":{"input":1,"output":2,"cache_write":3}},
	{"phase":"done","agent_ns":180000000000,"human_ns":60000000000,"total_ns":240000000000,"tokens":{"input":10,"output":20,"cache_write":30}},
	{"phase":"done","agent_ns":120000000000,"human_ns":0,"total_ns":120000000000,"tokens":{"input":100,"output":0,"cache_write":0}},
	{"phase":"implementing","agent_ns":999999999999,"human_ns":1,"total_ns":1,"tokens":{"input":999999}}]}}`
	m, err := computeMetrics([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m.Tasks != 3 || m.AgentNs != 120e9 || m.HumanNs != 60e9 || m.TotalNs != 180e9 || m.NewTokens != 60 {
		t.Errorf("medianas inesperadas: %+v", m)
	}
	validXML(t, "metricas.svg", metricsSVG(m))
}
