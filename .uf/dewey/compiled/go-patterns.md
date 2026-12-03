---
tier: draft
compiled_at: 2026-12-02T19:54:24Z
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

### Error wrapping

- `fmt.Errorf("context: %w", err)` is pack CS-006 MUST
  (.opencode/uf/packs/go.md:17); context MUST name the failed
  operation. ~180 `%w` wraps across internal/ + cmd/ (audit count 179).

### Cobra error handling

- Cobra prints the full usage block after a `RunE` error unless `SilenceUsage` is set on the root or executing command. [bug-patterns-20261102T043506-jay-flowers, bug-patterns-20261102T043512-jay-flowers]
- In unbound-force issue #577, `uf doctor` returned an error reporting failed checks, but the root command in cmd/unbound-force/main.go did not set `SilenceUsage`, so Cobra printed usage and flags as if the invocation were invalid. [bug-patterns-20261102T043506-jay-flowers, bug-patterns-20261102T043512-jay-flowers]
- Set `SilenceUsage` at `RunE` entry, after flag parsing, to suppress usage on runtime failures while retaining it for invalid flags. [bug-patterns-20261102T043512-jay-flowers]
- To suppress runtime usage across subcommands, set `SilenceUsage: true` on the root; `--help` is unaffected, but restoring usage for flag-parse errors requires `FlagErrorFunc`. [bug-patterns-20261102T043506-jay-flowers]
- Regression-test through the root command: a failing check must return a non-nil error without `Usage:` on stderr, and an invalid flag should still show usage if that behavior is intended. [bug-patterns-20261102T043506-jay-flowers, bug-patterns-20261102T043512-jay-flowers]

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

### Test assertions and guard tests

- Before asserting a zero-valued result from a Go map, check presence with the two-value lookup; otherwise a missing key can satisfy the assertion. [go-testing-20261027T182835-jay-flowers]
- In internal/doctor, the zero value of `Severity` is `Pass`, so a test can pass when a sub-check stops emitting its result; `TestCheckReplicator_AllPass` and `TestCheckReplicator_VersionFloor` show how to check for presence explicitly. [go-testing-20261027T182835-jay-flowers]
- Guard tests for a production data set should call the shared enumeration helper rather than duplicate the walk: in internal/scaffold, use `assetPaths()` instead of inlining `fs.WalkDir`, so a change to production enumeration cannot leave the test checking a stale set. [test-architecture-20261025T200951-jay-flowers]
- Describe the raw `embed.FS` enumeration as a conservative superset of the paths `Run()` writes, not an exact match: `Run()` applies devcontainer, activation-gated, and DivisorOnly/pack filters. [test-architecture-20261025T200951-jay-flowers]

### JSON schema and artifact writers

- A runtime field tagged `json:"field,omitempty"` can be omitted even when the canonical JSON Schema lists it as `required`, especially when the schema is generated from a separate mirror struct. [schema-drift-20261102T051814-jay-flowers]
- In unbound-force/unbound-force#557, the nil-context convenience wrapper let the production writer omit the envelope's `context` field, but the `EnvelopeSchema` mirror and schemas/envelope/v1.0.0.schema.json required it. [schema-drift-20261102T051814-jay-flowers]
- Test this contract by writing an artifact through the production writer and validating the written file against the canonical schema; hand-authored samples that already include the required field won't catch the omission. [schema-drift-20261102T051814-jay-flowers]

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
