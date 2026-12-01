---
tier: draft
compiled_at: 2026-10-25T16:31:12Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - review-council-1
  - review-context-skill-20260629T125308-yvonne-devlin
  - review-context-skill-20260629T125311-yvonne-devlin
  - review-pr-20260805T193241-jay-flowers
  - review-council-20260805T193254-jay-flowers
  - review-pr-20260805T201628-jay-flowers
  - review-insight-20260816T181512-jay-flowers
  - review-council-multi-model-fanout-20261002T164840-jay-flowers
  - review-council-multi-model-fanout-20261002T164850-jay-flowers
  - review-council-multi-model-fanout-20261002T164850-jay-flowers-2
  - review-insight-20261007T185906-jay-flowers
  - hero-removal-review-20261011T022008-jay-flowers
  - hero-removal-architecture-20261011T023753-jay-flowers
  - intent-drift-detection-20261012T160739-jay-flowers
  - intent-drift-detection-20261012T173202-jay-flowers
  - review-council-20261014T184912-jay-flowers
  - review-council-20261016T162812-jay-flowers
  - review-council-20261016T162819-jay-flowers
  - review-council-20261017T123525-jay-flowers
  - review-council-20261017T145233-jay-flowers
  - opsxrouter-pattern-codification-2026-10-19-swarm-20261019T212035-jay-flowers
  - intent-drift-20261020T001114-jay-flowers
  - review-workflow-20261022T225001-jay-flowers
  - adversary-provider-failure-20261029T061539-jay-flowers
  - code-review-20261102T133015-jay-flowers
  - convention-packs-20261102T031527-jay-flowers
  - documentation-20261027T190739-jay-flowers
  - documentation-gate-20261031T003530-jay-flowers
  - documentation-gate-20261031T183144-jay-flowers
  - extend-fetch-pr-review-context-20261030T010536-jay-flowers
  - issue-triage-20261102T013513-jay-flowers
  - issue-triage-20261102T013517-jay-flowers
  - opencode-v2-migration-20261102T010044-jay-flowers
  - opsx-replicator-version-floor-20261027T190849-jay-flowers
  - opsx-replicator-version-floor-20261027T190856-jay-flowers
  - review-council-20260811T174015-jay-flowers
  - review-council-20261016T191154-jay-flowers
  - review-council-20261030T212241-jay-flowers
  - review-council-20261102T043643-jay-flowers
  - review-dispatch-20261012T235630-jay-flowers
  - review-dispatch-20261015T234424-jay-flowers
  - review-dispatch-20261019T182401-jay-flowers
  - review-dispatch-20261020T165720-jay-flowers
  - review-dispatch-20261026T182053-jay-flowers
  - review-dispatch-20261028T202831-jay-flowers
  - review-dispatch-20261028T231749-jay-flowers
  - review-dispatch-20261029T133810-jay-flowers
  - review-dispatch-20261030T154511-jay-flowers
  - review-dispatch-20261030T154513-jay-flowers
  - review-dispatch-20261030T154517-jay-flowers
  - review-dispatch-20261030T154521-jay-flowers
  - review-dispatch-20261031T003114-jay-flowers
  - review-dispatch-20261031T003554-jay-flowers
  - review-dispatch-20261031T003607-jay-flowers
  - review-dispatch-20261031T183150-jay-flowers
  - review-dispatch-20261101T192329-jay-flowers
  - review-dispatch-20261101T215705-jay-flowers
  - review-dispatch-20261102T011339-jay-flowers
  - review-dispatch-20261102T013534-jay-flowers
  - review-dispatch-20261102T013536-jay-flowers
  - review-dispatch-20261102T013538-jay-flowers
  - review-dispatch-20261102T013541-jay-flowers
  - review-dispatch-20261102T014953-jay-flowers
  - review-dispatch-20261102T033546-jay-flowers
  - review-dispatch-20261102T035136-jay-flowers
  - review-dispatch-20261102T035137-jay-flowers
  - review-dispatch-20261102T035141-jay-flowers
  - review-dispatch-20261102T043646-jay-flowers
  - review-dispatch-20261102T045328-jay-flowers
  - review-dispatch-20261102T045847-jay-flowers
  - review-dispatch-20261104T150138-jay-flowers
  - review-dispatch-20261104T152442-jay-flowers
  - review-process-20261030T140016-jay-flowers
  - review-tooling-20261103T105812-jay-flowers
  - review-verdict-20261102T043550-jay-flowers
  - uf-workflow-20261031T183154-jay-flowers
  - workflow-governance-20261024T160648-jay-flowers
topic: review-council
---

# Review Council

## Current State (October 2026)

### Command and Modes

`/uf.review-council` (`.opencode/commands/uf.review-council.md`, 1332+ lines) runs Code Review,
Spec Review, triage, and feedback modes. PR reviews resolve immutable base/head SHAs; local
no-PR runs where branch head equals base fall back to the working tree (tracked edits via
`git diff <base_sha> -- .`, untracked files via `git ls-files --others --exclude-standard`).
Canonical command file and scaffold copy (`internal/scaffold/assets/opencode/commands/
uf.review-council.md`) are edited byte-identically (TestCommandContracts_CanonicalScaffoldParity);
normalizeCommandText substring checks pin phrases like `base_sha...head_sha` exactly.

### Composition and Dispatch

Six review personas — adversary, architect, curator, guard, sre, testing
(`.uf/reviewer-capabilities.yaml`) — plus three content-only personas (envoy, herald, scribe)
discovered but never dispatched for review; AGENTS.md says "5+ Divisor agents". Dispatch runs
via the review-dispatch plugin in parallel batches capped at `max_parallel_runs: 4`
(`.uf/review-matrix.yaml:72`), `per_run_timeout_seconds: 1200`. `/uf.unleash` Step 6 satisfies
the pre-PR council requirement by dispatching directly via the plugin, not by spawning the
command file. Auto-discovered plugins under `.opencode/plugins/` do not load into sessions
started before they existed; absent dispatch tools, the council falls back to embodied
multi-persona review (sound findings, no canonical dispatch artifacts or native
finalize_review_dispatch verdict) — restart the session after scaffolding new plugins.

### Verdicts and Gates

