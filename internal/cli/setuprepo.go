package cli

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/secrets"
)

// setup deja un repo listo de una vez, y al repetirlo lo pone al día: corre
// en orden lo que antes era una lista de comandos (init, connect, tracker
// setup, install de cada herramienta, install git, doctor). Cada paso es
// idempotente; lo que toca a otros (estados en el tracker) se pregunta.

func init() {
	Register(&Command{Name: "setup", Summary: "deja el repo listo (o lo pone al día) en un paso: init si falta, credenciales, estados del tracker, herramientas, hooks de git y doctor: setup [--yes] [--no-git]",
		Setup: func(fs *flag.FlagSet) {
			fs.Bool("yes", false, "no preguntar: lo detectado, los valores por defecto y sí a crear lo que falte")
			fs.Bool("no-git", false, "no instala el guard en los hooks de git")
			fs.String("agent", "", "al crear bflow.yaml: herramientas con adaptador (claude,opencode) o none para cualquier otra")
		},
		Run: runSetup})
}

// setupStep es una línea del resumen.
type setupStep struct {
	Step   string `json:"step"`
	Status string `json:"status"` // ok, changed, warn, fail, skip
	Detail string `json:"detail"`
}

// managedPaths son los archivos del repo que setup puede escribir: los que hay
// que commitear para que el equipo tenga lo mismo.
var managedPaths = []string{config.RepoFile, ".gitignore", ".claude/settings.json", ".claude/agents", ".opencode", "AGENTS.md"}

