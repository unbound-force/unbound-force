---
tier: draft
compiled_at: 2026-10-25T16:39:33Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - command-contract-tests-20261014T173706-jay-flowers
  - command-contract-tests-20261017T033626-jay-flowers
  - command-contract-tests-20261017T123531-jay-flowers
  - command-contract-tests-20261017T145241-jay-flowers
  - command-contract-tests-20261017T181141-jay-flowers
  - command-contract-tests-20261020T114852-jay-flowers
  - command-contract-tests-20261020T165715-jay-flowers
  - acceptance-criteria-review-20260929T223348-jay-flowers
  - assertion-depth-20261025T183508-jay-flowers
  - command-contract-tests-20261029T060642-jay-flowers
  - command-contract-tests-20261029T115043-jay-flowers
  - command-contract-tests-20261029T154752-jay-flowers
  - command-contract-tests-20261029T154757-jay-flowers
  - command-contracts-20261102T045335-jay-flowers
  - command-design-20261029T154744-jay-flowers
  - composability-20261102T052134-jay-flowers
  - convention-packs-20261031T213220-jay-flowers
  - feedback-triage-20261029T132012-jay-flowers
  - gate-automation-20261102T041754-jay-flowers
  - gh-cli-20261101T213514-jay-flowers
  - gh-cli-contracts-20261101T213525-jay-flowers
  - golden-tests-20261031T003547-jay-flowers
  - golden-tests-20261031T003550-jay-flowers
topic: command-contract-tests
---

# Command Contract Tests

Go command-contract tests are the only guard for command-to-tool routing: TS-side tool tests
cover the tool contract but cannot see command prose.

## Current State (October 2026)

### What is pinned today

- `internal/scaffold/command_contract_test.go` pins command content for four command files via
  `assertCommandCopies`: `uf.review-council.md`, `uf.triage-issue.md`, `uf.address-feedback.md`,
  `speckit.testreview.md`. It loads embedded assets, so one assertion covers both canonical and
  mirror copies.
- `internal/scaffold/scaffold_test.go` (`TestUnleashCommand_*` subtests) pins `uf.unleash.md`
  tool routing. All 8 `write_unleash_summary` params are pinned (step-10 subtest): `change_name`,
  `tier`, `feature_dir`, `review_verdicts`, `learnings_stored`, `whatWasBuilt`, `howToVerify`,
  `testResults`.
- `resolve_base_ref` and `dispatch_review_runs` have Go pins (scaffold_test.go:613-657);
  `clear_progress` still does not.

### Derivation rules

- Pin derivation is mechanical and complete or it is wrong.
- Parameter lists come from the tool's zod input schema, never the routing-critical subset.
  Every unpinned required parameter on a warn-and-continue path is a silent-regression window:
  a prose regression surfaces only at runtime INVALID_INPUT, where the fallback silently
  degrades the consumer (`/uf.finale` drops to no-artifact mode).
- Call sites come from the spec's enumerated union of MUST call sites at authoring time, not
  the span a review fix touched; feedback-driven pin extension systematically under-covers
  requirements that drew no feedback in the same diff.
- Prefer per-span negative assertions ("via the Task tool" absent between two anchors — the
  `between()` + `strings.Contains` pattern over `assetContent`) over command-wide greps, which
  dilute the check and false-positive on legitimately unchanged prose.

### Mechanical enumeration verification

