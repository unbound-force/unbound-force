---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - error-handling-20261102T170220-jay-flowers
  - error-handling-20261102T170227-jay-flowers
  - issue-triage-20261102T043515-jay-flowers
  - quick-fix-push-state-catch-to-zero-20261025T195219-jay-flowers
  - scaffold-20261102T133010-jay-flowers
topic: fail-fast
---

## error-handling-20261102T170220-jay-flowers

When consolidating duplicated error-handling catch blocks into a shared classification helper (like hostResolutionFailureResult in review-dispatch), the explicit sanitizeInvocationError() wrapper at the old call sites becomes redundant ONLY because failedResult() in .opencode/lib/agent-executor.ts applies sanitizeInvocationError() internally to every message (L184). This makes failedResult the single sanitization chokepoint for all dispatch error results. Before dropping an explicit sanitize call during such an extraction, verify the downstream constructor sanitizes internally, and pin the property with redaction assertions in tests (Bearer value, URL query string, home path must not survive) driven through the new shared helper on every branch that uses it. The split-host-resolution-failure-classes change (RD-FR-038) did both: the transient test throws an error carrying a fake Bearer token, query string, and home path, and asserts the sanitized markers appear in the surfaced message.

## error-handling-20261102T170227-jay-flowers

In the unbound-force shared plugin library, failedResult() (.opencode/lib/agent-executor.ts, error: { code, message: sanitizeInvocationError(message), retryable }) is the single sanitization seam for tool-result errors. Explicit sanitizeInvocationError(...) wrappers around text passed to failedResult() are redundant double-passes (the redaction regexes are idempotent), and catch blocks re-routed through a shared classification helper can safely pass raw errorText() as long as the final construction goes through failedResult(). When reviewing such a re-route, verify the seam directly (read the constructor) instead of trusting the helper's doc comment — the spec's "single sanitizeInvocationError() pass" requirement is satisfied at the constructor, not at the call site. Verified in split-host-resolution-failure-classes (RD-FR-038): dropping the explicit wrapper at the host-resolution catch seam preserved the sanitized transient form exactly (Bearer/query-string/home-path redaction pinned by tests).

## issue-triage-20261102T043515-jay-flowers

Cobra RunE plus an unset root SilenceUsage reliably reproduces "usage printed after runtime failure": Execute() prints the error and UsageString whenever RunE returns a non-nil error and SilenceUsage is false. Fast triage verification: grep the repo for SilenceUsage (zero matches confirms the root-cause claim) and confirm the failing path returns its error through RunE (in unbound-force, internal/doctor/doctor.go returns "N check(s) failed" and newDoctorCmd uses RunE, while cmd/unbound-force/main.go:22-26 sets only Use/Short/Version on the root). Fix-design nuance for assessing verification plans: a root-level SilenceUsage:true also suppresses usage for flag-parse errors, so a complete regression plan asserts both boundaries — no "Usage:" in stderr on runtime failure, and "Usage:" preserved for --help and invalid flags — which discriminates a blanket root fix from setting cmd.SilenceUsage inside RunE. Existing test scaffolding (executing newDoctorCmd with SetOut/SetErr buffers over a tool-less t.TempDir that yields failing checks) makes such a regression test follow the repo's io.Writer-injection pattern and fail pre-fix, pass post-fix (TC-006).

## quick-fix-push-state-catch-to-zero-20261025T195219-jay-flowers

Delegation-timeout recovery pattern (branch quick/fix-push-state-catch-to-zero, 2026-10-25): when uf_delegate_command times out at the default 10-minute limit after partial work, the recovery that works is to inspect git status to confirm partial modifications exist, then re-delegate with timeout 1800000 and an explicit instruction to complete the existing uncommitted work without restarting — the child re-orients on the working tree and finishes the job. Reverting or restarting from scratch wastes the completed portion and risks conflicting edits; the timed-out child session's partial output is recoverable state, not corruption.

## scaffold-20261102T133010-jay-flowers

When adding an early-exit mode to a scaffold engine's Run(), design the mode's failure accounting together with its dispositions, diffing against the incumbent soft-failure precedent already in the same function. Case (init-override-stubs-gitignore-sync review, 2026-11-02): the new OverridesOnly early return prints its sub-tool dispositions via printSummary but unconditionally returns an empty Result and nil error, while the same Run() carries the D12 precedent — pluginResult sets Status "partial" and increments FailedSubTools for a failed activation while deliberately keeping the CLI exit code zero. The new mode's I/O failures (action "failed", err nil, detail rendered only on the summary line) therefore leave Status empty, FailedSubTools 0, and exit code 0 — machine-invisible to CI and scripting even though a human reading the summary sees them. Review technique: for every new Run() branch or early exit, enumerate how each disposition it can produce maps onto the Result fields (Status, FailedSubTools) and the error return, and require either coverage or an explicit documented decision — mirroring how D12 documented plugin activation's soft-failure contract. The companion wiring rule: when a safety ordering is expressed as call sequence ("seed X after Y"), check whether the code gates on Y's disposition; sequence alone does not enforce the chain.

