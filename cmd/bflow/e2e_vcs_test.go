package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

// ghFake es un GitHub mínimo en memoria para las pruebas de extremo a extremo.
type ghFake struct {
	mu   sync.Mutex
	prs  map[int]map[string]any
	next int
}

func (g *ghFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer tok" {
		w.WriteHeader(401)
		fmt.Fprint(w, `{"message":"Bad credentials"}`)
		return
	}
	const base = "/repos/acme/app/pulls"
	switch {
	case r.Method == "POST" && r.URL.Path == base:
		var in map[string]any
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		g.next++
		n := 40 + g.next
		pr := map[string]any{"number": n, "html_url": fmt.Sprintf("https://github.com/acme/app/pull/%d", n), "state": "open", "merged": false, "head": in["head"], "body": in["body"]}
		g.prs[n] = pr
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(pr)
	case r.Method == "GET" && r.URL.Path == base:
		out := []map[string]any{}
		for _, pr := range g.prs {
			if "acme:"+pr["head"].(string) == r.URL.Query().Get("head") && pr["state"] == "open" {
				out = append(out, pr)
			}
		}
		_ = json.NewEncoder(w).Encode(out)
	case strings.HasPrefix(r.URL.Path, base+"/"):
		var n int
		if _, err := fmt.Sscan(strings.TrimPrefix(r.URL.Path, base+"/"), &n); err != nil {
			w.WriteHeader(404)
			return
		}
		pr, ok := g.prs[n]
		if !ok {
			w.WriteHeader(404)
			return
		}
		if r.Method == "PATCH" {
			var in map[string]any
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			pr["body"] = in["body"]
		}
		_ = json.NewEncoder(w).Encode(pr)
	default:
		w.WriteHeader(404)
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// gitRepo crea un repo de trabajo con remoto bare y rama dev.
func gitRepo(t *testing.T, bflowYAML string) (*repo, string) {
	r := newRepo(t)
	root := testutil.TempDir(t)
	remote := filepath.Join(root, "remote.git")
	git(t, root, "init", "--bare", "-b", "dev", remote)
	git(t, r.dir, "init", "-b", "dev")
	// bflow hace commits (la spec) con la identidad del repo: en CI no hay una global.
	git(t, r.dir, "config", "user.name", "t")
	git(t, r.dir, "config", "user.email", "t@t")
	if err := os.MkdirAll(filepath.Join(r.dir, "internal"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, "internal", "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.writeConfig(bflowYAML)
	git(t, r.dir, "add", ".")
	git(t, r.dir, "commit", "-m", "inicio")
	git(t, r.dir, "remote", "add", "origin", remote)
	git(t, r.dir, "push", "-u", "origin", "dev")
	t.Setenv("BFLOW_NO_KEYRING", "1")
	return r, remote
}

func TestGitAndGitHubEndToEnd(t *testing.T) {
	gh := &ghFake{prs: map[int]map[string]any{}}
	srv := httptest.NewServer(gh)
	defer srv.Close()
	t.Setenv("GH_TOKEN", "tok")
	r, remote := gitRepo(t, "stack: go\nvcs: { host: github, repo: acme/app, base_branch: dev, api_url: "+srv.URL+" }\n")

	id := r.ok("task", "add", "Validación por campo").Data["id"].(string)
	r.ok("start", id, "--lane", "light")
	r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")

	// Con cambios sin commitear en el código, aprobar el spec no crea la rama.
	if err := os.WriteFile(filepath.Join(r.dir, "internal", "a.go"), []byte("package a // sucio\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := r.run("approve", id)
	if env.exit != 2 || env.Code != "dirty_worktree" {
		t.Fatalf("árbol sucio: exit %d %s %v", env.exit, env.Code, env.Data)
	}
	git(t, r.dir, "checkout", "--", "internal/a.go")

	env = r.ok("approve", id)
	branch := "feature/" + id + "-validacion-por-campo"
	if cur := git(t, r.dir, "rev-parse", "--abbrev-ref", "HEAD"); cur != branch {
		t.Fatalf("rama actual %q, want %q", cur, branch)
	}
	// La spec entra a la rama con su propio commit.
	spec := "specs/" + id + "-validacion-por-campo/spec.md"
	if last := git(t, r.dir, "log", "-1", "--format=%s", "--name-only"); last != "docs: "+id+" spec\n\n"+spec {
		t.Errorf("commit de la spec:\n%s", last)
	}

	if err := os.WriteFile(filepath.Join(r.dir, "internal", "b.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "add", "internal")
	git(t, r.dir, "commit", "-m", "feat: validación")

	// DONE exige las tareas marcadas.
	specAbs := filepath.Join(r.dir, filepath.FromSlash(spec))
	b, _ := os.ReadFile(specAbs)
	doc := strings.Replace(string(b), "## Tasks\n", "## Tasks\n\n- [x] T1 validar RFC\n- [ ] T2 mensaje de error\n", 1)
	if err := os.WriteFile(specAbs, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	env = r.run("report", "--agent", "implementer", "--verdict", "DONE")
	if env.exit != 2 || env.Code != "tasks_open" || !strings.Contains(env.Data["reason"].(string), "T2 mensaje de error") {
		t.Fatalf("DONE con tareas abiertas: exit %d %s %v", env.exit, env.Code, env.Data)
	}
	if err := os.WriteFile(specAbs, []byte(strings.Replace(doc, "- [ ] T2", "- [x] T2", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	r.ok("report", "--agent", "implementer", "--verdict", "DONE") // tarea activa por rama
	r.ok("report", "--agent", "reviewer", "--verdict", "APPROVED")
	if err := os.MkdirAll(filepath.Join(r.dir, ".bflow", "tasks", id, "reports"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.dir, ".bflow", "tasks", id, "reports", "review-map.md"), []byte("🔴 internal/b.go: validación nueva\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.docDone("report", "--agent", "documenter", "--verdict", "DONE")
	r.ok("approve", "--gate", "questions") // saltar las preguntas de producto
	env = r.ok("approve", "--gate", "walkthrough")
	pr, _ := env.Data["pr"].(map[string]any)
	if pr == nil || pr["number"].(float64) != 41 {
		t.Fatalf("PR: %v", env.Data)
	}
	if !strings.Contains(git(t, remote, "branch", "--list", branch), branch) {
		t.Error("la rama no llegó al remoto")
	}
	// Las tareas marcadas (la spec sin commitear) también llegan al PR.
	if log := git(t, remote, "log", branch, "--format=%s"); !strings.Contains(log, "docs: "+id+" actualiza la spec") {
		t.Errorf("commits en el remoto:\n%s", log)
	}
	if body := gh.get(41, "body").(string); !strings.Contains(body, "validación nueva") || !strings.Contains(body, "Spec: `specs/"+id) {
		t.Errorf("cuerpo del PR:\n%s", body)
	}

	// bflow pr no abre otro.
	r.ok("pr", id)
	if n := gh.count(); n != 1 {
		t.Errorf("pr duplicó el PR: %d", n)
	}

	// Merge en GitHub → panel cierra la tarea.
	gh.mu.Lock()
	gh.prs[41]["state"], gh.prs[41]["merged"] = "closed", true
	gh.mu.Unlock()
	env = r.ok("panel")
	if closed, _ := env.Data["closed"].([]any); len(closed) != 1 || closed[0] != id {
		t.Fatalf("panel: %v", env.Data)
	}
	if ph := r.ok("status", id).Data["task"].(map[string]any)["phase"]; ph != "done" {
		t.Errorf("fase %v", ph)
	}
}

func TestPRDegradesWithoutToken(t *testing.T) {
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	r, _ := gitRepo(t, "vcs: { host: github, repo: acme/app, base_branch: dev }\n")
	id := r.ok("task", "add", "Hotfix").Data["id"].(string)
	r.ok("start", id, "--lane", "hotfix")
	r.ok("report", "--agent", "implementer", "--verdict", "DONE")
	r.ok("report", "--agent", "reviewer", "--verdict", "APPROVED")
	r.docDone("report", "--agent", "documenter", "--verdict", "DONE")
	r.ok("approve", "--gate", "questions")
	env := r.ok("approve", "--gate", "walkthrough")
	pr, _ := env.Data["pr"].(map[string]any)
	want := "https://github.com/acme/app/compare/dev...hotfix/" + id + "-hotfix?expand=1"
	if pr == nil || pr["url"] != want {
		t.Errorf("sin token debe dar la URL de compare %s: %v", want, env.Data)
	}
	if _, err := os.Stat(filepath.Join(r.dir, ".bflow", "tasks", id, "pr-body.md")); err != nil {
		t.Error("falta pr-body.md")
	}
}

// get y count leen bajo el mismo lock que usa el servidor falso.
func (g *ghFake) get(n int, key string) any {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.prs[n][key]
}

func (g *ghFake) count() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.prs)
}

// Un contrato de pruebas que se saltan se rechaza antes de congelarse; si el
// problema aparece ya implementando, la decisión permite volver a contract.
func TestContractHollowAndBackToContract(t *testing.T) {
	r, _ := gitRepo(t, "stack: go\nvcs: { base_branch: dev }\n")
	id := r.ok("task", "add", "Suma").Data["id"].(string)
	r.ok("start", id, "--lane", "full")
	if err := os.WriteFile(filepath.Join(r.dir, "d.md"), []byte("d"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.ok("approve", id, "--file", "d.md")
	os.Remove(filepath.Join(r.dir, "d.md"))
	r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
	r.ok("approve", id) // contract, en la rama nueva

	test := filepath.Join(r.dir, "internal", "a_test.go")
	if err := os.WriteFile(test, []byte("package a\n\nimport \"testing\"\n\nfunc TestSuma(t *testing.T) {\n\tt.Skip(\"contrato\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := r.run("report", id, "--agent", "implementer", "--verdict", "CONTRACT_READY")
	if env.exit != 2 || env.Code != "contract_hollow" || !strings.Contains(fmt.Sprint(env.Data), "internal/a_test.go:5 TestSuma se salta siempre") {
		t.Fatalf("contrato hueco: exit %d %s %v", env.exit, env.Code, env.Data)
	}
	if err := os.WriteFile(test, []byte("package a\n\nimport \"testing\"\n\nfunc TestSuma(t *testing.T) {\n\tif Suma(1, 2) != 3 {\n\t\tt.Fatal(\"suma\")\n\t}\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.ok("report", id, "--agent", "implementer", "--verdict", "CONTRACT_READY")
	r.ok("approve", id) // implementing, pruebas congeladas

	env = r.ok("report", id, "--agent", "implementer", "--verdict", "NEEDS_DECISION", "--note", "falta un caso en el contrato", "--option", "seguir")
	if !strings.Contains(fmt.Sprint(env.Next.Options), "contract") {
		t.Fatalf("la decisión ofrece rehacer el contrato: %+v", env.Next.Options)
	}
	env = r.ok(option(t, env, "contract", map[string]string{"<motivo>": "agrega el caso negativo"})...)
	if env.Data["phase"] != "contract" {
		t.Errorf("de vuelta en contract: %v", env.Data)
	}
	// En contract las pruebas congeladas se pueden editar otra vez.
	if _, _, code := r.hook(preToolUse(r.dir, "Edit", map[string]any{"file_path": test}), "guard"); code != 0 {
		t.Errorf("guard bloquea editar la prueba en contract: exit %d", code)
	}
}

// Lo que un agente deja sin commitear no entraría al PR (MSSYSBE-170: el
// documenter dejó comentarios sin commit). Se rechaza en su DONE y al abrir
// el PR.
func TestUncommittedChangesNeverMissThePR(t *testing.T) {
	r, _ := gitRepo(t, "stack: go\nvcs: { base_branch: dev }\n")
	id := r.ok("task", "add", "Doc").Data["id"].(string)
	r.ok("start", id, "--lane", "light")
	r.ok("report", id, "--agent", "spec-author", "--verdict", "READY")
	r.ok("approve", id)
	code := filepath.Join(r.dir, "internal", "a.go")
	if err := os.WriteFile(code, []byte("package a\n\nfunc A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, r.dir, "add", "internal")
	git(t, r.dir, "commit", "-m", "a")
	r.ok("report", id, "--agent", "implementer", "--verdict", "DONE")
	r.ok("report", id, "--agent", "reviewer", "--verdict", "APPROVED")

	if err := os.WriteFile(code, []byte("package a\n\n// A hace algo.\nfunc A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := r.run("report", id, "--agent", "documenter", "--verdict", "DONE")
	if env.exit != 2 || env.Code != "uncommitted" || !strings.Contains(fmt.Sprint(env.Data), "internal/a.go") {
		t.Fatalf("documenter sin commit: exit %d %s %v", env.exit, env.Code, env.Data)
	}
	git(t, r.dir, "commit", "-am", "doc")
	r.docDone("report", id, "--agent", "documenter", "--verdict", "DONE")
	r.ok("approve", id, "--gate", "questions")

	if err := os.WriteFile(code, []byte("package a\n\n// A hace algo más.\nfunc A() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if env := r.run("approve", id); env.exit != 2 || env.Code != "uncommitted" {
		t.Fatalf("PR con cambios sin commit: exit %d %s %v", env.exit, env.Code, env.Data)
	}
	if st := r.ok("status", id).Data["task"].(map[string]any); st["phase"] != "walkthrough" {
		t.Errorf("la gate sigue abierta: %v", st["phase"])
	}
	git(t, r.dir, "checkout", "--", "internal/a.go")
	if env := r.ok("approve", id); env.Data["phase"] != "in_review" {
		t.Errorf("sin cambios pendientes se abre el PR: %v", env.Data)
	}
}
