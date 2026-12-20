# Feature Specification: Merge Shipped Reviewers
  into Review Matrix

**Feature Branch**: `038-merge-shipped-reviewers-into-matrix`
**Created**: 2026-04-18
**Status**: In Progress (spec-review iterations processed and
  adjudicated; implementation underway)
**Input**: User description: "uf init: merge shipped reviewers
  into review-matrix.yaml, with an explicit disabled opt-out"
**Originating Issue**: #649

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Automatic Reviewer Adoption on
  Init (Priority: P1)

A repository maintainer runs `uf init` after
upgrading the `uf` CLI to a version that ships a
new reviewer (such as `divisor-testing`). The
maintainer's existing `review-matrix.yaml` lacks
the new reviewer because the matrix is user-owned
and never overwritten. The init run adds the new
reviewer to every review mode so the maintainer
benefits from the latest capability without manual
editing.

**Why this priority**: This is the core value
proposition of the feature. Without it, every
downstream repository silently loses new reviewers
after each release, and maintainers must discover
and hand-edit their matrices. Automating adoption
prevents that drift and ensures new reviewers
reach all repositories on the next init.

**Independent Test**: Can be fully tested by
setting up a repository whose matrix predates
`divisor-testing`, running `uf init`, and
confirming that `divisor-testing` appears in every
mode's advisor list. Delivers value even before
any opt-out or doctor check exists.

**Acceptance Scenarios**:

1. **Given** a repository whose
   `review-matrix.yaml` advisor lists omit
   `divisor-testing` and omit any superseding
   reviewer for it in every mode, **When** the
   maintainer runs `uf init`, **Then** the system
   adds `divisor-testing` to every mode's advisor
   list and reports the file under "updated" with
   the reviewer name.
2. **Given** a repository whose matrix already
   lists every shipped reviewer in every mode,
   **When** the maintainer runs `uf init`, **Then**
   the matrix is preserved unchanged and no
   spurious update is reported.
3. **Given** a merge that fails before completion
   (a permission error or a full disk), **When** the
   maintainer runs `uf init`, **Then** the on-disk
   matrix remains byte-identical to its pre-merge
   state, the failure is reported with a clear error
   naming the file, and the command exits non-zero.
4. **Given** a repository whose matrix lists
   `divisor-gaze-testing` in one or more modes and
   lacks `divisor-testing` in those modes, **When**
   the maintainer runs `uf init`, **Then** the
   system does not add `divisor-testing` to the
   superseder-listed modes, adds it to every other
   mode, and the "updated" report names only the
   modes where it was added while naming the
   reviewer as skipped-superseded for the
   superseder-listed modes (FR-020). This is what
   keeps this repository's own matrix as change
   #1637 leaves it — `divisor-gaze-testing` listed
   with `divisor-testing` dropped — stable across
   subsequent plain init runs.

---

### User Story 2 - Explicit Opt-Out via Disabled
  List (Priority: P1)

A maintainer deliberately does not want a
particular shipped reviewer to run in certain
modes (for example, `divisor-curator` in code
mode). They add the reviewer under a `disabled`
key in the review matrix, either as a flat list
that applies to all modes or scoped per mode. On
subsequent `uf init` runs, the disabled reviewer
is never re-added, and the dispatch layer never
schedules it in the disabled modes, even under
full-mode dispatch.

**Why this priority**: The opt-out mechanism is the
control that makes the automatic merge acceptable.
Without an explicit, stable way to suppress a
reviewer, maintainers who intentionally removed a
reviewer would see it reappear on every init, and
the change would break user trust.

**Independent Test**: Can be fully tested by
configuring a matrix with `disabled` entries,
running `uf init` and dispatch flows, and verifying
that disabled reviewers are absent from dispatch
plans. Delivers value as the governance counterpart
to the merge behavior.

**Acceptance Scenarios**:

1. **Given** a matrix that lists
   `disabled: [divisor-curator]`, **When** dispatch
   evaluates code mode, **Then** `divisor-curator`
   is skipped with reason code `disabled` in both
   normal and full modes.
