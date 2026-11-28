---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - bug-patterns-20261102T043506-jay-flowers
  - bug-patterns-20261102T043508-jay-flowers
  - bug-patterns-20261102T043510-jay-flowers
  - bug-patterns-20261102T043512-jay-flowers
  - cobra-20261102T043504-jay-flowers
  - go-patterns-20261102T000955-jay-flowers
  - issue-triage-20261102T000956-jay-flowers
  - issue-triage-20261102T000959-jay-flowers
topic: go-patterns
---

## bug-patterns-20261102T043506-jay-flowers

Cobra prints the full command usage block after any error returned from a command's RunE unless SilenceUsage is set to true on the root or executing command. Diagnostic commands that intentionally exit non-zero on environment check failures therefore imply an invocation error that never occurred. Verified in unbound-force issue #577: `uf doctor` (internal/doctor/doctor.go returns `fmt.Errorf("%d check(s) failed", ...)`, wired through RunE in cmd/unbound-force/main.go) printed "Error: 1 check(s) failed" followed by the doctor usage and flag list because the root command sets only Use/Short/Version — a repo-wide grep found no SilenceUsage/SilenceErrors anywhere. Fix pattern: set SilenceUsage: true at the root so every subcommand treats runtime failures uniformly; --help output is unaffected, but flag-parse errors also stop printing usage unless re-enabled via FlagErrorFunc. Regression test: drive the root command against a failing check and assert stderr contains no "Usage:" while the returned error stays non-nil.

## bug-patterns-20261102T043508-jay-flowers

Cobra CLI triage signature: a bug report pairing "Error: &lt;message&gt;" with full command usage output, for a correctly invoked command, almost always means a runtime error returned from RunE with SilenceUsage unset on the root command — Cobra prints usage for every returned error unless silenced. Fix pattern: set SilenceUsage on the root command, keep usage output on the flag-parse/argument-error path, and lock the behavior in with a regression test asserting stderr on an injected runtime failure contains the error but not "Usage:", while --help and invalid-flag invocations still print usage. Verified on unbound-force issue #577 (uf doctor, v0.17.0): the website troubleshooting docs direct users to run uf doctor in broken environments, so the misleading usage output lands exactly on the audience doctor serves. Applies to every Unbound Force Go CLI (uf, gaze, dewey, replicator), all built on spf13/cobra.

## bug-patterns-20261102T043510-jay-flowers

Cobra CLI bug pattern (verified during triage of unbound-force issue #577): when a command's RunE returns a runtime error and neither the root command nor the subcommand sets SilenceUsage, Cobra prints "Error: ..." followed by the full command usage — implying the user misinvoked the command when the failure is actually a runtime/diagnostic one (e.g., a failed environment check in `uf doctor`). Root cause confirmed in cmd/unbound-force/main.go: the root cobra.Command sets only Use/Short/Version, and doctor.Run's error propagates through RunE to root.Execute(). Fix subtlety worth checking at review time: setting SilenceUsage statically on the root command also suppresses usage for flag-parse errors; the pattern that suppresses usage only for runtime failures is setting cmd.SilenceUsage = true dynamically inside RunE (after flag parsing succeeds). A compliant regression test asserts stderr contains no "Usage:" on runtime failure while `--help` and invalid-flag paths retain usage/help output. All Unbound Force hero CLIs (uf, gaze, dewey, replicator) are Cobra-based — when a similar "usage printed after runtime failure" report appears, check the root command for the missing SilenceUsage and prefer the dynamic in-RunE form.

## bug-patterns-20261102T043512-jay-flowers

Cobra prints the full command usage block after any RunE runtime error unless SilenceUsage is set (default false). For diagnostic/health-check CLIs such as `uf doctor`, where exit code 1 signals environmental findings (e.g., "1 check(s) failed" from internal/doctor Run) rather than an invocation error, this default conflates environment failures with syntax errors and buries the actual failed check below usage text in long reports. Verified in unbound-force issue #577: cmd/unbound-force/main.go defines the root command without SilenceUsage, and internal/doctor/doctor.go returns "%d check(s) failed" as a RunE error, triggering usage output. The standard fix pattern: set SilenceUsage at RunE entry (after flag parsing) or on the root command, keeping usage for --help and flag-parse errors; regression tests should assert stderr lacks "Usage:" on the runtime-failure path while invalid-flag paths retain it.

## cobra-20261102T043504-jay-flowers

Cobra prints the full command usage after any RunE error unless SilenceUsage is set on the command or root, so runtime failures render as if the user mistyped the invocation (unbound-force#577: `uf doctor` exits 1 on failed environment checks, then prints "Error: N check(s) failed" followed by Usage). Verified in code: the root command in cmd/unbound-force/main.go set only Use/Short/Version with zero SilenceUsage occurrences repo-wide, while internal/doctor.Run returned the failure-count error through RunE to root.Execute(). Fix pitfall: setting SilenceUsage statically on the root also suppresses usage for unknown flags and in-RunE flag-value validation (e.g., doctor's --format check), violating the requirement that invalid syntax retain usage. Prefer setting cmd.SilenceUsage = true inside RunE after flag validation, with regression tests asserting runtime failures print no "Usage:" while --help and invalid-flag paths keep it.

## go-patterns-20261102T000955-jay-flowers

When a pattern-migration change replaces a banned construct at one call site, sibling call sites can survive in other files of the same package. In unbound-force, the sandbox-ide-flag change (design D14) replaced fmt.Fscanln with bufio.Scanner in the Destroy confirmation (cmd/unbound-force/sandbox.go:276-291) but the Extract patch-apply confirmation at internal/sandbox/sandbox.go:793 kept fmt.Fscanln; the straggler surfaced only via the 2026-10-25 knowledge-base audit and the go-patterns compiled article's "KNOWN REMAINING VIOLATION" marker (issue #822). At fix time, run a repo-wide grep for the banned construct instead of fixing only the in-scope call site — the grep is cheap, and without it the migration depends on later audits to catch stragglers.

## issue-triage-20261102T000956-jay-flowers

When triaging convention-violation issues sourced from knowledge-base audits, verify "last remaining violation" claims with a repo-wide grep but distinguish live call sites from comment mentions. In unbound-force, grepping for Fscanln returns two matches: internal/sandbox/sandbox.go:793 (the executable violation) and cmd/unbound-force/sandbox.go:277 (a comment inside the fixed D14 exemplar that names fmt.Fscanln while explaining why it is banned). Counting string matches instead of call sites would misreport the violation count and could wrongly challenge the issue's "last remaining" claim. Read each grep hit's line context before confirming or rejecting such claims.

## issue-triage-20261102T000959-jay-flowers

Pattern-migration design decisions scoped to a single call site silently leave sibling call sites un-fixed in other layers. In unbound-force, design decision D14 (sandbox-ide-flag change) replaced fmt.Fscanln with bufio.Scanner for the destroy confirmation in cmd/unbound-force/sandbox.go only; the Extract confirmation at internal/sandbox/sandbox.go:793 survived the fix because task 6.4 named exactly one function. The violation persisted for months and was caught only by a knowledge-base audit (compiled go-patterns, 2026-10-25), since no lint rule enforces the Fscanln ban. Cheap mitigation when landing any "replace X with Y" decision: grep the banned symbol repo-wide in the same change and either fix or explicitly ticket every remaining call site.

