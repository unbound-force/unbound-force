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
OUT/<profile>/<fixture>/rep<K>/
  trajectories/<run_id>.json   # existing
  assertions.json              # existing
  collected/                   # files from findings_source.artifacts (R1)
  run.json                     # run record incl. rep, agent_settings, rounds, probes, validity
```

A fixture opts in to scoring by holding `answer-key.yaml`
(schema: `answer-key.schema.json`). Without it, nothing changes.

## Score command

```text
bun run score --in DIR [--in DIR ...] --out DIR
              [--baseline DIR ...] [--window 3] [--alpha 0.05]
              [--clamp 0.05,0.95]
```

- `--in`: one or more run trees (the layout above), merged; lets
  CI matrix outputs be scored together and stored runs be
  re-scored (FR-006).
- `--baseline`: score directories of earlier scheduled runs; the
  last `--window` are pooled (R5, R7).
- Writes `DIR/scores.json` (`score-report.schema.json`) and
  `DIR/report.md` (job-summary Markdown).
- Exit code 0 whatever the scores (report-only, FR-024); 2 on
  invalid input (unreadable key, schema violation).

## Import of `recall-1`

`bun run score --in ~/.cache/uf-eval/out/recall-1 --import-legacy`
reads the experiment's `<arm>/<fixture>/rep<N>` layout (no
`collected/`, so round findings fall back to reviewer submissions,
marked `source: submissions`). Used once for SC-001, then removed.
