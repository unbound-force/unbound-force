<!-- capability: review-pr-headless
     change: review-pr-headless
     requirement ids: RPH-FR-001 to RPH-FR-004 allocated here -->

## ADDED Requirements

### Requirement: Body-only Findings

**ID: RPH-FR-001** This requirement MUST be satisfied.

With `--body-only`, `/uf.review-pr` MUST post every finding,
advisories included, in the review body and no inline comments.
Each finding MUST be a numbered entry with its severity, its
`file:line` when it has one, the problem, the change wanted, how to
check the fix, and a hidden `<!-- uf-finding:<id> -->` marker. The
entries MUST come from the `render_review_findings` tool.

#### Scenario: Advisory in the body

- **GIVEN** a council result with one HIGH and one LOW finding
- **WHEN** `/uf.review-pr 7 --body-only` posts its review
- **THEN** the review body MUST list both findings with markers
- **AND** the review MUST carry no inline comments

### Requirement: Prior Findings From the Body

**ID: RPH-FR-002** This requirement MUST be satisfied.

`resolve_review_mode` and `assess_prior_review_staleness` MUST read
the prior review's `uf-finding` body entries, and markers on its
inline comments, as prior findings at every severity, with their
ids. `resolve_review_mode` MUST return prior findings in full mode as
well as light mode.

#### Scenario: Re-review after a body-only review

- **GIVEN** a body-only prior review with a HIGH and a LOW entry and
  a small, contained push since it
- **WHEN** `resolve_review_mode` runs
- **THEN** it MUST return `light` with both entries and their ids

#### Scenario: CRITICAL body entry

- **GIVEN** a body-only prior review with a CRITICAL entry
- **WHEN** `resolve_review_mode` runs
- **THEN** it MUST return `full`

### Requirement: Stable Finding Ids

**ID: RPH-FR-003** This requirement MUST be satisfied.

A finding carried over from the prior review MUST keep its id. Only a
new finding MAY get a new id, and a new id MUST NOT repeat any
`UF-<n>` id the viewer gave out earlier on the PR.
`render_review_findings` MUST reject an id that is not a prior id or
that two findings share, and MUST report as resolved the prior ids no
current finding carries. Every prior id MUST be checked against the
head code and reported RESOLVED or OPEN, in light and full mode; an
OPEN prior finding MUST stay a current finding with its id.

#### Scenario: Second round

- **GIVEN** prior ids `UF-1` and `UF-2`, `UF-1` fixed, `UF-2` still
  open, and one new finding
- **WHEN** the re-review renders its findings
- **THEN** the findings MUST be `UF-2` and `UF-3`
- **AND** `resolved` MUST be `UF-1`

### Requirement: Result File

**ID: RPH-FR-004** This requirement MUST be satisfied.

With `--result <path>`, `/uf.review-pr` MUST write, through the
`write_review_result` tool, a JSON document with `verdict`, `event`,
`posted`, `review_id`, `review_url`, `head_sha`, `mode`, `findings`
(each `{id, severity, file, line, title, change, check}`), and
`resolved`. It MUST write it on every exit, including when nothing
was posted. A result with nothing posted MUST carry empty `findings`
and `resolved`: ids exist only on posted reviews, so none is handed
out twice.

#### Scenario: Inconclusive council

- **GIVEN** `--result /tmp/r.json` and an INCONCLUSIVE verdict
- **WHEN** the command ends
- **THEN** `/tmp/r.json` MUST hold `posted: false`,
  `review_id: null`, and empty `findings`
