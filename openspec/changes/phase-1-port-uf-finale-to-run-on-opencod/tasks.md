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
  Ref: UF-FR-006 / 039 FR-012 / 039 FR-014.

- [x] 1.3 Create and run the Bun probe script
  `scripts/opencode-v2-bun-probe.sh`: it installs
  `@opencode/cli@<pinned ver>` under an isolated
  prefix with dedicated XDG dirs (same isolation as
  `plugin-tests-v2`), writes a temporary plugin
  calling `typeof Bun` and
  `Bun.spawn(["echo","ok"])` inside `setup()`, runs
  the pinned binary, and prints version, stdout, and
  exit code; paste the captured output into the PR as
  the FR-013 Bun re-check. Deterministic work bound
  to the script per DE-001/DE-005 — the agent never
  improvises the probe steps; the scratch plugin stays
  inside the script's isolated prefix. File:
  `scripts/opencode-v2-bun-probe.sh`.
  Ref: UF-FR-003 / D3.

## 2. Port uf-finale to Dual Entry

- [x] 2.1 Port `.opencode/plugins/uf-finale/index.ts`
  to `{ ...Plugin.define({ id:"uf-finale",
  setup }), server() }` with shared cores: extract
  one zod 4 schema per tool, one core function per
  tool, v1 adapter `tool({args: schema, execute})
  -> {output}` and v2 adapter `ctx.tool.transform
  {input: z.toJSONSchema(schema)} -> {content}`,
  capture `directory` at setup for v2 (signal/
  sessionID/messageID per call), preserve nine
  tool ids, descriptions, and envelope shapes.
  File: `.opencode/plugins/uf-finale/index.ts`.
  Ref: UF-FR-001 / UF-FR-002 / D1 / D2. Depends on
  1.1.

- [x] 2.2 Verify or shim the two `Bun.spawn` call
  sites in the same file: if probe 1.3 succeeded
  keep direct calls with a comment citing the probe;
  if it failed route both sites through a shared
  helper (e.g. `.opencode/lib/gh-spawn.ts`) that
  tries `Bun.spawn` then `node:child_process.spawn`
  with `AbortSignal.timeout(GH_CLI_TIMEOUT_MS)`.
  Keep argument-array form, no shell. File:
  `.opencode/plugins/uf-finale/index.ts` (and
  `.opencode/lib/gh-spawn.ts` if created).
  Ref: UF-FR-003 / D3. Depends on 1.3, 2.1.

- [x] 2.3 [P] Add `@opencode/plugin@2.6.6` exact pin
  (and `zod@4.6.6` if not already) to
  `.opencode/package.json` alongside
  `@opencode-ai/plugin@1.19.0` with `effect@4.1.0`,
  keeping exact pins and documenting provenance.
  Delegation contract (DE-008): deterministic —
  the spawn carries `task_classification:
  "deterministic"` and a recorded absence reason
  (no repo skill or script performs a package.json
  pin edit; searched `scripts/` and Makefile
  targets).
  File: `.opencode/package.json`. Ref: 039 FR-014 /
  D5. Depends on 1.2.

- [x] 2.4 Mirror the ported plugin and package
  pins: overwrite
  `internal/scaffold/assets/opencode/plugins/uf-
  finale/index.ts` byte-identical to the live file
  and add the same `@opencode/plugin@2.6.6` pin to
  `internal/scaffold/assets/opencode/package.json`
  in the same commit. Delegation contract
  (DE-008): deterministic — the delegation carries
  `task_classification: "deterministic"` and a
  recorded absence reason (no repo skill or script
  performs the mirror copy; searched `scripts/`
  and Makefile targets). Files:
  `internal/scaffold/assets/opencode/**`. Ref:
  UF-FR-004 / D4. Depends on 2.1, 2.3.

## 3. Tests and Quality Gates

- [x] 3.1 Keep v1 tests green and add v2-path tests
  verifying the port's three seams per DE-007 —
  registration surface (nine tools registered on
  both majors with input-schema parity: v1 zod
  args vs v2 `z.toJSONSchema` input), documented
  output shape (envelope golden assertions:
  `status`/`data` with the `output` vs `content`
  wrapper), and round-trips (each tool's JSON
  envelope parses to the same semantics on both
  majors): leave existing v1 suite unchanged (fake
  `GitExec`, JSON envelope assertions), add v2
  tests driving each tool via a fake
  `V2 Context` (`location.directory`, `signal`,
  `sessionID`, `messageID`) through the v2 adapter,
  asserting `content` envelopes match v1 semantics;
  fake `gh` via `gh-spawn-mock` and fs via
  `vi.mock("node:fs")`; suite runs with no real
  binary. Files:
  `.opencode/test/uf-finale.test.ts` (or sibling
  `uf-finale-v2.test.ts`). Ref: UF-FR-005 / D6 /
  DE-007. Depends on 2.1, 2.2.

- [x] 3.2 Prove load on the pinned v2 binary and
  coverage floor: locally run `make plugin-test` on
  v1, run the same suite in the isolated v2 env,
  and exercise the CI load-check expectation that
  the plugin loads with nine tools and no model
  calls; confirm 94% statements / 85% branches /
  55 contract floors hold and `make check` +
  `make crap-gate` pass. No file change (local
  run). Ref: UF-FR-005 / UF-FR-006 / D6.
  Depends on 3.1.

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
  on both majors), II. Composability First (one
  package, standalone on either major), III.
  Observable Quality (machine-parseable envelopes,
  coverage floor, v2 load list), IV. Testability
  (isolated fakes, no real binary), V. Security by
  Default (exact pins, array args, isolation), VI.
  Deterministic Execution (tested libs, not prose).
  Record PASS justifications in the PR and ensure
  no gate is weakened. No file change. Depends on
  3.2.
