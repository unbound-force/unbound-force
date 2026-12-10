## Context

`/uf.review-pr` posts findings inline (top 15) and returns nothing
machine-readable. Its re-review evaluator (`resolve_review_mode`,
feedback-loop-scope) and Step 8a duplicate check
(`assess_prior_review_staleness`) find prior findings by reading the
prior review's inline comments for a `**SEVERITY` marker.

## Decisions

### D1. The marker is the id's only carrier

A finding's id lives in a hidden `<!-- uf-finding:<id> -->` marker
at the end of its body entry header (or of its inline comment).
GitHub hides HTML comments, so the marker costs the reader nothing,
and it survives in the review body the API returns. The marker sits
at the end of the line: at the start of a list item it would open an
HTML block and swallow the bold severity.

### D2. The renderer owns the format, the parser is its inverse

`render_review_findings` writes each entry as

    1. **HIGH** `path:line` — title <!-- uf-finding:UF-3 -->
       - **Change:** ...
       - **Check:** ...

and `extractBodyFindings` reads that header line back. The title is
collapsed to one line and every `<!--` / `-->` is stripped from
finding text, so text cannot forge or close a marker. A marker on a
line that is not a rendered header still yields its id, with
`UNKNOWN` severity (which counts as HIGH): an id is never dropped.

### D3. Marked findings are tracked at every severity

Unmarked inline comments keep the old rule (CRITICAL, HIGH, and
unlabelled only). A marked finding is listed whatever its severity,
because the caller quotes every id to the fix agent and expects each
one reported RESOLVED or OPEN. An OPEN MEDIUM or LOW finding keeps
its id but does not change the light-check verdict.

### D4. Ids never repeat within a PR

New ids are `UF-<n>`, numbered above both the prior review's ids and
`finding_id_floor`, the highest `UF-<n>` in any of the viewer's
reviews or their comments on the PR. Without the floor, an id
resolved two rounds ago could be handed to a new finding.
`resolve_review_mode` computes the floor because it already reads
every review and comment.

### D5. Matching is judgment, assignment is mechanism

Deciding that a council finding is the same problem as a prior one
is judgment and stays in the command. The tool only accepts an id
that is a prior id, rejects one that two findings share, assigns the
rest, and computes `resolved` as the prior ids no current finding
carries. In both modes the command checks every prior id against the
head code and keeps each OPEN one as a current finding with its id,
so `resolved` is exactly the RESOLVED ids, never an id the council
merely did not repeat.

### D6. Prior findings in full mode

`resolve_review_mode` used to return `prior_findings: []` in full
mode. It now returns them whenever a prior review exists, so a full
council round can carry ids over too. The command only verifies them
in the light check, so full-mode behaviour is otherwise unchanged.

### D7. The result file is written by a tool, on every exit

`write_review_result` validates the document (a posted review needs
its event and id; nothing posted means no id; ids are unique; a
resolved id is not a current finding), resolves a relative path
against the project root, and writes through a temporary sibling and
a rename so a reader never sees a partial file. The command calls it
on every exit when `--result` is set, a STOP included, with null for
what is not known yet. An unposted result carries no findings: the
id floor is read back from posted reviews, so an id in an unposted
result could be handed out again.

## Coverage Strategy

Unit tests in `.opencode/test/review-pr-headless.test.ts`: rendering
and ordering, id carry-over and the floor, forged-marker stripping,
the parse round trip, body findings through `decideReviewMode` (light
and full) and `assessPriorReviewStaleness`, the writer's atomic write
and failure cleanup, and both tools' validation through the
registered surface. Existing tests are updated for the wider
prior-finding shape and the tool inventory.
