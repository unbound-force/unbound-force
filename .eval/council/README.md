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

These are not under `.eval/fixtures/`, so the nightly command eval
job (`ci_eval.yml`) never runs them: each takes 30 to 90 minutes and
is only meaningful over several repetitions.

```bash
make eval-scenarios
```

```bash
.eval/run.sh --fixtures .eval/council --only '^recall-seeded$' --reps 3 --output ~/.cache/uf-eval/out/local-1
```

```bash
.eval/score.sh --in ~/.cache/uf-eval/out/local-1 --out ~/.cache/uf-eval/out/local-1/scores
```

`make eval-scenarios` builds every scenario offline, checks the mini
repo compiles and its tests pass, validates every answer key, checks
each defect's presence probe, and checks that planting fails, naming
the defect, when its anchor is missing. See
`specs/037-review-council-evals/quickstart.md` for adding a defect.
