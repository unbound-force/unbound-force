<!--
  [P] marks tasks eligible for parallel execution.
  Add [P] when a task: (a) touches different files from
  other [P] tasks in the group, (b) has no dependency
  on prior tasks in the group, (c) can safely execute
  without ordering constraints.
  Do NOT add [P] when tasks modify the same file —
  parallel workers will cause merge conflicts.
  Tasks without [P] run sequentially first, then [P]
  tasks run in parallel.
-->

## 1. Foundations and Pin Verification

- [x] 1.1 Rebase the story branch onto `main` at work
  start per spec 039 D1 / epic #1854 before any
  edits, and record in the PR description that the
  branch was rebased (required for council review
  from a stable checkout). No file change yet.
  Ref: 039 FR-004.

- [x] 1.2 Re-resolve the v2 pin at work start: confirm
  `2.6.6` is still the latest verified pin or adopt
  its successor per 039 FR-012, capture `npm view
  @opencode/plugin@<ver> dist.integrity` /
  `dist.shasum` and upstream commit, name the version
  in the PR body and describe rollback as revert.
  Files: `.opencode/package.json`,
  `internal/scaffold/assets/opencode/package.json`.
  Ref: UF-FR-012 / 039 FR-012 / 039 FR-014.

## 2. Port uf-workflow to Dual Entry

- [x] 2.1 Port `.opencode/plugins/uf-workflow/index.ts`
  to `{ ...Plugin.define({ id:"uf-workflow",
  setup }), server() }` with shared cores: extract
  one zod 4 schema per tool, one core function per
  tool, v1 adapter `tool({args: schema, execute})
  -> {output}` and v2 adapter `ctx.tool.transform
  {input: z.toJSONSchema(schema)} -> {content}`,
  capture `directory` at setup for v2 (signal/
  sessionID/messageID per call), preserve 42 tool
  ids, descriptions, and envelope shapes.
  File: `.opencode/plugins/uf-workflow/index.ts`.
  Ref: UF-FR-007 / UF-FR-008 / D1 / D2. Depends on
  1.1.

- [x] 2.2 Ensure checkpoint/progress file
  compatibility: verify that checkpoint writes
  through the shared core produce identical JSON
  on both adapters (no format fork), covering
  `state.json`, `human-decisions.json`, dispatch
  artifacts, and spec-review gate records. Add the
  cross-major round-trip test that writes on one
  adapter and reads on the other. No file change
  beyond 2.1 unless a helper needs adjustment.
  File: `.opencode/plugins/uf-workflow/index.ts`
  (and `.opencode/lib/progress-state.ts` if
  needed). Ref: UF-FR-009 / D3. Depends on 2.1.

- [x] 2.3 Surface the todos dependency for v2:
  when the host's todo tool is absent (no
  `experimental.todo`), render the prescribed
  diagnostic naming the missing tool and the
  config fix; otherwise no diagnostic. Keep all
  42 tools loadable regardless. If `uf doctor`
  already covers this, reuse its canonical
  message rather than duplicating. File:
  `.opencode/plugins/uf-workflow/index.ts`
  (and `internal/doctor/checks.go` if extended).
  Ref: UF-FR-010 / D4. Depends on 2.1.

- [x] 2.4 Mirror the ported plugin and package
  pins: overwrite
  `internal/scaffold/assets/opencode/plugins/uf-
  workflow/index.ts` byte-identical to the live
  file and ensure the same `@opencode/plugin@2.6.6`
  pin in
  `internal/scaffold/assets/opencode/package.json`
  in the same commit. Delegation contract
  (DE-008): deterministic — the delegation carries
  `task_classification: "deterministic"` and a
  recorded absence reason (no repo skill or script
  performs the mirror copy; searched `scripts/`
  and Makefile targets). Files:
  `internal/scaffold/assets/opencode/**`. Ref:
  UF-FR-011 / D5. Depends on 2.1, 1.2.

## 3. Tests and Quality Gates

- [x] 3.1 Keep v1 tests green and add v2-path tests
  verifying the port's seams per DE-007 —
  registration surface (42 tools registered on
  both majors with input-schema parity: v1 zod
  args vs v2 `z.toJSONSchema` input), documented
  output shape (envelope golden assertions:
  `status`/`data` with the `output` vs `content`
  wrapper), checkpoint round-trips (JSON state
  written on one major reads equivalent on the
  other), and todos diagnostic (missing vs
  present branches): leave existing v1 suite
  unchanged (fake `GitExec`/`GhRunner`/`FileExists`,
  JSON envelope assertions), add v2 tests driving
  each tool group via a fake `V2 Context`
  (`location.directory`, `signal`, `sessionID`,
  `messageID`) through the v2 adapter, asserting
  `content` envelopes match v1 semantics; fake
  `gh`/`git` via injected runners and fs via
  `vi.mock("node:fs")` or `t.TempDir()`; suite
  runs with no real binary. File:
  `.opencode/test/uf-workflow-v2.test.ts`
  (and per-tool-group helpers as needed). Ref:
  UF-FR-012 / D6 / DE-007. Depends on 2.1.

- [x] 3.2 Prove load on the pinned v2 binary and
  coverage floor: locally run `make plugin-test` on
  v1, run the same suite in the isolated v2 env,
  and exercise the CI load-check expectation that
  the plugin loads with 42 tools and no model
  calls; confirm 94% statements / 85% branches /
  55 contract floors hold and `make check` +
  `make crap-gate` pass. No file change (local
  run). Ref: UF-FR-012 / D6. Depends on 3.1.

## 4. Verification and Documentation

- [x] 4.1 Assess documentation impact per AGENTS.md
  Behavioral Rules: update `CHANGELOG.md` if
  user-facing (port is infra-only, so likely no
  entry or a `ci:` note), assess whether
  `AGENTS.md` or `docs/` need changes, and record
  that a docs-issue filing is assessed (exempt if
  CI/infra-only) in the PR. Files (if needed):
  `CHANGELOG.md`, `AGENTS.md`. Depends on 2.x,
  3.x.

- [x] 4.2 Verify constitution alignment from
  proposal still holds after implementation: I.
  Autonomous Collaboration (same artifact contracts
  on both majors, checkpoint compat), II.
  Composability First (one package, standalone on
  either major), III. Observable Quality
  (machine-parseable envelopes, coverage floor, v2
  load list), IV. Testability (isolated fakes, no
  real binary). Record PASS justifications in the
  PR and ensure no gate is weakened. No file
  change. Depends on 3.2.
