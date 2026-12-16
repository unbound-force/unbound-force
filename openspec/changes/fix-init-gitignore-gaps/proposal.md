<!-- originating_issue: 1465 is recorded in .openspec.yaml; /uf.finale
     emits `Closes #1465` in the PR body. The repo documentation issue
     filed per the AGENTS.md documentation gate is filed during
     implementation; its number joins the PR body at that time. -->

## Why

Repositories scaffolded with `uf init` end up with uncommitted runtime
files. Issue #1465 traced it to two independent gaps in the scaffold's
gitignore seam, both left behind by the
`init-override-stubs-gitignore-sync` change (design D6-D9, SC-FR-013
through SC-FR-015).

**Gap 1 -- `.opencode/.gitignore` ignores itself.** When plugin
activation runs, opencode writes `.opencode/.gitignore` with the lines
`node_modules`, `package.json`, `package-lock.json`, `bun.lock`, and
`.gitignore`. That final `.gitignore` line makes the file ignore
itself. `ensureOpencodeGitignore`
(`internal/scaffold/scaffold.go:1904`, SC-FR-015, design D9) runs after
that, finds the file present, and takes the merge path: it appends only
the canonical lines that are missing and retains every existing line
-- including the self-ignore. The file uf meant to deploy stays
ignored, `git add -A` skips it, and the scaffold commit ships without
it. Reproduced with uf 0.25.0 on a fresh clone of uf-scaffolded repos:
`unbound-force init` reports ".opencode/.gitignore upgraded (appended
missing lines: .vitest/, coverage/)" and
`git status --porcelain --ignored .opencode` still lists `.gitignore`
as ignored (`!!`). A fresh clone of the committed repo has no
`.opencode/.gitignore` at all until opencode or uf runs, and the
canonical entries (`.vitest/`, `coverage/`) never reach the committed
tree. The same opencode-written lines also include `package.json`,
which puts the merged file in direct violation of SC-FR-003
(".opencode/.gitignore ... MUST NOT ignore `package.json`") and hides
the tracked plugin manifest from `git add` in exactly the broken
checkouts this change repairs.

**Gap 2 -- the managed root `.gitignore` block misses uf's own
runtime files.** `gitignoreBlock` (`scaffold.go:1500`, SC-FR-013)
covers the `.uf/` databases, caches, locks, and override files, but
misses three paths uf's own tools write at runtime:
`.uf/gateway.pid` (the uf gateway PID file,
`internal/gateway/pid.go`, `internal/gateway/gateway.go:38`),
`.uf/replicator/replicator.log` (replicator, per the `*.db`/`*.lock`
family already governed for that directory), and `.opencode/undefined/`
(opencode run logs written to an unresolved path). The meta repo's own
root `.gitignore` ignores all three -- but only through unmanaged
local workaround lines outside the managed block (`.gitignore:32-33`,
`:77`, `:78`), so fresh targets get none of them. Left out, these
runtime files make agent checkouts dirty, and the agent dispatcher refuses to
dispatch into a dirty checkout.

