## Context

`main` is dual-compatible per spec 039 D1:
committed config stays v1-shaped, ports land
through short-lived branches rebased before each
start. PR #1702 proved the dual-entry form on
invoke-agent — `export default
{ ...Plugin.define({ id, setup }), server() }`
— where v1 (>= 1.18.29) reads `server()` and v2
reads `define` + `setup`. The spike (#798,
`docs/opencode-v2-spike.md` R7) showed that on
v2 2.7.0 plugins run inside Bun (`Bun.spawn` and
`Bun.YAML` still work) but #798 left verification
of that fact on the pinned 2.6.6 unverified.

`uf-finale` is 1,455 lines on `main` (2026-12-29)
and registers nine tools. Its two `Bun.spawn`
call sites live in `runGhCommandTolerant`
(and its clone in review-dispatch) for `gh pr
checks` polling. The v1 CI leg and the new v2 leg
(#800, `plugin-tests-v2`) already gate both
majors. Every PR naming the v2 pin and running
through `CI OK` is now enforced; Gatekeeping
(#780, AGENTS.md) governs the pin and coverage
floors.

This design implements the strategic spec
039 FR-007..FR-011 and FR-012..FR-015 for
uf-finale, following the proven shape in
`.opencode/plugins/invoke-agent/index.ts` and the
change `phase-1-ci-v2-leg-plugin-suite-and-load`.

This design implements the alignment assessed in
`proposal.md`: I. Autonomous Collaboration (artifact
contracts preserved on both majors), II.
Composability First (standalone on either major),
III. Observable Quality (machine-parseable
envelopes, coverage floor), IV. Testability
(isolated fakes on both paths), V. Security by
Default (exact pins, no shell), VI. Deterministic
Execution (tool-rendered output, tested libs).

## Goals / Non-Goals

### Goals

- Port `uf-finale` to dual entry from one package
  with shared cores and thin adapters, preserving
  all nine tool contracts on v1 and exposing
  identical semantics on v2.
- Verify or abstract the two `Bun.spawn` sites so
  the port works whether v2's plugin runtime
  provides Bun or not; the PR records how it was
  verified.
- Mirror the ported file byte-for-byte under
  `internal/scaffold/assets/opencode/` in the same
  PR so `uf init` stays coherent.
- Make the v2 path testable without a real binary
  (fake `ctx` with `signal`, `sessionID`,
  `messageID`, and captured `directory`) and
  provably loadable with the pinned v2 binary
  (full tool list present).
- Keep `make check` and the 94% statements floor
  green and make the v2 CI leg pass for this
  plugin.

### Non-Goals

- Porting `uf-workflow` or `review-dispatch` (next
  in FR-008 order); only shared lib extracted here
  when it helps this port.
- Changing committed config shapes, installer
  emission, or `council-review-action` v2
  isolation (#1707) — those belong to Phase 2.
- Cutting `support/v1` or removing `server()` —
  those belong to cutover (Phase 5).

## Decisions

### D1 — Dual entry form proven by invoke-agent

**Decision**: Export
`{ ...V2Plugin.define({ id: "uf-finale",
setup: setupV2 }), server() }` from the single
`index.ts`, mirroring
`invoke-agent/index.ts:392-403`. The module-level
`V2Plugin` import from `@opencode/plugin` coexists
with `@opencode-ai/plugin`'s `tool()` and
`PluginModule`. Tool cores stay named
`createUfFinale*Tool(exec, cwd, extra?)` and are
shared; v1's `server(input)` builds a `GitExec`
via `defaultGitExec` and injects `cwd` from
`input.worktree || input.directory`; v2's
`setupV2(ctx)` captures `directory` once at setup
(and `signal`/`sessionID`/`messageID` per tool
call) because ToolContext no longer carries
`directory` on v2.

**Rationale**: PR #1702 already proved the import
pair, the re-export contract, and the directory-
capture pattern. Reuse eliminates risk and keeps
local/CI parity.

**Alternatives**: Separate v1/v2 packages — more
drift, two mirrors to maintain; rejected per D1's
one-package requirement.

**Constitution link**: I. Autonomous Collaboration
(same artifact contracts on both majors), II.
Composability First (one file on either major).

### D2 — Thin adapters with a single source of truth

**Decision**: Each of the nine tools shares one
arg schema — zod 4 objects with `describe()` —
and one core function. The v1 adapter is
`tool({ description, args: ZodSchema,
execute })`; its `execute` returns
`{ output: JSON.stringify(envelope) }`. The v2
adapter is `ctx.tool.transform` with `input:
z.toJSONSchema(ZodSchema)` and `execute` returning
`{ content: JSON.stringify(envelope) }`. The
envelope is the existing `ToolResult` discriminated
union (`status: "ok"|"error"`). Where the v2 API
is `ctx.tool` vs `ctx.tools` or `transform`
vs `register`, the design will follow the pinned
2.6.6 types as they were verified for invoke-agent,
not #714's out-of-date figure.

**Rationale**: One zod schema prevents drift; JSON
Schema is derived, not authored twice. The
`output` → `content` swap and `abort` → `signal`
renaming are mechanical, not semantic.

**Constitution link**: VI. Deterministic Execution
(mechanical translation, tested conversion), III.
Observable Quality (envelope stays machine-
parseable).

### D3 — Bun.spawn verification shim

**Decision**: At implementation start, task 1.3 runs
the probe through the repo script
`scripts/opencode-v2-bun-probe.sh` (created by that
task): it installs the pinned `@opencode/cli` under
an isolated prefix with dedicated XDG dirs — the
same isolation posture as the `plugin-tests-v2` CI
leg — writes a temporary plugin that calls
`typeof Bun` and `Bun.spawn(["echo","ok"])` inside
`setup()`, runs the pinned binary against it, and
prints the version, stdout, and exit code. The
captured output is pasted into the PR body as the
FR-013 Bun re-check; the procedure is tool-bound per
DE-001/DE-005, never improvised as prose. If it succeeds on 2.6.6
as it did on 2.7.0 (R7), keep the direct calls and
document that fact (no change). If it fails, add a
small shared helper
`.opencode/lib/gh-spawn.ts` (or extend the
existing `gh-spawn` mock's production twin) that
tries `Bun.spawn` first and falls back to
`node:child_process.spawn` with the same
`(stdout, stderr, exitCode)` contract and
`AbortSignal.timeout(GH_CLI_TIMEOUT_MS)` bound.
A third consumer beyond the two finale sites MUST
trigger the shared extraction either way (R4).

**Rationale**: #798 left this unverified; the
design must not assume R7 still holds on the pin.
An isolated probe is cheap, auditable, and gates
the alternative. Sharing only after two real
consumers avoids premature generalization.

**Constitution link**: IV. Testability (both paths
under test with fake spawn), V. Security by
Default (array args, no shell, timeout bound).

### D4 — Scaffold mirror stays byte-identical

**Decision**: `internal/scaffold/assets/opencode/
plugins/uf-finale/index.ts` is overwritten in the
same commit as `.opencode/plugins/uf-finale/
index.ts`. Scaffold drift tests already cover
byte-identity for `opencode/package.json`; they
will cover this file after the port (the existing
`plugin-file` drift assertion is extended). The
package mirrors
`internal/scaffold/assets/opencode/package.json`
gain the same `@opencode/plugin` 2.6.6 pin.

**Rationale**: Downstream repos gain the port at
re-scaffold without a second manual copy; CI
catches any missed mirror.

**Constitution link**: I. Autonomous Collaboration
(scaffold publishes the same artifact), III.
Observable Quality (drift test is the machine-
parseable proof).

### D5 — Exact v2 pin with provenance

**Decision**: Add `@opencode/plugin: 2.6.6`
(exact) alongside `@opencode-ai/plugin: 1.19.0`
and `zod: 4.6.6` in both
`.opencode/package.json` and its scaffold mirror,
with `effect: 4.1.0` as required by the SDK.
Capture `npm view @opencode/plugin@2.6.6 dist
.integrity` and `dist.shasum`, the git HEAD of
the published tarball's provenance file, and the
re-resolved decision if 2.6.6 has since moved
behind a newer verified pin per FR-012. Name the
version in the PR body and in a workflow comment,
record rollback as revert, and keep all quality
gates (94% statements, 85% branches, 55 contract
coverage, CRAP/CrapGate against base) unchanged.

**Rationale**: FR-012/FR-014 and Gatekeeping
require one version everywhere, named, with
recorded integrity and a revert path. Only adding
a pin and not weakening any gate keeps the change
governance-grade.

**Constitution link**: V. Security by Default
(exact pin, supply-chain provenance), VI.
Deterministic Execution (re-checked list).

### D6 — Test strategy: fakes on both paths, real load

**Decision**: Keep the existing v1 tests
unchanged (they already drive each tool through a
fake `GitExec` and assert JSON envelopes). Add
matching v2-path tests under the same
`uf-finale.test.ts` (or a sibling
`uf-finale-v2.test.ts` if file size warrants it)
that build a fake `V2Plugin.Context` with
`location.directory`, `signal`, and per-tool
`sessionID`/`messageID`, call the shared cores via
the `ctx.tool.transform` adapters, and assert the
same envelope shapes with `content` vs `output`.
`gh` subprocesses are faked via the existing
`gh-spawn-mock` helper; filesystem is faked via
`vi.mock("node:fs")` as today. A real-binary smoke
is one v1 and one v2 invocation — CI's
`plugin-tests-v2` (no-model) asserts the nine-tool
load; the full council-on-v2 smoke (#1858) stays
out of this change until all four plugins are
ported (FR-010/FR-016).

**Rationale**: FR-010 requires no real runtime for
the suite; the CI leg needs a real binary only for
the load check, which is deterministic.

**Constitution link**: IV. Testability (isolated,
observable side effects), VI. Deterministic
Execution (suite, not prose, proves the port).

### D7 — Council review from a stable checkout

**Decision**: The PR description states that the
branch was rebased onto `main` before work started
(039 D1/FR-004, #1854 epic rules) and that the
council review ran from a stable checkout when the
change touches `uf-finale` or `.opencode/lib`.
Council approval does not replace the v2 checks;
both must be green at merge.

**Rationale**: The council's own plugins change
most days; reviewing from `main` or the latest
release prevents self-review of the code under
test.

**Constitution link**: I. Autonomous Collaboration
(stable-checkout artifact joins the PR artifact).

## Risks / Trade-offs

- **Bun absent on pinned 2.6.6** — mitigated by
  D3's probe and fallback helper; fallback is
  tested via the same fakes.
- **V2 type drift (`transform` vs `register`,
  `tool` vs `tools`)** — mitigated by pinning
  D5's types to 2.6.6 and by the v2 load check
  asserting tool names rather than hardcoding API
  shapes.
- **Directory capture misses** — `uf-finale*'s
  helpers read `cwd` today; v2's removal of
  `directory` from ToolContext is mitigated by D1's
  setup-capture and by a test that fails if a tool
  reads `input.directory` directly.
- **Coverage dip from new branches** — mitigated
  by writing v2 tests alongside every new branch
  and by the 94% floor's governance gate; no floor
  is lowered here.
- **Version aging** — 2.6.6 may be stale by
  implementation start; mitigated by re-resolving
  at work start per FR-012 and recording the
  provenance.
- **Gatekeeping scrutiny** — the PR must show that
  only checks were added (new tests, new pin) and
  no threshold or SHA was weakened.