Verdicts: APPROVE, APPROVE WITH ADVISORIES, REQUEST CHANGES, INCONCLUSIVE, UNAVAILABLE;
severity ladder CRITICAL/HIGH/MEDIUM/LOW. Designed gate points exist throughout (the
August-era "no gate points except REQUEST CHANGES" claim is stale): Phase 1a pre-flight soft
gate stops on branch-caused failures; Step 7f is MANDATORY human confirmation before posting;
Spec Review carries per-finding consent gates (issue #777); the pre-flight skill runs
soft-gate mode. Override carryforward (opsx/spec-review-per-finding-gate, 2026-10-22):
findings matching a recorded override (same file, same root cause) carry forward as resolved
across re-run iterations and the overrides array accumulates — otherwise fresh reviewers
re-report waived findings each iteration and fix+override cycles exhaust the iteration cap
citing explicitly-waived findings; no-re-ask rules must cover re-run iterations too.

### Fix-Loop Convergence

Loops converge when each round fixes HIGH+MEDIUM findings in code, defers LOWs to verified-OPEN
tracked issues carrying concrete fix text, runs the full gate between rounds (make check: 818
vitest tests, Go -race suites, coverage), and re-derives the diff from the working tree rather
than reusing the prior round's manifest. Observed on unleash-deterministic-tools (2026-10-16):
round 1 structural gaps; round 2 byte-level defects invisible to prose review (CRLF in a
single-byte checkbox flip; staging closure missing three of eight lib modules); round 3
advisory-only LOWs → APPROVE WITH ADVISORIES. Deferral verification belongs in the
duplicate-check step: confirm the issue is OPEN and carries each deferred finding with fix
text, then treat as addressed-by-tracking, not re-raised (#741-#743).

Learnings committed after the last fix commit are the next round's defect-observation queue:
sort the diff's `.uf/dewey/learnings` by created_at relative to fix commits; for each learning
newer than the last fix, grep the named file for the prescribed state and file a finding when
absent; older learnings need only a spot check. A learnings-only head commit makes every diff
learning a fresh queue — disposition by owning domain via tag (uf-workflow-testing → Tester,
plugin-architecture → Architect, review-council/documentation-gate → Curator) rather than
out-of-scope findings (PR 745).

### Cross-Repo Remediation

Findings whose remediation lives outside the repository — filing a constitution-mandated
tracking issue in unbound-force/website, commenting on a docs issue — cannot be cleared by
the review agent or local edits, deadlocking local no-PR councils at REQUEST CHANGES even
when code passes clean. Convergent pattern (fix-tui-git-output-leak, 2026-10-14, iterations
1→2→3: 6 findings → 3 → APPROVE WITH ADVISORIES): the parent executes the GitHub actions
exactly as each finding's remediation text specifies, records resulting URLs/issue numbers
in-repo (proposal.md Documentation Impact + CHANGELOG entry), re-runs one confirmation
iteration, and verifies clearance read-only via `gh issue view` — low-risk and unblocking.

### Council Value Evidence (Domain-Specific Catches)

- Tester: sole dissent on the fix-review-pr-step7-gate spec — HIGH gaps the other four
  approved past: verification tasks without pass/fail criteria; no task for the
  zero-findings APPROVE scenario (the reported bug itself).
- Curator: most actionable verdict on scaffold-dcp-config — missing CHANGELOG entry and docs
  issue (#503) while five agents APPROVEd with LOWs; verifies claimed issue filings are OPEN.
- Guard: scaffold-copy desync (`.opencode/commands/` mirrors under `internal/scaffold/assets/`
  must be updated together; TestEmbeddedAssets_MatchSource caught a dismissed finding in CI);
  greps ALL constitution sections for stale hero references on removals.
- Regression tests: 3/5 reviewers independently flagged a bug-fix proposal lacking regression
  tasks (TC-006); a regression test must reproduce the original failure
  (`strings.NewReader("y\r")`, not `"y\n")`); coverage claims verified by searching files.
- Documentation completeness: reliably catches missing CHANGELOG entries, stale AGENTS.md
  structure comments, and missing content assertions in activation-test branches.
- Spec/impl traceability: aspirational spec language over a documented simpler trade-off is
  closed with a code comment citing the design decision; specs state minimal required imports.

### Adjacent Review-Workflow Patterns

Triage resolving dependency, parity, and verification questions before the spec produced a
clean 5/5 APPROVE with zero HIGH/CRITICAL (#295); scaffold-embedded skills are structurally
guaranteed present, so fallback logic is dual-path burden. Collateral gating in command
files — one condition gating both framing text and the AskUserQuestion prompt
(uf.review-pr.md Step 7, #441) — means each conditional block gates exactly its instructions.
Intent drift: MODIFIED and REMOVED requirements on one file both need tasks; PR-scoped
checkpoint keying needs `key` in every call; a reversed design decision requires updating
the proposal. Coverage gates deriving packages from git merge-base pass vacuously on
uncommitted work; classify by actual purity (internal/artifacts and internal/schemas do
filesystem I/O: 80% helper scope). Fresh swarm worktrees cannot read untracked spec dirs —
pass pinned design content verbatim in shared_context, cherry-pick worker branches, run
scan_conflict_markers.

## History

- May 2026: five-reviewer council; 3/5 independently caught a missing regression-test
  requirement — the domain-expertise rationale for multi-reviewer review.
- June 2026: triage-before-spec yields clean 5/5 APPROVE; skills as hard dependencies.
- August 2026: Adversary, Architect, Guard, SRE, Tester lineup; Tester-only dissent;
  scaffold-parity and collateral-gating lessons (#441); "no gates beyond REQUEST CHANGES"
  now stale.
- October 2 (opsx/review-council-multi-model-fanout): working-tree fallback for local
  reviews; plugin session-reload requirement; coverage-gate scope classification.
- October 14-17: fix-loop mechanics codified — parent-executed cross-repo remediation,
  deferral verification, gate-between-rounds convergence, learnings-as-queue (PR 745).
- October 22 (issue #777): Spec Review per-finding consent gates and override carryforward.
- Since: 5 reviewers → 6 review + 3 content-only personas; driver sessions → direct plugin
  dispatch (/uf.unleash Step 6); per-run timeout 600 → 1200 seconds; parallel cap 4.

## adversary-provider-failure-20261029T061539-jay-flowers

In both review dispatches for the opsx/uf-fix-ci change (unbound-force repo, October 2026 — specs-mode artifact b29d5558-2a13-45b6-808e-c7e8af2a01c7 and code-mode artifact 5c9a0080-11c6-4689-af13-5e7ef823b236), the divisor-adversary run on google-vertex-anthropic/claude-opus-4-6@default failed within milliseconds with child_prompt_failed ("Unexpected server error", retryable), while the architect, curator, guard, and testing runs on the parent session's provider succeeded and returned verdicts. Consolidation excludes findings and lesson proposals harvested from non-success runs, so the council verdict still formed from the three-to-four successful assessments — APPROVE WITH ADVISORIES in both modes. The pattern to remember: a single adversary provider failure does not block a review verdict; do not halt the pipeline or hand-roll a replacement review when the remaining reviewers succeed. If adversary coverage is essential for a security-sensitive change, redispatch_failed_runs from a fresh parent session targets exactly the failed runs and nothing else.

## code-review-20261102T133015-jay-flowers

When a PR's diff includes retrospective learning artifacts (.uf/dewey/learnings/*.md captured during the change's workflow), read them before deriving code-review findings: they function as a self-reported advisory registry. In the init-override-stubs-gitignore-sync council review (2026-11-02), the change's 18 learning files documented every candidate finding the reviewer re-derived from source — the ungated ensureOverrideStubs ordering after a failed .gitignore write (LOW, mitigations listed), the err-field convention split across subToolResult failure literals (LOW), the tautological exact-content stub test (LOW), the real-LookPath machine dependence in stealth tests (LOW), and the unlabelled doc-gate issue #916 — each with evidence, severity rationale, and a prescribed fix. Reading them first let the reviewer corroborate the known-advisory set and reserve findings for genuinely new issues (none found), satisfying the deduplicate-don't-re-report mandate without re-deriving each advisory. Technique: grep the diff's learning files for the changed function names and gate names, then treat each hit as a known-advisory candidate to corroborate rather than a novel finding.

## convention-packs-20261102T031527-jay-flowers

Unbound Force convention-pack loading has two consumer classes, and dispatch-side tooling covers only one — "build_review_prompts already loads packs" does not make command-level pack ladders redundant. Class 1, reviewer child prompts: build_review_prompts performs readdir auto-discovery of .opencode/uf/packs/*.md and injects every pack into each dispatched prompt (PR #692; openspec/changes/build-review-prompts FR-004); this already replaced uf.review-council.md's prompt-building, so the council file carries no general pack ladder — only review-voice loading for GitHub-posted prose. Class 2, command-executor composition context: uf.review-pr.md §3.9 still carries the full manual ladder (bash `test -d .opencode/uf/packs`, then read default.md, language-detect go.md/typescript.md, -custom.md, severity.md, and "pass loaded pack content to child agent prompts"), and uf.review-pr/uf.review-council/uf.triage-issue each instruct reading review-voice packs for prose the executor composes itself — a surface dispatch-side injection never reaches. Enumeration consumers also extend beyond issue #670's two named files: uf.cobalt-crush.md ("Load convention packs from .opencode/uf/packs/"), uf.agent-brief.md (dynamic pack-file listing), uf.address-feedback.md (".opencode/uf/packs/*.md"). Before implementing list_convention_packs or removing command-level ladders as redundant, survey ALL consumers repo-wide and classify each by consumer class; any ladder change must also update the byte-identical scaffold mirror under internal/scaffold/assets/opencode/commands/ (drift detection). Discovered triaging unbound-force/unbound-force#670.

## documentation-20261027T190739-jay-flowers

When review-council runs in uncommitted-local diff mode, the captured diff shows only uncommitted lines — documentation entries committed in an earlier HEAD commit (e.g., a full CHANGELOG Unreleased entry) appear truncated to just the uncommitted delta. A reviewer verifying documentation completeness from the diff alone would wrongly conclude the entry is missing. When the review context flags that content was committed in HEAD, read the working-tree file (Read tool) before reporting a documentation gap. Observed on replicator-version-floor round 2 (2026-10-27): the CHANGELOG diff showed only the +1 `(Docs: #844, unbound-force/website#337)` traceability line while the full entry lived in HEAD 4b3d0fe0; reading the working tree confirmed the complete entry with the spec-required upgrade path.

## documentation-gate-20261031T003530-jay-flowers

Divisor-curator running as a dispatched review child (review-council code mode) must not file issues: the invocation's Prohibitions section overrides the agent definition's `gh issue create` step, so the documentation-gate check degrades to read-only verification — confirm the change's referenced docs issues exist and are open via `gh issue view <N> --repo <owner>/<repo> --json number,title,state,labels` — and submit any missing-issue gap as a structured finding carrying the full `gh issue create` command text for the parent workflow to file. Verified during the forward-aggregate-correlation-id council review (2026-10-30): repo-local docs issue unbound-force/unbound-force#879 (OPEN, docs label) and website sync issue unbound-force/website#348 (OPEN) confirmed by ID, satisfying the AGENTS.md docs-issue gate and the org constitution's Cross-Repo Documentation rule without child-run filing.

## documentation-gate-20261031T183144-jay-flowers

User-facing scaffold changes in unbound-force/unbound-force (e.g., isToolOwned ownership flips that alter uf init re-run dispositions) require three documentation surfaces before the review council runs: (1) in-PR updates to docs/architecture.md, docs/configuration.md, and CHANGELOG.md; (2) a docs-labeled tracking issue in the current repo covering follow-up work such as release-notes wording for the disposition change (Updated -> Skipped) and the canonical-updates trade-off; and (3) a cross-repo issue in unbound-force/website per the constitution's Cross-Repo Documentation rule, which can also carry the tutorial disposition when the change makes a workflow newly durable. Precedent: the reviewer-capabilities-init-survival change filed unbound-force/unbound-force#886 and unbound-force/website#350 (docs + tutorial labels) before review, with website#350 tracking the three-file custom-reviewer registration tutorial (.opencode/agents/divisor-<name>.md, .uf/review-matrix.yaml, .uf/reviewer-capabilities.yaml).

## extend-fetch-pr-review-context-20261030T010536-jay-flowers

Code-review council outcome for the extend-fetch-pr-review-context change (branch opsx/extend-fetch-pr-review-context, reviewed 2026-10-29/30 at head 661a7ef3 against upstream/main 8ca8f892, 28 files +4744/-469): APPROVE WITH ADVISORIES on the first iteration — 4 successful reviewer assessments (architect, curator, guard, testing; the adversary run failed with a retryable provider error and was correctly non-voting), 13 advisories (4 MEDIUM, 9 LOW), zero blocking findings. The MEDIUM advisories cluster into two themes future workers should carry forward: (1) derived-field degradation semantics — /uf.fix-ci's IS_FORK = HEAD_REPOSITORY != BASE_REPOSITORY misclassifies same-repo PRs as forks when base_repository degrades to the empty string on non-github.com PR urls (GHES), flipping fork-aware remote resolution, and the FR-013 spec delta never received the zero-checks carve-out (empty stdout + "no checks reported" stderr marker at exit 1 → passing) that the implementation, tests, command prose, tool description, and CHANGELOG all carry, so the spec record would reintroduce the regression if re-implemented from; (2) DRY debt — the gh availability/auth prologue now exists in three near-identical copies across fetchPrReviewContext/fetchPrChecks/fetchFailedRunLogs (six sites counting the scaffold mirror), and the findGhArgv test helper in three suites instead of the shared gh-spawn-mock harness. These were accepted as non-blocking at PR time; the FR-013 back-port and the IS_FORK degraded-input guard are the two most follow-up-worthy. The mid-pipeline resume itself validated the durable-state pattern: checkpoint + review-council progress files let the code review resume at the Divisor dispatch without re-running the pre-flight, gaze, or context phases (delegation 16 of the change).

## issue-triage-20261102T013513-jay-flowers

Unbound Force meta repo triage pattern: additions to auto-discovered convention packs (.opencode/uf/packs/*.md) are user-facing governance changes, not spec artifacts. Review dispatch loads every pack in that directory into each Divisor review prompt, so new rules (e.g., determinism.md DE-005/DE-006, Intent-Level Orchestration) alter repo-wide review-council behavior; the AGENTS.md documentation-issue gate (current-repo issue before PR merge) therefore applies, and the internal-refactoring / test-only / CI-only / spec-artifact exemptions do not. Precedent: #720 (determinism-codification) and #762 (router-pattern-codification), same artifact class. Two execution corollaries: (1) docs issues scoped to a pack version drift quickly — determinism.md moved 1.1.0 → 1.4.0 (adding DE-007/DE-008) within two weeks of #762 being filed — so documentation passes should enumerate the live rule inventory or scope their listings explicitly rather than target a frozen version; (2) verify the docs surface before assuming work remains — repo greps may show no user-facing docs enumerate the rule inventory at all, leaving the CHANGELOG entry as the substantive record.

## issue-triage-20261102T013517-jay-flowers

In unbound-force repos, adding rules to a convention pack under .opencode/uf/packs/ is a user-facing change: review dispatch auto-discovers every pack and includes it in all Divisor review prompts, so a new rule (e.g., determinism.md DE-005/DE-006, Intent-Level Orchestration) alters repo-wide review-council behavior. The AGENTS.md documentation-issue gate therefore applies, with established precedent of one docs-tracking issue per governance change filed against the current repo (determinism-codification filed #720; router-pattern-codification filed #762, referencing originating issue #758). determinism.md self-identifies as a repo-local governance pack (not a scaffold asset deployed to hero repos), so the current-repo documentation gate — not the org constitution's cross-repo website gate — is the applicable one. When triaging such issues, verify the cited rules exist in the current pack and spec delta, confirm no duplicate docs issues exist, and treat the either/or acceptance criterion (docs mention the new rules or explicitly scope to the prior rule set) as objectively verifiable.

## opencode-v2-migration-20261102T010044-jay-flowers

Triaging unbound-force#798 (OpenCode v2 Phase 0 spike) against the repo verified the issue's named Bun risk but revealed it is under-scoped: beyond createBunYamlParser (.opencode/lib/reviewer-manifest.ts:166, consumed by review-dispatch, uf-workflow, and invoke-agent), production code in .opencode/plugins/review-dispatch/index.ts invokes Bun.spawn directly for every gh-CLI subprocess call (runGhCommand and its siblings, ~line 7614 onward — 45 Bun.* matches suite-wide). If the OpenCode v2 plugin runtime is node rather than bun, both Bun.YAML and Bun.spawn break, so a v2 runtime audit keyed only to "replace YAML parsing" would miss the subprocess surface. The "confirm the v2 plugin runtime (bun vs node)" check should enumerate all Bun.* call sites, not just the parser. Mitigations already in the tree to extend: the Node-side vitest suite ships Bun shims (.opencode/test/helpers/bun-runtime.ts, gh-spawn-mock.ts, yaml-subset.ts) and createBunYamlParser fails closed with an explicit "Bun.YAML.parse is unavailable; reviewer manifest parsing requires Bun 1.3.x or newer" error — a Node-compat seam pattern that already exists.

## opsx-replicator-version-floor-20261027T190849-jay-flowers

Code-review fix-loop pattern from opsx/replicator-version-floor (2026-10-27): when the review council returns REQUEST CHANGES, a single delegated judgment run applying ALL findings at once (not one delegation per finding) converged in one iteration — round 1 had 8 findings (1 HIGH, 3 MEDIUM, 4 LOW), the delegated cobalt-crush-dev run applied every fix in one pass (website tracking issue filed via gh, docs surface updated, spec-visibility fix via a Detail field on all outcome classes, mechanical test-table extensions, helper extraction, traceability annotations), and round 2 returned APPROVE WITH ADVISORIES with only one new LOW finding. Key insight: the HIGH finding was process, not code — the constitution's cross-repo website tracking-issue gate — so its fix was filing unbound-force/website#337 plus recording issue numbers in CHANGELOG/tasks.md, not touching checks.go. Also: the round-1 MEDIUM intent-drift finding (spec promises machine-visible floor on every outcome, implementation serialized it only in the below-floor message) closed by adding Detail: "version floor: v0.7.0" to all three outcome classes and extending the JSON round-trip test — when a spec's visibility requirement outruns the design's message table, extend the serialized carrier fields rather than weakening the spec.

## opsx-replicator-version-floor-20261027T190856-jay-flowers

Operational gotcha from the opsx/replicator-version-floor pipeline (2026-10-27): the divisor-adversary reviewer (model google-vertex-anthropic/claude-opus-4-6@default) failed with a retryable child_prompt_failed ("Unexpected server error", distinct err refs each time) in ALL THREE dispatch rounds — specs mode, code round 1, and code round 2 — while every standard-tier reviewer (enmaas/rits/zai-org/glm-5-3) succeeded. Consolidation remained valid each time because the council protocol requires at least one successful structured assessment, and 3-4 successes were present. When a single provider/model consistently fails across rounds in a dispatch session, treat it as a provider availability issue (report in reviewer-failed lists) rather than a blocker — the dispatch tool does not offer per-run retry within a round, and re-dispatching solely to recover one failed reviewer re-runs the whole panel at cost.

## review-council-20260811T174015-jay-flowers

When running the /uf.review-council pipeline, do NOT halt between steps to wait for user confirmation. The pipeline has no explicit gate points requiring user input. Continue through all steps (spec review, implementation, code review, retrospective, demo) without stopping unless there is a genuine blocking condition like a REQUEST CHANGES verdict requiring user decision. Halting at invented gates wastes user time and breaks flow.

## review-council-20261016T191154-jay-flowers

A retrospective learning that documents an unpinned test gap does not discharge the regression-protection requirement. Observed on the opsx/unleash-deterministic-tools review (PR #745): the change stored four learnings each prescribing a test fix for a gap in that same change — none of the tests landed, and none of the learnings cited a tracking issue. Rule: when a learning says 'add a test that…', the test must land in the same change, or the deferral must be recorded in a verified-open tracking issue cited from the learning. Reviewer check: for every learning prescribing a test, grep the diff for that test; if it is absent and no issue is cited, raise a finding.

## review-council-20261030T212241-jay-flowers

Curation-gate findings stay resolved across review iterations when the human gate decision is recorded with provenance. In the sibling-evidence-agent-guidance review (quick tier), the Curator's iteration-2 HIGH finding — missing in-repo docs, unbound-force/website, and tutorial issues per the documentation gates — was closed by a human deferral recorded directly in the CHANGELOG entry, naming who decided (jflowers), where (the review-council curation gate question tool), when (2026-10-30), and exactly which issues were deferred. On the next iteration the Curator verified the record (CHANGELOG entry present and accurate; issue tracker confirms no such issues were filed) instead of re-filing the finding, letting the review loop converge. Pattern: quality-gate exemptions are human-owned decisions — a reviewer re-asserting a gate against an explicit recorded human decision overrides the authority the gatekeeping framework reserves for the human. The convergent reviewer move is to verify the record's provenance (who/when/where/what) and approve, optionally capturing scope notes for the deferred work as non-blocking advisories.

## review-council-20261102T043643-jay-flowers

In the unbound-force pipeline, originating-issue state terminates at PR creation, not at review time. /uf.unleash tier routing records issue_number in branch-scoped checkpoint state and OpenSpec changes may carry originating_issue in .openspec.yaml, but /uf.finale consumes both solely to emit `Closes #N` in the PR body. The review-context skill's Protocol 2 (Issue Linking) is explicitly conditional — its consumer table marks /uf.review-council as "Protocol 2 conditional (explicit PR number only)" and the protocol self-skips for local reviews without a PR body, which is exactly the pre-PR /uf.review-council path inside /uf.unleash Step 6 — and even when it fires, gh fetch failures continue without blocking (advisory, not a gate). divisor-guard's intent-fidelity checks are grounded in spec artifacts ("the original spec's stated goals and acceptance criteria"), not in the originating GitHub issue. Net effect: the pre-PR review council has no machine-readable path from a branch back to the originating issue's acceptance criteria, so quality verdicts ship without intent validation. Issue #563 proposes closing this gap with an intent-satisfaction check plus required issue-ID threading.

## review-dispatch-20261012T235630-jay-flowers

The code review council's consolidate_dispatch tool has a correlation_id tracking limitation when multiple dispatches occur in the same session (e.g., spec review followed by code review). The tool reuses the session's correlation_id and accumulates runs from all dispatches, causing "run has no included plan entry" errors when runs from an earlier dispatch do not match the current plan entries. This manifests as INCONCLUSIVE verdicts even though all individual runs succeeded. The workaround is to search child sessions directly for individual agent verdicts using search_sessions with the session IDs from list_sessions, then manually determine the aggregate verdict. This should be fixed in the dispatch infrastructure to scope runs to their specific dispatch invocation.

## review-dispatch-20261015T234424-jay-flowers

The review-dispatch plugin (uf.unleash code review, branch opsx/persist-unleash-summary, 2026-10-15) persists session metadata only on the FIRST dispatch_review_runs call per opencode session (sessionCorrelationMap is keyed by context.sessionID, one correlation per session; line 2722 `if (isFirstCall && input.session_metadata !== undefined)`). When a single session runs two dispatches (e.g., /uf.unleash spec review then code review), the second dispatch's session_metadata is silently ignored, and consolidate_dispatch fails with "artifact commit must equal the immutable reviewed head SHA" because the on-disk session-metadata.json still carries the first dispatch's head SHA. Repair: overwrite session-metadata.json in the dispatch session dir (/tmp/.../dispatch-<correlation-id>/) with the current dispatch's session_metadata, then re-run consolidate_dispatch with the same provenance — finalization succeeds on the retry. Longer-term fix candidates: key metadata per (sessionID, correlation) or update metadata on every dispatch call.

## review-dispatch-20261019T182401-jay-flowers

review-dispatch session collision (tracked as unbound-force/unbound-force#760): running a second review dispatch in the same opencode session reuses the first dispatch's correlation ID, and session-metadata.json is persisted first-call-only (index.ts ~2725), so consolidate_dispatch with provenance reads the STALE first-dispatch metadata (old head_sha/plan/mode) from disk and fails closed with "artifact commit must equal the immutable reviewed head SHA" plus "run X has no included plan entry", even though the run store holds the correct second-dispatch runs. Hit during /uf.unleash on opsx/fix-triage-issue-dispatch-docs when the code-review dispatch followed the spec-review dispatch. Recovery: back up the prior finalization artifact, rewrite session-metadata.json in the $TMPDIR dispatch session dir with the byte-identical metadata the second dispatch passed (and the plugin dropped), re-call consolidate_dispatch with the same provenance — validation then passes and the finalizer assigns a fresh correlation to the new artifact. Until #760 is fixed, any two-dispatch opencode session needs this recovery.

## review-dispatch-20261020T165720-jay-flowers

In a single opencode session that dispatches MORE THAN ONE Divisor review (e.g., /uf.unleash spec review followed by code review), the review-dispatch plugin persists session metadata from the FIRST dispatch call only — /var/folders/.../T/opencode/dispatch-<session>/session-metadata.json keeps the first mode's values (mode, input context, change profile, plan, coverage), and consolidate_dispatch validates the CURRENT dispatch's runs against that stale metadata. Symptom (2026-10-20, seam-verification code review after spec review): INCONCLUSIVE with "artifact commit must equal the immutable reviewed head SHA" (metadata still carried the spec-review head SHA) and "run <uuid> has no included plan entry" (the stale plan skipped a reviewer the second dispatch included). Fix: after the second dispatch_review_runs and BEFORE consolidate_dispatch, rewrite session-metadata.json to the current dispatch's exact values (mode, base/head SHAs, line/file counts, plan entries, coverage), then re-run consolidate_dispatch with the same provenance. A failed consolidate persists nothing, so the retry is safe.

## review-dispatch-20261026T182053-jay-flowers

google-vertex-anthropic/claude-opus-4-6 child review sessions can fail persistently with child_prompt_failed "Unexpected server error" (usage null, failing in under a second, marked retryable) while enmaas standard-tier reviewers on the same dispatch all succeed — a provider-side outage, not a prompt or plan defect. Observed on 2026-10-26 in unbound-force/unbound-force: five identical adversary failures across two dispatches (spec review and code review) spanning ~3 hours. Recovery recipe: attempt redispatch_failed_runs once to confirm persistence, then consolidate_dispatch with the successful runs (3/4) — the council verdict remains valid with successful reviewer assessments; do not keep burning redispatch rounds on identical instant failures, and record the outage in the checkpoint note so the final report can disclose the reduced panel.

## review-dispatch-20261028T202831-jay-flowers

A review-council dispatch remains valid when a reviewer persona is excluded after repeated transient provider failures. Verified on port-uf-rebase-pr code review (2026-10-28): divisor-adversary failed repeatedly with transient provider errors and was excluded per RD-FR-025, while divisor-architect, divisor-curator, divisor-guard, and divisor-testing all succeeded; consolidate_dispatch still produced a legitimate APPROVE WITH ADVISORIES verdict with 6 non-blocking advisories recorded in the dispatch artifact. The lesson: a failed reviewer run does not by itself force an INCONCLUSIVE or UNAVAILABLE outcome — the RD-FR-025 exclusion path applies when the remaining personas provide successful assessments, and verdict validity comes from those successful runs, not from full persona attendance. Before re-dispatching a council that reports a persona failure, check the artifact's runs[] statuses; a single excluded persona with four successes is a completed review, not a failed one.

## review-dispatch-20261028T231749-jay-flowers

When extracting a shared load-or-degrade helper, wire its degradation flag into EVERY caller's operator-visible output, not just the first caller that consumes it. Observed in unbound-force's review-dispatch plugin (derive-per-run-timeout change, 2026-10): resolveTimeoutLimits returns { limits, degraded }; dispatch_review_runs destructures both and surfaces the fallback as a warning ("silent window shrinkage (1200s→600s) cannot go unnoticed"), but redispatch_failed_runs destructured only { limits }, so a review-matrix load failure on the recovery path silently shrank re-run base windows to the schema default — the exact under-provisioning failure mode the change was built to prevent, on the exact path used to rescue panels killed by it. Review checklist: for any helper returning a status/flag alongside its payload, grep every destructuring site and confirm each caller either reports the flag or documents why it cannot degrade. The same pattern bit the sibling restoration code: restorePriorRunFile's contract says "a failed restore is returned for the caller to report," and the new pre-resolution restoration caller simply dropped the failure branch that all three in-loop callers carry.

## review-dispatch-20261029T133810-jay-flowers

When a change introduces a shared pure function to keep two tool paths from drifting, audit the input assembly at each call site, not just the function: sharing the formula while duplicating its wiring leaves the drift class half-closed. On PR #860 (feedback item 9), derivePerRunTimeoutMs was single-sourced in .opencode/lib/run-timeout.ts but its input assembly was duplicated verbatim at .opencode/plugins/review-dispatch/index.ts:4895-4906 (dispatch) and :6405-6416 (redispatch) — three of seven inputs structurally identical, only four varying legitimately. The drift risk is live: redispatch derivation tests pin only default-matrix derivations (no per-tier overrides), and the adjacent resolveTimeoutLimits consumption already diverged between the same two paths (dispatch surfaces the degraded warning; redispatch drops it). Rule of thumb: two verbatim-identical call-site assemblies are one adapter instantiated twice — extract the invariant wiring into a helper parameterized by the varying inputs (mirroring the resolvePlanEntryRuntime / resolveTimeoutLimits precedents in the same file), and pin each path with one test using non-default configuration (e.g., a per_run_timeout_tiers override).

## review-dispatch-20261030T154511-jay-flowers

Durable-handle plumbing needs consumer-side completion, and the consumer may be command markdown, not code. In unbound-force's review-dispatch plugin, #751 added explicit correlation_id resolution to consolidate_dispatch (precedence over the in-memory sessionCorrelationMap) and #794 made dispatch_review_runs mint and report a per-invocation correlation_id in its prose summary — yet /uf.review-pr (issue #872) still called consolidate_dispatch without the ID, so cross-session consolidation failed closed as not_found ("no dispatch session for this session") because resolution fell back to a module-level Map that is empty in a different plugin process or tool session. Audit pattern: when a tool chain gains a durable handle to remove runtime coupling, grep the orchestration layer — including the command/prompt files that drive the agent, not just programmatic glue — for the handle name to find unthreaded consumers; a shipped mechanism with zero consumers is indistinguishable from a regression.

## review-dispatch-20261030T154513-jay-flowers

A durable-ID escape hatch on a consumer tool is incomplete until every orchestration caller threads the producer's returned ID — infrastructure capability and caller integration are separate increments that must both be audited. In the unbound-force review-dispatch plugin, consolidate_dispatch has accepted an optional explicit correlation_id since the #751 recovery design (D3, same-session map kept as convenience fallback), and dispatch_review_runs has returned its minted correlation_id on every post-validation path since the #794 latest-dispatch change, yet /uf.review-pr still invoked consolidate_dispatch without forwarding it, so dispatch/consolidation split across plugin processes or tool sessions failed with "no dispatch session found for this session" (issue #872). Pattern: when a tool gains a durable-ID parameter, audit all producer→caller→consumer chains in the same increment; treat the in-memory session map as a same-session convenience fallback only, never the mechanism of record for cross-session retrieval.

## review-dispatch-20261030T154517-jay-flowers

Tool-layer durable identifiers deliver workflow reliability only when orchestration commands thread them. Verified during issue #872 triage (2026-10-30, unbound-force main): consolidate_dispatch and dispatch_status have accepted an optional explicit correlation_id since fix-review-dispatch-recovery (#751, RD-FR-027/design D3) and dispatch_review_runs has reported its minted correlation_id in its output summary since fix-review-dispatch-correlation-release (#794, task 2.2, index.ts ~5081) — yet no orchestration command instructs the agent to capture and forward it. uf.review-pr.md, uf.review-council.md, uf.triage-issue.md, uf.address-feedback.md, and uf.unleash.md all instruct "call consolidate_dispatch exactly once" relying on the in-process sessionCorrelationMap, so cross-process or restarted-session consolidation still fails not_found ("no dispatch session for this session", index.ts 3868/5241/5598). Rule: when a tool gains a durable identifier for cross-session addressability, every command orchestrating that tool must be updated in the same arc to capture the identifier from the tool's structured output and pass it on subsequent calls — otherwise the capability exists only for manual recovery operators.

## review-dispatch-20261030T154521-jay-flowers

When a slash command chains an aggregate dispatch tool to a consolidation/retrieval tool (dispatch_review_runs → consolidate_dispatch), the command prose must instruct capturing the durable correlation_id from the dispatch result and passing it to the retrieval call. The plugin's in-memory sessionCorrelationMap only bridges calls executing in the same opencode plugin process; across processes or tool sessions the no-provenance consolidate_dispatch retrieval fails with "no dispatch session found for this session", and uf.review-pr.md Section 5a treats that as a permanent fail-closed failure — converting a by-design recoverable state (the explicit correlation_id read path landed with the #751 recovery work) into a hard stop. As of issue #872 triage (2026-10-30), the same no-forwarding consolidation pattern exists in uf.review-council.md, uf.triage-issue.md, uf.address-feedback.md, and uf.unleash.md; a fix should cover all five commands or explicitly scope the remainder as follow-up.

## review-dispatch-20261031T003114-jay-flowers

Code-review outcome for review-dispatch-diff-manifest (dispatch 5ecb607d, code mode, uncommitted-local against upstream/main at head 4298b24f): APPROVE WITH ADVISORIES with 4 of 5 Divisor runs succeeding — divisor-curator APPROVE, divisor-architect, divisor-guard, and divisor-testing APPROVE WITH ADVISORIES — while divisor-adversary failed transiently with child_prompt_failed and was excluded as non-voting. Eight non-blocking findings were recorded as advisories (4 MEDIUM, 4 LOW), the recurring themes being test-suite placement and coverage: read-diff-chunk.test.ts duplicating the shared withBun test harness instead of reusing the extracted helpers, zero coverage on the manifest_write_failed error path, and the chunkSection mid-hunk split branch in review-diff-manifest.ts around lines 589-591. Takeaway: a single transient child-run failure does not invalidate an approving quorum, and MEDIUM/LOW findings on an otherwise-approving review ride along as advisories for the final report rather than blocking pipeline progression — future large plugin changes should proactively reuse the shared test harness and cover new error paths to pre-empt exactly these advisory themes.

## review-dispatch-20261031T003554-jay-flowers

Golden-test line-number site labels drift stale independently of any single change's diff, so a label-refresh task must re-derive every label in the touched files from actual file content rather than applying the diff's line shift — and a reviewer must judge the result accordingly. Verified while reviewing forward-aggregate-correlation-id (2026-10-30): golden-output-shape.test.ts labels moved by far more than the diff's shift (resolve_base_ref uf.review-council.md 126→132 although that file's first edit lands at line 280; normalize_model_name uf.address-feedback.md 801→910 although the diff adds only 19 lines after 384; get_progress uf.unleash.md 55→87 although the first edit lands at 680), because the old labels were stale from earlier edits and the refresh re-located them. Review technique for refreshed labels: (1) hunk-adjacent labels must sit against their hunk boundaries (plan_review_dispatch uf.unleash.md:665 just above the hunk starting at 680; consolidate_dispatch uf.review-council.md:424 inside the hunk starting at 422); (2) labels in unedited regions of edited files may legitimately move when they were stale — movement without a corresponding hunk is re-derivation, not corruption; (3) two comment blocks previously citing divergent lines for the same documented site converging on one value (review-council's dispatch_review_runs documentation: 276 and 256 both became 260) is the signature of re-derivation.

## review-dispatch-20261031T003607-jay-flowers

Persistent adversary infra failure pattern in review dispatches (unbound-force, 2026-10-30/31, branch opsx/forward-aggregate-correlation-id): divisor-adversary dispatched at heavy tier with model google-vertex-anthropic/enmaas/rits/zai-org/glm-5-3 fails INSTANTLY (started→finished within ~50ms, usage null) with child_prompt_failed "Unexpected server error" (refs err_b77ca3c9/err_3b4e63d2/err_2a2ebb48/err_9153d45e across 5 attempts), marked retryable:true but never recovering — the child-session creation route for that model slug is broken, not transient. Both code-review dispatches consolidated cleanly at 4/5 success (architect/curator/guard/testing all APPROVE) with the adversary excluded per RD-FR-025. Recovery rule: after ~3 identical instant failures, stop redispatching, record the infra failure in the council-verdict checkpoint, and let consolidation exclude it — quorum is reachable without burning more attempts; the standard-tier enmaas model slug works fine.

## review-dispatch-20261031T183150-jay-flowers

During the opsx/reviewer-capabilities-init-survival code review (2026-10-31, /uf.unleash Step 6), the consolidated dispatch returned verdict APPROVE WITH ADVISORIES while the canonical review-verdict v2 block carried council_decision ESCALATED. This is not a conflict and not a blocker: the review-dispatch plugin's canonicalDecision function deterministically projects every APPROVE WITH ADVISORIES dispatch verdict to canonical ESCALATED (APPROVE maps to APPROVED, REQUEST CHANGES to CHANGES_REQUESTED). The canonical ESCALATED defers the advisories to the existing human gate — the PR review created by /uf.finale — so a pipeline driver reading the canonical artifact must key progression on the dispatch verdict (operation_verdict, payload.verdict, workflow_result), never misreading ESCALATED as a mid-pipeline stop. Related handling in the same dispatch: a failed baseline reviewer (divisor-adversary, retryable child_prompt_failed server error) on a security_sensitive change profile is non-voting informational provenance; with four successful persona assessments the approving verdict stands, and redispatch_failed_runs with the dispatch correlation_id (08308500-de77-49bd-8846-d98137c184c0) remains available as the DR-FR-002 recovery if the human gate wants the security pass completed.

## review-dispatch-20261101T192329-jay-flowers

Council fix-loop advisories (follow-ups attached to an APPROVE WITH ADVISORIES verdict) have no enforcement mechanism — they live only in the PR body's prior-verdict summary and dispatch review context, and are silently dropped unless converted to tracking issues at advisory time. Observed on PR #898 (quick/accept-variantless-parent-model, 2026-11-01): of the advisory follow-ups listed in the PR body, the docs-issue verification was actioned (unbound-force/unbound-force#891 + unbound-force/website#360, both verified OPEN) while the governance-normalization issue for tier escalation was never filed — verified by searching all issue states for 'tier escalation', 'council-mandated', 'mid-flight', and 'quick tier opsx' with no match. Reviewer verification pattern: for each advisory listed in a PR's prior-council-verdict summary, search the repo's issues for a corresponding open tracker before treating the advisory as satisfied; when issuing an advisory that requires future work, either file the tracking issue in the same iteration or make the issue filing an explicit blocking task rather than leaving it in prose.

## review-dispatch-20261101T215705-jay-flowers

When a producer contract legitimately makes a provenance field optional, downstream fail-closed validators must be updated in lockstep or they reject valid  unbound-force's review-dispatch finalizer rejected successful host and host-resolved-advisor runs whose resolved_parent_variant was null — dewey PR #135 reported INCONCLUSIVE with "requires resolved parent model and variant" under the variantless parent model enmaas/rits/zai-org/glm-5-3 — while the writer contract, resolveHostModel() in .opencode/lib/agent-executor.ts, deliberately omits the variant when the provider reports none. The validator predated the writer contract and was the stale artifact. Fail-closed provenance validation is the correct posture, but it must distinguish "optional field legitimately absent" from "required provenance missing": a control that rejects legitimate runs erodes trust in its own INCONCLUSIVE signals. Fix pattern (accept-variantless-parent-model, PR #898): relax only the genuinely optional field, keep the hard requirement on the required one (null resolved_parent_model still fails with "requires resolved parent model"), and mirror the corrected validation into the scaffold copy.

## review-dispatch-20261102T011339-jay-flowers

In the unbound-force review-dispatch plugin, the top-level workflow verdict (workflow_result.value and verdict) is vote-derived via calculatedWorkflowValue — the same function the finalizer validates with — while verdict_reason and advisories remain severity-derived (computeVerdict) human context. Sharing one derivation function between emission and validation makes emission/validation disagreement structurally impossible; the prior bug (#764, observed on PR #761) arose from a severity ladder at emission diverging from vote-based validation on split panels. Split-panel outcomes per the fix (spec FR-009..FR-012 in openspec/changes/fix-dispatch-verdict-derivation/): feedback panels with any successful zero-findings ACCEPT run finalize ACCEPT/APPROVE per the strictest rule (uf.address-feedback.md §2.3.5); triage split-majority panels finalize as the persona majority; zero-successful-runs panels finalize with the no-success pass-through verdict (INCONCLUSIVE/UNAVAILABLE). Council and test-review outputs are unchanged because both derivations already agree on every input there.

## review-dispatch-20261102T013534-jay-flowers

Issue #760's two-dispatch failure mode (a second review dispatch in one opencode session reusing the first's correlation ID; session_metadata persisted first-call-only; consolidate_dispatch failing closed with "artifact commit must equal the immutable reviewed head SHA" plus "run has no included plan entry") is REMEDIATED at current HEAD — the manual session-metadata.json rewrite recovery described in earlier review-dispatch learnings (2026-10-15, 2026-10-19) is obsolete and MUST NOT be applied. Both root-cause components landed: (1) fix-review-dispatch-recovery design D5 — .opencode/plugins/review-dispatch/index.ts ~3467-3482 persists session_metadata whenever supplied, replacing the earlier file (no isFirstCall gate); (2) fix-review-dispatch-correlation-release design D1 (issue #794, landed 2026-10-23) — dispatchReviewRuns mints a fresh correlation per invocation and re-points sessionCorrelationMap immediately after input validation, before any session-creating side effect (index.ts ~5588-5603), so each workflow from one conversation gets its own session dir and session-less outcomes fail closed as not_found. Tests cover the mint in four suites (.opencode/test/dispatch-review-runs.test.ts, dispatch-agent-run.test.ts, consolidate-dispatch.test.ts, dispatch-status.test.ts); openspec/changes/fix-review-dispatch-correlation-release/ and CHANGELOG record the change. Triage rule: recovery-procedure learnings phrased as "until issue #N is fixed, apply this workaround" must be re-verified against current code before use — semantic search surfaces them with high similarity long after the fix lands, and applying an obsolete manual-recovery procedure (rewriting a dispatch session's metadata by hand) to already-fixed state is itself a data-integrity risk.

## review-dispatch-20261102T013536-jay-flowers

Dispatch-session state keyed by host-session identity conflates host-session lifetime with workflow-instance lifetime. When one opencode session legitimately runs multiple workflow instances (/uf.unleash runs a spec-review dispatch then a code-review dispatch in the same conversation), a first-call-only session_metadata persistence guard silently drops the second instance's metadata, and a session-scoped correlation ID makes the second dispatch's runs clobber the first's agent-keyed run files — downstream fail-closed consolidation then rejects on context mismatch ("artifact commit must equal the immutable reviewed head SHA", "run has no included plan entry"). Fix pattern (shipped in unbound-force as fix-review-dispatch-correlation-release, issue #794 design D1, plus design D5 of fix-review-dispatch-recovery): mint a fresh correlation ID at the aggregate-entry boundary (dispatch_review_runs) and re-point the session map so each invocation owns its dispatch session, and persist session metadata whenever supplied (last-writer-wins) rather than only on first call. Triage practice note: an open bug issue can describe code that has since been remediated under a follow-up change — diff the issue's cited mechanics against current HEAD before queueing fix work.

## review-dispatch-20261102T013538-jay-flowers

Triage signal for unbound-force review-dispatch failures: when consolidate_dispatch fails closed with "artifact commit must equal the immutable reviewed head SHA" together with "run <id> has no included plan entry", suspect dispatch-session identity collision (one correlation ID per opencode conversation), not bad dispatch inputs. Symptom issues #760 (/uf.unleash spec-review-then-code-review) and #746 (/uf.address-feedback per-item Tier 2 finalization) shared root cause #794: sessionCorrelationMap minted one correlation per conversation and never released it, and session_metadata was persisted first-call-only, so a second dispatch in the same conversation had its metadata silently dropped. Fixes landed in two layers: design D5 of fix-review-dispatch-recovery made session-metadata persistence replace-with-latest, and design D1 of fix-review-dispatch-correlation-release gives every dispatch_review_runs invocation a freshly minted correlation. Recovery for an already-stranded dispatch: from a fresh opencode session, call consolidate_dispatch with the explicit correlation_id plus provenance — the finalizer's EEXIST collision path persists under a fresh artifact UUID without overwriting the first workflow's artifact.

## review-dispatch-20261102T013541-jay-flowers

Issue #760 (review-dispatch: second dispatch in one opencode session reusing the first's correlation ID and stale session-metadata) is remediated in unbound-force HEAD as verified 2026-11-01. .opencode/plugins/review-dispatch/index.ts now (1) mints a fresh correlation ID per dispatchReviewRuns aggregate invocation and re-points sessionCorrelationMap before prompt building (design D1 of fix-review-dispatch-correlation-release, issue #794), so a second workflow in the same conversation gets its own dispatch session, and (2) persists session_metadata whenever supplied, replacing the earlier session-metadata.json file (design D5 of fix-review-dispatch-recovery) — together implementing both of the issue's suggested fix directions. Direct dispatch_agent_run calls still share one correlation per parent session by design, now safe because metadata refreshes on every supply. The pre-fix failure signature (consolidate_dispatch failing closed with "artifact commit must equal the immutable reviewed head SHA" plus "run has no included plan entry" after a second dispatch) and the manual recovery procedure are recorded in learning/review-dispatch-20261019T182401-jay-flowers. The issue was still open per the 2026-10-25 Dewey index — it is a close candidate once the fixing changes are confirmed shipped and verified in a live two-dispatch session.

## review-dispatch-20261102T014953-jay-flowers

Triage heuristic for dispatch-session contract conflicts (verified on unbound-force #746 → #794): when per-item dispatch+consolidate cycles fail deterministically on items 2+ within one conversation (INCONCLUSIVE / tier2_unavailable, "run has no included plan entry" or verdict mismatch at consolidation), suspect the dispatch tool's session-identity scoping before assessing individual items — a correlation ID keyed to the parent conversation plus first-call-only session_metadata persistence co-mingles every cycle into the first cycle's session directory. A recorded session-architecture constraint in workflow state (e.g. session_architecture_constraint in .uf/feedback/<pr>/state.json) is the tell. Verified resolution shape: mint a fresh correlation per aggregate dispatch invocation and re-point the session map before any session-creating side effect (fix-review-dispatch-correlation-release D1); persist session metadata replace-with-latest, never first-call-only (fix-review-dispatch-recovery D5); report the minted correlation in machine-readable output; and bind the command contract to capture and forward that correlation_id per cycle, scoped per item. General rule: an input schema must never silently accept a field the implementation ignores after first call — honor it or reject it.

## review-dispatch-20261102T033546-jay-flowers

Triage gotcha from unbound-force #658: an issue proposing a leaner intermediary agent (review-orchestrator to replace cobalt-crush-dev in /uf.unleash review dispatch) was invalidated nine days after filing by a better refactor that removed the intermediary entirely — openspec/changes/unleash-direct-review-dispatch (originating_issue 716, all tasks complete 2026-10-14) rewrote Steps 4 and 6 to call plan_review_dispatch + dispatch_review_runs + consolidate_dispatch directly in the parent session, and learning uf-unleash-20261006T004544-jay-flowers records the decision that direct deterministic dispatch beats ANY intermediary agent for review-council invocation. Rule: before validating an agent-replacement issue, grep the command file for the current agent name AND the dispatch tool calls to confirm the delegation path still exists — line-number references in issues go stale after command rewrites (uf.unleash.md grew 791 → 1961 lines across two rewrites). The remaining cobalt-crush-dev delegations (plan, tasks, phase-checkpoint fixes, code-fix application in review loops) are content work where the implementation persona is relevant and deliberately retained.

## review-dispatch-20261102T035136-jay-flowers

Review-dispatch carve-outs that reduce reviewer coverage or tier weight for a directory path are only safe when a compensating control enforces that directory's content invariant. For unbound-force's internal/scaffold/assets/, TestEmbeddedAssets_MatchSource (internal/scaffold/scaffold_test.go) enforces byte-parity with the canonical reviewed sources, and retaining security-baseline reviewers (adversary, guard) on a low-signal scaffold-sync category keeps the path inside security review — together these make reduced multi-agent review of the byte-copies safe. Without the parity backstop, a path-keyed exclusion becomes a blind-spot vector: any change placed under the excluded path receives reduced scrutiny by construction. Two implementation facts verified in .opencode/plugins/review-dispatch/index.ts (triage of issue #655): (1) profileDiff hard-flags every path matching /(^|\/)(cmd|internal)(\/|$)/ as security_sensitive, and security_sensitive forces the heavy tier independently of line count — so a line-count-only exclusion cannot relieve the tier for internal/scaffold/assets/ files; the carve-out must flow through classifyPath's category, not tier math elsewhere. (2) The category enum is schema-governed (.uf/schemas/review-dispatch/), so a new category is a schema-evolution change, and per the single-implementation rule for security-relevant classification, the exemption belongs in classifyPath itself so every tier-routing decision keeps tracing to one tested source of truth.

## review-dispatch-20261102T035137-jay-flowers

Review-dispatch tier heuristics that count all diff lines uniformly over-weight byte-copy mirror syncs. In unbound-force, internal/scaffold/assets/ mirrors canonical .opencode/ and .uf/ files under the test-enforced TestEmbeddedAssets_MatchSource drift invariant, so a scaffold sync carries no original logic — yet PR #653's two sync files (uf.review-pr.md 315+/759-, review-matrix.yaml 3+/6-) contributed 1083 of 1337 diff lines and inflated the dispatch tier from lightweight to heavy. Repos with embedded-mirror invariants should classify mirror-sync paths as a low-signal category and/or exclude them from tier line counts, so review effort tracks the canonical source change — which is itself reviewed when it changes.

## review-dispatch-20261102T035141-jay-flowers

Mechanically-verified byte-copies carry zero marginal review signal. In unbound-force, files under internal/scaffold/assets/ are byte-copies of canonical .opencode/ sources, and TestEmbeddedAssets_MatchSource enforces byte-identical parity as a CI gate (a MUST per openspec/changes/fix-ci-embedded-drift). A diff that only syncs these copies is fully verified by the drift gate plus canonical-source review, yet review-dispatch classifies them "standard" and counts their lines toward tier — routine syncs then inflate the review tier (PR #653: 1083 of 1337 diff lines were scaffold syncs, pushing a ~20-meaningful-line change to heavy). When a deterministic test already proves file content, agent re-review of that content is redundant (Constitution Principle VI); classify such mirrors low-signal, and make the change in the single canonical classifier (per the single-classifier principle, see issue #673's extraction direction) rather than a parallel rule.

## review-dispatch-20261102T043646-jay-flowers

In unbound-force, the pre-PR review council is blind to originating-issue acceptance criteria by construction. The review-context skill's Protocol 2 (Issue Linking) runs only when a PR body is available — the consumer table marks it "conditional (explicit PR number only)" for /uf.review-council, and its error handling is advisory ("continue without blocking"), so it never gates a verdict. The local pre-PR path (/uf.unleash Step 6 Code Review) has no PR, so Protocol 2 is skipped entirely. Meanwhile the issue number recorded by tier routing (branch-scoped checkpoint state) and .openspec.yaml originating_issue are consumed only by /uf.finale to emit "Closes #N" in the PR body — review dispatch's build_review_prompts carries issue_content in triage mode only. Net effect: the council answers "is this code good?" with spec artifacts as the sole intent source, and the originating issue's ACs reach review only post-PR via /uf.review-pr. Verified against .opencode/skills/review-context/SKILL.md while triaging issue #563.

## review-dispatch-20261102T045328-jay-flowers

Agent-orchestrated tool loops that retry on failure should classify retry eligibility from the tool's structured response fields alone (default-deny), never by pattern-matching natural-language error text. Error prose can carry adversarial content and drifts across tool versions; a structured triad (rejected payload with enumerated defects, no persisted artifact, null calculated assessment) is unambiguous and injection-resistant. The review-pr-consolidate-dispatch change ships this pattern for /uf.review-pr finalization: bounded identical-call retry (initial attempt plus at most two), assessment data immutable on retry, and exhausted or unclassifiable failures fail closed to INCONCLUSIVE with no fabricated artifacts. The companion pattern is equally portable: resolve provenance (branch/commit) only from frozen, pre-validated input context captured before dispatch — never from the local checkout or a mutable ref — so a checkout that differs from the reviewed head cannot produce a provenance-confused artifact.

## review-dispatch-20261102T045847-jay-flowers

Validated recovery pattern for whole-pipeline /uf.unleash delegations that exceed the uf_delegate_command 30-minute timeout cap, proven on branch opsx/review-pr-consolidate-dispatch (2026-11-02): the child session driving Step 6 code review was killed mid-dispatch after reviewers had already run, leaving no code-review checkpoint behind. A fresh session recovered the tail mechanically without re-running any successful reviewer. First, re-anchor on durable state — get_progress with command uf.unleash plus parse_tasks on the feature dir's tasks.md — to learn which steps are complete and must never be re-run. Second, inspect the stranded dispatch with dispatch_status using its correlation_id, because run state persists on disk under .uf/artifacts/dispatch/ even when the parent session dies. Third, re-execute only the killed run (divisor-testing, via redispatch_failed_runs / DR-FR-002, which reuses the persisted prompt and archives the prior run file; replacement run daa8dd64). Fourth, finalize with exactly one consolidate_dispatch call carrying provenance (branch, 40-character head SHA, workflow_id uf.review-council), which persists the approving artifact. Finally, checkpoint the recovered code-review step from the persisted artifact. Key insight: durable checkpoint state plus on-disk dispatch artifacts make a killed long delegation recoverable end-to-end — resume from durable state, recover the dispatch through its own recovery tools rather than re-running reviewers, then record the recovered step from the artifact.

## review-dispatch-20261104T150138-jay-flowers

Applying a review-feedback fix to .opencode/plugins/review-dispatch/index.ts requires patching its byte-identical scaffold mirror internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts in the same increment — TestEmbeddedAssets_MatchSource (internal/scaffold/scaffold_test.go) fails make test on divergence, and uf init deploys the mirror to every hero repo, so a one-sided fix either breaks the build or ships the unhardened pattern org-wide. When the fix swaps guard mechanics (PR 949 feedback item 7: lstat-then-readFile to open with O_NOFOLLOW + fstat for readDispatchArtifact's RD-FR-057 fail-closed contract), keep the documented error codes so existing tests stay green (ELOOP from the O_NOFOLLOW open maps through the non-ENOENT catch to invalid_artifact, which the symlink test asserts; ENOENT stays not_found), keep the guard-before-read ordering that the sparse-truncation oversized-artifact test relies on, handle fs.constants.O_NOFOLLOW being undefined on some platforms, add O_NONBLOCK or an equivalent so the open cannot block on a FIFO where lstat's isFile() previously rejected it, and test every new branch — the .opencode suite's 94 percent statements floor is a report-and-stop gate per the change's own design Risks.

## review-dispatch-20261104T152442-jay-flowers

When a PR changes a review-dispatch tool's caller-visible output shape, the documentation update must travel to every command template that documents that shape as the executor's parsing contract — not just the tool description, CHANGELOG, and tests. Issue #946 (PR 949) added an error suffix (" — error: <message> (retryable: <bool>)") to dispatch_review_runs non-ok summary lines: the tool description, CHANGELOG, and dispatch-review-runs.test.ts were updated, but the summary-shape paragraphs in uf.triage-issue.md (fenced example), uf.review-pr.md, uf.review-council.md, and uf.address-feedback.md still showed only the success form — even though the same PR rewrote those paragraphs for a sibling summary-line semantic (the proposals-count note). The complete site set is discoverable by grepping a stable fragment of the shape ("completed, <failed> failed") across .opencode/commands/ and internal/scaffold/assets/opencode/commands/: five command pairs, including uf.unleash.md, with byte-identical mirrors enforced by drift tests, so a fix must edit both sides of each pair together. This extends the known input-list doc-drift pattern: tool-output shape docs drift the same way tool-input docs do.

## review-process-20261030T140016-jay-flowers

Converting review-council advisories into Dewey learnings inside the same PR documents a defect but does not remediate it. Observed in PR #874 (extend-fetch-pr-review-context): a prior council's advisories — including a ~3-line TMPDIR restore fix and a helper extraction into a shared test harness created in that same PR — were each captured as .uf/dewey/learnings files while the defects shipped unfixed, and a follow-up review then had to re-raise them as MEDIUM findings. When the fix is smaller than the learning that records it, apply the fix and keep the learning for the transferable insight only. Reviewers should treat "documented in a learning" as known-but-unresolved, not resolved.

## review-tooling-20261103T105812-jay-flowers

When a PR edits files that have byte-identical scaffold twins (e.g. `.opencode/plugins/<name>/index.ts` and `internal/scaffold/assets/opencode/plugins/<name>/index.ts`), reviewers can verify twin parity deterministically from the diff headers alone: each file section of a git diff carries an `index <old-blob>..<new-blob>` line, and matching new-blob hashes across both file sections prove byte-identity without reading or diffing the file contents a second time. Applied to unbound-force PR #927 (fix-uf-finale-ci-poll-gh-schema): `.opencode/plugins/uf-finale/index.ts` and its scaffold twin both showed `index a3591437..74b97f23`, and `.opencode/plugins/review-dispatch/index.ts` plus its twin both showed `index 2b78ac4b..8f26f5d7` — parity confirmed with zero extra chunk retrievals. Caveats: the proof holds when both twins are modified in the same diff; if only one twin of a known pair appears in the changed-file list, parity is broken and is a review finding (the scaffold drift tests would also fail in CI).

## review-verdict-20261102T043550-jay-flowers

Issue #571 triage (Architect persona): the review-verdict schema registry carries TWO versions — schemas/review-verdict/v1.0.0.schema.json and v2.0.0.schema.json — and v2.0.0 is the canonical active one (finalize_review_dispatch emits version-2 decision data; v2 adds INCONCLUSIVE/UNAVAILABLE council verdicts, maxItems bounds, and a shared $defs/finding). Proposals that change the finding shape must target v2.0.0's $defs/finding, where one edit covers both persona_verdicts[].findings and unresolved_findings (v1.0.0 instead duplicates the finding object in two places). Both schema versions set additionalProperties:false on findings, and the same shape is enforced in plugin-side finding contracts (submit_review_findings Zod validation, dispatch finalize payload), so an optional rule_id field must be added at every finding definition in the pipeline or child reviewers cannot emit it end-to-end. Verified supporting fact: every convention-pack rule prefix in the ecosystem is exactly 2 uppercase letters + 3 digits (CS, AP, SC, TC, DR, CP, CI, VB, TD, BA, PR, FA, FT, MP, DE, RV, TA, CR), so the pattern ^[A-Z]{2,3}-[0-9]{3}$ proposed in issue #571 accepts all existing rule IDs.

## uf-workflow-20261031T183154-jay-flowers

When /uf.unleash Step 6 runs inside a parented child session, the gaze-reporter agent invocation required by review-council Phase 1b fails with "Subagent depth limit reached (1)". The working fallback is to run the gaze CLI directly: gaze report ./internal/scaffold ./cmd/unbound-force --format=json orchestrates all four analyses (CRAP, quality, classification, docscan) without an AI adapter. Two gotchas: pass plain package directories — patterns like ./internal/scaffold/... are literal-stat'ed by the CRAP analyzer and silently produce an empty crap section — and the combined JSON for two packages ran about 9MB, so extract the summaries (crap.summary, quality.quality_summary, per-test contract coverage for the changed tests) with a small python script rather than reading the file. The gaze data is informational for the review either way; capturing it gives reviewers contract-coverage evidence for the changed functions (e.g., TestRun_ReviewerCapabilitiesPreservedOnRerun covering Run at 50% with one P0 ReturnValue gap from the discarded first-run result).

## workflow-governance-20261024T160648-jay-flowers

Repo precedent check for /uf.unleash behavior changes in unbound-force/unbound-force: every prior pipeline-behavior modification landed through an OpenSpec change (openspec/changes/unleash-tier-routing, unleash-direct-review-dispatch, unleash-compression-resilience, unleash-deterministic-tools, spec-review-per-finding-gate), and quick-tier routing only ever creates quick/<name> branches. A bare-named feature branch (no NNN-*, opsx/*, or quick/* prefix) carrying an unleash behavior change therefore proves no tier was entered — no route-decision rationale, no risk-floor check, PR body as the only intent record, and a CHANGELOG entry with no Spec: path. The Guard can verify this cheaply at review time: grep openspec/changes/ for the change name and check the branch prefix against the tier table. Content quality (faithful implementation, CHANGELOG entry, byte-identical scaffold mirror, pin test) does not cure the entry-path gap — it caps severity at HIGH instead of CRITICAL. Companion gap to check in the same pass: the AGENTS.md documentation-issue gate for user-facing workflow changes (precedent: missing website docs issue flagged HIGH by the council on 2026-10-23 for opsx/fix-review-dispatch-correlation-release).

