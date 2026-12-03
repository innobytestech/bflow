package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/testutil"
)

const importRepoFile = `# equipo acme
profile: acme
stack: go
shared_profile:
  tracker: {adapter: plane, url: "https://plane.acme.dev", workspace: acme}
  vcs: {host: github, base_branch: main}
  agent: [claude]
`

const importPlainFile = "tracker: {adapter: plane, url: \"https://plane.acme.dev\", workspace: acme}\nvcs: {base_branch: main}\n"

// profileEnv es un repo vacío con la config global aislada.
func profileEnv(t *testing.T) *Env {
	t.Helper()
	t.Setenv("BFLOW_CONFIG_HOME", testutil.TempDir(t))
	t.Setenv("BFLOW_PROFILE", "")
	return &Env{Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}, Stdin: strings.NewReader(""), Dir: testutil.TempDir(t)}
}

// runText corre un comando en modo texto (lo que lee la persona).
func runText(env *Env, args ...string) (int, string) {
	buf := &bytes.Buffer{}
	env.Stdout = buf
	code := Run(args, env)
	return code, buf.String()
}

func writeIn(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestProfileImportRepoFile(t *testing.T) {
	env := profileEnv(t)
	file := writeIn(t, env.Dir, "otro.yaml", importRepoFile)
	code, out, raw := runJSON(t, env, "profile", "import", file)
	if code != 0 || out["code"] != "profile_saved" || dataOf(out)["name"] != "acme" {
		t.Fatalf("import de un bflow.yaml toma el nombre de profile: %d %s", code, raw)
	}
	ps, err := config.LoadProfiles()
	if err != nil {
		t.Fatal(err)
	}
	p := ps["acme"]
	if p.Tracker.URL != "https://plane.acme.dev" || p.Tracker.Workspace != "acme" || p.VCS.BaseBranch != "main" || !p.Agent.Has("claude") {
		t.Errorf("perfil importado: %+v", p)
	}
	if code, out, raw := runJSON(t, env, "profile", "import", file, "--name", "zeta"); code != 0 || dataOf(out)["name"] != "zeta" {
		t.Errorf("--name manda sobre profile: %d %s", code, raw)
	}
}

func TestProfileImportPlainNeedsName(t *testing.T) {
	env := profileEnv(t)
	file := writeIn(t, env.Dir, "perfil.yaml", importPlainFile)
	if code, out, raw := runJSON(t, env, "profile", "import", file); code == 0 || out["code"] != "usage" {
		t.Fatalf("un YAML plano exige --name: %d %s", code, raw)
	}
	if ps, _ := config.LoadProfiles(); len(ps) != 0 {
		t.Errorf("el fallo no guarda nada: %v", ps)
	}
	if code, out, raw := runJSON(t, env, "profile", "import", file, "--name", "acme"); code != 0 || out["code"] != "profile_saved" {
		t.Fatalf("con --name se importa: %d %s", code, raw)
	}
	bad := writeIn(t, env.Dir, "malo.yaml", "tracker: {adapter: plane, project: API}\n")
	if code, out, raw := runJSON(t, env, "profile", "import", bad, "--name", "malo"); code == 0 || out["code"] != "invalid" || !strings.Contains(raw, "shared_profile.tracker.project") {
		t.Errorf("valida como shared_profile: %d %s", code, raw)
	}
}

func TestProfileImportExistsNeedsForce(t *testing.T) {
	env := profileEnv(t)
	if err := config.SaveProfile("acme", map[string]any{"tracker": map[string]any{"adapter": "plane", "url": "https://plane.local", "workspace": "otro"}}); err != nil {
		t.Fatal(err)
	}
	file := writeIn(t, env.Dir, "otro.yaml", importRepoFile)
	if code, out, raw := runJSON(t, env, "profile", "import", file); code == 0 || out["code"] != "profile_exists" {
		t.Fatalf("perfil existente con otros valores: %d %s", code, raw)
	}
	if ps, _ := config.LoadProfiles(); ps["acme"].Tracker.URL != "https://plane.local" {
		t.Errorf("sin --force no se pisa: %+v", ps["acme"].Tracker)
	}
	if code, out, raw := runJSON(t, env, "profile", "import", file, "--force"); code != 0 || out["code"] != "profile_saved" {
		t.Fatalf("--force reemplaza: %d %s", code, raw)
	}
	if ps, _ := config.LoadProfiles(); ps["acme"].Tracker.URL != "https://plane.acme.dev" {
		t.Errorf("con --force queda lo importado: %+v", ps["acme"].Tracker)
	}
	// Mismos valores: no hay conflicto.
	if code, out, raw := runJSON(t, env, "profile", "import", file); code != 0 || out["code"] != "profile_saved" {
		t.Errorf("importar lo mismo no es conflicto: %d %s", code, raw)
	}
}

func TestProfileImportForceReplacesWholeProfile(t *testing.T) {
	env := profileEnv(t)
	if err := config.SaveProfile("acme", map[string]any{"tracker": map[string]any{"adapter": "plane", "url": "https://plane.local", "workspace": "otro", "project": "VIEJO"}}); err != nil {
		t.Fatal(err)
	}
	file := writeIn(t, env.Dir, "otro.yaml", importRepoFile)
	if code, out, raw := runJSON(t, env, "profile", "import", file, "--force"); code != 0 || out["code"] != "profile_saved" {
		t.Fatalf("--force: %d %s", code, raw)
	}
	ps, _ := config.LoadProfiles()
	if ps["acme"].Tracker.Project != "" || ps["acme"].Tracker.URL != "https://plane.acme.dev" {
		t.Errorf("--force reemplaza, no fusiona: %+v", ps["acme"].Tracker)
	}
}

func TestProfileImportRejectsURL(t *testing.T) {
	env := profileEnv(t)
	for _, arg := range []string{"https://example.com/bflow.yaml", "http://example.com/p.yaml"} {
		code, out, raw := runJSON(t, env, "profile", "import", arg, "--name", "x")
		if code == 0 || out["code"] != "usage" || !strings.Contains(raw, "URL") {
			t.Errorf("%s: %d %s", arg, code, raw)
		}
	}
	if ps, _ := config.LoadProfiles(); len(ps) != 0 {
		t.Errorf("no guarda nada: %v", ps)
	}
}

func TestProfileUseShare(t *testing.T) {
	env := profileEnv(t)
	if err := config.SaveProfile("acme", map[string]any{"tracker": map[string]any{"adapter": "plane", "url": "https://plane.acme.dev", "workspace": "acme", "project": "API"}, "vcs": map[string]any{"host": "github", "base_branch": "main"}, "agent": "claude"}); err != nil {
		t.Fatal(err)
	}
	yml := writeIn(t, env.Dir, "bflow.yaml", "# comentario importante\nstack: go # el stack\nshared_profile:\n  tracker: {adapter: local}\n")
	code, out, raw := runJSON(t, env, "profile", "use", "acme", "--share")
	if code != 0 || out["code"] != "profile_used" {
		t.Fatalf("profile use --share: %d %s", code, raw)
	}
	b, _ := os.ReadFile(yml)
	s := string(b)
	if strings.Count(s, "shared_profile:") != 1 || !strings.Contains(s, "profile: acme") || !strings.Contains(s, "https://plane.acme.dev") || strings.Contains(s, "adapter: local") ||
		!strings.Contains(s, "# comentario importante") || !strings.Contains(s, "# el stack") {
		t.Errorf("bflow.yaml:\n%s", s)
	}
	// profile use es idempotente: repetirlo no duplica el bloque.
	if _, text := runText(env, "profile", "use", "acme", "--share"); !strings.Contains(text, "lo comparte en bflow.yaml") {
		t.Errorf("el texto dice que se comparte: %s", text)
	}
	if b, _ := os.ReadFile(yml); strings.Count(string(b), "shared_profile:") != 1 {
		t.Errorf("repetir --share reemplaza el bloque:\n%s", b)
	}
	if _, err := config.Load(env.Dir); err != nil {
		t.Errorf("el bflow.yaml resultante carga: %v", err)
	}
	if err := config.SaveProfile("vacio", map[string]any{"stack": "go"}); err != nil {
		t.Fatal(err)
	}
	if code, out, raw := runJSON(t, env, "profile", "use", "vacio", "--share"); code == 0 || out["code"] != "usage" {
		t.Errorf("un perfil sin datos que compartir: %d %s", code, raw)
	}
}
