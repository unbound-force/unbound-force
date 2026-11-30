## Why

Agent files under `.opencode/agents/` are user-owned: `isToolOwned`
in `internal/scaffold/scaffold.go` returns `false` for them, so
`uf init` creates them once and never updates them. That ownership
rule is correct — a repo's edits to its personas must survive
re-scaffolding. But it also means a fix to an agent template's
frontmatter never reaches repos scaffolded before the fix.

The scaffold dropped `model:` from its agent templates in
`ba55b8eb` on 2026-04-24. Repos scaffolded earlier kept the stale
pin (`model: google-vertex-anthropic/claude-opus-4-6@default`)
through every later `uf init`. On a machine without that provider
the pinned agent fails with `Model not found`. Nothing tells the
repo owner the pin is present or that it is stale. GitHub issue
#1286 tracks this gap.

## What Changes

A read-only, warning-only path modeled on the existing
`warnStaleCommandRefs` path in `internal/scaffold`:

- After scaffolding, scan `.opencode/agents/*.md` for a `model:`
  key in the YAML frontmatter whose embedded template no longer
  sets one.
- For each match, print the file name and the pinned model value
  and state that the file is user-owned, so the pin must be
  removed by hand or kept on purpose.
- Never change the file. Mirrors `warnStaleCommandRefs` in being
  read-only.
- Additionally, `uf doctor` runs the same check as a
  Warn-severity advisory in its existing "Scaffolded Files"
  check group so drift is visible outside `uf init`.

`isToolOwned` and the user-owned status of agent files are
unchanged. The change adds an observation, not a mutation.

## Capabilities

### New Capabilities

- `stale-agent-model-warning`: `uf init` warns when a deployed
  agent file pins `model:` while its embedded template does not.
  `uf doctor` surfaces the same drift as a Warn-severity
  advisory check in its existing "Scaffolded Files" check
  group.

Content coverage: no blog or tutorial required — this is a
warning-only fix with no new user-facing workflow.

### Modified Capabilities

None.

### Removed Capabilities

None.

## Impact

- **`internal/scaffold/scaffold.go`** (and a small helper):
  new read-only warning function called near
  `warnStaleCommandRefs` at end of `Run()`. No change to the
  asset walk, ownership rules, or file writes.
- **`internal/doctor/`**: one Warn-severity advisory check in
  the existing "Scaffolded Files" group. No change to existing
  groups' severities.
- **Behavior**: `uf init` prints an additional warning block
  only when stale pins exist. No new flags. No silent file
  edits.
- **No migration**: Existing repos need no action unless they
  choose to remove a stale pin after seeing the warning.
- **Documentation**: The warning output is user-facing. A
  documentation issue MUST be filed against this repo before
  PR merge covering the warning's meaning and remediation.
  AGENTS.md needs no structural update (no new build commands,
  conventions, or structure entries). A CHANGELOG entry rides
  the PR.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

This change adds a warning that is purely informational and
file-local. It does not introduce runtime coupling between
heroes or alter the artifact envelope. Agent files remain the
self-describing artifact they already are; the warning makes
their provenance (template vs. drift) more visible.

### II. Composability First

**Assessment**: PASS

No new mandatory dependency is introduced. `uf init` and
`uf doctor` work identically in hero-less checkouts. A hero
repo that does not use OpenCode agents sees no warning because
no `.opencode/agents/*.md` files match. The change is additive
and degrades to a no-op when there is nothing to warn about.

### III. Observable Quality

**Assessment**: PASS

The change improves observability: a previously invisible drift
(stale model pin) becomes a human-readable warning and, when
the doctor surface is used, a machine-readable check result.
No existing JSON schema is altered and no provenance metadata
is removed.

### IV. Testability

**Assessment**: PASS

The warning function is a pure read-and-format path over
`ReadFile`/`Glob` results and is testable with injected file
I/O, matching the existing `warnStaleCommandRefs` test pattern.
The spec defines the two cases the tests must cover: a pinned
file prints a warning naming file and model; a repo with no pins
or with a template that still sets `model:` prints nothing.
Coverage for this behavior is a merge requirement of the change.

### V. Security by Default

**Assessment**: PASS

The new code reads agent frontmatter and writes to the summary
writer only. It does not execute shell commands, construct file
paths from untrusted input beyond the existing
`.opencode/agents/*.md` glob, or handle secrets. No new
dependency or network access is introduced.

### VI. Deterministic Execution

**Assessment**: PASS

The warning logic is deterministic (file read, frontmatter
parse, template comparison, formatted write). No agent prose
is added that re-reasons a procedure belonging in a tool. Any
check that appears in `uf doctor` is itself an executable tool
with tests, per this principle.
<!-- scaffolded by uf vdev -->
