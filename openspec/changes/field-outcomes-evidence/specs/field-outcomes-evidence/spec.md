## ADDED Requirements

### Requirement: Evidence beside the outcome

With `-evidence`, `collect` MUST record an `evidence` object on
each row holding the posted state, the reply form and the diff
signal. It MUST NOT change any row's `outcome`. Without
`-evidence`, `collect` MUST make no evidence lookups and write
rows as before. Rows without evidence MUST still merge and
report.

#### Scenario: Evidence leaves the outcome alone

- **GIVEN** an untriaged finding whose posted comment has the
  reply "Addressed in `33440da`: ..."
- **WHEN** `collect -evidence` labels it
- **THEN** its outcome is still `untriaged` and its evidence
  reply form is `addressed` with commit `33440da`

#### Scenario: Old dataset still reports

- **GIVEN** a dataset written before this change
- **WHEN** `report` reads it
- **THEN** it prints the existing sections and says evidence was
  not collected

### Requirement: Inline posting

The tool MUST mark a finding `posted: inline` when a root review
comment on its PR has the same path, a line within 3 of the
finding's, the finding's severity in its opening, and an author
that is a council account. It MUST use each comment for at most
one finding of a dispatch.

#### Scenario: Inline comment found

- **GIVEN** council account `council-bot`, a HIGH finding on
  `a.go` line 40, and a root review comment by `council-bot` on
  `a.go` line 41 opening `**HIGH (adversary)**`
- **WHEN** the tool matches comments
- **THEN** the finding is `posted: inline` and its row names the
  comment

### Requirement: Summary posting

A finding that is not `inline` MUST be marked `posted: summary`
when a review on its PR by a council account has a non-empty
body, has the finding's reviewed head as its commit, and was
submitted no earlier than the dispatch and within 3 hours of it;
otherwise `posted: no`. The tool MUST count `inline` and
`summary` both as posted and MUST NOT read the review's prose.

#### Scenario: Finding folded into the summary

- **GIVEN** a finding on `a.go` line 40 reviewed at head `abc123`,
  review comments on that PR only for `b.go`, and a review by a
  council account of commit `abc123` with a verdict body,
  submitted 4 minutes after the dispatch
- **WHEN** the tool matches comments and reviews
- **THEN** the finding is `posted: summary` and its row names
  that review

#### Scenario: Verdict posted from the author's listed account

- **GIVEN** council accounts `council-bot` and `alice`, and a
  finding with no inline comment on a PR by `alice`, whose only
  review of the reviewed head was submitted by `alice` within the
  window
- **WHEN** the tool matches reviews
- **THEN** the finding is `posted: summary`

#### Scenario: Someone else's review of the same head

- **GIVEN** council account `council-bot`, and a finding with no
  inline comment whose reviewed head has one review, by `bob`,
  submitted 20 minutes after the dispatch
- **WHEN** the tool matches reviews
- **THEN** the finding is `posted: no`

#### Scenario: Dispatch never posted

- **GIVEN** a finding with no inline comment, on a PR with no
  review of its reviewed head
- **WHEN** the tool matches comments and reviews
- **THEN** the finding is `posted: no`

#### Scenario: Two findings, one comment

- **GIVEN** two findings of one dispatch on `a.go` lines 40 and
  42 with the same severity, one root comment on line 41 whose
  body contains the first finding's description, and a summary
  review of the dispatch's head
- **WHEN** the tool matches comments and reviews
- **THEN** the first finding is `posted: inline` and the second
  is `posted: summary`

### Requirement: Council accounts

The council's accounts MUST be configurable as a list of logins,
with none built in. When the list is set, only comments and
reviews by those logins MUST count toward `posted`. When it is
empty, comments and reviews by any account MUST count, and the
report MUST say that no council accounts were set. The report
MUST name the logins it used.

#### Scenario: No accounts set

