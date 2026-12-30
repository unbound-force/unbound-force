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

- [ ] 1.1 Rebase the story branch onto `main` at work
  start per spec 039 D1 / epic #1854 before any
  edits, and record in the PR description that the
  branch was rebased (required for council review
  from a stable checkout). No file change yet.
  Ref: 039 FR-004 / D1.

- [ ] 1.2 Re-resolve the v2 pin at work start:
  confirm `2.6.6` is still the latest verified pin
  or adopt its successor per 039 FR-012, capture
  `npm view @opencode/plugin@<ver>
  dist.integrity` / `dist.shasum` and upstream
  commit, name the version in every PR body and
  describe rollback as revert. Files:
  `.opencode/package.json`,
  `internal/scaffold/assets/opencode/package.json`.
  Ref: UF-FR-020 / 039 FR-012 / 039 FR-014.

- [ ] 1.3 Run the Bun/gh-CLI probe against the
  pinned v2 pin from 1.2: install
  `@opencode/cli@<ver>` under an isolated prefix
  with dedicated XDG dirs (same isolation as
  `plugin-tests-v2`), write a temporary plugin that
  calls `typeof Bun`, `Bun.spawn(["echo","ok"])`,
  and `Bun.YAML.parse("x: 1")` inside `setup()`, run
  the pinned binary, and capture version, stdout,
  and exit code for each — paste the captured output
  into every PR in this change as the FR-013 Bun re-
  check, consistent with uf-finale's probe pattern
  per D5. Deterministic work bound to the script per
  DE-001/DE-005 — the agent never improvises the
  probe steps. This is the Bun/gh/YAML portion of
  the FR-013 re-check; the temperature portion is
  covered by task 2.5. File:
  `scripts/opencode-v2-bun-probe.sh` (or per-PR
  isolated fixture if new). Ref: UF-FR-018 / D5 /
  039 FR-011 FR-013 FR-015.

## 2. Port review-dispatch to Dual Entry (FR-009 a-d)

- [ ] 2.1 Extract the runtime-agnostic surface that
  review-dispatch still needs beyond what prior ports
  already genericized in `.opencode/lib/` (FR-009
  step (a)): review-dispatch-specific tool cores,
  gh-CLI call seams, model-matrix temperature
  integration, and any shared probe/gh-spawn helpers
  — only what keeps a single core per tool with
  runtime-agnostic contracts, leaving the already-
  landed `agent-executor-v2`, `executor-watchdog.ts`,
  `run-timeout`, delegation-budget, review-diff
  manifest/probe, and `review-dispatch-artifact.ts`
  untouched. No v1 behavioral change. File:
  `.opencode/lib/<new-or-extended>` if needed.
  Ref: UF-FR-015 / D3. Depends on 1.1.

