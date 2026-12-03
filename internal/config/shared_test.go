package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sharedBlock = `profile: acme
shared_profile:
  tracker: {adapter: plane, url: "https://plane.acme.dev", workspace: acme}
  vcs: {host: github, base_branch: main}
  agent: [claude]
`

func writeRepoYAML(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, RepoFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSharedProfileFallback(t *testing.T) {
	t.Setenv("BFLOW_CONFIG_HOME", t.TempDir())
	t.Setenv("BFLOW_PROFILE", "")
	dir := writeRepoYAML(t, sharedBlock)
	c, err := Load(dir)
	if err != nil {
		t.Fatalf("sin perfil global, el bloque hace de perfil: %v", err)
	}
	if c.Tracker.Adapter != "plane" || c.Tracker.URL != "https://plane.acme.dev" || c.Tracker.Workspace != "acme" ||
		c.VCS.Host != "github" || c.VCS.BaseBranch != "main" || !c.Agent.Has("claude") {
		t.Errorf("config desde el bloque: %+v %+v %v", c.Tracker, c.VCS, c.Agent)
	}
	if !c.ProfileFromRepo || c.Sources.Profile != "acme" || c.Profile != "acme" {
		t.Errorf("origen del perfil: fromRepo=%v sources=%q profile=%q", c.ProfileFromRepo, c.Sources.Profile, c.Profile)
	}
	if _, err := os.Stat(GlobalPath()); !os.IsNotExist(err) {
		t.Errorf("Load no escribe la config global: %v", err)
	}
	// Con otro nombre en BFLOW_PROFILE el bloque no sirve.
	t.Setenv("BFLOW_PROFILE", "otro")
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "otro") {
		t.Errorf("BFLOW_PROFILE con otro nombre no usa el bloque: %v", err)
	}
}

func TestSharedProfileIgnoredWithGlobal(t *testing.T) {
	t.Setenv("BFLOW_CONFIG_HOME", t.TempDir())
	t.Setenv("BFLOW_PROFILE", "")
	dir := writeRepoYAML(t, sharedBlock)
	if c, err := Load(dir); err != nil || !c.ProfileFromRepo {
		t.Fatalf("antes de existir el global se usa el bloque: %v", err)
	}
	if err := SaveProfile("acme", map[string]any{"tracker": map[string]any{"adapter": "plane", "url": "https://plane.local", "workspace": "otro", "project": "API"}}); err != nil {
		t.Fatal(err)
	}
	c, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.ProfileFromRepo || c.Tracker.URL != "https://plane.local" || c.Tracker.Workspace != "otro" {
		t.Errorf("con perfil global el bloque se ignora: fromRepo=%v %+v", c.ProfileFromRepo, c.Tracker)
	}
}

func TestSharedProfileRejectsUnknownKey(t *testing.T) {
	for name, body := range map[string]string{
		"shared_profile.tracker.project": "profile: acme\nshared_profile:\n  tracker: {adapter: plane, project: API}\n",
		"shared_profile.flow":            "profile: acme\nshared_profile:\n  flow: {scout: false}\n",
	} {
		for _, global := range []bool{false, true} {
			t.Setenv("BFLOW_CONFIG_HOME", t.TempDir())
			if global {
				if err := SaveProfile("acme", map[string]any{"vcs": map[string]any{"base_branch": "main"}}); err != nil {
					t.Fatal(err)
				}
			}
			_, err := Load(writeRepoYAML(t, body))
			if err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("global=%v: el error debe nombrar %s: %v", global, name, err)
			}
		}
	}
	if err := ValidateSharedProfile(map[string]any{"tracker": map[string]any{"adapter": "plane"}, "vcs": map[string]any{"base_branch": "dev"}, "agent": []any{"claude"}}); err != nil {
		t.Errorf("un bloque válido pasa: %v", err)
	}
	if err := ValidateSharedProfile(map[string]any{"flow": map[string]any{}}); err == nil || !strings.Contains(err.Error(), "shared_profile.flow") {
		t.Errorf("clave de primer nivel desconocida: %v", err)
	}
}

func TestSharedProfileRejectsSecret(t *testing.T) {
	err := ValidateSharedProfile(map[string]any{"tracker": map[string]any{"adapter": "plane", "token": "abc"}})
	if err == nil || !strings.Contains(err.Error(), "shared_profile.tracker.token") {
		t.Errorf("un secreto en el bloque se rechaza nombrándolo: %v", err)
	}
	t.Setenv("BFLOW_CONFIG_HOME", t.TempDir())
	_, err = Load(writeRepoYAML(t, "profile: acme\nshared_profile:\n  tracker: {adapter: plane, api_key: x}\n"))
	if err == nil || !strings.Contains(err.Error(), "shared_profile.tracker.api_key") {
		t.Errorf("Load rechaza el secreto: %v", err)
	}
}

func TestSetSharedProfileKeepsComments(t *testing.T) {
	dir := writeRepoYAML(t, "# comentario importante\nprofile: acme\nstack: go # el stack\nshared_profile:\n  tracker: {adapter: plane, url: \"https://viejo.dev\"}\n  agent: [opencode]\ncheck:\n  steps:\n    - { name: vet, run: \"go vet ./...\" }\n")
	if err := SetSharedProfile(dir, map[string]any{"tracker": map[string]any{"adapter": "plane", "url": "https://nuevo.dev"}, "vcs": map[string]any{"base_branch": "main"}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, RepoFile))
	s := string(b)
	if strings.Count(s, "shared_profile:") != 1 || !strings.Contains(s, "https://nuevo.dev") || strings.Contains(s, "viejo.dev") || strings.Contains(s, "opencode") {
		t.Errorf("reemplaza el bloque anterior:\n%s", s)
	}
	for _, keep := range []string{"# comentario importante", "profile: acme", "stack: go # el stack", "check:", "run: \"go vet ./...\""} {
		if !strings.Contains(s, keep) {
			t.Errorf("conserva %q:\n%s", keep, s)
		}
	}
	t.Setenv("BFLOW_CONFIG_HOME", t.TempDir())
	if c, err := Load(dir); err != nil || c.Tracker.URL != "https://nuevo.dev" || c.VCS.BaseBranch != "main" {
		t.Errorf("el archivo resultante carga con el bloque nuevo: %v", err)
	}
	// Sin bloque previo, se agrega al final.
	dir2 := writeRepoYAML(t, "profile: acme\n")
	if err := SetSharedProfile(dir2, map[string]any{"vcs": map[string]any{"host": "github"}}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir2, RepoFile)); !strings.Contains(string(b), "shared_profile:") || !strings.HasPrefix(string(b), "profile: acme") {
		t.Errorf("agrega el bloque al final:\n%s", b)
	}
}

func TestForgetRepo(t *testing.T) {
	t.Setenv("BFLOW_CONFIG_HOME", t.TempDir())
	a, b := t.TempDir(), t.TempDir()
	for _, r := range []string{a, b} {
		if err := RememberRepo(r); err != nil {
			t.Fatal(err)
		}
	}
	if err := ForgetRepo(a); err != nil {
		t.Fatal(err)
	}
	got := readRepos()
	if len(got) != 1 || !samePath(got[0], b) {
		t.Errorf("repos.json tras olvidar %s: %v", a, got)
	}
	if err := ForgetRepo(t.TempDir()); err != nil {
		t.Errorf("olvidar uno desconocido no es error: %v", err)
	}
}
