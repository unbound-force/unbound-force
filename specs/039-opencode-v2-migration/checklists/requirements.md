# Specification Quality Checklist: OpenCode v2 Migration

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-29
**Feature**: [spec.md](../spec.md)

## Content Quality

- [x] No implementation details (languages, frameworks, APIs)
- [x] Focused on user value and business needs
- [x] Written for non-technical stakeholders
- [x] All mandatory sections completed

## Requirement Completeness

- [x] No [NEEDS CLARIFICATION] markers remain
- [x] Requirements are testable and unambiguous
- [x] Success criteria are measurable
- [x] Success criteria are technology-agnostic (no implementation details)
- [x] All acceptance scenarios are defined
- [x] Edge cases are identified
- [x] Scope is clearly bounded
- [x] Dependencies and assumptions identified

## Feature Readiness

- [x] All functional requirements have clear acceptance criteria
- [x] User scenarios cover primary flows
- [x] Feature meets measurable outcomes defined in Success Criteria
- [x] No implementation details leak into specification

## Notes

- Items marked incomplete require spec updates before `/speckit.clarify` or `/speckit.plan`
- **Validation run 1 (2026-12-29)**: all 16 items pass. Evidence
  for the judgment-heavy items:
- *No implementation details / no leak*: this spec is the
  governance artifact of record for a runtime migration, so the
  named technologies (OpenCode v1/v2, the dual-entry form, the
  pinned SDK versions) are the scope boundaries the source
  issue #799 explicitly requires it to document, not
  implementation choices. Code structure, algorithms and test
  code stay out: FR-009 states the pull-request split as
  required behavior (each pull request leaves v1 working) and
  defers the detailed decomposition to the planning phase.
  House precedent: specs/037-review-council-evals carries the
  same class of technical constraints.
- *Written for non-technical stakeholders*: the primary
  stakeholders of a migration governance artifact are the
  maintainer, the fleet operator and the release owner; the
  five user stories frame every requirement as their journeys.
- *No markers remain*: verified by search — zero clarification
  markers in spec.md. Every open item the source issues
  delegated to this spec was resolved with a documented
  decision (recorded in Assumptions) rather than left open:
  the full-council-on-v2 cadence (FR-017: weekly on `main`
  plus manual dispatch, not per-PR, for model-call cost) and
  the v2 tool-exposure mechanism (FR-011: verified model
  reachability, mechanism recorded during ports).
- *Requirements testable*: every FR carries a MUST with a
  checkable condition (green suites, named versions, recorded
  provenance, explicit gates); acceptance scenarios use
  Given/When/Then; the pin-bump re-check list (FR-013) is an
  explicit checklist.
- *Success criteria measurable*: SC-001 to SC-008 state counts,
  rates and verifiable end states (green legs, held floors, a
  finalized v2 verdict, zero accidental v2 installs, a 90-day
  archive).
- *Scope bounded*: phase boundaries (FR-003), the repo
  inventory (FR-026), and the Out of Scope section define what
  the migration does not touch (native shapes before cutover,
  external consumers, per-PR council runs).