func runSetup(c *Ctx) output.Envelope {
	if c.DryRun {
		return output.Fail("usage", errors.New("setup no tiene --dry-run: para ver el estado sin cambiar nada, corre bflow doctor"))
	}
	yes := str(c.Flags, "yes") == "true"
	p := newPrompter(c, yes)
	// Los comandos encadenados leen del mismo stdin que las preguntas de setup:
	// con un pipe, dos lectores con búfer se comerían las respuestas del otro.
	// En una terminal se deja tal cual para que el token se lea sin eco.
	sub := *c.Env
	if f, ok := c.Stdin.(*os.File); !ok || !isTerminal(f) {
		sub.Stdin = p.r
	}
	run := func(args ...string) output.Envelope { return dispatch(&sub, c.JSON, args) }

	var steps []setupStep
	add := func(step, status, detail string) { steps = append(steps, setupStep{step, status, detail}) }
	var agents []string
	root := config.FindRoot(c.Dir)
	joined := versioned(root, config.RepoFile)
	finish := func() output.Envelope { return setupEnvelope(c, steps, joined, agents) }

	// 1. bflow.yaml
	if _, err := os.Stat(filepath.Join(root, config.RepoFile)); err != nil {
		args := []string{"init"}
		if yes {
			args = append(args, "--yes")
		}
		tools, err := setupTools(p, root, str(c.Flags, "agent"))
		if err != nil {
			return output.Fail("usage", err)
		}
		if tools != "" {
			args = append(args, "--agent", tools)
		}
		env := run(args...)
		if !env.OK {
			add("bflow.yaml", "fail", envReason(env))
			return finish()
		}
		add("bflow.yaml", "changed", "creado: "+summaryLine(env.Text))
	} else if joined {
		add("bflow.yaml", "ok", "versionado en git: te sumas a un repo con bflow")
	} else {
		add("bflow.yaml", "ok", "ya existe")
	}
	if st, err := ensureProfile(p, root, yes); err != nil {
		return output.Fail("profile_missing", err)
	} else if st.Detail != "" {
		add(st.Step, st.Status, st.Detail)
	}
	cfg, err := config.Load(c.Dir)
	if err != nil {
		add("bflow.yaml", "fail", err.Error())
		return finish()
	}
	root = cfg.Root
	agents = cfg.Agent
	_ = config.RememberRepo(root)

	// 2. .bflow/ fuera del repo
	switch changed, err := ensureIgnored(root); {
	case err != nil:
		add(".gitignore", "warn", "no se pudo agregar .bflow/: "+err.Error())
	case changed:
		add(".gitignore", "changed", ".bflow/ agregado")
	default:
		add(".gitignore", "ok", ".bflow/ ya está ignorado")
	}

	// 3. Credenciales
	sec := secrets.Resolver{Store: c.Secrets, Getenv: os.Getenv}
	if cfg.Tracker.Adapter == "plane" {
		if _, _, err := sec.Get(secrets.Key("plane", cfg.Tracker.URL), "BFLOW_PLANE_TOKEN"); err == nil {
			add("plane", "ok", "token en el llavero o en BFLOW_PLANE_TOKEN")
		} else if yes {
			add("plane", "warn", "sin token: corre bflow connect plane")
		} else {
			env := run("connect", "plane")
			if env.OK {
				add("plane", "changed", "token guardado en el llavero")
			} else {
				add("plane", "warn", envReason(env)+" · después: bflow connect plane")
			}
		}
	}
	if cfg.VCS.Host == "github" || cfg.Tracker.Adapter == "github" {
		host := githubHost(cfg.VCS.APIURL)
		if _, _, err := sec.Get(secrets.Key("github", host), "GH_TOKEN", "GITHUB_TOKEN"); err == nil {
			add("github", "ok", "token en el llavero o en GH_TOKEN")
		} else {
			_, ghErr := exec.Command("gh", "auth", "token", "--hostname", host).Output()
			var env output.Envelope
			switch {
			case ghErr == nil && (yes || p.confirm("¿Uso el token de gh (gh auth token) para "+host+"?")):
				env = run("connect", "github", "--from-gh")
			case !yes:
				env = run("connect", "github")
			}
			switch {
			case env.OK:
				add("github", "changed", "token guardado en el llavero")
			case env.Code == "":
				add("github", "warn", "sin token: corre bflow connect github (o gh auth login y bflow setup)")
			default:
				add("github", "warn", envReason(env)+" · después: bflow connect github")
			}
		}
	}

	// 4. Estados del tracker: crearlos toca a todo el equipo, se pregunta.
	if cfg.Tracker.Adapter != "local" {
		plan := run("tracker", "setup", "--dry-run")
		created := toStrings(plan.Data["created"])
		switch {
		case !plan.OK:
			add("tracker", "warn", envReason(plan))
		case plan.Code == "manual":
			add("tracker", "warn", "crea a mano en "+fmt.Sprint(plan.Data["where"])+": "+strings.Join(toStrings(plan.Data["missing"]), ", "))
		case len(created) == 0:
			add("tracker", "ok", "estados completos")
		case joined:
			add("tracker", "warn", "faltan estados ("+strings.Join(created, ", ")+"): quien configuró el repo corre bflow tracker setup")
		case yes || p.confirm(fmt.Sprintf("Faltan %d estados en %s (%s). ¿Los creo?", len(created), cfg.Tracker.Adapter, strings.Join(created, ", "))):
			if env := run("tracker", "setup"); env.OK {
				add("tracker", "changed", "creados: "+strings.Join(toStrings(env.Data["created"]), ", "))
			} else {
				add("tracker", "warn", envReason(env))
			}
		default:
			add("tracker", "skip", "faltan estados ("+strings.Join(created, ", ")+"): bflow tracker setup")
		}
	}

	// 5. Herramientas de agente: las de agent: en bflow.yaml. Sin ninguna, la
	// herramienta va sin adaptador (bflow prompt leader); render igual mantiene
	// el bloque de AGENTS.md.
	if len(cfg.Agent) == 0 {
		if env := run("render"); env.OK {
			add("agentes", "ok", "sin agent: en bflow.yaml: cualquier herramienta con bflow prompt leader; para Claude Code u OpenCode agrega agent: [claude] y corre bflow setup")
		} else {
			add("agentes", "warn", envReason(env))
		}
	}
	for _, t := range cfg.Agent {
		env := run("install", t)
		if !env.OK {
			add(t, "fail", envReason(env))
			continue
		}
		status, detail := "ok", "skill, hooks y agentes al día"
		if env.Data["changed"] == true || strings.Contains(env.Text, "\n  + ") || strings.Contains(env.Text, "\n  - ") {
			status, detail = "changed", "actualizado"
		}
		if w := toStrings(env.Data["warnings"]); len(w) > 0 {
			status, detail = "warn", strings.Join(w, " · ")
		}
		add(t, status, detail)
	}
	// 6. Guard en git
	if str(c.Flags, "no-git") == "true" {
		add("git hooks", "skip", "--no-git")
	} else {
		env := run("install", "git")
		switch {
		case !env.OK:
			add("git hooks", "warn", envReason(env))
		case len(toStrings(env.Data["warnings"])) > 0:
			add("git hooks", "warn", strings.Join(toStrings(env.Data["warnings"]), " · "))
		case strings.Contains(env.Text, "instalado"):
			add("git hooks", "changed", "pre-commit, commit-msg y pre-push")
		default:
			add("git hooks", "ok", "sin cambios")
		}
	}

	// 7. Doctor: lo que quede mal, con su arreglo.
	doc := run("doctor")
	var bad []string
	if checks, ok := doc.Data["checks"].([]docItem); ok {
		for _, it := range checks {
			if it.Status == "fail" || it.Status == "warn" {
				bad = append(bad, it.Area+": "+it.Detail)
			}
		}
	}
	switch {
	case doc.Data["failed"] != nil && doc.Data["failed"] != 0:
		add("doctor", "fail", strings.Join(bad, " · "))
	case len(bad) > 0:
		add("doctor", "warn", strings.Join(bad, " · "))
	default:
		add("doctor", "ok", "todo en orden")
	}
	return finish()
}

