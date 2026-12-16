## Why

`/uf.review-pr` is meant to run headless as an approval gate before
auto-merge: a caller (a downstream consumer is the first) runs it on a bot-authored
PR, reads what was decided, and turns any requested changes into an
instruction for a fix agent. Three things stop that today:

- Findings are posted as inline comments, top 15 only. A fix agent
  that reads only the review body sees the overflow and nothing else.
- Nothing machine-readable comes out. The caller has to scrape the
  posted review to learn the verdict and the findings.
- Findings have no identity. A re-review cannot say which earlier
  finding is fixed, and the caller cannot quote one finding to the
  fix agent and check it later.

And once findings move into the body, the re-review evaluator breaks:
`resolve_review_mode` and `assess_prior_review_staleness` read prior
findings only from inline comments, so a body-only review leaves the
light check nothing to verify.

## What Changes

- `--body-only`: every finding, advisories included, goes in the
  review body as a numbered entry (severity, `file:line`, the
  problem, the change wanted, how to check it) with a hidden
  `<!-- uf-finding:<id> -->` marker. No inline comments.
- Stable finding ids: a new `render_review_findings` tool assigns
  `UF-<n>` ids, keeps a prior finding's id when the command carries
  it over, never reuses an id an earlier round gave out, and lists
  the prior ids no current finding carries as resolved.
- `resolve_review_mode` and `assess_prior_review_staleness` read the
  body markers (and markers on inline comments) as prior findings,
  every severity, and `resolve_review_mode` returns prior findings
  in full mode too so the council's findings can keep their ids.
- `--result <path>`: a new `write_review_result` tool writes the
  verdict, event, posted flag, review id and URL, head SHA, mode,
  findings, and resolved ids as JSON, on every exit, posted or not.

Unchanged: the human-confirmation gates, the verdict mapping, and the
review voice packs.

## Capabilities

### New Capabilities

- `review-pr-headless` — body-only findings, stable finding ids,
  prior findings from the body, and the result file (RPH-FR-001 to
  RPH-FR-004).

### Modified Capabilities

- None. `review-pr-re-review` (RPR-FR-001 to RPR-FR-003) keeps its
  eligibility rules; this change only widens where prior findings
  come from.

## Impact

- `.opencode/plugins/review-dispatch/index.ts` and its scaffold
  mirror: body-marker parsing, two new tools.
- `.opencode/commands/uf.review-pr.md` and its scaffold mirror.
- `.opencode/test/`: new `review-pr-headless.test.ts`; updated
  prior-finding shapes and tool inventories.
