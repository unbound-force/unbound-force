<!-- capability: scaffold
     change: init-retry-model-run
     originating_issue: 1750 -->

Requirement numbering: this delta allocates
SC-FR-021 ("Retry the model run when checks fail") through
SC-FR-024 ("Timeout and attempt budget"). Requirements
SC-FR-021 to SC-FR-024 live in this file. SC-FR-001 through
SC-FR-006 are allocated by prior changes (review-council-
multi-model-fanout and successors); SC-FR-007 by
model-matrix-delegation (issue #887); SC-FR-008 through
SC-FR-010 by model-matrix-scaffold-deployment (issue #889);
SC-FR-011 through SC-FR-015 by
init-override-stubs-gitignore-sync (issue #903); SC-FR-016
by heredoc-ban-escaped-and-ansic; SC-FR-017 and SC-FR-018
by warn-stale-agent-model-pins; SC-FR-019 by
fix-init-gitignore-gaps (issue #1465); SC-FR-020 by
uf-init-update-divisor-personas. SC-FR-025 and above remain
reserved for future scaffold changes.

## ADDED Requirements

### Requirement: Retry the model run when checks fail

**ID: SC-FR-021** This requirement MUST be satisfied.

When `uf init` needs a customization refresh, `stage` MUST
retry the model run when `checkStaged` fails after a
successful `opencode run`, dispatching on whether the model
made edits. The retry MUST happen in staging and the repo
MUST remain unchanged until a retry passes all checks. The
checks themselves MUST NOT be weakened.

- If the model made edits (any file in `after` differs from
  `before`, ignoring OpenCode's own paths filtered by
  `snapshotStaging`), `stage` MUST keep the same staging
  directory, surface the `problems` list to the model in a
  bounded rendering (per-entry and total caps with a
  truncation marker, as named constants), and run `opencode`
  again there, then re-check.
- If the model made no edits (`before` equals `after`), `stage`
  MUST discard that staging directory and restart from fresh
  stock generation.

Staging-lifecycle failures MUST fail fast with their error
and MUST NOT be classified as check failures for retry: the
model run returning a non-zero error, stock generation
failing, staging-directory removal failing, the repair
sidecar failing to write, or snapshotting failing (including
symlink or non-regular-file rejection). The repair sidecar
MUST be written inside the staging directory via
`filepath.Join`, never string concatenation, and MUST be
excluded from staging snapshots (the same ignore contract
`snapshotStaging` applies to `.git` and OpenCode's own
files) so it never affects edit detection, checks, or
installed files.

A run that fails checks once and is repaired on a subsequent
attempt MUST install the files.

#### Scenario: Repaired after one failure

- **GIVEN** a repo whose refresh run finishes but reports a
  failed check (a missing customization rule or a changed
  stock line)
- **WHEN** `uf init` retries with the failed-check list
- **AND** the retry passes all checks
- **THEN** `uf init` installs the refreshed files and the
  lock records their hashes

#### Scenario: No-edits run is restarted

- **GIVEN** a repo whose refresh run finishes without
  editing any file, so the checks report missing rules
- **WHEN** `uf init` retries
- **THEN** the retry starts from freshly generated stock and
  does not feed the failed-check list to the model

### Requirement: Early-stop diagnostic

**ID: SC-FR-022** This requirement MUST be satisfied.

When the model made no edits, the error after exhaustion (and
the per-attempt log) MUST name that cause first — "model made
no edits (likely stopped early)" — before the missing-
customization list. When the model made edits, the error MUST
list the `problems` messages as today. If the combined output
contains a `length` finish reason — matched case-sensitively
as one of two exact phrases, "reason" followed by a
backticked `length` (the sequence "reason `length`") or
"finish_reason: length" — it SHOULD be appended to the
early-stop note; a bare occurrence of the word "length" MUST
NOT trigger the suffix, and absence of both phrases MUST NOT
suppress the diagnostic.

#### Scenario: Early stop surfaced

- **GIVEN** a refresh where every attempt finishes without
  editing any file, so the checks keep failing
- **WHEN** `uf init` exhausts its attempts
- **THEN** the error names the early stop (no edits / stopped
  early) as the primary cause

#### Scenario: Edited failure lists checks

- **GIVEN** a refresh whose attempts edited files but failed
  their checks
- **WHEN** the error is reported (after exhaustion or on a
  non-retried failure)
- **THEN** the error lists the failing check messages

### Requirement: Exhaustion leaves repo unchanged

**ID: SC-FR-023** This requirement MUST be satisfied.

When all attempts are exhausted without passing checks, `uf
init` MUST exit non-zero and the repo's files and lock MUST
be as they were before the refresh. This is the same guarantee
as the current single-attempt path.

#### Scenario: Exhausted retries change nothing

- **GIVEN** a repo needing a refresh where every attempt
  fails its checks
- **WHEN** `uf init` exhausts its attempts
- **THEN** the repo's files and lock are exactly as before
  the refresh and the exit code is non-zero

#### Scenario: Transport failure is not retried

- **GIVEN** a refresh whose model run fails outright
  (credentials, timeout, missing model)
- **WHEN** `uf init` runs
- **THEN** it fails fast with that error, does not retry, and
  the repo is unchanged

### Requirement: Timeout and attempt budget

**ID: SC-FR-024** This requirement MUST be satisfied.

`stage` MUST bound total attempts (at most 3: initial plus up
to 2 retries) and total wall-clock time (the existing
`customizationTimeout`, raised on purpose to 40 minutes so
up to three 7-10 minute runs plus overhead fit — three
10-minute runs at the edge). Each `opencode run` MUST
inherit the parent `context.Context` so the timeout applies
to the whole loop. When the context deadline fires, `stage`
MUST return `context.DeadlineExceeded` with no repo changes
and MUST remove the current attempt's staging directory so
repeated invocations cannot leak temp directories.

The attempt cap and timeout MUST be named package-level
configuration points (declared `var`, not `const`) so tests
substitute lower values and restore them (`t.Cleanup`);
production code treats them as fixed.

#### Scenario: Budget respected

- **GIVEN** a refresh where each retry keeps failing checks
- **WHEN** the attempt cap is reached or the timeout fires
- **THEN** no further attempt starts and the error names
  exhaustion or deadline

## MODIFIED Requirements

None.

## REMOVED Requirements

None.

<!-- scaffolded by uf vdev -->
