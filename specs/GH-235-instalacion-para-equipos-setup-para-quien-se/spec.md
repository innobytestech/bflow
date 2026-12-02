# GH-235 · Instalación para equipos: setup para quien se suma, perfil compartible, hooks tolerantes, guía de inicio y uninstall

## Brief

**Objetivo:** que una persona que clona un repo con bflow quede lista con `bflow setup` sin teclear datos del tracker, que sin bflow en el PATH los hooks no ensucien la sesión, y que instalar y desinstalar estén documentados y automatizados.

**Entra:** setup en modo "me sumo" (bflow.yaml versionado) · bloque `shared_profile:` en bflow.yaml · `bflow profile import <archivo>` y `bflow profile use <p> --share` · hooks de Claude Code envueltos para no fallar sin bflow · guía de inicio es/en enlazada desde el README · `bflow uninstall --repo [--purge]` y `--machine`.

**No entra:** import por URL · hooks de OpenCode (ya toleran) · borrar el binario (Windows no borra un exe en uso; se dice la ruta) · los modelos personales que bflow escribió en el `opencode.json` del usuario (se mencionan en la guía) · cambiar los emojis de la salida de `setup`/`doctor` · worktrees de tareas abiertas al usar `--purge` (la confirmación los avisa, no se limpian).

**Decisiones nuevas:**
- [N1] Sin perfil global, `config.Load` usa `shared_profile` en memoria (no escribe); solo `setup` lo guarda en la config global. Descartado: que `Load` cree el perfil, porque los hooks escribirían en la config global.
- [N2] "Me sumo" = `bflow.yaml` versionado en git; en ese modo setup no crea estados del tracker (solo avisa). Descartado: decidir por la existencia del archivo, porque un `bflow.yaml` recién creado sin commit sigue siendo "soy el primero".
- [N3] `bflow profile use <p> --share` escribe el bloque desde el perfil global. Descartado: que el primero lo escriba a mano en YAML.
- [N4] Los hooks usan `command -v bflow >/dev/null 2>&1 || exit 0; bflow ...` (mismo patrón que los hooks de git); SessionStart imprime `{"systemMessage": ...}` para que la persona lo vea. Descartado: un binario o script wrapper aparte (habría que instalarlo, que es justo lo que falta).
- [N5] `uninstall` pide confirmación con "n" por defecto; `--dry-run` solo lista; sin `--repo` ni `--machine` es error de uso.
- [N6] Las credenciales a borrar se derivan de los perfiles globales, los repos recordados (`repos.json`) y el repo actual. Descartado: listar el llavero (no hay API común para eso).
- [N7] `--repo` también quita los hooks de git de bflow (restaura `<hook>.pre-bflow`) y saca el repo de `repos.json`; deja `attribution` en settings.json.

**Riesgos:**
- Los hooks dependen de un shell POSIX; en Windows Claude Code los corre con Git Bash. La prueba e2e se salta si no hay `sh`.
- Cambiar `adapters/claude/settings.json` puede romper pruebas congeladas de `adapters/claude` (memoria GH-229): liberarlas con `freeze --allow`.
- `--purge` y `--machine` borran datos: se mitiga con lista previa, confirmación y `unsafe_path`.
- Tarea grande (5 piezas); el discovery la dejó junta. Si en implementing se atora, la guía (T8) es la que se puede separar.

**Tamaño:** L (8 tareas; unas 900-1200 líneas con pruebas y docs).

## Discovery

# Discovery GH-235

## Alcance
Cinco piezas en una tarea (carril full):
1. `bflow setup` detecta a quien se suma: con `bflow.yaml` presente completa solo lo de la máquina (skill, credenciales, perfil), no deja cambios versionados si ya está al día, lo dice y termina con "listo, usa /bflow".
2. Perfil compartible: los datos no secretos del perfil (tracker, URL, workspace, host, rama base) viven en un bloque dentro de `bflow.yaml`, junto a `profile: <p>`. Si el perfil global falta, `setup` (y la carga de config donde aplique) lo crea desde ese bloque en vez de fallar con "perfil no existe". Además `bflow profile import <archivo>`; import por URL queda fuera de alcance.
   - Si falta el perfil y `bflow.yaml` no trae el bloque: `setup` interactivo pide los datos; con `--yes` sale con error claro que dice qué falta y el comando para importarlo.