- [ ] 2.2 Wire review-dispatch's v2 executor path
  (FR-009 step (b)): make its `agent-executor`
  fan-out (`dispatch_agent_run` ->
  `agent-executor` -> `wait` -> `context` ->
  consolidate/lesson-proposal) use the already-
  present `agent-executor-v2` + shared
  `executor-watchdog.ts` (budget, wall-clock, idle,
  compaction-storm guards per spike R7), including
  non-blocking `session.prompt`, `wait`+`context`
  reads, `finish: "error"` / `error.type: "aborted"`
  handling, usage/cost from the assistant message, and
  synthetic parent-message filtering. File:
  `.opencode/plugins/review-dispatch/index.ts`
  (and `.opencode/lib/agent-executor-v2.ts` only if
  review-dispatch's multi-agent consolidate differs
  from invoke-agent's path). Ref: UF-FR-016 / D3.
  Depends on 1.1, 2.1.

- [ ] 2.3 Port `.opencode/plugins/review-dispatch/
  index.ts` to
  `{ ...Plugin.define({ id:"review-dispatch",
  setup }), server() }` (FR-009 step (c)): extract
  one zod 4 schema per tool, one core function per
  tool, v1 adapter `tool({args: schema, execute})
  -> {output}` and v2 adapter
  `ctx.tool.transform {input: z.toJSONSchema(schema)}
  -> {content}`, capture `directory` at setup for v2
  (signal/sessionID/messageID per call), preserve 20
  tool ids, descriptions, and envelope shapes. File:
  `.opencode/plugins/review-dispatch/index.ts`.
  Ref: UF-FR-013 UF-FR-014 / D1 D2. Depends on 1.1.

- [ ] 2.4 Migrate the per-tool-group surface on top
  of 2.3 (FR-009 step (d)): wire all 20 tools'
  shared cores through both adapters and verify the
  gh-CLI subprocess surface stays on
  `Bun.spawn(["gh", ...args])` argument arrays — no
  shell, no `BunShell` — confirmed on the pinned v2
  by the probe run from 1.3 (R7 / 039 FR-011). Route
  calls through the injected `gh` seams where needed
  so fakes can intercept them on both paths; wire the
  shared `Bun.YAML` parser for reviewer-manifest
  parsing on v2. Group by data-flow (e.g. plan/
  fetch/prompts vs dispatch/consolidate vs feedback-
  triage/quality-gates/threads) rather than one tool
  per PR — this change's deltas MAY split (d) across
  several PRs, each leaving v1 working. File:
  `.opencode/plugins/review-dispatch/index.ts`
  (and `.opencode/lib/reviewer-manifest.ts` only if
  the YAML parser needs new wiring). Ref: UF-FR-014
  UF-FR-018 / D5. Depends on 2.3, 1.3.

- [ ] 2.5 Carry model-matrix temperature on v2 (FR-
  009 step (d), completing the model-matrix branch
  of the executor wiring): choose one of the issue-
  named transports — the `context` session hook or a
  model variant — thread `temperature` from the
  agent definition through the v2 dispatch path, and
  assert that the dispatched provider request carries
  it. Record which mechanism v2 actually uses
  (alongside the tool reachability proof per D6 /
  039 FR-011) in the PR description; leave the agent
  frontmatter `temperature` values unchanged on both
  majors. File:
  `.opencode/plugins/review-dispatch/index.ts`
  (and `.opencode/lib/model-matrix.ts` only if a
  host helper is needed for the chosen transport).
  Ref: UF-FR-019 / D6. Depends on 2.2, 2.3.

- [ ] 2.6 Add the OpenCode version to the dispatch
  artifact as one additive payload field,
  `opencode_version` — a string carrying the running
  version (e.g. "1.19.0" / "2.6.6"; leading integer
  is the major; minor-bump 1.1.0 -> 1.2.0) — and
  keep existing consumers readable: add
  `schemas/review-dispatch/v1.2.0.schema.json` beside
  the untouched `v1.1.0.schema.json`, add
  `schemas/review-dispatch/samples/v1.2.0/` (new
  field optional on read, present on write; old
  readers ignore it; old artifacts validate without
  it), add the schema README's version-table row,
  write the version on both majors from the shared
  persistence helper, ensure
  `read_dispatch_artifact`, `consolidate_dispatch`,
  `cmd/field-outcomes`, and the feedback-triage
  `dispatch_correlation_id` join parse the new
  artifacts unchanged, and ship the schema + samples
  + `internal/scaffold/assets/opencode/` mirror
  alongside the plugin in the same PR. Files:
  `schemas/review-dispatch/**`,
  `.opencode/lib/review-dispatch-artifact.ts`,
  `cmd/field-outcomes/**` only if outcome-splitting
  logic needs the new field.
  Ref: UF-FR-017 / D4. Depends on 2.3.

- [ ] 2.7 Mirror the ported plugin and package pins:
  overwrite
  `internal/scaffold/assets/opencode/plugins/review-
  dispatch/index.ts` byte-identical to the live file
  and ensure the same `@opencode/plugin@2.6.6` pin
  in
  `internal/scaffold/assets/opencode/package.json`
  in the same commit. Delegation contract (DE-008):
  deterministic — the delegation carries
  `task_classification: "deterministic"` and a
  recorded absence reason (no repo skill or script
  performs the mirror copy; searched `scripts/` and
  Makefile targets). Files:
  `internal/scaffold/assets/opencode/**`. Ref:
  UF-FR-020 / D8. Depends on 2.3, 1.2.

## 3. Tests and Quality Gates

- [ ] 3.1 Keep v1 tests green and add v2-path tests
  verifying the port's seams per DE-007 — registration
  surface (20 tools registered on both majors with
  input-schema parity: v1 zod args vs v2
  `z.toJSONSchema` input), documented output shape
  (envelope golden assertions: `status`/`data` with
  the `output` vs `content` wrapper), executor path
  (fan-out dispatch on v2 with `wait`+`context` reads,
  interrupted-child `finish: error` case, and usage/
  cost from the assistant message), gh-CLI/Bun surface
  (argument-array `Bun.spawn` calls faked on both
  paths, shared YAML parser parity), temperature
  carriage (chosen mechanism carries the expected
  temperature), and cross-major dispatch-artifact
  round-trips (artifact written on one major reads
  equivalent on the other with version handling):
  leave existing v1 suite unchanged (fake
  `GhRunner`/`GitExec`/`Bun.spawn`/`FileExists`, JSON
  envelope assertions), add v2 tests driving each tool
  group via a fake `V2 Context`
  (`location.directory`, `signal`, `sessionID`,
  `messageID`) through the v2 adapter, asserting
  `content` envelopes match v1 semantics; fake gh/gh-
  `Bun.spawn` via injected runners and fs via
  `vi.mock("node:fs")` or `t.TempDir()`; suite runs
  with no real binary. Files:
  `.opencode/test/review-dispatch-v2.test.ts`
  (and per-tool-group helpers as needed).
  Ref: UF-FR-020 / D5 D6 / DE-007. Depends on 2.3,
  2.4, 2.5.

- [ ] 3.2 Prove load on the pinned v2 binary and
  coverage floor: locally run `make plugin-test` on
  v1, run the same suite in the isolated v2 env,
  and exercise the CI load-check expectation that
  the plugin loads with 20 tools and no model
  calls; confirm 94% statements / 85% branches /
  55 contract floors hold and `make check` +
  `make crap-gate` pass. No file change (local
  run). Ref: UF-FR-020 / 039 FR-015 / D8. Depends on
  3.1.

- [ ] 3.3 Run a full `/uf.review-council` on the
  pinned v2 binary against the ported plugin and
  confirm provenance, usage, and model-mismatch
  reporting are intact vs v1 (manual validation is
  enough here per #1853 — #1858 adds the CI council
  run). Capture the run's dispatch artifact (with the
  new version field) and the `read_dispatch_artifact`
  / `consolidate_dispatch` / field-outcomes parse of
  it as evidence in the PR. No file change (local
  manual run). Ref: UF-FR-020 / 039 FR-015. Depends
  on 3.2, 2.6.

## 4. Verification and Documentation

- [ ] 4.1 Assess documentation impact per AGENTS.md
  Behavioral Rules: update `CHANGELOG.md` if
  user-facing (port is infra-only, so likely no
  entry or a `ci:` note), assess whether
  `AGENTS.md` or `docs/` need changes, and record
  that a docs-issue filing is assessed (exempt if
  CI/infra-only) in the PR. Files (if needed):
  `CHANGELOG.md`, `AGENTS.md`. Depends on 2.x, 3.x.

- [ ] 4.2 Verify constitution alignment from
  proposal still holds after implementation: I.
  Autonomous Collaboration (same artifact contracts
  on both majors, additive version field, dispatch
  artifact still cross-readable), II. Composability
  First (one package, standalone on either major),
  III. Observable Quality (machine-parseable
  envelopes, coverage floor, v2 load list, versioned
  artifact for outcomes-by-version), IV.
  Testability (isolated fakes, no real binary), V.
  Security by Default (exact pins, array args, no
  new dependency), VI. Deterministic Execution
  (tested libs, not prose). Record PASS
  justifications in the PR and ensure no gate is
  weakened. No file change. Depends on 3.2, 3.3.
