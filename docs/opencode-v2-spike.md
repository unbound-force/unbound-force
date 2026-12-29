# OpenCode v2 spike findings (#798)

Input for the migration spec (#799). R1 to R6 are by srslypleaswaite
(from PR #1708, OpenCode 2.6.6, 2026-12-22), corrected on 2026-12-29.
R7 was added on 2026-12-29 with OpenCode 2.7.0.

## What the port has to handle

- A plugin that only has the v1 `server()` form doesn't load on v2.
  Every plugin needs `setup()` too (R2, R7).
- Plugins can keep using `Bun.spawn` and `Bun.YAML` (R7).
- `session.prompt` returns at once. Read the answer with `wait`, then
  `context` (R7).
- `OPENCODE_PERMISSION` does nothing on v2, and v2 allows paths
  outside the project by default. Anything that relies on it to
  confine an agent loses that protection without an error (R7).
- `opencode attach`, `opencode export` and `run --pure` are gone (R6,
  R7).
- v1 and v2 need separate worktrees and separate serve ports (R3, R4).

## Still open

- The repo-write check (R2) ran with all four uf plugins failing to
  load, so it doesn't show what they write on v2. Repeat it once they
  are ported.
- Whether every agent, command and skill loads and behaves on v2, and
  whether v2 loses anything when it reads our v1-shaped config.
- Usage and model-mismatch reporting through a real council run.
- The fleet's own plugins on v2 (#1177).

## Test setup for R1 to R6

**Date**: 2026-12-22
**Runner**: the author's Mac (macOS arm64, not the fleet's hub) via `podman` 6.2.1
(`podman-machine-default`, libkrun) for the container leg; direct
host run for the FR-5 macOS confirmation.
**v2 install on that Mac**: `~/.local/share/opencode-v2` (npm prefix,
`@opencode/cli@2.6.6`, integrity
`sha512-G+Wo5gYbI4NDi8pYgwHONLvk9mAjy15QH4rOjP55wNcjMEJrOx+oqC6hJN5Zvui9ZVZ9tVxE3QqIa9/4SQ3AtQ==`,
matching the container's v2.6.6), invoked only through
`~/.local/bin/opencode-v2` (a sh wrapper that exports isolated
`XDG_*` to `~/.local/share/opencode-v2/xdg/{config,data,cache,state}`
and execs the pinned binary). Never on PATH as `opencode`; no global
install. v1 untouched (`~/.local/bin/opencode` → v1.19.6 symlink).
**Image**: `localhost/opencode-dev:local-v2` (local build, 3.28 GB;
`opencode v2.6.6` at `/home/dev/.opencode/bin/opencode`); v1 comparison
image `localhost/opencode-dev:local-v1`. arm64/aarch64.
**Checkout under test**: throwaway `git worktree` at `cfa1aec1`
(detached), mounted at `/work`; never the main checkout.
**XDG overrides**: `XDG_CONFIG_HOME=/scratch/config`,
`XDG_DATA_HOME=/scratch/data`, `XDG_CACHE_HOME=/scratch/cache`,
`XDG_STATE_HOME=/scratch/state` (scratch dir discarded after the run).
**Entrypoint**: `--entrypoint sh -c ...` (image entrypoint otherwise
launches an interactive shell).

## R1 — XDG path audit (FR-1)

`opencode debug paths` under the overrides (container, v2.6.6):

| Entry | Resolved path | XDG-followed |
|---|---|---|
| home | /home/dev | n/a (not XDG-scoped) |
| data | /scratch/data/opencode | yes |
| cache | /scratch/cache/opencode | yes |
| config | /scratch/config/opencode | yes |
| state | /scratch/state/opencode | yes |
| tmp | /tmp/opencode | **no** |
| bin | /scratch/cache/opencode/bin | yes |
| log | /scratch/data/opencode/log | yes |
| repos | /scratch/data/opencode/repos | yes |
| db | /scratch/data/opencode/opencode.db | yes |

Every XDG-scoped path follows its override. The one non-XDG path,
`tmp = /tmp/opencode`, is a fixed shared path under `/tmp` but was
**not observed to be created or written** during any run (the
directory did not exist afterward). All v2 state (config, DB, logs,
bun cache, plugin watchers) landed under `/scratch`.

## R2 — Repo-write audit (FR-2)

Procedure: list every file (sha1, size, mode, path; `.git/` excluded),
run v2, list again, compare. The script is in PR #1708.

Run 1 (fresh worktree, no `npm install`): 5,400 files baseline.
`opencode run "Reply with exactly: pong"` exited 0 with `pong`
(default model `big-pickle` — no provider credentials in the
container; Ollama reachable at `host.containers.internal:11434`).
Delta: **1 create** —

| Delta | Class (by path) | Provenance |
|---|---|---|
| `.uf/replicator/replicator.log` (0 bytes) | v2-only (path regex) | Written by the `replicator serve` MCP server, not by v2; v1 writes the same file when the same MCP config loads. Gitignored (`*.log`). |

Plugin loads failed (expected, see below). Re-baseline after
`npm install --no-package-lock` in `.opencode/` (10,214 files) and
re-run `opencode run` (exit 0, `pong`):

**Delta: 0 changes.** No create/modify/delete in `.opencode/`,
`opencode.json`, lockfiles, or anywhere else in the repo. This was a
one-line prompt with no tool calls, and the four uf plugins didn't
load, so it covers v2 itself and not our plugins.

Caveat: the `v1-relevant` classifier is a path regex; the
replicator log is tagged v2-only by path, but its provenance is a
shared MCP server, i.e. benign and identical under v1.

### Plugin/MCP behavior observed (relevant to #714, not a write)

- v2 resolves plugin deps from the repo's `.opencode/node_modules`;
  it does **not** auto-install them. Fresh checkout ⇒
  `failed to load plugin ... Cannot find package '@opencode-ai/plugin'`
  for all four plugins. Recovery: `npm install --no-package-lock` in
  `.opencode/` (same as v1).
- With deps installed, all four plugins fail v2's schema check:
  `Plugin must export a default definition with an id and an effect or setup function`
  (cause: missing `default.effect` / `default.setup`). This is the
  expected v1→v2 plugin API shape gap; confirms the #714 dual-entry
  requirement (`{ ...Plugin.define({ id, setup }), server() }`).
- Warning `configured plugin path must be a directory` for each
  file-entry plugin (v2 prefers directory-form plugin paths; non-fatal).
- `replicator` MCP: connected (53 tools); one malformed-message
  transport warning logged, connection succeeded.
- `dewey` MCP: failed — `granite-embedding:30m` not in host Ollama
  (`ollama pull granite-embedding:30m`, or serve with
  `--no-embeddings`). Environmental, not a v2 defect.

## R3 — Fixed ports and shared paths (FR-3)

| Item | v1 | v2 | Collision risk |
|---|---|---|---|
| `opencode serve` default | `http://127.0.0.1:4096` | `http://127.0.0.1:4096` | **Yes — same fixed port, same loopback bind** |
| `--port 0` | n/a | ephemeral (observed 38171) | none |
| `/tmp/opencode` | not observed | declared (`debug paths`), not observed created | low today; fixed shared path if ever populated |

Concurrent v1+v2 `opencode serve` instances collide on 4096. Any
wrapper or A/B harness must set explicit `--port` (or `--port 0`)
for at least one side. Ephemeral server passwords are generated per
run in both majors; not recorded here.

## R5 — macOS confirmation (FR-5)

Ran `~/.local/bin/opencode-v2 debug paths` on the author's Mac (arm64):

| Entry | Resolved path | Follows wrapper XDG |
|---|---|---|
| home | ~ | n/a |
| data | ~/.local/share/opencode-v2/xdg/data/opencode | yes |
| cache | ~/.local/share/opencode-v2/xdg/cache/opencode | yes |
| config | ~/.local/share/opencode-v2/xdg/config/opencode | yes |
| state | ~/.local/share/opencode-v2/xdg/state/opencode | yes |
| tmp | /private/var/folders/wf/rmgl2mnd1_q790f3n2n_zmtm0000gn/T/opencode | no — per-user TMPDIR |
| bin | .../xdg/cache/opencode/bin | yes |
| log | .../xdg/data/opencode/log | yes |
| repos | .../xdg/data/opencode/repos | yes |
| db | .../xdg/data/opencode/opencode.db | yes |

And with the wrapper's `XDG_*` stripped (`env -u XDG_CONFIG_HOME -u
XDG_DATA_HOME -u XDG_CACHE_HOME -u XDG_STATE_HOME`), v2 macOS
defaults are XDG-shaped anyway: `~/.local/share/opencode`,
`~/.cache/opencode`, `~/.config/opencode`, `~/.local/state/opencode`,
tmp = per-user TMPDIR. Same layout as v1's defaults.

Also seen on that Mac:

- `/opt/homebrew/bin/opencode` was v2.4.5: Homebrew ships v2 now. PATH
  order still picked v1.19.6. This is the accident the Phase 0 v1 pin
  is meant to prevent, and any machine with a Homebrew copy can hit it.
- v1 and v2 share `$TMPDIR/opencode`. It is per user, not per major.
- A shell that already sets `XDG_CONFIG_HOME` or `XDG_DATA_HOME` passes
  them to any v2 started without the wrapper, which would then share
  those directories with v1.

## R4 — Isolation decision (FR-4)

- v2 itself made **zero** v1-relevant writes to the repo
  (measured-empty today, after dependency install parity).
- A deps-less fresh checkout fails plugin loads identically in the
  A/B sense (v1 also needs `npm install`), so an A/B loop with one
  shared checkout would conflate "v2 wrote nothing" with "v2 silently
  did nothing" — misleading evidence.
- **Decision**: the `opencode-v2` wrapper defaults to a dedicated
  git worktree; mandatory, not optional. XDG overrides isolate
  `$HOME` only; they do not isolate the repo, and the evidence here
  (plugins failing loudly rather than writing) does not make a shared
  checkout safe. A mount-namespace overlay stays an option for Linux
  CI.
- Both sides must also pin explicit serve ports when running
  concurrently (see R3).
- FR-5 resolved: the wrapper's XDG overrides hold on macOS (see R5).

## Net assessment

Wrapper (#797 option 4) is viable with two adjustments beyond the
original proposal: (1) worktree is mandatory by default (per R4), and
(2) concurrent serve runs need distinct `--port` values (per R3).
Plugin port (#714) is confirmed blocked on the default-export
dual-entry form; nothing else in the repo write path is in v2's way.
The macOS confirmation passed (R5).

## R6 — Surface audits (#798, 2026-12-22)

### LSP
No LSP usage anywhere in this repo: zero config matches for `lsp`
(only prose mentions in docs and sibling clones — "heroes may include
LSP", Gaze protocol "LSP-like transport"). v2's lack of LSP is a
non-issue for us.

### CLAUDE.md
This repo has no root `CLAUDE.md`: `remove-bridge-file-scaffolding`
removed it. But gaze, replicator, eval-infra, intake-kit and snake-eyes
still have one (default branches, 2026-12-29). In the four
unbound-force repos it imports `AGENTS.md`, an agent file and the
convention packs. v2 reads only `AGENTS.md`, so it won't get those
imports. gaze, replicator and eval-infra also name the packs in
`AGENTS.md`. Check that this is enough when each repo moves (#1855).

### Server-API usage outside plugins
- `internal/sandbox` uses the server. It fixes the port at 4096
  (`DefaultServerPort` in `config.go`), polls it for health, and runs
  `opencode attach <url>` (`podman.go`). `attach` is gone in v2 (R7), so
  `uf sandbox` breaks there. #1180 covers it.
- `specs/028-sandbox-command/contracts/sandbox-api.md` documents the
  same port.
- No client for the session API was found outside the plugins.

### council-review-action (opencode CLI direct usage)
`council-review-action/scripts/run-review.sh` invokes
`timeout 300 opencode run --model … --format json --pure --file review_prompt.txt -- "<prompt>"`.
Against v2.6.6:

- `--model`, `--format json`, `--file` all exist in v2 `run` (verified
  via `--help`); `--format` still accepts `json`.
- **`--pure` does NOT exist in v2.** Passing it makes v2 print usage
  instead of running. The permission-bypass isolation the action
  relies on is gone — this is a hard break, not a warning. The v2
  replacement surface is `--auto` (auto-approve, inverse semantics —
  not equivalent) or `--standalone`/`--server`; the action needs a
  v2-native isolation story before it can run on v2.
- Model format default `google-vertex-anthropic/claude-sonnet-4-6`
  (provider/model) — v2 wants `provider/model#variant` for variants;
  plain provider/model still accepted per help text.
- A replacement was tested the next day: run from a copy of the PR
  without its `.opencode/` or config, with every tool denied except
  `read`, `glob` and `grep`. Details:
  https://github.com/unbound-force/unbound-force/issues/798#issuecomment-7994716740
- `ci_eval*.yml` install a pinned opencode and serve it on a fixed
  port for eval fixtures — same fixed-port concern as R3; pin lives
  in `.eval/lib/pins.sh` (not re-resolved here).

### Bun call sites (verify-first widened per triage)
Production code (excluding tests/helpers):

| Site | Count | Note |
|---|---|---|
| `Bun.spawn` | 13 | `.opencode/plugins/review-dispatch/index.ts` — every gh-CLI subprocess |
| `Bun.spawn` | 2 | `.opencode/plugins/uf-finale/index.ts` |
| `createBunYamlParser` (`Bun.YAML`) | shared | `.opencode/lib/reviewer-manifest.ts`, consumed by plugins |
| `Bun.stdin` | 0 | tests/helpers only |
| invoke-agent | 0 | no Bun APIs — confirms its choice as the proof-of-pattern port |

15 `Bun.spawn` sites across 2 plugins plus the shared YAML parser are
the full Bun surface at `cfa1aec1`. `main` moves: count again when each
port starts. v2's plugin runtime provides all of it (R7).

### `experimental.todo: true` (risk register)
A/B in container (v2.6.6, minimal config):

- Without the flag: model reports no todo/todowrite tool ("no").
- With `"experimental": { "todo": true }`: model reports the tool
  exists ("yes"); `debug config` shows the document accepted.
- v1.17-shaped reader (local-v1 image): parses the same config with
  no error; `experimental` normalizes to `{}` (silently dropped, no
  warning observed). v1 tolerates the field during the dual period.

Conclusion: set `experimental.todo: true` in any v2 config; safe to
leave in shared v1-shaped config.

### Org repos (file-level audit, default branches, 2026-12-22)

| Repo | opencode surface |
|---|---|
| intake-kit | full v1-shaped: `opencode.json`, 4 plugins + `.opencode/package.json`, agents, `AGENTS.md`, **`CLAUDE.md` still present** (bridge not removed there), `module/AGENTS.md` |
| .github | `opencode.json` + `AGENTS.md` + agents only — no plugins, no package.json |
| containerfile | full v1-shaped: `opencode.json`, 4 plugins + `.opencode/package.json`, agents, `AGENTS.md` |
| homebrew-tap | none (casks/formulas only) |

Both full-shape repos (intake-kit, containerfile) track the same four
plugins and will need the dual-entry port too; intake-kit's lingering
`CLAUDE.md` bridge is independent of v2.

## R7 — Plugin runtime, sessions and permissions (2026-12-29)

Setup: `@opencode/cli@2.7.0` from npm in a throwaway
`node:22-slim` container (Linux arm64), a two-file test repo, and small
probe plugins written for this check. The model was v2's free default,
`big-pickle`. One run each.

### Bun

Plugins run inside Bun 1.4.4. `Bun.spawn` ran a command and returned its
output, and `Bun.YAML.parse` worked. The 15 `Bun.spawn` calls and
`createBunYamlParser` don't need replacing for v2.7.0.

### Loading

- `{ id, setup }` in `.opencode/plugins/<name>/index.ts` loads with no
  config entry.
- `{ id, server }` fails with `Plugin must export a default definition
  with an id and an effect or setup function`. `server()` never runs.
  So a test plugin must have `setup()`, or it can't show that v2 loaded
  it. The hostile-repo fixture in PR #1708 only has `server()`; fix
  that when #1707 uses it.
- A tool added with `ctx.tool.transform` wasn't offered to the model
  directly. The model reached it through v2's `execute` tool (Code
  Mode). Tools have a `codemode` option, which wasn't tested. The spec
  should decide how the council's tools are exposed.

### Child sessions

A plugin tool created a child session, prompted it and read the answer:

| Step | Result |
|---|---|
| `session.create({ parentID, title })` | Child created, `parentID` set |
| `session.prompt({ sessionID, text })` | Returned in 2 ms with the queued message (`delivery: "steer"`) |
| `session.wait({ sessionID })` | Returned nothing once the child was done (2 s) |
| `session.context({ sessionID })` | Messages: `user`, `assistant`, `idle` |
| `session.interrupt({ sessionID, continue: false })` | `{ interrupted: true }`; a following `wait` returned within 41 ms |

- The assistant message carries `agent`, `model: { id, providerID }`,
  `finish`, `cost` and `tokens: { input, output, reasoning, cache }`.
  That covers what usage and model-mismatch reporting read.
- Its text is in `content[]`, next to `reasoning` and tool entries.
- After an interrupt, `finish` is `error`, `error.type` is `aborted`,
  and there is **no `cost` or `tokens`**. `wait` doesn't throw, so the
  executor must check `error` itself.
- When a child ends, v2 also adds a `synthetic` message with its result
  to the parent. The council must not read it as a second answer.

### Command line

| v1 | v2.7.0 |
|---|---|
| `opencode export <id>` | Gone (prints help). Use `opencode session export <id>`; it returns `info` and `messages` |
| `opencode attach <url>` | Gone (prints help). `opencode --server <url>` is the documented replacement, not tested |
| `opencode session list --format json` | Works, with `id`, `title`, `created`, `updated`, `directory`, `projectId` |

In the export, `type` and `model` sit on the message itself, not under
`info`, and the parts are in `content`.

The unauthenticated `/global/health` and `/health` both answer
200.

### Permissions

An agent was asked to read a file outside the project:

| Setting | Result |
|---|---|
| None | Read it |
| `OPENCODE_PERMISSION` with `external_directory` denied | **Read it** |
| `OPENCODE_CONFIG_CONTENT` with the same rule | Refused: `Permission denied: external_directory` |

The name `OPENCODE_PERMISSION` doesn't appear in the v2.7.0 program at
all. Pass the rules through `OPENCODE_CONFIG_CONTENT` instead. It also
refused without `--standalone`. A long-running background server wasn't
tested.
