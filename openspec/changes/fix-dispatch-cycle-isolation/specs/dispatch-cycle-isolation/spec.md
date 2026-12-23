<!-- capability: dispatch-cycle-isolation
     change: fix-dispatch-cycle-isolation
     originating_issue: 760 -->

## ADDED Requirements

### Requirement: Caller-Supplied Correlation ID

**ID: DCI-FR-001** This requirement MUST be satisfied.

`dispatch_agent_run` MUST accept an optional `correlation_id` input.
When present, the tool MUST validate it against the pattern
`^[A-Za-z0-9][A-Za-z0-9._-]{7,127}$` — printable ASCII, 8–128
characters, no path separators, no `..`, no leading hyphen. A value
that does not match MUST be rejected with an `invalid_input` error
and MUST NOT create or write any directory or file. When absent, the
tool MUST behave exactly as before (session-scoped auto-generated ID).

#### Scenario: Valid discriminator is honored

- **GIVEN** a `/uf.unleash` session running the spec-review dispatch
  with `correlation_id: "spec-review"`
- **WHEN** `dispatch_agent_run` is invoked for any reviewer
- **THEN** the run's dispatch session directory is
  `.uf/artifacts/dispatch/spec-review/`
- **AND** a later invocation with `correlation_id: "code-review"`
  writes to a disjoint directory

#### Scenario: Invalid discriminator is rejected without filesystem effects

- **GIVEN** a caller passes `correlation_id: "../escape"` or
  `"a/b"` or a 3-character value
- **WHEN** `dispatch_agent_run` is invoked
- **THEN** it fails with `invalid_input` naming the constraint
- **AND** no directory is created or written

#### Scenario: Omitted discriminator preserves existing behavior

- **GIVEN** a caller omits `correlation_id`
- **WHEN** `dispatch_agent_run` is invoked twice in one parent session
- **THEN** both calls share the existing session-scoped dispatch
  directory (current behavior, unchanged)

### Requirement: Named-Cycle Isolation of Dispatch State

**ID: DCI-FR-002** This requirement MUST be satisfied.

When two dispatches in one parent conversation supply distinct
`correlation_id` values, they MUST persist run files and
`session-metadata.json` into disjoint dispatch session directories, and
`consolidate_dispatch`(named `correlation_id`) MUST resolve each cycle
independently — neither cycle may observe, overwrite, or invalidate
the other's state.

#### Scenario: Two cycles finalize independently in one session

- **GIVEN** a parent conversation with a completed spec-review
  dispatch (`correlation_id: "spec-review"`) and a completed
  code-review dispatch (`correlation_id: "code-review"`)
- **WHEN** `consolidate_dispatch` is called first with
  `correlation_id: "spec-review"` and its provenance, then with
  `correlation_id: "code-review"` and its provenance
- **THEN** both finalize successfully
- **AND** each payload names only its own cycle's runs
- **AND** neither call reports the other's runs as
  "run … has no included plan entry"

#### Scenario: Re-dispatch in the same named cycle keeps isolation

- **GIVEN** a dispatch with `correlation_id: "code-review"` whose
  first iteration returned REQUEST CHANGES and fixes were applied
- **WHEN** a re-dispatch runs in the same cycle (`correlation_id:
  "code-review"`)
- **THEN** the re-dispatch's runs land in the same directory and the
  latest metadata wins (per the recovery change's replace-with-latest
  semantics)
- **AND** no spec-review directory is touched

### Requirement: Mandatory Multi-Cycle Call Sites Pass Discriminators

**ID: DCI-FR-003** This requirement MUST be satisfied.

The command specifications that mandate multiple dispatches within one
conversation MUST instruct callers to pass an explicit
`correlation_id` per dispatch. `/uf.unleash` MUST use distinct IDs for
its spec-review and code-review dispatches. `/uf.address-feedback`
MUST use an item-indexed ID (e.g. `"address-feedback-3"`) for each
Tier 2 item's dispatch, matching its existing per-item
dispatch/consolidate mandate.

#### Scenario: address-feedback Tier 2 items finalize independently

- **GIVEN** `/uf.address-feedback` is triaging three Tier 2 items in
  one conversation, per its §2.3 mandate
- **WHEN** each item's dispatch is invoked with its own
  `correlation_id`
- **THEN** each item's consolidation resolves its own cycle and no
  item's consolidation co-mingles with another's
- **AND** all three finalize (or report orphaned warnings for their
  own runs) without cross-item interference
