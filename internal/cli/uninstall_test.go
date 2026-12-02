package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	claudeagent "innobytes.tech/bflow/internal/adapters/agent/claude"
	opencodeagent "innobytes.tech/bflow/internal/adapters/agent/opencode"
	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/testutil"
)

// uninstallRepo es un repo con bflow.yaml y estado en .bflow/, con la config global y el home aislados.
func uninstallRepo(t *testing.T, stdin string) (*Env, memSecrets) {
	t.Helper()
	home := setHome(t)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("BFLOW_CONFIG_HOME", filepath.Join(home, "bflowcfg"))
	t.Setenv("BFLOW_PROFILE", "")
	dir := testutil.TempDir(t)
	writeIn(t, dir, "bflow.yaml", "stack: go\n")
	writeIn(t, dir, ".bflow/tasks/X/state.json", "{}")
	sec := memSecrets{}
	return &Env{Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}, Stdin: strings.NewReader(stdin), Dir: dir, Secrets: sec,
		Agent: claudeagent.Agent{}, Tools: []ToolAdapter{claudeagent.Agent{}, opencodeagent.Agent{}}}, sec
}

func pathExists(p string) bool { _, err := os.Stat(p); return err == nil }

func TestUninstallNeedsScope(t *testing.T) {
	env, _ := uninstallRepo(t, "")
	for _, args := range [][]string{{"uninstall"}, {"uninstall", "--purge"}, {"uninstall", "--machine", "--purge"}, {"uninstall", "--yes"}} {
		code, out, raw := runJSON(t, env, args...)
		if code == 0 || out["code"] != "usage" {
			t.Errorf("%v debe ser un error de uso: %d %s", args, code, raw)
		}
	}
	if !pathExists(filepath.Join(env.Dir, "bflow.yaml")) {
		t.Error("un error de uso no borra nada")
	}
}

func TestUninstallCancelled(t *testing.T) {
	for _, stdin := range []string{"n\n", "\n", "no\n", "quizá\n", ""} {
		env, _ := uninstallRepo(t, stdin)
		code, out, raw := runJSON(t, env, "uninstall", "--repo")
		if code == 0 || out["code"] != "cancelled" {
			t.Errorf("stdin %q: %d %s", stdin, code, raw)
		}
		if !pathExists(filepath.Join(env.Dir, "bflow.yaml")) || !pathExists(filepath.Join(env.Dir, ".bflow")) {
			t.Errorf("stdin %q: cancelar no borra nada", stdin)
		}
		if !strings.Contains(env.Stderr.(*bytes.Buffer).String()+raw, "¿Borro todo esto? (s/n)") {
			t.Errorf("stdin %q: debe preguntar", stdin)
		}
	}
	// Confirmar sí borra.
	env, _ := uninstallRepo(t, "s\n")
	if code, out, raw := runJSON(t, env, "uninstall", "--repo"); code != 0 || out["code"] != "uninstalled" {
		t.Fatalf("con s se borra: %d %s", code, raw)
	}
	if pathExists(filepath.Join(env.Dir, "bflow.yaml")) || !pathExists(filepath.Join(env.Dir, ".bflow")) {
		t.Error("--repo quita bflow.yaml y conserva .bflow/")
	}
}

func TestUninstallDryRun(t *testing.T) {
	env, _ := uninstallRepo(t, "s\n")
	code, out, raw := runJSON(t, env, "uninstall", "--repo", "--purge", "--dry-run")
	if code != 0 || out["code"] != "dry_run" {
		t.Fatalf("dry-run: %d %s", code, raw)
	}
	_, text := runText(env, "uninstall", "--repo", "--purge", "--dry-run")
	for _, want := range []string{"borrar " + filepath.Join(env.Dir, "bflow.yaml"), "borrar " + filepath.Join(env.Dir, ".bflow")} {
		if !strings.Contains(text, want) {
			t.Errorf("la lista dice %q:\n%s", want, text)
		}
	}
	if !pathExists(filepath.Join(env.Dir, "bflow.yaml")) || !pathExists(filepath.Join(env.Dir, ".bflow")) {
		t.Error("--dry-run no borra nada")
	}
}

