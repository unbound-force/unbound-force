---
tier: draft
compiled_at: 2026-12-20T20:25:36Z
compiled_by: dewey-distill-auto
sources:
  - go-patterns-1
  - stdin-prompt-1
  - go-patterns-20260510T173314-jay-flowers
  - go-patterns-20260510T173319-jay-flowers
  - dry-refactoring-20261012T235618-jay-flowers
  - dry-extraction-20261015T161942-jay-flowers
  - bug-patterns-20261102T043506-jay-flowers
  - bug-patterns-20261102T043512-jay-flowers
  - go-patterns-20261102T000955-jay-flowers
  - go-testing-20261027T182835-jay-flowers
  - issue-triage-20261102T000959-jay-flowers
  - schema-drift-20261102T051814-jay-flowers
  - test-architecture-20261025T200951-jay-flowers
  - bug-patterns-20261102T043508-jay-flowers
  - bug-patterns-20261102T043510-jay-flowers
  - ci-cd-20261107T172217-jay-flowers
  - cli-architecture-20261102T153323-yvonne-devlin
  - cobra-20261102T043504-jay-flowers
  - code-duplication-20261108T224019-jay-flowers
  - determinism-20261130T184206-jay-flowers
  - error-handling-20261107T190356-jay-flowers
  - feedback-triage-20261105T155018-jay-flowers
  - go-testing-20261027T182849-jay-flowers
  - go-testing-20261027T190732-jay-flowers
  - go-testing-20261107T174550-jay-flowers
  - go-testing-20261110T202825-jay-flowers
  - instruction-quality-20261116T071225-jay-flowers
  - issue-triage-20261102T000958-jay-flowers
  - issue-triage-20261102T041016-jay-flowers
  - issue-triage-20261102T043554-jay-flowers
  - preflight-baseline-20261115T204747-jay-flowers
  - review-dispatch-20261104T150138-jay-flowers
  - review-dispatch-20261104T152442-jay-flowers
  - review-dispatch-20261105T152647-jay-flowers
  - review-dispatch-20261106T181353-jay-flowers
  - review-tooling-20261102T211411-jay-flowers
  - scaffold-20261103T213125-jay-flowers
  - scaffold-20261107T172400-jay-flowers
  - scaffold-20261107T195528-jay-flowers
  - scaffold-parity-20261110T152127-jay-flowers
  - scaffold-testing-20261025T183451-jay-flowers
  - scaffold-testing-20261030T212248-jay-flowers
  - scaffold-testing-20261101T185714-jay-flowers
  - scaffold-testing-20261101T210118-jay-flowers
  - supply-chain-20261107T172208-jay-flowers
  - test-gates-20261110T195004-jay-flowers
  - test-quality-20261025T131750-jay-flowers
  - test-quality-20261025T133555-jay-flowers
  - test-quality-20261107T160211-jay-flowers
  - test-quality-20261107T174548-jay-flowers
  - test-quality-20261107T174552-jay-flowers
  - test-quality-20261130T005359-jay-flowers
  - test-quality-20261130T184213-jay-flowers
  - determinism-20261115T163039-jay-flowers
  - determinism-20261125T043708-jay-flowers
  - determinism-20261216T185430-jay-flowers
  - doctor-20261213T224005-jay-flowers
  - test-quality-20261215T201211-jay-flowers
topic: go-patterns
synthesis_model: gpt-6.2-sol
---

# Go Patterns

## Current State (October 2026)

### Input handling

- Interactive stdin prompts use `bufio.NewScanner(stdin)` with
  `scanner.Scan()` / `scanner.Text()`, never `fmt.Fscanln`. Fscanln is
  token-scanning, not line-oriented: on macOS (iTerm2) Enter can emit
  a bare CR (0x0D) Fscanln never recognizes, blocking indefinitely
  (stdin-prompt-1). ScanLines handles LF, CRLF, and bare CR; Text()
  strips the terminator; pair with strings.TrimSpace. Scan()
  returning false on piped EOF makes cancellation trivial
  (cmd/unbound-force/sandbox.go:276-285, D14); Scanner accepts any
  io.Reader, so tests inject strings.NewReader.
