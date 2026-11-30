package share

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

func put(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func bflowDir(t *testing.T) string {
	d := filepath.Join(testutil.TempDir(t), ".bflow")
	put(t, d, "log.jsonl", `{"id":"X-1","event":"start","by":"ana"}`+"\n")
	put(t, d, "tasks/X-1/state.json", `{"schema":1}`)
	put(t, d, "tasks/X-1/walkthrough.md", "# recorrido\n")
	put(t, d, "tasks/X-1/reports/review-map.md", "🔴 a.go\n")
	put(t, d, "tasks/X-1/frozen-tests.json", `{"a_test.go":"abc"}`)
	put(t, d, "tasks/X-1/calls.jsonl", `{"ts":"t","agent":"implementer","input":10,"output":5,"msg":"msg_01","prompt":"todo el prompt"}`+"\n")
	put(t, d, "tasks/X-1/check.json", `{"sha":"a","result":"FAIL","steps":[{"name":"test","status":"fail","secs":3,"tail":"DSN=postgres://u:p@h","fails":["x"]}]}`)
	put(t, d, "tasks/X-1/checks/abc123.json", `{"sha":"abc123","steps":[{"name":"test","tail":"salida"}]}`)
	// Lo que nunca sale.
	put(t, d, "tasks/X-1/check.md", "salida completa")
	put(t, d, "tasks/X-1/reads.jsonl", "{}\n")
	put(t, d, "tasks/X-1/reads-all.jsonl", "{}\n")
	put(t, d, "tasks/X-1/frozen-tests/a_test.go", "package a")
	put(t, d, "tasks/X-1/impl-notes.txt", "notas")
	put(t, d, "cache/plane.json", "{}")
	put(t, d, "team/bob/log.jsonl", "{}\n")
	put(t, d, "local/X-1.json", "{}")
	put(t, d, ".gitignore", "*\n")
	return d
}

func TestCollectWhitelist(t *testing.T) {
	red, _ := NewRedactor(nil)
	files, err := Collect(bflowDir(t), red, []string{"tasks/*/walkthrough.md"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range files {
		got[f.Path] = string(f.Data)
	}
	want := []string{"log.jsonl", "tasks/X-1/state.json", "tasks/X-1/reports/review-map.md", "tasks/X-1/frozen-tests.json",
		"tasks/X-1/calls.jsonl", "tasks/X-1/check.json", "tasks/X-1/checks/abc123.json"}
	if len(got) != len(want) {
		t.Errorf("salen %d archivos, want %d: %v", len(got), len(want), keys(got))
	}
	for _, w := range want {
		if _, ok := got[w]; !ok {
			t.Errorf("falta %s", w)
		}
	}
	if _, ok := got["tasks/X-1/walkthrough.md"]; ok {
		t.Error("share.exclude no se respetó")
	}
	var call map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(got["tasks/X-1/calls.jsonl"])), &call); err != nil {
		t.Fatal(err)
	}
	if call["prompt"] != nil || call["msg"] != nil || call["input"] != float64(10) {
		t.Errorf("calls solo con los campos de medir: %v", call)
	}
	for _, p := range []string{"tasks/X-1/check.json", "tasks/X-1/checks/abc123.json"} {
		if strings.Contains(got[p], "tail") || strings.Contains(got[p], "fails") || strings.Contains(got[p], "postgres") {
			t.Errorf("%s sin la salida de los pasos: %s", p, got[p])
		}
	}
	if !strings.Contains(got["tasks/X-1/check.json"], `"secs":3`) {
		t.Errorf("los tiempos se quedan: %s", got["tasks/X-1/check.json"])
	}
}

func keys(m map[string]string) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func gitT(t *testing.T, dir string, args ...string) string {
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

func clones(t *testing.T) (a, b string) {
	root := testutil.TempDir(t)
	remote := filepath.Join(root, "remote.git")
	gitT(t, root, "init", "--bare", "-b", "dev", remote)
	a, b = filepath.Join(root, "a"), filepath.Join(root, "b")
	gitT(t, root, "clone", remote, a)
	put(t, a, "README.md", "hola\n")
	gitT(t, a, "add", ".")
	gitT(t, a, "commit", "-m", "inicio")
	gitT(t, a, "push", "origin", "dev")
	gitT(t, root, "clone", remote, b)
	for _, d := range []string{a, b} {
		gitT(t, d, "config", "user.name", "t")
		gitT(t, d, "config", "user.email", "t@t")
	}
	return a, b
}

func TestPublishAndPull(t *testing.T) {
	ctx := context.Background()
	a, b := clones(t)
	ga, gb := Git{Dir: a, Remote: "origin"}, Git{Dir: b, Remote: "origin"}
	files := []File{{Path: "log.jsonl", Data: []byte("{}\n")}, {Path: "tasks/X-1/state.json", Data: []byte(`{"a":1}`)}}

	c1, err := ga.Publish(ctx, "ana", files, "uno")
	if err != nil {
		t.Fatal(err)
	}
	if again, err := ga.Publish(ctx, "ana", files, "dos"); err != nil || again != c1 {
		t.Errorf("sin cambios no hay commit nuevo: %s vs %s (%v)", again, c1, err)
	}
	files[1].Data = []byte(`{"a":2}`)
	c2, err := ga.Publish(ctx, "ana", files, "tres")
	if err != nil {
		t.Fatal(err)
	}
	if parent := gitT(t, a, "rev-parse", c2+"^"); parent != c1 {
		t.Errorf("el commit nuevo va encima del anterior (push sin forzar): %s", parent)
	}
	// No son ramas: no ensucian la lista de ramas del remoto.
	if br := gitT(t, b, "ls-remote", "--heads", "origin"); strings.Contains(br, "bflow") {
		t.Errorf("la ref aparece como rama: %s", br)
	}
	// La de b misma no se materializa; la de ana sí.
	if _, err := gb.Publish(ctx, "bob", []File{{Path: "log.jsonl", Data: []byte("bob\n")}}, "bob"); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(b, ".bflow", "team")
	put(t, dest, "ana/viejo.md", "de una corrida anterior")
	got, err := gb.Pull(ctx, "bob", dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "ana" {
		t.Fatalf("pull: %v", got)
	}
	if st, _ := os.ReadFile(filepath.Join(dest, "ana", "tasks", "X-1", "state.json")); string(st) != `{"a":2}` {
		t.Errorf("materializado: %q", st)
	}
	if _, err := os.Stat(filepath.Join(dest, "ana", "viejo.md")); !os.IsNotExist(err) {
		t.Error("lo de una corrida anterior se borra")
	}
	if _, err := os.Stat(filepath.Join(dest, "bob")); !os.IsNotExist(err) {
		t.Error("la propia no se materializa")
	}
	// Otro clon de ana que publica sin haber visto el último commit avanza
	// encima de lo del remoto, sin forzar.
	if _, err := gb.Publish(ctx, "ana", []File{{Path: "log.jsonl", Data: []byte("desde b\n")}}, "b"); err != nil {
		t.Fatalf("publicar desde otro clon: %v", err)
	}
}

func TestPublishNeedsSlug(t *testing.T) {
	a, _ := clones(t)
	if _, err := (Git{Dir: a}).Publish(context.Background(), "", nil, "x"); err == nil {
		t.Error("sin persona no se publica")
	}
}

// Un árbol armado a mano con ".." (alguien con push puede subirlo) no escribe
// fuera de la carpeta de la persona.
func TestMaterializeRejectsEscapingPaths(t *testing.T) {
	a, _ := clones(t)
	hash := func(typ string, body []byte) string {
		cmd := exec.Command("git", "hash-object", "-t", typ, "-w", "--literally", "--stdin")
		cmd.Dir = a
		cmd.Stdin = strings.NewReader(string(body))
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("hash-object %s: %v", typ, err)
		}
		return strings.TrimSpace(string(out))
	}
	raw := func(hex string) []byte {
		b := make([]byte, 20)
		for i := range b {
			var v byte
			for _, c := range hex[2*i : 2*i+2] {
				v <<= 4
				switch {
				case c >= '0' && c <= '9':
					v |= byte(c - '0')
				default:
					v |= byte(c-'a') + 10
				}
			}
			b[i] = v
		}
		return b
	}
	blob := hash("blob", []byte("pwned"))
	inner := hash("tree", append([]byte("100644 evil.txt\x00"), raw(blob)...))
	okEntry := append([]byte("100644 log.jsonl\x00"), raw(blob)...)
	root := hash("tree", append(append([]byte("40000 ..\x00"), raw(inner)...), okEntry...))
	dest := filepath.Join(testutil.TempDir(t), "team", "mallory")
	if err := (Git{Dir: a}).materialize(context.Background(), root, dest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dest), "evil.txt")); !os.IsNotExist(err) {
		t.Fatalf("escribió fuera de la carpeta de la persona: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "log.jsonl")); string(b) != "pwned" {
		t.Errorf("lo demás sí se escribe: %q", b)
	}
}
