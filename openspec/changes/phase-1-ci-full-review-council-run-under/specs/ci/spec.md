<!-- capability: ci
     change: phase-1-ci-full-review-council-run-under
     originating_issue: 1858
     Full review council under the pinned OpenCode v2 in CI
     — weekly on main plus manual dispatch, isolated v2
     install, finalized verdict with provenance, usage and
     model-mismatch reporting, and v2-semantics coverage.
     -->

Requirement numbering: this change allocates
CI-FR-008 through CI-FR-010 for the full council on
v2 in CI. The live requirements at `openspec/specs/ci/
spec.md` carry the standing CI checks (CRAP load,
pinning, dependabot, council-eval time limits). The
`phase-1-ci-v2-leg-plugin-suite-and-load` change
allocated CI-FR-005..CI-FR-007 (plugin suite on both
majors, v2 load check, gatekeeping/isolation/
council-review-action exclusion). This change claims
CI-FR-008..CI-FR-010 and leaves CI-FR-011..CI-FR-020
reserved for future ci changes. No other active ci
delta claims this subrange. Sibling capabilities (for
example review-dispatch's RD-FR ids or council's
review-matrix ids) live in their own deltas.
Requirement ids MUST stay inside the allocated range.

## ADDED Requirements

### Requirement: Full Review Council on v2 in CI

**ID: CI-FR-008**

`.github/workflows/ci_eval_council.yml` MUST run a
full `uf.review-council` under the pinned OpenCode v2
against a small canned `.eval/council` scenario. The
workflow MUST pin the v2 binary exactly
(`@opencode/cli@<version>`, FR-012 one version
everywhere) and MUST install it isolated per spec 039
FR-015: its own install prefix (via `npm --prefix`
into `$RUNNER_TEMP/opencode-v2`, not on PATH as
`opencode`) and its own XDG directories
(`XDG_CONFIG_HOME`, `XDG_DATA_HOME`,
`XDG_CACHE_HOME`, `XDG_STATE_HOME` under the job's
temp dir), never the v1 user's default XDG dirs; the
install MUST be verified against the
`dist.integrity` provenance witness (workflow env
`OPENCODE_V2_DIST_INTEGRITY`) via
`npm view "@opencode/cli@${OPENCODE_V2_VERSION}"
dist.integrity`; any background
`serve --service` MUST be killed explicitly before
the job ends. The job MUST take the model key from
the `OPENCODE_CONFIG_CONTENT` org secret only, via
`.eval/lib/key-from-opencode-config.sh`, mask it, and
unset `OPENCODE_CONFIG_CONTENT` before the council
runs (as `ci_eval_council.yml` already does for the
existing council evals); only the EnMaaS key MUST
reach providers, and the council MUST call providers
through the same dispatch matrix as prod (model-matrix
+ review-dispatch), not a mock. The pinned v2 version
MUST be named in the workflow (`env:` +
`OPENCODE_V2_VERSION`, job name and comment) per
FR-012, the `dist` integrity + upstream release commit
(`dist.shasum` / `dist.integrity`) recorded in the PR,
and every bump MUST re-check spec 039 FR-013 items
before landing. The job MUST be triggered on `main`
by `schedule: cron '0 6 * * 6'` plus
`workflow_dispatch`, and MUST NOT run per-PR
(`pull_request` path); it MUST NOT be a required
check — per-PR v2 coverage comes from #800's load
check. The job MUST NOT feed the v2 binary to
`council-review-action/` until issue #1707 is done.

#### Scenario: Job passes on main with pinned v2

- **GIVEN** `main` with the pinned v2 (`2.6.6` at
  spec time, re-resolved at work start)
- **WHEN** the scheduled council-v2 job runs
- **THEN** it MUST install the pinned v2 isolated,
  verify the witness, run the full council against
  the canned `.eval/council` scenario, and pass
  with a finalized verdict (CI-FR-009)

#### Scenario: Breaking the council on v2 fails the job

- **GIVEN** a commit that breaks the council on v2
  (e.g. a ported plugin's v2 executor regresses, or
  the dispatch integration is broken)
- **WHEN** the v2 council job runs
- **THEN** it MUST fail (no finalized verdict or
  missing provenance/usage/mismatch — CI-FR-009)

#### Scenario: Only EnMaaS key reaches providers

- **GIVEN** the v2 council job
- **WHEN** its key-extraction step runs
- **THEN** it MUST run
  `.eval/lib/key-from-opencode-config.sh`, mask the
  key with `::add-mask::`, `export ENMAAS_KEY`, and
  `unset OPENCODE_CONFIG_CONTENT` before
  `make eval-deps` / `.eval/run.sh`; no broader
  config MUST reach opencode

#### Scenario: Not per-PR, manual allowed

- **GIVEN** a pull request against `main`
- **WHEN** `ci_eval_council.yml` triggers on that PR
- **THEN** the v2 council job MUST NOT run; it MUST
  run only on `schedule` and `workflow_dispatch` on
  `main`

