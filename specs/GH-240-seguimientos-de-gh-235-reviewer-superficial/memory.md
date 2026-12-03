## Mapa del repo
- `internal/engine/review.go`: `reviewIncomplete` decide si el APPROVED del reviewer se rechaza (lectura, patrones en `## Docs`).
- `internal/review/review.go`: `Measure` y `Coverage.PendingLogic`, los no leídos que no son pruebas ni docs.
- `internal/cli/setupcmds.go`: `runDoctor` y `isTestBinary`, el chequeo de arranque.

## Convenciones
- Las viñetas de `## Docs` del review-map van con ruta literal en backticks; sin `*`, `|`, `?` ni `[`.

## Trampas
- Editar con Python en modo texto convierte CRLF a LF en el worktree; `gofmt -l` marca el archivo entero. Revisar con `git diff --stat`.
- Cambiar `internal/agents/craft/reviewer.md` deja `.claude/agents` y `.opencode/agents` desactualizados: correr `bflow render` y commitear.

## Decisiones
- El reviewer rechaza por lógica sin abrir aunque el repo no pida `review_coverage: all`; pruebas y docs siguen solo como aviso.