2. **Given** a matrix that lists
   `disabled: { code: [divisor-curator] }`,
   **When** dispatch evaluates triage mode, **Then**
   `divisor-curator` still runs in triage mode but
   not in code mode.
3. **Given** a matrix where `divisor-testing` is
   absent from advisor lists but present under
   `disabled` for every mode, **When** the
   maintainer runs `uf init`, **Then** the system
   preserves the matrix without re-adding
   `divisor-testing`.
4. **Given** an invalid `disabled` entry (unknown
   agent name, wrong type, duplicate entry, empty
   or null entry, wrong case, overlong name),
   **When** the matrix is loaded, **Then** the
   system reports a validation error naming the
   offending entry before any dispatch or merge
   proceeds, and the matrix file is unmodified.
5. **Given** a matrix with
   `disabled: [divisor-adversary]`, **When**
   dispatch produces its plan for any mode,
   **Then** the plan output visibly carries the
   skip entry with reason code `disabled` naming
   `divisor-adversary`, and `uf doctor` emits a
   warning advisory that the security reviewer is
   disabled.
6. **Given** a matrix where a shipped reviewer is
   missing from a mode's advisor list and disabled
   for that mode, **When** the maintainer runs
   `uf init`, **Then** the "updated" report for the
   matrix names that reviewer as skipped-disabled
   for the suppressed mode.

---

### User Story 3 - Doctor Flags Missing But Not
  Disabled Reviewers (Priority: P2)

A maintainer has not yet re-run `uf init` after
upgrading, so their matrix still lacks a newly
shipped reviewer. When they run `uf doctor`, the
tool warns that the shipped reviewer is neither
listed in advisor nor in disabled for a mode, and
suggests re-running `uf init` or explicitly
disabling the reviewer.

**Why this priority**: This advisory covers the gap
between release day and the next init run. Without
it, maintainers have no way to discover that their
matrix is stale other than noticing missing review
coverage.

**Independent Test**: Can be fully tested by setting
up a matrix that omits a shipped reviewer without
a corresponding disabled entry and running
`uf doctor`, then confirming the advisory appears.
Delivers diagnostic value independently of the merge
or dispatch logic.

**Acceptance Scenarios**:

1. **Given** `divisor-testing` is a shipped
   review-capable persona but is absent from the
   code-mode advisor list and not under `disabled`,
   **When** the maintainer runs `uf doctor`, **Then**
   the advisory flags `divisor-testing` for code
   mode with a suggestion to re-run `uf init`.
2. **Given** `divisor-testing` is absent from
   advisor lists but present under `disabled`,
   **When** the maintainer runs `uf doctor`, **Then**
   no advisory is emitted for that reviewer in the
   disabled mode.
3. **Given** `divisor-adversary` is present under
   `disabled` for any mode, **When** the maintainer
   runs `uf doctor`, **Then** no missing-reviewer
   advisory is emitted, but a distinct warning
   advisory reports that the security reviewer is
   disabled for that mode.
4. **Given** `divisor-testing` is absent from a
   mode's advisor list while `divisor-gaze-testing`
   is listed there, **When** the maintainer runs
   `uf doctor`, **Then** no missing-reviewer
   advisory is emitted for `divisor-testing` for
   that mode (FR-020), while modes without
   `divisor-gaze-testing` still receive the
   advisory when the reviewer is missing there.

---

### User Story 4 - Docs and Comments Reflect the
  New Control (Priority: P3)

A maintainer or contributor reads the review-matrix
schema README, a sample matrix, or the
`isToolOwned` code comment at
`internal/scaffold/scaffold.go` and learns the
correct way to suppress a reviewer. The docs
describe `disabled` as the opt-out mechanism and do
not imply that removing a reviewer from advisor is
sufficient. The misleading scaffold comment that
claimed force protection is corrected.

**Why this priority**: Documentation alignment
ensures users choose the durable opt-out mechanism
and prevents future confusion carried over from the
approach that told users to remove entries from
advisor.

**Independent Test**: Can be fully tested by
inspecting the schema README, sample files, template
comment, and the corrected code comment. Delivers
clarity value even if adoption behavior shipped
earlier.

**Acceptance Scenarios**:

