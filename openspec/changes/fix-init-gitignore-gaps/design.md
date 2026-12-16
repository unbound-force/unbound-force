# Design: fix-init-gitignore-gaps

## Context

`uf init` owns three gitignore surfaces, all landed by
`init-override-stubs-gitignore-sync` (design D6-D9, SC-FR-013
through SC-FR-015):

- **The managed root block.** `gitignoreBlock`
  (`internal/scaffold/scaffold.go:1500`) is delimited by the
  `gitignoreMarker` line and the `.unbound-force/` terminator line.
  `ensureGitignore` (`scaffold.go:1725`) appends the block when the
  marker is absent (created), leaves a byte-identical region alone
  (unchanged), and splices the canonical block over a stale region
  preserving surrounding content (upgraded) -- the SC-FR-014
  in-place upgrade. `extractManagedRegion` (`scaffold.go:1637`) is
  the single marker-to-terminator helper shared with the drift test
  `TestGitignoreBlock_RepositoryManagedRegionMatchesCanonical`
  (`scaffold_test.go:10866`), which pins this repo's own managed
  region to the constant byte-for-byte.
- **The scoped `.opencode/.gitignore`.** `ensureOpencodeGitignore`
  (`scaffold.go:1904`) deploys the canonical `opencodeGitignore`
  five-line constant (`scaffold.go:1630`). The merge path
  (file present) computes `missingOpencodeGitignoreLines`
  (`scaffold.go:1975`, exact line equality under trailing-`\r`
  normalization), appends only the missing canonical lines, retains
  every existing line, and reports upgraded with an
  "appended missing lines: ..." detail. It runs ungated by
  `DivisorOnly`, independently of the plugin-activation result, and
  is skipped under `--stealth` and in `--overrides` mode
  (`scaffold.go:386-421`).
- **The stealth exclude.** `stealthExcludePaths`
  (`scaffold_stealth.go:43`) hides `.opencode/`, `.specify/`,
  `openspec/`, `.uf/`, and `opencode.json` wholesale in
  `.git/info/exclude` during stealth trials.