func setupEnvelope(c *Ctx, steps []setupStep, joined bool, agents []string) output.Envelope {
	var b strings.Builder
	failed := 0
	for _, s := range steps {
		mark := map[string]string{"ok": "✅", "changed": "🆕", "warn": "⚠️ ", "fail": "❌", "skip": "⏭️ "}[s.Status]
		if s.Status == "fail" {
			failed++
		}
		fmt.Fprintf(&b, "%s %-11s %s\n", mark, s.Step, s.Detail)
	}
	data := map[string]any{"steps": steps, "failed": failed, "joined": joined}
	if root := config.FindRoot(c.Dir); root != "" {
		if pending := uncommitted(root); len(pending) > 0 {
			data["commit"] = pending
			fmt.Fprintf(&b, "\ncommitea para que el equipo tenga lo mismo:\n  %s\n", strings.Join(pending, "\n  "))
		} else if joined && failed == 0 {
			fmt.Fprintf(&b, "\nsin cambios en archivos versionados\nlisto: %s\n", readyLine(agents))
		}
	}
	env := output.OK("setup", data, nil)
	env.Text = strings.TrimRight(b.String(), "\n")
	if failed > 0 {
		env.OK = false
		env = env.WithExit(output.ExitError)
	}
	return env
}

// readyLine es el cierre de setup en modo joined, según las herramientas del repo.
func readyLine(agents []string) string {
	var tools []string
	for _, a := range agents {
		switch a {
		case "claude":
			tools = append(tools, "Claude Code")
		case "opencode":
			tools = append(tools, "OpenCode")
		}
	}
	if len(tools) == 0 {
		return "usa bflow prompt leader en tu herramienta"
	}
	return "abre " + strings.Join(tools, " u ") + " y usa /bflow"
}

// uncommitted lista los archivos que setup gestiona y tienen cambios sin commitear.
func uncommitted(root string) []string {
	// -z y sin recortar: gitOut quita el espacio inicial de " M ruta" y el
	// primer archivo perdía un carácter.
	args := append([]string{"status", "--porcelain", "-z", "--untracked-files=all", "--"}, managedPaths...)
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	var files []string
	recs := strings.Split(string(out), "\x00")
	for i := 0; i < len(recs); i++ {
		r := recs[i]
		if len(r) <= 3 {
			continue
		}
		files = append(files, r[3:])
		if r[0] == 'R' || r[0] == 'C' {
			i++ // con -z, el renombre trae la ruta de origen en el registro siguiente
		}
	}
	return files
}

// ensureIgnored agrega .bflow/ al .gitignore si git no lo ignora ya.
func ensureIgnored(root string) (bool, error) {
	probe := exec.Command("git", "check-ignore", "-q", ".bflow/x")
	probe.Dir = root
	if probe.Run() == nil {
		return false, nil
	}
	path := filepath.Join(root, ".gitignore")
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	s := string(b)
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	return true, os.WriteFile(path, []byte(s+"# estado local de bflow (bflow share push lo comparte sin secretos)\n.bflow/\n"), 0o644)
}

// githubHost es el host de la API de GitHub para la llave del llavero.
func githubHost(apiURL string) string {
	if apiURL != "" {
		if u, err := url.Parse(apiURL); err == nil && u.Host != "" {
			return u.Host
		}
	}
	return "github.com"
}

