package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestE2ECustomLane(t *testing.T) {
	r := newRepo(t)
	r.writeConfig("flow: { lanes: { fast: [implementing, quality, walkthrough, in_review, done] } }\n")
	id := r.ok("task", "add", "Ajuste menor de textos").Data["id"].(string)
	if env := r.run("start", id, "--lane", "nope"); env.exit != 2 || env.Code != "unknown_lane" ||
		!strings.Contains(strings.Join(mapStrings(env.Data), " "), "fast") {
		t.Errorf("carril desconocido: exit %d %s %v", env.exit, env.Code, env.Data)
	}
	if env := r.run("start", id, "--lane", "fast", "--fixes", "LOCAL-9"); env.Code != "fixes_needs_hotfix" {
		t.Errorf("--fixes en carril propio: %s", env.Code)
	}
	env := r.ok("start", id, "--lane", "fast")
	spawned(t, env, "implementer")
	if b, _ := env.Data["branch"].(string); !strings.HasPrefix(b, "feature/") {
		t.Errorf("rama de feature: %v", env.Data["branch"])
	}
	env = r.ok("report", "--agent", "implementer", "--verdict", "DONE")
	spawned(t, env, "reviewer")
	env = r.ok("report", "--agent", "reviewer", "--verdict", "APPROVED")
	expectNext(t, env, "ask", "questions") // sin documenting en el carril
}

func TestE2EPlanLane(t *testing.T) {
	r := newRepo(t)
	r.writeConfig("")
	id := r.ok("task", "add", "Cambio claro de validación").Data["id"].(string)
	env := r.ok("start", id, "--lane", "plan")
	expectNext(t, env, "ask", "plan")
	if env.Next.Skill != "plan" {
		t.Errorf("skill: %q", env.Next.Skill)
	}
	var opt []string
	for _, o := range env.Next.Options {
		if o.ID == "approve" {
			opt = splitArgs(o.Command)[1:]
		}
	}
	if len(opt) == 0 || !strings.Contains(strings.Join(opt, " "), "--gate plan --stdin") {
		t.Fatalf("opción approve: %v", opt)
	}
	if env := r.runStdin("  \n", opt...); env.exit != 2 || env.Code != "plan_empty" {
		t.Errorf("plan vacío: exit %d %s", env.exit, env.Code)
	}
	env = r.runStdin("# Plan\n1. cambiar validación\n", opt...)
	if !env.OK {
		t.Fatalf("approve plan: %v", env.Data)
	}
	spawned(t, env, "implementer")
	planPath := env.Next.Agents[0].Args["plan"]
	if !strings.HasSuffix(planPath, "/plan.md") {
		t.Fatalf("arg plan: %q", planPath)
	}
	if _, ok := env.Next.Agents[0].Args["spec"]; ok {
		t.Error("el carril plan no tiene spec")
	}
	if b, err := os.ReadFile(filepath.Join(r.dir, filepath.FromSlash(planPath))); err != nil || !strings.Contains(string(b), "cambiar validación") {
		t.Errorf("plan.md: %q %v", b, err)
	}
	if out := r.ok("show", id, "plan"); !strings.Contains(strings.Join(mapStrings(out.Data), " "), "cambiar validación") {
		t.Errorf("show plan: %v", out.Data)
	}
	env = r.ok("report", "--agent", "implementer", "--verdict", "DONE")
	spawned(t, env, "reviewer")
}

func mapStrings(m map[string]any) []string {
	var out []string
	for _, v := range m {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