#### Scenario: council-review-action stays out

- **GIVEN** the v2 council job
- **WHEN** its jobs are inspected
- **THEN** none of the `council-review-action`
  invocation steps MUST receive the v2 binary

### Requirement: Finalized Verdict With Provenance, Usage and Model-Mismatch

**ID: CI-FR-009**

The v2 council job MUST assert that the run produced
a finalized `verdict` and that `provenance`, `usage`
and model-mismatch reporting are intact, asserting
what R7 established the assistant message carries. The
job MUST verify a finalized `verdict` (an approving or
request-changes verdict, not `INCONCLUSIVE` or
`UNAVAILABLE`) in the run's dispatch artifact or
opencode export. It MUST verify intact `provenance`
fields `head_sha` and `correlation_id` (plus `run_id`
where the dispatch records it) and intact `usage`
fields `cost` and `tokens` and the `model` shape
`{ id, providerID, variant? }` as read directly from
the assistant message (R7: after an interrupt
`finish` is `"error"` with no `cost` or `tokens`; the
executor MUST check, and `wait` does not throw —
CI-FR-010). It MUST verify model-mismatch reporting
of `expected_model` vs `actual_model` derived from
`model.{id,providerID}` vs the requested model. Any
of these checks failing MUST fail the job, as FR-017
requires ("job MUST fail when council breaks on v2")
and as spec 039 SC-004 measures. The job MUST upload
its `run-*` and `scores` artifacts (30/90-day
retention mirroring existing council evals) so the
`scores` baseline and per-week report are auditable.

#### Scenario: Finalized verdict present

- **GIVEN** a successful v2 council run
- **WHEN** its dispatch artifact / `scores` are
  inspected
- **THEN** `verdict` MUST be a finalized value
  (not `INCONCLUSIVE`/`UNAVAILABLE`)

#### Scenario: Provenance intact

- **GIVEN** a successful v2 council run
- **WHEN** its artifact is inspected
- **THEN** `head_sha` and `correlation_id` (and
  `run_id` where recorded) MUST be present and
  non-empty

#### Scenario: Usage and model intact

- **GIVEN** a successful v2 council run
- **WHEN** its artifact is inspected
- **THEN** `cost` and `tokens` (from the assistant
  message per R7) and `model: { id, providerID,
  variant? }` MUST be present; cost/tokens MAY be
  absent only on `finish:"error"` (CI-FR-010)

#### Scenario: Model-mismatch reported

- **GIVEN** a v2 council run (clean or mismatch
  scenario)
- **WHEN** its reported `expected_model` vs
  `actual_model` are inspected
- **THEN** the mismatch signal (from
  `model.{id,providerID}` vs requested model) MUST
  be reported; a broken mismatch MUST fail the job

#### Scenario: Job fails on missing provenance

- **GIVEN** a v2 council run whose artifact lost
  `head_sha` or `correlation_id`
- **WHEN** the assertion step runs
- **THEN** it MUST `exit 1` and the job MUST be
  reported as failed

### Requirement: Synthetic-Guard and finish:error Path on v2

**ID: CI-FR-010**

The canned `.eval/council` scenario used by CI-FR-008
MUST cover the two v2 execution semantics in FR-011
/ R7 that are load-bearing for the council: (a) the
synthetic parent-message guard — when a child session
ends v2 adds a synthetic message to the parent; the
council MUST NOT read it as a second answer; and
(b) the `finish:"error"` path — after an interrupt
`finish` is `"error"`, `cost`/`tokens` are absent,
and `wait` does not throw, so the executor MUST
check `finish` itself (and the scenario MUST drive
at least one interrupt to exercise this). The v2
council job MUST verify both guards pass. The job
MUST NOT treat `finish:"error"` absence of
`cost`/`tokens` as a CI-FR-009 failure.

#### Scenario: Synthetic guard not fooled

- **GIVEN** the v2 canned scenario (child ends, parent
  receives a synthetic message)
- **WHEN** the council run completes
- **THEN** the dispatch artifact MUST record one
  answer per child, not a second answer derived from
  the synthetic message; a violation MUST fail the
  job

#### Scenario: finish:error path exercised

- **GIVEN** the v2 canned scenario with at least one
  interrupted child session
- **WHEN** the council run completes
- **THEN** the artifact MUST record `finish:"error"`,
  `cost`/`tokens` absent, and the assertion MUST
  accept absent `cost`/`tokens` on that path (CI-FR-009
  caveat); `wait` not throwing MUST be exercised
  (no unhandled throw)

#### Scenario: finish:error missing-cost is not a usage failure

- **GIVEN** a v2 run where the only child is
  interrupted (`finish:"error"`, no `cost`/`tokens`)
- **WHEN** CI-FR-009's usage assertion runs
- **THEN** it MUST pass for absent `cost`/`tokens` on
  that path, not fail the job (the path itself is
  verified by this requirement)

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
