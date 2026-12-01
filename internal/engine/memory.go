package engine

import (
	"context"
	"errors"
)

// Memory arma la memoria del repo con los fragmentos specs/*/memory.md. section
// "" son todas; si no es una clave válida falla listando las válidas.
func (e *Engine) Memory(ctx context.Context, section string) (text string, lines int, err error) {
	return "", 0, errors.New("Memory no implementado")
}