- **GIVEN** no council accounts and a finding whose only review
  of its reviewed head is by `bob` within the window
- **WHEN** `collect -evidence` writes the report
- **THEN** the finding is `posted: summary` and the evidence
  section says any account was counted

### Requirement: Reply form

For a posted finding the tool MUST classify the first reply to
its comment as `addressed`, `filed`, `acknowledged`, `declined`
or `other` from the reply's opening (design D3). For `addressed`
it MUST record the named commit and whether that commit is one of
the PR's commits, by SHA or, when a rebase rewrote it, by a PR
commit with the same message. For `filed` it MUST record the
issue and look up its state through the existing issue lookup.

#### Scenario: Addressed with a commit outside the PR

- **GIVEN** a reply "Addressed in `deadbee`: ..." and a PR whose
  commits do not include `deadbee`
- **WHEN** the tool classifies it
- **THEN** the form is `addressed` with `commit_in_pr: false`

#### Scenario: Addressed with a commit a rebase rewrote

- **GIVEN** a reply "Addressed in `e95ab7e`: ..." and a PR whose
  commits do not include `e95ab7e` but include `de9d025` with the
  same message
- **WHEN** the tool classifies it
- **THEN** the form is `addressed` with `commit_in_pr: true` and
  `rewritten_as` naming `de9d025`

#### Scenario: Free-form answer

- **GIVEN** a reply "Good catch, I'll look at this tomorrow"
- **WHEN** the tool classifies it
- **THEN** the form is `other`

### Requirement: Diff signal

The tool MUST compare each finding's reviewed head with its PR's
final head and mark it `touched` when a changed hunk's old-side
lines overlap the finding's line within 3, or its file was
removed or renamed; `file-touched` when the file changed
elsewhere or the finding is file-level; `untouched` when the file
did not change; and `unknown`, with a reason, when the comparison
cannot say.

#### Scenario: Hunk near the line

- **GIVEN** a finding on `a.go` line 40 and a compare whose patch
  for `a.go` has a hunk `@@ -38,5 +38,7 @@`
- **WHEN** the tool computes the diff signal
- **THEN** the signal is `touched`

#### Scenario: Truncated compare

- **GIVEN** a compare that omits the patch for the finding's file
- **WHEN** the tool computes the diff signal
- **THEN** the signal is `unknown` with a reason naming the
  missing patch

### Requirement: Evidence validated against triage

The report MUST print, for triaged findings, how many of each
outcome had each posted state, reply form and diff signal,
including the share of `fixed-in-pr` findings that are `touched`
and the share of `open`, `acknowledged` and `declined` findings
that are `touched`. It MUST show untriaged and unmatched findings
by posted state and diff signal under a heading that marks them
as inferred, and MUST NOT add inferred counts to any acted-on or
declined rate.

#### Scenario: Rates unchanged

- **GIVEN** a dataset whose triaged findings give an acted-on
  rate of 36%
- **WHEN** the report is written with evidence
- **THEN** the acted-on rate is still 36% and the inferred counts
  appear only in the evidence section

### Requirement: REST lookups, cached and bounded

Evidence lookups MUST use GitHub's REST API only. The tool MUST
cache each answer on disk and reuse a merged or closed PR's
answers without refetching. After a rate-limit error it MUST make
no further evidence lookups in that run and MUST mark the
affected rows `unknown` with that reason, finishing the run.

#### Scenario: Warm cache makes no calls

- **GIVEN** a cache holding every answer for a set of merged PRs
- **WHEN** `collect -evidence` runs again over the same
  artifacts
- **THEN** it makes no GitHub calls and writes the same evidence

#### Scenario: Rate limit mid-run

- **GIVEN** a REST lookup that fails with a rate-limit error
  halfway through
- **WHEN** `collect -evidence` continues
- **THEN** it makes no further evidence lookups, marks the rest
  `unknown` with "rate limited", and still writes the dataset and
  report
