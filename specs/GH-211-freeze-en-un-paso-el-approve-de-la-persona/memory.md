# Memoria GH-211

## Mapa del repo
- `internal/engine/freeze.go`: `Allow` (paso único de liberar y aprobar), `AllowFrozen`, `Refreeze`.
- `internal/flow/next.go`: `AllowFiles`, `AllowCommand` y el caso `GateDecision` de `NextFor`.
- `internal/engine/display.go`: `holdForAllow`, la gate `freeze_allow`.
- `internal/cli/flowcmds.go`: comando `freeze` con `--allow` repetible y `--choice`.
- `internal/output/output.go`: `Option.Human` (`json:"human,omitempty"`).

## Convenciones
- Textos a la persona: un solo comando que repite `--allow`, nunca uno por archivo.
- Para regenerar agentes y adapter: `bflow render`; no editar `.claude/agents` ni `.opencode/agents` a mano.

## Trampas
- `AllowRe` exige `freeze --allow <archivo>` sin ID en medio: la línea que escribe el implementer no lleva ID.
- `AllowFiles` lee el texto de la opción; nunca leer archivos desde el `command` que arma `AllowCommand`.
- Si `Approve` falla tras dar el permiso, el permiso se conserva (mapa y eventos `freeze_allow` coinciden) y la persona puede repetir el approve.

## Decisiones
- `human: true` en `output.Option` en vez de dejar el comando en `description`: evita que la sesión corra `approve` y vuelva a los dos pasos.
- `--choice` es opcional; sin él se infiere la única opción que lista todos los archivos, y si hay cero o varias se rechaza.
