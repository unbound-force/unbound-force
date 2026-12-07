# Contract: eval-infra driver additions

Additive to `run-eval.ts` (eval-infra). Existing options and
outputs keep their meaning.

## Run options

| Option | Default | Meaning |
|---|---|---|
| `--reps N` | 1 | Run each selected fixture N times per profile, sequentially (FR-001) |
| `--rep-index K` | 1 | Index of the first rep; CI matrix jobs pass `--reps 1 --rep-index K` (R3) |
| `--profiles a,b` | existing | Variants; a profile may carry `record_agents` (FR-008, FR-009) |
| `--profiles-dir DIR` | driver's `profiles/` | Where profiles are looked up first, so a consuming repo keeps its own variants (`.eval/profiles/`) |

Output layout under `--output OUT`:

```text
OUT/trajectories/<fixture>-<run_id>.json   # existing location, unchanged
OUT/<profile>/<fixture>/rep<K>/
  run.json          # run record: rep, exit status, cost, duration, assertion
                    # results, git SHA and branch, trajectory path (relative)
  answer-key.yaml   # snapshot of the fixture's key, when it has one
```

Round findings are read from the trajectory (research R1), so
nothing is collected from the workdir. Presence probes (US3) are
evaluated before cleanup and added to run.json in the US3 change.

A fixture opts in to scoring by holding `answer-key.yaml`
(schema: `answer-key.schema.json`). Without it, nothing changes.

## Score command

```text
bun run score --in DIR [--in DIR ...] --out DIR [--fixtures DIR]
              [--git-sha SHA] [--git-branch NAME] [--import-legacy]
              [--baseline DIR ...] [--window 3] [--alpha 0.05]
              [--clamp 0.05,0.95] [--baseline-variant baseline]
                                       # comparison options: US2
```

- `--in`: one or more run trees (the layout above), merged; lets
  CI matrix outputs be scored together and stored runs be
  re-scored (FR-006).
- `--fixtures`: answer keys found there win over the snapshots
  stored with runs, so a corrected key re-scores old runs.
- `--baseline`: score directories of earlier scheduled runs; the
  last `--window` by `produced_at` are pooled (R5, R7), taking the
  `--baseline-variant` runs in them. Every variant of the scored run
  is compared with that pool.
- Writes `DIR/scores.json` (`score-report.schema.json`) and
  `DIR/report.md` (job-summary Markdown).
- Exit code 0 whatever the scores (report-only, FR-024); 2 on
  invalid input (unreadable key, schema violation).

## Import of `recall-1`

`bun run score --in ~/.cache/uf-eval/out/recall-1 --import-legacy --fixtures DIR`
reads the experiment's `<arm>/<fixture>/rep<N>` layout. Its
trajectories hold the complete dispatch metadata, so it is scored
like any run; the golden test also checks the experiment's own
truncated reading (SC-001).

## Key check command

```text
bun run check-key --key FILE [--workdir DIR] [--probes SEEDED-KEY]
```

Validates a key. With `--workdir`, every presence probe of a seeded
key must match there; for a clean key, none of `--probes`'s defects
may. Exit 0, 1 when a probe disagrees, 2 on invalid input. Used by
this repository's `.eval/check-scenarios.sh`.
