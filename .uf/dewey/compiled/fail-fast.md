---
tier: draft
compiled_at: 2026-12-02T19:52:09Z
compiled_by: dewey-distill-auto
sources:
  - ci-1
  - error-handling-20261023T171909-jay-flowers
  - error-handling-20261025T195210-jay-flowers
  - error-handling-20261025T195217-jay-flowers
  - error-handling-20261102T170220-jay-flowers
  - test-quality-20261029T131608-jay-flowers
topic: fail-fast
synthesis_model: gpt-6.2-sol
---

# Fail Fast

## Current State (October 2026)

The anti-pattern: code silently falls back to a default, or reports
success with zero values masking a failure, when it should error
explicitly. All claims verified against current code.

### Still live

- **sandbox autoDetectBackend** (unbound-force
  `internal/sandbox/backend.go:130-139`): DevPod intended but
  `.devcontainer/devcontainer.json` missing (or devpod off PATH)
  → silent Podman fallback. The proposed warn-on-fallback
  convention rule was never adopted; the closest adopted rule is
  `default.md` CS-006 (errors MUST NOT be silently swallowed).
- **dewey DetermineSanitizeMode** (`sanitize/sanitize.go:324`):
  web/github → warn, everything else → `off`; a new source type
  silently sanitizes as `off` unless the switch is updated.

### Fixed exemplars (patterns to copy)

- **gateway region** (`internal/gateway/provider.go:203-212`, fix
  79dc563): region "global" errors explicitly with override env
  vars named, instead of silently falling back to `us-east5` and
  failing later on rawPredict.
- **gateway token refresh** (`internal/gateway/provider.go:247-253`,
  fix 3f1bf3b): failed background refresh atomically clears the
  token under `tokenMu`, so `PrepareRequest` returns a clear error
  instead of forwarding a stale token into 401s.
- **gaze threshold flags** (`cmd/gaze/main.go:2127-2130`):
  thresholds use `*int` — nil = not provided, non-nil (including
  `*0`) = active threshold — making "unavailable" distinguishable
  from "computed zero".
- **replicator coverage averaging** (`Makefile:50`): the awk
  `END {if(c>0) ... else print "0.0"}` guard stops an empty or
  renamed package from silently yielding a passing 0.0% average.
- **uf_finale_base_state** (fix 1f3e52f, 2026-10-23): rev-list
  count failures now return a retryable failure envelope
  (`BASE_SYNC_COUNT`) treated as a soft gate, so `behindBy: 0`
  reliably means "current with base".
