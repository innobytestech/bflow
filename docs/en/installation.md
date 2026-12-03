> 🌐 **Language / Idioma:** [Español](../es/instalacion.md) · **English**

# Installation

## Requirements

- **Claude Code 2.1.271 or later**, if you use it as an agent (`bflow doctor` checks the version). **OpenCode**, if you use it as an agent.
- **Go 1.25 or later**, only for `go install` or compiling from source. The installers do not require Go.
- git. For PRs with GitHub, a token (see [configuration](configuration.md)).

## Install

Installed once per machine. Each repository only needs a short `bflow.yaml`; no bflow code is ever copied into the repository.

Linux and macOS (in `~/.local/bin`; `BFLOW_INSTALL_DIR` changes the directory):

```bash
curl -fsSL https://raw.githubusercontent.com/innobytestech/bflow/main/install.sh | sh
```

Windows (in `%LOCALAPPDATA%\Programs\bflow`, which adds to your `PATH`; `BFLOW_INSTALL_DIR` changes the directory):

```powershell
irm https://raw.githubusercontent.com/innobytestech/bflow/main/install.ps1 | iex
```

On Windows, `BFLOW_INSTALL_NO_PATH=1` prevents the script from modifying your `PATH`.

### Pinning a version

The scripts install the latest stable version. `BFLOW_VERSION` pins a specific version, with or without `v`:

```bash
curl -fsSL https://raw.githubusercontent.com/innobytestech/bflow/main/install.sh | BFLOW_VERSION=v0.1.0 sh
```

```powershell
$env:BFLOW_VERSION = 'v0.1.0'; irm https://raw.githubusercontent.com/innobytestech/bflow/main/install.ps1 | iex
```

### Verifying your download

Both scripts verify the SHA-256 of the archive against `checksums.txt` before installing. You can also download the archive for your platform from [Releases](https://github.com/innobytestech/bflow/releases). Each release comes with provenance attestation:

```bash
gh attestation verify <archive> --repo innobytestech/bflow
```

This verifies it was built by the repository's workflow.

### With Go or from source

```bash
go install innobytes.tech/bflow/cmd/bflow@latest
```

```bash
git clone https://github.com/innobytestech/bflow.git
cd bflow
go install ./cmd/bflow
```

## Verifying installation

```bash
bflow version    # prints version
bflow doctor     # validates config, tools, connections, environment, and hooks
```

If `bflow` is not found, the installation directory is not in your `PATH`.

## Setting up a repo

Inside the repo, one command:

```bash
bflow setup          # asks whatever it cannot detect
bflow setup --yes    # no questions: what it detects and the defaults
```

It runs in order what used to be several commands, and reports what it did at each step:

1. `bflow.yaml`: if missing, runs `init`. If the repo has neither `.claude/` nor `.opencode/`, it asks for the tool (Claude Code, OpenCode, both, or another one without an adapter); `--agent claude,opencode` or `--agent none` answer it upfront.
2. `.gitignore`: adds `.bflow/` if git does not ignore it yet.
3. Credentials: if the Plane or GitHub token is missing, it asks for it (`connect`). With GitHub and a signed-in `gh`, it offers to use its token. With `--yes` it does not ask for tokens: it says what to run.
4. Tracker states: if some are missing, it asks before creating them (they belong to the whole team). `--yes` creates them.
5. Every tool in `agent:`: skill, hooks and agents (`install`). Without `agent:`, the tool runs without an adapter and `render` keeps the `AGENTS.md` block.
6. The guard in git hooks (`install git`); `--no-git` skips it.
7. `doctor`, with whatever is still pending.

At the end it lists the repo files it changed so you commit them. Running it again is safe: what is already right is left alone, and whatever is missing or outdated (after `bflow update`, or if someone deleted an agent) is restored.

## Installing in your agent tool

`bflow setup` already does this; this is the step-by-step version.

Inside the repo:

```bash
bflow install claude      # or: bflow install opencode
```

- **Claude Code:** installs the skill in `~/.claude/skills/bflow/SKILL.md` (once per machine), merges hooks, permissions, and status bar into `<repo>/.claude/settings.json` without touching your existing settings, and runs `bflow render` if the repo has `agent: claude`.
- **OpenCode:** places the `/bflow` command in `$XDG_CONFIG_HOME/opencode/commands/bflow.md` (or `~/.config/opencode/commands/bflow.md`); with `opencode` under `agent:` it also runs `render`, which writes agents and the plugin to `.opencode/`.
- It is idempotent: run it again whenever you want. `--skill-only` installs only the skill or command.

Details (hooks, plugin, OpenCode models) are in [configuration](configuration.md#claude-code-and-opencode).

## Updating

```bash
bflow update            # updates to the latest published release
bflow update --check    # only checks if a new version exists
bflow update --force    # replaces even if this binary is not from a published release (e.g. self-compiled)
```

`bflow update` selects the channel based on what is currently installed: with a prerelease you get the next one (for example, from `v0.1.0-rc.10` to `v0.1.0`); with a stable version you never receive prereleases. It also refreshes the Claude Code skill and OpenCode command if they were already installed.

## Uninstalling

`bflow uninstall` lists what it will remove and asks "¿Borro todo esto? (s/n)" (default no); `--yes` skips the question and `--dry-run` only lists. It works even if `bflow.yaml` is invalid or missing.

```bash
bflow uninstall --repo            # removes bflow from this repo
bflow uninstall --repo --purge    # also .bflow/ and its .gitignore lines
bflow uninstall --machine         # removes what bflow put on your machine
```

- `--repo` removes bflow entries from `.claude/settings.json` (hooks, permission, status bar), the agents and plugin written by `bflow render`, the bflow block in `AGENTS.md`, bflow's git hooks (restoring the one that was there before), `bflow.yaml`, and the repo from `repos.json`. It keeps `.bflow/` and its `.gitignore` line unless you pass `--purge`.
- `--machine` removes the Claude Code skill, the OpenCode command, the keychain credentials of the profiles and repos bflow knows about, and the global config folder. If the global config folder is your home or a drive root, it deletes nothing (`unsafe_path`).

Still manual: the `bflow` binary (the install folder above; `uninstall --machine` prints its path) and any personal models bflow wrote into your user `opencode.json`.