3. Hooks tolerantes (Claude Code): cada comando de hook sale en 0 en silencio si `bflow` no está en el PATH; solo SessionStart avisa una vez con el comando de instalación. Nunca bloquean. (OpenCode ya tolera.)
4. Guía de inicio en una página, `docs/es` y `docs/en`: rutas "soy el primero en el repo" y "me sumo a un repo con bflow", cada una con la salida esperada de `doctor` y el primer `/bflow`. README (es/en) enlaza desde Inicio rápido.
5. `bflow uninstall`:
   - `--repo`: quita settings/hooks, agentes, plugin, bloque de AGENTS.md y `bflow.yaml`. Conserva `.bflow/` (specs, decisiones, historia) salvo `--purge`.
   - `--machine`: quita skill, comando de OpenCode, config global (perfiles) y credenciales del llavero.
   - Ambos muestran la lista de lo que borrarán y piden confirmación salvo `--yes`.

## Restricciones
- No tocar lo versionado cuando el repo ya está al día.
- Nada secreto en `bflow.yaml` (credenciales siguen en llavero/por máquina).
- Mensajes para personas sin emojis.

## Criterios de terminado
- e2e: repo con `bflow.yaml` + `profile: <p>` + bloque compartible; persona sin ese perfil corre `bflow setup` y queda lista sin teclear datos del tracker.
- e2e: `bflow setup` sobre repo ya configurado no deja cambios versionados y lo dice.
- Con `bflow` fuera del PATH, abrir el repo en Claude Code muestra un aviso con el comando de instalación y no errores por herramienta.
- Guía de inicio en `docs/es` y `docs/en`, enlazada desde el README.
- e2e de `bflow uninstall --repo` (con y sin `--purge`) y `--machine`.

## Referencias del scout
config.go ~l.503 (perfil no existe); setupcmds.go l.110-118 (profile add|list|use); setuprepo.go runSetup l.44; installcmds.go runInstall; adapters/claude/settings.json; install.go (fusión hooks, install_test asume una entrada PreToolUse); hookcmds.go; docs/es/instalacion.md l.119 (Desinstalar manual).

## Requirements

**Setup para quien se suma**

- R1 [D] CUANDO `bflow setup` corre en un repo cuyo `bflow.yaml` está versionado en git, el sistema DEBE omitir `init`, completar perfil, credenciales, herramientas (skill, hooks, agentes) y hooks de git, y en el paso del tracker solo revisar los estados: si faltan, DEBE avisar (`warn`) con `bflow tracker setup` sin crearlos ni preguntar.
- R2 [D] CUANDO setup termina en ese modo y ningún archivo de `managedPaths` queda pendiente de commit, el sistema DEBE decir "sin cambios en archivos versionados" y cerrar con "listo: abre <herramienta> y usa /bflow" (sin `agent:`: "listo: usa bflow prompt leader en tu herramienta"); `data.joined` DEBE ser `true`.
- R3 [N] CUANDO `bflow.yaml` no existe, no está versionado o no hay git, setup DEBE comportarse como hoy (`data.joined=false`).

**Perfil compartible**

