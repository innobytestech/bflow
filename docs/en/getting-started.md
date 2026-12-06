> 🌐 **Language / Idioma:** [Español](../es/inicio.md) · **English**

# Getting started

Two paths, depending on your situation: you are the first person on the team to use bflow in the repo, or you are joining a repo that already uses it. Both end the same way: you open your tool and type `/bflow`. First install the binary ([installation](installation.md)). If you use a tool other than Claude Code or OpenCode, see [any tool, without an adapter](configuration.md#any-tool-without-an-adapter).

## I'm the first in the repo

You pick the team profile (tracker, host, and base branch), set the repo up, and share the non-secret parts so nobody else has to type them.

```bash
cd my-repo
bflow profile add acme --tracker plane --url https://plane.example.com --workspace acme --host github --base main
bflow setup
```

`setup` creates `bflow.yaml`, asks for the tracker token (it goes to the system keychain, never to the repo), installs the skill, hooks, and agents for your tool, and the git hooks. At the end it runs `bflow doctor`, which should show no errors:

```text
✅ config        /path/my-repo/bflow.yaml · perfil acme
✅ tracker       plane
✅ agente        claude: hooks de bflow instalados
✅ skill         claude: skill de bflow al día (~/.claude/skills/bflow/SKILL.md)
✅ agentes       6 archivos generados y al día
```

So the next person does not have to create the profile by hand, publish it in `bflow.yaml` and commit:

```bash
bflow profile use acme --share   # writes shared_profile into bflow.yaml, no secrets
git add -A && git commit -m "chore: bflow"
```

First `/bflow`: open Claude Code or OpenCode in the repo and type `/bflow` with the idea for your first task.

Checklist for the first minutes:

- [ ] `bflow doctor` shows no errors (`⚠️` warnings do not block).
- [ ] The tracker token is in the keychain (`bflow connect plane` if missing).
- [ ] `bflow.yaml`, `.claude/` (or `.opencode/`), and `.gitignore` are committed.
- [ ] Your first `/bflow` answered with the task status.

## I'm joining a repo that uses bflow

Clone and run one command. If `bflow.yaml` is versioned, `setup` does not regenerate it: it creates your profile from `shared_profile`, installs the skill on your machine, the hooks and the agents, and only checks the tracker states (if they are missing it warns you and does not create them).

```bash
git clone git@github.com:acme/my-repo.git
cd my-repo
bflow setup
```

If the repo has no `shared_profile`, `setup` asks for tracker, URL, workspace, host, and base branch; with `--yes` it fails and tells you what to do: `bflow profile import <file>` with a teammate's `bflow.yaml`, or `bflow profile add <p>`. This is the output (the messages are in Spanish) when everything is in place:

```text
✅ bflow.yaml  versionado en git: te sumas a un repo con bflow
✅ perfil      acme en tu config global
✅ .gitignore  .bflow/ ya está ignorado
✅ claude      skill, hooks y agentes al día
✅ git hooks   sin cambios

sin cambios en archivos versionados
listo: abre Claude Code y usa /bflow
```

Check with `bflow doctor` (same lines as above; store your tracker token with `bflow connect plane`). Then `/bflow` in your tool resumes the task in progress or starts a new one.

Checklist for the first minutes:

- [ ] `bflow setup` ended with "listo".
- [ ] `git status` is clean: setup should leave nothing pending to commit.
- [ ] `bflow doctor` shows no errors; if the token is missing, `bflow connect plane` or `bflow connect github`.
- [ ] `/bflow` answers in your tool.

If something does not add up, [the working guide](guide.md) has a "When something gets stuck" section. To remove bflow: [Uninstalling](installation.md#uninstalling).
