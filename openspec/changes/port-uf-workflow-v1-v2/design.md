## Context

`main` is dual-compatible per spec 039 D1:
committed config stays v1-shaped, ports land
through short-lived branches rebased before each
start. PR #1702 proved the dual-entry form on
invoke-agent — `export default
{ ...Plugin.define({ id, setup }), server() }`
— where v1 (>= 1.18.29) reads `server()` and v2
reads `define` + `setup`. uf-finale (issue
#1851) extended the pattern to nine tools with
shared cores and `z.toJSONSchema()` mapping.

`uf-workflow` is 9,471 lines on `main`
(2026-12-29) — 42 tools, the largest plugin —
covering checkpoint/progress state, git
operations (fetch/push/merge/rebase/commit),
PR checkout, review-thread resolution,
feedback-triage artifact writing, and the
unleash pipeline (branch gate, route decision,
resolve issue, detect resume, format exit/demo,
write summary). Its inputs are already zod 4
schemas; its execution is already through
injected `GitExec`/`GhRunner`/`FileExists`
seams rather than direct `Bun.spawn` calls
(0 `Bun.spawn` sites — no probe needed, unlike
uf-finale's two). The committed config stays
v1-shaped (no `experimental.todo` on `main`
yet) while v2 hides `todos` behind that flag.

This design implements the strategic spec 039
FR-007..FR-011 and FR-012..FR-015 for
uf-workflow, following the proved shape in
`.opencode/plugins/invoke-agent/index.ts` and
`.opencode/plugins/uf-finale/index.ts` and the
CI v2 leg change
`phase-1-ci-v2-leg-plugin-suite-and-load`.

This design implements the alignment assessed in
`proposal.md`: I. Autonomous Collaboration
(artifact contracts preserved on both majors),
II. Composability First (standalone on either
major), III. Observable Quality
(machine-parseable envelopes, coverage floor),
IV. Testability (isolated fakes on both paths).

## Goals / Non-Goals

### Goals

- Port `uf-workflow` to dual entry from one
  package with shared cores and thin adapters,
  preserving all 42 tool contracts on v1 and
  exposing identical semantics on v2.
- Keep checkpoint/progress files readable by
  both majors so a workflow started on one can
  resume on the other — no format fork.
- Surface the todos dependency clearly when
  v2 lacks it: the plugin or `uf doctor`
  names the missing tool and the config fix
  (`experimental.todo: true`).
- Mirror the ported file byte-for-byte under
  `internal/scaffold/assets/opencode/` in the
  same PR so `uf init` stays coherent.
- Make the v2 path testable without a real
  binary (fake `ctx` with `signal`,
  `sessionID`, `messageID`, `location.
  directory`) and provably loadable with the
  pinned v2 binary (full 42-tool list present).
- Keep `make check` and the 94% statements
  floor green and make the v2 CI leg pass for
  this plugin.

### Non-Goals

- Porting `review-dispatch` (next in FR-008
  order); only shared lib extracted here when it
  helps this port.
- Changing committed config shapes, installer
  emission, or `council-review-action` v2
  isolation (#1707) — those belong to Phase 2.
- Cutting `support/v1` or removing `server()` —
  those belong to cutover (Phase 5).
- Adding `Bun.spawn` shimming — this plugin has
  no direct `Bun.spawn` call sites; git/gh
  execution is already via injected interfaces.

## Decisions

### D1 — Dual entry form proved by invoke-agent

**Decision**: Export
`{ ...V2Plugin.define({ id: "uf-workflow",
setup: setupV2 }), server() }` from the single
`index.ts`, mirroring `invoke-agent/index.ts:392-
403` and `uf-finale:1672`. The module-level
`V2Plugin` import from `@opencode/plugin` coexists
with `@opencode-ai/plugin`'s `tool()` and
`PluginModule`. Tool cores stay named
`createXxxTool(exec, cwd, extra?)` and are shared;
v1's `server(input)` builds deps with `cwd` from
`input.worktree || input.directory` and
`input.client`; v2's `setupV2(ctx)` captures
`directory` once at setup (and `signal`/
`sessionID`/`messageID` per tool call) because
`ToolContext` no longer carries `directory` on v2.

**Rationale**: PR #1702 already proved the import
pair, the re-export contract, and the directory-
capture pattern. uf-finale proved it scales to
nine tools; this port scales it to 42 without a
new registration idiom.

**Alternatives considered**: (a) Conditional
`if (v2) else` inside one export — rejected: v2's
schema validator runs before plugin code can
branch. (b) Two separate packages per version —
rejected: D1 requires one committed `main` with no
long-lived branch.

### D2 — Shared cores, thin adapters, zod as

source

**Decision**: Each tool keeps exactly one zod 4
schema (with `describe()`) and one core function
producing the `ToolResult` envelope
(`{ status: "ok"|"error", data|error }`). The v1
adapter is `tool({ description, args: schema,
execute: (args) => ({ output: JSON.stringify(
envelope) }) })`. The v2 adapter is
`ctx.tool.transform` (or `ctx.tools` per pinned
v2 types) with
`{ name, description, input: z.toJSONSchema(schema),
execute: (raw) => ({ content: JSON.stringify(
envelope) }) }`. Zod stays the single source;
`z.toJSONSchema()` derives the v2 input shape —
no hand-authored JSON Schema.

Per-tool extraction follows the invoke-agent
pattern: a private `runXxxCore(args, deps)`
returns the envelope; the v1 `createXxxTool`
wrapper and the v2 `editor.add` closure both call
it, differing only in arg source (`zod` parse vs
already-validated JSON Schema input) and result
wrapper key (`output` vs `content`).

**Rationale**: The existing 34 zod schemas in
uf-workflow already satisfy this shape; only the
registration wrapper is new. Shared cores ensure
one behavioral truth — v1 and v2 cannot drift —
and `z.toJSONSchema()` (zod 4.6.6) keeps the
argument contract single-sourced.

**Alternatives considered**: (a) Duplicate
implementations per major — rejected: 42 tools ×
2 copies guarantees drift. (b) Hand-write JSON
Schema — rejected: duplicates the schema, loses
the existing optional-field handling, and adds
maintenance for 34 schemas.

### D3 — Checkpoint files stay cross-major

readable

**Decision**: Checkpoint/progress files
(`.uf/progress/<key>/state.json`,
`.uf/progress/<key>/human-decisions.json`,
dispatch artifacts, spec-review gate records)
are JSON files whose format and on-disk paths are
unchanged. The port touches only the plugin
registration layer, not the persistence helpers in
`.opencode/lib/progress-state.ts` and sibling
modules — those already operate on relative paths
resolved against the captured `directory`.

Compatibility is verified by a cross-major round-
trip test: a checkpoint written through the v1
adapter is read through the v2 adapter (and vice
versa) and the parsed state compares byte-
equivalent. The `phase_checkpoint_line` provenance
(`remaining_ms` derived from the delegation budget)
and the gate-override detection are unchanged
because they live in the shared core functions,
not the adapters.

**Rationale**: Workflows frequently span multiple
`uf.unleash` invocations that may run on different
majors if a contributor re-pins mid-workflow. A
format fork would require migration tooling and a
versioned envelope — unnecessary when the current
JSON schema already works on both.

**Alternatives considered**: (a) Versioned
checkpoints with a migration layer — rejected:
the JSON shape has no v1/v2 incompatibility to
migrate; adding a version tag would be pure
ceremony. (b) Separate checkpoint roots per major
— rejected: would split one logical workflow
across two invisible state trees.

### D4 — Todos diagnostic without Bun probe

**Decision**: `/uf.unleash` orchestrates
`todowrite` tracking through the `uf_delegate_
command` and `uf_unleash_detect_resume` tools.
On v2, `todos` is behind `experimental.todo`
(R6). When `setupV2` discovers the tool list
from the host does not include `todowrite`
(or `todo` per v2 naming), the plugin surfaces a
prescribed message: the missing-tool name, the
requirement that the workspace config carry
`experimental: { todo: true }` (or the v2-native
equivalent at cutover), and the pointer to `uf
doctor`.

If the host's v2 tool list already exposes the
diagnostic (e.g., `uf doctor` gains a check),
this plugin's branch becomes a no-op advisory
rather than duplicating the check — one canonical
source, one message text, asserted by a shared
test helper.

uf-workflow itself has no `Bun.spawn` sites
(grep confirms 0), so no `Bun.spawn` probe script
is created — unlike uf-finale's 1.3 which verified
its two `Bun.spawn` sites. If a future edit to
this file introduces a direct `Bun.spawn` call, a
probe task MUST be added then.

**Rationale**: The todos dependency is the only
v2 behavioral gap for this plugin (issue scope
statement). A silent failure would leave users
with a completed-looking but non-tracked workflow.
The diagnostic is a deterministic string the
tools render when the host capability is absent;
it is tested by faking an empty todo set, not by
spawning a real v2 binary.

**Alternatives considered**: (a) Fail at setup
with a thrown error — rejected: throwing in
`setup` would prevent the plugin from loading at
all on v2, hiding even non-todo tools. (b)
Silently skip todo-dependent steps — rejected:
the workflow would appear to succeed while
in-progress tracking is lost.

### D5 — Scaffold mirror and CI assertion

**Decision**: In the same commit that touches
`.opencode/plugins/uf-workflow/index.ts`, overwrite
`internal/scaffold/assets/opencode/plugins/
uf-workflow/index.ts` byte-identical and keep
`internal/scaffold/assets/opencode/package.json`
with the same `@opencode/plugin` 2.6.6 exact pin
as `.opencode/package.json`. Drift tests
(`internal/scaffold/*_test.go`) pin the pair and
fail on divergence.

The v2 CI leg (`plugin-tests-v2`) currently
reports this plugin as pending (print: `pending:
uf-workflow — expected`). After this port, the
same leg's `plugin-load-check` classifies it as
PORTED and asserts every declared 42-tool name
appears in the v2 registration list; a missing
tool fails the job. The CI file itself is not
edited in this PR — the check derives its
expected list from the v1 tool registry comment-
stripped parse, and the v2 registration names from
`editor.add({ name })` literals (or the data-driven
fallback when registrations are not literal).

**Rationale**: One commit keeps the two copies in
the same history state so a rebase conflict cannot
land only one half. The CI assertion is data-
driven (source facts from the file, not a hard-
coded plugin name list), so turning `pending` to
ported needs no CI workflow edit — matching the
epic's "one at a time" rebase-and-start posture.

## Risks / Trade-offs

- **42-tool surface** — the largest port yet;
  every tool is a behavioral contract. Mitigated
  by shared cores (one schema + one core function
  per tool) and the existing injection seams; a
  single-tool regression is isolated to its core
  and caught by its sibling v2 test.
- **Checkpoint compatibility is silent** — a
  subtle serialization change could break resume
  across majors without a loud failure. Mitigated
  by the cross-major round-trip test and by the
  gate-override / human-decision shape tests that
  already assert JSON determinism.
- **Todos diagnostic timing** — the todo tool's
  v2 shape may rename again before cutover. The
  diagnostic renders the missing-tool name it
  observed, not a hard-coded string, so a rename
  keeps the message accurate.
- **No Bun probe** — if a later edit introduces a
  direct `Bun.spawn` call, the absence of a probe
  would hide a v2 runtime gap. Guarded by the
  review convention: any `Bun.` addition in a port
  PR MUST add the probe, and `make check`'s
  linter can surface unexpected globals.
