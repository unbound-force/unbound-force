## Context

Stealth restores tracked files from a snapshot taken just before
`initSubTools` (`snapshotTrackedFiles`, `restoreTrackedFiles`).
Untracked files are only listed (`preUntracked`), so that new
ones can be added to `.git/info/exclude` and rollback can tell
them apart.

## Decisions

### D1: Restore, don't skip `dewey init`

Skipping `dewey init` under stealth would leave a stealth checkout
without Dewey, which is the main reason to run `uf init` there.
Restoring the file keeps Dewey and drops only lines that stealth
makes redundant (`.uf/` is excluded).

### D2: Root `.gitignore` only, not every untracked file

Snapshotting every untracked file would hold arbitrary user files
(build outputs, data) in memory. Of the five sub-tools, only
dewey edits a file outside the excluded paths, and that file is
the root `.gitignore`. The snapshot adds that one path when it is
present and untracked; the restore treats it like a tracked file.

### D3: Fake dewey in the test, not real dewey

The test passes an `ExecCmdInDir` that appends dewey's lines to
`<dir>/.gitignore`, the way the real tool does. It runs offline,
needs no binary on the path and checks the directory the command
ran in.

## Risks

- A future sub-tool that edits another untracked file outside the
  excluded paths would not be reverted. The per-tool check in the
  proposal is the record of what each tool writes today.
