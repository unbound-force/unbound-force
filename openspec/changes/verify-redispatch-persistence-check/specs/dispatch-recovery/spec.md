<!-- capability: dispatch-recovery
     change: verify-redispatch-persistence-check
     originating_issue: 771 -->

## ADDED Requirements

### Requirement: Persistence Verification Before Reporting redispatched

**ID: DR-FR-002** This requirement MUST be satisfied (restated).

`redispatch_failed_runs` MUST NOT report the `redispatched` outcome
for a plan entry whose replacement run file was not durably written
to its active path. If the replacement write or rename fails, the
prior run file archived under `superseded/` MUST be restored to its
active path; if restoration also fails, the entry MUST be reported as
an error outcome with an explicit operator-intervention-required
message naming the preserved archive path.

#### Scenario: Replacement write fails silently

- **GIVEN** a plan entry whose replacement run's write to the temp
  file or rename throws (mkdir, ENOSPC, EACCES, cross-device rename)
- **WHEN** `redispatch_failed_runs` processes the entry
- **THEN** the outcome is `error`, not `redispatched`
- **AND** the prior run file is restored to its active path (or the
  outcome names `superseded/<file>` for operator intervention)
- **AND** `redispatched_runs` does not count the entry

#### Scenario: Replacement succeeds

- **GIVEN** the replacement run persists successfully
- **WHEN** `redispatch_failed_runs` processes the entry
- **THEN** the outcome is `redispatched` with `new_run_id`,
  `new_status`, and submission counts from the persisted run file
