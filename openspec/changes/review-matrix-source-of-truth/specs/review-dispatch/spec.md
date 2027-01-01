<!-- capability: review-dispatch
     change: review-matrix-source-of-truth
     originating_issue: 1616 -->

Requirement numbering: RD-FR-067 through
RD-FR-069 are allocated for this change;
RD-FR-070 onward remain reserved for future
review-dispatch changes. The highest
previously allocated review-dispatch
requirement is RD-FR-066
(`review-dispatch-errors-cap-loses-unrecov`).
This change builds on the planner contracts
of `dispatch-tier-resolvability`
(RD-FR-063/064) and the review-matrix
contract RD-FR-009/010.

## ADDED Requirements

### Requirement: Review Matrix Is the Source of Truth for Reviewer Scheduling

**ID: RD-FR-067** This requirement MUST be
satisfied.

The review matrix
(`.uf/review-matrix.yaml`) MUST be the
source of truth for which Divisor reviewers
run in each mode. A reviewer MUST run in a
mode only when the matrix lists it for that
mode — either in `advisor[mode]` or with a
`runs[mode]` entry for that agent. The
planner MUST check matrix membership before
`relevance()`, so the gate applies in
normal and `full` mode and to every
reviewer including the baseline set
(`divisor-adversary`, `divisor-guard`).

The membership check MUST be a pure
predicate on the parsed matrix:

```
isListedInMatrix(matrix, mode, agent) =
  agent in matrix.advisor[mode]
  OR matrix.runs[mode][agent] is defined
```

Absent, null, or empty `advisor[mode]`
and `runs[mode]` keys MUST evaluate as
not listed: the predicate falls through
to `not-in-matrix`. Wrong-type values —
`advisor[mode]` not an array,
`runs[mode]` not an object, and the
`advisor` and `runs` containers
themselves not being objects (including
null) — MUST also evaluate as not
listed: the predicate MUST NOT throw on
malformed input.
Schema validation remains the primary
rejection path (a matrix whose shape
fails schema validation MUST be rejected
before planning); the predicate's
fail-closed evaluation is the defense
when validation is bypassed or lags, and
the gate MUST NOT turn a malformed
matrix into a silently empty panel.
When the gate skips every discovered
agent, the existing no-runnable-assessment
plan error MUST still fire.

The check MUST be mode-specific:
removing a reviewer from `advisor[code]`
MUST stop it in `code` reviews but MUST
NOT affect its scheduling in `spec`,
`triage`, or `feedback`.