- KNOWN REMAINING VIOLATION: internal/sandbox/sandbox.go:793 (Extract
  patch-apply confirmation prompt) still calls fmt.Fscanln(opts.Stdin,
  ...). The convention-pack Fscanln ban was never adopted; no lint
  enforcement exists, so the call site is tracked by audit only.
- For any “replace X with Y” migration, grep the repository for the old construct in the same change and either fix or explicitly ticket every remaining call site, including those in other layers. [go-patterns-20261102T000955-jay-flowers, issue-triage-20261102T000959-jay-flowers]
- The D14 task named only the Destroy confirmation, so the Extract confirmation survived until the 2026-10-25 knowledge-base audit and was tracked in issue #822. [go-patterns-20261102T000955-jay-flowers, issue-triage-20261102T000959-jay-flowers]

### Injectability (function params, exec, constants/platform)

- Testability seams are plain function-typed fields, not wrapper
  interfaces: `refreshFn func() error` drives gateway token refresh
  (internal/gateway/refresh.go:32); exec injection is an UNNAMED func
  type `func(string, ...string) ([]byte, error)` (provider.go:181).
- runtime.GOOS is not overridable, so platform seams inject around
  it: `Options.GOOS string` falling back to runtime.GOOS when empty
  (doctor.go:73-88, setup.go), or `Platform *PlatformConfig`
  overriding auto-detection (sandbox.go:140); DetectPlatform
  (detect.go:13,36) takes injectable ExecCmd/ReadFile so tests
  simulate macOS on Linux CI.
- Verify partially-successful subprocesses by status, not stderr
  string-matching (messages drift across versions/locales): after
  `devpod up` fails, check `devpod status` JSON state; if the status
  command itself fails, propagate the original error
  (go-patterns-20260510).
- When two CLI surfaces share a procedure, expose one injectable core and a convenience wrapper with production defaults: `FindStaleAgentModelPinsFS` accepts a file reader and template FS, while `FindStaleAgentModelPins` supplies `os.ReadFile` and embedded assets. [determinism-20261130T184206-jay-flowers]
- Pass each caller's injected dependencies through to the shared core rather than bypassing the seam or cloning the implementation; prove the seam works by showing that real reads produce the warning and stubbed `ErrNotExist` reads produce a clean result. [determinism-20261130T184206-jay-flowers]
- Doctor's `stubExecCmd` keys on the exact joined command and fails on unstubbed calls, so invocation changes such as adding `env LC_ALL=C` must also update the stubs. [go-testing-20261110T202825-jay-flowers]
- If an invocation change touches more than two stub sites, extract a command builder such as `trackedLockCmd(dir)` so production and test arguments cannot drift independently. [go-testing-20261110T202825-jay-flowers]
- When a doctor check branches on `errors.As(err, &exitErr) && exitErr.ExitCode() == 1`, inject a genuine `*exec.ExitError` through the `ExecCmd` seam; `fmt.Errorf("exit status 1")` does not match and silently takes the Warn path in `checkOpencodeGitignoreVisibility`. [doctor-20261213T224005-jay-flowers]
- In doctor_test.go, `genuineExitOneError` uses `exec.Command("sh", "-c", "exit 1").Run()` after checking for `sh` with `exec.LookPath`, and skips with `t.Skip` if the shell is unavailable. [doctor-20261213T224005-jay-flowers]
- Put the error in the `stubExecCmd` errors map under the exact probe string, `env LC_ALL=C git -C <dir> check-ignore -q -- .opencode/.gitignore`, using `opencodeGitignoreProbeCmd` to keep the fixture and production invocation in sync. [doctor-20261213T224005-jay-flowers]