func (p *prompter) confirm(q string) bool {
	return !strings.HasPrefix(strings.ToLower(p.ask(q+" (s/n)", "s")), "n")
}

func envReason(env output.Envelope) string {
	for _, k := range []string{"reason", "error", "message"} {
		if s, ok := env.Data[k].(string); ok && s != "" {
			return s
		}
	}
	if env.Text != "" {
		return summaryLine(env.Text)
	}
	return env.Code
}

func summaryLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return s
}

func toStrings(v any) []string {
	switch l := v.(type) {
	case []string:
		return l
	case []any:
		out := make([]string, 0, len(l))
		for _, x := range l {
			out = append(out, fmt.Sprint(x))
		}
		return out
	}
	return nil
}

// setupTools decide las herramientas de un bflow.yaml nuevo: la bandera, lo que
// el repo ya usa (.claude, .opencode) o, si no se nota nada, la pregunta.
// Devuelve el valor de init --agent ("" = ninguna).
func setupTools(p *prompter, root, flagVal string) (string, error) {
	if flagVal == "none" {
		return "", nil
	}
	if flagVal != "" {
		if _, err := parseAgentFlag(flagVal); err != nil {
			return "", err
		}
		return flagVal, nil
	}
	if usesClaude(root) || usesOpenCode(root) {
		return "", nil // init los detecta
	}
	opts := []string{"claude", "opencode", "claude,opencode", ""}
	labels := []string{"Claude Code", "OpenCode", "las dos", "otra (Codex, Antigravity, Cursor…: sin adaptador)"}
	return opts[p.choose("¿Con qué herramienta trabajan en este repo?", labels, 0)], nil
}

// versioned dice si rel está en el índice de git de root; false sin git.
func versioned(root, rel string) bool {
	cmd := exec.Command("git", "ls-files", "--error-unmatch", "--", rel)
	cmd.Dir = root
	return cmd.Run() == nil
}

// ensureProfile deja en la config global el perfil que nombra bflow.yaml: lo
// crea desde shared_profile o lo pide; con yes y sin datos falla con profile_missing.
func ensureProfile(p *prompter, root string, yes bool) (setupStep, error) {
	step := setupStep{Step: "perfil", Status: "ok"}
	b, err := os.ReadFile(filepath.Join(root, config.RepoFile))
	if err != nil {
		return step, nil
	}
	var doc struct {
		Profile       string         `yaml:"profile"`
		SharedProfile map[string]any `yaml:"shared_profile"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil || doc.Profile == "" {
		step.Detail = "bflow.yaml no usa un perfil"
		return step, nil
	}
	name := doc.Profile
	profiles, err := config.LoadProfiles()
	if err != nil {
		return step, err
	}
	if _, ok := profiles[name]; ok {
		step.Detail = name + " en tu config global"
		return step, nil
	}
	if len(doc.SharedProfile) > 0 {
		if err := config.ValidateSharedProfile(doc.SharedProfile); err != nil {
			return step, err
		}
		if err := config.SaveProfile(name, doc.SharedProfile); err != nil {
			return step, err
		}
		step.Status, step.Detail = "changed", name+" guardado desde shared_profile de bflow.yaml"
		return step, nil
	}
	if yes {
		return step, fmt.Errorf("el perfil %q de bflow.yaml no existe en tu config global y el repo no trae shared_profile: importa uno con `bflow profile import <archivo>` o créalo con `bflow profile add <p> --tracker ... --url ... --workspace ... --host ... --base ...` (con <p> = %s)", name, name)
	}
	vals := map[string]any{}
	tr := map[string]any{"adapter": p.ask("Tracker del perfil "+name+" (local, plane, github)", "local")}
	if tr["adapter"] == "plane" {
		tr["url"] = p.ask("URL de Plane", "")
		tr["workspace"] = p.ask("Workspace de Plane (slug)", "")
	}
	vals["tracker"] = tr
	vals["vcs"] = map[string]any{"host": p.ask("Host del repo (github, gitlab, none)", "github"), "base_branch": p.ask("Rama base de los PR", "main")}
	if err := config.SaveProfile(name, vals); err != nil {
		return step, err
	}
	step.Status, step.Detail = "changed", name+" creado con tus respuestas"
	return step, nil
}
