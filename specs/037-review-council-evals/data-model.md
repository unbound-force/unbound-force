# Data Model: Review Council Evals

**Feature**: 037-review-council-evals

## Entities

### Planted defect (answer-key entry)

| Field | Type | Rule |
|---|---|---|
| `id` | string | Unique in the answer key; `^[A-Z][A-Z0-9-]*$` |
| `summary` | string | One line, required |
| `requirement` | string | Requirement id it breaks, or `none` (FR-017) |
| `class` | enum | `missing-implementation`, `broken-contract`, `weakened-test`, `stale-instruction`, `fix-induced`, `uncovered`, `security`, `gatekeeping` (FR-018) |
| `expected_severity` | enum | `CRITICAL`, `HIGH`, `MEDIUM`, `LOW` |
| `origin` | string | `invented`, or `escape:<branch>` with the branch name |
| `file` | regex | Matches the finding's file path |
| `all` | regex[] | Non-empty; every entry must match the finding's text |
| `present` | object | Presence probe: `{ file: path, pattern: regex }`; true while the defect is in the code (R6) |

Validation: patterns must compile; `present.file` must exist in
the built scenario and its pattern must match there (FR-019 is
enforced by the planting step and re-checked by this probe).

### Answer key

| Field | Type | Rule |
|---|---|---|
| `scenario` | string | Fixture name it belongs to |
| `kind` | enum | `seeded` or `clean` |
| `defects` | Planted defect[] | Non-empty for `seeded`; empty for `clean` |
| `findings_source` | object | Where findings come from: `{ artifacts: glob, path: "payload.findings" }` (R1) |

### Variant

An eval-infra profile (`profiles/<name>.json`): `description`,
`config_override` (opencode config, including
`agent.<name>.{temperature,model}`), plus `record_agents`: the
agent-name pattern whose resolved settings are recorded (FR-009).
A branch is a variant implicitly: its name is the run's
`git_branch`.

### Run

Existing driver run record, extended:

| Field | Type | Note |
|---|---|---|
| `rep` | int | 1-based repetition index (FR-001) |
| `agent_settings` | JSON | Resolved settings per recorded agent; model per reviewer session (FR-009) |
| `rounds` | Round[] | From depth-0 `consolidate_dispatch` calls (FR-013) |
| `collected` | string[] | Paths of artifacts copied out of the workdir |
| `probes` | map id to bool | Presence probe results at the end of the run |
| `validity` | enum | `valid`, `excluded:<reason>` (FR-007) |

### Round

| Field | Type |
|---|---|
| `index` | int, 1-based |
| `correlation_id` | string |
| `verdict` | string |
| `run_counts` | object (total, success, failed, ...) |
| `findings` | Finding[] (complete, from the artifact) |
| `source` | `artifact` or `submissions` (fallback, R1) |

### Run score

| Field | Type | Note |
|---|---|---|
| `hits` | map defect id to severity | Round one, highest severity |
| `unmatched` | Finding[] | Round one |
| `false_block` | bool | Clean scenarios: any CRITICAL or HIGH |
| `loop` | object | `rounds`, `findings_per_round`, `reraised`, `dropped[]`, `final_verdict`, `complete` (FR-013 to FR-015) |

### Variant score (aggregate)

Per variant and scenario: `runs_used`, `runs_excluded[]` with
reasons, per-defect `hits/runs` and severity list, `recall`,
`blocking_recall`, `union2_recall`, `false_block_rate`,
`findings_per_run`, `failed_reviewer_runs`, `cost_usd`,
`duration_s`, `identical_across_reps` (flag, R2). Across variants:
`cross_union_recall` per pair (FR-010).

### Baseline and comparison

Baseline: the variant scores of the last W scheduled runs on
`main`, pooled per defect (`hits`, `runs`). Comparison output per
defect and per clean scenario: `baseline_rate`, `branch_hits`,
`branch_runs`, `p_value`, `flag` (`regression`, `none`) (FR-011,
FR-012).

## State: a run's validity

```text
started -> setup failed            -> excluded:setup
        -> no trajectory           -> excluded:no-trajectory
        -> no round one            -> excluded:no-first-round
        -> round one, then timeout -> valid (loop incomplete)
        -> validity checks failed  -> excluded:validity
        -> completed               -> valid
```

`recall-1`'s `default-t0.7/recall-seeded/rep3` (timed out after
its rounds) is `valid` with an incomplete loop under this model;
the experiment excluded it.