### Options structs and constructors

- Options structs use optional pointer/empty-means-absent fields:
  `ScanInput{SourceStats *SourceStats}` (dewey sanitize.go:85,107,182).
  New Options fields break existing test struct literals — default-stub
  them at construction (setup.go:133-134 stubs ResolveRelease).
- Constructor migration `*T` -> `(*T, error)` is mechanical when
  callers already return `(T, error)` (newVertexProvider,
  provider.go:185-188); the compiler enumerates call sites as type
  errors. Test pattern: `prov, err := newFoo()` + t.Fatalf; name it
  provErr when the test needs err separately. Add tests for BOTH the
  new error path and the preserved success path (go-patterns-1).
- When copying a package's options pattern, trace every field to a live consumer; being set in `defaults()` does not count. [cli-architecture-20261102T153323-yvonne-devlin]
- Both `internal/gate` and its pattern source, `internal/doctor`, default `Format` and `Stdout` without reading them afterward; gate formatting actually happens at the CLI boundary through `gate.FormatJSON` and `gate.FormatText`. [cli-architecture-20261102T153323-yvonne-devlin]

### Error wrapping

- `fmt.Errorf("context: %w", err)` is pack CS-006 MUST
  (.opencode/uf/packs/go.md:17); context MUST name the failed
  operation. ~180 `%w` wraps across internal/ + cmd/ (audit count 179).
- If subprocess failure classification must inspect diagnostic text, match the prefix of a trimmed diagnostic line rather than using `Contains` on combined output: Git can echo caller-controlled paths in unrelated fatal errors, causing a real failure to be mistaken for a benign skip. [error-handling-20261107T190356-jay-flowers]
- In `checkTrackedPluginLock`, including `fatal:` in the search string was not enough without a line anchor; classification by exit code plus the first stderr line is another option. [error-handling-20261107T190356-jay-flowers]

### Cobra error handling

- Cobra prints the full usage block after a `RunE` error unless `SilenceUsage` is set on the root or executing command. [bug-patterns-20261102T043506-jay-flowers, bug-patterns-20261102T043512-jay-flowers]
- In unbound-force issue #577, `uf doctor` returned an error reporting failed checks, but the root command in cmd/unbound-force/main.go did not set `SilenceUsage`, so Cobra printed usage and flags as if the invocation were invalid. [bug-patterns-20261102T043506-jay-flowers, bug-patterns-20261102T043512-jay-flowers]
- Set `SilenceUsage` inside `RunE` only after flag parsing and any in-`RunE` flag-value validation, such as doctor's `--format` check, so invalid invocations still show usage. [cobra-20261102T043504-jay-flowers, bug-patterns-20261102T043510-jay-flowers]
- To suppress runtime usage across subcommands, set `SilenceUsage: true` on the root; `--help` is unaffected, but restoring usage for flag-parse errors requires `FlagErrorFunc`. [bug-patterns-20261102T043506-jay-flowers]
- Regression-test through the root command: a failing check must return a non-nil error without `Usage:` on stderr, and an invalid flag should still show usage if that behavior is intended. [bug-patterns-20261102T043506-jay-flowers, bug-patterns-20261102T043512-jay-flowers]
- For a correctly invoked `uf`, `gaze`, `dewey`, or `replicator` command, an error followed by full usage is a reason to check `SilenceUsage` on both the root and executing command. [bug-patterns-20261102T043508-jay-flowers, bug-patterns-20261102T043510-jay-flowers]
- The stderr test should also assert that the injected runtime error is printed, and separate invocations should confirm that `--help` and invalid flags still show help or usage. [bug-patterns-20261102T043508-jay-flowers, bug-patterns-20261102T043510-jay-flowers, cobra-20261102T043504-jay-flowers]
- The misleading output in `uf doctor` v0.17.0 was especially visible because the troubleshooting docs directed users to run it in broken environments. [bug-patterns-20261102T043508-jay-flowers]

