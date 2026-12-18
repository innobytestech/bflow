> 🌐 **Language / Idioma:** [Español](../es/comandos.md) · **English**

# Commands

`bflow help` lists all commands. Any command accepts `--json` and responds with the same envelope (see [`next`](concepts.md#the-agent-contract-next)). Exit codes: `0` success, `1` error, `2` flow rejection. Square brackets indicate optional parameters; if `ID` is omitted, the active task is used.

## Flow

| Command | What it does |
|---|---|
| `status [ID] [--brief]` | Status and next step. |
| `new --lane <lane> --title "t" [--file idea.md] [--slug s]` | Creates a task and starts it. |
| `start <ID> --lane <lane> [--slug s] [--fixes ID]` | Starts a task in a lane; `--fixes` links a hotfix to the feature it corrects. |
| `approve [ID] [--gate g] [--choice n] [--note t] [--file f \| --stdin]` | Approves the pending gate. With `--gate budget`, "Yes" continues the phase. `--stdin` (discovery and plan gates only) receives the full text via stdin, up to 64 KiB: discovery goes into `## Discovery` of the spec and, with `--gate plan`, the plan goes to `specs/<ID>-<slug>/plan.md` (it cannot be empty). `--file` continues to work. |
| `reject [ID] --note "reason" [--gate g] [--to phase]` | Rejects the pending gate. With `--gate budget`, "No" blocks the task with the note without advancing the phase. In `quality` and `documenting`, without a pending gate, sends the task back to `implementing` (`--note` mandatory). With `--gate handoff` (tasks marked `(requiere: ...)`): `approve` marks them done, `reject` relaunches the implementer and `reject --to quality` discards them; `--note` required. |
| `report [ID] --agent a --verdict V [--note] [--file] [--option o]... [--stdin] [--no-repro "reason"]` | An agent reports its verdict. If it left `contract.md`, `walkthrough.md` or `reports/*.md` in its worktree, bflow moves them to the main `.bflow/` before validating (the newest wins and the paths are reported) (`--stdin`: scout report). `--no-repro`: only implementer `DONE` in hotfix; closes without reproduction test and opens the human gate `repro` (`approve --gate repro` accepts; `reject --gate repro --note` requests the test). |
| `block [ID] --reason "reason"` | Blocks the task. |
| `unblock [ID] [--note t] [--no-changelog]` | Unblocks the task and returns to its phase. With `--no-changelog` (requires `--note`), exempts the documenter from changelog when diff touches `flow.public_paths`; reason is recorded in the log. Human only. |
| `pause [ID]` | Requests stopping before quality: when implementing finishes, the `pause` gate opens for you to test. Can be repeated; in quality or later, `pause_late` is shown. Human only. |
| `drop <ID> --note "reason"` | Drops a task without finishing it. |
| `freeze [ID] [--allow <file>]... [--choice n]` | Re-freezes contract tests as they currently are; `--allow` (repeatable) lets you modify those tests once and, with a pending `decision` gate, approves the option that listed them (`--choice n` pins it) and relaunches the implementer. Human only. |
| `show [ID] task\|brief\|spec\|contract\|review-map\|questions\|decisions\|discovery\|plan\|check\|scout [--section s]` | Shows an artifact. |
| `show memory [--section mapa\|convenciones\|trampas\|decisiones]` | Shows the repo memory, assembled from `specs/*/memory.md` (150 lines at most). Drops bullets whose cited paths no longer exist and lists them apart; marks bullets that cite some missing paths. Works without an active task. |
| `task add "title" [--description t]` | Creates a task (trackers that support it, such as local). |
| `task list` | Lists open tasks in the tracker. |
| `sync [ID]` | Retries pending changes with tracker. |
| `import --from harness [--dir path] [--state-only] [--dry-run]` | Imports previous harness once. |

## Agents

| Command | What it does |
|---|---|
| `render [--check]` | Generates bflow agents for the repo's tool; `--check` fails if they do not match config. |
| `install claude\|opencode [--skill-only]` | Installs skill (or command) and bflow hooks for your tool. |
| `install git` | Puts the guard in git hooks (`pre-commit`, `commit-msg`, `pre-push`): it applies to any tool and person. An existing hook is chained. |
| `prompt leader` | The main session protocol as text, for a tool without an adapter (Codex, Antigravity, Gemini, Cursor…). |
| `prompt <agent> [ID]` | The agent's contract and craft; with an ID, also its assignment (`args` and `report`). Fails with `not_expected` if bflow is not waiting for that agent now. |

## Git and PR

| Command | What it does |
|---|---|
| `pr [ID]` | Publishes branch and opens or updates the PR for a task in `in_review`. |
| `panel [--sla]` | Commitments: closes merged or finished tasks in tracker even if in another phase, syncs, and alerts on overdue gates. |

## Quality

| Command | What it does |
|---|---|
| `check [ID] [--quick pkg] [--tests] [--verify]` | Deterministic gate check. |
| `env check [--quiet]` | Verifies API, ports, and environment variables in local environment. |
| `guard` | PreToolUse hook: reads action via stdin and blocks it (exit code 2) if it breaks a rule. |
| `eval reviewer [--craft ref] [--case c]... [--abort] [--from-fixes]` | Measures known defects caught by reviewer. Runs one case at a time with `bflow-eval-reviewer` agent and writes `.bflow/evals/<date>.json` with caught, uncaught, possible false positives, tokens, and time. Without flags, resumes open run. |
| `eval reviewer report <case> --verdict APPROVED\|REJECTED [--note t]` | Used by eval agent to report its case; not run manually. |

`eval reviewer`:

- `--craft <ref>`: reads reviewer craft from that git ref (empty = working tree). Used to compare crafts by running eval with each version.
- `--case <name>`: runs only that case (repeatable).
- `--abort`: cancels open run and removes worktrees and directory. Writes no result.
- `--from-fixes`: creates a `draft: true` skeleton in `.bflow/evals/reviewer/` for each hotfix started with `start --fixes`, with `base` and `head` populated when possible. Complete `defects` and remove `draft` manually.

Cases live in `.bflow/evals/reviewer/<case>/case.yaml`: `base` and `head` (commits), `defects` (`file`, `lines` as `N` or `N-M`, `what`), and optional `spec`. A malformed case rejects the run with `case_invalid` without creating anything. `.bflow/evals/` directories are versioned; the rest of `.bflow/` is not.

## Metrics

| Command | What it does |
|---|---|
| `stats [ID] [--calls] [--reads] [--team]` | Time per phase (agent, human, blocked), iterations, and tokens. Without ID, one line per task; with `--team`, one per person (yours and those fetched by `share pull`). Without ID, also a line `scout: sin memoria … · con memoria …` with the average scout tokens, when there are measured tasks. |
| `share push [--dry-run]` | Publishes your `.bflow/` to `refs/bflow/<you>` on the remote: whitelist only, with secrets and emails redacted. `--dry-run` lists what would go out without publishing. |
| `share pull` | Fetches the team's state into `.bflow/team/<person>/` (read-only; rewritten on every pull). |
| `statusline` | Single line for status bar (reads cache: milliseconds). |
| `watch [--interval 2s] [--once] [--open] [--web]` | Live task dashboard. |
| `ui [--port 7719] [--no-open]` | Browser dashboard across all your repositories. |

`stats` with ID additionally supports:

- `--calls`: table of model calls per run (agent or main session), with new context and re-read cache on each call. Shows where context repeats or if prefix varies across runs.
- `--reads`: which files were read and how many times, how many distinct agents touched them, and what percentage were re-reads. Without `reads-all.jsonl`, reports "no read log".

`share` uses git refs, not branches: they do not show up in the branch list, do not trigger CI and are not cloned by default. See [what goes out and what does not](configuration.md#shared-state).

## Configuration

| Command | What it does |
|---|---|
| `setup [--yes] [--no-git] [--agent a]` | Sets up the repo or brings it up to date in one step: `init` if missing, `.bflow/` in `.gitignore`, credentials, tracker states, every tool, git hooks, and `doctor`. See [installation](installation.md#setting-up-a-repo). |
| `init [--yes] [--profile p] [--tracker local\|plane\|github] [--project P] [--lang en\|es]` | Creates `bflow.yaml` detecting stack, remote, base branch, and check steps (with github, `--project owner/N`). |
| `doctor` | Validates config, tools, connections, environment, and hooks. |
| `connect plane\|github [--token t] [--url u] [--workspace w] [--from-gh]` | Saves validated credential into keychain. |
| `profile add <name> [--tracker --url --workspace --host --base --agent]` | Creates or updates a global profile. |
| `profile list` | Lists global profiles. |
| `profile use <name> [--share]` | Uses a profile in this repo; with `--share` it writes a `shared_profile` with its non-secret data into `bflow.yaml`. |
| `profile import <file> [--name n] [--force]` | Imports a profile from a `bflow.yaml` (takes `shared_profile`) or a YAML with the profile keys (requires `--name`). Fails with `profile_exists` if it exists with other values, unless `--force`; URLs are not accepted. |
| `tracker setup [--dry-run]` | Creates required states in tracker for each phase. |
| `tracker states` | Tracker states and phase mapping used by bflow for reading and writing (read-only). |

## Hooks

Installed by `bflow install`; not run manually.

| Command | What it does |
|---|---|
| `hook session-start` | Environment, commitments, and active task in a few lines. |
| `hook git pre-commit\|commit-msg\|pre-push` | Called by the git hooks from `bflow install git`. |
| `hook tokens` | Stop and SubagentStop hook: adds new tokens to the phase. In SubagentStop, also sums new calls from main session (without alerting or pruning marks); Stop alerts if task is waiting for a human. |
| `hook subagent-stop` | If a bflow agent finishes without reporting, makes it continue (maximum 2 times) and then blocks the task. |

## Maintenance

| Command | What it does |
|---|---|
| `update [--check] [--force]` | Updates bflow to latest published release. |
| `uninstall --repo [--purge] [--yes] [--dry-run]` | Removes bflow from the repo; `--purge` also deletes `.bflow/`. See [uninstalling](installation.md#uninstalling). |
| `uninstall --machine [--yes] [--dry-run]` | Removes the skill, the OpenCode command, keychain credentials, and global config. It does not delete the binary. |
| `version` | bflow version. |
| `help` | Lists commands. |

## Worktrees

With `vcs.worktrees: true` and several tasks in progress:

- Every text line from bflow and the leader starts with `[ID]` in a color fixed per task. No color with `NO_COLOR`, `TERM=dumb` or `--json`. With a single task there is no prefix.
- `bflow status` without an ID and with 2 or more tasks (none on the current branch) shows a table: task, lane, phase, turn (`YOU` or `AGENT`), waiting, since, and worktree. `--json` carries `turn`, `waiting`, `waiting_since` and `worktree` in each `View`, and `next` asks which task to continue.
- `drop <ID>`, merge, and closing the PR outside bflow remove the worktree and its folder. If it has uncommitted changes, they leave it alone and warn with the path. See [configuration](configuration.md#worktrees).
- In chat, the `--json` `next` carries `display_tag` (`**[ID]**`, no color) and the leader starts every message with it.