1. **Given** the deployed review matrix template,
   **When** a user reads the advisor comment
   block, **Then** the comment directs users to
   `disabled` for opt-out, not to absence from
   advisor.
2. **Given** the `isToolOwned` branch for
   `uf/review-matrix.yaml` at
   `internal/scaffold/scaffold.go` around line
   790, **When** a reader follows the comment,
   **Then** the comment accurately states the
   ownership semantics and does not claim force
   protection that the predicate does not provide.

---

### Edge Cases

- What happens when a shipped reviewer name
  collides with a custom agent that the team added
  outside the shipped set? The merge MUST treat
  only shipped review-capable personas as merge
  candidates, and MUST NOT disturb custom agents.
- How does merge handle a matrix that mixes the
  flat-list `disabled` form and the per-mode map
  form? The system MUST accept either shape but
  MUST reject a mix where the same key mixes types
  at the wrong level.
- How does dispatch handle `disabled` when a
  reviewer appears in both `disabled` and in an
  explicit `runs` override? The system MUST skip
  the reviewer as `disabled` even when `runs` would
  otherwise schedule it.
- How does init preserve user intent when the
  matrix contains inline comments, custom profiles,
  custom limits, `always`, and `runs` entries? The
  merge MUST retain all of those and only insert
  missing advisor entries.
- What happens when the `disabled` key contains
  an empty list or empty per-mode lists? The system
  MUST treat that as no suppression and proceed to
  merge missing reviewers for the affected modes.
- What happens when the merge cannot complete
  because of an I/O failure (permission denied,
  full disk)? The system MUST write atomically
  (temporary file plus rename) so the matrix is
  either fully merged or byte-identical to its
  prior state, and MUST report the failure with a
  non-zero exit (FR-018).
- What audit trail exists when a reviewer is
  suppressed? Every suppression MUST be observable:
  the dispatch plan output carries the skip entry
  with reason `disabled`, the init "updated" report
  names skipped-disabled reviewers, and `uf doctor`
  warns when a security-class reviewer is disabled.
  No suppression is silent (FR-015..FR-017).
- What happens when a mode's advisor list contains
  the superseding reviewer of a pair (FR-020) while
  the superseded reviewer is missing? The merge
  MUST NOT add the superseded reviewer to that
  mode, and doctor MUST NOT flag it there; if the
  superseding reviewer is later removed, the
  superseded reviewer becomes a normal missing
  candidate again on the next init or doctor run.
  Dispatch is unaffected: a matrix that explicitly
  lists both reviewers of a pair runs both, because
  dispatch is membership-driven.
- How do superseding pairs interact with
  `disabled`? The two are independent conditions:
  the pair suppresses the merge add and the doctor
  advisory for the superseded reviewer in
  superseder-listed modes only; `disabled` keeps
  its own semantics in every mode (FR-005,
  FR-011).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The review matrix MUST support a
  `disabled` key that lists agents suppressed from
  dispatch. The key MAY appear as a flat list
  applying to all modes, or as a per-mode mapping
  where each mode name carries an agent list. The
  key MUST be optional.

- **FR-002**: Each agent entry under `disabled`
  MUST be a review-capable persona identity that
  matches the agent-name pattern already enforced
  for advisor lists. The schema MUST reject unknown
  names, non-list types, names that violate the
  pattern (including wrong-case names and names
  longer than 63 characters), duplicate entries,
  empty or null entries, and lists longer than 32
  entries. Validation MUST reject a malformed
  `disabled` value before any merge or dispatch
  proceeds, MUST name the offending entry in its
  error, and MUST leave the matrix file unmodified.

- **FR-003**: The dispatch planner MUST skip any
  reviewer that appears under `disabled` for the
  dispatched mode, emitting reason code `disabled`.
  This suppression MUST apply in normal dispatch and
  in full-mode dispatch, where full mode otherwise
  includes every matrix-listed reviewer.

- **FR-004**: The dispatch planner MUST enforce
  `disabled` precedence over explicit `runs`
  overrides. When a reviewer appears both as a run
  target and under `disabled` for the same mode, the
  system MUST NOT schedule it.

