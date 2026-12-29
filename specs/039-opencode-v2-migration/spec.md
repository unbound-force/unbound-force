# Feature Specification: OpenCode v2 Migration

**Feature Branch**: `039-opencode-v2-migration`  
**Created**: 2026-12-29  
**Status**: Draft  
**Input**: User description: "Phase 0 — Speckit strategic spec
for the OpenCode v2 migration. Part of epic #1854 (Epic:
OpenCode v2 wave 1a — uf runs on v1 and v2). This is issue
#799. Goal: Write the Speckit strategic spec for the OpenCode
v2 migration at specs/039-opencode-v2-migration/. This is the
governance artifact of record for the change (umbrella D5 from
#797, supersedes #714 decision 4). Cross-repo and more than
three stories, so strategic tier."  
**Repositories**: unbound-force/unbound-force (plugins, shared
lib, scaffold, sandbox, review action, CI) plus every repo
listed in the inventory under FR-026, the fleet plugin
repositories, and jflowers/dotfiles (fleet environment,
private)

## Background

OpenCode v2 ships three intentional breaking changes: the
plugin API, the server API and its clients, and the move of
TUI config into one global file (auto-migrated). Only the
plugin API materially affects this organization's tooling: the
four registered plugins in `.opencode/plugins/` (invoke-agent,
review-dispatch, uf-workflow, uf-finale), the shared
`.opencode/lib/` they are built on, and the Go-side mirrors of
both (scaffold assets, doctor, setup). Agent definitions,
command files, skills, convention packs and v1-shaped config
keep working under v2, normalized in memory without rewriting
source files.

The one forcing function is the installer. `uf setup` installs
the latest opencode unpinned, so any machine running it
receives the v2 binary immediately, while v1 plugin
implementations do not run there. Dual-runtime support is
therefore a prerequisite for any v2 promotion, not a follow-up.
A downstream repository already hit this in the wild (#962): a
scaffolded workflow could not start on OpenCode 2.2.5 because
its plugin tools were absent.

This specification is the artifact of record for the migration
(umbrella decision D5). Execution is tracked elsewhere: wave 1a
(uf runs on v1 and v2) in epic #1854; wave 1b, and the dogfood
and cutover waves, in the fleet dispatcher's own tracker; wave
2 (the per-repo rollout) in #1855; dogfood in #806; cutover in
#807. This spec supersedes decision 4 of #714 (issues-only
tracking); #714 remains the technical reference for the port.

Verified facts at spec time (2026-12-29):

- `@opencode-ai/plugin` is pinned at 1.19.0 in both
  `.opencode/package.json` and
  `internal/scaffold/assets/opencode/package.json`, with zod
  4.6.6 alongside. The "1.4.10" figure in #714 is stale.
- The pinned v2 version is 2.6.6: the plugin SDK pin landed in
  PR #1702, the container image pins it (unbound-force/
  containerfile PR 37), and the spike's R1 to R6 ran on it. R7
  ran on 2.7.0, which is the latest v2 release. The last v1
  release is 1.19.6.
- Dual-entry plugins work on v1 >= 1.18.29 (reads `server()`)
  and on v2 (reads `define` + `setup`). PR #1702 proved the
  pattern on invoke-agent.
- As of 2.7.0, v2 still does not send agent `temperature`, and
  the todo tool is still behind `experimental`. Cutover gate
  criteria 1 and 2 do not hold yet.

## Locked Decisions (umbrella #797)

These decisions bind every phase. Changing one requires
reopening the umbrella, not amending a port pull request.

| #  | Decision                                   | Binding detail                                                                                                                                                                                    |
|----|--------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| D1 | Dual-compatible `main`                     | `main` keeps v1-shaped committed config (v2 auto-normalizes it in memory) and gains v2 plugin entrypoints incrementally through short-lived feature branches. No long-lived migration branch; no early flip of `main` to v2. |
| D2 | `support/v1` cut at cutover, 90 days       | Cut from the pre-cutover commit when cutover happens, not before. Critical and security fixes only; archived after 90 days.                                        |
| D3 | Start now, dual-period                     | Port work begins immediately. Only the final cutover is gated on v2 stability criteria.                                                                            |
| D4 | Downstream consumers are org-internal      | `uf init` / `replicator init` dual-emission is a short courtesy window; cutover can be aggressive.                                                                 |
| D5 | Speckit strategic spec                     | Cross-repo and more than three stories, so strategic tier per AGENTS.md. This spec is the artifact of record; the umbrella and sub-issues track execution. Supersedes #714 decision 4.              |

The plugin form D1 relies on: each plugin exports
`{ ...Plugin.define({ id, setup }), server() }`. v2 reads
`define` + `setup`; v1 >= 1.18.29 reads `server()`. A plugin
that only has the v1 form fails v2's schema check and never
loads (spike R2, R7), which is the confirmed blocker the port
removes.

## Spike Findings (Phase 0 input)

The spike (#798, merged as PR #1857 into
`docs/opencode-v2-spike.md`) is the evidence base. Summary of
what it established:

- **R1 — XDG paths.** Every XDG-scoped v2 path follows its
  override. `/tmp/opencode` is declared but was never observed
  created or written. All v2 state stayed under the override
  directories.
