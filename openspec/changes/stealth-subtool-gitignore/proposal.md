## Why

`uf init --stealth` promises a working tree that git sees as it
was before the run. When `dewey` is installed, `uf init` runs a
real `dewey init` in the target, and dewey appends five
`.uf/dewey/` paths (`graph.db`, `graph.db-shm`, `graph.db-wal`,
`dewey.log`, `dewey.lock`) to the target's `.gitignore`.

Checked against a real repository with every sub-tool installed:

- A tracked `.gitignore` comes back unchanged. Stealth already
  snapshots every tracked file before the sub-tools run and
  restores them after.
- An existing *untracked* `.gitignore` (one the user has not
  committed yet) keeps dewey's lines. Stealth snapshots only
  tracked files, so nothing reverts the edit, and the user's own
  file now carries unbound-force entries that a later commit
  would publish.
- With no `.gitignore`, dewey creates none.

Running each sub-tool by itself in a fresh repository shows that
only dewey writes outside the paths stealth excludes. `specify`,
`openspec`, `replicator` and `gaze` write only under `.opencode/`,
`.specify/`, `openspec/` and `.uf/`.

No test covers any of this. The stealth tests fake git with no
tracked files and, since #1751, hide the sub-tools from
`LookPath`, so a sub-tool edit to `.gitignore` is never exercised.

## What Changes

- Stealth mode also snapshots the target's root `.gitignore` when
  it exists but is untracked, and restores it with the tracked
  files after the sub-tools run. Dewey's entries are redundant
  under stealth: `.uf/` is already in `.git/info/exclude`.
- `dewey init` still runs in stealth mode, so Dewey keeps working
  in a stealth checkout.
- Tests: a fake `dewey` that appends to `.gitignore` in the
  directory it runs in, with `.gitignore` tracked and untracked.

## Capabilities

### Modified Capabilities

- `uf-init-stealth`: sub-tool edits to an existing untracked
  `.gitignore` are reverted.

## Impact

- `internal/scaffold/scaffold.go`,
  `internal/scaffold/scaffold_stealth.go`,
  `internal/scaffold/scaffold_stealth_test.go`.
- No change outside stealth mode.
