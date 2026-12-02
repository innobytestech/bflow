package claude_test

import (
	"encoding/json"
	"os"
	"testing"
)

func TestClaudeSettingsNotifyHooks(t *testing.T) {
	b, err := os.ReadFile("settings.json")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	has := func(event, matcher string) bool {
		for _, e := range s.Hooks[event] {
			for _, h := range e.Hooks {
				if h.Command == guardPrefix+"bflow hook notify" && e.Matcher == matcher {
					return true
				}
			}
		}
		return false
	}
	if !has("PreToolUse", "AskUserQuestion") {
		t.Errorf("PreToolUse con matcher AskUserQuestion debe llamar a bflow hook notify: %+v", s.Hooks["PreToolUse"])
	}
	if !has("Notification", "") {
		t.Errorf("Notification debe llamar a bflow hook notify: %+v", s.Hooks["Notification"])
	}
	for _, e := range s.Hooks["PreToolUse"] {
		for _, h := range e.Hooks {
			if h.Command == guardPrefix+"bflow guard --reads" && e.Matcher != "" && containsWord(e.Matcher, "AskUserQuestion") {
				t.Errorf("el guard no debe correr en AskUserQuestion: %q", e.Matcher)
			}
		}
	}
}

func containsWord(s, w string) bool {
	for i := 0; i+len(w) <= len(s); i++ {
		if s[i:i+len(w)] == w {
			return true
		}
	}
	return false
}