- R4 [D] `bflow.yaml` DEBE aceptar un bloque `shared_profile:` con solo `tracker.adapter`, `tracker.url`, `tracker.workspace`, `vcs.host`, `vcs.base_branch`, `vcs.api_url` y `agent`; CUANDO trae otra clave o un valor con forma de secreto, la carga DEBE fallar con un error que nombra `shared_profile.<clave>`.
- R5 [N] CUANDO `profile: <p>` no existe en la config global y `bflow.yaml` trae `shared_profile`, `config.Load` DEBE usar ese bloque como perfil `<p>` (con la misma precedencia que un perfil global) sin escribir en disco. CUANDO el perfil global existe, el bloque DEBE ignorarse. `BFLOW_PROFILE` con otro nombre no usa el bloque.
- R6 [D] CUANDO setup ve `profile: <p>` ausente de la config global y hay `shared_profile`, DEBE guardarlo como perfil global `<p>` sin preguntar y reportar el paso `perfil` como `changed`.
- R7 [D] CUANDO falta el perfil y no hay `shared_profile`, setup interactivo DEBE pedir tracker, URL, workspace, host y rama base y guardar el perfil; con `--yes` DEBE fallar con código `profile_missing` y un texto que incluya `bflow profile import <archivo>` y `bflow profile add <p>`.
- R8 [D] `bflow profile import <archivo> [--name <n>] [--force]` DEBE aceptar un `bflow.yaml` (toma `shared_profile` y, sin `--name`, el nombre de `profile`) o un YAML con las claves de R4 (exige `--name`); DEBE validar como R4; CUANDO el perfil ya existe con otros valores DEBE fallar con `profile_exists` salvo `--force`; CUANDO el argumento empieza con `http://` o `https://` DEBE fallar con `usage` ("import por URL no está soportado").
- R9 [N] `bflow profile use <p> --share` DEBE escribir en `bflow.yaml` un `shared_profile` con los campos de R4 que tenga el perfil global `<p>`, reemplazando uno previo y conservando el resto del archivo y sus comentarios.

**Hooks tolerantes**

- R10 [D] CUANDO `bflow` no está en el PATH, cada hook de `adapters/claude/settings.json` salvo SessionStart, y la `statusLine`, DEBEN salir con 0 y sin salida.
- R11 [D] CUANDO SessionStart corre sin `bflow` en el PATH, DEBE imprimir una línea JSON `{"systemMessage": "..."}` que diga que bflow no está instalado, con `https://github.com/innobytestech/bflow#instalar` y `bflow setup`, y salir con 0.
- R12 [N] CUANDO `bflow` está en el PATH, cada hook envuelto DEBE devolver el código de salida y la salida del comando de bflow sin cambios (el guard sigue bloqueando con exit 2).
- R13 [N] `bflow install claude` DEBE reconocer como de bflow tanto los comandos viejos (`bflow ...`) como los envueltos, reemplazarlos sin duplicarlos y no tocar los del usuario; igual para la `statusLine`.

**Guía de inicio**

- R14 [D] DEBEN existir `docs/es/inicio.md` y `docs/en/getting-started.md`, cada una con las rutas "Soy el primero en el repo" / "I'm the first in the repo" y "Me sumo a un repo con bflow" / "I'm joining a repo that uses bflow", con sus comandos, la salida esperada de `bflow doctor` (y de `bflow setup` en la ruta de quien se suma), el primer `/bflow` y un checklist de los primeros minutos.
- R15 [D] `README.md` y `README.en.md` DEBEN enlazar a la guía desde "Inicio rápido" / "Quick start"; `instalacion.md`/`installation.md` DEBEN documentar `bflow uninstall` en "Desinstalar"; `comandos.md`/`commands.md` DEBEN documentar `uninstall`, `profile import` y `profile use --share`; `configuracion.md`/`configuration.md` DEBEN documentar `shared_profile`; `guia.md`/`guide.md` DEBEN enlazar a la guía de inicio.

**Desinstalar**

