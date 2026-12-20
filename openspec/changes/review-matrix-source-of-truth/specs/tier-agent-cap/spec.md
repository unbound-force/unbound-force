<!-- capability: tier-agent-cap
     change: review-matrix-source-of-truth
     originating_issue: 1616 -->

Requirement numbering: this delta allocates no new FR IDs; it
modifies FR-001 (Tier-Based Agent Count Cap) of the
`tier-agent-cap` capability in place. FR-001 through FR-006 are
established by the `tier-gated-agent-count` change (complete, not
yet archived); FR-007 onward remain reserved for future
tier-agent-cap changes. The tier-cap floor and the top priority bucket
stop keying off the `always-required` reason code — whose
only emitter, the hard-coded baseline exemption in
`relevance()`, is removed by RD-FR-067 in
`specs/review-dispatch/spec.md` — and key off the
matrix-scheduled baseline set instead. The membership gate
that precedes the cap is specified by RD-FR-067.

Archive ordering: the `tier-agent-cap`
capability spec does not exist in
`openspec/specs/` yet. It is created by
the `tier-gated-agent-count` change
(complete, not yet archived), whose delta
currently sits at the flat file
`openspec/changes/tier-gated-agent-count/specs/tier-agent-cap.md`
— a placement the archive tool ignores
("Delta specs must be a spec.md inside a
capability folder"). That change's delta
must be moved to
`specs/tier-agent-cap/spec.md` in the
same directory, with `### Requirement:`
headers, and archived before this change
archives; the
requirement name below matches its
FR-001 so the MODIFIED operation applies
cleanly once both are repaired.

## ADDED Requirements

None.

## MODIFIED Requirements

### Requirement: FR-001: Tier-Based Agent Count Cap

Previously: The effective cap MUST be clamped to
`max(cap, always_required_count)` where
`always_required_count` is the number of agents in the
included set with reason code `always-required`. This
guarantees that always-required agents are never dropped
by the tier cap regardless of configuration. When the cap
is exceeded, the planner MUST select agents to retain
using the following priority order: 1. Always-required
agents (`always-required` reason code) 2. Scope-matched
agents (`scope-match` reason code), ordered alphabetically
by agent name 3. Curator agents (`curator-relevant` reason
code).

Modified: The effective cap MUST be clamped to
`max(cap, baseline_scheduled_count)` where
`baseline_scheduled_count` is the number of included
baseline reviewers (`divisor-adversary`, `divisor-guard`)
— agents in the baseline set that passed the review-matrix
membership gate and `relevance()` for the dispatched mode.
This guarantees that matrix-scheduled baseline reviewers
are never dropped by the tier cap. When the cap is
exceeded, the planner MUST select agents to retain using
the following priority order: 1. Matrix-scheduled baseline
reviewers (`divisor-adversary`, `divisor-guard`), ordered
alphabetically by agent name 2. Scope-matched agents
(`scope-match` reason code), ordered alphabetically by
agent name 3. Curator agents (`curator-relevant` reason
code).

FR-001's remaining clauses (cap application after
`relevance()`, default cap values, null-cap behavior) and
every other requirement of the capability — FR-002 (Full
Flag Bypasses Tier Cap), FR-003 (Configurable Tier Caps),
FR-004 (Tier Cap Plan Entry Format), FR-005 (Mode
Exclusion), FR-006 (Heavy Tier Cap Advisory Warning) —
are unchanged.

#### Scenario: Matrix-scheduled baselines are exempt from the tier cap

- **GIVEN** a lightweight-tier change with cap of 2
- **AND** the matrix lists `divisor-guard` and
  `divisor-adversary` for the dispatched mode, and both
  pass relevance
- **AND** `divisor-architect` is scope-matched
- **WHEN** the planner applies the tier cap
- **THEN** `divisor-guard` and `divisor-adversary` MUST be
  included (floor enforcement: 2 matrix-scheduled
  baselines = cap)
- **AND** `divisor-architect` MUST be skipped with
  `reason_code: "tier-cap"`

#### Scenario: Matrix-scheduled baseline is retained over alphabetical scope-matches

- **GIVEN** a lightweight-tier change with cap of 2
- **AND** the matrix lists `divisor-guard` (passes
  relevance) plus the scope-matched `divisor-architect`
  and `divisor-curator`
- **WHEN** the planner applies the tier cap
- **THEN** `divisor-guard` MUST be included even though it
  sorts alphabetically after both scope-matched agents
  (priority bucket 1 is keyed by the baseline set, not by
  reason code)
- **AND** exactly one scope-matched agent joins it within
  the effective cap of 2

#### Scenario: Floor drops to zero when both baselines are removed from the matrix

- **GIVEN** a lightweight-tier change with cap of 2
- **AND** the matrix lists neither `divisor-adversary` nor
  `divisor-guard` for the dispatched mode
- **AND** three scope-matched reviewers are matrix-listed
  and included
- **WHEN** the planner applies the tier cap
- **THEN** the effective cap MUST be 2 (`max(2, 0)`)
- **AND** the keep set MUST be filled by the priority
  order with no implicit baseline floor
- **AND** no agent MAY be retained on the basis of a
  hard-coded baseline exemption

#### Scenario: Floor drops to zero when both baselines scope-miss the change categories

- **GIVEN** a lightweight-tier change with cap of 2 whose
  changed files all classify to one non-standard category
  (e.g., workflows-only, yielding `categories: ["ci-cd"]`)
- **AND** the matrix still lists both `divisor-adversary`
  and `divisor-guard` for the dispatched mode
- **WHEN** the planner applies the tier cap
- **THEN** neither baseline is included (both scope-miss:
  their canonical scopes do not intersect `["ci-cd"]`), so
  `baseline_scheduled_count` MUST be 0
- **AND** the effective cap MUST be 2 (`max(2, 0)`)
- **AND** the keep set MUST be filled by the priority order
  with no implicit baseline floor — matrix-listing alone
  does not guarantee a nonzero floor

## REMOVED Requirements

None.
