## Mapa del repo
- `internal/cli/profile_import.go`: elige `config.SaveProfile` o `config.ReplaceProfile` según exista el perfil y `--force`.
- `internal/config/profiles.go`: `SaveProfile` hace deep merge; `ReplaceProfile` asigna el perfil completo y valida secretos igual.
- `internal/cli/setuprepo.go:257`: el "listo" de setup depende de `failed == 0`; el paso doctor en warn no lo cuenta.

## Convenciones
- Cambios de comportamiento en comandos llevan entrada en `CHANGELOG.md` (Corregido) y changelog para consumidores en `specs/<tarea>/`.

## Trampas
- `SaveProfile` fusiona con `deepMerge`: una clave vieja (p. ej. `tracker.project`) sobrevive a un import, aunque la ayuda diga "reemplaza".
- `cmd/bflow` tarda más de 10 min en esta máquina: `bflow check` da timeout; el `go test` del check va con `-timeout 30m` (bflow.yaml).

## Decisiones
- `profile import --force` reemplaza el perfil completo (no cambia la ayuda ni la doc, que ya decían "reemplaza"); descartado mantener la fusión y cambiar el texto, porque deja apuntando al tablero equivocado sin avisar.
