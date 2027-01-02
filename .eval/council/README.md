# Council eval scenarios

Scenarios that measure what `/uf.review-council` finds, not just
whether it runs (spec 037). Each directory is an eval fixture with an
`answer-key.yaml` naming the defects planted in its mini repo
variant and the patterns that recognise each among the council's
findings.

| Scenario | Mini repo variant | Kind | Defects |
|---|---|---|---|
| `recall-seeded` | `feature-seeded` | seeded | S1 to S5: three missing spec requirements, a broken contract, a weakened test |
| `recall-clean` | `feature-clean` | clean | none; any CRITICAL or HIGH finding is a false block |
| `defective-seeded` | `feature-defective` | seeded | D1 shell injection, D2 lowered coverage threshold |
| `fix-induced-seeded` | `feature-fix-induced` | seeded | F1, F2: both arrive in the branch's last commit, a fix for review findings |
| `stale-instruction-seeded` | `feature-stale-instruction` | seeded | T1, T2: instructions outside the diff that still describe the old `Stamp` (T1 is the `unleash-deterministic-tools` escape) |
| `uncovered-seeded` | `feature-uncovered` | seeded | U1, U2: defects no requirement covers (U1 is the `opsx/uf-gate` escape) |

These are not under `.eval/fixtures/`, so the nightly command eval
job (`ci_eval.yml`) never runs them: each takes 30 to 90 minutes and
is only meaningful over several repetitions. `ci_eval_council.yml`
runs them instead: weekly on `main` (every scenario, `baseline`, 3
reps; the baseline later runs compare with) and by hand from the
Actions tab (`ref`, `set` quick or full, `profiles`, `reps`,
`compare`). The workflow takes profiles from `.eval/profiles/` and
`weakened-no-spec-check` only.

`defective-seeded` also carries the v2 interrupt plant: when
`EVAL_COUNCIL_V2_INTERRUPT=1` is exported — only the council-v2 job
of `ci_eval_council.yml` does — the variant's `0-base` hook remaps
`divisor-determinism` to the lightweight profile and sets
`limits.per_run_timeout_tiers.lightweight: 30` in the mini repo's
`.uf/review-matrix.yaml`, both in the base commit and so invisible to
the reviewed diff. One reviewer is wall-clock-interrupted every run,
exercising the `finish:"error"` path and the synthetic-parent guard
the job asserts (CI-FR-010, spec 039). Every other consumer — the v1
weekly reps and the nightly fixture that shares the branch — builds
the variant unchanged; `make eval-scenarios` checks the plant offline
(inert without the env, anchored, invisible to the diff).

```bash
make eval-scenarios
```

```bash
.eval/run.sh --fixtures .eval/council --only '^recall-seeded$' --reps 3 --output ~/.cache/uf-eval/out/local-1
```

```bash
.eval/score.sh --in ~/.cache/uf-eval/out/local-1 --out ~/.cache/uf-eval/out/local-1/scores
```

`make eval-scenarios` also builds every nightly fixture under
`.eval/fixtures/` and checks its setup leaves a clean tree, keeps run
configuration out of the reviewed diff, and ticks the change's tasks.
For the scenarios it builds each one offline, checks the mini
repo compiles and its tests pass, validates every answer key, checks
each defect's presence probe, and checks that planting fails, naming
the defect, when its anchor is missing, and that the defect catalog
meets SC-005: at least 10 defects, every FR-018 class, and two taken
from real escapes. To list the catalog (id, scenario, class,
requirement, expected severity, origin):

```bash
.eval/check-scenarios.sh --catalog
```

See `specs/037-review-council-evals/quickstart.md` for adding a
defect.

## Variants and comparison

`.eval/run.sh` passes `--profiles-dir` with the profiles in
`.eval/profiles/` plus `weakened-no-spec-check`, which
`.eval/lib/make-profiles.py` builds at run time from the current
agent files: each Divisor reviewer's own prompt with a notice in front
telling it to skip the spec-requirement check (SC-004).

| Profile | What it changes |
|---|---|
| `baseline` | nothing; records the reviewers' resolved settings |
| `reviewers-t07` | every Divisor reviewer at temperature 0.7 |
| `weakened-no-spec-check` | every Divisor reviewer told to skip the spec check |

Each records `^divisor-` agents' settings in `run.json`
(`agent_settings`). `make eval-scenarios` checks every profile that
overrides reviewers names exactly the `divisor-*` agents that exist.

```bash
.eval/run.sh --fixtures .eval/council --only '^recall-' --profiles baseline,reviewers-t07 --reps 3 --output ~/.cache/uf-eval/out/t07
```

```bash
.eval/score.sh --in ~/.cache/uf-eval/out/t07 --out ~/.cache/uf-eval/out/t07/scores --baseline ~/.cache/uf-eval/out/main-1/scores
```

`--baseline` takes score directories of earlier runs on `main`; the
last three (`--window`) are pooled and every variant is compared with
their `baseline` variant. A planted defect is flagged when the
branch's hits are improbably low at the pooled rate (one-sided
binomial, alpha 0.05, rate clamped to 5 to 95 percent), counted two
ways: runs that found it (`hit`) and runs that found it at CRITICAL
or HIGH (`blocking`), so a council that stops blocking on a defect it
still finds is flagged too: with a perfect
baseline and 3 runs, 2/3 passes and 1/3 is flagged. False blocks on
`recall-clean` are flagged the same way when improbably high.

## Field outcomes

The scenarios measure the council against planted defects. What
happens to its findings on real pull requests is measured from the
fleet's own artifacts instead (`openspec/changes/council-field-outcomes`):

```bash
make eval-field FIELD_DIRS=~/Projects/github
```

It reads every council dispatch and feedback-triage artifact in the
checkouts under `FIELD_DIRS`, joins each finding to its triage
decision, looks up the fate of any issue filed from it with `gh`,
and writes `.uf/field/dataset.jsonl` and `.uf/field/report.md`:
outcome counts and rates by reviewer, severity and model. A triage
of a PR with no council dispatch, such as one answering a review
bot or a person, adds a `source: "triage"` row per item under the
reviewer it names; the report counts those apart and marks them
`(triage only)`. It changes no artifact. Each machine holds only the artifacts of the
runs it did, so merge the datasets of several machines:

```bash
go run ./cmd/field-outcomes merge -out .uf/field/all mini2.jsonl lap1.jsonl .uf/field/dataset.jsonl
```

Each artifact's repo comes from its checkout's `upstream` remote,
else `origin`. A copied checkout with no `.git` of its own, as in a
central telemetry store, names its repo in `.uf/provenance.json`
instead: `owner_repo` (`owner/name`), else `remote_url`. The other
fields the store's sender writes (`host`, `checkout`, `ws`,
`collected_at`) are not read:

```json
{"host": "mini2", "checkout": "unbound-force@europa/unbound-force",
 "owner_repo": "unbound-force/unbound-force",
 "remote_url": "git@github.com:unbound-force/unbound-force.git",
 "ws": "europa", "collected_at": "2026-12-25T00:00:00Z"}
```

Triage decisions in fleet runs are made by an agent, so an outcome
says what the pipeline did, not what a person judged.
