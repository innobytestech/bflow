package cli

import (
	"hash/fnv"
	"strings"
)

// taskPalette son los colores ANSI que se reparten entre los IDs de tarea.
var taskPalette = []string{"38;5;39", "38;5;170", "38;5;36", "38;5;172", "38;5;99", "38;5;71"}

// taskColor es el color de un ID: el mismo ID siempre da el mismo color.
func taskColor(id string) string {
	h := fnv.New32a()
	h.Write([]byte(strings.ToUpper(id)))
	return taskPalette[int(h.Sum32()%uint32(len(taskPalette)))]
}

// paintTask pinta id con su color; sin color, texto plano.
func paintTask(m bannerMode, id string) string {
	return paint(m, taskColor(id), id)
}

// tagLines antepone "[ID] " a cada línea no vacía de text.
func tagLines(m bannerMode, id, text string) string {
	tag := "[" + paintTask(m, id) + "] "
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = tag + l
		}
	}
	return strings.Join(lines, "\n")
}
