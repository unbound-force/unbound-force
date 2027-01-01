<!-- capability: scaffold
     change: uf-init-update-divisor-personas
     originating_issue: 1617 -->

Requirement numbering: SC-FR-001 through SC-FR-006 are
allocated by prior changes (review-council-multi-model-fanout
and successors); SC-FR-007 by model-matrix-delegation (issue
#887); SC-FR-008 through SC-FR-010 by
model-matrix-scaffold-deployment (issue #889); SC-FR-011
through SC-FR-015 by init-override-stubs-gitignore-sync
(issue #903); SC-FR-016 by heredoc-ban-escaped-and-ansic
(issue #1048); SC-FR-017 and SC-FR-018 by
warn-stale-agent-model-pins (issue #1286); SC-FR-019 by
fix-init-gitignore-gaps (issue #1465). SC-FR-020 is
allocated here; SC-FR-021 and above remain reserved for
future scaffold changes. This change modifies SC-FR-017
and SC-FR-018 in place and allocates SC-FR-020.

## ADDED Requirements

### Requirement: Shipped Divisor Personas Are Tool-Owned

**ID: SC-FR-020** This requirement MUST be satisfied.

The nine shipped Divisor persona assets under
`opencode/agents/divisor-*.md` MUST be tool-owned: the
scaffold ownership predicate `isToolOwned` MUST return
`true` for their embedded asset paths, so `uf init`
overwrites an existing deployed file when its on-disk
content differs from the embedded asset and reports it
under "updated". Only the shipped persona names are
affected because `isToolOwned` is called with embedded
asset paths; a repo's own agent files have no matching
embedded asset and MUST never be evaluated as tool-owned.
The `isToolOwned` comment MUST NOT claim that agent
files including Divisor personas are user-owned.

Scope of tool-owned personas: the nine basenames
currently present in `internal/scaffold/assets/opencode/
agents/divisor-*.md` (`divisor-adversary.md`,
`divisor-architect.md`, `divisor-curator.md`,
`divisor-envoy.md`, `divisor-guard.md`,
`divisor-herald.md`, `divisor-scribe.md`,
`divisor-sre.md`, `divisor-testing.md`). A rename or new
shipped persona that satisfies the same
`opencode/agents/divisor-*` prefix MUST also be
tool-owned; files outside that prefix MUST remain
user-owned.

Ownership semantics for the scaffold walk:

- When a tool-owned asset exists on disk and its
  content equals the embedded content (after marker
  insertion), the file MUST be listed under "skipped".
- When a tool-owned asset exists on disk and its
  content differs from the embedded content, the file
  MUST be overwritten and listed under "updated".
- When a user-owned file exists on disk, it MUST be
  listed under "skipped" regardless of content, unless
  `--force` is used.

Turning a persona off MUST remain review-matrix
configuration (issue #1616) and is out of scope here.

#### Scenario: Outdated shipped persona is updated

- **GIVEN** a repo whose
  `.opencode/agents/divisor-curator.md` contains the
  pre-`cfd5b68c` content (hard-coding
  `unbound-force/website` as the `gh issue create`
  target)
- **AND** the embedded asset for `divisor-curator.md`
  contains the fixed content
- **WHEN** the user runs `uf init` in that repo
- **THEN** `isToolOwned("opencode/agents/divisor-curator.md")`
  returns `true`
- **AND** `uf init` rewrites the file to the embedded
  content
- **AND** the file is listed under "updated"

#### Scenario: Current shipped persona is skipped

- **GIVEN** a repo whose
  `.opencode/agents/divisor-curator.md` is byte-identical
  to the embedded asset (after marker insertion)
- **WHEN** the user runs `uf init` in that repo
- **THEN** the file is listed under "skipped"
- **AND** its content is unchanged

#### Scenario: Non-shipped agent file is never touched

- **GIVEN** a repo whose `.opencode/agents/` contains
  `my-custom-agent.md` with arbitrary content and no
  matching embedded asset
- **WHEN** the user runs `uf init`
- **THEN** `my-custom-agent.md` is never evaluated as
  tool-owned
- **AND** its content is unchanged after `uf init` exits
- **AND** the scaffold walk does not create, overwrite,
  or delete it

#### Scenario: Non-persona shipped agents stay user-owned

- **GIVEN** the embedded asset
  `opencode/agents/cobalt-crush-dev.md`
- **WHEN** `isToolOwned` is called with that path
- **THEN** it returns `false`

## MODIFIED Requirements

### Requirement: Warn on stale model pins in agent files

**ID: SC-FR-017** This requirement MUST be satisfied.

`uf init` MUST scan deployed agent files and warn when a
file pins `model:` in its YAML frontmatter while its
embedded template no longer sets one. The check MUST be
read-only: it MUST NOT modify any agent file. The scan
MUST cover only user-owned agent files; shipped Divisor
personas (`opencode/agents/divisor-*.md`) MUST be
excluded from the stale-model-pin warning because they
are tool-owned per SC-FR-020 and refreshed on every
`uf init` when their content differs.

The check MUST be advisory and fail-open. Failures of
the check itself -- a glob error, an unreadable file,
malformed YAML frontmatter, a missing closing fence, or
a missing embedded template asset -- MUST NOT fail
`uf init`, MUST NOT change its exit status, and MUST NOT
affect `Run()`'s error return or `Result`; the affected
file is skipped silently, mirroring the resilience
contract of the existing `warnStaleCommandRefs` path.

Detection constraints (unchanged):

- Frontmatter is present only when the file's first
  line is exactly `---` and it ends at the next line
  that is exactly `---`; the lines between are parsed as
  YAML. CRLF line endings are normalized before fence
  matching. A file whose first line is not `---`, or
  whose closing fence is missing, has no frontmatter and
  produces no pin detection.
- Only a top-level, non-empty scalar string `model:`
  value counts as a pin. Empty, null, commented, or
  non-string values are not pins, and `model:` in body
  prose is not a pin.
- A deployed agent file whose basename has no matching
  embedded template asset MUST be skipped: staleness is
  defined only relative to a known template, and
  user-created custom agents MUST NOT produce warnings.
- The scan MUST build the deployed-file glob with
  `filepath.Join(TargetDir, ".opencode", "agents",
  "*.md")` (direct children only). The template lookup
  key MUST be the `filepath.Base` of a glob match,
  resolved against the embedded asset set -- never
  raw-concatenated into a filesystem path.
- The warning MUST print each pinned value as a single
  line with control characters and newlines collapsed to
  spaces, truncated to at most 200 runes with an
  ellipsis.

#### Scenario: Repo whose user-owned agent pins stale model

- **GIVEN** a repo whose
  `.opencode/agents/cobalt-crush-dev.md` frontmatter
  contains `model:` with
  `google-vertex-anthropic/claude-opus-4-6@default`
- **AND** the embedded template asset for
  `cobalt-crush-dev.md` has no `model:` key in its
  frontmatter
- **WHEN** the user runs `uf init` in that repo
- **THEN** `uf init` prints a warning naming the file
  (`cobalt-crush-dev.md`) and the pinned model value
- **AND** the warning states the file is user-owned and
  the pin must be removed by hand or kept on purpose
- **AND** the file's content is unchanged after
  `uf init` exits

#### Scenario: Shipped persona with stale model is not warned

- **GIVEN** a repo whose
  `.opencode/agents/divisor-curator.md` frontmatter
  contained a `model:` pin that the prior embedded
  template also contained (hypothetical)
- **AND** the current embedded template for
  `divisor-curator.md` no longer sets `model:`
- **WHEN** the user runs `uf init`
- **THEN** `uf init` does not print a stale-model-pin
  warning for `divisor-curator.md` (the file is
  tool-owned and was already refreshed per SC-FR-020)

#### Scenario: Repo with no pins or template still sets model

- **GIVEN** a repo whose every user-owned
  `.opencode/agents/*.md` either has no `model:` key in
  frontmatter, or whose template still sets `model:` for
  that same agent file
- **WHEN** the user runs `uf init`
- **THEN** `uf init` prints no stale-model-pin warning

Previously: `warnStaleAgentModelPins` scanned every
deployed agent file under `.opencode/agents/*.md` whose
basename matched an embedded template asset, including
the nine shipped Divisor personas, because those files
were user-owned per the prior `isToolOwned` rule. This
change narrows the scan to user-owned agent files only:
shipped `opencode/agents/divisor-*.md` personas are
tool-owned per SC-FR-020 and excluded from the
stale-model-pin warning, as they are already overwritten
when their content differs. Every other clause of
SC-FR-017 -- detection constraints, fail-open contract,
output formatting -- is unchanged.

### Requirement: Doctor advisory for stale model pins

**ID: SC-FR-018** This requirement MUST be satisfied.

`uf doctor` MUST include an advisory check that
surfaces the same stale-model-pin drift as `uf init`,
reusing the same deployed-vs-template comparison rather
than reimplementing it. The check MUST appear as a
Warn-severity result in the existing "Scaffolded Files"
check group, MUST report each affected agent file and
pinned model, and MUST NOT cause `uf doctor` to exit
non-zero because of that warning alone. When no stale
pins exist, the check MUST report Pass. The check MUST
cover only user-owned agent files; shipped Divisor
personas MUST be excluded per SC-FR-020. Check-internal
failures (glob, read, parse) MUST be skipped silently
and MUST NOT produce a Fail.

#### Scenario: Doctor surfaces stale pin in user-owned agent

- **GIVEN** a repo with a stale `model:` pin in a
  user-owned agent file as defined above
- **WHEN** the user runs `uf doctor`
- **THEN** the doctor output includes a warning for the
  affected agent file and pinned model
- **AND** `uf doctor` does not exit non-zero because of
  that warning alone

#### Scenario: Doctor does not warn for shipped persona

- **GIVEN** a repo where shipped `divisor-curator.md`
  would otherwise have shown a stale pin under the prior
  SC-FR-018 scope
- **WHEN** the user runs `uf doctor`
- **THEN** the doctor stale-pin check excludes
  `divisor-curator.md` and does not warn for it

#### Scenario: Doctor with no stale pins

- **GIVEN** a repo with no stale `model:` pins in
  user-owned agents
- **WHEN** the user runs `uf doctor`
- **THEN** the stale-pin check reports Pass

Previously: the doctor advisory scanned every deployed
agent file with a matching template asset, including the
nine shipped Divisor personas. This change narrows the
scan to user-owned agent files only, consistent with
SC-FR-017 as amended. The check group, severity, and
fail-open contract are unchanged.

## REMOVED Requirements

None.
<!-- scaffolded by uf vdev -->