- R16 [D] `bflow uninstall --repo` DEBE quitar: las entradas de bflow de `.claude/settings.json` (hooks, permiso `Bash(bflow *)` y `statusLine` de bflow; el archivo se borra si queda `{}`), los archivos que listan `GeneratedAgents` de cada herramienta (agentes y plugin de OpenCode; `.opencode/plugins/bflow2/` si queda vacía), el bloque `bflow:inicio`/`bflow:fin` de `AGENTS.md` (el archivo se borra si queda vacío), los hooks de git con la marca de bflow (renombrando `<hook>.pre-bflow` a `<hook>`), `bflow.yaml` y la entrada del repo en `repos.json`. DEBE conservar `.bflow/` y su línea en `.gitignore`.
- R17 [D] CON `--purge`, `uninstall --repo` DEBE además borrar `.bflow/` del árbol principal y las dos líneas que agregó `ensureIgnored` en `.gitignore` (el archivo se borra si queda vacío).
- R18 [D] `bflow uninstall --machine` DEBE quitar la skill de Claude Code (`~/.claude/skills/bflow/`), el comando de OpenCode (`commands/bflow.md`), las credenciales del llavero de R19 y la carpeta de config global; NO DEBE borrar el binario y DEBE decir su ruta para borrarlo a mano.
- R19 [N] Las claves del llavero a borrar DEBEN derivarse, antes de borrar la config global, de los perfiles globales, de los `bflow.yaml` de los repos de `repos.json` y del repo actual: `secrets.Key("plane", tracker.url)` con tracker plane y `secrets.Key("github", githubHost(vcs.api_url))` con host o tracker github. Una clave que no existe no es error.
- R20 [D] Antes de borrar, `uninstall` DEBE mostrar la lista de rutas y claves; sin `--yes` DEBE preguntar "¿Borro todo esto? (s/n)" con "n" por defecto, y con otra respuesta o fin de entrada no DEBE borrar nada y DEBE salir con código `cancelled`. Con `--dry-run` solo lista. Sin `--repo` ni `--machine` DEBE fallar con `usage`. `--purge` sin `--repo` DEBE fallar con `usage`.
- R21 [N] `uninstall` NO DEBE borrar fuera de la raíz del repo, la carpeta de hooks de git, las carpetas de skill/comando de cada herramienta y la config global; CUANDO la config global resuelve al home del usuario o a la raíz de un volumen DEBE fallar con `unsafe_path` sin borrar nada.
- R22 [N] `uninstall` NO DEBE requerir una config válida: funciona con `bflow.yaml` inválido o ausente (con `--repo` y sin nada que quitar dice "nada que quitar" y sale con 0).
- R23 [N] CUANDO un borrado falla, `uninstall` DEBE seguir con los demás, listar los que fallaron y salir con error (`partial`).

## Design

### Perfil compartible (`internal/config`)

Formato en `bflow.yaml`:

```yaml
profile: acme
shared_profile:          # datos no secretos del perfil acme; las credenciales siguen en el llavero
  tracker: {adapter: plane, url: https://plane.acme.dev, workspace: acme}
  vcs: {host: github, base_branch: main}
  agent: [claude]
```

- `Config.SharedProfile map[string]any \`yaml:"shared_profile,omitempty"\`` (hace falta por `KnownFields(true)`).
- `var SharedProfileKeys = map[string][]string{"tracker": {"adapter","url","workspace"}, "vcs": {"host","base_branch","api_url"}, "agent": nil}` (nil = valor escalar o lista).
- `func ValidateSharedProfile(m map[string]any) error`: rechaza claves fuera de `SharedProfileKeys` ("shared_profile.tracker.token no se admite: solo ...") y aplica `findSecrets(m, "shared_profile")`. La llama `Load` sobre `repoMap["shared_profile"]` antes del merge, y `profile import`.
- `Load` (config.go ~l.501): si `globalProfiles[profile]` no existe, `profile == repoMap["profile"]` y hay bloque válido, usa `pm = bloque`, fija `c.Sources.Profile = profile` y `c.ProfileFromRepo = true` (campo nuevo `yaml:"-"`). Si no, el error de hoy, con " · bflow setup lo crea si bflow.yaml trae shared_profile" al final.
- `func SetSharedProfile(root string, values map[string]any) error` (profiles.go): edición de texto como `SetRepoProfile`: quita el bloque `shared_profile:` existente (la línea de clave de nivel 0 y las siguientes con sangría o vacías dentro del bloque) y agrega el nuevo al final serializado con `yaml.Marshal`, precedido del comentario de arriba. No toca otras líneas.
- `func ProfileValues(c Config) map[string]any`: extrae de un perfil cargado solo los campos de `SharedProfileKeys` no vacíos (lo usan `--share` y la comparación de `import`).

### Setup (`internal/cli/setuprepo.go`)

