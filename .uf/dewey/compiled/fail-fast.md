---
tier: draft
compiled_at: 2026-12-27T23:16:01Z
compiled_by: dewey-distill-auto
sources:
  - ci-1
  - error-handling-20261023T171909-jay-flowers
  - error-handling-20261025T195210-jay-flowers
  - error-handling-20261025T195217-jay-flowers
  - error-handling-20261102T170220-jay-flowers
  - test-quality-20261029T131608-jay-flowers
  - error-handling-20261102T170227-jay-flowers
  - error-handling-20261105T201330-jay-flowers
  - error-handling-20261105T201332-jay-flowers
  - error-handling-20261105T214911-jay-flowers
  - error-handling-20261106T200251-jay-flowers
  - error-handling-20261106T202500-jay-flowers
  - error-handling-20261107T171327-jay-flowers
  - error-handling-20261107T171330-jay-flowers
  - error-handling-20261107T184046-jay-flowers
  - error-handling-20261107T184100-jay-flowers
  - error-handling-20261107T190521-jay-flowers
  - error-handling-20261108T184630-jay-flowers
  - error-handling-20261110T151927-jay-flowers
  - error-handling-20261110T151935-jay-flowers
  - error-handling-20261110T165451-jay-flowers
  - error-handling-20261110T165454-jay-flowers
  - error-handling-20261110T165508-jay-flowers
  - error-handling-20261110T212400-jay-flowers
  - error-handling-20261114T234919-jay-flowers
  - instruction-quality-20261110T195000-jay-flowers
  - instruction-quality-20261110T224517-jay-flowers
  - instruction-quality-20261110T233203-jay-flowers
  - instruction-quality-20261115T060855-jay-flowers
  - preflight-baseline-20261116T035706-jay-flowers
  - quick-fix-push-state-catch-to-zero-20261025T195219-jay-flowers
  - quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005208-jay-flowers
  - quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005210-jay-flowers
  - resilience-20261105T193557-jay-flowers
  - review-dispatch-20261102T045328-jay-flowers
  - review-threads-20261207T043450-jay-flowers
  - test-quality-20261115T173236-jay-flowers
  - uf-workflow-20261107T191448-jay-flowers
  - determinism-20261116T154112-jay-flowers
  - review-thread-handoff-20261207T011530-jay-flowers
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

## Classify results at the producer boundary

Reject unusable output in the producing tool rather than returning success with a warning every consumer must remember to filter out. [error-handling-20261114T234919-jay-flowers] In issue #1052, an empty final response from a dispatched reviewer, such as when reasoning exhausts the output budget, becomes a retryable failure with code `child_empty_response`; dispatch then accounts for it in `run_counts.failed`, leaves `workflow_verdict` null, and excludes the response from `successfulPersonaVotes` without consumer changes. [error-handling-20261114T234919-jay-flowers] A defense-in-depth check at dispatch finalization covers callers that bypass the executor. [error-handling-20261114T234919-jay-flowers]

Distinguish an unusable primary result from a failed follow-up after the primary operation already landed. [uf-workflow-20261107T191448-jay-flowers] In PR #948, `git_push` reports success if only `git branch --set-upstream-to=<remote>/<branch>` fails after the push; it preserves truthful `old_sha`/`new_sha`/`updated` values and returns a structured `warning` with the exact remediation command rather than inviting a redundant, possibly forced push. [uf-workflow-20261107T191448-jay-flowers] Conversely, if a migration cannot remove a file, warn and keep the file rather than counting it as migrated. [uf-workflow-20261107T191448-jay-flowers]

## Subprocess diagnostics and exit contracts

An advisory check may deliberately fail open, but it must distinguish “not checked” from a verified benign skip and must not invent a cause. [error-handling-20261106T200251-jay-flowers] In `internal/doctor/checks.go`, `checkTrackedPluginLock` originally treated every `git ls-files` error as “not a git repository,” hiding failures such as permission errors or a corrupt index behind a passing result. [error-handling-20261106T200251-jay-flowers] If the cause is unknown, report “not checked: <tool> failed: <error>” instead of guessing. [error-handling-20261106T200251-jay-flowers]

