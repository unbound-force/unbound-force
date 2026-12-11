# Quickstart: Review Council Evals

How a maintainer uses the suite once it is built.

## Check a council change on a branch (CI)

1. Push the branch.
2. Actions, "Council Evals", Run workflow: `ref` = the branch,
   `set` = `quick`, `profiles` = `baseline`, `reps` = 3,
   `compare` = on.
3. In about 1 to 1.5 hours the job summary shows, per scenario:
   per-defect hits with severities, recall, blocking recall,
   false-block rate, findings per run, cost, excluded runs, and
   a comparison column against the last three weekly runs on
   `main`, with regressions flagged.

## Compare two settings

Add a profile to `.eval/profiles/` (the workflow takes only
these and `weakened-no-spec-check`; a local run also finds
eval-infra's `profiles/`) that sets, for example, every reviewer's temperature
(`reviewers-t07.json` does this for all twelve):

```json
{
  "description": "Divisor reviewers at temperature 0.7",
  "config_override": {
    "agent": {
      "divisor-adversary": { "temperature": 0.7 },
      "divisor-guard": { "temperature": 0.7 }
    }
  },
  "record_agents": "^divisor-"
}
```

Run the workflow with `profiles` = `baseline,reviewers-t07`. The
summary puts both variants side by side, with the recall of one
run from each combined.

## Run locally

```bash
make eval-deps
```

```bash
.eval/run.sh --fixtures .eval/council --only '^recall-seeded$' --reps 3 --output ~/.cache/uf-eval/out/local-1
```

```bash
.eval/score.sh --in ~/.cache/uf-eval/out/local-1 --out ~/.cache/uf-eval/out/local-1/scores
```

## Add a planted defect

1. Plant it in the scenario's mini repo step hook
   (`.eval/lib/mini-repo/<variant>/<step>/.hook.sh`) with an
   anchored edit that fails, naming the defect, when its target
   text is missing. Text the feature should have updated but
   left stale belongs in a `0-base` step, which is committed to
   the base rather than the feature branch.
2. Add its entry to the scenario's `answer-key.yaml`: id, summary,
   requirement (or `none`), class, expected severity, origin,
   file and text patterns, and the presence probe.
3. Run the offline scenario check:

   ```bash
   make eval-scenarios
   ```

   It builds every scenario, checks the Go module builds and its
   tests pass, validates every answer key, and checks every
   presence probe is true on seeded scenarios and false on clean
   ones, and that planting fails, naming the defect, when its
   anchor is missing (one defect per scenario: a new scenario
   needs an `anchor_case` line and a matching case in
   `.eval/check-scenarios.sh` that removes that anchor). On a full run it also checks the catalog meets SC-005;
   `.eval/check-scenarios.sh --catalog` lists every defect.
4. Re-score stored runs to see how the key reads old findings,
   with no new council runs:

   ```bash
   .eval/score.sh --in ~/.cache/uf-eval/out/local-1 --out ~/.cache/uf-eval/out/rescore
   ```