Done means (issue #1465): a re-run of `unbound-force init` on a repo
whose `.opencode/.gitignore` carries the opencode-written self-ignore
removes that line (and the `package.json` line), so
`git status --porcelain --ignored .opencode` no longer lists
`.gitignore` as ignored and the file -- plus the tracked
`.opencode/package.json` -- becomes committable; a fresh full `uf
init` in an empty directory produces a `.gitignore` whose managed
block ignores `.uf/gateway.pid`, `.uf/replicator/replicator.log`, and
`.opencode/undefined/`; repositories with an older managed block pick
the three new lines up through the existing managed-region upgrade
(SC-FR-014) reporting the `upgraded` disposition; `uf doctor` warns
when `.opencode/.gitignore` exists but git ignores it, naming the
repair; the repo's own root `.gitignore` carries the new lines inside
its managed region and is pinned byte-for-byte to `gitignoreBlock` by
the existing drift test; `make check` passes end to end.

## What Changes

1. **Merge-path self-ignore repair (SC-FR-015 modification)** -- the
   `ensureOpencodeGitignore` merge path gains a removal step beside
   the existing append step. A closed, constant-enumerated set of
   lines is dropped whenever present: the self-ignore lines
   (`.gitignore`, `/.gitignore`) and the plugin-manifest ignore lines
   (`package.json`, `/package.json`, enforcing SC-FR-003's existing
   MUST NOT). The unchanged disposition now requires both no missing
   canonical lines AND no subverting lines; otherwise the file is
   rewritten (subverting lines filtered out, missing canonical lines
   appended, every other user line retained in place) and reports
   `upgraded` with a detail naming both the removed and the appended
   lines. The removal repairs the issue's broken state even when no
   canonical line is missing -- the exact reproduction case. Canonical
   content, creation path, skip surfaces (`--stealth`,
   `--overrides`), and error dispositions are unchanged.

2. **Managed block pattern currency (SC-FR-013 modification)** --
   `gitignoreBlock` gains three patterns: `.uf/gateway.pid` and
   `.uf/replicator/replicator.log` in the runtime-data section (the
   `.uf/dewey/dewey.log` singleton-log precedent), and
   `.opencode/undefined/` in a new opencode-runtime section. The
   `.unbound-force/` terminator stays the block's final line (design
   D6 terminator stability). Existing scaffolded repos upgrade in
   place via the existing SC-FR-014 stale-region rewrite -- no new
   upgrade mechanism.

3. **Repo root `.gitignore` reconciliation** -- the meta repo's own
   managed region gains the three lines (byte-parity with
   `gitignoreBlock`, enforced by
   `TestGitignoreBlock_RepositoryManagedRegionMatchesCanonical`,
   `scaffold_test.go:10866`); the now-redundant unmanaged workarounds
   are dropped: the bare `gateway.pid` line (`.gitignore:78`) and the
   `.opencode/undefined/` pair (`.gitignore:32-33`). The root `*.log`
   broad net stays: duplicate ignores are harmless, and it keeps
   covering logs from tools outside the managed block (the
   `.uf/dewey/dewey.log` precedent is already doubly covered today).

4. **Doctor visibility check (SC-FR-019, new requirement)** -- `uf
   doctor` gains an advisory check in the Scaffolded Files group
   modeled on `checkTrackedPluginLock`
   (`internal/doctor/checks.go:2437`): when `.opencode/.gitignore`
   exists but `git check-ignore` reports it
   ignored, warn and name the repair (`uf init` re-run); absent file
   fails with the `Run: uf init` hint like the group's other missing
   scaffold artifacts; outside a git repository skips as Pass; a git
   failure warns with the underlying error (never masquerading as the
   skip); `ExecCmd` not injected reports Pass "not checked".

