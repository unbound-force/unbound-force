<!-- capability: ci
     change: phase-1-ci-v2-leg-plugin-suite-and-load
     originating_issue: 800
     CI v2 leg: plugin suite and load check under OpenCode
     v2 with isolated install, named unported plugins,
     both legs green, regression on either major fails CI.
     -->

Requirement numbering: this change allocates
CI-FR-005 through CI-FR-007 for the v2 CI leg. The
live requirements at `openspec/specs/ci/spec.md` are
unnumbered predecessors. The
`ci-skip-learnings-only-prs` change reserves
CI-FR-001 through CI-FR-020; its CI-FR-001..CI-FR-004
are occupied and CI-FR-005..CI-FR-020 remain for
future ci changes, so this change claims
CI-FR-005..CI-FR-007 and leaves CI-FR-008..CI-FR-020
reserved. No other active ci delta claims this
subrange. Sibling capabilities (for example
review-dispatch's RD-FR ids) live in their own
deltas. Requirement ids MUST stay inside the
allocated range.

## ADDED Requirements

### Requirement: Plugin Suite Runs on Both Majors

**ID: CI-FR-005**

Local CI MUST run the plugin suite on both OpenCode
majors. The `ci_local.yml` workflow MUST include a v1
leg and a v2 leg that each run `make plugin-test`
(identical target, identical coverage thresholds:
94% statements, 85% branches) and that each gate on
`needs.changes.outputs.code == 'true'` (scope job
`jflowers/ship pr-scope.yml`). Both legs MUST be
listed in the `CI OK` (`ci-ok`) required check's
`needs:` array, gated by job-level `if:`, never
`paths-ignore`, so both legs being green is required
for the PR to pass. The v2 leg MUST install OpenCode
v2 from `@opencode/cli` at an exact version pinned in
the workflow (per spec 039 FR-012, one version
everywhere; re-resolved at work start; every PR names
the version it pins, e.g. in a comment and job
`env:`) and MUST run isolated per spec 039 FR-015:
its own install prefix (not on PATH as `opencode`),
its own XDG directories
(`XDG_CONFIG_HOME`, `XDG_DATA_HOME`,
`XDG_CACHE_HOME`, `XDG_STATE_HOME`), never the v1
user's default XDG directories. The v1 leg MUST keep
its existing behavior unchanged. A regression in a
ported plugin that causes `make plugin-test` to fail
on either major MUST fail that leg and thus `CI OK`.

#### Scenario: Plugin regression on v2 fails CI

- **GIVEN** a ported plugin's v2 `setup()` path has a
  regression that makes `make plugin-test` fail under
  OpenCode v2
- **WHEN** Local CI runs the v2 leg
- **THEN** the v2 leg MUST fail and `CI OK` MUST fail

#### Scenario: Plugin regression on v1 fails CI

- **GIVEN** a ported plugin's v1 `server()` path has a
  regression that makes `make plugin-test` fail under
  OpenCode v1
- **WHEN** Local CI runs the v1 leg
- **THEN** the v1 leg MUST fail and `CI OK` MUST fail

#### Scenario: Both legs green on main

- **GIVEN** the `main` branch at a commit with no
  plugin regression
- **WHEN** Local CI runs on `main`
- **THEN** both the v1 and v2 plugin-suite legs MUST
  pass and `CI OK` MUST pass

#### Scenario: Learnings-only PR skips both legs

- **GIVEN** a PR whose every changed file is an `.md`
  file under `.uf/dewey/learnings/` (learnings-only
  per `ci-skip-learnings-only-prs` detection)
- **WHEN** Local CI runs
- **THEN** both plugin-suite legs MUST be skipped
  (`skipped` result) and `CI OK` MUST still pass per
  its `false` (skip) branch

### Requirement: V2 Plugin Load Check With Named Unported Reporting

**ID: CI-FR-006**

The v2 leg MUST, after dependency install (parity with
the v1 leg per spike R2), load each plugin registered
in `opencode.json` (four entries in this repo:
`invoke-agent`, `review-dispatch`, `uf-workflow`,
`uf-finale`) in the pinned v2 binary and check that
every ported plugin's full tool list is present. The
check MUST make no model calls. For each plugin that
is not yet ported to the dual entry at the time of the
run (all four registered plugins at this change's
landing — PR #1702 is the open proof-of-pattern pull
request that #1850 replaces, so no port has landed),
the workflow MUST print its name in a summary (table
or list) rather than failing the job or silently
skipping it. Ported-ness MUST be derived at run time
from what the v2 binary actually registers, never from
a hardcoded list. A ported plugin whose tool list is
incomplete MUST fail the v2 load-check job (and thus
`CI OK`).

#### Scenario: Ported plugin with missing tool fails CI

- **GIVEN** a ported plugin that should expose tools
  `t1`, `t2`, `t3` under v2
- **WHEN** the v2 load check loads that plugin and
  finds `t3` absent
- **THEN** the load check MUST fail and `CI OK` MUST
  fail

#### Scenario: Unported plugins are named, not failed

- **GIVEN** a run where all four registered plugins
  are not yet ported (the state at this change's
  landing)
- **WHEN** the v2 load check runs
- **THEN** it MUST print all four names as
  `UNPORTED` (or equivalent) and exit 0 for that
  summary; only ported plugins are asserted

#### Scenario: Load check makes no model calls

- **GIVEN** the v2 load check runs
- **WHEN** its steps are inspected
- **THEN** none of the steps MUST invoke
  `session.prompt`, `invoke_agent`, or any LLM
  provider call; only CLI invocations (`opencode`,
  `node`, `npm`) and suite runs are present

#### Scenario: All plugins ported still shows explicit status

- **GIVEN** a future commit where all four plugins are
  ported
- **WHEN** the v2 load check runs
- **THEN** it MUST show each plugin as ported
  (e.g. `PORTED` with tool count) and assert all four
  tool lists, with no unported summary failing the
  job

### Requirement: Gatekeeping, Isolation, and Council-Action Exclusion

**ID: CI-FR-007**

The v2 leg MUST only add checks: no existing job
(`build-and-test`, `base-coverage`, `crap-gate`,
`plugin-tests`, `council-review-action-tests`,
`eval-scenarios`, `shipped-files`) is removed, no
coverage threshold (94% statements, 85% branches, 55
contract-coverage) is lowered, and no pinned
dependency is moved to a mutable tag. The workflow
MUST gate new jobs with job-level `if:` (scope job
output) and MUST NOT use `paths-ignore`. The v2
binary MUST NOT be added to `council-review-action`
inputs until issue #1707 is complete, per spec 039
FR-022. The change MUST be approvable through the
spec's own approval (#799) with the change documented
per Behavioral Rules (docs gate assessed; CI-only
change, so no docs-issue filing is required but the
assessment is recorded). The v2 pin's target SHA or
`dist` integrity MUST be verified against upstream
(the npm provenance) and a rollback path (revert the
pin commit; v1 leg keeps `main` green) MUST be
documented in the PR description. Every v2 pin bump
MUST re-check spec 039 FR-013 items before landing.

#### Scenario: Existing gates stay intact

- **GIVEN** the PR that adds the v2 leg
- **WHEN** its workflow diff is reviewed
- **THEN** none of the existing `needs.changes`
  gating, coverage floors, or SHA pins on
  `actions/checkout`, `setup-go`, `setup-node`, or
  `pr-scope.yml` MUST be weakened or removed

#### Scenario: v2 pin is exact and named

- **GIVEN** the v2 leg workflow
- **WHEN** its install step is inspected
- **THEN** it MUST install `@opencode/cli` at an exact
  version (e.g. `2.6.6` or the version re-resolved at
  work start per spec 039 FR-012) and the version MUST
  appear in a workflow comment or `env:` so every PR
  names what it pins

#### Scenario: Council-review-action stays out of v2

- **GIVEN** the v2 leg
- **WHEN** its jobs are inspected
- **THEN** none of the `council-review-action`
  invocation steps MUST receive the v2 binary

#### Scenario: Paths-ignore is not used

- **GIVEN** the workflow file
- **WHEN** its top-level `on:` and job `if:` keys are
  inspected
- **THEN** the workflow MUST NOT contain a
  `paths-ignore` key; gating MUST be via job-level
  `if: needs.changes.outputs.code == 'true'`

## MODIFIED Requirements

None.

## REMOVED Requirements

None.