### DRY extraction discipline

- Extract at the third verbatim copy.
- After extraction ALL consumers — including tool wrappers — must
  delegate to the shared helper: uf-workflow kept a 50-line inlined
  normalizeModelName beside the extracted lib function until the
  architect reviewer caught it in iteration 2; fixed with a 3-line
  delegation (dry-refactoring-20261012).
- Before freezing a shared helper's return type, enumerate each
  consumer's output contract value-by-value: tasks MUST specify the
  mapping preserving legacy output shape and tests must assert
  previously-unasserted values — a four-valued classifyBranch
  passthrough would have silently changed uf-finale main-branch
  output from "other" to "main" while tests stayed green
  (dry-extraction-20261015). Reviewer check: diff the helper's
  return type vs the consumer's emitted shape; grep tests per field.
- Sweep the whole extraction diff for new copies of adjacent patterns: PR #959 centralized CLI plumbing in `cli-common.ts` while both consumers duplicated the `TOOL_VERSION` initializer and the provenance construction governed by DDP-FR-002. [code-duplication-20261108T224019-jay-flowers]
- Before declaring an enum, search for an existing constant for the same value set and derive validators and types from it; review-dispatch already had `LESSON_CATEGORY_VALUES`, but a new inline `z.enum` and a narrowing cast let category declarations drift until strict validation at finalization. [review-dispatch-20261105T152647-jay-flowers]
- A TypeScript constant cannot itself keep the pinned JSON Schema artifact in sync; use the Go schema test against the sample to check that boundary. [review-dispatch-20261105T152647-jay-flowers]
- Scope extraction fixes to every exact-shape pin the original change added, not just the golden output-shape suite: the full-output `toEqual` in review-head-root.test.ts:234, the prose fragments in command_contract_test.go (for example, `local gates: not run (<code>): <message>`), and the CHANGELOG DE-004 deltas all fail closed. [determinism-20261125T043708-jay-flowers]
- Later commits can change the instruction-file line counts: PR #1211 recorded 599→634 / 1309→1349 / 1487→1538, but the merge-head linter reported final counts of 637 / 1353 / 1543. [determinism-20261125T043708-jay-flowers]
- At fix time, rerun `instruction-lint --json --base <ref> --changed` and use the numbers it reports rather than the ones captured when the changelog entry was drafted. [determinism-20261125T043708-jay-flowers]

### Test assertions and guard tests

