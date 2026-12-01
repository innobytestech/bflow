package engine

import (
	"time"

	"innobytes.tech/bflow/internal/output"
)

// waitingFor dice de quién es el turno de la tarea, qué espera y desde cuándo.
func waitingFor(v View) (turn, waiting string, since time.Time) {
	return "", "", time.Time{}
}

// OpenCount cuenta las tareas que no están en done ni dropped.
func (e *Engine) OpenCount() int {
	return 0
}

// sessionsTable arma la tabla de tareas en curso, sin color.
func sessionsTable(views []View, now time.Time) string {
	return ""
}

// SessionsNext es el next de `bflow status` sin ID con 2+ tareas en curso:
// pregunta con cuál sigue la persona.
func SessionsNext(views []View, now time.Time) output.Next {
	return output.Next{}
}
