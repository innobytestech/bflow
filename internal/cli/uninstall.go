package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"innobytes.tech/bflow/internal/config"
	"innobytes.tech/bflow/internal/output"
	"innobytes.tech/bflow/internal/secrets"
)

func init() {
	Register(&Command{Name: "uninstall", Summary: "quita bflow del repo o de la máquina: uninstall --repo [--purge] | --machine [--yes] [--dry-run]",
		Setup: func(fs *flag.FlagSet) {
			for _, f := range []string{"repo", "machine", "purge", "yes"} {
				fs.Bool(f, false, "")
			}
		},
		Run: runUninstall})
}

// uninstallItem es una línea del plan: lo que uninstall quita o borra.
type uninstallItem struct {
	Kind   string `json:"kind"`   // file, dir, emptydir, settings, block, githook, keyring, repos
	Target string `json:"target"` // ruta absoluta o clave del llavero
	Detail string `json:"detail,omitempty"`
	Err    string `json:"error,omitempty"`
}

func (it uninstallItem) line() string {
	switch it.Kind {
	case "settings":
		return "quitar lo de bflow de " + it.Target
	case "block":
		return "quitar lo que agregó bflow en " + it.Target
	case "githook":
		return "quitar el hook de git " + it.Target
	case "keyring":
		return "borrar la clave del llavero " + it.Target
	case "repos":
		return "olvidar el repo " + it.Target + " en repos.json"
	case "emptydir":
		return "borrar " + it.Target + " si queda vacía"
	}
	return "borrar " + it.Target
}

func runUninstall(c *Ctx) output.Envelope {
	repo, machine := str(c.Flags, "repo") == "true", str(c.Flags, "machine") == "true"
	purge, yes := str(c.Flags, "purge") == "true", str(c.Flags, "yes") == "true"
	switch {
	case !repo && !machine:
		return output.Fail("usage", errors.New("indica qué quitar: bflow uninstall --repo [--purge] o bflow uninstall --machine"))
	case purge && !repo:
		return output.Fail("usage", errors.New("--purge va con --repo"))
	}
	var items []uninstallItem
	if repo {
		items = append(items, uninstallRepoPlan(c, config.FindRoot(c.Dir), purge)...)
	}
	if machine {
		home, err := os.UserHomeDir()
		if err != nil {
			return output.Fail("error", err)
		}
		m, err := uninstallMachinePlan(c, home)
		if err != nil {
			return output.Fail("unsafe_path", err)
		}
		items = append(items, m...)
	}
	var b strings.Builder
	for _, it := range items {
		b.WriteString(it.line() + "\n")
	}
	if machine {
		if exe, err := os.Executable(); err == nil {
			fmt.Fprintf(&b, "el binario no se borra: bórralo a mano (%s)\n", exe)
		}
	}
	list := strings.TrimRight(b.String(), "\n")
	if len(items) == 0 {
		env := output.OK("nothing_to_remove", map[string]any{"items": []uninstallItem{}}, nil)
		env.Text = "nada que quitar"
		return env
	}
	if c.DryRun {
		env := output.OK("dry_run", map[string]any{"items": items}, nil)
		env.Text = "se quitaría:\n" + list
		return env
	}
	if !yes {
		fmt.Fprintln(c.Stderr, list)
		p := newPrompter(c, false)
		switch strings.ToLower(p.ask("¿Borro todo esto? (s/n)", "n")) {
		case "s", "si", "sí", "y", "yes":
		default:
			return output.Fail("cancelled", errors.New("cancelado: no se borró nada"))
		}
	}
	failed := applyUninstall(c, items)
	if len(failed) > 0 {
		var fl []string
		for _, f := range failed {
			fl = append(fl, f.Target+": "+f.Err)
		}
		env := output.Fail("partial", fmt.Errorf("no se pudo quitar:\n  %s", strings.Join(fl, "\n  ")))
		env.Data["failed"] = failed
		return env
	}
	env := output.OK("uninstalled", map[string]any{"items": items}, nil)
	env.Text = "quitado:\n" + list
	return env
}

func fileHas(path, sub string) bool {
	b, err := os.ReadFile(path)
	return err == nil && strings.Contains(string(b), sub)
}