- Never trust bucket naming or a spec's "remaining X" claim: grep every `Call \`` occurrence
  out of the command markdown, collect pinned tool names from the Go suites, and diff the sets.
  This settles whether a universal clause ("every invocation the command depends on MUST be
  pinned") matches the tasks that operationalize it before the spec lands with an unmet
  normative claim.

### Value pinning

- Phrase-presence pins cannot detect numeric bounds or classification rules embedded in prose.
  When a command rewrite introduces governance-relevant limits — retry bounds ("at most twice"),
  default-deny failure classification — pin the exact bound and classification language
  explicitly, mirroring the one-call mandate and detached-HEAD fail-closed pins. Gate-protected
  values (review retry limits per AGENTS.md) otherwise drift silently.

### Baseline readings

- When multiple command files document an identical tool-output contract sentence, a single
  golden test executing one site's documented inputs pins the shared field set but leaves the
  other sites' documented input variants unexercised. State which reading the drift baseline
  uses: "N sites pinned" can mean N per-site executions or one execution per distinct contract
  sentence.
- Prefer one golden case per documented input shape, or phrase requirement and baseline as
  contract-sentence-scoped. Current baseline: 44-of-48 with 4-per-variant coverage.

## History

- **2026-10-14**: Phrase-presence pins miss numeric bounds and classification rules in prose;
  pin exact governance-relevant values.
- **2026-10-17 (PR 745 r2)**: Step-10 `write_unleash_summary` pin checked 5 of 8 params; the
  demo-body params (`whatWasBuilt`/`howToVerify`/`testResults`), required by
  `WriteUnleashSummaryInputSchema` and read back by `/uf.finale` from the persisted artifact,
  were unpinned across the entire Go prose-contract suite. Later fixed: all 8 pinned.
- **2026-10-17 (PR 745 r4)**: Per-call-site pins added in response to feedback inherit the
  feedback's blind spots — the spec enumerated four migration surfaces (Steps 2/3 plan/tasks,
  per-task implement, Step 6 code-fix) but only the feedback-named fix-loop site was pinned;
  the Step 8 call site was missed across three rounds.
- **2026-10-17 (opsx/unleash-deterministic-tools)**: 4 delegation sites + 2 formatter
  invocations were pinned from earlier feedback while 7 of 8 `format_unleash_exit` variants and
  6 other enumerated tools (`uf_unleash_branch_gate`, `uf_unleash_detect_resume`,
  `scan_clarifications`, `resolve_clarification`, `parse_tasks`, `mark_task_complete`,
  `scan_conflict_markers`) remained unpinned until review caught the gap.
- **2026-10-17 (re-review protocol)**: A learning in observational tense with no fix in the
  diff and no tracking-issue reference marks an accepted-as-documented residual — a finding for
  the next round, not a re-raise of a dispositioned item.
