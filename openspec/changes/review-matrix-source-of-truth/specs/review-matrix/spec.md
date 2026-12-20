<!-- capability: review-matrix
     change: review-matrix-source-of-truth
     originating_issue: 1616 -->

Requirement numbering: RD-FR-070 through
RD-FR-071 are allocated for this change;
RD-FR-072 onward remain reserved for
future review-matrix changes. This change
builds on RD-FR-009/010
(`derive-per-run-timeout`) for the same
review-matrix capability.

## ADDED Requirements

### Requirement: Scaffolded Template States That Membership Decides

**ID: RD-FR-070** This requirement MUST be
satisfied.

The scaffolded template at
`internal/scaffold/assets/uf/review-matrix.yaml`
MUST state that membership decides which
reviewers run. The comment above the
`advisor:` block MUST contain these
sentences, verbatim (line wrapping MAY
differ; the sentences themselves MUST
NOT):

  Membership decides which reviewers
  run: an agent runs in a mode only when
  the matrix lists it for that mode (in
  `advisor[mode]` or with a `runs[mode]`
  entry). Reviewer capabilities still
  determine relevance within that set,
  and `full` includes every
  matrix-listed reviewer for the mode.

The template MUST also document the
semantics of `always[agent]` for an
agent absent from `advisor`: the entry
is inert for that mode — no warning, no
error — and applies only when the
advisor path generates the run. The
existing `always` comment block MUST be
expanded to carry this sentence,
verbatim (line wrapping MAY differ):

  If an agent is not listed in
  `advisor` for a mode, its `always`
  entry is inert for that mode: no
  warning, no error.

The live project mirror at
`.uf/review-matrix.yaml` is a
project-owned policy mirror that
intentionally diverges from the embedded
asset: `projectOwnedPolicyMirrors` in
`internal/scaffold/scaffold_test.go`
exempts it from byte-identity, and
`TestReviewMatrixSchema_RepositoryPolicyValidates`
pins it to v3 schema validity instead.
The mirror's comment blocks MUST adopt
the same wording as the template; its
policy content (advisor lists, runs,
defaults) MUST NOT be overwritten from
the template — the mirror's lists are
this project's own scheduling policy.

#### Scenario: Template comment carries membership-decides wording

- **GIVEN** a clean checkout at the
  change's HEAD
- **WHEN** the scaffold template at
  `internal/scaffold/assets/uf/review-matrix.yaml`
  is read
- **THEN** the comment above `advisor:`
  contains the membership-decides
  phrasing and the `always` inert
  statement

#### Scenario: Compensating pins keep passing

- **GIVEN** `go test -race -count=1
  ./internal/scaffold/...` and
  `go test -race -count=1
  ./internal/schemas/...` run
- **THEN** `TestEmbeddedAssets_MatchSource`
  passes (the template is not
  byte-compared against the diverged
  project mirror)
- **AND**
  `TestReviewMatrixSchema_RepositoryPolicyValidates`
  passes for the reworded project mirror

### Requirement: Schema README States That Membership Decides

**ID: RD-FR-071** This requirement MUST be
satisfied.

The schema README at
`.uf/schemas/review-matrix/README.md`
MUST state that membership in the review
matrix decides which reviewers run in
each mode and that reviewer capabilities
determine relevance within that set. Its
introductory paragraph MUST carry this
sentence, verbatim (line wrapping MAY
differ):

  Membership in the review matrix
  decides which reviewers run in each
  mode; reviewer capabilities determine
  relevance within that set.

The README is repository-local schema
documentation: the embedded schema asset
directory
(`internal/scaffold/assets/uf/schemas/review-matrix/`)
ships only the JSON schemas (v2, v3) and
carries no README mirror, so no embedded
copy needs to stay identical.

#### Scenario: README carries membership-decides wording

- **GIVEN** a clean checkout at the
  change's HEAD
- **WHEN** the README is read
- **THEN** it contains the
  membership-decides phrasing

#### Scenario: uf init still installs every shipped persona

- **GIVEN** a matrix that omits a
  shipped reviewer from every mode
- **WHEN** `uf init` runs
- **THEN** the agent file for that
  reviewer still exists on disk

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