- Before asserting a zero-valued result from a Go map, check presence with the two-value lookup; otherwise a missing key can satisfy the assertion. [go-testing-20261027T182835-jay-flowers]
- In internal/doctor, the zero value of `Severity` is `Pass`, so a test can pass when a sub-check stops emitting its result; `TestCheckReplicator_AllPass` and `TestCheckReplicator_VersionFloor` show how to check for presence explicitly. [go-testing-20261027T182835-jay-flowers]
- `TestCheckReplicator_AllPass` checks for every expected name and then checks every emitted result for `Pass`, so a newly added result must pass too. [go-testing-20261027T182849-jay-flowers, go-testing-20261027T190732-jay-flowers]
- A presence loop cannot enforce removals: for an explicit “and no X” requirement, assert the forbidden key is absent or combine expected-key checks with exact cardinality. [test-quality-20261130T005359-jay-flowers]
- In `TestDoctorRun_AllPass` and `TestDoctorRun_StalePinWarningDoesNotFail`, create `.opencode/.gitignore` and stub the visibility probe with a genuine exit-status-1 error: a missing file makes the SC-FR-019 advisory Fail, while an unstubbed probe adds a Warn through the not-a-repository-signature branch. [doctor-20261213T224005-jay-flowers]
- Give `TestCheckScaffoldedFiles_Missing` the same empty-directory Pass exemption as the stale-pin advisory, because the nil-`ExecCmd` guard reports “not checked” before the absence branch. [doctor-20261213T224005-jay-flowers]
- Guard tests for a production data set should call the shared enumeration helper rather than duplicate the walk: in internal/scaffold, use `assetPaths()` instead of inlining `fs.WalkDir`, so a change to production enumeration cannot leave the test checking a stale set. [test-architecture-20261025T200951-jay-flowers]
- Describe the raw `embed.FS` enumeration as a conservative superset of the paths `Run()` writes, not an exact match: `Run()` applies devcontainer, activation-gated, and DivisorOnly/pack filters. [test-architecture-20261025T200951-jay-flowers]
- `scaffold_test.go` and `command_contract_test.go` already use `assetPaths()`; a fresh walk would be a third copy alongside `Run()` and the helper. [scaffold-testing-20261025T183451-jay-flowers]
- For a guard branch that real embedded assets cannot reach, use an injectable FS or reader with `fstest.MapFS` fixtures, pin the embedded asset state that makes the branch unreachable, and run a control that reports exactly the expected finding when the guard does not apply. [test-quality-20261130T184213-jay-flowers, determinism-20261130T184206-jay-flowers]
- Check that flipping the branch result fails the test, and place a would-be finding inside the scope skipped by a fail-open branch before asserting zero findings. [test-quality-20261130T184213-jay-flowers]
- Scope positive and negative command-template pins to each delegation subsection with `between()`: a whole-step positive can be satisfied by a sibling call, while a whole-step negative can blame the wrong call and miss prose that drops punctuation from a token such as `command_path:`. [test-quality-20261025T131750-jay-flowers, test-quality-20261025T133555-jay-flowers]
- For payload-heredoc gates, scope matching to shell fences or command positions rather than rejecting `<< identifier` anywhere in a template, where left-shift or stream-insertion examples can trigger false failures. [test-gates-20261110T195004-jay-flowers]
- Before sending `proc.Signal(syscall.SIGINT)` to the test process, synchronize on an observable effect that occurs after handler registration rather than sleeping for a fixed interval. [test-quality-20261215T201211-jay-flowers]
- A signal sent before `signal.NotifyContext` runs or after `Start` returns and deferred `sigStop()` unregisters the handler can kill the test binary via Go's default handler, masking the underlying failure as “signal: interrupt” with no `--- FAIL` line. [test-quality-20261215T201211-jay-flowers]
- In internal/gateway/gateway_test.go, `waitForGatewayListening` dials until the TCP handshake succeeds and checks the `Start` error channel inside the polling loop so an early start failure is reported directly; the kernel can complete the handshake against the bound socket before accept. [test-quality-20261215T201211-jay-flowers]
- This fix shipped in PR #1554 after a flake first seen on #1499 CI and depends on gateway.go registering `signal.NotifyContext` at line 475 before spawning `ListenAndServe` at line 495; only a comment protects that ordering, so reordering can silently reintroduce the flake. [test-quality-20261215T201211-jay-flowers]

### JSON schema and artifact writers

- A runtime field tagged `json:"field,omitempty"` can be omitted even when the canonical JSON Schema lists it as `required`, especially when the schema is generated from a separate mirror struct. [schema-drift-20261102T051814-jay-flowers]
- In unbound-force/unbound-force#557, the nil-context convenience wrapper let the production writer omit the envelope's `context` field, but the `EnvelopeSchema` mirror and schemas/envelope/v1.0.0.schema.json required it. [schema-drift-20261102T051814-jay-flowers]
- Test this contract by writing an artifact through the production writer and validating the written file against the canonical schema; hand-authored samples that already include the required field won't catch the omission. [schema-drift-20261102T051814-jay-flowers]
- Read closed schemas directly and check parallel object shapes: in issue #571, `additionalProperties: false` actively rejected `rule_id`, so adding it would require changing both `persona_verdicts[].findings` and `unresolved_findings` and updating the Go generation source in the same increment. [issue-triage-20261102T043554-jay-flowers]
- The existing `convention_pack_used` captures pack-level provenance, while the architecture and review-command scenario already expect rule-level citations such as CS-006; check a proposed ID pattern against all deployed pack prefixes, not just those listed in the issue. [issue-triage-20261102T043554-jay-flowers]

