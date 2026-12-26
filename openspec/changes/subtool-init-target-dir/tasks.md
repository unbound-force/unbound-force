## 1. Implementation

- [ ] 1.1 Add `runInTarget` in `internal/scaffold/scaffold.go`
  and use it for `dewey init`, both `dewey index` calls, the
  simple-tool init and `extractGitHubOrg`.
- [ ] 1.2 Default `ExecCmdInDir` in `initSubTools`.

## 2. Tests

- [ ] 2.1 Add `execCmdInDir` to `scaffoldCmdRecorder` and wire it
  into the tests that fake sub-tool commands.
- [ ] 2.2 Add a test that runs `initSubTools` from a different
  working directory and asserts every command ran in
  `TargetDir`.
- [ ] 2.3 Run the scaffold tests with an empty `PATH` to catch
  any test still reaching a real binary.

## 3. Docs and verification

- [ ] 3.1 CHANGELOG entry.
- [ ] 3.2 `make check`.
