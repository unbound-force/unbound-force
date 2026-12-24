## Context

See `proposal.md`. A trial on 2026-12-24 ran the current `/uf.init`
headless on stock Speckit 1.5.1 and OpenSpec 1.14.1 files, with bash
denied. It took 519 seconds, changed only the expected files, and
placed every rule. It re-indented some stock lines without changing
their text.

## Goals / Non-Goals

### Goals
- Refresh to the installed tool versions and keep every customization.
- No model run when nothing changed.
- A failed run leaves the repo's files as they were.

### Non-Goals
- Pinning the `specify` or `openspec` version (#713).
- `cobalt-crush-dev.md` and `constitution-check.md` ownership.
- Refreshing this repo's own files.

## Decisions

### D1: Work in a staging directory

`uf init` runs `specify init` and `openspec init` in a temporary
directory, runs `/uf.init` there, and copies files out after the
checks pass. The model never sees the repo, so restoring files after
a failed run is not needed. Only a failed copy needs rollback, and
the lock is written last.

OpenCode works in `$PWD`, not in its process working directory. An
early version set only the latter and the model edited the repo the
command was started from. The runner therefore sets `PWD` and passes
`--dir`, and tests cover both.

`openspec init` gets `--profile core`, because the default profile is
a per-machine setting.

### D2: What is copied

| Files | Handling |
|---|---|
| Generated `.opencode/commands` and `.opencode/skills` files, plus `speckit.taskstoissues.md` | Customized, checked, locked |
| `.specify/scripts/**` | Stock, locked: the commands call them |
| Other generated `.specify` files | Copied, not locked |
| `.specify/templates/**`, `.specify/.gitignore` | Copied only when absent |
| `.specify/memory/**`, `openspec/**` | Never copied |

### D3: When a refresh runs

When there is no lock, an installed tool is newer than the locked
version, the instructions hash changed, a rule check fails, or
`--force` is given and a locked file was edited. The `uf` version is
recorded but does not trigger a refresh: the instructions hash
already covers what a new `uf` changes here.

A tool older than the locked version never triggers a refresh, so
two machines cannot undo each other's.

### D4: Checks

1. Every rule is in each file it belongs to.
2. No exclusive rule is in another customized file.
3. Every non-blank stock line is present, in order, ignoring
   indentation. The frontmatter is identical.
4. Nothing else in staging changed.

Rules live in one Go table. Each names its phrases, its files, and
whether it is exclusive to them. Matching ignores case, line breaks
and emphasis marks.

### D5: No OpenCode or model (open question in #1730)

`uf init` writes its other files, leaves the Speckit and OpenSpec
files alone and exits non-zero. Doctor reports the drift.
`setup.tools.opencode.method: skip` opts out and exits zero.

### D6: Deliberate edits (open question in #1730)

`uf init --accept <path>` records the file's current hash with
`"accepted": true`. It refuses a file that breaks a rule. A refresh,
forced or not, never overwrites an accepted file; removing the flag
from the lock ends that.

An edited file that was not accepted stops a refresh, unless
`--force` is given. Without a lock there is no baseline, so
uncommitted changes to these files, or a git error while checking for
them, stop the first refresh instead;
committed ones are replaced and show in `git diff`.

### D7: Which model (open question in #1730)

The repo's OpenCode configuration: the model and provider keys of
`opencode.json` are copied into staging, over the user's own
configuration. A named profile can be added later.

### D8: Doctor severity

| Finding | Severity |
|---|---|
| Edited, behind, instructions changed, no lock | Warn |
| Rule missing, no lock | Warn |
| Rule missing, lock present | Fail |
| Rule in the wrong file | Fail |
| Unreadable lock | Fail |

## Coverage Strategy

Unit tests with injected commands cover the lock, each rule, each
check, the refresh decisions and rollback. `internal/scaffold`,
`internal/doctor` and `cmd/unbound-force` stay above their existing
80 percent gate. One manual end-to-end run uses the real tools.

## Risks / Trade-offs

- The first run in each repo needs a model, takes minutes, and exits
  non-zero where none is available. Automation has to handle that
  before it rolls this version out.
- Wording differs between repos. The checks hold the rules constant.
- A changed `/uf.init` instruction, even a small one, triggers a
  model run in every repo.