- **FR-005**: A plain `uf init` run MUST merge
  missing shipped review-capable personas into every
  mode's advisor list when three conditions hold for
  a candidate agent and mode: the agent is absent
  from that mode's advisor list, the agent is
  not present under `disabled` for that mode, and
  no superseding reviewer for the agent is listed
  in that mode's advisor list (FR-020).

- **FR-006**: The merge step in FR-005 MUST keep
  the matrix user-owned. The system MUST preserve
  every existing field and value — profiles,
  defaults, `always`, `runs`, `risk_augmentation`,
  `limits`, custom agents, and inline comments where
  the YAML library permits — and MUST only append
  missing advisor entries.

- **FR-007**: The merge step MUST report the matrix
  file under the "updated" group and name the
  reviewers added for each mode, following the
  precedent that the plugin manifest merger
  establishes at
  `internal/scaffold/plugin_activation.go`.

- **FR-008**: In the first init after this feature
  ships, a missing shipped reviewer MUST be treated
  as a candidate to add rather than as a deliberate
  removal, subject to the same conditions as
  FR-005 (including the superseding-pair exception,
  FR-020). The CHANGELOG MUST state that a
  reviewer kept out intentionally MUST be listed
  under `disabled`.

- **FR-009**: The review matrix JSON schema MUST
  be revised to include the `disabled` definition
  in both its flat-list and per-mode forms. The
  revision MUST be applied consistently to every
  synchronized copy: the registry schema at
  `schemas/review-matrix/v3.schema.json`, the
  embedded scaffold mirror at
  `internal/scaffold/assets/uf/schemas/review-matrix/v3.schema.json`,
  and the deployed runtime copy at
  `.uf/schemas/review-matrix/v3.schema.json`
  (drift tests enforce byte parity between the
  embedded mirror and the deployed copy). Samples
  MUST demonstrate the new field under
  `schemas/review-matrix/samples/` and
  `.uf/schemas/review-matrix/samples/`, the schema
  README at `schemas/review-matrix/README.md` and
  `.uf/schemas/review-matrix/README.md` MUST
  document it, and validation MUST reject inputs
  that violate the schema.

- **FR-010**: The init step MUST use shipped
  reviewer identity as the merge source of truth.
  Only reviewers that are currently shipped and
  review-capable count as candidates. Custom agents
  or retired reviewers MUST NOT appear as candidates.

- **FR-011**: The doctor check suite MUST emit an
  advisory when a shipped review-capable persona
  is neither listed in a mode's advisor entries
  nor listed under `disabled` for that mode, and
  no superseding reviewer for it is listed in
  that mode (FR-020). The advisory MUST name the
  reviewer and the mode and
  suggest either re-running `uf init` or explicitly
  disabling the reviewer. When the loaded matrix's
  `disabled` entry fails validation (FR-002),
  doctor MUST emit an advisory carrying the
  validation error and naming the offending entry
  in place of the missing-reviewer check, and MUST
  NOT crash; the FR-011 and FR-017 checks resume
  once the entry is fixed.

- **FR-012**: The doc change that described the opt-
  out as "remove from advisor" (introduced with the
  prior explicit-first dispatch) MUST be revised. The
  matrix template comment at
  `internal/scaffold/assets/uf/review-matrix.yaml`
  and the schema README MUST describe `disabled` as
  the opt-out mechanism.

- **FR-013**: The misleading comment at
  `internal/scaffold/scaffold.go` around line 790
  that implies the `isToolOwned` review-matrix branch
  provides force protection MUST be corrected. The
  comment MUST state only that the file is user-
  owned so a plain init preserves user
  configuration. This correction is requested
  directly by the originating issue #649 (its
  point 4 identifies the misleading comment as the
  issue's original point); it is in-scope by
  request, not opportunistic cleanup.

- **FR-014**: The review matrix template deployed
  by `uf init` to new projects MUST include an
  empty `disabled` block (commented or literal)
  that shows the intended opt-out shape, so new
  projects start with a discoverable control.

- **FR-015**: The dispatch planner MUST make every
  `disabled` skip observable: each suppressed
  reviewer appears as a plan entry carrying reason
  code `disabled` in the plan output, in normal
  and full mode, and the dispatch summary counts
  disabled skips. Suppressions MUST NOT be silent.

