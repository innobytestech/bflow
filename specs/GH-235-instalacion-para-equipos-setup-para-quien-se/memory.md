# Memoria GH-235

## Mapa del repo
- `internal/cli/uninstall.go`: plan de `uninstall --repo|--machine`, confirmación y `applyUninstall`.
- `internal/cli/profile_import.go`: `bflow profile import`.
- `internal/cli/setuprepo.go`: modo "me sumo" de `bflow setup` (paso `perfil`, `readyLine`).
- `internal/config/shared.go`: `shared_profile` (claves permitidas, escritura con yaml.Node, `ForgetRepo`).
- `internal/adapters/agent/claude/install.go`: `HookGuard`, `IsBflowCommand`, `RemoveSettings`.
- `adapters/claude/settings.json`: hooks envueltos que salen en 0 sin bflow.
- `cmd/bflow/e2e_*_test.go`: pruebas e2e de setup, uninstall, hooks y docs.

## Convenciones
- Las salidas de error nuevas usan código fijo (`profile_missing`, `profile_exists`, `unsafe_path`, `partial`), no texto libre.
- Cada cambio en `.claude/settings.json` sale de `bflow install claude`, no a mano.

## Trampas
- Una prueba congelada del contrato puede dar ineffassign en lint: el cambio hay que liberarlo con `freeze --allow` (GH-235).
- `RemoveSettings` no quita `attribution` que agregó bflow: un repo donde bflow creó el archivo queda con `attribution` tras `uninstall --repo` (GH-235).
- `slices.Contains(repos, cur)` compara texto exacto; dos rutas del mismo repo se cargan dos veces (GH-235).

## Decisiones
- `shared_profile` solo admite datos no secretos; cualquier otra clave falla la carga (GH-235).
- `uninstall` pide confirmación con "n" por defecto y no requiere config válida (GH-235).
