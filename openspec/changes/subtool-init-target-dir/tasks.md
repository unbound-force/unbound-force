## 1. Implementation

- [x] 1.1 Add `runInTarget` in `internal/scaffold/scaffold.go`
  and use it for `dewey init`, both `dewey index` calls, the
  simple-tool init and `extractGitHubOrg`.
- [x] 1.2 Default `ExecCmdInDir` in `initSubTools`.

## 2. Tests

- [x] 2.1 Add `execCmdInDir` to `scaffoldCmdRecorder` and wire it
  into the tests that fake sub-tool commands.
- [x] 2.2 Add a test that runs `initSubTools` from a different
  working directory and asserts every command ran in
  `TargetDir`.
- [x] 2.3 Run the scaffold tests with an empty `PATH` to catch
  any test still reaching a real binary.

## 3. Docs and verification

- [x] 3.1 CHANGELOG entry.
- [x] 3.2 `make check`.
- [x] 3.3 Drop the `t.Chdir` workarounds from the `cmd/unbound-force`
  init tests, which no longer leak without them.
- [x] 3.4 Hide the sub-tools from the stealth tests' `LookPath`:
  with real tools installed they now ran `dewey init` in the
  test's target, which appends to its tracked `.gitignore`.