- **FR-016**: When `uf init` skips a shipped
  reviewer for a mode because it is disabled, the
  "updated" report for the matrix file MUST name
  that reviewer and the suppressed modes (for
  example `skipped disabled: divisor-x ->
  [code]`) so suppression by configuration is
  visible at the point of merge.

- **FR-017**: `uf doctor` MUST emit a distinct
  warning advisory when a security-class reviewer
  is disabled for any mode. A security-class
  reviewer is any shipped persona whose `scopes`
  list in `reviewer-capabilities.yaml` includes
  `security` (currently `divisor-adversary` and
  `divisor-sre`); the class is derived from that
  manifest field, never hard-coded, so a future
  security-scoped reviewer is covered without a
  spec change. The missing-not-disabled advisory
  of FR-011 remains suppressed for that reviewer,
  but the disabled-state warning is always
  emitted, so disabling the security review layer
  is never invisible.

- **FR-018**: The merge MUST write the matrix
  atomically: content is written to a temporary
  file in the target directory and renamed into
  place. On any I/O failure the on-disk matrix
  MUST remain byte-identical to its pre-merge
  state, the error MUST name the file, and the
  command MUST exit non-zero.

- **FR-019**: Automated enforcement MUST pin the
  template and documentation invariants: a test
  fails when the canonical template at
  `internal/scaffold/assets/uf/review-matrix.yaml`
  lacks the commented `disabled` block or when its
  advisor comment directs removal from `advisor`,
  and a test pins the doctor advisory payload
  shape (stable machine-parseable fields) so
  prose-only governance cannot regress silently.

