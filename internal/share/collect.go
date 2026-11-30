// Package share publica el estado de bflow de una persona (.bflow/) en una ref
// de git del remoto (refs/bflow/<persona>) y trae el de las demás, para medir
// y ver el flujo del equipo sin un servidor aparte.
//
// Solo sale una lista blanca de archivos, y todo pasa por Redact antes: nada
// de transcripciones, salidas de pruebas, lecturas ni cachés.
package share

import (
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// TeamDir es donde se materializa el estado de los demás, dentro de .bflow/.
const TeamDir = "team"

// rule dice qué archivo sale y cómo se limpia. Las rutas son relativas a
// .bflow/ con barras normales.
type rule struct {
	re    *regexp.Regexp
	clean func([]byte) ([]byte, error)
}

var rules = []rule{
	{regexp.MustCompile(`^log\.jsonl$`), keepAll},
	{regexp.MustCompile(`^metrics/calls\.jsonl$`), keepKeys(callKeys)},
	{regexp.MustCompile(`^tasks/[^/]+/state\.json$`), keepAll},
	{regexp.MustCompile(`^tasks/[^/]+/(walkthrough|decisions|contract|discovery|consumer-changelog|scout)\.md$`), keepAll},
	{regexp.MustCompile(`^tasks/[^/]+/reports/[^/]+\.md$`), keepAll},
	{regexp.MustCompile(`^tasks/[^/]+/frozen-tests\.json$`), keepAll},
	{regexp.MustCompile(`^tasks/[^/]+/calls\.jsonl$`), keepKeys(callKeys)},
	{regexp.MustCompile(`^tasks/[^/]+/check\.json$`), dropCheckOutput},
	{regexp.MustCompile(`^tasks/[^/]+/checks/[0-9a-f]+\.json$`), dropCheckOutput},
}

// callKeys son los campos de una llamada que sirven para medir tokens. msg
// (el id del mensaje) y cualquier campo nuevo se quedan fuera.
var callKeys = []string{"ts", "run", "tool", "agent", "phase", "model", "input", "cache_write", "cache_read", "output"}

func keepAll(b []byte) ([]byte, error) { return b, nil }

// keepKeys deja en cada línea JSON solo los campos permitidos.
func keepKeys(keys []string) func([]byte) ([]byte, error) {
	return func(b []byte) ([]byte, error) {
		var out strings.Builder
		for _, line := range strings.Split(string(b), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			var m map[string]json.RawMessage
			if json.Unmarshal([]byte(line), &m) != nil {
				continue // una línea rota no sale
			}
			kept := make(map[string]json.RawMessage, len(keys))
			for _, k := range keys {
				if v, ok := m[k]; ok {
					kept[k] = v
				}
			}
			nb, err := json.Marshal(kept)
			if err != nil {
				return nil, err
			}
			out.Write(nb)
			out.WriteByte('\n')
		}
		return []byte(out.String()), nil
	}
}

// dropCheckOutput quita de un check la salida de los pasos (tail, fails): ahí
// caen variables de entorno, DSN y datos de prueba. Quedan tiempos y resultados.
func dropCheckOutput(b []byte) ([]byte, error) {
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	if steps, ok := m["steps"].([]any); ok {
		for _, s := range steps {
			if sm, ok := s.(map[string]any); ok {
				delete(sm, "tail")
				delete(sm, "fails")
			}
		}
	}
	return json.Marshal(m)
}

// File es un archivo listo para publicar.
type File struct {
	Path     string // relativa a .bflow/, con barras normales
	Data     []byte
	Redacted int // cuántas cosas tapó Redact
}

// Collect lee de dir (la carpeta .bflow/) lo que sale, limpio y redactado.
// exclude son patrones extra (path.Match sobre la ruta relativa, o una
// carpeta terminada en /) que no salen aunque estén en la lista blanca.
func Collect(dir string, red *Redactor, exclude []string) ([]File, error) {
	var out []File
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == TeamDir || rel == "cache" || rel == "evals" || rel == "local" {
				return filepath.SkipDir
			}
			return nil
		}
		if excluded(rel, exclude) {
			return nil
		}
		for _, r := range rules {
			if !r.re.MatchString(rel) {
				continue
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			clean, err := r.clean(b)
			if err != nil {
				return nil // un archivo que no se entiende no sale
			}
			red2, n := red.Redact(clean)
			out = append(out, File{Path: rel, Data: red2, Redacted: n})
			break
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

func excluded(rel string, patterns []string) bool {
	for _, p := range patterns {
		p = strings.TrimPrefix(filepath.ToSlash(p), "./")
		if strings.HasSuffix(p, "/") && strings.HasPrefix(rel, p) {
			return true
		}
		if ok, _ := path.Match(p, rel); ok {
			return true
		}
	}
	return false
}