- `func versioned(root, rel string) bool`: `git ls-files --error-unmatch -- <rel>` con `cmd.Dir=root`; false sin git.
- `runSetup`: `joined := bflow.yaml existe && versioned(root, config.RepoFile)`. Antes de `config.Load`, paso nuevo `perfil` vía `func ensureProfile(p *prompter, root string, yes bool) (setupStep, error)`:
  - sin `profile:` en el repo o con perfil global presente: `ok`;
  - con `shared_profile`: `config.SaveProfile(p, bloque)` → `changed` "perfil <p> creado desde bflow.yaml";
  - sin bloque e interactivo: pregunta con `p.ask` tracker (local|plane|github), URL y workspace (solo si no es local/github), host y rama base, y guarda → `changed`;
  - sin bloque y `--yes`: devuelve `output.Fail("profile_missing", ...)`; setup termina ahí con el paso en `fail`.
- Paso 4 con `joined`: solo `tracker setup --dry-run`; si faltan estados → `warn` "faltan estados (...): quien administra el tracker corre bflow tracker setup".
- `setupEnvelope(c, steps, joined bool, tools []string)`: agrega `data.joined`; con `joined` y sin `pending`: líneas "sin cambios en archivos versionados" y la de "listo" de R2 (`tools` = `cfg.Agent`; si hay varias: "abre Claude Code u OpenCode y usa /bflow").
- Los textos nuevos no llevan emojis (las marcas existentes no se tocan).

### Perfil: comandos (`internal/cli/setupcmds.go`)

- `profile import`: `Register(&Command{Name: "profile import", Summary: "importa un perfil desde un archivo (bflow.yaml con shared_profile o YAML del perfil): profile import <archivo> [--name n] [--force]", ...})`, `func runProfileImport(c *Ctx) output.Envelope`. Errores: `usage` (sin archivo, URL, sin nombre), `invalid` (validación), `profile_exists`. Éxito: `profile_saved` con `name`, `path`.
- `profile use`: flag `--share`; tras `SetRepoProfile`, si `--share`: `SetSharedProfile(root, ProfileValues(ps[n]))`; texto "este repo usa el perfil <n> y lo comparte en bflow.yaml (commitéalo)". Perfil sin campos compartibles → `usage` "el perfil <n> no tiene datos que compartir".

### Hooks (`adapters/claude/settings.json`, `internal/adapters/agent/claude/install.go`)

- Prefijo común `command -v bflow >/dev/null 2>&1 || exit 0; ` delante de cada comando (`bflow guard --reads`, `hook notify`, `guard --post`, `hook tokens`, `hook subagent-stop`) y de `bflow statusline`.
- SessionStart: `command -v bflow >/dev/null 2>&1 || { printf '%s\n' '{"systemMessage":"bflow no está instalado en esta máquina: instálalo (https://github.com/innobytestech/bflow#instalar) y corre bflow setup en el repo"}'; exit 0; }; bflow hook session-start`.
- `const HookGuard = "command -v bflow >/dev/null 2>&1 ||"` y `func IsBflowCommand(s string) bool` = `HasPrefix(s, "bflow ") || HasPrefix(s, HookGuard)`; reemplaza los tres `HasPrefix(..., "bflow ")` de `onlyBflow`, `dropBflow` y la `statusLine`.
- Se regenera `.claude/settings.json` del propio repo con `bflow install claude`.
- Descartado: un único hook SessionStart que exporte una variable (Claude Code no comparte entorno entre hooks).

### Desinstalar (`internal/cli/uninstall.go`, nuevo)

```go
Register(&Command{Name: "uninstall", Summary: "quita bflow del repo o de la máquina: uninstall --repo [--purge] | --machine [--yes]", ...}) // flags: repo, machine, purge, yes (bool)

type uninstallItem struct {
    Kind   string `json:"kind"`   // file, dir, settings, block, githook, keyring, repos
    Target string `json:"target"` // ruta absoluta o clave del llavero
    Detail string `json:"detail,omitempty"`
    Err    string `json:"error,omitempty"`
}
func runUninstall(c *Ctx) output.Envelope
func uninstallRepoPlan(c *Ctx, root string, purge bool) []uninstallItem
func uninstallMachinePlan(c *Ctx, home string) ([]uninstallItem, error) // error: unsafe_path
func credentialKeys(cfgs []*config.Config) []string                    // R19, ordenadas y sin duplicados
func applyUninstall(c *Ctx, items []uninstallItem) []uninstallItem     // devuelve los que fallaron
```

