## Why

`uf init` writes its own files into `Options.TargetDir`, and
checks each sub-tool's sentinel (`.specify/scripts`,
`openspec/config.yaml`, `.uf/dewey`, ...) there too. The sub-tool
commands themselves (`dewey init`, `dewey index`,
`specify init --here`, `openspec init`, `replicator init`,
`gaze init`) and the `git remote get-url origin` lookup behind
Dewey's sources config run through `Options.ExecCmd`, which
inherits the process working directory.

The CLI sets `TargetDir` to the working directory, so users never
see the split. Any caller whose `TargetDir` differs from the
working directory does: the sentinel checks look in one folder
and the sub-tools write into another. In this repo that caller is
the test suite. Four `cmd/unbound-force` init tests this week
wrote `.opencode/`, `.specify/`, `.uf/` and `openspec/` into the
package directory until each got a `t.Chdir` (#1734, #1740).

## What Changes

- Run every sub-tool init and index command, and the
  `git remote get-url origin` lookup, in `TargetDir` through the
  existing `Options.ExecCmdInDir` boundary instead of
  `Options.ExecCmd`.
- `initSubTools` defaults `ExecCmdInDir` for direct callers, as
  it already defaults `Stdout`, `ReadFile` and `WriteFile`.
- Scaffold tests that fake these commands record the directory
  they run in, and a new test pins that every sub-tool command
  runs in `TargetDir` while the working directory is elsewhere.

Out of scope: the stealth-mode git calls in
`scaffold_stealth.go`, which also use the working directory, and
`dewey init` appending to a tracked `.gitignore` in stealth mode
(found while testing this change; pre-existing).

## Capabilities

### Modified Capabilities

- `scaffold`: sub-tool initialization runs in the target
  directory.

## Impact

- `internal/scaffold/scaffold.go`, `internal/scaffold/scaffold_test.go`.
- No behaviour change for `uf init` run from the CLI, where
  `TargetDir` is the working directory.
