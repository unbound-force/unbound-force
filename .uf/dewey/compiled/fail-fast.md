---
tier: draft
compiled_at: 2026-12-01T21:24:42Z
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

## Current State (November 2026)

The anti-pattern: code silently falls back to a default, or reports success with zero values that mask a failure, when it should error explicitly.

### Still live as of the October audit

- **sandbox `autoDetectBackend`** (unbound-force `internal/sandbox/backend.go:130-139`): When DevPod is intended but `.devcontainer/devcontainer.json` is missing or `devpod` is off `PATH`, backend detection silently falls back to Podman. The proposed warn-on-fallback convention was never adopted; the closest adopted rule is `default.md` CS-006 (errors MUST NOT be silently swallowed).
- **dewey `DetermineSanitizeMode`** (`sanitize/sanitize.go:324`): Web and GitHub sources use `warn`; everything else uses `off`. A new source type silently gets `off` unless the switch is updated.

### Fixed exemplars (patterns to copy)

- **Gateway region** (`internal/gateway/provider.go:203-212`, fix `79dc563`): Region `"global"` now errors explicitly and names the override environment variables, instead of silently falling back to `us-east5` and failing later on `rawPredict`.
- **Gateway token refresh** (`internal/gateway/provider.go:247-253`, fix `3f1bf3b`): A failed background refresh atomically clears the token under `tokenMu`, so `PrepareRequest` returns a clear error instead of forwarding a stale token into 401s.
- **Gaze threshold flags** (`cmd/gaze/main.go:2127-2130`): Thresholds use `*int`: nil means not provided; non-nil, including `*0`, means an active threshold. This distinguishes unavailable from computed zero.
- **Replicator coverage averaging** (`Makefile:50`): The awk `END {if(c>0) ... else print "0.0"}` guard stops an empty or renamed package from silently yielding a passing 0.0% average.
- **Finale base and push counts**: `uf_finale_base_state` was fixed on 2026-10-23 in `1f3e52f`; a successful `behindBy: 0` now means the branch is current with base. The October audit identified bare catches in `uf_finale_push_state` (unbound-force `.opencode/plugins/uf-finale/index.ts:381,387`) that left `behindBy` at zero in a success envelope feeding the step-5 push gate. That sibling defect is now fixed too: both tools route `git rev-list --count` execution and parsing failures through distinct retryable failure envelopes (`BASE_SYNC_COUNT` via PR #812 and `PUSH_SYNC_COUNT` via issue #821), with soft-gate handling on the consumer side. [error-handling-20261025T195210-jay-flowers, error-handling-20261025T195217-jay-flowers]

## When to fail and when to fall back

Fail explicitly instead of defaulting silently when the default differs from user intent, data could be lost or corrupted, the fallback masks a configuration problem, or zero carries meaning. Silent defaults remain appropriate for the documented common case or backward compatibility; when a failure forces a fallback, warn the operator.

For tool envelopes, a successful response with a default-zero field that drives consumer branching is a false negative: the consumer cannot distinguish a real zero from a failed count. Return a failure envelope for decision-essential counts, or represent unavailability explicitly with a nullable field such as `behindBy: number | null` (or `*T` in Go).

Related examples: dewey's warn-by-default sanitization logs findings and blocks only when strict mode is selected. Extending dewey's five-tier trust ordering—authored > curated > validated > draft > untrusted (`source/config.go:79`)—required tracing every consumer so that untrusted sources never silently inherited draft treatment.

## Hardening subprocess count failures

1. **Audit sibling tools in the same change.** Search for the same catch-and-coerce pattern wherever a count drives a gate. Fixing `uf_finale_base_state` initially left the identical defect in `uf_finale_push_state`; both consume `git rev-list --count` output to make gate decisions using values such as `behindBy` and `diverged`. [error-handling-20261025T195217-jay-flowers]
2. **Put both count executions and their parsing inside one `try`/`catch`.** Use a shared strict parser such as `parseRevCount`: trim stdout, require the whole token to match `/^\d+$/`, then call `parseInt`. Finiteness alone is not validation: `parseInt("2x", 10)` returns the finite value `2`. Keep `Number.isFinite` as a second check for digit strings long enough to overflow. Route execution and parse errors through the same retryable failure envelope for that tool, with a distinct code. [error-handling-20261025T195210-jay-flowers, error-handling-20261025T195217-jay-flowers]
3. **Update the consumer in the same change.** Add the soft-gate branch to the consuming command and its byte-identical scaffold mirror, and name a safe fallback mode in the usage docs. Regression-test an execution throw, garbage or empty stdout, and prefix-numeric stdout such as `"2x"`. [error-handling-20261025T195210-jay-flowers, error-handling-20261025T195217-jay-flowers]

The 2026-10-25 sweep found no remaining `parseInt(...) || 0` count coercions in `.opencode/plugins/`. The remaining `parseInt` sites parse regex-captured issue or PR numbers, not counts with a gate-deciding zero sentinel. [error-handling-20261025T195210-jay-flowers]

## Testing fallbacks and surfaced errors

**Assert both the applied fallback and the warning.** Set the configured value to something other than the default, then corrupt the config contents so the loader throws. Deleting the file can exercise an absent-config default path instead of the catch branch. In review-dispatch PR #860, the scratch matrix sets `per_run_timeout_seconds` to `1200`; after corrupting it, the test invokes `dispatch_review_runs` without `per_run_timeout_ms` and checks both the persisted timeout provenance (`base_ms: 600_000`, not `1_200_000`) and the invocation's degradation warning. If the fixture already equals the default, the applied value cannot distinguish a fallback from a successful load. A value-only assertion misses a dropped warning; a warning-only assertion misses an incorrect limit. [test-quality-20261029T131608-jay-flowers]

**Preserve redaction when consolidating catches.** In review-dispatch, `hostResolutionFailureResult` can omit the old call sites' explicit `sanitizeInvocationError()` wrappers only because `failedResult()` in `.opencode/lib/agent-executor.ts:184` sanitizes every message internally. Before removing a wrapper, verify that the downstream constructor sanitizes, then test redaction through the shared helper on every branch that uses it. The RD-FR-038 transient-failure test throws an error containing a fake Bearer token, a URL query string, and a home path, then checks that the surfaced message shows the redaction markers rather than those values. [error-handling-20261102T170220-jay-flowers]

## History

- Compiled 2026-08-14; audited claim by claim against current code and recompiled in October 2026.
- Two August claims were stale even at compile time: the `buildSteps()` ordering bug (Gaze before `gh`) had already been fixed on August 12 (`e98360e`), and dewey's `ParseDocument` no longer silently overwrote metadata.
- The 2026-10-23 finale catch-to-zero learning and its same-day `1f3e52f` fix are folded into the exemplars above.