## Scaffold migrations and asset contracts

- `uf init` restores tracked files before running legacy directory migrations, so tree-mutating migrations in that block must run only under `!opts.Stealth` to preserve the clean working tree. [scaffold-20261103T213125-jay-flowers, scaffold-20261107T195528-jay-flowers]
- Test the invariant through `Run()` in both modes: normal mode migrates and reports what changed, and stealth leaves fixtures for every guarded operation byte-untouched, including pre-existing operations moved behind the guard. [scaffold-20261107T172400-jay-flowers, scaffold-20261107T195528-jay-flowers, test-quality-20261107T160211-jay-flowers]
- `TestRun_MigratesLegacyDirsExceptStealth` covers both legacy directories; the earlier skill-only fixture would not catch command-directory migration being re-enabled under stealth. [scaffold-20261107T172400-jay-flowers, scaffold-20261107T195528-jay-flowers, test-quality-20261107T160211-jay-flowers]
- Enumerate migration failure tests by branch, not just by operation: testing moves in the merge branch does not test the rename-only branch, and a `Run()` test that scaffolds the destination first cannot reach that branch. [test-quality-20261107T174552-jay-flowers]
- For non-root filesystem tests, make the directory being modified read-only with `0o555` immediately before the operation; for a top-level rename, change the common parent so stat calls still succeed and rename is the first failing syscall. [test-quality-20261107T174548-jay-flowers, test-quality-20261107T174552-jay-flowers]
- Register permission restoration with `t.Cleanup` after creating the temp directory so restoration runs before teardown, and run these tests as non-root because root can bypass the permission denial. [go-testing-20261107T174550-jay-flowers, test-quality-20261107T174548-jay-flowers, test-quality-20261107T174552-jay-flowers]
- For scaffold `ensure*` helpers, pin the exact actions `skip-no-target`, `skip-no-file`, `already-configured`, `configured`, `failed-read`, and `failed-write`, injecting the reader and writer for content failures while leaving the existence probe to `os.Stat`. [scaffold-testing-20261030T212248-jay-flowers]
- Also test appended content, preservation of the existing prefix, byte-identical output on a second call, and a heading on its own line when the original file lacks a final newline; at `Run()` level, compare unchanged tracked bytes in stealth with the expected section marker in normal mode. [scaffold-testing-20261030T212248-jay-flowers]
- For embedded templates that reference other assets, parse the template, reject an empty or missing reference map, and check referenced names in sorted order so failures identify the missing paths deterministically. [scaffold-testing-20261101T210118-jay-flowers]
- To verify that such a guard actually fails, temporarily move one referenced asset outside the embedded tree and run only the guard with `go test -race -count=1 -run 'TestName' ./internal/scaffold/`; then restore it and verify the working tree and byte parity with the canonical source. [scaffold-testing-20261101T185714-jay-flowers]
- For a transformed scaffold mirror, test both directions when a merge is intended to reconstruct the canonical file: the plugin manifest tests check canonical-to-stripped-embedded and `mergePluginManifest(shipped, canonical) == canonical`, catching pin, key-order, and formatting drift. [scaffold-parity-20261110T152127-jay-flowers]
- When an instruction block is deliberately duplicated for per-role visibility and pinned byte-for-byte, put a reasoned `instruction-lint-disable-next-line IL-050` on the preceding line outside the pinned block and sync it to the mirror, or consolidate the block into a single loadable source. [instruction-quality-20261116T071225-jay-flowers]

## Review tooling and triage

