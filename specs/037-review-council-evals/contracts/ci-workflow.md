# Contract: `ci_eval_council.yml` (this repository)

New workflow, separate from `ci_eval.yml` (FR-025). Report-only:
no job in it is a required check (FR-024).

## Triggers

- `workflow_dispatch` with the inputs below (FR-022).
- `schedule`: weekly, full set, `ref: main`, profile `baseline`,
  3 reps; its `scores` artifact is the baseline source (FR-023).

## Inputs (validated in the first job before use)

| Input | Type | Default | Validation |
|---|---|---|---|
| `ref` | string | `main` | `^[A-Za-z0-9._/-]{1,200}$`, must resolve with `git rev-parse --verify` |
| `set` | choice | `quick` | `quick` or `full` |
| `profiles` | string | `baseline` | comma list, each `^[a-z0-9-]{1,40}$` and an existing profile file |
| `reps` | number | 3 | integer 1 to 10 |
| `compare` | boolean | true | compare with the last W scheduled runs on `main` |

Inputs reach shell steps only through `env:`, never by
`${{ }}` interpolation inside `run:` (Principle V).

## Jobs

1. `plan`: validates inputs, lists scenarios for the set
   (`quick`: `recall-seeded`, `recall-clean`; `full`: every
   directory under `.eval/council/`), emits the matrix
   scenario x profile x rep.
2. `run` (matrix, `max-parallel: 6`, `timeout-minutes: 120`):
   one driver invocation per entry with `--reps 1 --rep-index K`
   (fixed port, R3); uploads `run-<scenario>-<profile>-<K>`.
3. `score`: downloads every `run-*` artifact and, when `compare`
   is true, the `scores` artifacts of the last W successful
   scheduled runs; runs the driver's `score` command; writes
   `report.md` to the job summary; uploads `scores`.

## Permissions and secrets

- `contents: read`, `actions: read` (baseline download).
- `OPENCODE_CONFIG_CONTENT` secret, read only in `run`, handled as
  `ci_eval.yml` does (key extracted, variable unset before the
  driver).
- Actions pinned by commit SHA.
