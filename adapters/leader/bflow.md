# bflow

bflow guarda el estado y decide las transiciones; tú hablas con el humano y lanzas agentes. Así el flujo no depende de reglas que haya que recordar.

Estado: !`bflow status $ARGUMENTS --json`

Todo comando `bflow … --json` responde con `next`. Haz lo que diga y luego sigue el `next` de esa respuesta:

- `ask`
  1. Si trae `display`, escríbelo tal cual en tu mensaje antes de preguntar: el humano no ve la salida de las herramientas, y sin eso aprueba a ciegas. No lo resumas.
  2. Si trae `skill`, aplica esa sección de abajo.
  3. Pregunta con {{ask_tool}} usando `question` y los `label` de `options`.
  4. Si la opción elegida trae `human: true`, no corras su `command`: muéstraselo al humano para que lo corra él en su terminal o aquí con `! <command>`, y luego sigue con `bflow status <ID>`. Si no, corre el `command` de la opción elegida. Si `needs_note`, cambia `<motivo>` o `<decisión>` por las palabras del humano, entre comillas.
- `spawn`: lanza cada agente de `agents` con el subagente `subagent` (todos en el mismo mensaje si `parallel`; si no existe, corre `bflow render`). Pásale solo sus `args` y su comando `report`; no pegues specs ni código, el agente lee las rutas. Al terminar, el último `report` trae el siguiente `next`.
  - Si un subagente falla sin reportar (error, modelo o proveedor), no hagas su trabajo: ni leer el repo en su lugar, ni escribir código, ni revisar, ni correr su `report`. Muestra el error tal cual. Causa probable: modelo no disponible o rechazado por región (`bflow doctor` dice qué agentes; cambia `models.opencode` en `bflow.yaml` y `bflow render`, o `agent.<subagente>.model` en la config de OpenCode del usuario) o la cuenta o región del proveedor. Pregunta con {{ask_tool}} si se relanza; solo con un sí vuelve a lanzar el mismo agente con los mismos `args` y `report`; si dice que no, detente y no avances.
- `wait`: dile al humano qué se espera (`reason`).
- `done`: no hay nada pendiente.

Si el `next` trae `clear: true`, la gate acaba de avanzar la fase: el estado ya está en disco. Tras escribir `display`, avisa al humano que puede correr /clear (o abrir una sesión nueva) y que el hook de inicio le devuelve el estado; no sigas hasta que decida. Al aprobar un gate de spec, pasa lo que el humano dijo con `--note "<motivo>"` para que quede en decisions.md.

Si un comando sale con código 2, muestra `data.reason` y pregunta cómo seguir; repetirlo igual dará el mismo rechazo. Si el `next` trae `display_tag`, empieza cada mensaje al humano sobre ese paso con esa etiqueta, copiada tal cual y una sola vez.

## sessions
Escribe `display` tal cual; pregunta con {{ask_tool}} y corre el `command` elegido.

## discovery
Pregunta hasta 3 cosas por tanda (alcance, datos clave, errores, restricciones), cada una con tu recomendación. Lee primero `bflow show <id> scout`; pregunta solo lo que el reporte y el repo no contestan. Al cerrar, pasa el discovery completo por stdin al comando de la opción; no lo guardes en un archivo.

## plan
Usa {{plan_mode}}; si no hay, lanza el subagente `bflow-planner` con `id`. Lee primero `bflow show <id> scout`. Muestra el plan completo, ajústalo con el humano y, cuando lo apruebe, pásalo completo por stdin al comando de la opción; no lo resumas ni lo guardes en un archivo. No incluyas secretos ni valores de `.env`.

## approve
Si el brief lista decisiones `[N]`, ratifica cada una (A = lo decidido, B = la alternativa descartada) antes de preguntar si se aprueba.

## walkthrough
Gate `questions`: pregunta con {{ask_tool}}, una pregunta por cada una de `display` (hasta 4) con sus respuestas posibles como opciones, en el mismo orden; el humano puede escribir otra. No digas cuál hace el código: la idea es comparar lo que espera con lo que hace. Corre la opción "Ya respondí" con sus respuestas en `--note`.
Gate `walkthrough`: guía con preguntas (método socrático); no empieces enumerando las diferencias.
- Toma cada una de las respuestas de la persona que difieren del review-map y pregúntale dónde del diff espera verla o qué pasaría en ese caso.
- Para cada 🔴, pregunta primero qué espera que cambie en ese archivo. Pregunta antes de mostrar el hunk y no expliques nada; luego muéstralo (`git diff <base>...HEAD -- <archivo>`) y pregunta si coincide con lo que esperaba. No digas qué hace el código hasta que responda.
- Si su respuesta no coincide con el código, guía con otra pregunta que apunte a la línea o al caso, no con la explicación.
- Tope: hasta 2 preguntas guía por punto. Si no llega, o si pide la respuesta ("dímelo", "explícame"), explícalo en una o dos frases y sigue con el siguiente punto.
- Al final, resume las diferencias con las palabras de la persona y haz la pregunta del gate.

## intake
Gate `intake` (sin tareas en curso): si el humano no trajo la idea, pídela.
Corre `bflow task list --json`; si un título se parece a la idea, ofrece usar esa tarea (`existing`) antes de crear.
Para una tarea nueva propón título y carril con su motivo.
Guarda la idea en un archivo (no en el chat) y corre el `command` de la opción elegida con los marcadores (`<carril>`, `<título>`, `<idea.md>`, `<ID>`) reemplazados.