5. **Tests and docs** -- new table cases for the merge-path repair
   (`TestEnsureOpencodeGitignore_MergeSemantics`,
   `:10684`), the idempotency boundary
   (`TestEnsureOpencodeGitignore_RerunIsIdempotent`, `:10753`), and a
   Run-level deployment case in the `TestRun_OpencodeGitignore_*`
   family (`:4160`); upgrade-path tests assert the three new lines
   land through the `upgraded` disposition; doctor tests cover every
   check outcome with a stubbed `ExecCmd`; CHANGELOG gains an entry
   and the documentation-gate issue is filed during implementation.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scaffold`: SC-FR-013 adds the three runtime paths to the
  enumerated managed-block set; SC-FR-015's merge semantics gains the
  subverting-line removal while keeping unknown user lines preserved;
  SC-FR-019 (newly allocated here) adds the `uf doctor` visibility
  check for `.opencode/.gitignore`. Requirement ids SC-FR-001 through
  SC-FR-018 are allocated by prior changes
  (review-council-multi-model-fanout through
  warn-stale-agent-model-pins); unarchived siblings amend them in
  place (the `stop-shipping-plugin-lock` precedent), and this change
  allocates only SC-FR-019.

### Removed Capabilities

None.

## Impact

- **`internal/scaffold/scaffold.go`** -- `gitignoreBlock` constant
  (three new lines); `ensureOpencodeGitignore` merge path (removal
  step + unchanged-boundary change); a new pure helper enumerating
  subverting lines, parallel to `missingOpencodeGitignoreLines`.
- **`internal/scaffold/scaffold_test.go`** -- merge-semantics,
  idempotency, Run-level, upgrade-path, and drift-test updates.
- **`internal/doctor/checks.go`, `internal/doctor/doctor_test.go`** --
  new advisory check in `checkScaffoldedFiles` and its tests.
- **Repo root `.gitignore`** -- managed-region extension plus
  redundant-workaround removal (verified by the drift test).
- **Every uf-scaffolded repository on re-init** -- next `uf init`
  reports `.gitignore` upgraded (three new lines) and repairs
  `.opencode/.gitignore`'s self-ignore; `--divisor` deployments gain
  the repaired merge semantics; `--stealth` and `--overrides` behavior
  is unchanged (stealth skips both writers; `--overrides` keeps
  creating only the stubs and the managed block).
- **Not affected** -- canonical `.opencode/.gitignore` content
  (the five lines and the
  `TestPluginPackageInputs_GitignoreTracksCanonicalInputs`
  want-string are unchanged); stealth exclude paths (`.uf/` and
  `.opencode/` are already hidden wholesale during stealth trials);
  the override stubs and every other sub-tool.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

Heroes keep collaborating through artifacts: the repair is delivered
as `uf init`'s self-describing disposition summary (`upgraded` with a
detail naming removed and appended lines), and the doctor check emits
machine-consumable `CheckResult` output with a remediation hint. No
runtime coupling is added; the scaffold remains the single owner of
the files it deploys.

### II. Composability First

**Assessment**: PASS

Each fix is usable alone: the managed-block additions help any target
with or without plugin activation, the merge-path repair runs
independently of the activation result (SC-FR-015's existing
independence carries over), and the doctor check degrades to Pass
when git or `ExecCmd` is unavailable. No new mandatory dependency is
introduced.

### III. Observable Quality

**Assessment**: PASS

Every behavior change surfaces as an observable disposition: removals
and appends are named in the `.opencode/.gitignore` detail, block
growth reports through the existing `.gitignore` `upgraded`
disposition, and the doctor check reports Pass/Warn/Fail with the
exact ignored path and remediation. The drift test keeps repo-to-
scaffold divergence machine-detectable.

### IV. Testability

**Assessment**: PASS

All mechanics stay testable in isolation: the merge path and the new
subverting-line helper run through injected `ReadFile`/`WriteFile`
seams with `t.TempDir()` targets; the doctor check runs through the
injected `ExecCmd` seam (the `checkTrackedPluginLock` test pattern),
never requiring a real repository; dispositions and file bytes are
asserted directly. No external service is needed anywhere.

### V. Security by Default

**Assessment**: PASS

No dependency, secret, or privilege surface is introduced: the
scaffold stays the single writer through its existing
`ReadFile`/`WriteFile` seams, the removal filter is exact-equality
line matching against a closed constant (no regex, no shell
interpretation of file content), and the doctor probe is a read-only
`env LC_ALL=C git check-ignore -q` under the existing `ExecCmd`
injection -- no writes, no elevated permissions. The change narrows
trust-boundary gaps rather than widening them: un-ignoring the
deployed `.opencode/.gitignore` and `.opencode/package.json` makes
scaffold-owned files visible to git instead of silently suppressed.

### VI. Deterministic Execution

**Assessment**: PASS

Every deterministic procedure lands in executable Go tool code with
tests: the removal set is a closed constant enumerated beside
`opencodeGitignore` with the pure helper
`subvertingOpencodeGitignoreLines` as owner (design D1), and the
doctor check's exit-code-to-Pass/Warn/Fail routing lives entirely
inside `checkOpencodeGitignoreVisibility` (design D5). No mechanical
procedural prose is added to any command, agent, or skill, and the
spec pins exact verification commands (`go test -race -count=1`,
`make lint`, `make check`) so re-verification never re-reasons from
prose.