- Audit-filed bugs can be accepted without clarification when they identify the exact call site, governing decision, working in-repo exemplar, and validated article entry; where no lint enforces the rule, search for duplicates before keeping the audit issue as the sole tracker. [issue-triage-20261102T000958-jay-flowers]
- Before accepting a retro-agent documentation issue, verify the cited incident and fix against the current tree, confirm the documentation gap remains, and check that the new guidance operationalizes existing rules rather than restating or contradicting them. [issue-triage-20261102T041016-jay-flowers]
- In issue #609, the `guardrailBlock` table had moved, but the content-portability entry was present, the duplicate standalone test was gone, and AGENTS.md still lacked pattern-reuse guidance that would reinforce TC-006 and CS-004. [issue-triage-20261102T041016-jay-flowers]
- Treat reviewer line citations as leads: when feedback claims a test was deleted, grep for the test and its fixtures at head, enumerate the deletions in the full diff hunk, and read the cited spec paragraph before accepting the claim. [feedback-triage-20261105T155018-jay-flowers]
- PR #957 illustrates why: `TestPluginPackageInputs_RollbackPrerequisites` was still live at the cited line, while a different nearby test had been renamed and trimmed. [feedback-triage-20261105T155018-jay-flowers]
- For paths under hidden directories such as `.opencode/`, `.uf/`, `.github/`, and `.specify/`, confirm a file with a direct read before reporting it missing; default glob behavior can miss even an exact relative path through a dot-directory. [review-tooling-20261102T211411-jay-flowers]
- Review-dispatch category lists cannot express file-based ownership: tool TypeScript and production Go both classify as `standard`, while plugin tests classify as `test-quality`, so tuning categories trades false dispatches for missed ones. [review-dispatch-20261106T181353-jay-flowers]
- Use path-aware scope selection in the dispatch planner when the intended review surface is defined by paths. [review-dispatch-20261106T181353-jay-flowers]
- When every caller supplies the same constant for a tool parameter, derive that routing value inside the tool instead of repeating it at the boundary; PR #1562 applied this to `plan_review_dispatch`'s `augment`, addressing the pattern identified for `automation_allowlist` in PR #1402. [determinism-20261216T185430-jay-flowers]
- Remove the schema default and resolve the effective value from policy in `buildPlan` with `input.augment ?? matrix.risk_augmentation?.enabled === true`, so omission follows policy and explicit booleans override it. [determinism-20261216T185430-jay-flowers]
- Replace `augment: false` with omission at every instruction site, update the Go contract tests to pin “no `augment` field,” and test all four planner cases: omitted with the matrix on and off, explicit false with it on, and explicit true with it off. [determinism-20261216T185430-jay-flowers]
- Update review-dispatch source and its byte-identical scaffold mirror together: `TestEmbeddedAssets_MatchSource` enforces parity, and `uf init` deploys the mirror. [review-dispatch-20261104T150138-jay-flowers]
- When changing the artifact-file guard, preserve caller-visible error codes and reject non-regular or oversized files before reading; the PR #949 change needed to keep `ELOOP` mapped to `invalid_artifact` and `ENOENT` to `not_found`, handle platforms without `O_NOFOLLOW`, and prevent blocking on a FIFO. [review-dispatch-20261104T150138-jay-flowers]
- Test every new guard branch and honor the plugin suite's 94 percent statements coverage gate. [review-dispatch-20261104T150138-jay-flowers]
- When tool output changes, grep a stable fragment of the old shape across the live and scaffold command templates, and update each pair along with the tool description, changelog, and tests. [review-dispatch-20261104T152442-jay-flowers]
- For issue #946, searching `completed, <failed> failed` exposed five command pairs documenting the summary contract that needed to reflect the new error suffix. [review-dispatch-20261104T152442-jay-flowers]
- When a command gate needs mechanical classification, extract it into a registered plugin tool with a strict Zod input schema, leaving only materiality judgment and the human gate in prose. [determinism-20261115T163039-jay-flowers]
- In issue #1055 and PR #1077, `assess_prior_review_staleness` retrieves reviews through paginated `gh` reads, selects the latest standing review by `submitted_at`, maps verdicts to review states through a constant table, and compares `commit_id` against the frozen `head_sha` from the caller's context rather than the live PR head. [determinism-20261115T163039-jay-flowers]
- State the DE-006 boundary in both the tool description and the consuming prose: “the tool deliberately does not decide materiality.” [determinism-20261115T163039-jay-flowers]
- Pass the verdict the current run will post as a validated parameter, and tell the consuming prose not to restate, recompute, or override the tool's routing. [determinism-20261115T163039-jay-flowers]
- Verify the `gh` fetch seam in per-tool tests that execute the registered tool against mocked `gh` and assert the documented envelope. [determinism-20261115T163039-jay-flowers]
- The fixed site registry in golden-output-shape.test.ts has never covered `resolve_review_mode`, `fetch_pr_checks`, or `fetch_pr_review_context`, so tool-inventory's filename-based report of missing `["output-shape"]` for those tools is a classification artifact, not a coverage gap; round-trip tests do not apply to read-only tools. [determinism-20261115T163039-jay-flowers]
- Pin the migrated gate's option-array literals, tool-ownership directive, and untrusted-input marker with span-scoped assertions in scaffold_test.go so the prose cannot drift. [determinism-20261115T163039-jay-flowers]

