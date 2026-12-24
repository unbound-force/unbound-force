## Why

`uf init` cannot bring a repo's Speckit and OpenSpec files up to
date without losing our customizations (#1730). A plain run never
touches them after the first init. `--force` regenerates them as
stock files, which drops the branch checks, Dewey steps and
guardrails that `/uf.init` added. Putting those back is a manual
step in OpenCode that automation never reaches.

The customizations have also drifted: `speckit.implement.md` in two
repos carries the spec-phase guardrails, which tell the implement
command never to write code.

## What Changes

- `uf init` ends with a refresh: it generates stock files in a
  staging directory, runs `/uf.init` there headless through
  OpenCode, checks the result, and only then copies it into the repo.
- A committed lock file, `.uf/init.lock.json`, records the hash of
  each file, the tool versions and the hash of the instructions.
  When it still matches, no model runs.
- `uf doctor` reports edited files, outdated versions, changed
  instructions and failed rule checks as separate results.
- `uf init --accept <path>` marks an edited file as intended.
- **BREAKING**: `uf init --force` no longer writes stock Speckit and
  OpenSpec files into the repo. It discards edits through the same
  refresh.
- **BREAKING**: `uf init` exits non-zero when a refresh is needed
  and cannot be completed, for example with no OpenCode.

## Capabilities

### New Capabilities
- `init-customization-lock`: refresh, check, lock and report the
  customized Speckit and OpenSpec files.

### Modified Capabilities
- None

### Removed Capabilities
- None

## Impact

| Area | Changes |
|------|---------|
| `internal/scaffold/` | Lock, rules, refresh; forced in-place `specify`/`openspec` runs removed |
| `internal/doctor/` | New `Customizations` group |
| `cmd/unbound-force/` | Refresh after scaffolding, `--accept` flag |
| `.opencode/commands/uf.init.md` and its scaffold copy | Rules for headless runs |
| `docs/`, `CHANGELOG.md`, `AGENTS.md` | Usage notes |

No gate, threshold, pin or dependency changes. The refresh for this
repo's own files is a separate `chore/uf.init-sync` change.

## Constitution Alignment

### I. Autonomous Collaboration

**Assessment**: PASS. The lock is a versioned, self-describing file
that other tools read without calling `uf`.

### II. Composability First

**Assessment**: PASS. Repos without `specify` or `openspec`, or that
set `method: skip` for either tool or for `opencode`, skip the
refresh and exit zero.

### III. Observable Quality

**Assessment**: PASS. `uf doctor --format json` reports each kind of
drift as its own result, and the lock records provenance.

### IV. Testability

**Assessment**: PASS. Every external command is injected; tests use a
fake OpenCode runner and need no network or model.

### V. Security by Default

**Assessment**: PASS. The model works in a staging directory with
only file tools allowed. Frontmatter must stay identical to stock,
and writes go through `os.Root`, so no path leaves the repo.

### VI. Deterministic Execution

**Assessment**: PASS. Go code generates, checks, installs and locks.
The model only places text, where fixed insertion points break
between upstream versions.
