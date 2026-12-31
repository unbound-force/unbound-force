## Context

`main` is dual-compatible per strategic spec 039 D1:
committed config stays v1-shaped and ports land
incrementally. `ci_local.yml` gained a v2 leg in #800
(no model calls, suite + load probe) that proves
plugins load on v2. That leaves the council — the
gating signal for every migration PR — without a v2
proof. The spike (docs/opencode-v2-spike.md R7 and
research.md RQ-05/RQ-07) established the v2 execution
semantics that a full council exercises: `prompt`
non-blocking → `wait`/`context`, `finish:"error"` with
absent `cost`/`tokens` on interrupt, and a synthetic
parent message after a child ends. Issue #1858 is the
Phase 1 weekly job that closes "usage and
model-mismatch reporting through a real council run"
by running `uf.review-council` on v2 against a small
canned `.eval/council` scenario and asserting a
finalized verdict with intact provenance, usage and
model-mismatch reporting (FR-017, FR-011, contract
ci-duall-legs contract § #1858). The review-dispatch
port is done, so the prerequisite holds (FR-008).

`.github/workflows/ci_eval_council.yml` today triggers
on `schedule: cron '0 6 * * 6'` + `workflow_dispatch`
+ `pull_request` (paths-scoped dry run, no model
calls). Its `plan` job validates inputs and emits a
`sha` + `matrix` (scenario × profile × rep); each `run`
job runs `.eval/run.sh --fixtures .eval/council` for
one rep and uploads `run-*`; `score` aggregates runs
against answer keys via `.eval/score.sh` and fetches
the last 3 scheduled baselines. There is no v2 job.
This change adds one alongside the existing council
eval without touching the v1 path.

## Goals / Non-Goals

### Goals

- Run a full `uf.review-council` under the pinned v2
  against a small `.eval/council` scenario with a
  deterministic answer key and call providers via the
  same dispatch matrix as prod, as the SC-004 signal.
- Isolate the v2 install per FR-015 (own prefix, own
  XDG dirs, never on PATH, `--prefix` provenance
  witness, background `serve --service` killed).
- Take the model key from `OPENCODE_CONFIG_CONTENT`
  via `.eval/lib/key-from-opencode-config.sh`, mask
  it, and unset the config before the council runs.
- Assert a finalized verdict with intact `provenance`
  (`head_sha`, `correlation_id`, `run_id`), `usage`
  (`cost`, `tokens`, `model: { id, providerID,
  variant? }` from the assistant message per R7),
  model-mismatch (`expected_model` vs `actual_model`),
  synthetic-guard and `finish:"error"` coverage; fail
  the job when broken (FR-017).
- Run on `main` weekly (`0 6 * * 6`) plus
  `workflow_dispatch`, not per PR, not a required
  check — aligned with existing council evals
  (research.md RQ-07). Leave `council-review-action`
  out of the v2 leg until #1707 (FR-022).
- Pin v2 exactly (`@opencode/cli@x.y.z`), name the
  version in the workflow (job name + `env:` +
  comment, FR-012 `every PR names what it pins`) with
  `dist.integrity`/`shasum` provenance and a
  documented rollback (revert the pin commit), and run
  the FR-013 11-item bump checklist before any bump.
- Only add checks (FR-005).

### Non-Goals

- Making the job per-PR or a required check (per-PR v2
  coverage is #800's load check; this job is
  model-call-heavy).
- Porting or changing plugins, agent definitions, or
  `opencode.json` config (D1: committed config stays
  v1-shaped until cutover).
- Including `council-review-action` on v2.
- Changing coverage floors (94% statements, 85%
  branches, 55 contract), which are
  governance-controlled (#780).
- Adding a fleet or docs gate.

## Decisions

### D1 — New job in ci_eval_council.yml, not a new workflow

**Decision**: Add `council-v2` (or `council-full-v2`)
as a sibling to `plan`/`run`/`score` in
`.github/workflows/ci_eval_council.yml`, triggered by
the same `schedule` + `workflow_dispatch` (and not by
`pull_request`), scoped to
`repository == 'unbound-force/unbound-force'`.

**Rationale**: The scope of the change — one extra
job next to the existing council evals — fits the
existing workflow where the trigger, secret, XDG, Go/
Node/Bun, artifact and baseline plumbing already
exist. A new workflow would duplicate the trigger
matrix and the key-extraction pattern for no
separation gain. `schedule` alignment keeps the
FR-017 "alongside the council evals" invariant
auditable in one file. Research.md RQ-07 decided the
same ("runs on `main` weekly plus `workflow_dispatch`
alongside council evals").

**Alternatives**: A new `.github/workflows/council-v2`
workflow was considered; rejected on duplication and
because the weekly cadence is the council-eval
cadence, not a separate cadence. An inline `matrix:`
expansion of the existing `run` job to include v2 was
rejected because the `run` matrix carries many
scenarios/profiles/reps and the v2 leg is one canned
scenario with a different install, trigger and
assertion set — mixing it into the matrix would
entangle two unrelated concerns.

**Constitution link**: III. Observable Quality — the
new job emits its own artifact (dispatch artifact with
verdict/provenance/usage/mismatch), named distinctly;
I. Autonomous Collaboration — independent artifact
published in a well-known location.

### D2 — Reuse the pinned v2 install pattern from ci_local

**Decision**: Install v2 exactly as `ci_local.yml`
does: `npm --prefix "$RUNNER_TEMP/opencode-v2" install
"@opencode/cli@${{ env.OPENCODE_V2_VERSION }}"` after
exporting `XDG_CONFIG_HOME`/`XDG_DATA_HOME`/
`XDG_CACHE_HOME`/`XDG_STATE_HOME` under
`$RUNNER_TEMP/opencode-v2/xdg/{config,data,cache,
state}` and creating them; verify with
`npm view "@opencode/cli@${OPENCODE_V2_VERSION}"
dist.integrity` against `OPENCODE_V2_DIST_INTEGRITY`
(workflow `env:` per spec 039 FR-012, one version
everywhere — plugin SDK pin, CI v2 legs, container
image — re-resolved at work start; named version in
env + job name + comment, rollback is revert); then
`$bin --version` guard; finally `pkill -f
"$RUNNER_TEMP/opencode-v2"` with `if: always()`.

**Rationale**: The pattern is already landed and
reviewed in `ci_local` `plugin-tests-v2` (FR-015
contract commented above `jobs:`). Reuse avoids a
second isolation design; the integrity witness and
rollback are the same gatekeeping allowance that
landed the prior v2 leg. Version stays `2.6.6` at
spec time, re-resolved via
`npm view @opencode/cli@<ver> dist.integrity` /
`dist.shasum` and upstream commit (e.g.
`bd15a6c20e7fc1af357e209f5627f184e644c40c`, "release:
v2.6.6") before landing, with FR-013 11-item checklist
(plugin API, Bun availability, CLI surface `session
export`/`--server`/no `attach`, message shapes for
provenance/usage, `OPENCODE_CONFIG_CONTENT` delivery
since `OPENCODE_PERMISSION` inert on v2, serve ports,
directory-form plugin paths, `experimental.todo`).

**Alternatives**: Tool-cache action was considered;
rejected because it does not control XDG and would
leak state between majors. `npm -g` on PATH rejected
per FR-015 (PATH pollution and Homebrew-shadowing risk
from R5).

**Constitution link**: V. Security by Default — exact
pin + `dist.integrity` witness + isolated XDG; VI.
Deterministic Execution — installed by tool, checked
by tool.

### D3 — Key from OPENCODE_CONFIG_CONTENT, not a new secret

**Decision**: In the v2 job, run
`ENMAAS_KEY="$(.eval/lib/key-from-opencode-config.sh)"`,
`echo "::add-mask::$ENMAAS_KEY"`, `export ENMAAS_KEY`,
`unset OPENCODE_CONFIG_CONTENT` before `make eval-deps`
/ `.eval/run.sh`, exactly as `ci_eval_council.yml`'s
`run` job and `ci_eval.yml` already do. Take the
workflow env `OPENCODE_CONFIG_CONTENT:
${{ secrets.OPENCODE_CONFIG_CONTENT }}` at workflow
scope so every council job can access the secret.

**Rationale**: The org secret is already the source
for council evals (the PR body "Take the model key
from … as the council evals do"). Reusing the
extract-and-mask pattern means only the EnMaaS key
leaves the org config, and the config cannot reach
opencode to override permissions/plugins/model. The
council calls providers via the same dispatch matrix
as prod (model-matrix), not a mock — otherwise cost/
tokens/`model.{id,providerID}` and synthetic-guard
checks would be untested.

**Alternatives**: A dedicated `ENMAAS_API_KEY` secret
was considered; rejected — it would be a second
secret to rotate and would diverge from the council
evals pattern that is already reviewed.

**Constitution link**: V. Security by Default — least-
privilege secret handling, narrowest secret scope.

### D4 — One canned .eval/council scenario, deterministic key

**Decision**: Run `.eval/run.sh --fixtures
.eval/council --only "^<scenario>$"` with one small
scenario and its answer key (for example
`recall-seeded` or `defective-seeded` — a 5-defect
mini-repo scenario that runs quickly — with
`--profile baseline --reps 1 --rep-index 1` and
`--output "$EVAL_OUT"`); then score/assert. The
canned scenario carries one deterministic answer key
(planted defects with `all:` patterns and `present:`
anchors) per `.eval/council/README` / `score.sh`.
The job's `timeout-minutes: 180` matches the existing
`run` job (covers `timeout_seconds: 9000` + setup/
scoring/upload; spec `specs/ci/spec.md` council
time-limits requirement).

**Rationale**: Research.md RQ-07 chose "a small canned
scenario (derived from `.eval/council` with one
deterministic answer key)" to bound cost and keep the
job fast. Reusing an existing `.eval/council`
scenario avoids a new eval harness; the answer-key
framework already isolates defect types (S1–S5) and
score.sh records excluded entries on partial runs, so
partial-run reporting is covered. One rep keeps cost
predictable; weekly cadence keeps frequency low.

**Alternatives**: Running the full `quick` set (2
scenarios) or `full` set (6) was considered; rejected
— 6 reps × 6 scenarios multiplies cost and is what
the existing `plan`/`run`/`score` matrix already does.
A purpose-built non-scenario fixture was rejected —
it would duplicate harness logic and drift from the
scored evals baseline.

**Constitution link**: IV. Testability — scenario +
answer key give reproducible verdict evidence; III.
Observable Quality — machine-parseable `scores` with
provenance.

### D5 — Assert finalized verdict + provenance/usage/mismatch + v2 semantics in the workflow

**Decision**: After `run.sh` / `score.sh`, assert in
the job (as steps, not prose-observed): (1) the
`scores` aggregation produced a finalized `verdict`
(not `INCONCLUSIVE`/`UNAVAILABLE`); (2) the run's
dispatch artifact / opencode export carries intact
`provenance` fields `head_sha`, `correlation_id`, and
`run_id`; (3) `usage` fields `cost` and `tokens` and
the `model: { id, providerID, variant? }` of the
assistant message (R7; the cost/tokens path on v2 is
absence-on-`finish:"error"` — the `wait` trap to add
with the executor); (4) model-mismatch reporting
`expected_model` vs `actual_model` computed from
`model.{id,providerID}` vs the requested model;
(5) synthetic-parent-message guard and `finish:"error"`
path covered in the scenario (the scenario must drive
at least one interrupt so `wait` is exercised without
throwing, cost/tokens absent, executor check path —
T046). The interrupt is planted deterministically: the
council-v2 job exports `EVAL_COUNCIL_V2_INTERRUPT=1`,
which activates `defective-seeded`'s `0-base` hook —
it remaps `divisor-determinism` to the lightweight
profile and sets the 30 s lightweight window in the
mini repo's `.uf/review-matrix.yaml`, base commit
only, so the reviewed diff never shows the plant and
the interrupted reviewer is otherwise outside the
answer key's patterns; the v1 legs and the nightly
fixture that share the variant build it unchanged, and
`make eval-scenarios` checks the plant offline
(inert without the env, anchor-named failure,
diff-invisible). On any assertion failure, `exit 1`
failing the job (FR-017 "job MUST fail when council
breaks on v2").
Upload `run-*` and `scores` artifacts (30/90-day
retention mirroring existing jobs).

**Rationale**: These are the exact fields T045–T046
and the ci-duall-legs contract § #1858 list ("finalized
verdict + intact provenance (`head_sha`,
`correlation_id`), usage (tokens/cost, read from
assistant message per R7), model-mismatch
(`expected` vs `actual` via `model:{ id,
providerID, variant? }`), `finish:"error"` path
where applicable, synthetic-parent guard"). The
research.md decision and spike R7 define where each is
read (assistant `cost`/`tokens`/`model`; parent
synthetic after child end; interrupt `finish:"error"`
no `cost`/`tokens`, `wait` does not throw). The spec
strategic SC-004 signal is precisely "full council
completes under v2 with finalized verdict + provenance/
usage/mismatch intact, green on `main`." Failure is
the observable signal that the council is broken on v2
and per FR-004 the response is revert to last good
release rather than carry on without review.

**Alternatives**: Scoring-only without per-field
checks was considered; rejected — `score.sh` alone
checks recall/precision, not provenance/usage/mismatch
intactness. A separate Go `TUI` assertion tool was
considered; rejected for Phase 1 — shell `jq` checks
on the exported dispatch JSON are sufficient and keep
the tool surface minimal (no new binary).

**Constitution link**: VI. Deterministic Execution —
prescribed outcome rendered by tools (jq + shell),
not reconstructed from prose; III. Observable Quality
— every assertion is machine-parseable pass/fail.

### D6 — Weekly on main plus dispatch, not per-PR, not required

**Decision**: Triggers are `schedule:
cron '0 6 * * 6'` + `workflow_dispatch` (with `ref`
/ `set` / `profile` / `reps` / `compare` parity where
useful), plus guard `if: github.event_name !=
'pull_request'` for the v2 job (or `schedule ||
workflow_dispatch` dispatch). No `pull_request`
trigger for the v2 job. Concurrency mirrors existing
eval jobs (real runs: group by `run_id`; PR-path dry
runs exclusive). The job is report-only — not in any
required `CI OK` — so its fail does not block merges
directly (per-PR v2 coverage comes from
`plugin-tests-v2` in `ci_local.yml`).

**Rationale**: The strategic spec research.md RQ-07
and the locked-issue description decided the cadence
and required-check status ("research.md decision:
#1858 runs on `main` weekly … plus `workflow_dispatch`;
not a per-PR required check. The spec (#799) decides
when it runs and whether it blocks.") Running on
every PR "has a cost" (model calls) and would multiply
spend; weekly on `main` alongside council evals shares
the same machine, schedule artifact (`scores` baseline
over 3 scheduled runs) and review rhythm. The spec
#799 (strategic FR-003/FR-017) governs; this change
does not choose a different cadence.

**Alternatives**: Per-PR with opt-in label was
considered; rejected — opt-in would be forgotten on
the PR that actually broke v2, and weekly is
deterministic (research.md). Every-push was rejected
for cost. Required-check was rejected per spec.

**Constitution link**: I. Autonomous Collaboration —
weekly independent artifact (scores + dispatch) is
well-known and discoverable; no synchronous gate.

### D7 — council-review-action excluded until #1707

**Decision**: The job MUST NOT feed the v2 binary to
`council-review-action/` nor run that action under v2.
The action invokes `opencode run … --pure`, which v2
does not have (spike R6, #1707), and its isolation
story is not ready; until #1707 lands the action stays
v1-pinned. Gate the matrix (not a runtime branch) so
the action is absent from any path that could resolve
the v2 binary.

**Rationale**: FR-022 governs the review action's v2
isolation (fused copy + deny-by-default permissions)
and the `ci-duall-legs` contract says
"council-review-action MUST stay out of the v2 leg
until #1707." Bundling it here would block #1858 on
#1707 and violate D2 (FR-008 ordering).

**Alternatives**: Guarding with `if: v2 == false` on
the action step was considered; rejected — a job-level
exclusion (separate jobs/workflows) is auditable in
`needs:` and cannot drift into a runtime branch that
accidentally feeds v2 to the action.

**Constitution link**: V. Security by Default — do not
run an isolation surface whose isolation is not yet
implemented.

## Risks / Trade-offs

- **Model cost on every weekly run**. Mitigated by:
  one small scenario (one rep, small mini-repo), the
  weekly cadence aligned with existing council evals
  (not per PR), and the same dispatch matrix (no extra
  provider fan-out). The spec deliberately made it
  weekly so cost is predictable; running on every PR
  would break that budget and is out of scope.

- **Flake from provider or prompt drift**. The
  `timeout_seconds: 9000` / `timeout-minutes: 180` and
  the `if: always()` scoring/upload steps already
  handle partial runs (failed/timeout entries reported,
  not dropped). The v2 job adopts the same "score
  whatever finished" contract so a partial run is
  still a report.

- **V2 binary shape drift (FR-013 CLI surface)** could
  break the `session export`/`context` read for
  `cost`/`tokens`/`model` or `finish:"error"`.
  Mitigated by the FR-013 11-item re-check list on any
  bump (R7 surfaces: `session export` name vs `opencode
  export`, `--server` vs `attach`, permission delivery
  via `OPENCODE_CONFIG_CONTENT`, serve ports,
  tool-surface additions) that must be recorded before
  any pin move.

- **Duplicated install across evals + v2 job**.
  Mitigated by job-scoped `$RUNNER_TEMP/opencode-v2`
  prefix (no cache poisoning between v1 and v2) and by
  the existing `actions/cache` for the eval runtime
  (`~/.cache/uf-eval/plugins` keyed on `pins.sh` +
  `prepare-eval-env.sh` + patches).

- **Coverage/pending-plugins confusion**. Mitigated
  by keeping the provenance/usage/mismatch assertions
  separate from the `ci_local` load probe: this job
  does not name "pending plugins" — it proves the full
  council dispatch — so the two v2 signals do not
  compete.

- **Spec 039 version aging**: `2.6.6` is latest at
  `2.6.6` time; `2.7.0` is npm latest today but its
  API is not yet the pin. Mitigated by re-resolving
  the latest verified v2 at work start, naming the
  version in the PR per FR-012, and recording
  `dist.integrity` + `dist.shasum` + upstream release
  commit provenance with a single-PR update discipline
  (one version everywhere, FR-012).

## Constitution Alignment Reference

This design implements the alignment assessed in
`proposal.md`: I. Autonomous Collaboration
(independent v2-council artifact, machine-parseable
dispatch with self-describing provenance), II.
Composability First (v2 leg is additive — v1 value
intact, no hard dependency), III. Observable Quality
(finalized verdict + `head_sha`/`correlation_id`/
`cost`/`tokens`/`model.{id,providerID,variant?}` +
model-mismatch, version named per FR-012, report-only
with loud fail on breakage — SC-004), IV. Testability
(canned scenario with deterministic answer key, scored
by `score.sh`; pass proves council on v2, breakage
fails the job), V. Security by Default (exact
`@opencode/cli@<x.y.z>` pin + `dist.integrity` witness
+ isolated XDG + key-only extraction + action
exclusion until #1707), VI. Deterministic Execution
(pinned deterministic steps whose outputs are rendered
by tools, not re-reasoned — `npm view` witness,
`key-from-opencode-config.sh`, `.eval/run.sh`,
`score.sh`, `jq` assertions).
