## Why

This change ports `uf-workflow` to one package that
runs on OpenCode v1 and v2 (issue #1852). It is the
third plugin port of wave 1a's Phase 1 after
invoke-agent's proof-of-pattern (PR #1702, issue
#1850) and uf-finale (issue #1851), and before
review-dispatch (issue #1853).

`main` keeps working on v1 today — committed config
stays v1-shaped per spec 039 D1 — but `uf setup`
installs the latest opencode unpinned and any
machine that runs it already receives v2. Without a
port, `uf-workflow`'s 42 tools are absent on v2:
workflows (`/uf.unleash`, `/uf.run-pipeline-plan`,
`/uf.address-feedback`, `/uf.finale`, and the
branch/scaffold helpers) cannot start there (the
#962 failure class, now generalized).

The current `uf-workflow` is 9,471 lines on `main`
(2026-12-29) — the largest plugin — and registers
42 tools covering checkpoint/progress state, git
operations, PR checkout, review-thread handling,
feedback triage, unleash orchestration, and the
delegate/branch-gate machinery that underpins the
entire workflow suite. #714's figure is out of
date. Unlike uf-finale (two `Bun.spawn` sites),
uf-workflow has no direct subprocess spawns beyond
the git/gh runners already abstracted through
injected `GitExec`/`GhRunner` interfaces; the v2
port therefore has no Bun probe requirement, but
must preserve those injection seams, the checkpoint
file compatibility, and the todos dependency.

This port follows the proved dual-entry pattern:
tool cores as shared functions, thin adapters
(`tool()` + zod on v1, `ctx.tool.transform` + JSON
Schema via `z.toJSONSchema()` on v2), result shape
`output` vs `content`, and `directory` captured at
setup. Checkpoint files written on either major
MUST remain readable by the other so a workflow
started on one can resume on the other.
`/uf.unleash` depends on todos, which v2 hides
behind `experimental.todo` — the plugin or
`uf doctor` MUST say so clearly when the tool is
missing.

Governance belongs to `specs/039-opencode-v2-
migration` (the strategic spec of record; its
tracking issue #799 is closed while the spec file
still carries Status: Draft). This change
implements its FR-007..FR-011, FR-012..FR-015,
and the v2 pin discipline, not its own competing
spec. Epic rules from #1854 apply: `main` stays
v1-shaped until cutover, pins follow AGENTS.md
Gatekeeping, each PR names the v2 version, and a
PR touching the council's plugins or
`.opencode/lib` is reviewed from a stable checkout.

## What Changes

- Port `.opencode/plugins/uf-workflow/index.ts` to
  the dual entry
  `{ ...Plugin.define({ id, setup }), server() }`.
  v1 (>= 1.18.29, satisfied by pinned 1.19.0)
  reads `server()`; v2 reads `define` + `setup`.
  Tool cores become shared callables; only thin
  adapters differ. All 42 tool ids,
  descriptions, and envelope shapes are preserved
  on both majors.
- Keep checkpoint files (` .uf/progress/` state,
  human-decision records, spec-review gate
  records) readable by both versions — the file
  format and path layout are unchanged, so a
  workflow started on v1 can resume on v2 and vice
  versa.
- Handle the todos dependency: when `todos` is
  absent on v2 (no `experimental.todo`), the
  plugin or `uf doctor` surfaces a clear message
  naming the missing tool and the config fix.
- Mirror the ported plugin byte-identical under
  `internal/scaffold/assets/opencode/` in the same
  PR so `uf init` emission stays in sync (the CI
  v2 leg already asserts it). The scaffold
  package mirror keeps the `@opencode/plugin`
  2.6.6 pin alongside `@opencode-ai/plugin`
  1.19.0.
- Cover the v2 path with tests matching the v1
  suite: existing v1 tests pass unchanged, v2-path
  tests exercise `setup()` with a fake `ctx`
  (fakes for git, gh, filesystem, progress state),
  and the plugin loads in a pinned v2 binary with
  its full 42-tool list present.
- Keep the 94% statements coverage floor
  (`.opencode/vitest.config.ts`) green — `make
  check` passes, and the v2 CI leg (#800,
  `plugin-tests-v2`) passes for this plugin,
  turning its pending entry to ported.

## Capabilities

### New Capabilities

- None. This is a port within existing
  capabilities.

### Modified Capabilities

- `uf-workflow`: 42 workflow tools now expose
  both the v1 `server()` and v2 `define`+`setup`
  entries from one package, with shared cores and
  thin adapters; checkpoint files remain
  cross-major readable; todos absence is surfaced.
- `scaffold`: Asset mirror of `uf-workflow`
  stays byte-aligned with the live plugin so
  re-scaffolded repos gain the port.

### Removed Capabilities

- None.

## Impact

- **Files**: `.opencode/plugins/uf-workflow/
  index.ts` (9471 lines), its scaffold mirror
  `internal/scaffold/assets/opencode/plugins/
  uf-workflow/index.ts`, `.opencode/lib/` shared
  helpers touched only when needed for the todos
  or checkpoint compat, `internal/doctor/` for
  the todos diagnostic if not already present.
- **Tests**: New `*-v2.test.ts` sibling drives a
  fake V2 Context through the v2 adapter; the
  existing v1 test surface is unchanged.
- **CI**: `plugin-tests-v2` leg turns
  `pending: uf-workflow` into a ported assertion;
  both legs stay green.
- **Risk**: 42-tool surface is the largest port;
  regression in any tool blocks the workflow
  suite. Mitigated by shared-core reuse (one
  schema, one core function per tool) and the
  existing injection seams (`GitExec`,
  `GhRunner`, `FileExists`).

## Constitution Alignment

Assessed against the Unbound Force org
constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

This port preserves the artifact contracts that
let heroes collaborate without runtime coupling:
checkpoint files under `.uf/progress/` remain
file-based with stable schemas, feedback-triage
artifacts keep their 1.2.0 envelope, and review-
dispatch handoff stays through persisted
artifacts. No new inter-hero runtime dependency is
introduced — the dual entry is a registration
choice, not a coupling change.

### II. Composability First

**Assessment**: PASS

The plugin stays independently installable on
either major: a v1-only checkout keeps working
per spec 039 US1, and a v2-only checkout gains
the 42 tools without pulling in extra services.
No mandatory dependency is added — v2 loads the
same committed config v1 shaped, normalizing
in memory per D1.

### III. Observable Quality

**Assessment**: PASS

Machine-parseable outputs are unchanged: tool
envelopes (`status`/`data`), progress state
files, and the unleash summary artifact keep their
schemas and provenance. The v2 adapter wraps the
same envelopes as `content` vs v1's `output`,
preserving downstream parseability. Checkpoints
written on either major carry identical
provenance metadata so quality reporting spans
both.

### IV. Testability

**Assessment**: PASS

Every tool core is a shared function exercised
by fakes (`GitExec`, `GhRunner`, `FileExists`,
progress-state I/O, injected `client`) on both
paths — v1 via `server()` with `input.client`,
v2 via fake `ctx` with `signal`/`sessionID`/
`messageID`/`location.directory`. No real
OpenCode binary or provider call is needed to run
the suite; real-binary smoke is a one-time manual
check per FR-010, while CI's `plugin-tests-v2`
load probe covers continuous verification.

### V. Security by Default

**Assessment**: PASS

The port adds no dependency: `@opencode/plugin`
2.6.6 is the already-proven SDK pin, re-verified
by content hash at work start (task 1.2) per
AGENTS.md Gatekeeping. All tool inputs stay
validated by the existing zod 4 schemas — v2
derives the same JSON Schema through
`z.toJSONSchema()`, so no unvalidated input path
is introduced. No subprocess surface is added
(0 `Bun.spawn` sites; git and gh run through the
injected `GitExec`/`GhRunner` seams), and file
writes keep the existing restrictive permission
defaults and path handling.

### VI. Deterministic Execution

**Assessment**: PASS

No mechanical procedure is re-reasoned from
prose: tool registration is code, checkpoint
state I/O and envelope rendering already live in
executable tool cores shared by both adapters,
and the v2 CI leg's load check derives its
expected tool list from source facts (the v1
registry parse) rather than a hand-maintained
list. The port adds no prescribed terminal
output templates and moves no prose into
commands.
