# Memoria GH-245

## Mapa del repo
- Docs bilingües en pares: `docs/es/*.md` y `docs/en/*.md`; anclas en `conceptos.md#qué-garantiza-y-qué-no` y `configuracion.md#cualquier-herramienta-sin-adaptador`.
- Versiones vigentes en `README*.md`, `CONTRIBUTING.md` y `docs/*/instalacion|installation.md`; las métricas históricas (`docs/*/cifras|numbers.md`) no se tocan.

## Convenciones
- Lo vigente dice la versión actual; lo histórico (métricas rc.9, cortes de fecha, CHANGELOG) queda como estaba.

## Trampas
- Al cambiar la versión vigente, revisar también `por-que-y-rumbo` y `why-and-roadmap`: la línea de estado puede quedar con menos herramientas que el README.

## Decisiones
- bflow se presenta como agnóstico de la herramienta de agente: adaptador completo en Claude Code y OpenCode; otras vía `bflow prompt` y `AGENTS.md`, con sus garantías en la tabla de conceptos.