func pathPresent(p string) bool { _, err := os.Lstat(p); return err == nil }

// gitHooksDir es la carpeta efectiva de hooks de root, o "" sin git.
func gitHooksDir(root string) string {
	dir, err := gitOutIn(root, "rev-parse", "--git-path", "hooks")
	if err != nil || dir == "" {
		return ""
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	return dir
}

func uninstallRepoPlan(c *Ctx, root string, purge bool) []uninstallItem {
	var items []uninstallItem
	seen := map[string]bool{}
	add := func(it uninstallItem) {
		if k := it.Kind + "|" + it.Target; !seen[k] {
			seen[k] = true
			items = append(items, it)
		}
	}
	for _, t := range c.tools() {
		if _, ok := t.(SettingsRemover); ok {
			if p := filepath.Join(root, ".claude", "settings.json"); fileHas(p, "bflow") {
				add(uninstallItem{Kind: "settings", Target: p, Detail: t.Name()})
			}
		}
		for _, rel := range t.GeneratedAgents(root) {
			add(uninstallItem{Kind: "file", Target: filepath.Join(root, filepath.FromSlash(rel))})
		}
	}
	if p := filepath.Join(root, ".opencode", "plugins", "bflow2"); pathPresent(p) {
		add(uninstallItem{Kind: "emptydir", Target: p})
	}
	if p := filepath.Join(root, agentsMD); fileHas(p, agentsMDStart) {
		add(uninstallItem{Kind: "block", Target: p})
	}
	if dir := gitHooksDir(root); dir != "" {
		for _, name := range gitHooks {
			if p := filepath.Join(dir, name); fileHas(p, gitHookMark) {
				d := ""
				if pathPresent(p + chained) {
					d = "restaura " + name + chained
				}
				add(uninstallItem{Kind: "githook", Target: p, Detail: d})
			}
		}
	}
	if p := filepath.Join(root, config.RepoFile); pathPresent(p) {
		add(uninstallItem{Kind: "file", Target: p})
	}
	if config.IsKnownRepo(root) {
		add(uninstallItem{Kind: "repos", Target: root})
	}
	if purge {
		if p := filepath.Join(root, ".gitignore"); fileHas(p, ".bflow/") {
			add(uninstallItem{Kind: "block", Target: p})
		}
		if p := filepath.Join(config.MainRoot(root), ".bflow"); pathPresent(p) {
			add(uninstallItem{Kind: "dir", Target: p})
		}
	}
	return items
}

// unsafeGlobal dice si borrar dir arrasaría el home o un volumen entero.
func unsafeGlobal(dir, home string) bool {
	d, h := filepath.Clean(dir), filepath.Clean(home)
	if d == "" || d == "." || filepath.Dir(d) == d {
		return true
	}
	if runtime.GOOS == "windows" {
		d, h = strings.ToLower(d), strings.ToLower(h)
	}
	if d == h {
		return true
	}
	rel, err := filepath.Rel(d, h)
	return err == nil && !strings.HasPrefix(rel, "..") // el home vive dentro de la carpeta global
}

// uninstallMachinePlan falla con unsafe_path si la config global es el home o la raíz de un volumen.
func uninstallMachinePlan(c *Ctx, home string) ([]uninstallItem, error) {
	global := config.GlobalDir()
	if unsafeGlobal(global, home) {
		return nil, fmt.Errorf("la carpeta de config global (%s) es el home o la raíz de un volumen: no se borra nada", global)
	}
	var items []uninstallItem
	for _, t := range c.tools() {
		sr, ok := t.(SkillRemover)
		if !ok {
			continue
		}
		p, err := sr.SkillDir(home)
		if err != nil || p == "" || !pathPresent(p) {
			continue
		}
		kind := "file"
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			kind = "dir"
		}
		items = append(items, uninstallItem{Kind: kind, Target: p, Detail: t.Name()})
	}
	var cfgs []*config.Config
	if ps, err := config.LoadProfiles(); err == nil {
		for _, p := range ps {
			p := p
			cfgs = append(cfgs, &p)
		}
	}
	repos := config.KnownRepos()
	if cur := config.FindRoot(c.Dir); pathPresent(filepath.Join(cur, config.RepoFile)) && !slices.Contains(repos, cur) {
		repos = append(repos, cur)
	}
	for _, r := range repos {
		if cfg, err := config.Load(r); err == nil {
			cfgs = append(cfgs, cfg)
		}
	}
	for _, k := range credentialKeys(cfgs) {
		items = append(items, uninstallItem{Kind: "keyring", Target: k})
	}
	if pathPresent(global) {
		items = append(items, uninstallItem{Kind: "dir", Target: global})
	}
	return items, nil
}