If classification depends on a subprocess diagnostic, match the actual diagnostic prefix at the start of a line and include the captured output in the surfaced message; an exit status alone discards the cause, and a bare substring can match a path echoed in a different error. [error-handling-20261107T184046-jay-flowers, error-handling-20261110T212400-jay-flowers] Prefer locale-stable signals where they distinguish the cases; otherwise pin the child locale with `LC_ALL=C` so an English signature works outside CI and C-locale shells. [error-handling-20261107T190521-jay-flowers] The line-anchored Git diagnostic still has a residual case if an echoed path contains a newline followed by the signature; reject control characters in the input path before invoking the subprocess, or match the full parenthesized diagnostic, accepting the risk of wording changes across Git versions. [error-handling-20261110T212400-jay-flowers]

Shared error-code names are not a shared contract unless the same inputs produce the same code and retryability. [error-handling-20261110T151935-jay-flowers, error-handling-20261110T165451-jay-flowers] In PR #1007, feedback-replies `classifyGhError` mapped exit code 4 to `gh_auth_failed` and non-retryable, while review-dispatch `ghFailureError` mapped it to `rate_limited` and retryable. [error-handling-20261110T151935-jay-flowers, error-handling-20261110T165451-jay-flowers] Because `gh api` can use exit code 4 for both auth failures and rate limits, classify from specific stderr evidence first and use the exit code only as a fallback. [error-handling-20261110T165508-jay-flowers] Grep for the shared code names, compare exit codes, stderr signatures, and signals branch by branch, then use a shared classifier or pin both implementations to the same input-to-code mapping in tests. [error-handling-20261110T151935-jay-flowers, error-handling-20261110T165451-jay-flowers, error-handling-20261110T165508-jay-flowers]

For a lint CLI that documents exit 1 as findings, an uncaught Node crash also exits 1, and a static ESM import failure occurs before a catch in main can run. [error-handling-20261106T202500-jay-flowers] Reserve exit 2 for “could not run,” catch runtime exceptions at the `import.meta.main` boundary, declare the actual dependencies, and put a wrapper in front of Node to check the entry file, `node_modules`, and each dependency's package directory and report the install remedy. [error-handling-20261106T202500-jay-flowers] Route every entry point through that wrapper, including Makefile targets and agent personas; `uf_preflight_declared_checks` already records the raw exit code, so no new status enum is needed. [error-handling-20261106T202500-jay-flowers] Regression-test the real entry points without `node_modules`, since symlinking installed dependencies into scratch trees hides the fresh-checkout failure. [error-handling-20261106T202500-jay-flowers]

## Failure contracts for command workflows

Give each fallible command a point-of-failure contract: surface the specific error, stop and name the remedy, or take a documented fallback that satisfies downstream prerequisites. [error-handling-20261105T201330-jay-flowers, error-handling-20261105T201332-jay-flowers] A later verification step is a backstop, not error handling: in PR #955, `git status --porcelain --untracked-files=no` let untracked files through, `gh pr checkout` failed if one would be overwritten, and the later branch/SHA check misreported the checkout failure as divergence. [error-handling-20261105T201330-jay-flowers, error-handling-20261105T201332-jay-flowers] The sibling `uf.rebase-pr` fetch-and-checkout fallback neither resolves that collision nor configures the tracking read by `HEAD_REMOTE` and `HEAD_MERGE_REF`, so the minimal consistent path in `uf.address-feedback` is to stop at the checkout failure. [error-handling-20261105T201330-jay-flowers, error-handling-20261105T201332-jay-flowers] A failed fetch can also leave `FETCH_HEAD` pointing to a previous tip, including one fetched implicitly during checkout; stop on the specific fetch error before comparing counts, since a stale zero can wrongly authorize a push. [error-handling-20261105T214911-jay-flowers]

Make re-entry gates accept the state the recovery path itself preserves. [resilience-20261105T193557-jay-flowers] When `uf.address-feedback` keeps unpushed local commits after a push failure, exact equality with the frozen `head_sha` blocks the rerun before `get_progress` can resume; use containment (`git merge-base --is-ancestor <remote_sha> HEAD`) for that recovery path and reserve equality for cold starts. [resilience-20261105T193557-jay-flowers]