## CI toolchains and local preflight

- `actions/setup-go` v7 sets `GOTOOLCHAIN=local` when using `go-version-file`, so `go install` fails if the installed tool requires a newer Go version than the repository floor. [supply-chain-20261107T172208-jay-flowers]
- For a point-in-time scanner whose inputs already float, a step-local `GOTOOLCHAIN=auto` with an inline rationale is a defensible reproducibility trade-off: the downloaded toolchain is checksum-verified, but its version is resolved at runtime. [ci-cd-20261107T172217-jay-flowers, supply-chain-20261107T172208-jay-flowers]
- Pin the toolchain for release artifact builds and co-bump the pin when the installed tool raises its Go requirement; a stale pin fails explicitly rather than silently degrading. [ci-cd-20261107T172217-jay-flowers]
- Retire a scanner's override once the repository's `go.mod` floor meets the tool's requirement. [supply-chain-20261107T172208-jay-flowers]
- If local `make check` reports a lint failure despite green upstream CI, rerun the same local linter in a detached worktree at the merge base; an identical finding is baseline debt, not a reason to enter the change's fix loop. [preflight-baseline-20261115T204747-jay-flowers]
- If a concurrent OpenCode host creates a gitignored `.opencode/package-lock.json` during `make plugin-test`, remove the stray lock and rerun the target rather than deleting `node_modules`. [preflight-baseline-20261115T204747-jay-flowers]

## History

- 2026-04-27: constructor `*T` -> `(*T, error)` codified (go-patterns-1).
- 2026-05-07/10: Fscanln bare-CR hang diagnosed (stdin-prompt-1),
  then reiterated as "fundamentally broken". Fixed only in
  cmd/unbound-force/sandbox.go:276-285 (D14); the Extract prompt at
  internal/sandbox/sandbox.go:793 predates the fix and remains the
  sole live call site. The drafted convention-pack Fscanln ban was
  never adopted — the pattern is convention, not enforcement.
- 2026-05-10: status-based devpod verification recorded.
- 2026-10-12/15: TypeScript DRY lessons (normalizeModelName
  delegation; branchType output contract) generalized into Go.
- Signature drift: older learning prose cites shapes that never
  existed or no longer do — ExecCommandFunc was never a real type;
  dewey's resolveAuthor now returns string only (learning.go:126).
  Trust Oct 2026 audit signatures over learning prose.