- **uf_finale_push_state** (unbound-force, issue #821): the sibling defect left by the base-state fix is now fixed; subprocess failures and invalid count output return a retryable `PUSH_SYNC_COUNT` failure envelope instead of a success envelope with a default zero. [error-handling-20261025T195210-jay-flowers, error-handling-20261025T195217-jay-flowers]

### The rule

Fail explicitly instead of defaulting silently when the default
differs from user intent, data could be lost or corrupted, the
fallback masks a configuration problem, or zero carries meaning
(use `*T` / nullable fields). Silent defaults remain appropriate
for the documented common case or backward compatibility — but
log a warning.

For tool envelopes (2026-10-23 learning): a success envelope with
default-zero numeric fields driving consumer branching is a false
negative — "genuinely zero" is indistinguishable from "count
failed". Return a failure envelope for decision-essential counts,
or make the field nullable (`behindBy: number | null`).

When hardening a failure envelope, grep sibling tools for the same catch or zero coercion and fix them in the same increment: both finale tools count `git rev-list --count` output and feed gate decisions through `behindBy` or `diverged`, but PR #812 fixed only the base tool and the push tool needed issue #821. [error-handling-20261025T195217-jay-flowers]

The recipe shipped for both count paths (`BASE_SYNC_COUNT` via PR #812 and `PUSH_SYNC_COUNT` via issue #821). [error-handling-20261025T195210-jay-flowers]

1. Replace the separate swallowing catches with one `try`/`catch` around both count executions and their parsing. [error-handling-20261025T195210-jay-flowers]
2. Use a strict helper such as `parseRevCount` to require the entire trimmed token to match `/^\d+$/` before calling `parseInt`: `2x` otherwise parses as a finite 2. [error-handling-20261025T195217-jay-flowers] Keep `Number.isFinite` as a second check for digit strings long enough to overflow. [error-handling-20261025T195210-jay-flowers]
3. Route execution and parsing errors through the same retryable failure envelope, using the distinct code for that tool. [error-handling-20261025T195210-jay-flowers, error-handling-20261025T195217-jay-flowers]
4. Wire the consumer in the same increment: add a soft-gate branch to the consuming command and its byte-identical scaffold mirror, and name a safe fallback mode in the usage docs. [error-handling-20261025T195210-jay-flowers]
5. Regression-test a subprocess throw, garbage or empty stdout, and prefix-numeric stdout such as `2x`. [error-handling-20261025T195210-jay-flowers]

The 2026-10-25 sweep found no remaining `parseInt(...) || 0` count coercions in `.opencode/plugins/`; the remaining `parseInt` sites parse regex-captured issue or PR numbers and do not use a gate-deciding zero sentinel. [error-handling-20261025T195210-jay-flowers]

Related encodings: dewey's warn-by-default sanitization (findings
logged; blocking opt-in via strict mode) and the 5-tier trust
ordering — authored > curated > validated > draft > untrusted
(`source/config.go:79`) — whose extension required tracing every
consumer so untrusted never inherited draft treatment silently.

## Testing fallback and failure handling

To test a fallback-to-defaults branch, set the configured value to something other than the fallback, then corrupt the source so loading throws, and assert both the applied fallback and the operator-visible warning. [test-quality-20261029T131608-jay-flowers] Corrupt the file contents rather than deleting the file: a missing configuration may be treated as absent and defaulted without ever entering the catch branch. [test-quality-20261029T131608-jay-flowers]

In review-dispatch PR #860, set the scratch matrix's `per_run_timeout_seconds` to 1200, corrupt the matrix so `loadPolicies` throws, and invoke `dispatch_review_runs` without `per_run_timeout_ms`. [test-quality-20261029T131608-jay-flowers] Assert that the persisted run's timeout provenance `base_ms` is `600_000`, not `1200_000`, and that the invocation warnings include the degradation message. [test-quality-20261029T131608-jay-flowers] A value-only assertion misses a dropped warning, a warning-only assertion misses a wrong limit, and a fixture already equal to the default cannot distinguish a failed load from a successful one by value. [test-quality-20261029T131608-jay-flowers]

When extracting duplicated catches into a shared classifier, remove explicit sanitization at the old call sites only after verifying that the downstream result constructor sanitizes every message. [error-handling-20261102T170220-jay-flowers] In review-dispatch, `hostResolutionFailureResult` can rely on `failedResult()` as the single sanitization point for dispatch error results because `failedResult()` calls `sanitizeInvocationError()` internally in `.opencode/lib/agent-executor.ts` (L184). [error-handling-20261102T170220-jay-flowers] Exercise every branch that uses the shared helper and assert that the raw Bearer value, URL query string, and home path do not survive. [error-handling-20261102T170220-jay-flowers] The `RD-FR-038` transient test throws an error containing all three and checks for the redaction markers in the surfaced message. [error-handling-20261102T170220-jay-flowers]

## History

- Compiled 2026-08-14; audited claim-by-claim, recompiled October
  2026.
- Two August claims were stale even at compile time: the
  `buildSteps()` ordering bug (Gaze before gh) was already fixed
  Aug 12 (e98360e), and dewey `ParseDocument`'s silent metadata
  overwrite no longer exists in current dewey.
- The 2026-10-23 error-handling learning (success-envelope
  catch-to-zero in finale tooling) is folded in above; its
  prescribed fix shipped the same day as 1f3e52f.