// credentialKeys son las claves del llavero de los repos y perfiles dados, ordenadas y sin repetir.
func credentialKeys(cfgs []*config.Config) []string {
	set := map[string]bool{}
	for _, cfg := range cfgs {
		if cfg.Tracker.Adapter == "plane" && cfg.Tracker.URL != "" {
			set[secrets.Key("plane", cfg.Tracker.URL)] = true
		}
		if cfg.VCS.Host == "github" || cfg.Tracker.Adapter == "github" {
			set[secrets.Key("github", githubHost(cfg.VCS.APIURL))] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// applyUninstall ejecuta el plan, sigue tras un fallo y devuelve los ítems que fallaron (con Err).
func applyUninstall(c *Ctx, items []uninstallItem) []uninstallItem {
	var failed []uninstallItem
	for _, it := range items {
		if err := applyItem(c, it); err != nil {
			it.Err = err.Error()
			failed = append(failed, it)
		}
	}
	return failed
}

func applyItem(c *Ctx, it uninstallItem) error {
	switch it.Kind {
	case "file":
		return os.Remove(it.Target)
	case "dir":
		return os.RemoveAll(it.Target)
	case "emptydir":
		if es, err := os.ReadDir(it.Target); err != nil || len(es) > 0 {
			return nil // quedó algo del usuario, o ya no está
		}
		return os.Remove(it.Target)
	case "settings":
		root := filepath.Dir(filepath.Dir(it.Target))
		for _, t := range c.tools() {
			if sr, ok := t.(SettingsRemover); ok {
				if _, err := sr.RemoveSettings(root); err != nil {
					return err
				}
			}
		}
		return nil
	case "block":
		if filepath.Base(it.Target) == ".gitignore" {
			return stripGitignore(it.Target)
		}
		return stripAgentsBlock(it.Target)
	case "githook":
		if err := os.Remove(it.Target); err != nil {
			return err
		}
		if pathPresent(it.Target + chained) {
			return os.Rename(it.Target+chained, it.Target)
		}
		return nil
	case "keyring":
		if c.Secrets == nil {
			return nil
		}
		return c.Secrets.Delete(it.Target)
	case "repos":
		return config.ForgetRepo(it.Target)
	}
	return fmt.Errorf("tipo desconocido %q", it.Kind)
}

func stripAgentsBlock(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	doc := string(b)
	i := strings.Index(doc, agentsMDStart)
	if i < 0 {
		return nil
	}
	j := strings.Index(doc[i:], agentsMDEnd)
	if j < 0 {
		return nil
	}
	before := strings.TrimRight(doc[:i], "\r\n")
	after := strings.TrimLeft(doc[i+j+len(agentsMDEnd):], "\r\n")
	switch {
	case before == "" && strings.TrimSpace(after) == "":
		return os.Remove(path)
	case after == "":
		return os.WriteFile(path, []byte(before+"\n"), 0o644)
	case before == "":
		return os.WriteFile(path, []byte(after), 0o644)
	}
	return os.WriteFile(path, []byte(before+"\n\n"+after), 0o644)
}

func stripGitignore(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var keep []string
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if t := strings.TrimSpace(l); t == ".bflow/" || strings.HasPrefix(t, "# estado local de bflow") {
			continue
		}
		keep = append(keep, l)
	}
	rest := strings.TrimRight(strings.Join(keep, "\n"), "\n")
	if rest == "" {
		return os.Remove(path)
	}
	return os.WriteFile(path, []byte(rest+"\n"), 0o644)
}