For a gate tool, document both success branches and the failure-envelope branch at the call site, even if the tool is internally fail-safe. [instruction-quality-20261115T060855-jay-flowers] The `relay_spec_review_gate` calls in `uf.unleash.md` and `uf.run-pipeline-plan.md` specified only how to branch on `gate_paused`; stating that the agent must emit the envelope error and stop prevents improvisation from bypassing the gate. [instruction-quality-20261115T060855-jay-flowers]

Do not rely on command prose alone to enforce a completion gate when the consuming tool deliberately records failure states as data. [determinism-20261116T154112-jay-flowers] In `/uf.address-feedback`, Section 4.6 says to end the run on `complete: false`, and Section 4.7 runs only after `complete: true` or on the skip-posting path. [determinism-20261116T154112-jay-flowers] `post_feedback_replies` computes `complete` and records the reply-comments checkpoint only when complete, but `write_feedback_triage_artifact` does not enforce the gate: its `joinFiledIssues` renders failed issue filings as nulls rather than rejecting them. [determinism-20261116T154112-jay-flowers] Move the completion gate into the consuming tool's fail-closed validation, for example by returning `invalid_input` when the replies projection is incomplete or a FILE item carries `reply: "issue_failed"`. [determinism-20261116T154112-jay-flowers] Otherwise the gate remains prose routing (DE-005 residue) that cannot be tested at the tool boundary and can drift after context compression. [determinism-20261116T154112-jay-flowers]

Use a JSON-safe composer such as `jq -n --arg key "$value"` or `gh api --field` for reviewer-authored or external text; a quoted heredoc delimiter prevents shell expansion but does not JSON-escape quotes, newlines, or backslashes. [error-handling-20261108T184630-jay-flowers] If a FILE reply links a newly filed issue, do not post the reply until the issue is known to exist. [error-handling-20261108T184630-jay-flowers]

When a shell block becomes a sequence of temporary-file allocation, host-tool write, and API post, give every new failure point its own outcome; API- or CLI-scoped rules do not cover the intervening write. [instruction-quality-20261110T195000-jay-flowers, instruction-quality-20261110T224517-jay-flowers, instruction-quality-20261110T233203-jay-flowers] In `uf.triage-issue` sections 4.3 and 4.4, a denied or failed write must mean no shell-write fallback and no post: report the failure, record the action as not executed in `actions_taken`, and remove the temporary file with `rm -f`. [instruction-quality-20261110T195000-jay-flowers, instruction-quality-20261110T224517-jay-flowers, instruction-quality-20261110T233203-jay-flowers] Cleanup must be reachable without entering the posting block, and artifact contracts must cover the new abort cause; alternatively, put the whole sequence in a tool that owns failure handling and cleanup. [instruction-quality-20261110T224517-jay-flowers, instruction-quality-20261110T233203-jay-flowers]

## Retries, provenance, and consent

For non-idempotent creates, a timeout or unparseable success response means the mutation may already have landed. [error-handling-20261110T151927-jay-flowers, error-handling-20261110T165454-jay-flowers] Retry automatically only when the failure establishes that no mutation occurred, such as a confirmed rate-limit rejection; otherwise reconcile against the remote artifact first or report the uncertain outcome with a check-before-rerunning hint. [error-handling-20261110T151927-jay-flowers, error-handling-20261110T165454-jay-flowers] In PR #1007, `createIssue` already avoided retrying when no issue URL could be parsed but retried timeouts, allowing duplicate issues before the rerun cache could help. [error-handling-20261110T151927-jay-flowers, error-handling-20261110T165454-jay-flowers]

Agent-orchestrated retries should default to no retry and use structured fields, not natural-language errors that can drift or contain adversarial text. [review-dispatch-20261102T045328-jay-flowers] In `/uf.review-pr` finalization, retry the identical call only when the response shows a rejected payload with enumerated defects, no persisted artifact, and a null calculated assessment; keep the assessment immutable, allow at most two retries after the initial attempt, and fail closed to INCONCLUSIVE if retries are exhausted or the failure is unclassifiable. [review-dispatch-20261102T045328-jay-flowers] Resolve branch and commit provenance from frozen, prevalidated input captured before dispatch, not from the local checkout or a mutable ref. [review-dispatch-20261102T045328-jay-flowers]