Issue #1465 found two gaps. First, opencode's plugin activation
writes `.opencode/.gitignore` with `node_modules`, `package.json`,
`package-lock.json`, `bun.lock`, and `.gitignore`; the final line
makes the file ignore itself, and the merge path -- which retains
every existing line -- keeps it. `git status --porcelain --ignored
.opencode` lists `.gitignore` as `!!`, `git add -A` skips it, fresh
clones have no `.opencode/.gitignore`, and the `.vitest/`/`coverage/`
canonical lines never reach the committed tree. The same
opencode-written `package.json` line also leaves the merged file
ignoring `.opencode/package.json`, violating SC-FR-003 ("MUST NOT
ignore `package.json`") and hiding a tracked scaffolded asset in
exactly those broken checkouts. Second, `gitignoreBlock` misses
three paths uf's own tools write between init runs --
`.uf/gateway.pid` (gateway PID file; `internal/gateway/pid.go`,
`pidFileName` in `internal/gateway/gateway.go:38` writes
`<ProjectDir>/.uf/gateway.pid`), `.uf/replicator/replicator.log`,
and `.opencode/undefined/` (opencode run logs under an unresolved
path). The meta repo's root `.gitignore` carries all three only as
unmanaged local workarounds (`.gitignore:32-33`, `:77`, `:78`), so
fresh targets get none of them, and the dirt they cause makes
the agent dispatcher refuse to dispatch into agent checkouts.

Constitution alignment is assessed in the proposal; the decisions
below note where they lean on it (D1 and D6 on Observable Quality
dispositions, D1 on Testability seams, D4 on Composability).

## Goals / Non-Goals

### Goals

- Re-run `uf init` repairs the issue #1465 broken state: the
  `.gitignore` self-ignore line (and the `package.json` ignore
  line) is removed from an existing `.opencode/.gitignore`, even
  when no canonical line is missing, and the file becomes visible
  to git.
- Unknown user lines outside the removal set keep the existing
  byte-for-byte preservation guarantee.
- Fresh targets and next-re-run existing targets ignore
  `.uf/gateway.pid`, `.uf/replicator/replicator.log`, and
  `.opencode/undefined/` through the managed block -- existing
  repos via the already-built SC-FR-014 in-place upgrade, no new
  upgrade mechanism.
- This repo's root `.gitignore` carries the new lines inside its
  managed region (drift-test-enforced) and retires the redundant
  unmanaged workarounds.
- `uf doctor` detects the broken state in checkouts that have not
  re-run init yet, with a remediation that names the repair.
- Every behavior change is observable through the existing
  disposition/CheckResult surfaces and testable through the
  existing injected seams.

### Non-Goals

- Canonical `.opencode/.gitignore` content changes. The five
  canonical lines and the
  `TestPluginPackageInputs_GitignoreTracksCanonicalInputs`
  want-string (`scaffold_test.go:2081`) are untouched.
- Stealth-surface changes. `stealthExcludePaths` already hides
  `.uf/` and `.opencode/` wholesale during trials, so gateway,
  replicator, and `undefined/` noise is invisible there by design.
- General gitignore sanitization. Negations of canonical lines,
  substring matches, case variants, and user-authored patterns
  outside the enumerated removal set are untouched (the advisory
  A4 append-at-end precedence already neutralizes negations).
- Untracking already-committed runtime files in existing repos;
  the managed block only stops future tracking (the tracked-lock
  precedent: doctor warns, `git rm --cached` is the human's call).

## Decisions

### D1: Merge-path repair as a bounded removal step beside the append

`ensureOpencodeGitignore`'s merge path gains a second step beside
`missingOpencodeGitignoreLines`: a pure helper
(`subvertingOpencodeGitignoreLines`, parallel naming) that returns
the removal-set lines present in the file, plus a line-wise filter
that drops them. Mechanics:

- Line comparison reuses the existing semantics exactly: split on
  `\n`, trim one trailing `\r`, compare for equality against the
  removal set. No regex, no substrings, no case folding -- a line
  that merely contains `.gitignore` inside another pattern is a
  different gitignore rule and stays.
- The removal set is a package-level Go constant enumerated beside
  `opencodeGitignore`: `.gitignore`, `/.gitignore`,
  `package.json`, `/package.json`. Both anchor forms are listed
  because a leading slash is the same ignore restricted to the
  file's directory, and opencode's writer is not the only possible
  author.
- The rewritten file is the surviving lines in original order (each
  retaining its own `\r`), followed by the missing canonical lines
  appended at end of file under the existing trailing-newline
  guard. This preserves the advisory-A4 trade-off verbatim:
  appended canonical lines keep winning over earlier negations, and
  the removal never reorders anything.
- Disposition boundary: `unchanged` requires both no subverting
  lines and no missing canonical lines; either kind of work reports
  `upgraded`. The issue's reproduction (all canonical lines present
  plus the self-ignore) therefore reports upgraded and writes --
  the repair must not be silent.
- Detail format: the appended-only case keeps today's exact string
  ("appended missing lines: ...") so the existing
  `TestEnsureOpencodeGitignore_MergeSemantics` wantDetail cases keep
  failing only where behavior changed; removals join as
  "removed lines: ..." segments, both naming every line. Tests pin
  the exact strings.
- Creation path, canonical constant, `--stealth` /
  `--overrides` skips, and the failed-read/mkdir/write dispositions
  are untouched.

Observable Quality (constitution III): the repair is visible in the
run summary's detail, not an invisible file mutation. Testability
(IV): both helpers are pure functions table-testable without I/O,
and the writer keeps running through `opts.ReadFile`/`WriteFile`.

### D2: The removal set includes `package.json`

The issue names the self-ignore; the same opencode-written content
also carries `package.json`, and the merged file ignoring
`.opencode/package.json` contradicts SC-FR-003's existing MUST NOT
while hiding a tracked scaffolded asset (the manifest
`uf init` itself deploys) from `git add` in the fresh-target flows
gap 1 breaks. Dropping it enforces an existing requirement rather
than creating policy: the same writer, the same code path, the same
test surface, and the same class of harm (an opencode-written line
subverting the scaffold's deployment contract). The alternative --
repair only `.gitignore`/`/.gitignore` and leave the merged file
violating SC-FR-003 -- was rejected as knowingly shipping half the
defect. The carve-out's blast radius stays narrow because the set
is closed (D1): a user line like `foo.log` or `!coverage/` is
preserved exactly as before.

### D3: Root-block additions, placement, and form

`gitignoreBlock` gains three lines:

- `.uf/gateway.pid` and `.uf/replicator/replicator.log` join the
  runtime-data section (`.uf/dewey/dewey.log` is the singleton-log
  precedent for exact filenames; `*.db`/`*.lock` stay the
  precedent for file-family wildcards). The exact `replicator.log`
  spelling is the issue's primary form; the
  `.uf/replicator/*.log` wildcard alternative was rejected because
  the block upgrades in place anyway (SC-FR-014), so a future
  second log name is a one-line block addition with an existing
  delivery mechanism -- no need to widen today's pattern.
- `.opencode/undefined/` opens a small, clearly labeled opencode
  section (comment text carried over from the repo's existing
  workaround line) after the per-developer section. Placing it in
  the root block rather than the scoped `.opencode/.gitignore`
  follows the issue: it covers every deployment mode (full,
  divisor, overrides) uniformly and keeps working in exactly the
  broken checkouts where `.opencode/.gitignore` is itself absent.

The `.unbound-force/` terminator stays the block's final line --
the design D6 stability that lets older blocks upgrade in place is
what delivers these three lines to every existing scaffolded repo
on its next init run (Composability, constitution II: the upgrade
needs no new tooling on the target side).

### D4: Repo root `.gitignore` reconciliation

The drift test forces byte-parity, so the repo's managed region
gains the three lines wherever the constant puts them. The
unmanaged tail then drops the newly redundant entries: the bare
`gateway.pid` line (`:78`, superseded by the block's
`.uf/gateway.pid`, which is the only production path
`internal/gateway` writes) and the `.opencode/undefined/` pair
(`:32-33`, moved into the region). The root `*.log` net (`:77`)
stays: duplicate ignores are harmless in git's first-match-wins-for-
ignore semantics, and `*.log` keeps covering log noise from tools
outside the managed block -- `.uf/dewey/dewey.log` is already
doubly covered today, so keeping it is the status quo, not new
duplication.

### D5: Doctor check modeled on the tracked-lock advisory

A new `checkOpencodeGitignoreVisibility` joins
`checkScaffoldedFiles` (`checks.go:853`) rather than the Review
Plugins group: the file is a scaffold deployment, not a plugin
runtime artifact. Mechanics follow `checkTrackedPluginLock`
(`checks.go:2437`) line for line:

- probe: `git -C <TargetDir> check-ignore -q -- .opencode/.gitignore`
  (exit 0 ignored, 1 visible, anything else an error), run under
  `env LC_ALL=C` so the `gitNotARepositoryRe` signature stays
  stable across locales -- the signature check runs first so no
  real failure can masquerade as the outside-repository skip;
- `Options.ExecCmd` nil -- Pass, "not checked";
- file absent -- Fail with the `Run: uf init` hint, matching the
  group's `.specify/` and dcp.jsonc missing-artifact precedent;
- ignored -- Warn naming git and remediation `uf init` (the D1
  repair is the fix);
- visible -- Pass;
- other git failure -- Warn with the error and command output.

Severity calibration: Warn, not Fail, for the ignored file -- the
repo still works until the next tree-dirtying event, and doctor
must not block on an advisory state the next init repairs;
Fail for the absent file is the group's existing bar for missing
scaffold artifacts.

### D6: Mode surfaces unchanged

Full and `--divisor` runs get both repairs (both run
`ensureGitignore` and `ensureOpencodeGitignore`); `--overrides`
keeps creating only the stubs and the managed block and does not
touch `.opencode/.gitignore`; `--stealth` skips both writers and
already hides the runtime noise wholesale. No flag, mode gate, or
skip surface changes.

## Risks / Trade-offs

- **Removing a hand-authored `package.json` line surprises its
  author.** In a pre-existing opencode-only checkout that later
  runs `uf init`, the merge now drops that line. Accepted:
  `uf init` deploys its own tracked `.opencode/package.json` into
  that directory as a scaffolded asset, so leaving it ignored
  reproduces exactly the invisible-tracked-asset defect this change
  repairs; SC-FR-003 already forbids the deployed file from
  ignoring the manifest. The upgraded disposition names the removal
  in its detail, so the action is never silent.
- **The drift test makes the repo `.gitignore` and the constant a
  single edit unit.** True today already; the three-line addition
  lands as one coordinated change and the suite names the file on a
  miss. Accepted -- it is the mechanism that keeps this repo a
  truthful reference deployment.
- **Doctor warns on tracked-but-line-carrying files.**
  `git check-ignore` reports pattern matches regardless of tracking
  status, so a committed `.opencode/.gitignore` that still carries
  a stray self-ignore warns even though tracking protects it.
  Accepted at Warn severity: the line suppresses `git add` for the
  file in any future re-clone flow and the next init removes it.
- **`.opencode/undefined/` is another tool's defect.** We ignore it
  rather than fix opencode. Accepted: the block exists to keep
  agent checkouts clean regardless of upstream behavior, and the
  entry is a labeled section that can be retired when opencode
  resolves its path.
- **No backfill for already-committed runtime files.** Repos that
  already committed a gateway PID or replicator log keep it tracked
  until a human runs `git rm --cached`; gitignore never untracks.
  Accepted and precedented (tracked-lock handling): doctor warns on
  adjacent tracked-lock states; runtime-file untracking stays a
  human decision outside this change's blast radius.
