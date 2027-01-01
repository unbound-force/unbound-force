## Context

`Options` already has two command hooks: `ExecCmd` (inherits the
process working directory) and `ExecCmdInDir` (explicit
directory, used by review plugin activation). Sub-tool
initialization uses the first.

## Decisions

### D1: Reuse `ExecCmdInDir`

Route sub-tool commands through `ExecCmdInDir(opts.TargetDir, ...)`
via one helper, `runInTarget`. No new `Options` field: the
directory-explicit boundary already exists and `Run` already
defaults it.

### D2: Default it in `initSubTools`

`initSubTools` is also called directly (tests). It defaults
`ExecCmdInDir` to `defaultExecCmdInDir` when nil, matching how it
defaults `Stdout`, `ReadFile` and `WriteFile`, and how
`normalizePluginActivationOptions` defaults the same hook.

### D3: Tests record the directory

`scaffoldCmdRecorder` gains `execCmdInDir`, which records the
directory and delegates to its existing `execCmd`, so existing
call-name assertions keep working. A new test runs
`initSubTools` with the working directory set to a different
temp folder and asserts every sub-tool command ran in
`TargetDir`.

## Risks

- A test that fakes only `ExecCmd` and reaches a sub-tool init
  would now run the real binary. Mitigation: the scaffold tests
  run with an empty `PATH` during verification, so any missed
  test fails instead of running a real tool.