For review-thread resolution, account type and bot suffix are not reliable proxies for consent: a shared reviewing account such as `uf-divisor` can be typed User with MEMBER association. [review-threads-20261207T043450-jay-flowers] Derive consent inside the tool: when the authenticated operator is also `prior_review_author`, their re-review acceptance authorizes resolution of their own threads, while the human-thread guard remains fail-closed for threads authored by anyone else. [review-threads-20261207T043450-jay-flowers] Do not insert the operator's login into `automation_allowlist` to simulate ownership; keep the allowlist for automation and omit it from command call templates under DE-006. [review-threads-20261207T043450-jay-flowers]

The human-thread guard must recognize automation positively by Bot type, an allowlisted login, or a `[bot]` suffix, and treat all other authors as human and requiring consent, including those with an unknown or empty `authorType`. [review-thread-handoff-20261207T011530-jay-flowers] Checking only `authorType == "User"` inverts the guard: schema drift or a missing `__typename` can make a thread automatically resolvable. [review-thread-handoff-20261207T011530-jay-flowers] Keep the Go and TS implementations and the scaffold mirror in parity, with regression cases for an empty author type. [review-thread-handoff-20261207T011530-jay-flowers]

## Testing fallback and failure handling

To test a fallback-to-defaults branch, set the configured value to something other than the fallback, then corrupt the source so loading throws, and assert both the applied fallback and the operator-visible warning. [test-quality-20261029T131608-jay-flowers] Corrupt the file contents rather than deleting the file: a missing configuration may be treated as absent and defaulted without ever entering the catch branch. [test-quality-20261029T131608-jay-flowers]

In review-dispatch PR #860, set the scratch matrix's `per_run_timeout_seconds` to 1200, corrupt the matrix so `loadPolicies` throws, and invoke `dispatch_review_runs` without `per_run_timeout_ms`. [test-quality-20261029T131608-jay-flowers] Assert that the persisted run's timeout provenance `base_ms` is `600_000`, not `1200_000`, and that the invocation warnings include the degradation message. [test-quality-20261029T131608-jay-flowers] A value-only assertion misses a dropped warning, a warning-only assertion misses a wrong limit, and a fixture already equal to the default cannot distinguish a failed load from a successful one by value. [test-quality-20261029T131608-jay-flowers]

When extracting duplicated catches into a shared classifier, remove explicit sanitization at the old call sites only after verifying that the downstream result constructor sanitizes every message. [error-handling-20261102T170220-jay-flowers] In review-dispatch, `hostResolutionFailureResult` can rely on `failedResult()` as the single sanitization point for dispatch error results because `failedResult()` calls `sanitizeInvocationError()` internally in `.opencode/lib/agent-executor.ts` (L184). [error-handling-20261102T170220-jay-flowers] Exercise every branch that uses the shared helper and assert that the raw Bearer value, URL query string, and home path do not survive. [error-handling-20261102T170220-jay-flowers] The `RD-FR-038` transient test throws an error containing all three and checks for the redaction markers in the surfaced message. [error-handling-20261102T170220-jay-flowers]

Read the constructor rather than relying on the classifier's doc comment: raw `errorText()` is appropriate only if the final result goes through `failedResult()`, where the single sanitization pass occurs. [error-handling-20261102T170227-jay-flowers] The redaction regexes are idempotent, so a call-site wrapper is redundant; removing it preserved the transient result in `RD-FR-038`. [error-handling-20261102T170227-jay-flowers]

Pin all four documented envelope fields in error-path tests: `error`, `code`, `message`, and `retryable`. [test-quality-20261115T173236-jay-flowers] Match static messages exactly and dynamic messages by prefix or substring, and assert the code actually emitted: in PR #1077, `ghFailureError` supplied `api_error` ahead of the classifier fallback, so `pr_not_found` applied only to unparseable metadata. [test-quality-20261115T173236-jay-flowers]

