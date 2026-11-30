package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/guard"
	"innobytes.tech/bflow/internal/output"
)

// Los hooks de git aplican las reglas del guard que valen para cualquiera que
// commitee, sea una persona o un agente de cualquier herramienta: no meter
// .bflow/ ni .env al repo, no tocar pruebas congeladas, el tamaño del diff, sin
// Co-Authored-By y nada a ramas protegidas ni forzado. Las que son solo de
// agentes (human_file, leader_code) se quedan en el guard de cada herramienta.
// git commit/push --no-verify los salta, como cualquier hook.

var gitHooks = []string{"pre-commit", "commit-msg", "pre-push"}

const gitHookMark = "# bflow:git-hook (generado por bflow install git; el hook que había quedó en <nombre>.pre-bflow)"

// chained es el sufijo del hook que ya existía: el nuestro lo llama después.
const chained = ".pre-bflow"

func gitHookScript(name string) string {
	// pre-push recibe las refs por stdin: se guarda para pasárselo también al hook anterior.
	run := "bflow hook git " + name + " \"$@\" || exit $?\n" +
		"if [ -x \"$0" + chained + "\" ]; then exec \"$0" + chained + "\" \"$@\"; fi\n"
	if name == "pre-push" {
		run = "input=$(cat)\n" +
			"printf '%s\\n' \"$input\" | bflow hook git " + name + " \"$@\" || exit $?\n" +
			"if [ -x \"$0" + chained + "\" ]; then printf '%s\\n' \"$input\" | \"$0" + chained + "\" \"$@\"; exit $?; fi\n"
	}
	return "#!/bin/sh\n" + gitHookMark + "\n" +
		"command -v bflow >/dev/null 2>&1 || { echo \"bflow no está en el PATH: el guard de git no corrió\" >&2; exit 0; }\n" + run
}

