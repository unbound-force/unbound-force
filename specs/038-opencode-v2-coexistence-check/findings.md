# Findings: OpenCode v2 coexistence check (#798)

**Date**: 2026-12-22
**Runner**: macOS arm64 hub (this machine) via `podman` 6.2.1
(`podman-machine-default`, libkrun) for the container leg; direct
host run for the FR-5 macOS confirmation.
**Hub v2 install**: `~/.local/share/opencode-v2` (npm prefix,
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

Procedure: `scripts/coexistence-audit.sh snapshot` → run v2 →
`diff` → `classify`. Snapshot format TSV (sha1, size, mode, path),
`.git/` excluded.

Run 1 (fresh worktree, no `npm install`): 5,400 files baseline.
`opencode run "Reply with exactly: pong"` exited 0 with `pong`
(default model `big-pickle` — no provider credentials in the
container; Ollama reachable at `host.containers.internal:11434`).
Delta: **1 create** —

| Delta | Class (harness) | Provenance |
|---|---|---|
| `.uf/replicator/replicator.log` (0 bytes) | v2-only (path regex) | Written by the `replicator serve` MCP server, not by v2; v1 writes the same file when the same MCP config loads. Gitignored (`*.log`). |

Plugin loads failed (expected, see below). Re-baseline after
`npm install --no-package-lock` in `.opencode/` (10,214 files) and
re-run `opencode run` (exit 0, `pong`):

**Delta: 0 changes.** No create/modify/delete in `.opencode/`,
`opencode.json`, lockfiles, or anywhere else in the repo.

Harness caveat: the `v1-relevant` classifier is a path regex; the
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

## R5 — macOS hub confirmation (FR-5)

Ran `~/.local/bin/opencode-v2 debug paths` on this hub (macOS arm64):

| Entry | Resolved path | Follows wrapper XDG |
|---|---|---|
| home | /Users/swaite | n/a |
| data | /Users/swaite/.local/share/opencode-v2/xdg/data/opencode | yes |
| cache | /Users/swaite/.local/share/opencode-v2/xdg/cache/opencode | yes |
| config | /Users/swaite/.local/share/opencode-v2/xdg/config/opencode | yes |
| state | /Users/swaite/.local/share/opencode-v2/xdg/state/opencode | yes |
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

Hub-specific findings that **contradict #797's verified facts**:

- `/opt/homebrew/bin/opencode` is now **v2.4.5** (brew pulled v2).
  PATH order still resolves `opencode` to `~/.local/bin/opencode`
  (v1.19.6), but the brew copy is v2 — the exact accident #797's
  Phase 0 v1-pin was meant to prevent. Any fresh shell with a
  different PATH order (or a tool that resolves Homebrew first)
  gets v2.4.5.
- The hub no longer runs "opencode 1.19.0 from /opt/homebrew/bin"
  (verified fact, 2026-11-16). v1 lives at
  `~/.opencode-1.19.6/bin/opencode` (symlinked from `~/.local/bin`).
- v1 and v2 on this hub share `$TMPDIR/opencode` (both resolve
  `tmp` there). It is per-user, but it is not major-isolated.
- This shell env sets `XDG_CONFIG_HOME=/Users/swaite/.config/opencode-enmaas`
  and `XDG_DATA_HOME=/Users/swaite/.local/share/opencode-enmaas`
  (enmaas profile); the wrapper overrides both, but any v2 process
  started *without* the wrapper in such a shell inherits the enmaas
  dirs and would share them with the v1 enmaas profile.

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
- FR-5 resolved: wrapper XDG overrides hold on the macOS hub, and
  v2's macOS defaults are XDG-shaped anyway (see R5). The hub itself
  needs attention: brew's `opencode` is now v2.4.5 (see R5), so the
  v1 pin the umbrella assumes is not currently enforced at
  /opt/homebrew/bin.

## Net assessment

Wrapper (#797 option 4) is viable with two adjustments beyond the
original proposal: (1) worktree is mandatory by default (per R4), and
(2) concurrent serve runs need distinct `--port` values (per R3).
Plugin port (#714) is confirmed blocked on the default-export
dual-entry form; nothing else in the repo write path is in v2's way.
The macOS hub confirmation passed (R5) — but R5 also disproves
#797's "hub runs opencode 1.19.0 from /opt/homebrew/bin" verified
fact: Homebrew now ships v2.4.5 there. The wrapper's isolated XDG
dirs, not PATH luck, are what keep this hub's v1 environment intact.

## R6 — Surface audits (#798, 2026-12-22)

### LSP
No LSP usage anywhere in this repo: zero config matches for `lsp`
(only prose mentions in docs and sibling clones — "heroes may include
LSP", Gaze protocol "LSP-like transport"). v2's lack of LSP is a
non-issue for us.

### CLAUDE.md
Root `CLAUDE.md` and `.cursorrules` were removed by
`openspec/changes/remove-bridge-file-scaffolding`. No repo relies on
the CLAUDE.md fallback — v2's AGENTS.md-only discovery breaks nothing
here. Scaffold reference in `.specify/scripts/bash/update-agent-context.sh`
(sets `CLAUDE_FILE`) is dead weight but harmless; noted, not changed.

### Server-API usage outside plugins
- `cmd/unbound-force/sandbox.go` — prose only (`opencode attach`,
  containerized sessions); no direct server-API calls.
- `specs/028-sandbox-command/contracts/sandbox-api.md` — spec for the
  sandbox wire protocol, mentions `127.0.0.1:4096` as the default
  serve address; spec text only. Action: sandbox docs/spec assume v1
  defaults on both ports and CLI behavior — re-check at #1180.
- No Go/TS code calls the opencode HTTP API (no `/session` HTTP
  clients, no fixed-4096 consumers) found.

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
the full Bun surface. v2's plugin runtime must provide all three
(v2.6.6 container loaded plugins far enough to hit schema validation,
not runtime — Bun availability unverified; treat Bun.spawn as the
riskiest item after the default-export break).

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