For a byte-anchored preservation splice, return a status or error when an anchor miss or unparseable input could otherwise look like success, and test the anchor against the actual embedded asset with a byte-identical round trip. [error-handling-20261107T171327-jay-flowers] The shipped `preservePluginDevDependencies` decision is narrower: the embedded-manifest anchor miss intentionally passes through, with `TestPreservePluginDevDependencies_RestoresRepositoryManifest` catching asset drift in CI and a separate anchor-missing test pinning the degraded behavior. [error-handling-20261107T171330-jay-flowers] Document the exception and name the guard tests at the decision point under CS-006; an error would turn a cosmetic reformat into a full `uf init` failure, logging would add a side channel to a pure package, and a warning field would expand the public `Result`. [error-handling-20261107T171330-jay-flowers] Reserve runtime signaling for fallbacks that can arise from inputs the origin's tests cannot see, and watch for a vacuous pass if `uf init` rewrites the tracked manifest before the round-trip test runs; the tracked diff and `make plugin-test` remain signals in that case. [error-handling-20261107T171330-jay-flowers]

When changing one of two duplicated consumer-facing constants, add an executable parity guard in the same change or extract a shared constant; comments and hint-presence checks cannot detect one-sided edits. [error-handling-20261107T184100-jay-flowers] The `TestPluginTestNpmPin_TwinsCISecurityPin` source-regex test guards the Makefile and CI pins and provides a model for the otherwise unguarded scaffold and doctor remediation strings. [error-handling-20261107T184100-jay-flowers]

## Pre-flight causality and recovery

When a pre-flight hard check fails, inspect whether the branch changed any of the check's inputs, then run the exact failing check in a detached worktree at the merge base and remove the worktree afterward. [preflight-baseline-20261116T035706-jay-flowers, quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005208-jay-flowers] For issue #1051, a scoped diff over `*.go`, `go.mod`, `go.sum`, and `.golangci.yml` found no changed lint inputs, and the merge-base run reproduced the same `errcheck` finding at `internal/gateway/gateway_test.go:4383`. [quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005208-jay-flowers] Record a reproduced baseline failure in the checkpoint rather than entering the build/test fix loop, and run the remaining checks individually so the first failure does not hide in-scope verification. [preflight-baseline-20261116T035706-jay-flowers, quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005208-jay-flowers] At upstream commit `b6127cc451ac855bb8b3f198e3574a4ed04667ea` on 2026-11-15, the baseline also had `TestRunInit_FreshDir` failing because the file count was 89 against an expected window of 84–88. [preflight-baseline-20261116T035706-jay-flowers] If the documented local lock race causes `make plugin-test` to fail its no-lock-shipped assertion, remove the stray `.opencode/package-lock.json` and rerun; do not delete `node_modules`. [preflight-baseline-20261116T035706-jay-flowers]

If `uf_delegate_command` times out after partial work, inspect `git status` before restarting; on the push-state fix branch, re-delegating with timeout `1800000` and instructions to finish the existing uncommitted work recovered the partial changes. [quick-fix-push-state-catch-to-zero-20261025T195219-jay-flowers]

If a delegated `/uf.unleash` session hits `Subagent depth limit reached (1)` when starting gaze-reporter, run its full reporting mode directly: `gaze crap --format=json ./...`, `gaze quality --format=json ./...`, `gaze analyze --classify --format=json ./...`, and `gaze docscan ./...`. [quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005210-jay-flowers] Summarize CRAP, quadrant counts, quality, and the baseline comparison in the informational Gaze Report; a stale `.gaze/baseline.json` can make existing functions look new, while a branch with no Go changes has the same Gaze metrics as its merge base. [quickfetch-failed-run-logs-test-sets-tmpdir-t-20261115T005210-jay-flowers]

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

## Open Conflicts

- The `uf.address-feedback` command guidance prescribes retrying a failed issue-creation POST once, then stopping and reporting rather than posting the FILE reply if creation still fails. [error-handling-20261108T184630-jay-flowers]
- The non-idempotent create guidance rules out a blind retry when the first attempt timed out or its response was unparseable, because the issue may already exist; it calls for confirmed rejection or reconciliation before retrying. [error-handling-20261110T151927-jay-flowers, error-handling-20261110T165454-jay-flowers]
