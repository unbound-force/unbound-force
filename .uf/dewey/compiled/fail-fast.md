---
tier: draft
compiled_at: 2026-10-25T16:40:58Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - ci-1
  - error-handling-20261023T171909-jay-flowers
  - error-handling-20261025T195210-jay-flowers
  - error-handling-20261025T195217-jay-flowers
  - error-handling-20261102T170220-jay-flowers
  - test-quality-20261029T131608-jay-flowers
topic: fail-fast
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
- **uf_finale_push_state** (unbound-force
  `.opencode/plugins/uf-finale/index.ts:381,387`): bare `catch`
  blocks swallow rev-list count failures, leaving `behindBy` at
  0 in a success envelope feeding the step-5 push gate (the
  base_state sibling defect; fixed there in 1f3e52f, live here).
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

Related encodings: dewey's warn-by-default sanitization (findings
logged; blocking opt-in via strict mode) and the 5-tier trust
ordering — authored > curated > validated > draft > untrusted
(`source/config.go:79`) — whose extension required tracing every
consumer so untrusted never inherited draft treatment silently.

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

## error-handling-20261025T195210-jay-flowers

Fix recipe for subprocess-count catch-to-zero (shipped 2-for-2 in the uf-finale plugin: BASE_SYNC_COUNT via PR 812, PUSH_SYNC_COUNT via issue #821): (1) merge per-catch swallowing try blocks into ONE try/catch around both count execs; (2) parse through a strict helper that validates the full trimmed token is digits (/^\d+$/) before parseInt runs — parseInt is prefix-tolerant, so "2x" parses as 2 and must be rejected; keep the Number.isFinite check as defense-in-depth for overflow-length digit strings; (3) route exec throws AND parse throws through one retryable failure envelope with a distinct code; (4) wire the consumption side in the same increment — a soft-gate branch in the consuming command file plus its byte-identical scaffold mirror and a usage-doc clause naming a safe fallback mode; (5) regression-test all three failure shapes: exec throw, garbage/empty stdout, and prefix-numeric stdout ("2x"). Post-sweep grep (2026-10-25) confirms no remaining parseInt(...) || 0 count coercions in .opencode/plugins/ — the remaining parseInt sites parse regex-captured issue/PR numbers, a different shape without a gate-deciding zero sentinel.

## error-handling-20261025T195217-jay-flowers

Failure-envelope hardening must audit sibling tools and validate full tokens, not just finiteness. Two gaps surfaced across the uf-finale count-path fixes (rebase-upstream-before-push PR #812, then issue #821): (1) fixing uf_finale_base_state's catch-to-zero left the identical pattern alive in sibling uf_finale_push_state — both tools count git rev-list --count output and both feed gate-deciding values (behindBy / diverged), but only the first was hardened, so the silent zero survived one tool over until a separate issue was filed. When hardening a failure envelope, grep sibling tools for the same coercion/catch pattern and fix them in the same increment. (2) The recorded recipe "Number.isFinite check mapping parse failures to the same failure code" is insufficient alone: parseInt is prefix-tolerant (parseInt('2x', 10) returns 2, which is finite), so partially-numeric stdout passes a finiteness check — the trimmed token must match /^\d+$/ before parseInt runs. Verified on quick/fix-push-state-catch-to-zero (unbound-force, 2026-10-25): the parseRevCount helper implements full-token digit validation and routes both exec throws and unparseable output through retryable PUSH_SYNC_COUNT / BASE_SYNC_COUNT envelopes, with the '2x' case pinned by a regression test and the consuming command's soft-gate branch (plus scaffold mirror) wired in the same increment.

## error-handling-20261102T170220-jay-flowers

When consolidating duplicated error-handling catch blocks into a shared classification helper (like hostResolutionFailureResult in review-dispatch), the explicit sanitizeInvocationError() wrapper at the old call sites becomes redundant ONLY because failedResult() in .opencode/lib/agent-executor.ts applies sanitizeInvocationError() internally to every message (L184). This makes failedResult the single sanitization chokepoint for all dispatch error results. Before dropping an explicit sanitize call during such an extraction, verify the downstream constructor sanitizes internally, and pin the property with redaction assertions in tests (Bearer value, URL query string, home path must not survive) driven through the new shared helper on every branch that uses it. The split-host-resolution-failure-classes change (RD-FR-038) did both: the transient test throws an error carrying a fake Bearer token, query string, and home path, and asserts the sanitized markers appear in the surfaced message.

## test-quality-20261029T131608-jay-flowers

When testing a fallback-to-defaults branch, first make the configured source value differ from the fallback default, then break the source so the load fails, then assert BOTH the applied value and the operator-visible signal. Concretely (review-dispatch timeout derivation, derive-per-run-timeout PR #860): set the scratch matrix per_run_timeout_seconds to 1200, corrupt the matrix so loadPolicies throws, invoke dispatch_review_runs without per_run_timeout_ms, then assert the persisted run's timeout provenance base_ms is 600_000 (the fallback, not the fixture's 1200_000) AND the invocation's warnings carry the degradation message. Value-only assertions pass under a dropped-warning regression; signal-only assertions pass under a wrong-limits regression; together they pin the contract. Trap to watch: if the fixture value equals the fallback default (600 == 600), a degraded run is indistinguishable from a successful load via the value alone — the discriminating non-default setup is the load-bearing step. Also corrupt the file's content rather than deleting it: a missing config may parse as absent-and-default rather than throwing, which never exercises the catch branch.

