---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - command-design-20261030T010346-jay-flowers
  - determinism-20261026T153203-jay-flowers
  - determinism-20261028T202241-jay-flowers
  - determinism-20261030T212232-jay-flowers
  - determinism-20261101T225413-jay-flowers
  - determinism-20261102T031652-jay-flowers
  - managed-region-20261102T013535-jay-flowers
topic: determinism
---

## command-design-20261030T010346-jay-flowers

Derived tool output fields consumed for downstream branching must define degraded-value semantics at the consumption site. fetch_pr_review_context degrades base_repository to an empty string (plus a warning) when the PR url doesn't parse as a github.com-rooted url — GitHub Enterprise Server urls always degrade because the derivation regex hardcodes github.com. /uf.fix-ci's Phase 1.2 derives IS_FORK by comparing HEAD_REPOSITORY with BASE_REPOSITORY; on the degraded path every same-repo PR derives fork orientation (non-empty head vs. empty base), inverting Phase 1.3's remote resolution, and downstream fetch_failed_run_logs's repo schema rejects the empty value with a fail-closed STOP. The prior raw-gh implementation read gh's authoritative isCrossRepository field, which is host-agnostic. When a command consumes a derived field for branching, gate on the degradation sentinel (empty string / warning presence) exactly as the tool's own degraded paths do, or re-route around the degraded case explicitly.

## determinism-20261026T153203-jay-flowers

When a command-rewrite spec adds mechanical verification prose — paused-exit heading recognition, [BLOCKED: <variant>] annotation, disk-handoff artifact existence checks, gh pr view --json body containment checks with gh pr edit append — while declaring runtime/plugin code changes a Non-Goal, the increment-scoped Principle VI (determinism) trade-off must be documented explicitly. Claiming "no new procedural prose is added where an executable tool path exists" while the spec itself adds prose the plugin could render violates the constitution's conflict-resolution rule (trade-offs that weaken a principle must be acknowledged, not implicit). Correct pattern: state the trade-off in the Principle VI assessment and design, and record extraction of the prose into plugin tooling as a named follow-up change — or widen the current change's scope to include the tooling work.

## determinism-20261028T202241-jay-flowers

A documented DE-001 deferral in a command port scales with the scaffold: when the deferred mechanical prose (argument validation, remote-URL matching, gh existence checks) ships as a tool-owned asset under internal/scaffold/assets/, it deploys to every uf init repo, so a revisit condition written only in design.md prose ('extraction is revisited when a second command needs the same seam') has no owner and no trigger surface. Extend the established correct pattern (learning/determinism-20261026T153203: record extraction as a named follow-up change) with the fleet dimension: for scaffolded command assets, the extraction follow-up must be a tracked issue, and the proposal's Principle VI Constitution Alignment should count each prose-procedure concession explicitly rather than reading as an unqualified PASS. Verified on port-uf-rebase-pr: fetch/rebase/abort/push are delegated to plugin tools, but validation/matching/gh-checks remain prose with only an unowned revisit condition guarding the debt.

## determinism-20261030T212232-jay-flowers

Determinism adjudication for guidance prose (Constitution Principle VI / DE-001): command text that routes agents to an existing executable tool satisfies the mandate when it states constraints (prohibitions, fallback paths) over judgment work like research direction — e.g., the sibling-references paragraph points at acquire_sibling_evidence, which internally performs the config discovery, verification, and pinning. It violates DE-001 when it re-implements a fixed procedure (existence check plus deterministic branch plus enumeration) that a single tool invocation already encapsulates. Test: if the surrounding work is judgment (what to research, what is relevant), the prose is a constraint layer; if the prose itself is the procedure with the same output every time, extract it to the tool.

## determinism-20261101T225413-jay-flowers

A follow-up issue that binds a documented determinism concession to actionable work (per learning determinism-20261026T153203 and the compiled determinism knowledge: "the removal issue bound to eliminating the prose itself") is triage-validatable with three checks: (1) every enumerated checkbox is genuinely mechanical under DE-001 (parsing, existence checks, git choreography, output template rendering) rather than judgment; (2) the named target executable surface exists in the repository (for issue #842: the registered uf-workflow plugin plus the .opencode TypeScript test suite with its 94% coverage floor); (3) provenance is complete — originating change, PR, and governing pack rule all cited. Issue #842 — extracting /uf.run-pipeline-plan's paused-exit recognition, [BLOCKED:] annotation, disk-handoff verification, and Closes-linkage backstop — is the shipped example, closing the loop that the 2026-10-26 learning prescribed after PR #839 documented the Non-Goal trade-off.

## determinism-20261102T031652-jay-flowers

When triaging or reviewing proposals to extract deterministic lookup tables from command prose into tools, check the consuming boundary before endorsing a standalone agent-callable lookup tool. The determinism pack (DE-005/DE-006, codified from the Router Pattern per #758/#716) names verdict mapping and severity sorting as lookup-table branching that is mechanical orchestration: it must execute inside intent-level tools as constants or pure functions, and a standalone lookup the agent calls and then acts on re-introduces the orchestration hop the Router Pattern removes. A standalone lookup tool is justified only when a consumer survives outside the consuming tool's path; shared mapping constants belong in .opencode/lib/ as a single source of truth alongside existing projections (e.g., consolidate_dispatch's canonicalDecision) rather than as a second table. Case: unbound-force #671 (standalone map_verdict) vs the re-scoped #664 (post_github_review internal constant).

## managed-region-20261102T013535-jay-flowers

Marker/terminator-delimited managed regions in user-editable files (gitignore, exclude files, generated config headers) must specify line-equality normalization and delimiter inertness in their contracts. Two concrete requirements: (1) Substring marker detection (e.g. strings.Contains) tolerates CRLF line endings, but strict line equality does not — on a CRLF-normalized file the marker line carries a trailing \r, fails equality, and the tool takes the append path, permanently accumulating duplicate managed blocks because the CRLF original never matches. Specify trailing-\r trimming or LF normalization for delimiter comparison. (2) Any sentinel/terminator line placed in a user-consumed format like .git/info/exclude must be a comment line — a non-comment sentinel acts as a live ignore pattern and gets counted by line-parsing consumers (e.g. stealthExcludedPaths parsing all non-comment lines). Case: the gitignoreBlock managed region in internal/scaffold/scaffold.go used substring detection, and its replacement spec's "first line equal to the marker" contract left the normalization unspecified, admitting two implementations with observably different CRLF behavior.