- **R2 — Repo writes.** v2 itself made zero v1-relevant writes
  to a checkout (measured empty after dependency-install
  parity). v2 does not auto-install plugin dependencies: a
  fresh checkout fails plugin loads identically on both majors
  until `npm install` runs. v2 prefers directory-form plugin
  paths (warning only, non-fatal). Caveat: the check ran with
  all four plugins failing to load, so it must be repeated
  after each port.
- **R3 — Ports.** v1 and v2 both default `opencode serve` to
  127.0.0.1:4096. Concurrent v1+v2 serve runs collide; explicit
  ports (or `--port 0`) are required for any A/B harness.
- **R4 — Isolation.** XDG overrides isolate `$HOME` only. The
  `opencode-v2` wrapper defaults to a dedicated git worktree —
  mandatory, not optional.
- **R5 — macOS.** The wrapper's XDG overrides hold on macOS.
  Homebrew now ships v2 (`/opt/homebrew/bin/opencode` was
  2.4.5 on the spike author's Mac): the exact accident the
  Phase 0 v1 pin prevents, and any Homebrew copy can hit it.
  v1 and v2 share `$TMPDIR/opencode` (per-user, not per-major).
- **R6 — Surfaces.** No LSP usage anywhere (non-issue). This
  repo has no root `CLAUDE.md`, but gaze, replicator,
  eval-infra, intake-kit and snake-eyes still carry one; v2
  discovers `AGENTS.md` only, so each is checked at rollout
  (#1855). No direct server-API clients exist outside the
  plugins. `council-review-action` invokes
  `opencode run --pure`, which v2 does not have — a hard break
  tracked as #1707. The Bun surface is 15 `Bun.spawn` call
  sites plus `createBunYamlParser`.
  `"experimental": { "todo": true }` restores the todo tool on
  v2 and v1 tolerates the field (silently dropped). Org repo
  audit: intake-kit and containerfile carry the full
  v1-shaped plugin set; .github carries config and agents
  only; homebrew-tap carries none.
- **R7 — Runtime (2.7.0).** v2 plugins run inside Bun:
  `Bun.spawn` and `Bun.YAML` work, so the existing call sites
  need no replacement. `{ id, setup }` loads with no config
  entry; `{ id, server }` never runs. Child sessions work:
  `session.prompt` returns immediately (non-blocking), the
  answer is read with `wait` then `context`; the assistant
  message carries `agent`, `model`, `finish`, `cost` and
  `tokens`; after an interrupt `finish` is `error` with no
  cost or tokens and `wait` does not throw, so the executor
  must check; a synthetic message lands in the parent when a
  child ends and must not be read as a second answer. On the
  CLI, `opencode export` is replaced by
  `opencode session export`, `opencode attach` is gone
  (`--server` is the documented replacement, untested), and
  `session list --format json` works. `OPENCODE_PERMISSION`
  does nothing on v2; permission rules must travel via
  `OPENCODE_CONFIG_CONTENT`, and `external_directory` is
  allowed by default.

Still open after the spike, and where each item lands: what
the ported plugins write on v2 (repeat R2 during each port);
whether every agent, command and skill loads and behaves
(empirical load check in #800 and port verification, counts
derived from the filesystem at execution time — the spike's
"16 agents, 32 commands" drifts as files are added); usage and
model-mismatch reporting through a real council run (#1858);
the fleet's own plugins on v2 (#1177).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A Contributor Keeps Working on v1 While `main` Gains v2 Support (Priority: P1)

A contributor (person or agent) works in this repository with
a v1 binary. Across the whole dual period, every merged
migration pull request leaves their environment working:
workflows run, the council reviews, nothing changes shape
under them. Another contributor who chooses to switch their
own binary to v2 finds the same repository works there too.

**Why this priority**: This is the migration's safety property.
Every port risks breaking every contributor; without this
story the migration cannot proceed at all.

**Independent Test**: Check out `main` with a v1 binary and run
the daily workflows; open the same checkout with a v2 binary
and confirm agents, commands, skills, MCP servers and
dual-entry plugins load. Both must pass on the same committed
files.

**Acceptance Scenarios**:

1. **Given** `main` and a v1 binary, **When** a contributor
   runs the daily workflows (unleash, review-council,
   review-pr), **Then** behavior is unchanged through every
   port pull request.
2. **Given** `main` and a v2 binary, **When** the repository
   is opened, **Then** agents, commands, skills and MCP
   servers load and the dual-entry plugins register their
   tools.
3. **Given** any port pull request, **When** it is evaluated,
   **Then** the v1 suite and the 94% plugin coverage floor
   stay green, so v1 never regresses for v2's sake.
4. **Given** the dual period, **When** committed files are
   inspected, **Then** config stays v1-shaped (no early flip).

---

### User Story 2 - Every Migration Pull Request Is Gated by the Council and Shows Both-Majors Status (Priority: P1)

The council operator opens migration pull requests knowing each
one is approved before merge by a council that runs on v1, that
pull requests touching the council's own plugins or
`.opencode/lib` are reviewed from a stable checkout, and that
CI shows both the v1 and v2 status of the plugin suite.

**Why this priority**: The council is the quality gate. If it
breaks or is bypassed mid-migration, unreviewed changes merge
into the tool that reviews everything else.

**Independent Test**: Open a port pull request; confirm the
council approves it from a stable checkout before merge, and
that CI reports both legs.

**Acceptance Scenarios**:

1. **Given** a migration pull request, **When** it is opened,
   **Then** a council review approves it before it merges, and
   the council runs on v1.
2. **Given** a pull request changing the council's own plugins
   or `.opencode/lib`, **When** the council runs, **Then** it
   reviews from a stable checkout (`main` or the latest
   release), never only its own code.
3. **Given** CI on a port pull request, **When** both legs run,
   **Then** v1 and v2 status are both visible and a regression
   on either major fails CI.
4. **Given** the council breaks on a migration branch,
   **When** that is discovered, **Then** work reverts to the
   last good release rather than continuing without review.

---

### User Story 3 - The Fleet Stays on v1 and Gains a v2 Machine Safely (Priority: P2)

The fleet operator keeps every dispatch machine on v1 while
the migration runs, then brings up one v2 user (`ocv2@mini2`,
registered as machine `mini2-v2`) alongside v1, with rollback
by disabling it. The fleet's plugins, the dispatcher, and
`uf sandbox` all keep working across the transition.

**Why this priority**: The fleet multiplies the blast radius of
an accidental v2 install; conversely it cannot dogfood v2 until
its own plugin and dispatcher surfaces are ported. It must move
deliberately, after US1 and US2.

**Independent Test**: With the fleet pinned to v1, dispatch
work and confirm no machine resolves a v2 binary; enable
`mini2-v2` and confirm it takes dispatches; disable it and
confirm the fleet returns to v1-only.

**Acceptance Scenarios**:

1. **Given** the fleet pinned to v1, **When** dispatch runs,
   **Then** no machine receives or resolves v2 by accident
   (the pin covers Homebrew copies, `uf setup`, and PATH
   order).
2. **Given** the v2 prerequisites green (ports, fleet plugins,
   dispatcher, v2 CI checks), **When** `mini2-v2` joins the
   dispatcher, **Then** it takes dispatches and disabling it
   rolls the fleet back.
3. **Given** the fleet's plugins and dispatcher ported,
   **When** a v2 machine is dispatched to, **Then** unattended
   dispatch, session tracking and supervision still work.
4. **Given** v1 and v2 users on one host, **When** both run,
   **Then** separate HOMEs and explicit serve ports keep them
   isolated.

---

### User Story 4 - Downstream Projects Keep Working on Either Major (Priority: P2)

A project owner in an org-internal repository runs `uf init`
(or upgrades a scaffolded project) and gets a project that
works with whichever opencode binary the machine runs: v1-shaped
emission for v1 runtimes, v2-native emission when v2 is
detected. The installer never overwrites a machine's pinned
binary.

**Why this priority**: D4 makes downstream consumers
org-internal, but the #962 failure class (scaffolded workflow
cannot start on v2) must close for those consumers during the
dual period, and the unpinned installer is the migration's
forcing function.

**Independent Test**: Run `uf init` on a machine pinned to v1
and on a machine running v2; both produce working projects, and
neither install path disturbs the machine's pin.

**Acceptance Scenarios**:

1. **Given** a v1 runtime, **When** `uf init` runs, **Then**
   the scaffolded project is v1-shaped and works.
2. **Given** a v2 runtime, **When** `uf init` runs, **Then**
   it emits v2-native shapes (plugin directory entries,
   `permissions` array, `experimental.todo: true`, the
   `external_directory` ask rule) that work on v2.
3. **Given** a machine that manages opencode through a version
   manager or explicit pin, **When** `uf setup` runs, **Then**
   the pin is honored and no second unpinned copy is installed.
4. **Given** an org-internal downstream repo scaffolded during
   the dual period, **When** it runs either major, **Then** the
   uf workflows' tools are present (the #962 failure class is
   closed for org-internal repos).

---

### User Story 5 - The Release Owner Cuts Over With an Escape Hatch (Priority: P3)

When the gate criteria hold, the release owner converts each
repository to v2-native config one repo at a time, flips the
scaffold and installer defaults, cuts `support/v1` from the
pre-cutover commit, and knows the rollback path.

**Why this priority**: Cutover is last and gated on everything
before it. It has no value until US1 through US4 hold, and it
must never start while the gate criteria fail.

**Independent Test**: Record the five gate criteria as holding,
convert one repo, and verify both the conversion and the
rollback (reverting the conversion commits restores v1
operation).

**Acceptance Scenarios**:

1. **Given** the five gate criteria recorded as holding,
   **When** cutover starts, **Then** each repository converts
   its config all-at-once per file, never mixing shapes.
2. **Given** cutover, **When** `support/v1` is cut, **Then** it
   is cut from the pre-cutover commit and takes only critical
   and security fixes, archived after 90 days.
3. **Given** a cutover regression, **When** the conversion
   commits are reverted, **Then** v1 operation is restored.
4. **Given** the support window closed and no v1 consumers
   remain, **When** cleanup runs, **Then** the v1 `server()`
   entrypoints are removed from the plugins.

---

### Edge Cases

- What happens when a port pull request breaks v1? It does not
  merge: both CI legs and the council gate it. If the council
  itself breaks, work reverts to the last good release.
- What happens when a pinned-v1 machine receives v2 anyway
  (Homebrew upgrade, unpinned `uf setup`, PATH order)? The
  Phase 0 pin plus doctor detection catches it and the machine
  is re-pinned before it takes work (R5 showed Homebrew
  shipping v2 to `/opt/homebrew/bin`).
- What happens when v1 and v2 serve concurrently? Both default
  to port 4096; concurrent runs must set explicit ports, and
  v2's `--port 0` works (R3).
- What happens when a child session is interrupted on v2?
  `finish` is `error`, cost and tokens are absent, and `wait`
  does not throw — the executor must check the error itself
  (R7).
- What happens when a child session ends on v2? A synthetic
  message lands in the parent session; the council must not
  read it as a second answer (R7).
- What happens when a v2 binary opens a repo whose committed
  config is v1-shaped? It loads, but `external_directory` is
  allow-by-default and the v1 permission object is not
  security-equivalent on v2 — the wrapper, CI and v2-user
  configs must carry v2-native deny rules (R6, R7).
- What happens on a fresh checkout without dependency install?
  Plugins fail to load identically on both majors; load checks
  run after dependency-install parity (R2).
- What happens when v2 changes under the pin? Every bump
  re-runs the re-check list in FR-013 before it lands.
- What happens to the todo tool during the dual period? The
  committed config carries `"experimental": { "todo": true }`:
  v2 restores the tool, v1 tolerates the field (R6).

## Requirements *(mandatory)*

### Functional Requirements

**Governance and artifact of record**

- **FR-001**: This specification MUST be the governance
  artifact of record for the OpenCode v2 migration, superseding
  #714 decision 4. Execution MUST be tracked in the epics and
  issues it references (wave 1a in #1854; wave 2 in #1855;
  fleet waves in the fleet dispatcher's own tracker; dogfood in
  #806; cutover in #807), never by editing this spec's
  requirements mid-flight.
- **FR-002**: The locked decisions D1 through D5 (table above)
  MUST govern every phase. Where a pull request conflicts with
  a locked decision, the decision wins.
- **FR-003**: The phase boundaries MUST be: Phase 0, spike and
  spec (complete when this spec and the spike findings are
  merged); Phase 1, plugin port on `main` (invoke-agent,
  uf-finale, uf-workflow, review-dispatch in that order, plus
  the CI legs); Phase 2, scaffold and installer (dual-emission,
  installer paths, `uf sandbox` version matching, the review
  action's v2 isolation); Phase 3, sibling-repo rollout (one uf
  release, then per-repo checks); Phase 4, dogfood (the
  `mini2-v2` user alongside v1); Phase 5, cutover. A phase
  MUST NOT start before its prerequisites are recorded as
  complete.
- **FR-004**: A council review MUST approve every migration
  pull request before it merges (#1849). The council runs on
  v1. A pull request that changes the council's own plugins or
  `.opencode/lib` MUST be reviewed from a stable checkout
  (`main` or the latest release), never only by its own code.
  An approval covers the commit that merges; a code change
  after approval needs a new one. A council approval MUST NOT
  replace the v2 checks. If the council breaks, work MUST
  revert to the last good release.
- **FR-005**: Gatekeeping MUST hold throughout: dependency pins
  are exact and the pinned v2 version is named in every
  pull request; every pin change carries documented rationale,
  a verified target, a rollback path, and review plus CI
  approval; no quality or governance gate is weakened (the 94%
  plugin coverage floor changes only through its own
  spec-workflow governance change, per #780). CI changes in
  this migration MUST only add checks.

**Dual-compatible `main` (Phase 1)**

- **FR-006**: Committed config on `main` MUST stay v1-shaped
  until cutover; v2 normalizes it in memory without rewriting
  files. There MUST be no long-lived migration branch and no
  early flip; ports land through short-lived feature branches,
  each rebased onto `main` before it starts (the council
  plugins change most days).
- **FR-007**: Every plugin MUST export the dual entry
  `{ ...Plugin.define({ id, setup }), server() }`. v1
  (>= 1.18.29) reads `server()`; v2 reads `define` + `setup`.
  Tool cores MUST be shared functions with two thin adapters
  (v1 `tool()` with zod; v2 `ctx.tool.transform` with JSON
  Schema input from `z.toJSONSchema()`), zod remaining the
  single source of truth for arguments. Every port pull
  request MUST leave the v1 path working: the v1 suite green
  and the 94% statements coverage floor held.
- **FR-008**: The ports MUST run one at a time (they share
  `.opencode/lib` and the scaffold mirror), in the order
  invoke-agent (proof of pattern, landed as PR #1702) →
  uf-finale → uf-workflow → review-dispatch. The CI v2 leg
  (#800) MUST land before the uf-finale port; the full council
  run on v2 (#1858) MUST wait for the review-dispatch port.
- **FR-009**: The review-dispatch port (14,118 lines) MUST be
  split into pull requests that each leave v1 working, shaped
  as: (a) runtime-agnostic refactor of `.opencode/lib` —
  extract tool cores into shared modules with
  runtime-agnostic contracts; (b) the v2 executor and shared
  watchdog (the pattern PR #1702 established:
  `agent-executor-v2`, shared watchdog, probe adapter mapping
  v2 responses onto the shared probe machinery); (c) the dual
  entry and registration adapters, with the v2 result shape
  (`content` for `output`) and `ctx.location.directory`
  captured at setup; (d) per-tool-group migrations as needed
  for review-dispatch's tool surface and its gh-CLI subprocess
  calls (which stay `Bun.spawn` per R7); (e) load and
  end-to-end verification. Each pull request in the split adds
  v2-path tests alongside the unchanged v1 tests.
- **FR-010**: The `.opencode/lib` refactor MUST be
  runtime-agnostic so the suite runs with no real runtime
  present: v1-path tests exercise `server()` with fake
  clients; v2-path tests use a fake `ctx` with a domain-shaped
  client (`prompt`/`wait`/`context`). Both MUST run under
  `make plugin-test`. Real-binary smoke (one v1 pass, one v2
  pass) is a one-time manual validation per plugin; continuous
  dual-compat verification is carried by the CI v2 leg.
- **FR-011**: The v2 execution semantics the ports MUST handle,
  per the spike: `session.prompt` is non-blocking (read the
  answer with `wait`, then `context`); an interrupted session
  ends with `finish: "error"`, no cost or tokens, and `wait`
  does not throw — the executor MUST check; usage and cost are
  read directly from the assistant message (`cost`, `tokens`,
  `model: { id, providerID, variant? }`); the synthetic parent
  message a finished child produces MUST NOT be read as a
  second answer; abort becomes an interrupt; `Bun.spawn` and
  `Bun.YAML` stay (R7). Each port MUST verify its tools are
  reachable by the dispatching model end-to-end, and record
  which mechanism v2 actually uses (direct visibility or Code
  Mode mediation); the CI load check asserts reachability, not
  just registration.

**Versions and pins**

- **FR-012**: One v2 version MUST be used everywhere: the
  plugin SDK pin, the CI v2 leg, and the container image. That
  version is 2.6.6 at spec time (PR #1702, containerfile PR 37,
  spike R1–R6; R7's runtime facts were verified on 2.7.0). The
  exact pin is re-resolved at each work start, and every
  migration pull request MUST name the v2 version it pins.
- **FR-013**: A v2 pin bump MUST re-check, before landing: the
  cutover gate items (temperature sent with requests; todos
  stable past `experimental`); plugin API stability; Bun
  availability in the plugin runtime; the tool surface the
  review action's allow list depends on; the CLI surface the
  fleet dispatcher and `uf sandbox` consume (`session export`,
  `--server`, the absence of `attach`); message shapes for
  provenance and usage; permission-rule delivery
  (`OPENCODE_CONFIG_CONTENT`, since `OPENCODE_PERMISSION` is
  inert on v2); fixed serve ports; plugin path handling
  (directory form); and `experimental.todo` behavior.
- **FR-014**: The pinned dependency addition MUST be
  `@opencode/plugin` (the v2 SDK; exact pin, resolved at work
  start, currently 2.6.6) alongside the existing
  `@opencode-ai/plugin` 1.19.0, with zod 4.6.6 unchanged, in
  both `.opencode/package.json` and the scaffold mirror
  `internal/scaffold/assets/opencode/package.json`. Rationale:
  v2 compatibility per the dual-entry decision (D1) — this is
  the dependency-requirement class of pin change the
  Gatekeeping rule allows, as PR #1702 documented (including
  its `effect` override bump 4.0.0-beta.103 → 4.1.0, an exact
  requirement of `@opencode/plugin` 2.6.6). Verification: the
  target's `dist.integrity` and git head recorded in
  `plugin-package-provenance.json` and enforced by scaffold
  tests; the doctor `reviewPluginPackages` check learns the new
  pin. Rollback: revert the pull request — `server()` keeps
  v1 working, so reverting restores v1-only plugins with no
  stranded state. Review plus CI approval complete the
  gatekeeping conditions.

**Tooling environment**

- **FR-015**: Until Phase 4, the opencode doing the work MUST
  be v1 everywhere (contributors, uf, the fleet dispatcher and
  the fleet plugins). v2 MUST run only in the isolated
  surfaces: CI (#800, #1858), the v2 container image, the
  dedicated `ocv2@mini2` user, or the pinned `opencode-v2`
  wrapper. v2 MUST NEVER be installed on PATH as `opencode` or
  in a v1 user's default XDG directories. The wrapper MUST use
  its own XDG directories, a dedicated git worktree (mandatory,
  per R4), and an explicit serve port when run concurrently
  with v1 (per R3). One opencode major per user/HOME, not per
  host: a second user on the same host is safe; a second
  binary in the same HOME is safe only behind the wrapper.

**CI parity**

- **FR-016**: CI MUST run a v2 leg (#800): it installs the
  pinned v2, runs the plugin suite covering both paths, loads
  each ported plugin in the v2 binary and checks that its full
  tool list is present (no model calls), and names the plugins
  not yet ported rather than failing on them or skipping them
  silently. The v1 leg MUST keep running the same suite. The
  v2 leg MUST land before the uf-finale port so every
  remaining port pull request shows its v2 status. It only adds
  checks.
- **FR-017**: CI MUST run a full review council under the
  pinned v2 (#1858): a finalized verdict with intact
  provenance, usage and model-mismatch reporting, against a
  small council scenario. It runs on `main` on a weekly
  schedule alongside the council evals, plus manual dispatch;
  it is not a per-pull-request required check (it makes model
  calls; per-PR v2 coverage comes from #800's load check). The
  job MUST fail when the council breaks on v2.
  `council-review-action` MUST stay out of the v2 leg until
  #1707 is done.

**Scaffold, installer, sandbox, and the review action (Phase 2)**

- **FR-018**: `uf init` MUST emit version-gated dual output
  (#801): v1-shaped config and package assets for v1 runtimes;
  v2-native shapes when v2 is detected (plugin directory
  entries, `mcp.servers` nesting, `permissions` array,
  `experimental.todo: true`, and the `external_directory` ask
  rule to preserve v1's security posture). Scaffold drift
  tests MUST assert both emission shapes. Downstream
  individual-file plugin paths MUST be handled during upgrade
  (directory entries, no duplicate registration). The
  provenance probe MUST resolve tool definitions under v2.
- **FR-019**: The installer MUST honor pins: where opencode is
  managed by a version manager (mise) or explicitly pinned,
  `uf setup` MUST leave it alone rather than installing a
  second unpinned copy through brew or dnf. An explicit v2
  install path MUST be opt-in via flag until cutover. Doctor
  and post-install guidance MUST report which major is
  installed. v2 installs come from npm `@opencode/cli` at an
  exact version with recorded integrity (the verified wrapper
  pattern); Homebrew is a documented hazard, never the pinned
  install source (R5).
- **FR-020**: The unpinned-install risk MUST be contained
  during the dual period: every machine is pinned to v1
  (jflowers/dotfiles#37) until the Phase 2 dual support lands,
  and the pin MUST cover Homebrew copies and PATH order, not
  just the primary install. `uf doctor` MUST surface an
  accidental v2 binary.
- **FR-021**: `uf sandbox` MUST match the container image's
  opencode major to the host's (#1180): it reads the host's
  major and chooses the matching image tag by default (an
  explicit `--image` still wins), compares versions before
  connecting and fails with a message naming both versions on a
  mismatch, and picks a free host port during the dual period
  (two users on one host can run sandboxes at once). The
  container image (unbound-force/containerfile#14) MUST pin
  opencode, publish separate `:v1` and `:v2` tags with version
  labels for both architectures, and keep `:latest` pointing at
  v1 until cutover; its pinning pull request MUST merge before
  any other change in that repo (until then every push rebuilds
  `:latest` with the newest opencode, which is v2). Doctor
  reports the host major and the image it maps to.
- **FR-022**: The review action's v2 isolation MUST replace
  `--pure` (absent in v2, #1707) with the verified two-layer
  replacement: isolation by absence — run from a sanitized
  copy of the PR tree (its `.opencode/` removed) with the
  Divisor agents copied in — plus deny-by-default v2
  permissions (wildcard deny with explicit `read`/`glob`/
  `grep` allows). The two layers MUST be produced from one
  fused, versioned artifact so they cannot drift; the
  hostile-repo fixture canary and a tool-surface assertion
  MUST cover them (upstream tool additions that bypass the
  allow list fail the suite). Until this lands, the action MUST
  stay pinned to v1 and MUST NOT appear in the v2 CI leg. The
  accepted costs are recorded: a read-only reviewer (comments
  only, no inline fix application), allow-list additions each
  needing a test, fail-closed permission errors that need
  careful path handling, per-mode sanitization with one code
  path, and PR-tree duplication cost in CI.

**Fleet and tooling (wave 1b; tracked in the fleet
dispatcher's own tracker)**

- **FR-023**: The fleet's opencode plugins MUST be ported to
  the same dual form (#1177): auto-question first (unattended
  dispatch depends on it), then supervisor, session-search,
  session-notes, research-harness, debug-harness, with one
  short-lived branch and pull request per repository and a v2
  CI job in each repository we own. The herdr opencode
  integration is the blocker with no substitute: it MUST
  either support v2 upstream or block dogfood. Third-party
  plugins (dynamic-context-pruning, the hashline plugin,
  ripwire's plugin) MUST each reach a documented decision
  (upstream support, or drop/disable for v2 users). No fleet
  machine moves to v2 before this requirement is done.
- **FR-024**: The fleet dispatcher MUST work against both
  binaries (#1178): it detects the opencode major per machine
  at the point of use and branches only where shapes differ;
  it handles the v2 CLI surface (`opencode session export`
  replacing `opencode export`; `--server` replacing
  `opencode attach`; `session list --format json` unchanged);
  it delivers permission rules through
  `OPENCODE_CONFIG_CONTENT` (`OPENCODE_PERMISSION` is inert on
  v2, and `external_directory` flips to allow-by-default); and
  it re-verifies busy/idle/done detection against non-blocking
  prompts. Per-machine version display MUST stay through the
  transition.

**Dogfood (Phase 4)**

- **FR-025**: The dogfood user MUST be a second Unix user on
  mini2 (`ocv2@mini2`), registered with the dispatcher as
  machine `mini2-v2`, with its own HOME, mise v2 pin, opencode
  config, checkouts, podman storage and herdr server (tracked
  in the dogfood wave's epic and jflowers/dotfiles#37). Its
  scope is unbound-force checkouts only. Prerequisites: the
  plugin ports, the fleet plugins (including herdr's
  integration) and the dispatcher done, and the v2 CI checks
  (#800, #1858) green. While v2 does not send temperature
  (cutover gate 1), review tasks MUST stay out of its
  dispatcher task list. The date it starts taking work MUST be
  recorded so council results before and after are compared
  separately, and friction MUST be collected (broken
  workflows, plugin behavioral differences, normalization
  warnings, permission surprises). Rollback is
  `enabled = false`. Every dispatch machine MUST have podman
  (mini2 and lap2 do not yet; jflowers/dotfiles#388).

**Rollout (Phase 3 / wave 2, #1855)**

- **FR-026**: The rollout MUST proceed as: roll out uf 0.33.0
  (or later), which carries the council's action verdict, to
  every repo before any release with ported plugins ships, so
  the verdict calibration does not mix the two; then release
  uf with the wave-1a ports in it (the owner cuts it);
  re-scaffold one canary repository first and
  wait for a full review-council run there on both versions;
  then re-scaffold the rest. Each repository MUST be checked
  on v1 and v2: agents, commands, skills, plugins and MCP
  servers load, and one real command works. Go tests MUST run
  on re-scaffold pull requests (Gaze's CI skips them and such
  a pull request broke its `main` once, gaze#596).
  containerfile is handled by hand. The other scaffolding
  tools that write `.opencode/` files (`replicator init`,
  `gaze init`, vibe-check's init) MUST be made safe on v2, and
  dewey's checked. Repositories still carrying a `CLAUDE.md`
  (gaze, replicator, eval-infra, intake-kit, snake-eyes) MUST
  be checked for what its imports lose when only `AGENTS.md`
  is discovered. The switch MUST land just after a weekly
  council eval, or the baseline MUST be re-run on both sides,
  so comparison stays fair. The full inventory of repositories
  carrying the four uf plugins:

| Repository     | Organization   | uf plugins | Notes                                              |
|----------------|----------------|------------|----------------------------------------------------|
| unbound-force  | unbound-force  | source     | The port lands here.                               |
| gaze           | unbound-force  | scaffolded | `CLAUDE.md` present; Go tests on re-scaffold (#803). |
| dewey          | unbound-force  | scaffolded | Verification pass #802.                            |
| replicator     | unbound-force  | scaffolded | #804; agent-kit dual-emission.                     |
| website        | unbound-force  | scaffolded | Verification pass #805.                            |
| eval-infra     | unbound-force  | scaffolded | Eval driver; `CLAUDE.md` present.                  |
| intake-kit     | unbound-force  | scaffolded | Full v1 shape; `CLAUDE.md` present.                |
| containerfile  | unbound-force  | scaffolded | Handled by hand; image pins live here.             |
| .github        | unbound-force  | none       | Config and agents only.                            |
| homebrew-tap   | unbound-force  | none       | Casks and formulas only.                           |
| snake-eyes     | zero-dot-force | scaffolded | `CLAUDE.md` present.                               |
| bump-bot       | zero-dot-force | scaffolded |                                                    |
| vibe-check     | zero-dot-force | scaffolded | Its init also writes `.opencode/` files.           |
| reading-stone  | zero-dot-force | scaffolded |                                                    |

**Cutover (Phase 5)**

- **FR-027**: Cutover MUST NOT start until the gate holds:
  (1) temperature values are sent with model requests in v2;
  (2) todos are stable past the `experimental` namespace;
  (3) the plugin API is stable; (4) no open critical v2
  compatibility bugs affect UF; (5) the Phase 4 dogfood period
  completed with no blocking friction. Cutover then proceeds
  staggered per repository: committed config and agent
  frontmatter convert to v2-native shapes all-at-once per file
  (never mixed); v2-native settings are added
  (`experimental.todo: true` if still required, and the
  `external_directory` ask rule); scaffold and installer
  defaults flip; the release is tagged; `support/v1` is cut
  from the pre-cutover commit (critical and security fixes
  only, archived after 90 days). Rollback is reverting the
  config-conversion commits. The fleet moves lap2 first, then
  mini2's v1 user, the other machines, and the hub last; the
  container image's `:latest` flips to v2; `uf sandbox` makes
  v2 the default image; and the v1 code paths (the plugins'
  `server()`, the dispatcher's v1 branches) are removed only
  after the support window closes and no v1 consumers remain.

**Documentation**

- **FR-028**: Documentation MUST be maintained through the
  migration: `CHANGELOG.md` entries with each user-facing
  change; a documentation-gate issue filed for user-facing
  changes before merge; `AGENTS.md` technology-stack updates
  as the pins change; the container image README covering how
  to run the v2 image against a checkout; the review action's
  `docs/security-risks.md` Layer 2 table gaining the v2 rows
  when #1707 lands; and the website install and
  getting-started pages updated at cutover.

### Key Entities

- **Dual entry**: The plugin export form
  `{ ...Plugin.define({ id, setup }), server() }`; v2 reads
  `define` + `setup`, v1 >= 1.18.29 reads `server()`.
- **The v2 pin**: The single exact v2 version used by the
  plugin SDK, the CI v2 leg, and the container image (2.6.6 at
  spec time; latest v2 release 2.7.0; last v1 release 1.19.6).
- **Dual period**: The span from the first port to cutover,
  during which `main` works on both majors, committed config
  stays v1-shaped, and the fleet stays on v1.
- **Phases 0–5**: Spike and spec; plugin port; scaffold and
  installer; sibling-repo rollout; dogfood; cutover.
- **v2 verification surfaces**: The CI v2 leg, the v2 container
  image, the `ocv2@mini2` user (`mini2-v2`), and the
  `opencode-v2` wrapper (own XDG dirs, mandatory worktree,
  explicit serve port).
- **Cutover gate**: The five criteria in FR-027, recorded
  before cutover starts.
- **`support/v1`**: The branch cut from the pre-cutover commit
  at cutover, taking critical and security fixes for 90 days,
  then archived.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every merged migration pull request leaves v1
  working: the v1 plugin suite and the Go suite are green on
  every port pull request, with zero v1-regression merges
  during the dual period.
- **SC-002**: All four uf plugins load and pass their suites
  under both majors, and the 94% statements coverage floor
  holds on every migration pull request.
- **SC-003**: Both CI legs are green on `main` throughout the
  dual period, and a plugin regression on either major fails
  CI.
- **SC-004**: A full review council completes under the pinned
  v2 in CI with a finalized verdict and intact provenance,
  usage and model-mismatch reporting (#1858 green on `main`).
- **SC-005**: Org-internal downstream projects scaffolded or
  upgraded during the dual period work on whichever major they
  run; no #962-class failure (missing plugin tools) remains
  for org-internal repositories.
- **SC-006**: No fleet machine or v1 user receives v2 by
  accident: pins are enforced, any accident is detected by
  doctor and re-pinned within the release cycle, and no
  machine is half-migrated.
- **SC-007**: The dogfood period completes with no blocking
  friction, and all five cutover gate criteria are recorded as
  holding before cutover starts.
- **SC-008**: `support/v1` is cut from the pre-cutover commit
  at cutover, receives only critical and security fixes, and
  is archived within 90 days.

## Assumptions

- The v2 pin is 2.6.6 at spec time and is re-resolved at each
  work start; the latest v2 release is 2.7.0 (2026-12-29) and
  the last v1 release is 1.19.6. Dual entry requires v1
  >= 1.18.29, which the pinned 1.19.0 satisfies.
- Agent and command counts are derived from the filesystem at
  execution time rather than quoted from documentation; the
  spike's "16 agents, 32 commands" drifts as files are added.
- The full council run on v2 (#1858) runs weekly on `main`
  plus manual dispatch, and is not a per-pull-request required
  check; per-PR v2 coverage comes from the load check (#800),
  which makes no model calls.
- Council tools on v2 must be reachable by the dispatching
  model; whether v2 offers them directly or only through Code
  Mode mediation is recorded during the ports, and either
  mechanism is acceptable provided end-to-end council runs
  work (invoke-agent proved reachability in PR #1702).
- External (non-org) downstream consumers are outside the D4
  courtesy window; they are fixed incidentally by the
  dual-emission release (#962's reporter included) but receive
  no extended support.
- The committed config carries `"experimental":
  { "todo": true }` during the dual period: v2 needs it and v1
  tolerates it (silently dropped).
- The command-eval runtime pins (`.eval/lib/pins.sh`) stay on
  v1 through the dual period and are re-pinned at cutover;
  during the dual period the v2 council surface is #1858's
  scenario job.
- Waves 1b and 3 (fleet plugins, dispatcher) and the dogfood
  wave are executed and tracked in the fleet dispatcher's own
  tracker; this spec records their scope, requirements and
  dependencies only.
- The herdr opencode integration has no substitute, so it
  blocks dogfood until it supports v2 upstream.
- The `AGENTS.md` change for #1849 (council approval before
  merge) is a separate human-gated pull request; the working
  rules in FR-004 apply to this migration regardless.

## Dependencies

- **Umbrella and epics**: #797 (decisions, risk register,
  cutover gate), #1854 (wave 1a — this spec, the ports, the CI
  legs), #1855 (wave 2 rollout), the dogfood and cutover waves
  (#806, #807) and the fleet dispatcher's own tracker.
- **Phase 1**: #714 (technical reference), #1850 invoke-agent
  (landed as PR #1702), #1851 uf-finale, #1852 uf-workflow,
  #1853 review-dispatch, #800 CI v2 leg, #1858 full council on
  v2, #1849 council gating rule.
- **Phase 2**: #801 scaffold and installer, #1180 sandbox
  version matching, #1707 review action isolation,
  unbound-force/containerfile#14 (image pins; PR 37 pins
  2.6.6).
- **Fleet**: #1177 fleet plugins (including the herdr
  integration), #1178 dispatcher compatibility,
  jflowers/dotfiles#37 (fleet pins, podman on workers via
  #388, the `ocv2@mini2` user), jflowers/dotfiles#391
  (third-party plugin decisions).
- **Prior specs**: 017 (init opencode config), 028 (sandbox
  command — its port-4096 contract is revisited by #1180),
  037 (review council evals — the baseline the v2 council run
  is compared against), 038 (reviewers merged into the review
  matrix).
- **Downstream evidence**: #962 (the concrete downstream
  reproduction this migration closes for org-internal
  consumers).
- **Coverage governance**: #780 (the 94% floor is
  governance-controlled; only a spec-workflow governance
  change may move it).

## Out of Scope

- Native v2 config shapes before cutover; conversion happens
  all-at-once per file in Phase 5.
- Dropping the v1 `server()` entrypoints before the
  `support/v1` window closes and no v1 consumers remain.
- Migrating external (non-org) downstream consumers beyond the
  dual-emission fix; D4 scopes the courtesy window to
  org-internal consumers.
- Making the full council run on v2 (#1858) a per-pull-request
  required check.
- Re-selecting models or providers; v2's model reference shape
  changes are handled by the port, not revisited.
- Filing the wave-2 per-repository issues; #1855 files them
  once this spec settles the rollout rules.
