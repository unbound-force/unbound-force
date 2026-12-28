## Context

See `proposal.md`. This builds on `council-field-outcomes`, whose
D1 chose artifacts over GitHub comments because comment formats
varied between runs. That still holds for the findings
themselves. This change reads comments only to answer two narrow
questions the artifacts cannot: was a finding posted, and how was
its thread answered. It reads diffs to answer a third: did its
lines change.

Row fields already available: `repo`, `pr`, `head_sha` (the head
the council reviewed), `severity`, `file`, `line` (0 for a
file-level finding), `description`, `dispatched`.

Sample of 2026-12-27, 19 PRs drawn at random from untriaged and
unmatched findings (11 in the operator's repos, 8 in another
org's), 317 findings:

| Group | Findings | Not posted | Posted, no reply | Replied |
|---|---|---|---|---|
| Own repos, unmatched | 64 | 47 | 15 | 2 |
| Own repos, untriaged | 70 | 42 | 28 | 0 |
| Other org, untriaged | 183 | 125 | 20 | 38 |

Of the 38 replies, 11 open with "Addressed" (9 naming a commit)
and 27 are free-form answers from those repos' own authors.

## Goals / Non-Goals

### Goals
- Say, for each untriaged or unmatched finding, whether anyone
  could have triaged it (was it posted) and what GitHub shows
  happened to it.
- Measure each signal against triaged findings before the report
  leans on it.
- Keep outcome labels and rates exactly as they are.

### Non-Goals
- Inferring an outcome label. Evidence never sets `outcome`.
- Following a fix made after the PR closed. Only filed issues
  show that, and they already have a rule.
- Judging whether a change actually fixed the finding.

## Decisions

### D1: Evidence beside the outcome

A row gains an optional `evidence` object:

```json
{
  "posted": "inline",
  "comment_id": 4952148522,
  "review_id": 3640112233,
  "reply": {"form": "addressed", "commit": "33440da",
            "commit_in_pr": true},
  "diff": {"signal": "touched", "final_head": "9c1e..."}
}
```

`posted` is `inline`, `summary`, `no` or `unknown` (comments or
reviews not fetched); `inline` and `summary` both count as posted
(D2). A
reply of form `filed` carries `issue_repo` and `issue_number`.
`diff.signal` is `touched`, `file-touched`, `untouched` or
`unknown` with `reason`. Rows without `evidence` (old datasets,
runs without `-evidence`) merge and report as before; `Merge`
prefers a row that has evidence over one that does not, the way it
prefers a looked-up row over `lookup-failed`.

### D2: Posted state: inline, summary or not posted

**Inline.** Fetch the PR's review comments once
(`pulls/{n}/comments`). A root comment (no `in_reply_to_id`) is
the finding's when it has the same path, its `line` or
`original_line` is within 3 of the finding's (the join's
`lineWindow`), and its first 80 characters name the finding's
severity. When several fit, take the one whose body contains the
first 30 characters of the description, then the nearest line.
Each comment is used once per dispatch. Only comments by a
council account count (D7).

**Summary.** A finding with no fitting root is `posted: summary`
when its dispatch was posted as a review: fetch the PR's reviews
once (`pulls/{n}/reviews`), and take a review with a non-empty
body, posted by a council account (D7), whose `commit_id` is the
finding's reviewed head and which was submitted no earlier than
the dispatch and within 3 hours of it (the backfill's longest
run). When several fit, take the earliest. The row records the
review's id. The review's prose is not read: a summary that
names a finding only in passing, or groups several, still showed
the PR's author the whole review, and the operator decided
(2026-12-28) that this counts as posted.

**Not posted.** A finding with neither is `posted: no`: its
dispatch never reached GitHub, for example a local council run or
a round superseded before posting.

On 2026-12-28 three sample PRs had six dispatches, and each
dispatch's head matched exactly one council review submitted 2 to
9 minutes after it, one of them posted from the author's account.

The report splits `untriaged` into findings nobody was shown
(`no`) and findings shown but not triaged (`inline` or
`summary`), and shows `inline` and `summary` apart, since only an
inline finding has a thread to answer.

### D3: Reply forms

Only the first reply to the root is read, and only its opening:

| Form | Opening |
|---|---|
| `addressed` | `Addressed`, `Fixed` or `Done`, then a SHA (1) |
| `filed` | `Filed as`, `Tracked in` or `Tracking`, then `#N` (2) |
| `acknowledged` | `Acknowledged`, `Confirmed` or `Noted` |
| `declined` | `Declined`, `Rejected`, `Won't fix` |
| `other` | anything else, including other people's replies |

(1) 7 to 40 hex characters, within the first sentence.
(2) `#N` or a cross-repo `owner/repo#N`.

An `addressed` commit is checked against the PR's commits
(`pulls/{n}/commits`) and recorded as `commit_in_pr`. A rebase
after the reply rewrites the SHA it names: on the first live run,
96 of 206 addressed replies named a commit the PR no longer had,
42 of them on one rebased PR. So when the SHA is not among the
PR's commits, the tool looks the commit up (`commits/{sha}`, one
REST call, cached for good) and counts it in the PR when a PR
commit has the same message, recording that commit as
`rewritten_as`. A commit squashed or reworded by the rebase still
reads as outside the PR. A closed PR cached before messages were
kept is fetched again once. A `filed`
issue goes through the existing `IssueLookup` and its cache, so a
reply-filed issue costs no more than a triage-filed one. Free-form
replies stay `other`; this change does not try to read them.