func gitOutIn(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// runInstallGit instala los hooks en la carpeta efectiva de hooks (respeta
// core.hooksPath y la comparten todos los worktrees). Un hook ajeno no se
// pisa: se renombra a <nombre>.pre-bflow y el nuestro lo llama al final.
func runInstallGit(c *Ctx) output.Envelope {
	root := config.FindRoot(c.Dir)
	dir, err := gitOutIn(root, "rev-parse", "--git-path", "hooks")
	if err != nil {
		return output.Fail("no_git", errors.New("install git necesita un repo git"))
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fail(err)
	}
	var lines, chainedHooks []string
	for _, name := range gitHooks {
		p := filepath.Join(dir, name)
		want := gitHookScript(name)
		have, err := os.ReadFile(p)
		switch {
		case err == nil && strings.Contains(string(have), gitHookMark):
			if string(have) == want {
				lines = append(lines, name+": sin cambios")
				continue
			}
		case err == nil:
			if _, err := os.Stat(p + chained); err == nil {
				return output.Fail("hook_conflict", fmt.Errorf("%s no es de bflow y ya existe %s%s: revísalos a mano", p, p, chained))
			}
			if err := os.Rename(p, p+chained); err != nil {
				return fail(err)
			}
			chainedHooks = append(chainedHooks, name)
		case !errors.Is(err, os.ErrNotExist):
			return fail(err)
		}
		if err := os.WriteFile(p, []byte(want), 0o755); err != nil {
			return fail(err)
		}
		lines = append(lines, name+": instalado")
	}
	text := "hooks de git en " + dir + "\n" + strings.Join(lines, "\n")
	if len(chainedHooks) > 0 {
		text += "\nlos que había siguen corriendo después: " + strings.Join(chainedHooks, ", ") + " (" + chained + ")"
	}
	var warns []string
	// husky regenera .husky/_ en cada npm install: lo de ahí se pierde sin aviso.
	if strings.Contains(filepath.ToSlash(dir), ".husky") {
		warns = append(warns, "core.hooksPath es de husky ("+dir+"): husky reescribe esa carpeta en cada npm install y el guard desaparecería. Agrega `bflow hook git pre-commit`, `bflow hook git commit-msg \"$1\"` y `bflow hook git pre-push` a .husky/pre-commit, .husky/commit-msg y .husky/pre-push.")
	}
	env := output.OK("installed", map[string]any{"hooks": dir, "chained": chainedHooks, "warnings": orEmpty(warns)}, nil)
	for _, w := range warns {
		text += "\nAVISO: " + w
	}
	env.Text = text
	return env
}

func init() {
	Register(&Command{Name: "hook git", Summary: "lo llaman los hooks de git que instala bflow install git: hook git pre-commit|commit-msg|pre-push", Run: runHookGit})
}

func runHookGit(c *Ctx) output.Envelope {
	if len(c.Args) == 0 {
		return output.Fail("usage", errors.New("uso: bflow hook git pre-commit|commit-msg|pre-push"))
	}
	cfg, err := config.Load(c.Dir)
	if err != nil {
		// Sin bflow.yaml válido el guard no sabe nada: no bloquea.
		return output.OK("allowed", nil, nil)
	}
	var d guard.Decision
	switch c.Args[0] {
	case "pre-commit":
		d = gitPreCommit(c, cfg)
	case "commit-msg":
		if len(c.Args) < 2 {
			return output.Fail("usage", errors.New("commit-msg recibe la ruta del mensaje"))
		}
		d = gitCommitMsg(cfg, c.Args[1])
	case "pre-push":
		d = gitPrePush(cfg, c.Stdin)
	default:
		return output.Fail("usage", fmt.Errorf("hook de git desconocido: %s", c.Args[0]))
	}
	if d.Allow {
		env := output.OK("allowed", nil, nil)
		env.Quiet = !c.JSON
		return env
	}
	fmt.Fprintln(c.Stderr, "bflow guard: "+d.Reason+" (git --no-verify lo salta; hazlo solo si sabes por qué)")
	return output.Rejected(d.Rule, d.Reason)
}

// gitRules son las reglas del guard que aplican a lo que entra a un commit.
var gitRules = []string{"env_file", "bflow_state", "frozen_test"}

func gitPreCommit(c *Ctx, cfg *config.Config) guard.Decision {
	staged, err := gitOutIn(cfg.Root, "diff", "--cached", "--name-only", "--no-renames", "-z")
	if err != nil {
		return guard.Decision{Allow: true}
	}
	gc := taskGuardContext(c, cfg)
	for _, p := range strings.Split(staged, "\x00") {
		if p == "" {
			continue
		}
		// Como subagente: las reglas de la sesión principal no aplican a un commit.
		d := guard.Evaluate(guard.Action{Tool: guard.Write, Path: filepath.Join(cfg.Root, filepath.FromSlash(p)), Subagent: true}, gc)
		if !d.Allow && slices.Contains(gitRules, d.Rule) {
			if d.Rule == "bflow_state" {
				d.Rule, d.Reason = "bflow_tracked", p+" es estado de bflow: .bflow/ no entra al repo (bflow commitea la spec)."
			}
			if d.Rule == "frozen_test" {
				d.Reason = p + " es una prueba congelada al aprobar el contrato: restáurala, o que una persona corra bflow freeze --allow."
			}
			return d
		}
	}
	if cfg.Guard.MaxDiffLines > 0 {
		if n, err := diffLines(cfg); err == nil && n > cfg.Guard.MaxDiffLines {
			return guard.Decision{Rule: "diff_size", Reason: fmt.Sprintf("el diff de la tarea suma %d líneas y el máximo es %d: divide el cambio.", n, cfg.Guard.MaxDiffLines)}
		}
	}
	return guard.Decision{Allow: true}
}

// taskGuardContext es el contexto del guard con la fase y las pruebas
// congeladas de la tarea de la rama actual. Solo por la rama: en otra rama (dev,
// una ajena) la única tarea en curso no aplica. Lee el estado local, sin tracker.
func taskGuardContext(c *Ctx, cfg *config.Config) guard.Context {
	gc := guardContext(cfg)
	if c.Build == nil {
		return gc
	}
	branch, err := gitOutIn(cfg.Root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || branch == "" || branch == "HEAD" {
		return gc
	}
	e, err := c.Build(cfg.Root)
	if err != nil {
		return gc
	}
	recs, err := e.Store.List()
	if err != nil {
		return gc
	}
	for _, r := range recs {
		if r.Branch == branch {
			gc.Phase = r.Flow.Phase
			gc.Frozen = e.Frozen(r.Flow.ID)
			break
		}
	}
	return gc
}

var coauthorTrailer = regexp.MustCompile(`(?im)^\s*co-authored-by:`)

func gitCommitMsg(cfg *config.Config, path string) guard.Decision {
	if !cfg.Guard.ForbidCoauthor {
		return guard.Decision{Allow: true}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return guard.Decision{Allow: true}
	}
	if coauthorTrailer.Match(b) {
		return guard.Decision{Rule: "coauthor", Reason: "este repo no usa el trailer Co-Authored-By en los commits."}
	}
	return guard.Decision{Allow: true}
}

// gitPrePush lee "<ref local> <sha local> <ref remota> <sha remota>" por línea.
func gitPrePush(cfg *config.Config, in io.Reader) guard.Decision {
	if in == nil {
		return guard.Decision{Allow: true}
	}
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 4 {
			continue
		}
		localSHA, remoteRef, remoteSHA := f[1], f[2], f[3]
		branch, ok := strings.CutPrefix(remoteRef, "refs/heads/")
		if !ok {
			continue // refs/bflow/*, tags: no son ramas
		}
		if slices.Contains(cfg.VCS.ProtectedBranches, branch) {
			return guard.Decision{Rule: "protected_branch", Reason: "no se empuja a " + branch + ": los cambios llegan por PR."}
		}
		if strings.Trim(remoteSHA, "0") == "" || strings.Trim(localSHA, "0") == "" {
			continue // rama nueva o borrada
		}
		// Forzado: lo que hay en el remoto no es ancestro de lo que se empuja.
		if _, err := gitOutIn(cfg.Root, "merge-base", "--is-ancestor", remoteSHA, localSHA); err != nil {
			if _, known := gitOutIn(cfg.Root, "cat-file", "-e", remoteSHA+"^{commit}"); known != nil {
				continue // no lo tenemos: git rechazará el push sin --force de todos modos
			}
			return guard.Decision{Rule: "force_push", Reason: "push forzado a " + branch + ": reescribe historia compartida."}
		}
	}
	return guard.Decision{Allow: true}
}
