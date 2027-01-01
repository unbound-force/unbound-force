## Why

Issue #800 added a no-model-call v2 leg to `ci_local.yml`
that proves plugins load on OpenCode v2. That shows
reachability, not behavior. The council — the pipeline
that gates every migration PR — still has no proof it
works on v2. Phase 1 of the v2 migration (strategic
spec 039, umbrella #797, wave 1a epic #1854) requires
that proof as FR-017: a full `uf.review-council` run
under the pinned v2 binary against a small canned
council scenario, asserting a finalized verdict with
intact provenance, usage and model-mismatch reporting.
It runs on `main` weekly plus manual dispatch and is
not a per-PR required check; #800 covers per-PR v2
coverage. When the council is broken on v2 the job
must fail so regressions are caught on `main`
(SC-004). This change is issue #1858, the v2-leg
companion to #800, and is gated by the strategic
spec (#799) and the locked decisions D1–D5 that bind
every migration PR (§ Locked Decisions table).

Today `.github/workflows/ci_eval_council.yml` runs
council evals against scored scenarios on v1 only
(`main` weekly + `workflow_dispatch`, one job per
scenario × profile × rep, then `score`). No job
exercises v2, and there is no finalized-verdict check
under v2 — the still-open spike item "usage and
model-mismatch reporting through a real council run."
With the four plugins now ported
(`port-review-dispatch-v1-v2` closed), the
prerequisite for FR-017 is met (research.md RQ-07:
"calls providers via the same dispatch matrix,"
fails loudly when broken; `council-review-action`
stays out until #1707).

## What Changes

- Add a job to `.github/workflows/ci_eval_council.yml`
  that runs a full `uf.review-council` under the
  pinned OpenCode v2 binary against a small
  `.eval/council` scenario with a deterministic answer
  key. The pinned v2 version is `2.6.6` at spec time
  (FR-012: one version everywhere — plugin SDK pin,
  CI v2 legs, container image; re-resolved at each
  work start and named in the workflow).

- Install the pinned v2 binary isolated per the
  ci_local v2-leg pattern: `npm --prefix` into a
  job-scoped prefix with dedicated XDG dirs
  (`XDG_CONFIG_HOME/DATA_HOME/CACHE_HOME/STATE_HOME`
  under `$RUNNER_TEMP`), verified against the
  `dist.integrity` provenance witness
  (`OPENCODE_V2_DIST_INTEGRITY` env, same
  `npm view … dist.integrity` check as the
  plugin-tests-v2 job), and invoked only via its
  isolated binary path — never on PATH as `opencode`,
  never in default XDG dirs (FR-015 isolation
  contract). Background `serve --service` killed
  explicitly before the job ends.

- Take the model key from the `OPENCODE_CONFIG_CONTENT`
  org secret, exactly as the existing council-eval
  jobs do: via `.eval/lib/key-from-opencode-config.sh`,
  mask it, and unset `OPENCODE_CONFIG_CONTENT` before
  the council runs — only the EnMaaS key reaches
  providers.

- Call providers through the same dispatch matrix as
  prod (model-matrix + review-dispatch), not a mock
  — the v2 execution semantics (FR-011) are thus
  covered: `session.prompt` non-blocking read with
  `wait`/`context`, `finish:"error"` with absent
  cost/tokens on interrupt (R7), and the synthetic
  parent-message guard.

- Assert in CI (failing the job on breakage): a
  finalized `verdict` (per the council's dispatch
  artifact schema), intact `provenance` (`head_sha`,
  `correlation_id`, `run_id`), `usage` (`cost`,
  `tokens`, `model: { id, providerID, variant? }`
  from the assistant message per R7 / research.md
  RQ-05) and model-mismatch reporting (`expected_model`
  vs `actual_model` through `model.{id,providerID}`),
  plus the synthetic-guard and `finish:"error"` path
  covered in the scenario (assertions map to T044–T046
  in `specs/039-opencode-v2-migration/tasks.md` and to
  the ci-duall-legs contract § #1858).

- Trigger on `main` via `schedule: cron '0 6 * * 6'`
  (aligned with the existing council evals) and via
  `workflow_dispatch` (manual), matching the strategic
  spec research.md RQ-07. It is not a per-PR required
  check (per-PR v2 coverage comes from #800's load
  check) and does not block merges.

- Leave `council-review-action` out of the v2 leg
  until #1707 — the action invokes `opencode run
  --pure`, which v2 does not have (FR-022), so the v2
  job must not touch the action surface.

- Only add checks (FR-005 gatekeeping). No thresholds
  lowered, no pin weakened, no flag moved to a mutable
  tag. The v2 version is named in the PR (workflow
  `env:` + job name) per FR-012, with rollback as
  reverting the pin commit — the same gatekeeping
  allowance that landed `plugin-tests-v2`.

## Capabilities

### New Capabilities

- None. This change is an extension within the `ci`
  capability, the v2-leg companion to #800.

### Modified Capabilities

- `ci`: `ci_eval_council.yml` gains a v2-full-council
  job that proves the council works on the pinned v2
  — scheduled weekly on `main` plus manual dispatch,
  with finalized-verdict, provenance, usage,
  model-mismatch, synthetic-guard and
  `finish:"error"` assertions, isolated v2 install,
  and `council-review-action` exclusion until #1707.

### Removed Capabilities

- None.

## Impact

- **Files modified**:
  - `.github/workflows/ci_eval_council.yml` — new job
    `council-v2` (or equivalent) that installs the
    pinned `@opencode/cli@<exact>` with integrity
    check into an isolated prefix/XDG scope, extracts
    the EnMaaS key from `OPENCODE_CONFIG_CONTENT`,
    runs the full council against one
    `.eval/council` canned scenario (e.g.
    `defective-seeded` or the smallest deterministic
    seeded scenario), and asserts
    `verdict`/`head_sha`/`correlation_id`/`run_id`/
    `cost`/`tokens`/`model.{id,providerID,variant?}`/
    mismatch/synthetic-guard/`finish:"error"`. Wired
    with `on: schedule + workflow_dispatch`,
    concurrency mirroring the existing plan/score
    jobs, and explicit `OPENCODE_V2_VERSION` +
    `OPENCODE_V2_DIST_INTEGRITY` env at workflow
    scope (re-resolved with
    `npm view @opencode/cli@<ver> dist.integrity` at
    work start). Named version in job name/comment.
  - Optionally `.eval/council/<chosen-scenario>/` or
    a dedicated `.eval/council/v2-smoke/` fixture if
    the existing scenarios need a v2-pin tweak — kept
    minimal (one scenario, one answer key) per
    research.md RQ-07.
  - `.opencode/package.json` / scaffold mirror — no
    change unless a shared v2 helper is needed and
    then pinned exactly per gatekeeping.
  - `Makefile` / `vitest.config.ts` — no change
    expected; no new coverage floor (the 94% plugin
    floor is unchanged and stays governance-controlled
    per #780).
  - `CHANGELOG.md`, `AGENTS.md` — documentation
    assessment per Behavioral Rules; CI-only is
    exempt from filing a docs issue but the
    assessment is still recorded.

- **Behavioral**: On `main` the v2 council job is
  green and emits a finalized verdict with intact
  provenance/usage/mismatch. A regression that breaks
  the council on v2 fails the job, which is a
  required revert signal per FR-004 (revert to last
  good release rather than continue without review).
  The existing council-eval `plan`/`run`/`score`
  jobs are unaffected; the new job runs alongside
  them weekly.

- **Cost**: The job makes real model calls. It is
  scheduled weekly on `main` plus manual dispatch,
  not per PR, so per-PR spend is unchanged. Model
  calls flow through the same dispatch matrix as
  prod and are bounded by the scenario's
  `timeout_seconds: 9000` and the job's
  `timeout-minutes: 180`.

- **Risk**: Low — additive only, isolated install,
  weekly cadence aligned with existing evals. The
  only added hazard is model cost; that is scoped by
  the weekly schedule and the one-scenario fixture.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

The v2 council job is an independent CI job that
produces its own artifact (dispatch artifact with
verdict, provenance, usage, model mismatch) consumed
only by its pass/fail status and the per-week report.
It does not require a hero to block waiting for
another; the existing v1 council-eval `plan`/`run`/
`score` jobs and the v2 job publish separately.

### II. Composability First

**Assessment**: PASS

The change adds a parallel signal without making v2 a
hard prerequisite for v1 operation. Contributors and
PRs continue to get full value from the v1 legs
(`build-and-test`, `plugin-tests`, council-eval
dry runs); the v2 council is extra verification. No
hero becomes coupled to another.

### III. Observable Quality

**Assessment**: PASS

The job produces machine-parseable output: the
council's dispatch artifact (provenance fields,
`model: { id, providerID, variant? }`, `cost`,
`tokens`, `finish` / mismatch), plus CI logs naming
the pinned v2 version — the version provenance. The
workflows `ci_local.yml` v2-leg and
`ci_eval_council.yml` v2-leg are both version-pinned
and name that version in `env:` / comments per
FR-012. The quality claim "council works on v2"
(039 SC-004) is backed by a reproducible weekly job.

### IV. Testability

**Assessment**: PASS

`ci_eval_council.yml`'s v2 job is verifiable offline
by its scripted assertions (`verdict` + `head_sha` +
`correlation_id` + `cost`/`tokens` present,
`model.{id,providerID}` mismatch reporting,
synthetic-guard and `finish:"error"` covered in the
scenario). The suite path (`make eval-scenarios`)
checks scenario builds/key probes offline; the v2
job's pass proves the council on v2, and breaking it
fails the job.

### V. Security by Default

**Assessment**: PASS

The v2 binary is pinned by exact version
(`@opencode/cli@<x.y.z>`, immutable, with
`dist.integrity` witness) and is isolated
(`--prefix` + dedicated XDG dirs, never on PATH).
Only the EnMaaS key is extracted from
`OPENCODE_CONFIG_CONTENT` and the config is unset;
no broader config (permissions, plugins, model
overrides) is forwarded. There is no privilege
escalation and no added secret.

### VI. Deterministic Execution

**Assessment**: PASS

CI steps are deterministic shell invocations (pinned
install, `npm view` witness check, EnMaaS key
extraction, `.eval/run.sh --fixtures .eval/council`,
`score.sh`, provenance/usage/mismatch assertions)
rather than prose-reasoned flows. Any new
verification is via executable checks with
predictable output. Future v2 pin bumps re-check per
FR-013 before landing, keeping determinism across
versions.
