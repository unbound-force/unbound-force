<!-- capability: scaffold
     change: warn-stale-agent-model-pins
     originating_issue: 1286 -->

Requirement numbering: SC-FR-001 through SC-FR-006 are
allocated by prior changes (review-council-multi-model-fanout
and successors); SC-FR-007 by model-matrix-delegation (issue
#887); SC-FR-008 through SC-FR-010 by
model-matrix-scaffold-deployment (issue #889); SC-FR-011
through SC-FR-015 by init-override-stubs-gitignore-sync
(issue #903); SC-FR-016 by heredoc-ban-escaped-and-ansic
(issue #1048). SC-FR-017 and SC-FR-018 are allocated here;
future scaffold changes continue at SC-FR-019. Sibling
capabilities: model-matrix loading and selection semantics
(MM-FR-001 through MM-FR-008) and review-matrix override
semantics are unchanged by this change.

## ADDED Requirements

### Requirement: Warn on stale model pins in agent files

**ID: SC-FR-017** This requirement MUST be satisfied.

`uf init` MUST scan deployed agent files and warn when a file
pins `model:` in its YAML frontmatter while its embedded
template no longer sets one. The check MUST be read-only: it
MUST NOT modify any agent file.

The check MUST be advisory and fail-open. Failures of the
check itself — a glob error, an unreadable file, malformed
YAML frontmatter, a missing closing fence, or a missing
embedded template asset — MUST NOT fail `uf init`, MUST NOT
change its exit status, and MUST NOT affect `Run()`'s error
return or `Result`; the affected file is skipped silently,
mirroring the resilience contract of the existing
`warnStaleCommandRefs` path.

Detection constraints:

- Frontmatter is present only when the file's first line is
  exactly `---` and it ends at the next line that is exactly
  `---`; the lines between are parsed as YAML. CRLF line
  endings are normalized before fence matching. A file whose
  first line is not `---`, or whose closing fence is missing,
  has no frontmatter and produces no pin detection.
- Only a top-level, non-empty scalar string `model:` value
  counts as a pin. Empty, null, commented, or non-string
  values are not pins, and `model:` in body prose is not a
  pin.
- A deployed agent file whose basename has no matching
  embedded template asset MUST be skipped: staleness is
  defined only relative to a known template, and
  user-created custom agents MUST NOT produce warnings.
- The scan MUST build the deployed-file glob with
  `filepath.Join(TargetDir, ".opencode", "agents", "*.md")`
  (direct children only). The template lookup key MUST be the
  `filepath.Base` of a glob match, resolved against the
  embedded asset set — never raw-concatenated into a
  filesystem path.
- The warning MUST print each pinned value as a single line
  with control characters and newlines collapsed to spaces,
  truncated to at most 200 runes with an ellipsis.

#### Scenario: Repo whose agent file pins stale model

- **GIVEN** a repo whose `.opencode/agents/cobalt-crush-dev.md`
  frontmatter contains `model:`
  `google-vertex-anthropic/claude-opus-4-6@default`
- **AND** the embedded template asset for
  `cobalt-crush-dev.md` has no `model:` key in its frontmatter
- **WHEN** the user runs `uf init` in that repo
- **THEN** `uf init` prints a warning naming the file
  (`cobalt-crush-dev.md`) and the pinned model value
- **AND** the warning states the file is user-owned and the pin
  must be removed by hand or kept on purpose
- **AND** the file's content is unchanged after `uf init` exits

#### Scenario: Repo with no pins or template still sets model

- **GIVEN** a repo whose every `.opencode/agents/*.md` either
  has no `model:` key in frontmatter, or whose template still
  sets `model:` for that same agent file
- **WHEN** the user runs `uf init`
- **THEN** `uf init` prints no stale-model-pin warning

#### Scenario: model mention outside frontmatter is not flagged

- **GIVEN** a deployed agent file whose body prose contains
  the string `model:` but whose YAML frontmatter has no
  `model:` key
- **WHEN** the user runs `uf init`
- **THEN** `uf init` does not report a stale pin for that file

#### Scenario: No agent files

- **GIVEN** a repo with no `.opencode/agents/` directory or
  with an empty agents directory
- **WHEN** the user runs `uf init`
- **THEN** `uf init` prints no stale-model-pin warning and
  exits with the same status as before this change

#### Scenario: Deployed file with no matching template

- **GIVEN** a deployed agent file
  `.opencode/agents/my-custom-agent.md` whose frontmatter
  contains `model:` and whose basename has no matching
  embedded template asset
- **WHEN** the user runs `uf init`
- **THEN** `uf init` prints no stale-model-pin warning for
  that file

#### Scenario: Check failures never fail uf init

- **GIVEN** a repo where the agents glob errors, or a deployed
  agent file is unreadable, or its frontmatter is malformed
  YAML or missing its closing fence
- **WHEN** the user runs `uf init`
- **THEN** `uf init` skips the affected file silently, returns
  the same error result it would without the check, and exits
  with the same status as before this change

### Requirement: Doctor advisory for stale model pins

**ID: SC-FR-018** This requirement MUST be satisfied.

`uf doctor` MUST include an advisory check that surfaces the
same stale-model-pin drift as `uf init`, reusing the same
deployed-vs-template comparison rather than reimplementing it.
The check MUST appear as a Warn-severity result in the
existing "Scaffolded Files" check group, MUST report each
affected agent file and pinned model, and MUST NOT cause
`uf doctor` to exit non-zero because of that warning alone.
When no stale pins exist, the check MUST report Pass.
Check-internal failures (glob, read, parse) MUST be skipped
silently and MUST NOT produce a Fail.

#### Scenario: Doctor surfaces stale pin

- **GIVEN** a repo with a stale `model:` pin as defined above
- **WHEN** the user runs `uf doctor`
- **THEN** the doctor output includes a warning for the
  affected agent file and pinned model
- **AND** `uf doctor` does not exit non-zero because of that
  warning alone

#### Scenario: Doctor with no stale pins

- **GIVEN** a repo with no stale `model:` pins
- **WHEN** the user runs `uf doctor`
- **THEN** the stale-pin check reports Pass

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
