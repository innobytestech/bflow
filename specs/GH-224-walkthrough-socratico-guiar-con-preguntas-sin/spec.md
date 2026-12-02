# GH-224 · Walkthrough socrático: guiar con preguntas sin revelar la respuesta

## Brief

**Objetivo:** que el gate `walkthrough` guíe a la persona con preguntas (método socrático: preguntar antes de mostrar o explicar) para que ella misma encuentre en qué difiere lo que esperaba de lo que hace el código.

**Entra**
- Reescribir la sección `## walkthrough` de la skill (`adapters/leader/bflow.md`): para cada diferencia y cada 🔴, primero preguntar qué espera, después mostrar el hunk y preguntar qué ve; la sesión confirma o corrige solo después de que la persona responda.
- Texto de la pregunta del gate `walkthrough` en `internal/flow/next.go` alineado con el método.
- Prueba de la sección en `adapters/leader/leader_test.go`, la guía (`docs/es/guia.md`) y el CHANGELOG.
- Vale igual para todos los carriles (full, light, plan, hotfix): la fase y los gates son los mismos y la skill no distingue carril.

**No entra**
- El oficio del reviewer y `display`: desde GH-35 el gate `questions` ya oculta la línea `el código responde` y rechaza opciones con marcas. La skill ya pide no decir cuál hace el código.
- Ocultarle el review-map a la sesión: lo necesita para saber hacia dónde guiar.
- Cambios en la máquina de estados, en los gates o en las opciones de aprobación.

**Decisiones nuevas**
- [N1] El método vive solo en la skill y en el texto de la pregunta del gate. Descartado: tocar `reviewer.md` y `display`, porque las preguntas previas ya no revelan la respuesta y el problema está en el recorrido.
- [N2] En el gate `walkthrough`, la sesión ya no empieza señalando las diferencias. Pregunta por cada respuesta que difiere ("dijiste X; ¿dónde del diff esperas verlo?") y deja que la persona la encuentre. Descartado: resumir las diferencias primero, que es lo que hoy vuelve expositivo el recorrido.
- [N3] Hay un tope para no atascar el recorrido: hasta 2 preguntas guía por punto. Si la persona no llega o pide la respuesta ("dímelo", "explícame"), la sesión explica directamente y sigue con el siguiente. Descartado: insistir sin límite, porque cansa y alarga el PR.

**Riesgos**
- No hay prueba ejecutable del comportamiento del modelo: la prueba solo comprueba el texto de la skill.
- El recorrido toma más turnos. El tope de [N3] lo acota.
- La skill instalada no cambia hasta correr `bflow install`; va en el CHANGELOG.

**Tamaño:** S (un archivo de skill, una línea en `next.go`, una prueba y docs).

## Discovery

<!-- Discovery completo; lo escribe bflow al cerrar el gate discovery. No lo edites. -->

## Requirements

<!-- Criterios EARS numerados R1..Rn, cada uno [D] (del discovery) o [N] (nuevo). -->

## Design

<!-- Estructuras, firmas, decisiones tomadas y descartadas, superficie de seguridad. -->

## Tasks

- [x] T1 Prueba `TestSkillWalkthroughSection` en `adapters/leader/leader_test.go`. Aísla la sección `## walkthrough` de `bflow.md`, igual que `TestSkillPlanSection`, y comprueba:
  - que menciona preguntar antes de mostrar el hunk;
  - que no se dice qué hace el código antes de que la persona responda;
  - que las diferencias salen de las respuestas de la persona;
  - el tope de 2 preguntas guía y la salida "dímelo";
  - que ya no trae la orden de señalar primero dónde difieren las respuestas.

  Criterios:
  - CUANDO se lee la sección `## walkthrough` de la skill, DEBE contener esas instrucciones. [N]
  - DEBE seguir pasando `TestUniversalHasNoAdapterSyntax`. [D]
- [x] T2 Reescribir la sección `## walkthrough` de `adapters/leader/bflow.md`. El gate `questions` sigue igual: hasta 4 preguntas con {{ask_tool}}, sin decir cuál hace el código, y la opción "Ya respondí" con `--note`. Criterios:
  - CUANDO se abre el gate `walkthrough`, la sesión NO DEBE empezar enumerando las diferencias. DEBE tomar cada respuesta de la persona que difiere del review-map y preguntarle dónde del diff espera verla o qué pasaría en ese caso. [N2]
  - CUANDO se recorre un 🔴, la sesión DEBE preguntar primero qué espera que cambie en ese archivo. Después muestra el hunk (`git diff <base>...HEAD -- <archivo>`) y pregunta si coincide con lo que esperaba. No dice qué hace el código antes de esa respuesta. [D]
  - CUANDO la respuesta de la persona no coincide con el código, la sesión DEBE guiar con una nueva pregunta que apunte a la línea o al caso, no con la explicación. [D]
  - CUANDO van 2 preguntas guía sin que la persona llegue, o cuando la persona pide la respuesta, la sesión DEBE explicarlo en una o dos frases y seguir con el siguiente punto. [N3]
  - Al final, la sesión DEBE resumir las diferencias con las palabras de la persona y hacer la pregunta del gate. [D]
- [x] T3 En `internal/flow/next.go`, caso `GateWalkthrough`, cambiar `n.Question` por un texto que no invite a leer el review-map como explicación. Ejemplo: "Recorre el diff contestando lo que esperas de cada cambio. ¿Apruebas el PR?". Ajustar cualquier prueba que fije el texto anterior (buscar "Recorre el diff con el review-map"). [N1]
  - CUANDO `next` llega al gate `walkthrough`, la pregunta DEBE invitar a responder antes de mirar. [N1]
- [x] T4 Docs:
  - `docs/es/guia.md:38`: el segundo paso del walkthrough pasa a ser guiado con preguntas; la sesión no señala las diferencias, la persona las encuentra.
  - `CHANGELOG.md`, en "Cambiado": walkthrough socrático, con la nota "Hace falta correr `bflow install` para actualizar la skill".

  Criterio: CUANDO alguien lee la guía, DEBE ver el método nuevo. [D]
