# Cambio para consumidores: etiqueta de tarea en el chat (GH-229)

## Rompe compatibilidad

Ninguno. El campo nuevo es aditivo y solo aparece con 2 o más tareas en curso.

## Cambios de comportamiento

- **`next` de `--json` trae `display_tag`.** Campo nuevo en el objeto `next`, junto a `task`.
  - Antes: `next` no traía etiqueta de chat.
  - Después: con 2 o más tareas en curso, `"display_tag": "**[GH-229]**"` (negrita markdown, sin color). Con menos de 2, el campo no aparece.
  - `task` (el ID a secas) se conserva igual.
- **Retención por `freeze --allow`.** El `next` de espera también trae `task` y `display_tag` cuando hay 2 o más tareas abiertas.
- **Skill del leader.** La regla pasa de "empieza con `[<task>]`" a "copia `display_tag` tal cual, una sola vez al inicio del mensaje". Afecta la skill de Claude Code, el comando de OpenCode y el protocolo sin adaptador (Codex, Antigravity).
  - Hace falta correr `bflow install` (o `bflow render`) para recibir la regla nueva. Las skills instaladas no cambian solas.
- **`display` no cambia.** La etiqueta no se agrega dentro de `display`; va aparte.

## Qué tiene que hacer el consumidor

1. Si parseas `next`, ignora `display_tag` cuando no esté, o úsalo tal cual cuando esté. No hace falta más lógica.
2. Si mantienes una skill o prompt propio que copie `bflow`, corre `bflow install` para actualizarla.
3. En un chat que no muestre markdown, la etiqueta se verá como `**[GH-229]**` con los asteriscos. Se lee igual.

## Errores nuevos

Ninguno.
