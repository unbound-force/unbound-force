## Why

Severity says how bad a finding would be if it is real. It does
not say whether the finding is worth acting on, and below HIGH it
predicts action no better than chance. The fleet field-outcomes
report of 2026-12-27 (4,750 findings on 433 PRs, 907 triaged)
shows:

- CRITICAL findings were acted on 6/6 and HIGH 75/90 (83%), but
  MEDIUM 95/312 (30%) and LOW 155/499 (31%). MEDIUM and LOW
  hold 87% of all findings and are indistinguishable.
- Among MEDIUM and LOW findings the reviewer predicts far more
  than severity: divisor-pr 40/50 (80%), divisor-techwriter 43/54
  (79%), divisor-testing 14/141 (9%), divisor-gaze-testing 8/109
  (7%).
- Triage almost never says no: 6 of 907 findings were declined.
  `/uf.address-feedback` sends every MEDIUM or LOW finding "worth
  tracking" to an issue, and nothing records why one is worth it.
  Feedback triage filed 620 issues; 376 are still open.

A reviewer knows the context severity leaves out: how likely the
defect is real, where the code sits, what a fix costs, and what
waiting costs. Asking it for an explicit action verdict, a reason
and an effort estimate turns that judgment into a field that
triage can act on and field-outcomes can score. Severity stays as
it is: it remains the right signal for CRITICAL and HIGH, and its
definitions are a governance gate.

## What Changes

- Every council finding carries `action` (`act-now`, `defer` or
  `dont-act`), a one-line `value_reason` and an `effort` (`S`,
  `M` or `L`). `submit_review_findings` requires them; a
  CRITICAL finding must be `act-now`, and a HIGH finding may not
  be `dont-act`.
- A new convention pack, `action.md`, defines the three verdicts
  and the effort sizes. `severity.md` is not touched.
- The review-dispatch schema gains a minor version, 1.1.0, with
  the three fields optional so 1.0.0 artifacts stay valid;
  field-outcomes reads both versions.
- Duplicate findings merge to the most urgent action and the
  largest effort.
- `/uf.review-pr` shows the verdict under each finding.
- `/uf.address-feedback` routes MEDIUM and LOW findings by the
  verdict instead of "worth tracking": `act-now` and `defer`
  become filed issues, `dont-act` gets a reply that gives the
  reason. CRITICAL and HIGH routing is unchanged.
- `file_feedback_issue` writes a hidden, machine-readable finding
  marker into each issue body (PR, severity, reviewer, file,
  action, effort), built by the tool, not by the agent, and can
  add a configured label (off by default), so an issue consumer
  can filter filed issues.
- field-outcomes records each finding's action and effort and
  reports acted-on rates by action, per reviewer, as a
  calibration table.

Out of scope: changing severity definitions, the merge verdict
(`computeVerdict` stays severity-based), which findings may be
fixed inside the PR, and eval answer keys (a later change can add
an expected action once the field data shows the verdict is
calibrated).

## Capabilities

### New Capabilities

- `finding-action-verdict`: the verdict, reason and effort on
  each council finding, from the reviewer through the dispatch
  artifact, PR review, feedback triage and filed issue.

### Modified Capabilities

- `council-field-outcomes`: rows carry action and effort; the
  report adds a by-action group and a per-reviewer calibration
  table.

## Impact

- `.opencode/plugins/review-dispatch/index.ts` (response
  contract, finding schemas, dedupe, review-pr rendering and
  result JSON) and its scaffold mirror.
- `schemas/review-dispatch/v1.1.0.schema.json` (new), its
  README, samples and the uf-schemas mirror.
- `.opencode/uf/packs/action.md` (new) and its scaffold mirror;
  the Divisor agents' Output Format blocks and their mirrors.
- `.opencode/commands/uf.address-feedback.md`,
  `.opencode/commands/uf.review-pr.md`,
  `.opencode/lib/feedback-replies.ts` and their mirrors.
- `internal/fieldoutcomes` and its tests.
- No change to `.opencode/uf/packs/severity.md`, coverage
  thresholds, CI flags or the merge verdict.
