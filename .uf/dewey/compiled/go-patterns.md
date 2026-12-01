---
tier: draft
compiled_at: 2026-10-25T16:38:43Z
compiled_by: rits/zai-org/glm-5-3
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

## bug-patterns-20261102T043506-jay-flowers

Cobra prints the full command usage block after any error returned from a command's RunE unless SilenceUsage is set to true on the root or executing command. Diagnostic commands that intentionally exit non-zero on environment check failures therefore imply an invocation error that never occurred. Verified in unbound-force issue #577: `uf doctor` (internal/doctor/doctor.go returns `fmt.Errorf("%d check(s) failed", ...)`, wired through RunE in cmd/unbound-force/main.go) printed "Error: 1 check(s) failed" followed by the doctor usage and flag list because the root command sets only Use/Short/Version — a repo-wide grep found no SilenceUsage/SilenceErrors anywhere. Fix pattern: set SilenceUsage: true at the root so every subcommand treats runtime failures uniformly; --help output is unaffected, but flag-parse errors also stop printing usage unless re-enabled via FlagErrorFunc. Regression test: drive the root command against a failing check and assert stderr contains no "Usage:" while the returned error stays non-nil.

## bug-patterns-20261102T043512-jay-flowers

Cobra prints the full command usage block after any RunE runtime error unless SilenceUsage is set (default false). For diagnostic/health-check CLIs such as `uf doctor`, where exit code 1 signals environmental findings (e.g., "1 check(s) failed" from internal/doctor Run) rather than an invocation error, this default conflates environment failures with syntax errors and buries the actual failed check below usage text in long reports. Verified in unbound-force issue #577: cmd/unbound-force/main.go defines the root command without SilenceUsage, and internal/doctor/doctor.go returns "%d check(s) failed" as a RunE error, triggering usage output. The standard fix pattern: set SilenceUsage at RunE entry (after flag parsing) or on the root command, keeping usage for --help and flag-parse errors; regression tests should assert stderr lacks "Usage:" on the runtime-failure path while invalid-flag paths retain it.

## go-patterns-20261102T000955-jay-flowers

When a pattern-migration change replaces a banned construct at one call site, sibling call sites can survive in other files of the same package. In unbound-force, the sandbox-ide-flag change (design D14) replaced fmt.Fscanln with bufio.Scanner in the Destroy confirmation (cmd/unbound-force/sandbox.go:276-291) but the Extract patch-apply confirmation at internal/sandbox/sandbox.go:793 kept fmt.Fscanln; the straggler surfaced only via the 2026-10-25 knowledge-base audit and the go-patterns compiled article's "KNOWN REMAINING VIOLATION" marker (issue #822). At fix time, run a repo-wide grep for the banned construct instead of fixing only the in-scope call site — the grep is cheap, and without it the migration depends on later audits to catch stragglers.

## go-testing-20261027T182835-jay-flowers

In Go table tests that collect results into a map keyed by result name, a zero-valued enum makes a plain lookup indistinguishable from absence. In unbound-force's internal/doctor, Severity's zero value is Pass, so `results["replicator version"].Severity != Pass` fails correctly for a Warn result but `results["x"].Severity == Pass` passes even when "x" was never emitted — a sub-check that silently stops appending its result would keep the test green. When asserting a zero-value outcome (Pass, 0, "", false, nil), first assert presence explicitly: `if _, ok := results[name]; !ok { t.Errorf("%s result not found", name) }`. The replicator-version-floor tests (TestCheckReplicator_AllPass, TestCheckReplicator_VersionFloor) demonstrate the pattern with an explanatory comment; future doctor sub-check tests should inherit it.

## issue-triage-20261102T000959-jay-flowers

Pattern-migration design decisions scoped to a single call site silently leave sibling call sites un-fixed in other layers. In unbound-force, design decision D14 (sandbox-ide-flag change) replaced fmt.Fscanln with bufio.Scanner for the destroy confirmation in cmd/unbound-force/sandbox.go only; the Extract confirmation at internal/sandbox/sandbox.go:793 survived the fix because task 6.4 named exactly one function. The violation persisted for months and was caught only by a knowledge-base audit (compiled go-patterns, 2026-10-25), since no lint rule enforces the Fscanln ban. Cheap mitigation when landing any "replace X with Y" decision: grep the banned symbol repo-wide in the same change and either fix or explicitly ticket every remaining call site.

## schema-drift-20261102T051814-jay-flowers

Schema-writer drift pattern: in schema-first Go projects, a runtime struct field tagged `json:"field,omitempty"` combined with a JSON Schema (generated from a separate mirror struct without omitempty) that lists the field in `required` produces artifacts that silently fail the project's own schema validation. Sample-based schema tests do not catch this because samples are hand-authored with the field present. The detecting test is a round-trip: write an artifact through the production writer function, then validate the written file against the canonical schema. Observed in unbound-force/unbound-force#557 (envelope `context` field: `internal/artifacts/artifacts.go` omits it via omitempty + nil-context convenience wrapper, while `schemas/envelope/v1.0.0.schema.json` requires it and `internal/schemas/types.go` EnvelopeSchema mirror declares it required).

## test-architecture-20261025T200951-jay-flowers

Guard tests that enumerate a production data set must consume the shared enumeration helper rather than re-implementing the walk inline. In internal/scaffold, assetPaths() (scaffold.go:2145) exists precisely so tests verify the embedded asset manifest against one enumeration; a test that inlines its own fs.WalkDir copy adds a second drift surface — when the production walk changes, the guard silently validates a set production no longer reads. Second rule from the same trap: a raw enumeration over embed.FS is a superset of Run()'s filtered write set (Run applies devcontainer, activation-gated, and DivisorOnly/pack filters), so guard comments must describe the enumerated set as a conservative superset — never "exactly the paths Run() can scaffold".