- **FR-020**: The merge (FR-005), the migration
  treatment (FR-008), and the doctor
  missing-reviewer advisory (FR-011) MUST honor a
  single named list of superseding pairs. Each
  pair names a superseded reviewer and its
  superseding reviewer. When the superseding
  reviewer appears in a mode's advisor list, the
  superseded reviewer MUST NOT be added to that
  mode by `uf init` and MUST NOT be flagged as
  missing by `uf doctor` for that mode. The
  current list is exactly one pair:
  `divisor-testing` superseded by
  `divisor-gaze-testing` — they cover the same
  test-quality ground and running both duplicates
  findings (#1637). The list MUST be one shared,
  named definition consulted by both the scaffold
  merge and the doctor check — never a hardcoded
  per-reviewer conditional, and never duplicated
  between the two consumers. The list MUST be
  well-formed: both members of every pair match
  the agentName pattern of FR-002, every
  superseded member is a shipped review-capable
  persona (FR-010), no pair names the same agent
  as both members, no superseded member appears
  twice, and no pair names a security-class
  reviewer (FR-017's scopes-include-`security`
  definition) as its superseded member. An
  automated test validates the shared definition
  and fails closed, naming the offending entry,
  before merge or doctor consult it. A superseded
  reviewer remains a normal merge candidate and a
  normal doctor subject in modes where the
  superseding reviewer is absent. Superseding
  suppression MUST remain observable, mirroring
  FR-016: when `uf init` skips a shipped reviewer
  for a mode because a superseding reviewer is
  listed there, the matrix "updated" report names
  that reviewer and the mode. Superseding pairs
  MUST NOT affect dispatch scheduling: dispatch
  remains membership-driven, so a matrix that
  explicitly lists both reviewers of a pair runs
  both.

### Key Entities

- **Review Matrix**: The `uf/review-matrix.yaml`
  policy document that declares which reviewers run
  in each dispatch mode, the `always` profile
  overrides, explicit `runs`, limits, defaults, and
  the new `disabled` opt-out list.

- **Shipped Reviewer**: A review-capable persona
  that the current `uf` release ships. Only these
  identities count as candidates for the automatic
  merge. The set is derived from the embedded
  persona registry.

- **Disabled Entry**: An entry under the `disabled`
  key, naming a reviewer to suppress for a specific
  mode or for all modes, depending on the list or
  per-mode shape.

- **Superseding Pair**: A named `(superseded,
  superseding)` reviewer pair — currently
  `divisor-testing` superseded by
  `divisor-gaze-testing` (#1637). When the
  superseding reviewer is listed in a mode's
  advisor list, the superseded reviewer is neither
  added to that mode by init nor flagged as
  missing there by doctor (FR-020).

- **Dispatch Plan Entry**: A planner output for a
  reviewer/mode pair, carrying the execution
  decision and the reason code, including the new
  `disabled` skip reason.

### Assumptions

- The existing matrix is treated as authoritative
  for limits, defaults, profiles, and custom agents.
  The merge touches only missing advisor entries.
- The YAML comment-preservation behavior uses the
  same library path that init already takes for
  other file-preserving operations; inline comments
  are preserved on a best-effort basis where the
  library supports it and are not silently dropped
  by a rewrite-only path.
- On the migration init after this ships, no
  attempt is made to distinguish a prior deliberate
  removal from a never-added reviewer; both trigger
  the same add.
- The website repository documents its side of the
  opt-out wording separately, so this spec does not
  carry website-repo file edits as acceptance
  criteria.
- The `disabled` key applies to reviewer personas
  only, not to underlying model profile selection.
- The superseding-pair list is release policy that
  changes only through spec review; it is not
  user-configurable and is not a matrix schema
  field.

### Documentation Impact (this repository)

This change's user-facing surfaces MUST be assessed
against this repository's own documentation before
the documentation gate clears:

- `docs/cli-reference.md` — `uf init` merge
  reporting and the `uf doctor` advisory entries
- `docs/configuration.md` — the review-matrix
  configuration surface gains the `disabled` key
- `README.md` and `AGENTS.md` — only where they
  describe review-matrix ownership or opt-out
- `CHANGELOG.md` — the migration note required by
  FR-008

Each surface is updated when its content describes
the old opt-out (removal from `advisor`) or omits
the new control; surfaces that never described
review-matrix behavior are out of scope. The
website repository's wording is tracked separately
as unbound-force/website#829 and is out of scope
here.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A maintainer can run plain
  `uf init` in a repository whose matrix lacks a
  shipped reviewer and observe the reviewer present
  in every mode where it is neither disabled nor
  superseded afterward, with no
  follow-up manual edits.

- **SC-002**: A maintainer can mark a shipped
  reviewer as disabled for a chosen mode and
  observe that repeated init runs and dispatch
  evaluations never re-add or schedule that reviewer
  in the suppressed mode or modes.

- **SC-003**: After the migration init, 100% of
  repositories that re-run plain `uf init` include
  every currently shipped reviewer in at least one
  of three states per mode — listed in the mode's
  advisor list, listed under `disabled`, or
  superseded there by a pair whose superseding
  reviewer is listed (FR-020) — with no stale
  missing-and-not-disabled-and-not-superseded
  state remaining.

- **SC-004**: The validation suite rejects every
  malformed `disabled` input (wrong type, unknown
  agent identity, mixed shape at the same level)
  with an error before any matrix merge or dispatch
  scheduling proceeds.

- **SC-005**: A maintainer who has not yet re-run
  init can run `uf doctor` and discover each
  shipped reviewer that is missing from advisor,
  not disabled, and not superseded in that mode,
  without consulting release notes or
  comparing embedded templates.

- **SC-006**: No existing matrix field, limit,
  default, or custom entry diverges from its prior
  value after the merge, as observed by a byte-level
  comparison that excludes only the newly inserted
  advisor lines.

- **SC-007**: The deployed template carries the
  commented `disabled` block and an advisor comment
  directing opt-out to `disabled` (FR-012,
  FR-014), the schema README documents both
  `disabled` shapes and the `disabled` skip reason
  (FR-009), and no shipped documentation surface
  instructs removing entries from `advisor` — each
  assertion is pinned by the FR-019 automated
  tests, making the first-read property
  machine-falsifiable.

- **SC-008**: Every `disabled` suppression is
  observable without reading the matrix file
  directly: dispatch plan output, init reporting,
  or doctor output reveals each suppressed
  reviewer, and disabling a security-class
  reviewer always produces a doctor warning.

