package check

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// DefaultAffectedIgnore son rutas del diff que no cambian ningún paquete.
var DefaultAffectedIgnore = []string{"*.md", "docs/", "specs/", ".claude/", ".opencode/", ".github/"}

// rootFiles obligan a correr todo: cambian la resolución de dependencias.
var rootFiles = []string{"go.mod", "go.sum", "go.work", "go.work.sum"}

// GoTestDeps devuelve, por paquete, todo lo que importan el paquete y sus
// pruebas (internas y externas), transitivamente.
func GoTestDeps(ctx context.Context, root string) (map[string][]string, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "-test", "-f", "{{.ImportPath}}\t{{join .Deps \",\"}}", "./...")
	cmd.Dir = root
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go list -test: %v\n%s", err, errb.String())
	}
	deps := map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		name, list, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			continue
		}
		base := basePkg(name)
		for _, d := range strings.Split(list, ",") {
			if d = variantOf(d); d != "" && d != base && !slices.Contains(deps[base], d) {
				deps[base] = append(deps[base], d)
			}
		}
		if _, ok := deps[base]; !ok {
			deps[base] = nil
		}
	}
	return deps, nil
}

// variantOf quita el sufijo de variante de prueba: "p [p.test]" → "p".
func variantOf(p string) string {
	p, _, _ = strings.Cut(strings.TrimSpace(p), " ")
	return p
}

// basePkg lleva una variante de prueba a su paquete: "p.test", "p_test" y
// "p [p.test]" son p.
func basePkg(p string) string {
	p = variantOf(p)
	if s, ok := strings.CutSuffix(p, ".test"); ok {
		return s
	}
	if s, ok := strings.CutSuffix(p, "_test"); ok {
		return s
	}
	return p
}

// Affected dice qué paquetes pueden cambiar de resultado con files (rutas del
// repo). all es true cuando algún archivo no se puede ligar a un paquete: ahí
// lo único seguro es correr todo, y why dice por qué.
func Affected(root string, pkgs []GoPackage, deps map[string][]string, files, ignore, forceAll []string) (set map[string]bool, all bool, why string) {
	byDir := map[string]string{}
	for _, p := range pkgs {
		if p.Dir == "" {
			return nil, true, "sin el directorio de " + p.ImportPath
		}
		rel, err := filepath.Rel(root, p.Dir)
		if err != nil {
			return nil, true, err.Error()
		}
		byDir[filepath.ToSlash(rel)] = p.ImportPath
	}
	changed := map[string]bool{}
	for _, f := range files {
		f = strings.TrimPrefix(filepath.ToSlash(f), "./")
		if f == "" || matchPaths(f, append(slices.Clone(DefaultAffectedIgnore), ignore...)) {
			continue
		}
		if matchPaths(f, forceAll) {
			return nil, true, "cambió " + f + " (check.affected_all)"
		}
		if slices.Contains(rootFiles, f) {
			return nil, true, "cambió " + f
		}
		pkg, ok := owner(byDir, f)
		if !ok {
			return nil, true, f + " no pertenece a ningún paquete"
		}
		changed[pkg] = true
	}
	set = map[string]bool{}
	for _, p := range pkgs {
		if changed[p.ImportPath] || slices.ContainsFunc(deps[p.ImportPath], func(d string) bool { return changed[d] }) {
			set[p.ImportPath] = true
		}
	}
	return set, false, ""
}

// owner es el paquete más cercano que contiene f (testdata y archivos
// embebidos viven en subcarpetas del paquete). La raíz del módulo solo es
// dueña de los archivos que están directamente en ella: lo demás que no cae
// en un paquete (scripts, configuración) obliga a correr todo.
func owner(byDir map[string]string, f string) (string, bool) {
	dir := path.Dir(f)
	if p, ok := byDir[dir]; ok {
		return p, true
	}
	for dir != "." && dir != "/" {
		dir = path.Dir(dir)
		if dir == "." {
			return "", false
		}
		if p, ok := byDir[dir]; ok {
			return p, true
		}
	}
	return "", false
}

// matchPaths: "dir/" cubre la carpeta; lo demás es path.Match contra la ruta
// o, si el patrón no tiene /, contra el nombre del archivo.
func matchPaths(f string, pats []string) bool {
	for _, pat := range pats {
		if dir, ok := strings.CutSuffix(pat, "/"); ok {
			if f == dir || strings.HasPrefix(f, dir+"/") {
				return true
			}
			continue
		}
		if ok, _ := path.Match(pat, f); ok {
			return true
		}
		if !strings.Contains(pat, "/") {
			if ok, _ := path.Match(pat, path.Base(f)); ok {
				return true
			}
		}
	}
	return false
}