- Interfaces opcionales en `cli.go`, implementadas por los adaptadores:
  - `SettingsRemover { RemoveSettings(root string) (changed bool, err error) }` (Claude): `unmergeSettings(cur []byte) (out []byte, empty bool, err error)` usa `dropBflow`, quita entradas y eventos vacíos, `hooks` vacío, `Bash(bflow *)` de `permissions.allow` (y `allow`/`permissions` vacíos), `statusLine` si `IsBflowCommand`; deja `attribution`. Con `empty`, borra el archivo.
  - `SkillRemover { SkillDir(home string) (string, error) }`: Claude → `~/.claude/skills/bflow`; OpenCode → la ruta de `commandPath`. Se borra lo que devuelve.
- Repo: raíz con `config.FindRoot(c.Dir)`; estado con `config.MainRoot(root)`. Sin `config.Load` (R22): el bloque de AGENTS.md se quita con `agentsMDStart`/`agentsMDEnd`; los hooks de git se leen con `git rev-parse --git-path hooks` y solo se borran los que contienen `gitHookMark`. `config.ForgetRepo(root) error` (repos.go, nuevo) saca la entrada.
- Máquina: `home` de `os.UserHomeDir()`; `config.GlobalDir()` se compara (con `filepath.Clean` y sin distinguir mayúsculas en Windows) contra `home` y `filepath.VolumeName(dir)+sep`/"/" → `unsafe_path`. Configs de R19: `config.Load` de cada repo recordado y del actual, ignorando los que fallan; más `config.LoadProfiles()` como `Config`. Llavero: `c.Secrets.Delete(k)`; `ErrNotFound` o `c.Secrets == nil` no es error. Binario: `os.Executable()` en el texto.
- Confirmación: `newPrompter(c, false).ask("¿Borro todo esto? (s/n)", "n")`; solo "s"/"si"/"sí"/"y"/"yes" confirma. Salidas: `uninstalled` (data `removed`, `failed`), `cancelled` (exit error, nada borrado), `dry_run`, `partial` (exit error), `usage`, `unsafe_path`.
- Texto: una línea por ítem ("borrar <ruta>", "quitar entradas de bflow de <ruta>", "borrar del llavero <clave>"), sin emojis.

### Seguridad

- Authz: comandos locales; no hay red salvo lo que ya hace setup. `profile import` lee solo el archivo dado (sin URL).
- Validación: `shared_profile` e import pasan por lista blanca de claves y `findSecrets`; un token en el bloque se rechaza (nunca llega a git por bflow).
- Borrados: solo rutas armadas por bflow dentro de los cuatro lugares de R21; agentes y plugin solo si llevan `GeneratedMark` (los que la persona editó y les quitó la marca se quedan y se listan como "no es de bflow, se deja"); hooks de git solo con `gitHookMark`; `unsafe_path` para la config global; confirmación por defecto "n".
- Datos sensibles: las claves del llavero se muestran por nombre (`plane:host`), nunca su valor.

### Guía (docs)

- `docs/es/inicio.md` y `docs/en/getting-started.md`: Instalar (enlace a instalación) · Ruta 1 (`bflow setup`, `bflow profile use <p> --share` si usan perfil, commit de `managedPaths`, salida de `doctor`, primer `/bflow`) · Ruta 2 (instalar, `git clone`, `bflow setup`, salida esperada de setup con "sin cambios en archivos versionados", salida de `doctor`, primer `/bflow`) · Checklist de primeros minutos · Si algo falla (perfil ausente, sin token, hooks sin bflow). Las salidas se copian de una corrida real en un repo de prueba.

## Tasks

