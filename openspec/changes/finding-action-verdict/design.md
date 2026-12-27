## Context

- Reviewers submit findings through `submit_review_findings`;
  the binding contract is `RESPONSE_CONTRACT` in
  `.opencode/plugins/review-dispatch/index.ts`, not the agent
  files. `RunFindingSchema` and `ConsolidatedFindingSchema` are
  strict, and so are `runFinding` and `consolidatedFinding` in
  `schemas/review-dispatch/v1.0.0.schema.json`
  (`additionalProperties: false`).
- `deduplicateFindings` keys on file and root cause and keeps the
  higher severity. `computeVerdict` and `runVerdict` use severity
  only.
- `/uf.review-pr` renders findings through `renderReviewFindings`;
  prior-finding parsing reads only the marker line
  (`**SEV** \`path:line\` — title <!-- uf-finding:UF-n -->`).
- `/uf.address-feedback` §2.5 sends CRITICAL and HIGH to the
  authority matrix and MEDIUM or LOW to `FILE` "if worth
  tracking", otherwise `REPLY`. Issues are filed with
  `file_feedback_issue`, whose body the command composes.
- field-outcomes loads only review-dispatch 1.0.0 and skips other
  versions as `SkipVersion`.
- Severity definitions live in `.opencode/uf/packs/severity.md`,
  which AGENTS.md lists under Gatekeeping.

## Goals

- Every new finding states what to do about it, why, and roughly
  what it costs.
- Triage routes MEDIUM and LOW findings by that statement, so
  "don't act" becomes a real, recorded answer.
- The field data can show whether each reviewer's verdicts mean
  anything.

## Non-Goals

- Changing severity, its definitions, or the auto-fix policy.
- Changing the merge verdict or what may be fixed inside a PR.
- Scoring the verdict in council evals.

## Decisions

### D1: Three verdicts, a reason and an effort

`action` is `act-now` (fix in this PR or before the next
release), `defer` (worth fixing, not now) or `dont-act` (the cost
exceeds the value in this context). `value_reason` is one line,
at most 200 characters, naming the context that decided it.
`effort` is `S` (under an hour, one place), `M` (a few files or a
test) or `L` (a design change or many call sites). The rubric and
examples live in a new pack, `.opencode/uf/packs/action.md`, so
severity.md stays untouched.

### D2: Severity floors

A CRITICAL finding MUST be `act-now`; a HIGH finding MUST NOT be
`dont-act`. The submit tool enforces both with a schema
refinement and rejects the submission through the existing
partition path, so a reviewer cannot use the verdict to bury a
serious finding.

### D3: Required in the tool, optional in the artifact

The submit tool's input requires all three fields. The artifact
schema makes them optional so artifacts from older plugins and
runs stay valid.

### D4: A minor schema version

The new fields go in `schemas/review-dispatch/v1.1.0.schema.json`
rather than an in-place 1.0.0 edit: 1.0.0 is strict, so artifacts
carrying the fields would fail every 1.0.0 reader in the fleet.
The plugin emits 1.1.0; field-outcomes and the uf-schemas mirror
accept both. 1.0.0 stays for historical reads, as feedback-triage
keeps v1.0.0.

### D5: Merging duplicates

When `deduplicateFindings` merges findings, the kept finding takes
the most urgent action (`act-now` over `defer` over `dont-act`)
and the largest effort; `value_reason` comes from the finding
whose action won.

### D6: Rendering in review-pr

The verdict renders as a bullet after the existing Change and
Check bullets, `- Action: defer (S): <reason>`, and the result
JSON's finding gains the same three fields. The marker line does
not change, so prior-finding parsing keeps working.

### D7: Triage routing

For MEDIUM and LOW findings, §2.5's "worth tracking" test is
replaced by the verdict: `act-now` and `defer` go to `FILE`,
`dont-act` goes to `REPLY` and the reply gives `value_reason`.
A finding with no verdict (older reviews, other bots) keeps the
current rule. CRITICAL and HIGH routing does not change. The
verdict is read from the review comment's Action bullet.

### D8: Filed-issue marker and label

`file_feedback_issue` gains optional inputs for severity,
reviewer, file, action and effort, and appends
`<!-- uf-finding: {"pr":N,"severity":"…","reviewer":"…",
"file":"…","action":"…","effort":"…"} -->` to the body itself.
The command passes the values; it does not write the marker. A
label from `.uf/config.yaml` (`feedback.issue_label`, unset by
default) is added when set. The marker names no tool.

### D9: Calibration in field-outcomes

Rows gain `action` and `effort` when the finding has them. The
report adds a "By action" group and a per-reviewer table of
acted-on rates for `act-now`, `defer` and `dont-act`, and counts
`dont-act` findings later fixed. A reviewer's verdict is useful
when its `act-now` rate is clearly above its `dont-act` rate.

## Risks / Trade-offs

- **Reviewers lean to `act-now`.** The calibration table shows
  it per reviewer; the pack's examples include `dont-act` cases.
- **Agents grade agents.** Triage is often an agent, so acted-on
  partly measures agreement. The `dont-act later fixed` count
  and fix reverts are the longer-term check.
- **Prompt length.** Three fields add tokens to every finding;
  the reason is capped at 200 characters.
- **Mixed fleet.** Until every checkout runs the new plugin, some
  artifacts are 1.0.0; the report counts findings without a
  verdict separately.

## Migration Plan

1. Land the pack, schema 1.1.0, plugin contract and rendering,
   with mirrors and tests.
2. Land the triage routing and issue marker in the same change;
   findings without a verdict keep today's rule.
3. Roll out with the next toolkit release.
4. After two weeks of field data, read the calibration table
   before any change that lets the verdict drive more (eval
   answer keys, in-PR fixes, batch filters).
5. Rollback: the fields are optional in the artifact and the
   triage rule falls back when they are absent, so reverting the
   plugin contract is enough.
