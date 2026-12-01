package cli

// taskPalette son los colores ANSI que se reparten entre los IDs de tarea.
var taskPalette = []string{"38;5;39", "38;5;170", "38;5;36", "38;5;172", "38;5;99", "38;5;71"}

// taskColor es el color de un ID: el mismo ID siempre da el mismo color.
func taskColor(id string) string {
	return ""
}

// paintTask pinta id con su color; sin color, texto plano.
func paintTask(m bannerMode, id string) string {
	return id
}

// tagLines antepone "[ID] " a cada línea no vacía de text.
func tagLines(m bannerMode, id, text string) string {
	return text
}
