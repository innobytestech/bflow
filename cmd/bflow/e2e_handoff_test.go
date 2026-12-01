package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// handoffRepo deja un repo light listo para reportar DONE, con el bloque de
// tareas dado en el archivo de requisitos; devuelve el id y la ruta del archivo.
func handoffRepo(t *testing.T, tasks string) (*repo, string, string) {
	t.Helper()
	gh := &ghFake{prs: map[int]map[string]any{}}
	srv := httptest.NewServer(gh)
	t.Cleanup(srv.Close)
	t.Setenv("GH_TOKEN", "tok")
	r, _ := gitRepo(t, "stack: go\nvcs: { host: github, repo: acme/app, base_branch: dev, api_url: "+srv.URL+" }\n")
	id := r.ok("task", "add", "Validación por campo").Data["id"].(string)
	r.ok("start", id, "--lane", "light")
	r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
	r.ok("approve", id)
	if err := os.WriteFile(filepath.Join(r.dir, "internal", "b.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "add", "internal")
	git(t, r.dir, "commit", "-m", "feat: validación")
	specAbs := filepath.Join(r.dir, "specs", id+"-validacion-por-campo", "spec.md")
	b, err := os.ReadFile(specAbs)
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.Replace(string(b), "## Tasks\n", "## Tasks\n\n"+tasks, 1)
	if err := os.WriteFile(specAbs, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return r, id, specAbs
}

func TestE2EDoneHandoff(t *testing.T) {
	r, id, specAbs := handoffRepo(t, "- [x] T1 validar\n- [ ] T2 mensaje\n- [ ] T3 navegador (requiere: sesión principal)\n")
	env := r.run("report", "--agent", "implementer", "--verdict", "DONE")
	reason, _ := env.Data["reason"].(string)
	if env.exit != 2 || env.Code != "tasks_open" || !strings.Contains(reason, "T2 mensaje") || strings.Contains(reason, "T3 navegador") {
		t.Fatalf("tasks_open lista solo las sin marca: exit %d %s %v", env.exit, env.Code, env.Data)
	}

	b, _ := os.ReadFile(specAbs)
	doc := strings.Replace(string(b), "- [ ] T2 mensaje", "- [x] T2 mensaje", 1)
	if err := os.WriteFile(specAbs, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	env = r.ok("report", "--agent", "implementer", "--verdict", "DONE")
	if env.Data["phase"] != "implementing" || env.Data["gate"] != "handoff" || env.Next.Action != "ask" || env.Next.Gate != "handoff" {
		t.Fatalf("DONE con solo marcadas abre handoff: %v %+v", env.Data, env.Next)
	}

	env = r.run("approve", "--gate", "handoff")
	if env.exit != 2 || env.Code != "note_required" {
		t.Fatalf("approve sin nota: exit %d %s", env.exit, env.Code)
	}
	if after, _ := os.ReadFile(specAbs); !strings.Contains(string(after), "- [ ] T3 navegador") {
		t.Fatal("el rechazo no toca la spec")
	}

	env = r.ok("approve", "--gate", "handoff", "--note", "probado en Chrome")
	if env.Data["phase"] != "quality" {
		t.Fatalf("approve avanza: %v", env.Data)
	}
	after, _ := os.ReadFile(specAbs)
	if !strings.Contains(string(after), "- [x] T3 navegador (requiere: sesión principal)\n") {
		t.Errorf("la spec marca T3:\n%s", after)
	}
	dec, _ := os.ReadFile(filepath.Join(r.dir, ".bflow", "tasks", id, "decisions.md"))
	if strings.Count(string(dec), "gate handoff") != 1 || !strings.Contains(string(dec), "gate handoff: hecha: probado en Chrome") {
		t.Errorf("decisions.md:\n%s", dec)
	}
}

func TestE2EHandoffDiscard(t *testing.T) {
	r, id, specAbs := handoffRepo(t, "- [x] T1 validar\n- [ ] T3 navegador (requiere: persona)\n")
	r.ok("report", "--agent", "implementer", "--verdict", "DONE")
	env := r.ok("reject", "--gate", "handoff", "--to", "quality", "--note", "ya no aplica")
	if env.Data["phase"] != "quality" {
		t.Fatalf("descartar entra a quality: %v", env.Data)
	}
	after, _ := os.ReadFile(specAbs)
	if !strings.Contains(string(after), "- [x] T3 navegador (requiere: persona) (descartada)\n") || strings.Contains(string(after), "ya no aplica") {
		t.Errorf("spec con texto fijo, sin la nota:\n%s", after)
	}
	dec, _ := os.ReadFile(filepath.Join(r.dir, ".bflow", "tasks", id, "decisions.md"))
	if !strings.Contains(string(dec), "gate handoff: descartada: ya no aplica") {
		t.Errorf("decisions.md:\n%s", dec)
	}
}

func TestE2EHandoffStaleSpec(t *testing.T) {
	for _, tc := range []struct{ name, args string }{
		{"approve", "approve"}, {"discard", "reject"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, _, specAbs := handoffRepo(t, "- [x] T1 validar\n- [ ] T3 navegador (requiere: persona)\n")
			r.ok("report", "--agent", "implementer", "--verdict", "DONE")
			b, _ := os.ReadFile(specAbs)
			doc := string(b) + "- [ ] T9 nueva (requiere: sesión principal)\n"
			if err := os.WriteFile(specAbs, []byte(doc), 0o644); err != nil {
				t.Fatal(err)
			}
			args := []string{tc.args, "--gate", "handoff", "--note", "x"}
			if tc.args == "reject" {
				args = append(args, "--to", "quality")
			}
			env := r.run(args...)
			if env.exit != 2 || env.Code != "handoff_stale" {
				t.Fatalf("exit %d %s", env.exit, env.Code)
			}
			if after, _ := os.ReadFile(specAbs); string(after) != doc {
				t.Error("el rechazo no toca la spec")
			}
		})
	}
}
