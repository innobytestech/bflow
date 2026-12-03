# Changelog para consumidores: GH-235 (instalación para equipos)

## Incompatibilidades

Ninguna para quien usa bflow en su repo. Un cambio requiere acción en un caso:

- **`.claude/settings.json` con hooks de antes.** Los hooks ahora van envueltos (`command -v bflow >/dev/null 2>&1 || bflow ...`). Los viejos siguen funcionando, pero sin bflow en el PATH fallan con "command not found". Acción: `bflow install claude`.

## Salida de `bflow setup` (JSON)

- Nuevo: en un repo con `bflow.yaml` versionado, `data.joined` es `true` y el paso `perfil` aparece como `ok` (sin cambio) o `changed` (creado desde `shared_profile`).
- Nuevo error `profile_missing` en `bflow setup --yes` cuando falta el perfil global y el repo no trae `shared_profile`. El texto incluye `bflow profile import <archivo>` y `bflow profile add <p>`.
- Repo sin `bflow.yaml` versionado: sin cambio (`data.joined` es `false`).

## Configuración: `shared_profile` en `bflow.yaml`

Bloque nuevo opcional. Claves permitidas: `tracker.adapter`, `tracker.url`, `tracker.workspace`, `vcs.host`, `vcs.base_branch`, `vcs.api_url`, `agent`. Cualquier otra clave, o un valor con forma de secreto, hace fallar la carga con un error que nombra `shared_profile.<clave>`.

```yaml
profile: acme
shared_profile:
  tracker:
    adapter: plane
    url: https://plane.example.com
    workspace: acme
  vcs:
    host: github
    base_branch: main
```

- Si `profile: <p>` no existe en la config global, bflow usa `shared_profile` como perfil `<p>` sin escribir en disco. Si `BFLOW_PROFILE` pide otro nombre, falla como perfil inexistente.
- Si el perfil global `<p>` existe, `shared_profile` se ignora.
- Con `shared_profile` presente, la validación de `tracker.url`, `workspace` y `project` de Plane no se exige al cargar la config.

## Comandos nuevos

- `bflow profile import <archivo> [--name <n>] [--force]`: acepta un `bflow.yaml` (toma `shared_profile` y, sin `--name`, el nombre de `profile`) o un YAML con las claves del perfil (exige `--name`). Falla con `profile_exists` si el perfil ya existe con otros valores, salvo con `--force`. Una URL falla con `usage` ("import por URL no está soportado").
- `bflow profile use <p> --share`: escribe `shared_profile` en `bflow.yaml` con los datos no secretos del perfil `<p>`, reemplaza uno previo y conserva el resto del archivo.
- `bflow uninstall --repo [--purge] [--yes] [--dry-run]`: quita lo que puso bflow en el repo (entradas de `.claude/settings.json`, agentes y plugin de OpenCode, bloque de `AGENTS.md`, hooks de git con la marca de bflow, `bflow.yaml` y la entrada en `repos.json`). Conserva `.bflow/` y su línea en `.gitignore`; `--purge` también borra `.bflow/` y las líneas de `ensureIgnored`.
- `bflow uninstall --machine [--yes] [--dry-run]`: quita la skill de Claude Code, el comando de OpenCode, las credenciales del llavero y la config global. No borra el binario; dice su ruta para borrarlo a mano.
- Códigos de salida nuevos: `usage` (sin `--repo` ni `--machine`, o `--purge` sin `--repo`), `cancelled` (respuesta distinta de `s` o fin de entrada), `nothing_to_remove` (exit 0), `unsafe_path` (config global igual al home, a un ancestro del home o a la raíz de un volumen), `partial` (algún borrado falló; la lista va en `data.failed`).
- `uninstall` no necesita una config válida.

## Hooks sin bflow

- Sin `bflow` en el PATH, los hooks de `.claude/settings.json` (salvo SessionStart) y la `statusLine` salen en 0 sin salida.
- SessionStart imprime `{"systemMessage": "..."}` con el enlace a la instalación y `bflow setup`, y sale en 0.
- Con `bflow` en el PATH, el código de salida y la salida de bflow no cambian; el guard sigue bloqueando con 2.
