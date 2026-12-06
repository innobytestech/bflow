## Mapa del repo
- `internal/engine/display.go`: `withDisplay` fija `task` y `display_tag` del `next` (2+ tareas abiertas); es el único punto que los arma.
- `internal/output/output.go`: `ChatTag(id)` y el campo `Next.DisplayTag` (`display_tag`).
- `adapters/leader/bflow.md`: regla del leader para la etiqueta; la usan la skill de Claude Code, el comando de OpenCode y el protocolo sin adaptador.

## Convenciones
- Las etiquetas de chat van en markdown (`**[ID]**`), nunca con ANSI ni HTML: el chat no las interpreta igual en cada proveedor.

## Trampas
- Cambiar `adapters/leader/bflow.md` cambia el sha de la skill: las pruebas congeladas de `adapters/claude` y `adapters/opencode` hay que liberarlas con `freeze --allow`.
- ESC literal en Go dispara ST1018 en lint: usar `"\x1b"` en las pruebas.

## Decisiones
- El color por tarea no llega al chat: solo texto `**[ID]**`, porque ningún formato con color se ve igual en todos los chats.
