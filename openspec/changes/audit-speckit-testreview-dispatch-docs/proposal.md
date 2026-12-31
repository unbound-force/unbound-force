<!-- `originating_issue: 756` is set in .openspec.yaml so
     /uf.finale emits `Closes #756` in the PR body. -->

## Why

The dispatch data-flow documentation was corrected in four
dispatch-driving commands during `fix-triage-issue-dispatch-docs`
(`/uf.triage-issue`, `/uf.review-council`, `/uf.address-feedback`,
`/uf.review-pr`):

- `dispatch_review_runs` returns a **counts-only** summary; findings
  and proposals never reach the model from it
- consolidated data arrives via the single sanctioned **no-provenance**
  `consolidate_dispatch` retrieval call
- lesson proposals carry the validated `{agent, information, tag,
  category}` shape (no `reference` field)

`speckit.testreview.md` was verified out of scope for that change only
because it does not consume the `proposals` array. Its remaining
dispatch data-flow prose has not been audited against the same
output-contract corrections, leaving documentation that may instruct
callers to read arrays the tool does not return (or to treat pending
submissions as visible to the model).

## What Changes

1. **Audit `.opencode/commands/speckit.testreview.md`** against the
   dispatch output contract established by `fix-triage-issue-dispatch-docs`:
   every `dispatch_review_runs` reference, every `consolidate_dispatch`
   reference (provenance vs no-provenance, exactly-once, placement),
   every findings/proposals consumption claim.
2. **Apply corrections** wherever the prose contradicts the contract
   (counts-only return, no-provenance retrieval, exactly-once scope),
   mirroring the corrections already applied to the other four
   commands.
3. **Scaffold mirror sync** if the command is mirrored, plus any
   pinning test that validates the command's dispatch prose.
4. **No behavior changes** — documentation only; any code defect the
   audit uncovers gets its own issue.

## Impact

- `.opencode/commands/speckit.testreview.md` (docs corrections)
- `internal/scaffold/assets/opencode/commands/speckit.testreview.md`
  (mirror, if tracked and drifted)
- Instruction-lint passes on the corrected prose
