## Why

Commit 37a97665 ("fix(scaffold): keep installed OpenSpec files
when openspec/ is missing") taught `uf init` to run `openspec
init --tools none` when a fresh clone has customized OpenSpec
commands or skills but no `openspec/config.yaml`. The same
clone-with-holes scenario exists on the Speckit side, and there
the fix needs more than a missing table entry.

`specify init` takes `.specify/scripts` as its sentinel. A repo
can commit its customized speckit commands
(`.opencode/commands/speckit.*.md`) and ignore
`.specify/scripts`. A fresh clone of that repo triggers a
first-time `specify init --here --integration opencode --offline
--force`, which puts stock command files over the customized
ones and rewrites the `.specify/` state files. The
customizations refresh that follows then stops with "refresh
customizations: it would overwrite edits to ..." — the same
failure the OpenSpec fix removed. This is GitHub issue #1783
(acceptance criteria 1-5); the openspec half already ships, the
speckit half does not.

The keep-mode invocation for specify is `specify init --here
--integration none --offline --force` (verified against specify
1.5.1): it creates `.specify/scripts` and the shared `.specify/`
scaffolding, preserves `.specify/memory/`, and writes no agent
files. Alternatives fail: `--integration generic` requires
`--integration-options`, omitting `--integration` defaults to
copilot and writes `.github/skills/`, and skipping the
delegation entirely leaves the sentinel missing forever and the
shared `.specify/` scaffolding never created.

Keep mode surfaces a second gap. `specify init --integration
none` writes the STOCK `.specify/scripts` — the pre-shellcheck
form — while the repo's `.uf/init.lock.json` records the FIXED
form. `compareLock` classifies that mismatch as a user edit, so
the refresh stops even though no human touched anything. The
stock content is `uf init`'s own doing, and `fixScriptLint` maps
it back to the locked bytes; the classification must say
"missing shellcheck fixes", which a refresh restores — not
"edited", which blocks (issue #1783: "Don't let `uf init`'s own
sub-tool setup count as a user edit").

## What Changes

1. The `specify` entry in the `simpleTools` table gains the
   `installed` glob `.opencode/commands/speckit.*.md` and the
   `keepArgs` invocation `specify init --here --integration none
   --offline --force`. `initSimpleTool`'s GoDoc gains the
   keep-mode sentence.
2. `compareLock` classifies a locked Speckit script whose
   content differs from the lock hash but whose `fixScriptLint`
   output hashes to the lock value as a missing shellcheck fix
   (`ScriptFixes`), not a user edit (`Edited`). Accepted files,
   non-script paths, and content whose fixed form does not match
   the lock stay `Edited`.
3. The fake sub-tool stand-ins in `customization_test.go` become
   argument-aware: keep-mode invocations (`--integration none`,
   `--tools none`) write no agent files, and `specify init`
   merge semantics keep an existing
   `.specify/memory/constitution.md`. New end-to-end tests run
   the sub-tool phase and the refresh back to back — the way
   `cmd/unbound-force`'s init does — with stand-ins that
   overwrite files like the real tools (acceptance criterion 5).

### New Capabilities

- None

### Modified Capabilities

- `scaffold-specify-init`: the specify delegation keeps
  installed speckit commands when `.specify/scripts` is missing
- `init-customization-lock`: stock scripts written by `uf
  init`'s own keep-mode run are refreshable fixes, not blocking
  edits

### Removed Capabilities

- None

## Impact

- **Files**: `internal/scaffold/scaffold.go`,
  `internal/scaffold/customization.go`,
  `internal/scaffold/customization_test.go`,
  `internal/scaffold/scaffold_test.go`,
  `internal/scaffold/script_lint_test.go`
- **Behaviors**: a fresh clone of a repo that ignores
  `.specify/scripts` (or `openspec/`) completes `uf init` with
  its customized files kept or refreshed, never left stock; a
  real user edit still stops the refresh, naming only the
  edited files; a second run changes nothing; a repo with no
  files yet still gets set up
- **Spec alignment**: extends the keep-mode contract commit
  37a97665 established for openspec to the specify entry and its
  refresh interplay

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: N/A

This change does not affect artifact-based communication
between heroes. It fixes initialization plumbing inside the
`uf` CLI.

### II. Composability First

**Assessment**: PASS

The keep-mode invocation composes the tools as they are:
`specify init --integration none` is specify's own supported
"scaffold without agent files" path, and the refresh stays the
single owner of customized file content. No tool is invoked in
a way its CLI does not document.

### III. Observable Quality

**Assessment**: PASS

The failure today is a hard stop with a misleading message
("would overwrite edits" naming files the user never edited).
The fix makes `uf init` complete with its normal summary lines,
and the stock scripts it writes surface honestly as "shellcheck
fixes are missing" when a refresh restores them.

### IV. Testability

**Assessment**: PASS

Every acceptance criterion is covered by tests that run real
file I/O through the sub-tool phase and the refresh with
overwriting stand-ins, asserting specific on-disk content.
No test asserts only recorded command lines for the
end-to-end scenarios.

### V. Security by Default

**Assessment**: PASS

No new commands run: the same two CLIs run with argument
variants they already document. The `compareLock` change only
reclassifies content whose deterministic transformation matches
the lock; accepted edits and unknown content keep the
conservative block.
