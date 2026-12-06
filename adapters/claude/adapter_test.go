// Package claude contiene los archivos del adaptador de Claude Code que se
// instalan con bflow install claude. Esta prueba los mantiene coherentes con bflow.
package claude_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	files "innobytes.tech/bflow/adapters/claude"
	"innobytes.tech/bflow/adapters/leader"
	"innobytes.tech/bflow/internal/cli"
)

var bflowCmd = regexp.MustCompile("`bflow ([a-z][a-z -]*)")

// guardPrefix hace que un hook salga en silencio con 0 si bflow no está en el PATH.
const guardPrefix = "command -v bflow >/dev/null 2>&1 || exit 0; "

func commandExists(t *testing.T, mention string) {
	t.Helper()
	fields := strings.Fields(mention)
	for n := len(fields); n > 0; n-- {
		if slices.Contains(cli.Commands(), strings.Join(fields[:n], " ")) {
			return
		}
	}
	t.Errorf("el adaptador menciona `bflow %s`, que no existe", mention)
}

func TestSettings(t *testing.T) {
	b, err := os.ReadFile("settings.json")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
		StatusLine struct {
			Command string `json:"command"`
		} `json:"statusLine"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatalf("settings.json no es JSON válido: %v", err)
	}
	want := map[string]string{"SessionStart": "bflow hook session-start", "PreToolUse": "bflow guard --reads",
		"Stop": "bflow hook tokens", "SubagentStop": "bflow hook tokens"}
	for event, cmd := range want {
		hs := s.Hooks[event]
		got := ""
		if len(hs) > 0 {
			got = hs[0].Hooks[0].Command
		}
		if event == "SessionStart" {
			// Sin bflow avisa con un systemMessage en vez de salir mudo.
			if !strings.HasPrefix(got, "command -v bflow >/dev/null 2>&1 || {") || !strings.HasSuffix(got, "; "+cmd) ||
				!strings.Contains(got, `{"systemMessage":`) || !strings.Contains(got, "https://github.com/innobytestech/bflow#instalar") || !strings.Contains(got, "bflow setup") {
				t.Errorf("SessionStart debe avisar sin bflow y luego llamar a %q: %q", cmd, got)
			}
		} else if got != guardPrefix+cmd {
			t.Errorf("%s debe llamar a %q envuelto: %q", event, cmd, got)
		}
		commandExists(t, strings.TrimPrefix(cmd, "bflow "))
	}
	if m := s.Hooks["PreToolUse"][0].Matcher; !strings.Contains(m, "Bash") || !strings.Contains(m, "Edit") || !strings.Contains(m, "Write") {
		t.Errorf("el guard debe cubrir Bash, Edit y Write: %q", m)
	}
	if s.StatusLine.Command != guardPrefix+"bflow statusline" {
		t.Errorf("statusLine: %q", s.StatusLine.Command)
	}
}

func TestSkill(t *testing.T) {
	s := string(files.Skill)
	if !strings.HasPrefix(s, "---\nname: bflow\ndescription: ") {
		t.Error("frontmatter con name y description")
	}
	if n := strings.Count(s, "\n"); n > 55 {
		t.Errorf("la skill del leader debe ser corta (máx. 55 líneas): %d", n)
	}
	for _, w := range []string{"MUST", "CRITICAL", "IMPORTANT", "OBLIGATORIO", "PROHIBIDO", "NUNCA", "SIEMPRE", "❌"} {
		if strings.Contains(s, w) {
			t.Errorf("lenguaje enfático %q: las instrucciones van con su porqué", w)
		}
	}
	found := 0
	for _, m := range bflowCmd.FindAllStringSubmatch(s, -1) {
		commandExists(t, strings.TrimSpace(strings.Split(m[1], " --")[0]))
		found++
	}
	if found == 0 {
		t.Error("la skill debe invocar al menos bflow status")
	}
	for _, action := range []string{"`ask`", "`spawn`", "`wait`", "`done`"} {
		if !strings.Contains(s, action) {
			t.Errorf("la skill debe cubrir la acción %s", action)
		}
	}
	for _, skill := range []string{"## discovery", "## approve", "## walkthrough"} {
		if !strings.Contains(s, skill) {
			t.Errorf("falta la sección %s (Next.skill la nombra)", skill)
		}
	}
}

// skillBefore es el sha256 de la skill de Claude tal como salía antes de que
// compartiera cuerpo con el comando de OpenCode (git show <antes>:adapters/claude/skills/bflow/SKILL.md).
// GH-121 cambió a propósito la línea del subagente que falla (mapeo personal y doctor), común a ambas skills.
// GH-213 sumó la sección plan.
// GH-224 reescribió la sección walkthrough (método socrático).
// GH-211 (opciones `human`) y GH-212 (task_dir, sesiones) cambiaron la skill común.
const skillBefore = "54f7ae1a0e613915da21b1f1ea7afcd8d416f933a5c4ce3c8d0025fb6afc1db5"

func TestSkillFromCommonBody(t *testing.T) {
	head, err := os.ReadFile("skill_head.md")
	if err != nil {
		t.Fatal(err)
	}
	want, err := leader.Render(head, map[string]string{"ask_tool": "AskUserQuestion", "plan_mode": "el plan mode de Claude Code (EnterPlanMode; el plan queda al salir con ExitPlanMode)"})
	if err != nil {
		t.Fatalf("leader.Render: %v", err)
	}
	if string(files.Skill) != string(want) {
		t.Error("files.Skill sale de skill_head.md + el cuerpo común con AskUserQuestion")
	}
	sum := sha256.Sum256(files.Skill)
	if got := hex.EncodeToString(sum[:]); got != skillBefore {
		t.Errorf("la skill de Claude debe ser idéntica byte a byte a la de antes (R12): sha256 %s", got)
	}
	s := string(files.Skill)
	if strings.Contains(s, "{{") || strings.Contains(s, "herramienta `question`") {
		t.Error("sin marcadores ni el nombre de la herramienta de preguntas de OpenCode")
	}
}

// R17: el guard ve Read para medir las lecturas del reviewer.
func TestSettingsGuardSeesRead(t *testing.T) {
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
	pre := s.Hooks["PreToolUse"]
	if len(pre) < 1 || pre[0].Matcher != "Bash|Edit|Write|MultiEdit|NotebookEdit|Read|Task|Agent" {
		t.Fatalf("matcher de PreToolUse: %+v", pre)
	}
	if len(pre[0].Hooks) != 1 || pre[0].Hooks[0].Command != guardPrefix+"bflow guard --reads" {
		t.Errorf("PreToolUse llama bflow guard --reads: %+v", pre[0].Hooks)
	}
}

// GH-86 R18: después de cada Bash, bflow revisa que no se haya escrito una prueba congelada.
func TestSettingsPostToolUse(t *testing.T) {
	b, err := os.ReadFile("settings.json")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Type    string `json:"type"`
				Command string `json:"command"`
				Timeout int    `json:"timeout"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	post := s.Hooks["PostToolUse"]
	if len(post) != 1 || post[0].Matcher != "Bash" || len(post[0].Hooks) != 1 {
		t.Fatalf("PostToolUse con matcher Bash y un comando: %+v", post)
	}
	h := post[0].Hooks[0]
	if h.Type != "command" || h.Command != guardPrefix+"bflow guard --post" || h.Timeout != 10 {
		t.Errorf("hook posterior: %+v", h)
	}
	commandExists(t, "guard")
}

func TestSkillUsesDisplayTag(t *testing.T) {
	s := string(files.Skill)
	if !strings.Contains(s, "display_tag") || !strings.Contains(s, "una sola vez") || strings.Contains(s, "`[<task>]`") {
		t.Error("la skill lleva la regla de display_tag y no la vieja [<task>]")
	}
	head, err := os.ReadFile("skill_head.md")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(head), "display_tag") {
		t.Error("el head del adaptador no agrega reglas de etiqueta")
	}
}