- **2026-10-20 (issue #765)**: Bucket-based enumeration silently omitted `dispatch_review_runs`
  (Steps 5/9), the Step 6 forge worktree family, `resolve_base_ref`, and `clear_progress` from
  `uf.unleash.md`; `resolve_base_ref` and `dispatch_review_runs` have since gained pins
  (scaffold_test.go:613-657), `clear_progress` remains unpinned. Same issue: the 47/47/0
  baseline counted four `dispatch_review_runs` sites (identical seven-field sentence across
  `uf.triage-issue.md`, `uf.review-council.md`, `uf.review-pr.md`, `uf.address-feedback.md`) as
  pinned by the single #735 triage-input golden test while the spec requirement read per-site;
  re-scoped to 44-of-48 + 4-per-variant.

## acceptance-criteria-review-20260929T223348-jay-flowers

The review pipeline's acceptance-criteria evaluation uses prompt-based logic (agent instructions in markdown), not compiled Go code. Testing this logic requires prompt-based test fixtures rather than Go unit tests. The council-review-action pipeline test (test-pipeline.sh) validates shell-script behavior (build-prompt.sh, run-review.sh) with grep -qF assertions directly against files, not via piped echo commands which race under set -o pipefail.

## assertion-depth-20261025T183508-jay-flowers

Negative "not invoked" guards that compare recorded commands against the exact full invocation string silently false-pass whenever the invocation contract changes and the string is not re-synced. This bit the unbound-force scaffold suite twice: fix-specify-init-invocation's task 2.2 documented that a stale exact-match check "would no longer match the new call string, causing the guard to silently false-pass even if specify was incorrectly invoked", and fix-init-speckit-sentinel had to manually re-sync the same string again when --force was added to the specify invocation. Fix: match on a stable prefix or substring (strings.HasPrefix(call, "specify init") / strings.Contains(call, "openspec init") — the latter already in use in TestInitSubTools_OpenSpecSkipped) so "was not invoked" is decoupled from "was not invoked with today's exact args"; leave the exact arg contract to the positive assertions.

## command-contract-tests-20261029T060642-jay-flowers

When a markdown workflow command's spec declares "pinned invocations" (exact gh CLI calls with fixed JSON field lists), the structural command-contract test is the only mechanism that catches joint drift of those invocations across the canonical file and its byte-identical scaffold mirror — mirror drift tests stay green when both copies are edited together. Pin the invocation strings themselves (e.g. `gh pr checks <PR_NUMBER> --json name,state,bucket,link`), not only the choreography around them: the field lists are the data contract downstream phases consume (link → run-id derivation, mergeable/mergeStateStatus → path selection). Observed in the uf-fix-ci review (opsx/uf-fix-ci, iteration 2): TestCommandContracts_FixCiCommandStructure pins 19 invariant groups plus the run-id regex `^[0-9]+$` and pins the `gh run rerun` invocation verbatim, yet omitted the two FR-002 fetch invocations — and companion issue #861 is scheduled to rewire exactly those invocation lines, making the gap near-term rather than hypothetical. Derive clause inventories from the spec's normative invocation strings, not from the task list's enumeration.

## command-contract-tests-20261029T115043-jay-flowers

Forbidden-verb structural pins in command contract tests must enumerate every syntactic form of the forbidden operation, not just the plugin tool name and the obvious gh verbs. The merge ban in uf-fix-ci's TestCommandContracts_FixCiCommandStructure forbids `git_merge`, `gh pr merge`, `gh pr approve`, `gh pr close`, and `gh pr review` — but the raw-shell form (`git merge` with a space) and `gh pr update-branch` (which merges base into the PR head server-side) are absent, so a future byte-identical edit adding either vector to canonical+mirror passes the pin test undetected; the scaffold drift tests cannot help because they require both copies to match, not to stay safe. When adding a raw form to such a list, guard against benign substrings the pin would false-positive on (e.g. `git merge` is a substring of `git merge-base`, which a legitimate command may need to name).

## command-contract-tests-20261029T154752-jay-flowers

Count pins on whitespace-normalized command prose must derive from a semantic inventory of normative sites, not from grep-able contiguous occurrences. strings.Fields-based normalization (strings.Join(strings.Fields(text), " ")) collapses newlines but preserves blockquote '>' markers, so a phrase wrapped across a blockquote line break ('the command MUST' / '>   NEVER merge') normalizes with an intervening '>' and is silently excluded from strings.Count. The pin then (a) misses deletion of the wrapped site — presence-only clauses stay green via other sites — and (b) fails spuriously if the prose is later reflowed to make the phrase contiguous. When adding count pins to command contract tests, enumerate the semantic sites first, verify each site matches the normalized fragment, and treat a site that only matches after stripping '>' markers as a pin-derivation bug (reflow the prose or choose a wrap-safe fragment).

## command-contract-tests-20261029T154757-jay-flowers

When a review-feedback fix is chosen because it preserves every existing structural pin (no pin changes required), the fix's own mechanism ships with zero regression protection. Extend the pin suite in the same commit: enumerate the fix's normative additions — new marker fields, new checkpoint write shapes, new recovery branches, new early-exit paths — and add one bounded clause pinning them. Deriving the clause inventory from the pre-fix task list guarantees the post-fix mechanism is unpinned; re-derive from the post-fix normative text (design decisions plus command prose) instead.

## command-contracts-20261102T045335-jay-flowers

When a command-prose change removes a documented tool-call pattern (e.g. a no-provenance consolidate_dispatch retrieval) and introduces a replacement contract, content-gate tests must pin BOTH the new positive contract AND the absence of the removed pattern for EVERY requirement the change introduces — not only the requirements enumerated by the spec's test-mandate FR. Enumerating the test list inside a spec FR (e.g. FR-016 of review-pr-consolidate-dispatch) creates a floor that can silently omit sibling requirements (FR-014 single-source proposals/warnings shipped with zero pins while FR-013/FR-015 were pinned exhaustively), leaving removed prose reintroducible from git history with no failing check. A closing checklist — "for each removed sentence, is there an absence pin? for each new MUST sentence, is there a positive pin?" — closes the gap. The removed pattern's distinctive phrasing (e.g. "exactly once WITHOUT provenance") is the safest absence fragment because it cannot collide with surviving prose.

## command-design-20261029T154744-jay-flowers

When a fix introduces or tightens a checkpoint data-shape discipline (e.g., full two-field writes so a shallow-merged flag cannot survive a partial overwrite), grep every site that writes the same `command`/`step` pair — including phase-completion CHECKPOINT markers that claim parity with per-iteration writers — and update them all in the same commit; presence-only contract pins assert marker text exists, not shapes, so shape contradictions pass tests silently. Seen in uf.fix-ci (PR 868): commit edb7ac9f updated the 4.0 increment bullet and design D8 to the full `{"iteration": N, "budget_exhausted": false}` shape but left 4.2 step 3 and the Phase 4 completion CHECKPOINT on the partial `{"iteration": N}` shape, with the completion marker's "the same step and data shape the per-iteration records in 4.2 write" claim anchoring the stale shape.

## composability-20261102T052134-jay-flowers

Unbound Force composability claims (Constitution Principle II) operate at two distinct coupling layers that triage and review must assess separately. Layer 1, runtime-call coupling: absent by design — personas degrade gracefully when peers are missing (LookPath guards for sub-tools, warning-not-failure sub-tool init per Principle II, optional language packs, Grep fallback when Dewey is absent). Layer 2, shared-contract coupling: intentional and load-bearing — convention packs (e.g., severity.md with its MUST-load directive for review personas) are dual-consumed by Cobalt-Crush for writing and Divisor personas for reviewing, and alwaysDeployedPacks in internal/scaffold/scaffold.go co-deploys the core packs so writer and reviewer share one rule set. Because reviews are measured against the same rules the code was written to, "independently installable" must be scoped to runtime independence, not zero coupling. When triaging installability claims, verify the uf init flag surface directly at issue-handling time — it evolves (e.g., --divisor persona carve-out; a --packs-only flag appears in the multi-agent-init proposal) — rather than inferring install granularity from runtime degradation behavior.

## convention-packs-20261031T213220-jay-flowers

Landing a new convention pack under .opencode/uf/packs/ in unbound-force requires two test-registry updates beyond the pack file itself: (1) add the pack filename to knownNonEmbeddedFiles in internal/scaffold/scaffold_test.go (the embedded-asset drift allowlist — pack files are repo-local, not scaffold assets), and (2) skip governance-styled packs in TestValidateConventionPack_AllPacksValid in internal/schemas/packvalidator_test.go (the review-voice.md skip precedent). Plans that author a new pack should enumerate both file paths in the pack task per the exact-file-paths task discipline, or the changes land untraced in the diff.

## feedback-triage-20261029T132012-jay-flowers

When triaging reviewer feedback into a fix approach for a scaffolded command change, screen each candidate approach against the structural contract-test pins before choosing. command_contract_test.go pins exact fragments (capped at 3, iteration counter, **STOP** without pushing, checkpoint step names, Phase 6 clear_progress fragments); an approach that alters pinned behavior forces edits to the pin file and expands a frozen review scope. In the uf.fix-ci iteration-budget feedback (PR 868), the exhaustion-marker approach preserved every pin while the clear-on-exhaustion alternative did not. Recovery narratives also live in three layers that must stay aligned: design-decision prose (R4/D8), the state machine's actual clear/reset points, and the terminal-report guidance (Phase 6.1). Always verify the promised recovery is reachable through the state machine, not just stated in prose — a documented re-invoke-with-fresh-budget path dead-ended because clear_progress only ever ran on the Phase 6 success path while exhaustion STOPs persisted the capped counter.

## gate-automation-20261102T041754-jay-flowers

Automation-wiring issues for gate commands must verify observability contracts in the consumer's context, not only the command's own test suite. unbound-force issue #584 (wiring `uf gate` as FullSend `validation_loop.script` and documenting pre-commit/pre-push hook usage) explicitly includes "verify exit code semantics work correctly in the harness loop" and "test JSON output parsing by the harness" — acceptance criteria that exercise the command's exit-code taxonomy (0 pass / 1 check failure / 2 internal error, per PR #582) and machine-parseable JSON output (Constitution Principle III, Observable Quality) at the integration point where the gate actually executes. A wiring issue that only adds harness config or hook documentation without consumer-side verification of exit codes and structured-output parsing leaves the gate's behavior in CI and hook contexts unverified. This complements learning/issue-triage-20261101T222235-jay-flowers (security-control completion framing) with the operational-readiness criterion: consumer-context verification IS the acceptance bar for wiring work.

## gh-cli-20261101T213514-jay-flowers

gh CLI `pr checks --json` exposes name/state/bucket/link only (gh 2.91.0); `conclusion` is not one of its fields, and requesting an unsupported --json field makes gh itself fail closed at request time with `Unknown JSON field: \"...\"` before any output is emitted — a wrong field name baked into a tool's gh invocation fails deterministically on every run, not intermittently. Issue #895 (uf_finale_ci_poll) shows the wrong expectation can originate upstream of the code: the finale-token-reduction spec codifies `failedChecks: {name, conclusion, url}` as the tool's output vocabulary and the uf.finale command prose repeats `conclusion`, so the unverified field name propagated from spec into the tool's gh field request. Treat field names a spec asserts about an external CLI's JSON as testable claims — verify them empirically at authoring time (the discipline already recorded for bucket vocabulary and the zero-checks shape), and when one proves wrong, thread the correction through spec, command prose, and tool together (per learning spec-review-20261029T060640). The repo already ships a schema-aligned consumer of the same command (fetch_pr_checks: name/state/bucket/link) to consolidate against.

## gh-cli-contracts-20261101T213525-jay-flowers

uf_finale_ci_poll (unbound-force/unbound-force issue #895) failed at runtime with 'Unknown JSON field: \"conclusion\"' while its full test suite passed, because the tool invoked `gh pr checks --json name,state,conclusion,detailsUrl` — a field set that subcommand never exposed. `gh pr checks --json` emits name/state/bucket/link; `conclusion` belongs to `gh pr view --json statusCheckRollup` and `gh run view --json` check runs. The plugin's unit and golden-shape tests fabricated `conclusion`/`detailsUrl` in their gh mocks, so mock-based tests pinned the assumed schema instead of the real one — CI stayed green (94% coverage floor included) while the tool failed on every poll iteration and /uf.finale's CI-watch step degraded to manual polling. Rule: when a tool shells out to an external CLI and parses its `--json` output, the mock must be derived from that exact subcommand's documented field set (or a captured real response), not from a sibling command's schema or from memory; where feasible, add a smoke test that executes the real command with the exact field list so field-name drift fails in CI instead of production. Related prior learning: spec-review-20261029T060640-jay-flowers (gh pr view exposes no baseRepository field — same field-existence gotcha class).

## golden-tests-20261031T003547-jay-flowers

TS golden tests anchor test names and census comments to command-file line numbers (e.g. 'parse_tasks [uf.unleash.md:924]', census 'format_unleash_exit x8 (513, 794, 1210, 1262, 1366, 1443, 1632, 1662)'). The labels are documentation-only — nothing fails when .opencode/commands/*.md gain or lose lines, so anchors drift silently across unrelated edits (pre-refresh state: format_unleash_exit anchors off by 278-770 lines; resolve_base_ref 126→132 and normalize_model_name 801→910 stale from earlier unrelated edits). When a diff touches any uf-*.md command file, grep-verify every .md:NNN anchor in .opencode/test/golden-output-shape.test.ts and .opencode/test/dispatch-review-runs.test.ts against the post-edit files; those two are the only TS files carrying such anchors (verified 2026-10-30), and internal/scaffold Go command contracts use position-independent phrase clauses with no line anchors at all. Refresh method that verified clean: grep each tool name in the edited command, map every documented call site to its test label, and require each label to hit an actual line.

## golden-tests-20261031T003550-jay-flowers

Line-number site labels embedded in golden-test names and census comments (.opencode/test/golden-output-shape.test.ts, e.g. "uf.unleash.md:665") are documentation, not assertions — nothing verifies the cited line against file content, so labels drift silently across changes and the accumulated set can become internally inconsistent. During the forward-aggregate-correlation-id review (2026-10-30), the pre-change label set's shift deltas violated monotonicity: capture_review_diff (uf.unleash.md 539→620, +81) versus parse_tasks (458→924, +466) is impossible for a single file version, proving the old labels mixed refresh epochs. To verify a label refresh, recompute each label from the current file — grep the tool name per command file and compare line numbers — never trust uniform-shift arithmetic over the old set. The forward-aggregate-correlation-id task-3.3 refresh passed this check exactly: every refreshed label matched grep output, including labels in regions the branch never touched (review-council resolve_base_ref truly at 132 against the stale pre-change label 126, plan_review_dispatch at 235, dispatch_review_runs at 260; triage-issue dispatch_review_runs at 238 against stale 263).

