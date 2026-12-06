package claude

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"innobytes.tech/bflow/internal/testutil"
)

// wrap es el comando de hook tal como queda en settings.json: sale en 0 si bflow no está.
func wrap(cmd string) string { return "command -v bflow >/dev/null 2>&1 || exit 0; " + cmd }

func TestMergeReplacesWrappedHooks(t *testing.T) {
	cur := `{"hooks": {"Stop": [
  {"hooks": [{"type": "command", "command": "mio-stop"}]},
  {"hooks": [{"type": "command", "command": "command -v bflow >/dev/null 2>&1 || exit 0; bflow hook tokens", "timeout": 5}]}
], "SessionStart": [
  {"hooks": [{"type": "command", "command": "bflow hook session-start"}]}
]},
"statusLine": {"type": "command", "command": "command -v bflow >/dev/null 2>&1 || exit 0; bflow statusline"}}`
	m, out, _, warns := merge(t, cur)
	stop := commands(t, m, "Stop")
	if len(stop) != 2 || stop[0][0] != "mio-stop" || strings.Count(out, "hook tokens") != 2 {
		// 2 = la de Stop y la de SubagentStop; la envuelta vieja no se duplica
		t.Errorf("Stop: lo del usuario y una sola de bflow: %v", stop)
	}
	if strings.Contains(out, `"timeout": 5`) {
		t.Errorf("la entrada envuelta vieja se reemplaza por la del binario:\n%s", out)
	}
	if ss := commands(t, m, "SessionStart"); len(ss) != 1 || !strings.Contains(ss[0][0], "systemMessage") {
		t.Errorf("la forma vieja `bflow hook session-start` se reemplaza por la envuelta: %v", ss)
	}
	if len(warns) != 0 {
		t.Errorf("una statusLine envuelta de bflow no es ajena: %v", warns)
	}
	if !IsBflowCommand("bflow guard --reads") || !IsBflowCommand(wrap("bflow guard --reads")) || IsBflowCommand("echo bflow ") || IsBflowCommand("mio") {
		t.Error("IsBflowCommand reconoce la forma vieja y la envuelta, y nada más")
	}
}

const bflowSettings = `{
  "permissions": {"allow": ["Bash(ls)", "Bash(bflow *)"]},
  "hooks": {
    "Stop": [
      {"hooks": [{"type": "command", "command": "mio-stop"}]},
      {"hooks": [{"type": "command", "command": "command -v bflow >/dev/null 2>&1 || exit 0; bflow hook tokens"}]}
    ],
    "PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "command": "bflow guard --reads"}]}]
  },
  "statusLine": {"type": "command", "command": "command -v bflow >/dev/null 2>&1 || exit 0; bflow statusline"},
  "attribution": {"commit": "", "pr": ""}
}`

func settingsAt(t *testing.T, content string) (root, path string) {
	t.Helper()
	root = testutil.TempDir(t)
	path = filepath.Join(root, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, path
}

func TestRemoveSettingsKeepsUser(t *testing.T) {
	root, path := settingsAt(t, bflowSettings)
	changed, err := Agent{}.RemoveSettings(root)
	if err != nil || !changed {
		t.Fatalf("RemoveSettings: %v %v", changed, err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("queda lo del usuario: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("sigue siendo JSON: %v\n%s", err, b)
	}
	s := string(b)
	for _, gone := range []string{"bflow hook tokens", "bflow guard", "bflow statusline", "Bash(bflow *)", "PreToolUse", "statusLine"} {
		if strings.Contains(s, gone) {
			t.Errorf("debe quitar %q:\n%s", gone, s)
		}
	}
	for _, keep := range []string{"mio-stop", "Bash(ls)", "attribution"} {
		if !strings.Contains(s, keep) {
			t.Errorf("debe conservar %q:\n%s", keep, s)
		}
	}
	if again, err := (Agent{}).RemoveSettings(root); err != nil || again {
		t.Errorf("la segunda vez no cambia nada: %v %v", again, err)
	}
}

func TestRemoveSettingsDeletesEmpty(t *testing.T) {
	root, path := settingsAt(t, `{"permissions":{"allow":["Bash(bflow *)"]},"hooks":{"Stop":[{"hooks":[{"type":"command","command":"command -v bflow >/dev/null 2>&1 || exit 0; bflow hook tokens"}]}]},"statusLine":{"type":"command","command":"bflow statusline"}}`)
	changed, err := Agent{}.RemoveSettings(root)
	if err != nil || !changed {
		t.Fatalf("RemoveSettings: %v %v", changed, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("si queda {} el archivo se borra: %v", err)
	}
	empty := testutil.TempDir(t)
	if changed, err := (Agent{}).RemoveSettings(empty); err != nil || changed {
		t.Errorf("sin settings.json no hay nada que quitar: %v %v", changed, err)
	}
}
