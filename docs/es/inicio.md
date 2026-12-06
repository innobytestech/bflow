> 🌐 **Idioma / Language:** **Español** · [English](../en/getting-started.md)

# Guía de inicio

Dos caminos, según tu situación: eres la primera persona del equipo que usa bflow en el repo, o te sumas a un repo que ya lo usa. Los dos terminan igual: abres tu herramienta y escribes `/bflow`. Antes, instala el binario ([instalación](instalacion.md)). Si usas una herramienta distinta de Claude Code u OpenCode, mira [cualquier herramienta, sin adaptador](configuracion.md#cualquier-herramienta-sin-adaptador).

## Soy el primero en el repo

Eliges el perfil del equipo (tracker, host y rama base), dejas el repo listo y compartes lo que no es secreto para que el resto no tenga que teclearlo.

```bash
cd mi-repo
bflow profile add acme --tracker plane --url https://plane.example.com --workspace acme --host github --base main
bflow setup
```

`setup` crea `bflow.yaml`, pide el token del tracker (va al llavero del sistema, nunca al repo), instala la skill, los hooks y los agentes de tu herramienta, y los hooks de git. Al final corre `bflow doctor`, que debe quedar sin errores:

```text
✅ config        /ruta/mi-repo/bflow.yaml · perfil acme
✅ tracker       plane
✅ agente        claude: hooks de bflow instalados
✅ skill         claude: skill de bflow al día (~/.claude/skills/bflow/SKILL.md)
✅ agentes       6 archivos generados y al día
```

Para que quien llegue después no tenga que crear el perfil a mano, publícalo en `bflow.yaml` y commitea:

```bash
bflow profile use acme --share   # escribe shared_profile en bflow.yaml, sin secretos
git add -A && git commit -m "chore: bflow"
```

Primer `/bflow`: abre Claude Code u OpenCode en el repo y escribe `/bflow` con la idea de tu primera tarea.

Checklist de los primeros minutos:

- [ ] `bflow doctor` sin errores (los avisos con `⚠️` no bloquean).
- [ ] El token del tracker está en el llavero (`bflow connect plane` si falta).
- [ ] `bflow.yaml`, `.claude/` (o `.opencode/`) y `.gitignore` commiteados.
- [ ] Tu primer `/bflow` respondió con el estado de la tarea.

## Me sumo a un repo con bflow

Clonas y corres un solo comando. Si `bflow.yaml` está versionado, `setup` no lo regenera: crea tu perfil desde `shared_profile`, instala la skill en tu máquina, los hooks y los agentes, y solo revisa los estados del tracker (si faltan, te avisa y no los crea).

```bash
git clone git@github.com:acme/mi-repo.git
cd mi-repo
bflow setup
```

Si el repo no trae `shared_profile`, `setup` te pregunta tracker, URL, workspace, host y rama base; con `--yes` falla y te dice qué hacer: `bflow profile import <archivo>` con el `bflow.yaml` de alguien del equipo, o `bflow profile add <p>`. Lo que sale cuando todo está en su sitio:

```text
✅ bflow.yaml  versionado en git: te sumas a un repo con bflow
✅ perfil      acme en tu config global
✅ .gitignore  .bflow/ ya está ignorado
✅ claude      skill, hooks y agentes al día
✅ git hooks   sin cambios

sin cambios en archivos versionados
listo: abre Claude Code y usa /bflow
```

Comprueba con `bflow doctor` (mismas líneas que arriba; el token de tu tracker lo guardas con `bflow connect plane`). Después, `/bflow` en tu herramienta retoma la tarea en curso o arranca una nueva.

Checklist de los primeros minutos:

- [ ] `bflow setup` terminó con "listo".
- [ ] `git status` limpio: setup no debe dejar nada pendiente de commit.
- [ ] `bflow doctor` sin errores; si falta el token, `bflow connect plane` o `bflow connect github`.
- [ ] `/bflow` responde en tu herramienta.

Si algo no cuadra, [la guía de trabajo](guia.md) tiene el apartado "Cuando algo se atora". Para quitar bflow: [Desinstalar](instalacion.md#desinstalar).
