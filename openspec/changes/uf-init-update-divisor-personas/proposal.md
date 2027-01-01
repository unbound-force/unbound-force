## Why

The Divisor personas that ship with `uf`
(`.opencode/agents/divisor-*.md`, nine embedded assets)
are `uf`'s, not the repo's. They are not meant to be
customized. But `uf init` treats every agent file as
user-owned, so a fix to a persona never reaches repos
scaffolded before it.

`isToolOwned` in `internal/scaffold/scaffold.go` says so
outright: "Agent files (including Divisor personas) are
user-owned and fall through to the default return false."
An existing user-owned file is then always placed in
`result.Skipped` and printed as
`skipped: N (use --force to overwrite)`, the same bucket
as a tool-owned file that is already current. A stale
persona looks the same as a current one.

Issue #1286 hit the same cause for one frontmatter key
(`model:`) and added a read-only advisory that warns
about stale model pins. The whole file has the same
problem.

The effect is real: `cfd5b68c` (2026-06-05) stopped
`divisor-curator` hard-coding `unbound-force/website`
as the `gh issue create` target; repos scaffolded
before that kept the old Curator through every later
`uf init` and, in one non-Unbound-Force repo, filed
26 docs issues on the wrong repository. `uf init` still
reports the stale file as "skipped".

GitHub issue #1617 tracks this gap.

## What Changes

- Make the shipped Divisor personas tool-owned:
  `isToolOwned` returns `true` for the nine embedded
  `opencode/agents/divisor-*.md` assets. `uf init`
  then rewrites a persona whose on-disk content
  differs from the embedded asset and reports it
  under "updated", exactly as it already does for
  commands, skills, and canonical packs.
- Fix the `isToolOwned` comment to match: it
  currently says agent files including Divisor
  personas are user-owned.
- Only the shipped persona names are affected,
  because `isToolOwned` is called with embedded
  asset paths. A repo's own agent files are never
  touched — there is no embedded asset for them,
  so the scaffold walk never evaluates them.
- Narrow or keep the stale-model-pin advisory from
  #1286 for the agents that stay user-owned.
  Once personas are refreshed on every `uf init`,
  that advisory no longer needs to cover them.
- Turning a persona off is review-matrix
  configuration (see #1616), out of scope here.

## Capabilities

### New Capabilities

None. This change reclassifies existing files; it
adds no new capability.

### Modified Capabilities

- `scaffold`: `isToolOwned` returns `true` for the
  shipped `opencode/agents/divisor-*.md` assets so
  `uf init` refreshes them on diff; the stale-model-pin
  advisory is narrowed to keep covering only the agents
  that remain user-owned.

### Removed Capabilities

None.

## Impact

- **`internal/scaffold/scaffold.go`** (`isToolOwned`):
  add a shipped-persona branch that returns `true`.
  Update the comment that calls these files user-owned.
- **`internal/scaffold/agent_model_pins.go`**:
  narrow the stale-model-pin scan so it no longer warns
  for the shipped Divisor personas (now tool-owned and
  refreshed automatically), while keeping coverage for
  user-owned agents.
- **`internal/scaffold` tests** and **`internal/doctor`**
  check: adjusted to reflect the new ownership.
- **Behavior**: `uf init` in a repo with an outdated
  shipped persona rewrites it and lists it under
  "updated"; a current persona stays "skipped"; a
  non-shipped agent file is never touched.
- **No migration**: Existing repos get the fix on their
  next `uf init` with no manual steps. No new flags.
- **Documentation**: User-facing ownership change.
  A documentation issue MUST be filed against this repo
  before PR merge. AGENTS.md needs no structural
  update. A CHANGELOG entry rides the PR.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

This change does not introduce runtime coupling
between heroes. It corrects the file-ownership
classification so the scaffold artifact walk keeps
tool-owned personas in sync with their embedded source.
Artifact envelopes and self-describing outputs are
unchanged.

### II. Composability First

**Assessment**: PASS

No new mandatory dependency is introduced. The
ownership fix is scoped to the nine shipped persona
names addressed by embedded asset path; repo-owned
agents, other heroes, and standalone `uf init` are
unaffected. A repo that does not use Divisor agents
sees no change beyond the corrected classification.

### III. Observable Quality

**Assessment**: PASS

The change improves observability: `uf init` now
reports a stale shipped persona under "updated" rather
than hiding it as "skipped". Existing result counters
(`Created`, `Skipped`, `Updated`) and their output
remain the stable reporting contract; no schema is
altered and no provenance metadata is removed.

### IV. Testability

**Assessment**: PASS

The ownership rule is a pure predicate over an asset
path and is tested without external services. The spec
defines the three cases the tests must cover: outdated
shipped persona is updated, current shipped persona
is skipped, and non-shipped agent file is never
touched. Coverage for this contract is a merge
requirement.

### V. Security by Default

**Assessment**: PASS

The new code reads embedded assets and writes files
through the existing scaffold walk. It does not
execute shell commands, construct paths from
untrusted input beyond the existing asset prefix, or
handle secrets. No new dependency or network access
is introduced.

### VI. Deterministic Execution

**Assessment**: PASS

No new agent prose is added. The file-ownership
decision is a deterministic predicate executed in a
tool (`isToolOwned`) with tests, not re-reasoned
from instruction text.
<!-- scaffolded by uf vdev -->