### D4: Diff signal

For each PR, `pulls/{n}` gives the final head and whether it
merged. For each distinct (reviewed head, final head) pair,
`compare/{head}...{final}` gives changed files and patches. For a
finding:

- `touched`: a hunk's old-side range overlaps `line ± 3`, or the
  file was removed or renamed;
- `file-touched`: the file changed, but no hunk is near the line,
  or the finding is file-level (`line` 0);
- `untouched`: the file did not change;
- `unknown`: no file named, the reviewed head equals the final
  head and the PR is open, the compare omitted patches or was cut
  at 300 files, the head is gone (force-pushed and collected), or
  lookups stopped after a rate limit.

Comparing against the PR's final head, not its merge commit,
keeps base-branch changes out. A PR closed without merging still
gets a signal, and the row records `merged: false`.

### D5: Validation against triage

Evidence is computed for every finding, triaged ones included.
The report's "Evidence" section prints, for each signal value,
how many triaged findings had each outcome. The two rows that
matter:

- recall: share of `fixed-in-pr` findings that are `touched`, and
  of them how many have an `addressed` reply;
- false positives: share of `open`, `acknowledged` and `declined`
  findings that are `touched` anyway.

The untriaged and unmatched findings then appear by posted state
and diff signal, headed "inferred, not decided". No rate combines
inferred and decided outcomes.

### D6: GitHub calls and cache

All calls are REST through `gh api`, never GraphQL, which the
whole fleet shares and often exhausts. Per PR: `pulls/{n}`,
`pulls/{n}/comments` and `pulls/{n}/reviews` (both paginated) and
`pulls/{n}/commits`; per
pair of heads: one compare. Answers are cached as JSON files
under `-evidence-cache` (default: beside `-out`), keyed by repo,
PR and, for compares, both heads. A merged or closed PR's answers
never change, so they are reused for good; an open PR's are
refetched when its final head moves. A rate-limit error stops
evidence lookups for the run the way D8 of `council-field-
outcomes` stops issue lookups, and the affected rows are
`unknown` with that reason. Without `-evidence` no call is made.

Cold-cache cost for the 2026-12-27 store: about 2,000 PR calls
and 750 compares. Later nightly runs fetch only new and open PRs.

### D7: Council accounts are configured

Other people review the same PRs, often with their own AI
reviewers, so a review or comment from any account on the
reviewed head can be someone else's. `collect` takes a repeatable
`-council-login LOGIN` flag naming the accounts the council posts
from; only their inline comments and reviews count for `posted`.
Nothing is built in: the repo is public and every fleet's
accounts differ.

- **The operator's own account.** On an author's own PR the
  council posts its verdict as a comment from the author's
  account, because GitHub refuses self-approval (one of the six
  sampled reviews). An operator whose council does that lists
  their own login too. Their hand reviews of the same head within
  the window then also count; that is their own activity, and
  rarer than other people's.
- **No login given.** Any account counts, as a fallback for a
  first look at a new fleet. The report says so in the evidence
  section's heading ("council accounts: not set, any account
  counted"), so a reader knows `summary` may include others'
  reviews.
- **Replies are not filtered.** A reply's form is read whoever
  wrote it, because the person answering is usually the PR's
  author; a reply from someone else in a fixed form is rare and
  harmless, and free-form replies are `other` regardless.
- The logins used are written into the report's evidence section,
  so a dataset can be read with the setting that produced it.

## Risks / Trade-offs

- **Touched is not fixed.** A refactor near the line, or a fix
  for a neighbouring finding, reads as `touched`. D5's false
  positive row measures how often.
- **Fixed elsewhere reads as untouched.** Testing findings are
  often fixed by a new test file. A later change may let
  test-type categories count a test file changed in the same
  package; this one records only what the diff shows.
- **Reply forms belong to one agent's prompt.** If the feedback
  agent's wording changes, replies drift to `other`. The
  validation counts make that visible; the forms table is one
  place to update.
- **Comment matching misses.** A comment posted with a reworded
  description or a moved line reads as `summary`, not `inline`,
  so the reply signal is lost for it; the finding still counts
  as posted.
- **Summary is generous.** `summary` says the review reached the
  PR, not that the finding was named in it. A finding the summary
  dropped still counts as posted. That is the decided reading.
- **A council account changes.** If the council starts posting
  from an account not listed, its findings read as `posted: no`.
  A sudden rise in `no` in the report shows it; the flag is the
  one place to update.
- **The operator's own reviews.** Listing the operator's account
  (D7) lets their hand review of a reviewed head within 3 hours
  count as `summary`.

## Constitution Alignment

- **I. Autonomous Collaboration**: PASS. Findings still come from
  the published dispatch schema; comments and diffs are read
  only, through GitHub's REST API.
- **II. Composability First**: N/A. Repo-local eval tooling.
- **III. Observable Quality**: PASS. Each signal is reported with
  its agreement against recorded triage decisions, and inferred
  counts never enter the decided rates.
- **IV. Testability**: PASS. Comment matching, reply forms and
  hunk overlap are pure functions tested on fixture REST answers;
  lookups are injected.
- **V. Security by Default**: PASS. Read-only; no token handling
  beyond `gh`'s own.
- **VI. Deterministic Execution**: PASS. The same cached answers
  give the same evidence.
