// Package memory arma la memoria del repo a partir de los fragmentos que deja
// cada tarea (specs/<ID>-<slug>/memory.md). No depende del engine.
package memory

const (
	MaxLines       = 150 // tope de la memoria armada, con encabezados
	MaxBullets     = 20  // tope de viñetas por fragmento
	MaxBulletChars = 200 // por viñeta, sin contar "- "
	Empty          = "(el repo todavía no tiene memoria)"
)

// Section es una sección fija del fragmento; Key es la clave de --section.
type Section struct{ Key, Title string }

// Sections va en el orden fijo de la memoria armada.
var Sections = []Section{{"mapa", "Mapa del repo"}, {"convenciones", "Convenciones"}, {"trampas", "Trampas"}, {"decisiones", "Decisiones"}}

// Fragment es lo que dejó una tarea.
type Fragment struct {
	ID      string              // de la carpeta: ^[A-Za-z][A-Za-z0-9]*-\d+
	Bullets map[string][]string // por Section.Key, texto sin "- "
}

// Validate devuelve los problemas del fragmento, uno por "línea N: ..."; nil si es válido.
func Validate(b []byte) []string { return []string{"no implementado"} }

// Parse es tolerante: toma las viñetas bajo secciones válidas.
func Parse(id string, b []byte) Fragment { return Fragment{ID: id} }

// IDFromDir saca el ID del nombre de la carpeta "GH-156-slug" -> "GH-156"; "" si no calza.
func IDFromDir(dir string) string { return "" }

// Assemble arma la memoria; frags va del más nuevo al más viejo. section ""
// son todas. Devuelve el texto y las líneas usadas contra max.
func Assemble(frags []Fragment, section string, max int) (string, int) { return "", 0 }