The previously hard-coded
`always-required` exemption for
`divisor-adversary` and `divisor-guard` in
`relevance()` MUST be removed. After this
change those agents are included only
through the matrix gate plus normal
`relevance()` scope matching. The
`tier-cap` floor MUST equal
`baseline_scheduled_count` — the number
of included agents in the baseline set
(`divisor-adversary`, `divisor-guard`),
where "matrix-scheduled" means the agent
passed the membership gate and
`relevance()` for the dispatched mode.
The floor is zero whenever no baseline
reviewer passed gate-plus-relevance:
either the operator removed both from
the matrix for that mode, or the
dispatched change's category set
scope-missed them — matrix-listing alone
does not guarantee a nonzero floor (a
workflows-only diff yields
`categories: ["ci-cd"]`, which intersects
neither baseline's canonical scopes).
The tier-cap priority bucket formerly
keyed by the `always-required` reason
code MUST key off the same baseline set,
so a matrix-scheduled baseline reviewer
is never dropped by a configured cap.
This modifies FR-001 of the
`tier-agent-cap` capability; the modified
requirement, with its Previously
paragraph, lives in
`specs/tier-agent-cap/spec.md` in this
change.

`full` mode MUST respect the matrix gate:
`full` enumerates every matrix-listed
reviewer for the dispatched mode, not
every manifest-listed persona. A reviewer
absent from the matrix for the dispatched
mode MUST be skipped even with `full`.

#### Scenario: Removing a reviewer from advisor[code] stops it in code reviews

- **GIVEN** a matrix where
  `advisor[code]` no longer contains
  `divisor-architect` but `advisor[spec]`
  still does
- **WHEN** `planReviewDispatch` builds a
  plan for a `code` review (normal mode)
- **THEN** the plan contains a skip entry
  for `divisor-architect` with
  `reason_code: "not-in-matrix"` and a
  reason naming the agent and the mode
- **AND** no plan error is produced for
  that agent

#### Scenario: Full mode respects the matrix gate

- **GIVEN** the same matrix as above
- **WHEN** `planReviewDispatch` builds a
  plan for a `code` review with `full`
  set
- **THEN** `divisor-architect` still
  has `decision: "skip"` with
  `reason_code: "not-in-matrix"`
- **AND** every other matrix-listed agent
  for `code` is included

#### Scenario: Other modes unaffected

- **GIVEN** the same matrix as above
- **WHEN** `planReviewDispatch` builds a
  plan for a `spec` review
- **THEN** `divisor-architect` is
  included via the normal relevance path
  (scope match)

#### Scenario: Baseline reviewers obey the matrix

- **GIVEN** a matrix where
  `advisor[code]` no longer contains
  `divisor-guard`
- **WHEN** a `code` review plan is built
- **THEN** `divisor-guard` has
  `decision: "skip"` with
  `reason_code: "not-in-matrix"`
- **AND** no `always-required` exemption
  fires

#### Scenario: Explicit runs path via runs[mode]

- **GIVEN** a matrix where
  `advisor[code]` has no entry for
  `divisor-sre` but
  `runs.code.divisor-sre` is defined
- **WHEN** a `code` review plan is built
- **THEN** `divisor-sre` is included via
  the explicit-run resolution path

#### Scenario: Absent or empty matrix mode keys fail closed

- **GIVEN** a parsed matrix whose
  `advisor[code]` is empty and whose
  `runs.code` is absent
- **AND** three discovered `divisor-*`
  agents
- **WHEN** a `code` review plan is built
- **THEN** every discovered agent has
  `decision: "skip"` with
  `reason_code: "not-in-matrix"`
- **AND** the plan carries the existing
  no-runnable-assessment error — the
  plan is never silently empty

#### Scenario: Null or wrong-type matrix values fail closed

- **GIVEN** a parsed matrix that bypassed
  schema validation, whose
  `advisor[code]` is a non-array, whose
  `runs.code` is a non-object, or whose
  `advisor`/`runs` containers are
  non-objects (including null values)
- **AND** three discovered `divisor-*`
  agents
- **WHEN** a `code` review plan is built
- **THEN** every discovered agent has
  `decision: "skip"` with
  `reason_code: "not-in-matrix"` and the
  predicate never throws
- **AND** the plan carries the existing
  no-runnable-assessment error

#### Scenario: Tier-cap floor tracks matrix-scheduled baselines

- **GIVEN** a lightweight-tier change
  with a cap of 2
- **AND** the matrix lists both baseline
  reviewers for the dispatched mode and
  both pass relevance
- **AND** two scope-matched reviewers
  sort alphabetically ahead of
  `divisor-guard`
- **WHEN** the planner applies the tier
  cap
- **THEN** both baseline reviewers are
  retained regardless of alphabetical
  order among scope-matched agents (the
  floor and the top priority bucket are
  keyed by the baseline set, per the
  modified `tier-agent-cap` FR-001)
- **AND** the retained set is filled per
  the priority order in the modified
  `tier-agent-cap` FR-001

### Requirement: Extra Discovered Agents Are Ignored Without Failing the Plan

**ID: RD-FR-068** This requirement MUST be
satisfied.

When the planner's discovered agent set
contains a `divisor-*` agent that is not
listed in the matrix for the dispatched
mode, the planner MUST emit a plan entry
with `decision: "skip"`,
`reason_code: "not-in-matrix"`, and no plan
`error` or advisory for that agent — even
when no reviewer-manifest entry exists for
that agent. The missing-manifest-entry plan
error path MUST be evaluated only after the
matrix gate, so extra agents never reach
that branch.

#### Scenario: Extra agent not in matrix and not in manifest

- **GIVEN** a discovered agent
  `divisor-extra` absent from the matrix
  for the dispatched mode and absent
  from the reviewer manifest
  (`KNOWN_REVIEWERS` and manifest file)
- **WHEN** `planReviewDispatch` builds
  the plan
- **THEN** the plan contains an entry for
  `divisor-extra` with
  `decision: "skip"` and
  `reason_code: "not-in-matrix"`
- **AND** the plan `errors` array has no
  entry for `divisor-extra`
- **AND** no advisory is emitted for it

#### Scenario: Extra agent not in matrix but in manifest

- **GIVEN** a discovered agent absent
  from the matrix but present in the
  manifest
- **WHEN** the plan is built
- **THEN** the same `not-in-matrix`
  skip is emitted with no plan error

#### Scenario: Matrix-listed agent missing from manifest still errors

- **GIVEN** a matrix-listed agent absent
  from the manifest
- **WHEN** the plan is built
- **THEN** the plan carries an error
  naming the missing manifest entry
  (the pre-existing error path for
  matrix-listed agents)

### Requirement: Stale-Entry Advisory and Known-Reviewer Reconciliation

**ID: RD-FR-069** This requirement MUST be
satisfied.

The stale-entry advisory in `buildPlan`
MUST be reconciled with the new
matrix-as-source-of-truth semantics:

1. The advisory MUST NOT fire for a
   manifest entry whose agent is not
   listed in any `advisor[mode]` or
   `runs[mode]` — such an entry is
   intentionally disabled, not stale.

2. When the advisory fires — a manifest
   entry listed in the matrix for at
   least one mode but absent from
   discovered agents — the remediation
   MUST NOT suggest removing the manifest
   entry. It MUST suggest restoring the
   agent file or removing the agent's
   matrix entries — its `advisor[mode]`
   listings and `runs[mode]` entries.

3. The shipped manifest entry for a
   matrix-disabled reviewer MUST NOT be
   treated as missing by
   `parseReviewerManifest`'s
   `KNOWN_REVIEWERS` enforcement. The
   manifest remains the registry of
   shipped reviewers; the matrix is the
   scheduling policy. A reviewer removed
   from the matrix keeps its manifest
   entry.

#### Scenario: Disabled reviewer produces no advisory

- **GIVEN** a manifest entry for
  `divisor-curator` and a matrix where
  `divisor-curator` appears in no
  `advisor[mode]` and no `runs[mode]`
- **AND** `divisor-curator` is not
  among discovered agents
- **WHEN** the plan is built
- **THEN** no advisory names
  `divisor-curator`

#### Scenario: Matrix-listed reviewer with missing file still warns

- **GIVEN** a manifest entry for
  `divisor-sre` listed in
  `advisor[code]` but absent from
  discovered agents
- **WHEN** the plan is built
- **THEN** an advisory fires naming
  `divisor-sre`
- **AND** the advisory text suggests
  restoring the agent file or removing
  the agent's matrix entries, not
  removing the manifest entry

#### Scenario: Advisory no longer suggests manifest removal

- **GIVEN** any plan where the stale-entry
  advisory fires
- **THEN** the advisory text MUST NOT
  contain the phrase "Remove the entry"

#### Scenario: Manifest entry for disabled reviewer stays valid

- **GIVEN** a standard manifest file
  containing all `KNOWN_REVIEWERS` entries
- **AND** a matrix where one of those
  agents is absent
- **WHEN** the manifest is parsed
- **THEN** no `missing known reviewer
  entry` error is thrown

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