func TestUninstallCredentialKeys(t *testing.T) {
	plane := &config.Config{Tracker: config.Tracker{Adapter: "plane", URL: "https://Plane.Example.com/"}}
	planeAgain := &config.Config{Tracker: config.Tracker{Adapter: "plane", URL: "https://plane.example.com"}}
	ghe := &config.Config{VCS: config.VCS{Host: "github", APIURL: "https://ghe.acme.dev/api/v3"}}
	ghTracker := &config.Config{Tracker: config.Tracker{Adapter: "github"}}
	local := &config.Config{Tracker: config.Tracker{Adapter: "local"}}
	got := credentialKeys([]*config.Config{plane, planeAgain, ghe, ghTracker, local})
	want := []string{"github:ghe.acme.dev", "github:github.com", "plane:plane.example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("claves = %v, quiero %v", got, want)
	}
	if got := credentialKeys(nil); len(got) != 0 {
		t.Errorf("sin configs no hay claves: %v", got)
	}
}

func TestUninstallUnsafeGlobalDir(t *testing.T) {
	env, sec := uninstallRepo(t, "")
	home := os.Getenv("HOME")
	sec["plane:plane.example.com"] = "secreto"
	skill := writeIn(t, home, ".claude/skills/bflow/SKILL.md", "skill")
	mine := writeIn(t, home, "documentos/importante.txt", "mío")
	t.Setenv("BFLOW_CONFIG_HOME", home)

	code, out, raw := runJSON(t, env, "uninstall", "--machine", "--yes")
	if code == 0 || out["code"] != "unsafe_path" {
		t.Fatalf("la config global es el home: %d %s", code, raw)
	}
	if !pathExists(mine) || !pathExists(skill) || len(sec) != 1 {
		t.Errorf("unsafe_path no borra nada: %v %v %v", pathExists(mine), pathExists(skill), sec)
	}
	c := &Ctx{Env: env}
	if _, err := uninstallMachinePlan(c, home); err == nil {
		t.Error("uninstallMachinePlan debe fallar con el home como config global")
	}
	vol := filepath.VolumeName(home) + string(filepath.Separator)
	t.Setenv("BFLOW_CONFIG_HOME", vol)
	if _, err := uninstallMachinePlan(c, home); err == nil {
		t.Errorf("la raíz del volumen %q tampoco es válida", vol)
	}
}

func TestUninstallInvalidConfig(t *testing.T) {
	env, _ := uninstallRepo(t, "")
	yml := filepath.Join(env.Dir, "bflow.yaml")
	if err := os.WriteFile(yml, []byte("tracker: [no, cierra\nflow: {{{\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, raw := runJSON(t, env, "uninstall", "--repo", "--yes")
	if code != 0 || out["code"] != "uninstalled" || pathExists(yml) {
		t.Errorf("con un bflow.yaml inválido igual desinstala: %d %s", code, raw)
	}
	// Ya sin bflow.yaml no hay nada que quitar.
	if code, text := runText(env, "uninstall", "--repo", "--yes"); code != 0 || !strings.Contains(text, "nada que quitar") {
		t.Errorf("sin nada que quitar sale en 0: %d %s", code, text)
	}
}

func TestUninstallPartial(t *testing.T) {
	env, _ := uninstallRepo(t, "")
	c := &Ctx{Env: env}
	// Un directorio con contenido no se puede borrar como archivo.
	stuck := filepath.Join(env.Dir, "atascado")
	writeIn(t, stuck, "dentro.txt", "x")
	good := writeIn(t, env.Dir, "bflow.yaml", "stack: go\n")
	failed := applyUninstall(c, []uninstallItem{{Kind: "file", Target: stuck}, {Kind: "file", Target: good}})
	if len(failed) != 1 || failed[0].Target != stuck || failed[0].Err == "" {
		t.Fatalf("lista los que fallaron: %+v", failed)
	}
	if pathExists(good) {
		t.Error("tras un fallo sigue con los demás")
	}
}
