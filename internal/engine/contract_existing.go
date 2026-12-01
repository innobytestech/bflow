package engine

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"innobytes.tech/bflow/internal/flow"
	"innobytes.tech/bflow/internal/guard"
)

const existingSection = "pruebas existentes modificadas"

type existingState string

const (
	existingFinal  existingState = "estado final"
	existingCompat existingState = "solo compatibilidad"
)

// existingTests lista las pruebas que ya existían en la base y que la rama modificó.
func (e *Engine) existingTests(ctx context.Context) (out []string, warn string) {
	base := e.diffBase()
	if e.Git == nil || base == "" {
		return nil, ""
	}
	names, err := e.Git.DiffModified(ctx, base)
	if err != nil {
		return nil, "no se pudieron verificar las pruebas existentes modificadas: " + err.Error()
	}
	for _, f := range names {
		f = strings.ReplaceAll(f, `\`, "/")
		if guard.MatchesTest(e.Cfg.Guard.TestPatterns, f) && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out, ""
}

func headingLevel(line string) (level int, text string) {
	t := strings.TrimLeft(line, " ")
	n := len(t) - len(strings.TrimLeft(t, "#"))
	if n == 0 || n > 6 || len(t) == n || t[n] != ' ' {
		return 0, ""
	}
	return n, strings.TrimSpace(t[n:])
}

// existingStates lee de contract.md el estado declarado por archivo; missing
// lleva "<ruta> (falta)" o "<ruta> (sin estado)".
func existingStates(md string, files []string) (states map[string]existingState, missing []string) {
	states = map[string]existingState{}
	var section []string
	level := 0
	for _, l := range strings.Split(md, "\n") {
		lv, text := headingLevel(l)
		if level == 0 {
			if lv > 0 && strings.Contains(strings.ToLower(text), existingSection) {
				level = lv
			}
			continue
		}
		if lv > 0 && lv <= level {
			break
		}
		section = append(section, strings.ToLower(strings.ReplaceAll(l, `\`, "/")))
	}
	for _, f := range files {
		found := false
		for _, l := range section {
			if !mentionsPath(l, strings.ToLower(f)) {
				continue
			}
			found = true
			fin := strings.Contains(l, string(existingFinal))
			compat := strings.Contains(l, string(existingCompat))
			switch {
			case fin && !compat:
				states[f] = existingFinal
			case compat && !fin:
				states[f] = existingCompat
			}
			break
		}
		switch {
		case !found:
			missing = append(missing, f+" (falta)")
		case states[f] == "":
			missing = append(missing, f+" (sin estado)")
		}
	}
	return states, missing
}

func mentionsPath(line, p string) bool {
	for from := 0; from <= len(line); {
		i := strings.Index(line[from:], p)
		if i < 0 {
			return false
		}
		i += from
		end := i + len(p)
		if (i == 0 || !pathByte(line[i-1])) && (end >= len(line) || !pathByte(line[end])) {
			return true
		}
		from = i + 1
	}
	return false
}

// existingTestsCheck rechaza CONTRACT_READY si una prueba existente modificada
// no declara su estado en contract.md.
func (e *Engine) existingTestsCheck(ctx context.Context, id, worktree string) (lines, warns []string, rej *flow.Rejection) {
	files, warn := e.existingTests(ctx)
	if warn != "" {
		warns = append(warns, warn)
	}
	if len(files) == 0 {
		return nil, warns, nil
	}
	var md string
	if b, err := e.Store.ReadFile(id, "contract.md"); err == nil {
		md = string(b)
	} else if worktree != "" {
		// con vcs.worktrees el agente escribe contract.md en el .bflow del worktree
		if b, err := os.ReadFile(filepath.Join(worktree, ".bflow", "tasks", id, "contract.md")); err == nil {
			md = string(b)
		}
	}
	states, missing := existingStates(md, files)
	if len(missing) > 0 {
		return nil, warns, &flow.Rejection{Code: "contract_existing_tests", Reason: "el contrato modificó pruebas que ya existían y contract.md no dice a qué estado quedaron (al aceptarse se congelan):\n" +
			strings.Join(missing, "\n") +
			"\nAgrega a contract.md `## Pruebas existentes modificadas` con una línea por archivo: `- <ruta> · estado final (rojo)` si la reescribiste al comportamiento final de la spec, o `- <ruta> · solo compatibilidad` si solo la ajustaste para compilar. Luego reporta otra vez."}
	}
	for _, f := range files {
		lines = append(lines, f+" · "+string(states[f]))
	}
	return lines, warns, nil
}