- [ ] T1 Contrato: firmas vacías que compilan (`Config.SharedProfile`, `Config.ProfileFromRepo`, `SharedProfileKeys`, `ValidateSharedProfile`, `SetSharedProfile`, `ProfileValues`, `ForgetRepo`, `IsBflowCommand`, `HookGuard`, `SettingsRemover`, `SkillRemover`, `uninstallItem`, `runUninstall`, `uninstallRepoPlan`, `uninstallMachinePlan`, `credentialKeys`, `applyUninstall`, `runProfileImport`, `ensureProfile`, `versioned`) y las pruebas que fallan:
  - `internal/config/profiles_test.go`: `TestSharedProfileFallback` (R5), `TestSharedProfileIgnoredWithGlobal` (R5), `TestSharedProfileRejectsUnknownKey` (R4), `TestSharedProfileRejectsSecret` (R4), `TestSetSharedProfileKeepsComments` (R9), `TestForgetRepo` (R16).
  - `internal/cli/profile_import_test.go`: `TestProfileImportRepoFile`, `TestProfileImportPlainNeedsName`, `TestProfileImportExistsNeedsForce`, `TestProfileImportRejectsURL` (R8), `TestProfileUseShare` (R9).
  - `internal/cli/setuprepo_test.go`: `TestSetupMissingProfileYesFails` (R7), `TestSetupNotVersionedIsFirst` (R3).
  - `internal/adapters/agent/claude/install_test.go`: `TestMergeReplacesWrappedHooks` (R13), `TestRemoveSettingsKeepsUser`, `TestRemoveSettingsDeletesEmpty` (R16).
  - `internal/cli/uninstall_test.go`: `TestUninstallNeedsScope`, `TestUninstallCancelled`, `TestUninstallDryRun` (R20), `TestUninstallCredentialKeys` (R19), `TestUninstallUnsafeGlobalDir` (R21), `TestUninstallInvalidConfig` (R22), `TestUninstallPartial` (R23).
  - `cmd/bflow`: `TestSetupJoinerSharedProfile` (R1, R6), `TestSetupJoinerNoVersionedChanges` (R2) en `e2e_repo_setup_test.go`; `TestHooksWithoutBflowOnPath` (R10, R11) y `TestHooksWithBflowKeepExit` (R12) en `e2e_hook_test.go`; `TestUninstallRepo` (R16), `TestUninstallRepoPurge` (R17), `TestUninstallMachine` (R18) en `e2e_uninstall_test.go`; `TestGettingStartedDocs` (R14, R15) en `e2e_docs_test.go`.
- [ ] T2 `shared_profile` en `internal/config`: campo, validación, fallback de `Load`, `SetSharedProfile`, `ProfileValues`, `ForgetRepo` (R4, R5, R9).
- [ ] T3 `profile import` y `profile use --share` en `setupcmds.go` (R8, R9).
- [ ] T4 Setup: paso `perfil` con `ensureProfile`, modo `joined` (tracker solo revisa), cierre "sin cambios" / "listo" en `setupEnvelope` (R1, R2, R3, R6, R7).
- [ ] T5 Hooks: prefijo en `adapters/claude/settings.json`, `IsBflowCommand` en `install.go`, ajuste de la prueba que asume una entrada en PreToolUse si falla, `bflow install claude` sobre el propio repo; liberar pruebas congeladas de `adapters/claude` con `freeze --allow` si cambian (R10, R11, R12, R13).
- [ ] T6 `bflow uninstall --repo [--purge]`: plan, `RemoveSettings` de Claude, bloque de AGENTS.md, hooks de git, `.gitignore`, `ForgetRepo`, confirmación, `--dry-run`, fallos parciales (R16, R17, R20, R21, R22, R23).
- [ ] T7 `bflow uninstall --machine`: `SkillDir` en Claude y OpenCode, `credentialKeys` (antes de borrar la config global), config global con `unsafe_path`, ruta del binario en el texto (R18, R19, R20, R21, R23).
- [ ] T8 Docs: `docs/es/inicio.md`, `docs/en/getting-started.md` con salidas reales; enlaces en `README.md`, `README.en.md`, `guia.md`, `guide.md`; "Desinstalar" en `instalacion.md`/`installation.md` con `bflow uninstall` (y lo que sigue siendo a mano: binario, modelos personales en `opencode.json`); `comandos.md`/`commands.md`; `shared_profile` en `configuracion.md`/`configuration.md` (R14, R15).
