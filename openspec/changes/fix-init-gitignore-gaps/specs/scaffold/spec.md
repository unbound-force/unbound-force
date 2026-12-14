<!-- capability: scaffold
     change: fix-init-gitignore-gaps
     originating_issue: 1465 -->

Requirement numbering: SC-FR-001 through SC-FR-006 are allocated by
prior changes (review-council-multi-model-fanout and successors);
SC-FR-007 by model-matrix-delegation (issue #887); SC-FR-008 through
SC-FR-010 by model-matrix-scaffold-deployment (issue #889);
SC-FR-011 through SC-FR-015 by init-override-stubs-gitignore-sync
(issue #903); SC-FR-016 by heredoc-ban-escaped-and-ansic; SC-FR-017
and SC-FR-018 by warn-stale-agent-model-pins. SC-FR-019 is allocated
here; SC-FR-020 and above remain reserved for future scaffold
changes. This change modifies SC-FR-013 and SC-FR-015 in place (the
stop-shipping-plugin-lock unarchived-sibling precedent) and allocates
SC-FR-019.

## ADDED Requirements

### Requirement: OpenCode Ignore Visibility Doctor Check

**ID: SC-FR-019** This requirement MUST be satisfied.

`uf doctor` MUST detect the broken state issue #1465 leaves behind in
existing checkouts: an `.opencode/.gitignore` that exists but is
ignored by git, so the file uf deployed never reaches a commit:

- the check MUST run in the Scaffolded Files group (the
  `checkScaffoldedFiles` group in `internal/doctor/checks.go`) and
  report a single `CheckResult` named for `.opencode/.gitignore`;
- when `.opencode/.gitignore` is absent, the check MUST Fail with a
  remediation naming a `uf init` run, consistent with the group's
  other missing-scaffold-artifact checks (`.specify/`,
  `.opencode/dcp.jsonc`);
- when the file exists and git's ignore machinery reports it as
  ignored (for example `git check-ignore` exiting zero for the
  path), the check MUST Warn with a message naming git as the
  cause and a remediation naming a `uf init` re-run -- the SC-FR-015
  merge-path repair removes the subverting line on the next init;
- when the file exists and is visible to git, the check MUST Pass;
- outside a git repository the check MUST Pass reporting the skip,
  using the same stable not-a-repository signature as
  `checkTrackedPluginLock` (LC_ALL=C; a command failure MUST never
  masquerade as the outside-a-repository skip);
- a git command failure other than the not-a-repository signature
  MUST Warn with the underlying error and command output in the
  message;
- when no command executor is injected (`Options.ExecCmd` nil), the
  check MUST Pass reporting "not checked" (the nil-ExecCmd guard the
  tracked-lock check established).

#### Scenario: Self-ignored file warns with the repair

- **GIVEN** a scaffolded repository whose `.opencode/.gitignore`
  contains the opencode-written `.gitignore` self-ignore line and no
  other subverting content
- **WHEN** `uf doctor` runs
- **THEN** the `.opencode/.gitignore` check warns naming git and the
  remediation names `uf init`

#### Scenario: Visible file passes

- **GIVEN** a scaffolded repository whose `.opencode/.gitignore` is
  committed or untracked but not ignored
- **WHEN** `uf doctor` runs
- **THEN** the `.opencode/.gitignore` check passes

#### Scenario: Absent file fails with the init hint

- **GIVEN** a directory with no `.opencode/.gitignore`
- **WHEN** `uf doctor` runs
- **THEN** the check fails and the remediation names `uf init`

#### Scenario: Not a repository skips as pass

- **GIVEN** a target directory outside any git repository
- **WHEN** `uf doctor` runs the visibility check
- **THEN** the check passes reporting the not-a-repository skip

#### Scenario: Git failure warns with the underlying error

- **GIVEN** a target directory where the git visibility probe fails
  with an error other than the not-a-repository signature
- **WHEN** `uf doctor` runs the visibility check
- **THEN** the check warns and the message carries the underlying
  error and command output

## MODIFIED Requirements

### Requirement: Gitignore Block Pattern Currency

**ID: SC-FR-013** This requirement MUST be satisfied.

The scaffolded managed gitignore block MUST stay current with the
runtime and per-developer paths Unbound Force tools create in target
repositories:

- `gitignoreBlock` MUST include `.uf/config.yaml`,
  `.uf/dewey/config.yaml`, `.uf/sibling-clones/`,
  `.uf/sibling-cache/`, `.uf/feedback/`, and `.uf/progress/`,
  grouped semantically with the existing `.uf/` sections;
- `gitignoreBlock` MUST also include the runtime paths uf's own
  tools write between init runs: `.uf/gateway.pid` (the uf gateway
  PID file, `internal/gateway/pid.go`), `.uf/replicator/
  replicator.log` (the replicator log, mirroring the
  `.uf/dewey/dewey.log` singleton-log precedent), and
  `.opencode/undefined/` (opencode run logs written under an
  unresolved path), grouped into the runtime-data section and a
  clearly labeled opencode section respectively;
- `gitignoreBlock` MUST NOT include `.gaze/` (gaze is a separate
  hero not deployed by `uf init`);
- the `.unbound-force/` terminator line MUST remain the block's
  final line (the design D6 terminator stability that makes
  in-place upgrades possible);
- a scaffold drift test MUST assert that this repository's own
  managed block -- the marker line through the `.unbound-force/`
  terminator line in the repo root `.gitignore` -- equals
  `gitignoreBlock` byte-for-byte, using the same managed-region
  extraction helper the replacement logic (SC-FR-014) uses, so
  scaffold-to-repo drift fails the suite naming the file;
- the repo root `.gitignore` managed region MUST contain no
  duplicated pattern, and its unmanaged tail MUST NOT keep entries
  the managed block now covers -- the bare `gateway.pid` line
  (superseded by `.uf/gateway.pid`) and the `.opencode/undefined/`
  pair are removed. The root `*.log` broad net MAY remain: duplicate
  ignores are harmless, and it keeps covering log noise from tools
  outside the managed block (the `.uf/dewey/dewey.log` precedent is
  already doubly covered today).

#### Scenario: Fresh target ignores all runtime paths

- **GIVEN** an empty target directory
- **WHEN** `uf init` runs and appends the managed block
- **THEN** the block contains `.uf/config.yaml`,
  `.uf/dewey/config.yaml`, `.uf/sibling-clones/`,
  `.uf/sibling-cache/`, `.uf/feedback/`, and `.uf/progress/`

#### Scenario: Fresh target ignores the tool runtime paths

- **GIVEN** an empty target directory
- **WHEN** `uf init` runs and appends the managed block
- **THEN** the block contains `.uf/gateway.pid`,
  `.uf/replicator/replicator.log`, and `.opencode/undefined/`

#### Scenario: Existing managed block upgrades to the runtime paths

- **GIVEN** a scaffolded repository whose managed block predates the
  three tool runtime paths
- **WHEN** `uf init` re-runs
- **THEN** the managed region is rewritten in place per SC-FR-014 to
  contain all three paths and the `.gitignore` disposition reports
  upgraded

#### Scenario: Repo-local workarounds are retired

- **GIVEN** this repository's root `.gitignore` after the change
- **WHEN** its unmanaged tail is enumerated
- **THEN** the bare `gateway.pid` entry and the
  `.opencode/undefined/` entry appear only inside the managed
  region, and no other managed pattern appears outside the region

#### Scenario: Gaze directory stays out of the block

- **GIVEN** the canonical `gitignoreBlock`
- **WHEN** its patterns are enumerated
- **THEN** `.gaze/` is not among them

#### Scenario: Sibling section no longer contradicts the block

- **GIVEN** a repository scaffolded by `uf init`
- **WHEN** the scaffolded AGENTS.md sibling-repositories section
  states that clones and caches live under `.uf/sibling-clones/`
  and `.uf/sibling-cache/` as gitignored paths
- **THEN** the deployed managed block ignores both paths

#### Scenario: Drift between repo and scaffold fails the suite

- **GIVEN** the repo root `.gitignore` managed region differs from
  `gitignoreBlock` by one pattern
- **WHEN** the drift test runs
- **THEN** it fails naming `.gitignore` as the drifted file

Previously: the requirement enumerated `.uf/config.yaml`,
`.uf/dewey/config.yaml`, `.uf/sibling-clones/`,
`.uf/sibling-cache/`, `.uf/feedback/`, and `.uf/progress/` as
mandatory managed-block patterns, excluded `.gaze/`, pinned the
repo-to-scaffold drift test, and required the repo root managed
region to carry no duplicated pattern. This change extends the
enumeration with the three runtime paths uf's own tools write
between init runs (`.uf/gateway.pid`,
`.uf/replicator/replicator.log`, `.opencode/undefined/`) and retires
the repo-local workarounds those paths made redundant; every other
clause is unchanged.

### Requirement: OpenCode Directory Ignore Sub-Tool

**ID: SC-FR-015** This requirement MUST be satisfied.

The scaffold MUST deploy `.opencode/.gitignore` so that
plugin-dependency and test-output noise inside `.opencode/` is
ignored in fresh targets:

- the file MUST be written from Go code (a Go string constant in the
  scaffold engine) because Go's `//go:embed` excludes dotfiles from
  directory matches and the embedded assets tree cannot carry it;
- the canonical `.opencode/.gitignore` in this repository MUST
  contain exactly `node_modules`, `bun.lock`, `package-lock.json`,
  `.vitest/`, and `coverage/` (one per line; `package-lock.json`
  joined the set through the stop-shipping-plugin-lock
  reconciliation), and the deployed content MUST equal the canonical
  content, pinned by the existing canonical-inputs test's
  want-string;
- the sub-tool MUST run independently of the review-plugin
  activation result (the install may fail or be skipped while
  `node_modules/` can still appear);
- the writer MUST be idempotent. When the file exists the writer
  MUST perform both merge steps:
  - removal: every line equal, after trailing-carriage-return
    normalization, to one of `.gitignore`, `/.gitignore`,
    `package.json`, or `/package.json` MUST be removed from the
    file. The removal set is closed and enumerated in the scaffold
    engine beside the canonical constant -- it MUST NOT grow
    pattern-matching, substring, or case-insensitive behavior:
    `.gitignore` and `/.gitignore` ignore the deployed file itself
    (issue #1465), and `package.json` and `/package.json` ignore
    the tracked plugin manifest SC-FR-003 requires stay visible.
    Lines merely containing these strings as substrings MUST be
    retained;
  - append: only canonical lines missing from the file are appended
    at end of file, and every existing line outside the removal set
    is retained in place;
  - when neither step has work to do the file MUST be left
    untouched and the run MUST report the unchanged disposition; a
    file requiring either step MUST be rewritten and the run MUST
    report the upgraded disposition with a detail naming every
    removed line and every appended canonical line;
- deployment MUST run in full mode and `--divisor` mode (both run
  plugin activation inside `.opencode/`) and MUST be skipped under
  `--stealth` (the wholesale `.opencode/` exclusion already keeps
  the tree clean there) and in `--overrides` mode (SC-FR-012
  restricts that mode to the stubs and the managed block).

#### Scenario: Fresh target gets the opencode ignore file

- **GIVEN** an empty target directory
- **WHEN** `uf init` runs in full mode
- **THEN** `.opencode/.gitignore` is created with exactly the
  canonical five lines

#### Scenario: User lines preserved, canonical lines added

- **GIVEN** an existing `.opencode/.gitignore` containing a user
  line `foo.log` and the canonical line `node_modules`
- **WHEN** `uf init` runs
- **THEN** `foo.log` and `node_modules` are retained, the other
  canonical lines are appended, and no user line outside the
  removal set is removed

#### Scenario: Opencode-written self-ignore is repaired

- **GIVEN** an existing `.opencode/.gitignore` written by opencode's
  plugin activation, containing `node_modules`, `package.json`,
  `package-lock.json`, `bun.lock`, and `.gitignore`
- **WHEN** `uf init` runs
- **THEN** the `.gitignore` and `package.json` lines are removed,
  the other lines are retained in place, the missing canonical lines
  `.vitest/` and `coverage/` are appended, and the disposition
  reports upgraded with a detail naming the removed and appended
  lines

#### Scenario: Repair runs with no canonical lines missing

- **GIVEN** an existing `.opencode/.gitignore` containing all five
  canonical lines plus the `.gitignore` self-ignore line and nothing
  else
- **WHEN** `uf init` runs
- **THEN** the self-ignore line is removed, the five canonical lines
  are retained, and the disposition reports upgraded -- not
  unchanged

#### Scenario: Repaired file is visible to git

- **GIVEN** the repaired `.opencode/.gitignore` from the scenarios
  above in a git repository
- **WHEN** `git status --porcelain --ignored .opencode` runs
- **THEN** `.gitignore` is not listed as ignored

#### Scenario: Clean canonical file stays unchanged

- **GIVEN** an `.opencode/.gitignore` byte-identical to the
  canonical content
- **WHEN** `uf init` runs
- **THEN** the file is left untouched, no write occurs, and the
  disposition reports unchanged

#### Scenario: Deployment survives plugin-activation failure

- **GIVEN** a target where review-plugin activation fails (for
  example, install errors)
- **WHEN** `uf init` runs
- **THEN** `.opencode/.gitignore` is still written and its
  disposition is reported

Previously: the merge semantics required the writer to be idempotent
and preserve unknown user lines -- when the file exists, only
canonical lines missing from it are appended, and existing user
lines are retained in place; every other clause (Go constant content,
independence from the activation result, mode surfaces) was as
above. This change adds a removal step to the merge path: a closed,
constant-enumerated set of subverting lines is dropped whenever
present, because those lines -- written by opencode's plugin
activation -- make the deployed file invisible to git (the
`.gitignore` self-ignore, issue #1465) or hide the tracked plugin
manifest (the `package.json` line, which SC-FR-003 already forbids
the deployed file from ignoring). Unknown user lines outside the
enumerated set remain preserved byte-for-byte, and the
advisory-A4 append-at-end semantics are unchanged.

## REMOVED Requirements

None. No scaffold requirement is removed; SC-FR-013 and SC-FR-015
are modified in place and every retained scenario of both
requirements remains satisfied.
