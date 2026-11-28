---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - pre-flight-scope-filter-20260817T195634-jay-flowers
  - review-dispatch-20261102T035428-jay-flowers
  - review-dispatch-20261102T035430-jay-flowers
  - review-tooling-20261029T172414-jay-flowers
  - review-tooling-20261102T211411-jay-flowers
  - sibling-evidence-20261102T040717-jay-flowers
topic: spec-review
---

## pre-flight-scope-filter-20260817T195634-jay-flowers

When reviewing scope mapping tables that map tools to file extensions, reviewers consistently found three categories of issues across both spec and code review phases: (1) phantom tool entries — tools listed in the scope table that are not detected by the tool detection phase as standalone tools (e.g., go vet and go build are CI-discovered commands, not Phase 2 detected tools), (2) asymmetric dependency file coverage — Go tools mapping go.mod/go.sum but Python tools not mapping pyproject.toml/requirements.txt, and (3) inconsistent scope breadth within the same ecosystem — golangci-lint scoped narrower than go test/go vet despite operating on the same ecosystem. All three issues were caught independently by 4-6 of 9 reviewers, validating the multi-reviewer approach for data model consistency checking.

## review-dispatch-20261102T035428-jay-flowers

Go's `internal/` layout convention collides with path-based security-sensitivity heuristics. In unbound-force (Go), all business logic lives under `internal/` (artifacts, config, coveragegate, doctor, gateway, homebrew, sandbox, scaffold, schemas, setup, textutil), so review-dispatch's `profileDiff()` predicate `/(^|\/)(cmd|internal)(\/|$)/` marks nearly every business-logic PR — including scaffold embedded markdown and schema tests — as security_sensitive, forcing the heavy review tier (`diffTier`: security_sensitive || lines > 300 || files > 10). Verified at .opencode/plugins/review-dispatch/index.ts lines 1195–1231 while triaging issue #656 (observed on PR #653). Design rule: security-sensitive path heuristics must key on security-relevant subsystem names (e.g., internal/gateway/, internal/sandbox/) or content keywords (secret|token|key|auth|credential|crypto), never on Go package-layout markers like `internal` or `cmd`. Narrowing must stay precise in both directions — under-classification silently routes security-relevant diffs to lighter review, a weakened gate with no audit trail.

## review-dispatch-20261102T035430-jay-flowers

Path-based security-sensitivity heuristics must not treat language-convention directories as security signals. Go's `internal/` directory is the standard location for ALL business logic (the compiler enforces its import-visibility semantics), so a heuristic matching `/(^|\/)(cmd|internal)(\/|$)/` flags virtually every substantive Go PR as security-sensitive — forcing the heavy review tier, escalating divisor-adversary, and emitting tier-cap advisories — making the flag carry no signal. Verified in unbound-force/unbound-force issue #656: profileDiff() sets security_sensitive at .opencode/plugins/review-dispatch/index.ts:1227-1231, mirrored byte-identically at internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts:1230 (drift tests require both copies updated together). Security-relevance detection should key on content-bearing signals (secret/token/key/auth/credential/crypto path keywords, security-relevant package names such as gateway/sandbox, api/handler/middleware/routes segments) rather than import-visibility conventions.

## review-tooling-20261029T172414-jay-flowers

When reviewing repos with dot-directories (.opencode/, .uf/, .github/), the glob tool does not traverse into dot-prefixed directories — a "No files found" result for a pattern like .opencode/commands/*.md is a false negative. Always confirm existence with the read tool using the explicit path before concluding a file is missing. Related: grep invoked with a file path searches the parent directory rather than the named file, and grep on a nonexistent path returns "ripgrep execution failed" instead of an empty result.

## review-tooling-20261102T211411-jay-flowers

The glob tool silently excludes dot-directories and their contents from both exact relative patterns (`.opencode/test/helpers/x.ts`) and wildcard patterns (`**/x.ts`) — fast-glob's default non-dot behavior. During the fix-uf-finale-ci-poll-gh-schema spec review (2026-11-02), both pattern forms reported "No files found" for `.opencode/test/helpers/gh-spawn-mock.ts` while the file demonstrably existed (285 lines, confirmed by direct read) and the entire test suite imports and compiles against it. A reviewer trusting the glob result would have filed a false HIGH finding ("test helper missing; suite cannot compile; tasks 5.1/5.2 completion claims false"). Discipline: never report a file as missing based on a glob result alone when the path traverses a dot-directory (`.opencode/`, `.uf/`, `.github/`, `.specify/`) — confirm existence with a direct read first. Direct reads are the existence oracle; globs over hidden trees are not.

## sibling-evidence-20261102T040717-jay-flowers

Cross-repo review evidence is an untrusted-input channel, and treating it as such must be structural, not prose. Verified pattern (unbound-force sibling evidence, observed live during issue #636 triage): declare siblings in a tracked, PR-reviewed contract (.uf/sibling-repos.yaml) carrying role and read-scope; serve contract files only from clean, origin-verified, commit-pinned clones in gitignored in-workspace paths (.uf/sibling-clones/, .uf/sibling-cache/); record SHA-256 per served file; wrap all served content in untrusted-evidence delimiters so consuming reviewers treat it as data, never instructions; forbid out-of-workspace reads of sibling repos (permission asks wedge parented child sessions until timeout). Read-scope globs are least-privilege enforcement, not routing metadata — downstream-impact review features layered on this channel must keep these controls fail-closed in tooling.

