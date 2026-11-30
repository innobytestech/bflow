> 🌐 **Language / Idioma:** [Español](../es/cifras.md) · **English**

# Real bflow numbers in bflow

The tasks in this repository were carried out with bflow. This page publishes what was measured, task by task, and how to reproduce it. Further down, [what it measured in two production repos](#in-production-two-repos-of-one-team).

- **Cutoff:** 2026-10-16
- **bflow version:** `bflow v0.1.0-rc.9.0.20261016185512-0eec012a91ca`
- **Command:** `bflow stats --json` (the table follows the order given by `bflow stats`)

## Summary

58 completed tasks (`done` phase). Open tasks and the "no task" row are excluded.

| Metric | Median per task | Total |
|---|---|---|
| Total time | 33m | 5d6h |
| Agent time | 14m | 23h49m |
| Human time | 15m | 4d5h |
| New tokens | 221.4k | 18.2M |
| Re-read cache tokens | 4.4M | 441.1M |

- Tasks with at least one rejection at a gate: 10 of 58.
- Tasks with at least one quality round: 3 of 58.

## Table by task

| Task | Total | Agent | Human | Blocked | New | Cache | Calls | Rejections by gate | Rounds |
|---|---|---|---|---|---|---|---|---|---|
| GH-5 | 4m | 2m | 2m | - | 64.1k | 4.2M | 44 | - | - |
| GH-6 | 23m | 10m | 12m | - | 280.2k | 12.2M | 139 | - | - |
| GH-7 | 41m | 24m | 16m | - | 513.5k | 13.0M | 209 | - | - |
| GH-8 | 46m | 24m | 19m | 2m | 545.7k | 15.9M | 231 | - | - |
| GH-11 | 18m | 15m | 3m | - | 161.8k | 2.4M | 78 | - | - |
| GH-12 | 2h22m | 22m | 1h57m | 2m | 396.8k | 9.3M | 186 | - | - |
| GH-13 | 33m | 19m | 14m | - | 634.1k | 12.5M | 169 | - | - |
| GH-14 | 2h21m | 37m | 1h43m | - | 523.5k | 16.1M | 219 | - | - |
| GH-15 | 1h19m | 30m | 49m | - | 458.4k | 8.5M | 251 | walkthrough 1 | - |
| GH-16 | 3h07m | 1h31m | 1h36m | - | 1.3M | 52.2M | 649 | pause 1 · walkthrough 1 | - |
| GH-17 | 27m | 9m | 18m | - | 202.1k | 3.4M | 79 | - | - |
| GH-19 | 24m | 13m | 11m | - | 477.7k | 8.3M | 199 | - | - |
| GH-20 | 5h39m | 4h33m | 1h05m | 14s | 832.8k | 21.5M | 327 | walkthrough 1 | - |
| GH-21 | 38m | 31m | 7m | - | 244.8k | 9.2M | 122 | - | - |
| GH-26 | 23m | 9m | 14m | - | 251.9k | 4.5M | 108 | - | - |
| GH-28 | 17m | 8m | 8m | - | 195.2k | 2.6M | 93 | - | 1 |
| GH-29 | 23h07m | 21m | 22h46m | - | 522.3k | 11.8M | 194 | - | - |
| GH-32 | 24m | 12m | 12m | - | 218.1k | 6.8M | 99 | - | - |
| GH-35 | 20m | 13m | 6m | - | 221.2k | 4.8M | 126 | - | - |
| GH-37 | 26m | 6m | 19m | - | 105.5k | 2.2M | 71 | - | - |
| GH-39 | 14m | 6m | 7m | - | 144.3k | 1.8M | 56 | - | - |
| GH-46 | 34m | 23m | 11m | - | 521.6k | 9.6M | 186 | - | - |
| GH-49 | 10m | 5m | 4m | - | 153.6k | 2.2M | 84 | - | - |
| GH-50 | 53m | 27m | 26m | - | 662.0k | 17.0M | 364 | pause 1 · walkthrough 2 | - |
| GH-51 | 59m | 35m | 23m | - | 589.0k | 16.5M | 298 | - | - |
| GH-52 | 33m | 15m | 18m | - | 162.4k | 1.8M | 53 | - | - |
| GH-53 | 51m | 15m | 36m | - | 182.7k | 2.3M | 66 | - | - |
| GH-54 | 24m | 5m | 18m | - | 154.4k | 1.7M | 53 | - | - |
| GH-55 | 23m | 14m | 8m | - | 169.5k | 3.1M | 62 | - | - |
| GH-58 | 1h18m | 22m | 56m | - | 315.5k | 6.3M | 147 | - | 1 |
| GH-59 | 13m | 9m | 3m | - | 221.5k | 3.5M | 125 | walkthrough 1 | - |
| GH-60 | 24m | 14m | 10m | - | 236.9k | 3.8M | 127 | - | - |
| GH-61 | 44h31m | 41m | 43h42m | 7m | 719.1k | 13.8M | 278 | walkthrough 1 | - |
| GH-81 | 3h29m | 11m | 3h18m | - | 261.3k | 9.7M | 130 | - | - |
| GH-84 | 1h37m | 10m | 1h26m | - | 203.7k | 1.9M | 61 | - | - |
| GH-86 | 1h40m | 44m | 56m | - | 506.7k | 11.3M | 168 | - | - |
| GH-87 | 4h06m | 9m | 3h57m | - | 143.7k | 5.6M | 102 | - | - |
| GH-88 | 3h52m | 17m | 3h34m | - | 248.0k | 7.3M | 183 | walkthrough 1 | 1 |
| GH-91 | 14m | 6m | 8m | - | 86.8k | 1.2M | 47 | - | - |
| GH-94 | 2h57m | 18m | 2h39m | - | 393.6k | 22.7M | 200 | walkthrough 1 | - |
| GH-96 | 57m | 34m | 23m | - | 412.0k | 7.7M | 154 | - | - |
| GH-98 | 1h37m | 55m | 41m | - | 534.7k | 14.2M | 204 | - | - |
| GH-99 | 56m | 17m | 39m | - | 217.8k | 3.2M | 82 | - | - |
| GH-100 | 1h04m | 46m | 18m | - | 126.2k | 1.5M | 55 | - | - |
| GH-101 | 12m | 6m | 5m | - | 90.4k | 1.3M | 51 | - | - |
| GH-103 | 14m | 8m | 6m | - | 173.2k | 2.6M | 82 | walkthrough 1 | - |
| GH-108 | 30m | 17m | 10m | 2m | 253.1k | 4.1M | 103 | - | - |
| GH-118 | 7m | 4m | 3m | - | 77.6k | 1.1M | 43 | - | - |
| GH-119 | 20m | 9m | 11m | - | 147.0k | 2.6M | 65 | - | - |
| GH-120 | 13m | 7m | 6m | - | 140.2k | 1.9M | 56 | - | - |
| GH-121 | 43m | 32m | 11m | - | 238.1k | 4.7M | 98 | - | - |
| GH-122 | 16m | 12m | 4m | - | 148.0k | 2.2M | 74 | walkthrough 1 | - |
| GH-128 | 12m | 8m | 4m | - | 117.5k | 1.6M | 52 | - | - |
| GH-129 | 1h47m | 9m | 1h38m | - | 165.6k | 1.9M | 56 | - | - |
| GH-133 | 24m | 15m | 8m | - | 214.6k | 2.4M | 70 | - | - |
| GH-134 | 13m | 9m | 3m | - | 145.2k | 1.9M | 61 | - | - |
| GH-138 | 19m | 11m | 8m | - | 198.0k | 4.4M | 132 | - | - |
| LOCAL-1 | 2h06m | 1h27m | 25m | 13m | 634.3k | 17.5M | 225 | - | - |

## Notes

- **Total:** wall-clock time from when the task starts until it finishes; this is agent + human + blocked.
- **Agent:** time when an agent was working.
- **Human:** wall-clock time with the task waiting at a gate. Includes nights and weekends, which is why there are multi-day tasks with only minutes of agent time.
- **Blocked:** time in the blocked state.
- **New:** input + output + cache write. **Cache:** tokens re-read from cache, which are counted separately because adding them to new tokens exaggerates the cost.
- **Rejections by gate** and **Rounds** come from task events. "-" indicates none (or that data does not exist), never that zero was measured.
- **Median:** a few long tasks (waiting several days) dominate the total; the median describes the typical task. Medians and totals were computed using unrounded values from `bflow stats --json`; table cells are rounded, so manual recalculations may differ in the last digit.
- **There is no comparison with/without bflow.** Nobody performed these exact same tasks without bflow; these figures describe how bflow works, not how much it saves compared to another way of working.
- Raw data (each task's log) is not versioned; this table is the published snapshot at cutoff.

## In production: two repos of one team

A team uses bflow in its backend (Go with PostgreSQL) and its frontend (Angular). This is what it measured, with no task or people names.

- **Cutoff:** 2026-11-30.
- **Backend:** Sep 28 → Nov 27, 70 tasks, 64 reached a PR.
- **Frontend:** Oct 7 → Nov 28, 41 tasks, 39 reached a PR.
- **Source:** `bflow stats --json`, each task's events, and the saved `check.json` files, from a single machine's `.bflow/`.

**The finding:** in both repos the light lane reaches a PR in under an hour and a half and has not moved. The backend's full lane went from 0.75 h of agent time per task in the first half of October to 4.2 h in the second half of November (5.5×), with 39% more new tokens (808k → 1.13M). The time went mostly into the check and into mechanical rejections that sent the agent around again.

### By lane

Medians per task. "Start → PR" is wall-clock time, including nights and waits. Human decisions are approvals and rejections at gates. Flow rejections are the times bflow sent an agent's report back.

| Repo · lane | Tasks | Start → PR | Agent | Human decisions | Flow rejections (median / total) | New tokens |
|---|---|---|---|---|---|---|
| Backend · full | 37 | 3.3 h | 1.6 h | 7 | 7 / 223 | 945k |
| Backend · light | 12 | 0.9 h | 0.6 h | 3 | 1 / 14 | 305k |
| Backend · hotfix | 15 | 2.3 h | 1.2 h | 4 | 5 / 69 | 356k |
| Frontend · full | 17 | 2.5 h | 1.5 h | 7 | 7 / 159 | 979k |
| Frontend · light | 14 | 0.8 h | 0.5 h | 3 | 0 / 9 | 370k |
| Frontend · hotfix | 8 | 0.5 h | 0.5 h | 2.5 | 3 / 24 | 198k |

### Agent hours per half-month

Median per task, by the half-month the task started. In parentheses, the number of full-lane tasks.

| Half-month | Backend full | Backend light | Backend hotfix | Frontend full | Frontend light | Frontend hotfix |
|---|---|---|---|---|---|---|
| Sep 2nd | 1.15 (3) | 0.18 | - | - | - | - |
| Oct 1st | 0.75 (11) | 0.77 | 0.45 | 3.70 (1) | 0.32 | 1.44 |
| Oct 2nd | 1.57 (9) | 0.45 | 1.50 | 0.74 (3) | 0.56 | 0.23 |
| Nov 1st | 2.09 (7) | 0.25 | 1.91 | 1.30 (10) | 0.54 | 0.58 |
| Nov 2nd | 4.16 (7) | 0.81 | 2.49 | 2.32 (3) | 0.49 | 0.73 |

- The backend full-lane rise holds for two half-months in a row, but with 7 tasks per half-month.
- The frontend's jump in the second half of November is 3 tasks: not a trend.

### Where the time went

**The check:**
- **Backend:** 7.5 min per run (p90 11.4), 225 runs (134 green). DB tests (218 s median) and non-DB tests (162 s) were ~85% of the check. A full task saved 5 runs at the median: 39.6 min of check.
- **Frontend:** 3.5 min per run (p90 5.2), 120 runs (74 green). Tests 135 s, build 56 s.
- Part of the red runs is on purpose: the contract and the hotfix reproduction test must fail.
- 3 frontend test runs that hung for lack of a timeout are excluded; one left the check open for ~50 h.

**The full lane, minutes per phase** (median per task):

| Phase | Agent BE | Human wait BE | Agent FE | Human wait FE |
|---|---|---|---|---|
| discovery | 0.7 | 5.4 | 0.8 | 6.2 |
| spec | 7.1 | 6.6 | 9.2 | 6.6 |
| contract | 18.3 | 1.0 | 17.3 | - |
| implementing | 58.3 | 6.0 | 26.3 | - |
| quality | 2.4 | - | 5.4 | - |
| documenting | 2.5 | - | 1.6 | - |
| walkthrough | - | 7.2 | - | 10.7 |
| in_review | - | 3.7 | - | 3.3 |

- Discovery, spec, review and documentation take a few minutes; the weight is in implementing and contract.
- There was also blocked time: 20 backend full tasks added up to 56.5 h, and 10 frontend ones to 5.5 h.

**Flow rejections:** 506 in total (311 backend, 195 frontend). The most frequent:

| Code | Backend | Frontend |
|---|---|---|
| `review_incomplete` (the reviewer did not open every file) | 52 | 121 |
| `narrative_comment` | 61 | 4 |
| `check_required` | 41 | 11 |
| `repro_test_missing` | 35 | 10 |
| `contract_stale` | 27 | 12 |
| `frozen_changed` | 16 | 4 |
| `contract_green` | 10 | 6 |

**Other friction (backend / frontend):**
- Permissions to change frozen tests (`freeze --allow`): 156 / 36.
- Nudges to agents that finished without reporting: 68 / 50.
- Blocks for finishing three times without reporting: 13 / 10.

### What bflow stopped

| What | Backend | Frontend |
|---|---|---|
| Destructive git commands blocked | 47 | 17 |
| Actions only a person can take (approve, unblock) | 41 | 8 |
| Frozen test edits blocked | 36 | 9 |
| REJECTED by the independent reviewer | 10 | 8 |
| Walkthrough rejected by a person | 16 | 13 |
| Hotfix linked to an already merged feature | 0 | 1 |

A frozen-test block is both protection and friction: it kept approved tests from changing, but every legitimate case needed a human permission.

### What changed in bflow because of these numbers

Already in `main`, pending a release (see the [CHANGELOG](../../CHANGELOG.md)):
- `step_timeout` and a per-step `timeout` in the check.
- `{pkgs_db_affected}` and `{pkgs_nodb_affected}`: only the packages the diff touches and their dependents. In four real backend PRs, DB packages went from 86 to 19-20, except the one with a migration, which ran everything.
- Preflight review: narrative comments or changed frozen tests stop the check within seconds.
- `review_incomplete` only blocks for 🔴 files; the rest stays visible in the walkthrough.
- `bflow check --tests` for the contract's red and the hotfix's.
- Also, to work in parallel: one worktree per task, with `exclusive` for the shared test database.

Unchanged: the guard on destructive git and `.env`, nothing to protected branches, a green check for DONE, the independent reviewer, product questions, and the walkthrough.

### Limits

- The data comes from one person's machine: `.bflow/` is local, and the others' is not here.
- Human time is waiting at gates, nights included; it is not time worked.
- Per-commit checks are saved since mid-October; there is no data before that.
- Post-merge quality was not measured, and there is no control group without bflow.
- Per-half-month samples are small: 7 full tasks per half-month in the backend in November, and 3 in the frontend's last one.

## Measure your own repo

- `bflow stats`: one line per task.
- `bflow stats <ID>`: details per phase and agent.
- `bflow stats --json`: data from this table.
- `bflow stats --calls`: spend call by call.

More in [Measuring](guide.md#measuring).
