package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	claudefiles "innobytes.tech/bflow/adapters/claude"
)

// hookCommands lista cada comando de adapters/claude/settings.json (hooks y statusLine) por evento.
func hookCommands(t *testing.T) map[string]string {
	t.Helper()
	var s struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
		StatusLine struct {
			Command string `json:"command"`
		} `json:"statusLine"`
	}
	if err := json.Unmarshal(claudefiles.Settings, &s); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{"statusLine": s.StatusLine.Command}
	for ev, entries := range s.Hooks {
		for i, e := range entries {
			for j, h := range e.Hooks {
				out[ev+"#"+string(rune('0'+i))+string(rune('0'+j))] = h.Command
			}
		}
	}
	return out
}

// shRun corre un comando como lo hace Claude Code (un shell POSIX) con solo path en el PATH.
func shRun(t *testing.T, sh, path, dir, stdin, command string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(sh, "-c", command)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+path)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	return out.String(), errb.String(), code
}

func TestHooksWithoutBflowOnPath(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sin sh: los hooks de Claude Code necesitan un shell POSIX")
	}
	cmds := hookCommands(t)
	if len(cmds) < 8 {
		t.Fatalf("faltan hooks en settings.json: %v", cmds)
	}
	for name, command := range cmds {
		out, errOut, code := shRun(t, sh, filepath.Dir(sh), t.TempDir(), "{}", command)
		if code != 0 || errOut != "" {
			t.Errorf("%s sin bflow debe salir en 0 y en silencio: %d %q\n%s", name, code, errOut, command)
		}
		if !strings.HasPrefix(name, "SessionStart") {
			if out != "" {
				t.Errorf("%s no debe imprimir nada: %q", name, out)
			}
			continue
		}
		var msg struct {
			SystemMessage string `json:"systemMessage"`
		}
		if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &msg); err != nil || strings.Count(strings.TrimSpace(out), "\n") != 0 {
			t.Fatalf("SessionStart imprime una línea JSON: %v %q", err, out)
		}
		for _, want := range []string{"bflow no está instalado", "https://github.com/innobytestech/bflow#instalar", "bflow setup"} {
			if !strings.Contains(msg.SystemMessage, want) {
				t.Errorf("el aviso debe decir %q: %q", want, msg.SystemMessage)
			}
		}
	}
}

func TestHooksWithBflowKeepExit(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sin sh: los hooks de Claude Code necesitan un shell POSIX")
	}
	r, _ := gitRepo(t, "stack: go\nvcs: { base_branch: dev }\nguard: { forbid_coauthor: true }\n")
	path := filepath.Dir(binary) + string(os.PathListSeparator) + filepath.Dir(sh)
	var guard string
	for name, command := range hookCommands(t) {
		if strings.HasPrefix(name, "PreToolUse") && strings.Contains(command, "guard --reads") {
			guard = command
		}
	}
	if !strings.HasPrefix(guard, "command -v bflow >/dev/null 2>&1 ||") {
		t.Fatalf("el hook del guard va envuelto: %q", guard)
	}
	out, errOut, code := shRun(t, sh, path, r.dir, preToolUse(r.dir, "Bash", map[string]any{"command": "git push origin dev"}), guard)
	if code != 2 || !strings.Contains(errOut, "dev") {
		t.Errorf("el guard sigue bloqueando con exit 2 y su mensaje: %d %q", code, errOut)
	}
	out, errOut, code = shRun(t, sh, path, r.dir, preToolUse(r.dir, "Bash", map[string]any{"command": "go test ./..."}), guard)
	if code != 0 || out != "" || errOut != "" {
		t.Errorf("lo permitido sigue en silencio: %d %q %q", code, out, errOut)
	}
}
