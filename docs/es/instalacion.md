> 🌐 **Idioma / Language:** **Español** · [English](../en/installation.md)

# Instalación

## Requisitos

- **Claude Code 2.1.271 o posterior**, si lo usas como agente (`bflow doctor` revisa la versión). **OpenCode**, si lo usas como agente.
- **Go 1.25 o superior**, solo para `go install` o para compilar desde el código. Los instaladores no necesitan Go.
- git. Para PR con GitHub, un token (ver [configuración](configuracion.md)).

## Instalar

Se instala una vez por máquina. Cada repo solo necesita un `bflow.yaml` corto; nunca se copia código de bflow al repo.

Linux y macOS (en `~/.local/bin`; `BFLOW_INSTALL_DIR` cambia la carpeta):

```bash
curl -fsSL https://raw.githubusercontent.com/innobytestech/bflow/main/install.sh | sh
```

Windows (en `%LOCALAPPDATA%\Programs\bflow`, que agrega a tu `PATH`; `BFLOW_INSTALL_DIR` cambia la carpeta):

```powershell
irm https://raw.githubusercontent.com/innobytestech/bflow/main/install.ps1 | iex
```

En Windows, `BFLOW_INSTALL_NO_PATH=1` evita que el script toque tu `PATH`.

### Fijar una versión

Los scripts instalan la última versión estable. `BFLOW_VERSION` fija una versión, con o sin la `v`:

```bash
curl -fsSL https://raw.githubusercontent.com/innobytestech/bflow/main/install.sh | BFLOW_VERSION=v0.3.0 sh
```

```powershell
$env:BFLOW_VERSION = 'v0.3.0'; irm https://raw.githubusercontent.com/innobytestech/bflow/main/install.ps1 | iex
```

### Verificar lo que bajaste

Los dos scripts verifican el SHA-256 del archivo contra `checksums.txt` antes de instalar. También puedes bajar el archivo de tu plataforma de [Releases](https://github.com/innobytestech/bflow/releases). Cada release trae una atestación de procedencia:

```bash
gh attestation verify <archivo> --repo innobytestech/bflow
```

Comprueba que lo compiló el workflow del repo.

### Con Go o desde el código

```bash
go install innobytes.tech/bflow/cmd/bflow@latest
```

```bash
git clone https://github.com/innobytestech/bflow.git
cd bflow
go install ./cmd/bflow
```

## Comprobar la instalación

```bash
bflow version    # imprime la versión
bflow doctor     # valida config, herramientas, conexiones, entorno y hooks
```

Si `bflow` no se encuentra, la carpeta de instalación no está en tu `PATH`.

## Dejar listo un repo

Dentro del repo, un solo comando:

```bash
bflow setup          # pregunta lo que no pueda detectar
bflow setup --yes    # sin preguntas: lo detectado y los valores por defecto
```

Hace en orden lo que antes eran varios comandos, y dice qué hizo en cada paso:

1. `bflow.yaml`: si no existe, corre `init`. Si el repo no tiene `.claude/` ni `.opencode/`, pregunta la herramienta (Claude Code, OpenCode, las dos u otra sin adaptador); `--agent claude,opencode` o `--agent none` lo responden de antemano.
2. `.gitignore`: agrega `.bflow/` si git no lo ignora ya.
3. Credenciales: si falta el token de Plane o de GitHub, lo pide (`connect`). Con GitHub y `gh` con sesión, ofrece usar su token. Con `--yes` no pide tokens: avisa qué correr.
4. Estados del tracker: si faltan, pregunta antes de crearlos (son de todo el equipo). `--yes` los crea.
5. Cada herramienta de `agent:`: skill, hooks y agentes (`install`). Sin `agent:`, la herramienta va sin adaptador y `render` mantiene el bloque de `AGENTS.md`.
6. El guard en los hooks de git (`install git`); `--no-git` lo salta.
7. `doctor`, con lo que quede pendiente.

Al final lista los archivos del repo que cambió para que los commitees. Repetirlo es seguro: lo que ya está bien no se toca y lo que falta o quedó viejo (tras `bflow update`, o si alguien borró un agente) se repone.

## Instalar en tu herramienta de agente

`bflow setup` ya lo hace; esto es para hacerlo paso a paso.

Dentro del repo:

```bash
bflow install claude      # o: bflow install opencode
```

- **Claude Code:** instala la skill en `~/.claude/skills/bflow/SKILL.md` (una vez por máquina), fusiona los hooks, el permiso y la barra de estado en `<repo>/.claude/settings.json` sin tocar lo tuyo, y corre `bflow render` si el repo tiene `agent: claude`.
- **OpenCode:** deja el comando `/bflow` en `$XDG_CONFIG_HOME/opencode/commands/bflow.md` (o `~/.config/opencode/commands/bflow.md`); con `opencode` en `agent:` también corre `render`, que escribe los agentes y el plugin en `.opencode/`.
- Es idempotente: córrelo otra vez cuando quieras. `--skill-only` instala solo la skill o el comando.

Los detalles (hooks, plugin, modelos de OpenCode) están en [configuración](configuracion.md#claude-code-y-opencode).

## Actualizar

```bash
bflow update            # actualiza a la última versión publicada
bflow update --check    # solo dice si hay una versión nueva
bflow update --force    # reemplaza aunque este binario no venga de una versión publicada (por ejemplo, uno compilado por ti)
```

`bflow update` elige el canal según lo que tienes instalado: con una prerelease recibes la siguiente (por ejemplo, de `v0.1.0-rc.10` a `v0.1.0`); con una estable nunca recibes prereleases. También refresca la skill de Claude Code y el comando de OpenCode si ya estaban instalados.

## Desinstalar

`bflow uninstall` lista lo que va a quitar y pregunta "¿Borro todo esto? (s/n)" (por defecto no); `--yes` omite la pregunta y `--dry-run` solo lista. Funciona aunque `bflow.yaml` esté inválido o no exista.

```bash
bflow uninstall --repo            # quita bflow de este repo
bflow uninstall --repo --purge    # y además .bflow/ y sus líneas de .gitignore
bflow uninstall --machine         # quita lo de tu máquina
```

- `--repo` quita las entradas de bflow de `.claude/settings.json` (hooks, permiso y barra de estado), los agentes y el plugin que escribió `bflow render`, el bloque de bflow de `AGENTS.md`, los hooks de git de bflow (devuelve el que había antes), `bflow.yaml` y el repo de `repos.json`. Conserva `.bflow/` y su línea en `.gitignore`, salvo con `--purge`.
- `--machine` quita la skill de Claude Code, el comando de OpenCode, las credenciales del llavero de los perfiles y repos que bflow conoce, y la carpeta de config global. Si la carpeta de config global es tu home o la raíz de un disco, no borra nada (`unsafe_path`).

Sigue siendo a mano: el binario `bflow` (la carpeta de instalación de arriba; `uninstall --machine` te dice su ruta) y los modelos personales que bflow haya escrito en el `opencode.json` de tu usuario.
