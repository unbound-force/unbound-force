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

- [x] 1.1 Re-resolve the pinned v2 version at work start
  and record verification evidence: query the latest
  verified `2.6.6` successor (or confirm `2.6.6` still
  current), capture `npm view @opencode/cli@<ver> dist
  .integrity` / `dist.shasum` and the commit SHA of the
  upstream release, name the version in
  `.github/workflows/ci_local.yml` (comment + `env:`/job
  name), and note rollback as reverting the pin commit
  in the PR description. File:
  `.github/workflows/ci_local.yml`. Ref: spec 039 FR-012.

- [x] 1.2 Complete the FR-013 bump re-check checklist
  before the pin lands (plugin API stability, Bun in
  plugin runtime, CLI surface `session export` /
  `--server` / missing `attach`, message shapes,
  `OPENCODE_CONFIG_CONTENT` vs inert
  `OPENCODE_PERMISSION`, fixed serve ports,
  directory-form plugin paths,
  `experimental.todo`, tool surface for the review
  action allow list). Record results in the PR body.
  No file change, but blocks 2.x. Ref: spec 039
  FR-013.

- [x] 1.3 Verify isolation contract (FR-015) and scope
  gating contract: confirm no `paths-ignore` exists in
  `.github/workflows/ci_local.yml`, confirm scope job
  is `jflowers/ship pr-scope.yml@<sha>` and gating is
  job-level `if: needs.changes.outputs.code ==
  'true'`, and document that the v2 binary will never
  be on PATH as `opencode` nor in default XDG dirs.
  File: `.github/workflows/ci_local.yml`.

## 2. Implement the v2 Leg

- [x] 2.1 Add the isolated v2 install step to
  `.github/workflows/ci_local.yml`: install
  `@opencode/cli` at the exact pinned version under an
  isolated prefix (e.g. `npm --prefix` into
  `~/.local/share/opencode-v2`) and export dedicated
  XDG dirs (`XDG_CONFIG_HOME`,
  `XDG_DATA_HOME`, `XDG_CACHE_HOME`,
  `XDG_STATE_HOME`) scoped to the job's temp dir;
  invoke the v2 binary via its isolated path only.
  Pin `actions/setup-node` at its existing SHA; do not
  downgrade. File:
  `.github/workflows/ci_local.yml`. Depends on 1.1.

- [x] 2.2 Add the v2 plugin-suite job to
  `.github/workflows/ci_local.yml` that runs
  `make plugin-test` in the v2 leg's isolated
  environment (the suite runs on node/vitest with
  fakes per FR-010; it does not execute inside the
  opencode binary),
  after dependency-install parity (R2: `npm install`),
  with the same coverage thresholds as the v1 leg
  (statements 94, branches 85). Wire the job into
  `CI OK` `needs:` and its `if:` verification logic
  (`want` / `want_pr` handling) per AGENTS.md CI
  workflow structure; add its `needs`/`if` gating as
  `needs: [changes]` + `if: needs.changes.outputs.code
  == 'true'`. Ensure a failure fails `CI OK`. Leave
  job name space for #1858 (e.g. reserve
  `council-v2` / `plugin-tests-v2` naming). File:
  `.github/workflows/ci_local.yml`. Depends on 2.1.

- [x] 2.3 Add the v2 plugin load-check step/job to
  `.github/workflows/ci_local.yml`: after install,
  load each of the four entries from `opencode.json`
  (`invoke-agent`, `review-dispatch`, `uf-workflow`,
  `uf-finale`) in the v2 binary (e.g. `opencode
  debug plugins` or equivalent), assert that every
  ported plugin's full tool list is present, make no
  model calls, print unported plugins by name as
  `UNPORTED` (e.g. table `PORTED`/`UNPORTED` with tool
  counts) rather than failing or silently skipping, and
  fail the job when a ported plugin's tool is missing.
  At present ALL FOUR registered plugins are
  `UNPORTED` — PR #1702 is open, not merged, and
  #1850 re-lands the invoke-agent port after this
  change; derive `PORTED`/`UNPORTED` per plugin at
  run time from what the v2 binary registers (a
  v1-only plugin fails v2's load with the
  definition-form error the spike recorded), never
  from a hardcoded list. Do not
  include `council-review-action` in the check (blocked
  by #1707 per FR-022). File:
`.github/workflows/ci_local.yml`. Depends on 2.1.

- [x] 2.4 Confirm `council-review-action` exclusion and
  gatekeeping-only delta: inspect
  `.github/workflows/ci_local.yml` diff to verify no
  job feeds the v2 binary into
  `council-review-action/`, no threshold is lowered, no
  SHA pin is moved to a mutable tag, and no existing
  job is removed; the diff only adds checks. File:
  `.github/workflows/ci_local.yml`. Depends on 2.2,
  2.3.

## 3. Verification and Documentation

- [x] 3.1 Run local verification replicating CI: `make
  check`, `make plugin-test` on v1, run the same
  `make plugin-test` in the v2 leg's isolated
  environment, and
  exercise the load-check script locally against the
  checkout (all four registered plugins currently
  show `UNPORTED`; the `PORTED` assertion path is
  exercised with a temporary scratch dual-entry
  plugin, then reverted). Confirm `make crap-gate`
  still passes and that a simulated missing tool in a
  (simulated) ported plugin causes the load check to
  fail. No file change. Depends on 2.x.

- [x] 3.2 Assess documentation impact per AGENTS.md
  Behavioral Rules: update `CHANGELOG.md` if user-facing
  (likely `ci:` entry noting both-legs gate), assess
  whether `AGENTS.md` CI workflow structure table and
  `docs/` need updating, and record that CI-only change
  is exempt from filing a docs issue but the assessment
  is still recorded in the PR. Files (if needed):
  `CHANGELOG.md`, `AGENTS.md`. Depends on 2.x.

- [x] 3.3 Verify constitution alignment (proposal
  section) still holds after implementation: I.
  Autonomous Collaboration (independent leg artifacts),
  II. Composability First (v2 not required for v1
  value), III. Observable Quality (two parsable legs +
  named unported table), IV. Testability (one suite,
  two runners, no model), V. Security by Default
  (exact pin + isolation + #1707 exclusion), VI.
  Deterministic Execution (pinned deterministic steps).
  Record PASS/N/A justifications in the PR and ensure
  no gate is weakened. No file change. Depends on 3.1.

