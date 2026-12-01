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
  - issue-triage-20261102T031733-jay-flowers
  - issue-triage-20261102T041008-jay-flowers
  - issue-triage-20261102T043515-jay-flowers
  - pre-flight-scope-filter-20260817T195634-jay-flowers
  - review-dispatch-20261031T003537-jay-flowers
  - scaffold-pin-tests-20261025T124632-jay-flowers
  - scaffold-pin-tests-20261025T131744-jay-flowers
  - scaffold-pin-tests-20261025T131746-jay-flowers
  - scaffold-pin-tests-20261025T133549-jay-flowers
  - scaffold-pin-tests-20261025T133552-jay-flowers
  - scaffold-pin-tests-20261025T145327-jay-flowers
  - scaffold-pin-tests-20261025T145334-jay-flowers
  - scaffold-pin-tests-20261025T145340-jay-flowers
  - scaffold-pin-tests-20261025T171526-jay-flowers
  - scaffold-pins-20261025T131742-jay-flowers
  - schema-contracts-20261102T051816-jay-flowers
  - schema-contracts-20261102T051817-jay-flowers
  - spec-decomposition-20261017T124833-jay-flowers
  - spec-traceability-20261104T145213-jay-flowers
  - test-architecture-20261028T202245-jay-flowers
  - test-coverage-20261025T183506-jay-flowers
  - test-fixtures-20261031T145549-jay-flowers
  - test-maintainability-20261031T003533-jay-flowers
  - test-quality-20261024T160650-jay-flowers
  - test-quality-20261025T124634-jay-flowers
  - test-quality-20261025T124637-jay-flowers
  - test-quality-20261025T131750-jay-flowers
  - test-quality-20261025T133555-jay-flowers
  - test-quality-20261025T185044-jay-flowers
  - test-quality-20261029T152228-jay-flowers
  - test-quality-20261029T155631-jay-flowers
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

## issue-triage-20261102T031733-jay-flowers

When triaging Constitution Principle VI prose→tool extraction issues, verify the proposed tool's input contract against the outputs of the gather-tools already in the pipeline before treating the issue's sketched signature as complete. Issue #667 (generate_pr_body) lists template detection as a tool responsibility while omitting templateSections from its args — but uf_finale_pr_context already returns templateSections, unleashSummary (whatWasBuilt/howToVerify), diffStat, commitLog, and originatingIssue, and the uf.finale.md section-6c prose also consumes Known Issues and How-to-Test/Demo content the sketch omits. The spec phase must reconcile to avoid duplicating template detection across two tools (DRY) and to cover the full body contract. Corollary: line ranges cited in month-old issues drift (issue #667 cited uf.finale.md 392-454; after later landings the prose sits at 232-254 of a 399-line file) — verify against the current working tree and pin spans with text anchors at spec time (corroborates learning spec-authoring-20261019T223602).

## issue-triage-20261102T041008-jay-flowers

Convention-addition triage gap-check (unbound-force/unbound-force): verify a claimed guidance gap against both AGENTS.md and the applicable convention packs before accepting it. The AGENTS.md Testing Conventions section covers framework, assertions, naming, isolation, and drift detection but says nothing about in-file pattern reuse, and go.md TC-006 encourages table-driven tests without instructing agents to extend existing tables rather than reimplement equivalent logic in standalone test functions — the exact gap that produced a medium DRY/code-organization finding and a fix cycle on PR #594. Project-specific Go rules also have a second designated home beyond AGENTS.md: the empty .opencode/uf/packs/go-custom.md Custom Rules section (CR-NNN prefix) loads during Go-pack implementation and review, while AGENTS.md stays in every agent's base context — placement between the two is an implementation decision to surface, not a validity blocker.

## issue-triage-20261102T043515-jay-flowers

Cobra RunE plus an unset root SilenceUsage reliably reproduces "usage printed after runtime failure": Execute() prints the error and UsageString whenever RunE returns a non-nil error and SilenceUsage is false. Fast triage verification: grep the repo for SilenceUsage (zero matches confirms the root-cause claim) and confirm the failing path returns its error through RunE (in unbound-force, internal/doctor/doctor.go returns "N check(s) failed" and newDoctorCmd uses RunE, while cmd/unbound-force/main.go:22-26 sets only Use/Short/Version on the root). Fix-design nuance for assessing verification plans: a root-level SilenceUsage:true also suppresses usage for flag-parse errors, so a complete regression plan asserts both boundaries — no "Usage:" in stderr on runtime failure, and "Usage:" preserved for --help and invalid flags — which discriminates a blanket root fix from setting cmd.SilenceUsage inside RunE. Existing test scaffolding (executing newDoctorCmd with SetOut/SetErr buffers over a tool-less t.TempDir that yields failing checks) makes such a regression test follow the repo's io.Writer-injection pattern and fail pre-fix, pass post-fix (TC-006).

## pre-flight-scope-filter-20260817T195634-jay-flowers

When reviewing scope mapping tables that map tools to file extensions, reviewers consistently found three categories of issues across both spec and code review phases: (1) phantom tool entries — tools listed in the scope table that are not detected by the tool detection phase as standalone tools (e.g., go vet and go build are CI-discovered commands, not Phase 2 detected tools), (2) asymmetric dependency file coverage — Go tools mapping go.mod/go.sum but Python tools not mapping pyproject.toml/requirements.txt, and (3) inconsistent scope breadth within the same ecosystem — golangci-lint scoped narrower than go test/go vet despite operating on the same ecosystem. All three issues were caught independently by 4-6 of 9 reviewers, validating the multi-reviewer approach for data model consistency checking.

## review-dispatch-20261031T003537-jay-flowers

Spec-scenario to test-lock traceability: the forward-aggregate-correlation-id change (issue #872; reviewed 2026-10-30) locked every RD-CF-001 scenario (four behavioral cross-session tests at .opencode/test/dispatch-review-runs.test.ts:826-1026 plus two Go phrase-contract locks in internal/scaffold/command_contract_test.go), RD-CF-003 (registration-surface schema lock, .opencode/test/registration-surface.test.ts:223-289), and RD-CF-002's mirror-identity scenario (pre-existing scaffold drift tests) — but RD-CF-002's 'Description carries forwarding guidance' scenario shipped with no lock. Root cause: design D7 enumerated locks by mechanism (suite / schema lock / phrase contracts / label refresh) rather than by scenario, so one scenario fell through every lock's scope. The sentence is deletable from both the plugin source and its scaffold mirror with every test green: drift tests prove only mirror==source, the registration-surface loop checks only typeof description === 'string', and the phrase contracts read command files. The codebase already had the fix pattern — tool-description content locks via expect(toolDef.description).toContain(...): dispatch-review-runs.test.ts:186, dispatch-agent-run.test.ts:1211, sibling-evidence.test.ts:218, invoke-agent.test.ts:507. Pattern: when a change ships a spec delta, enumerate every scenario per requirement and map each to a concrete lock (or a recorded, justified exemption) before declaring the test strategy complete; tool-surface prose contracts close with a one-line toContain on the registered description.

## scaffold-pin-tests-20261025T124632-jay-flowers

PR 815 (unleash-build-test-fix-loop) recurred the per-wiring-site pin gap after it was codified in learning test-quality-20261024T160650: the build/test fix loop was wired at two Step 5 sites of uf.unleash.md (quick-tier pre-flight gate :781, phase checkpoint :1170) but pinned with a single span-level strings.Contains on the shared lowercase phrase. The capitalized loop-block header (:879, "**Build/test fix loop**") dodged the pin, the phase-checkpoint wiring and its green-supersession instruction went unguarded, and the new prompt-only uf_delegate_command loop call site lacked the prescribed delegation-shape subtest. Mechanical derivation closes the class at authoring and review time: grep the changed command asset for the feature phrase — each occurrence site requires one distinct pin phrase unique to that site — and each new prompt-only uf_delegate_command call site requires a loop-scoped delegation-shape subtest (precedent scaffold_test.go:430-444). Run the grep before approving any pin subtest whose name or comment names multiple gates or call sites.

## scaffold-pin-tests-20261025T131744-jay-flowers

When implementing the loop-scoped delegation-shape pin for a new prompt-only uf_delegate_command call site (pattern per scaffold-pin-tests-20261025T124632; precedent subtest "code-review fix loop delegates through uf_delegate_command" at scaffold_test.go:430-444), assert command_path absence in colon form — "command_path:" — never as the bare token. The Step 5 build/test fix-loop template's delegation block is introduced by omit-instruction prose ("prompt-only (omit `command_path` and `checkpoint_step`; ...)") that contains the bare token, so a bare-token absence assertion fails against the correct template; the colon form matches only the parameter-label shape and passes. The same applies to checkpoint_step if pinned. The Step 6 precedent pin asserts the colon form for exactly this reason.

## scaffold-pin-tests-20261025T131746-jay-flowers

Loop-scoped delegation-shape pins for prompt-only uf_delegate_command templates must assert command_path absence in the colon-suffixed parameter form ("command_path:"), never the bare token: compliant fix-loop prose legitimately contains the bare token (uf.unleash.md Step 5 instructs "omit `command_path` and `checkpoint_step`"). Before citing regression modes for a new call site, derive them from span containment: a block nested inside a step-wide pinned span (the Step 5 build/test fix loop sits inside the implementStep span) inherits that span's colon-form "command_path:" guard (scaffold_test.go:486), so the genuinely unguarded modes are task_classification-strip (no presence pin for that parameter exists anywhere in scaffold_test.go) and call-drop (masked by sibling templates sharing the uf_delegate_command/prompt: tokens). In PR 815 feedback item 7, the reviewer cited three modes; two were real and the command_path-addition mode was already incidentally guarded by span containment.

## scaffold-pin-tests-20261025T133549-jay-flowers

Scoping a span-global negative pin removes fragility and removes coverage in the same edit. PR 815 feedback items 7 and 9 converge on one rule: the Step 5 build/test fix loop, nested inside the implementStep span, inherited the span-global "command_path:"-absent guard (scaffold_test.go:486) as its only command_path protection; narrowing that negative to the per-task delegation block (item 9's fix) silently unguards the nested fix-loop call site unless the dedicated loop-scoped delegation-shape pin (item 7's fix, rule in learning scaffold-pins-20261025T131742) lands in the same change. Ship the two scopings together — a scoping fix that drops a nested call site's incidental span coverage is a coverage regression dressed as a robustness fix. Attribution note: before describing a diff as introducing a pinned token into a span, census the token at base — PR 815's punctuation dependence pre-dated the diff (base uf.unleash.md:890 already carried a bare `command_path` mention inside the Step 5 span); the diff deepened the coupling with a second mention (head ~:889 omit-instruction) rather than creating it. Review recipe for any diff that adds a mention of a negatively-pinned token: (1) grep the token inside the extracted span at both base and head, (2) re-scope every affected negative to its own call-site block, (3) add a dedicated delegation-shape pin for any nested call site that was relying on the incidental span coverage.

## scaffold-pin-tests-20261025T133552-jay-flowers

When adding prose to a scaffolded command template that names a tool parameter (e.g., uf.unleash.md Step 5's fix-loop instruction "prompt-only (omit `command_path` and `checkpoint_step`; ...)"), audit the pin suite for negative assertions watching that token before the prose lands: the new mention sits inside every between() span that encloses it, and a span-global colon-form negative ("command_path:" absent over the whole Step 5 span, scaffold_test.go:486) then passes only by punctuation accident — the assertion-side rules (learnings scaffold-pin-tests-20261025T131744, test-quality-20261025T131750) seen from the authoring side. Resolve the coupling pin-side, not prose-side: land the call-site-scoped delegation-shape subtest for the new call site in the same diff (precedent scaffold_test.go:430-444, "code-review fix loop delegates through uf_delegate_command") so each negative assertion is attributed to its own call-site span and the step-span negative no longer polices prose it was never meant to guard.

## scaffold-pin-tests-20261025T145327-jay-flowers

Line wrapping silently defeats strings.Contains pins: a phrase split across a command file's 72-character wrap matches zero occurrences even though the wrapped text visually "contains" it. In PR 815 round 3, the pin subtest "fix loop iteration budget survives resume" pinned "total across sessions", which occurs twice in uf.unleash.md's Step 5 — but only the exhaustion-rule occurrence (line 950) is contiguous; the resume paragraph's occurrence (lines 962-963, "total across" / "sessions") is split by the line break, so deleting the entire resume paragraph fails no assertion and the durability mechanism the subtest is named for is unpinned. The same subtest's other phrase, "iteration: [fix-loop iterations", occurs at two wiring sites (quick gate line 801, phase checkpoint line 1180), making each site individually deletable. Recipe: when auditing or writing a pin, count occurrences with single-line grep (not visual reading of wrapped text); for every wiring site the pin claims to cover, confirm at least one contiguous single-line occurrence unique to that site. If a candidate phrase wraps at any site, choose a shorter phrase that fits on one line (e.g. "never 3 more per resume") or reword the command so each site carries a unique single-line marker, as the per-gate loop-entry phrases "(above)" / "(defined below the...)" / "(defined in Step 5)" do.

## scaffold-pin-tests-20261025T145334-jay-flowers

Checkpoint-data field pins need the same per-site census as wiring-phrase pins: when two checkpoint templates in one step record the same field (PR 815 head: quick-gate data.iteration at uf.unleash.md:801 and phase-checkpoint iteration at :1180), a shared-prefix pin like "iteration: [fix-loop iterations" matches both, so deleting either site's field alone keeps the suite green — the per-site rule codified for wiring phrases (test-quality-20261024T160650, scaffold-pin-tests-20261025T124632) recurs silently in the checkpoint-data class. Derive per-site phrases from the templates' differing continuation text ("iterations used, 0" vs "iterations used so far"), and pin budget-semantics sentences ("never 3 more per resume", "read it back on resume", "on resume means the loop re-enters") as their own wiring sites. Census with a phrase-aware grep, not eyeball: the same sentence newline-broken across wrapped lines ("total across / sessions", uf.unleash.md:962-963) silently dodges a contiguous-phrase pin.

## scaffold-pin-tests-20261025T145340-jay-flowers

Applying the per-region negative-scoping remedy (learning test-quality-20261025T133555: "one negative per delegation region") requires re-running the call-site census first. When the whole-span command_path: negative in scaffold_test.go was narrowed to the per-task block (PR 815 head), the quick-tier whole-change delegation (uf.unleash.md:757-772) — one of Step 5's three prompt-only uf_delegate_command call shapes, and the site issue #787 had already missed — lost its only command_path: guard, because the narrowing comment justified re-guarding only the fix-loop site. Rule: before narrowing any span-level negative, grep the old span for every call site of the guarded tool and confirm each site is either inside a new narrowed span or covered by a dedicated pin; write the census into the narrowing comment so the enumeration is auditable.

## scaffold-pin-tests-20261025T171526-jay-flowers

Pin suites for a new multi-gate loop feature reliably cover the entry half of the contract (gate-entry wiring phrases, delegation shapes, budget store keys) because those are what the tasks enumerate first; the exit half routinely ships unpinned: the fail-closed/fallback classification rule, each gate's exhaustion-exit sentence, the green-supersession sentence at the checkpoint recording site, and summary restatements in the Guardrails exit list. Audit procedure: after drafting the pin tables, extract every sentence the diff adds to the command asset and sort it into entry / body / exit / summary; any sentence that changes gate behavior on deletion needs one contiguous phrase unique to its site. Two traps observed on PR 815 iteration 3: (1) a bare-word pin like "superseding" is site-ambiguous when the loop block restates the gate sites' semantics -- deleting the recording-site sentence still passes the pin; (2) spans that terminate at "## Guardrails" leave the guardrails section itself uncovered, so exit-list edits shipped in the same diff have zero coverage.

## scaffold-pins-20261025T131742-jay-flowers

Unbound Force scaffold pin suite rule: every prompt-only uf_delegate_command call site added to a scaffolded command template (.opencode/commands/*.md and its byte-identical mirror under internal/scaffold/assets/) must ship with a matching delegation-shape pin subtest in internal/scaffold/scaffold_test.go — a call-site-specific span (between() delimited by the template's own headings) asserting "uf_delegate_command" present, "prompt:" present, "command_path:" absent, "via the Task tool" absent. Precedent: "code-review fix loop delegates through uf_delegate_command" and "step 5 implement delegates through uf_delegate_command". Gate-wiring and loop-cap pins are not a substitute: span-level pins over a whole step are satisfied by any other delegation in that step, so a call-site-specific regression (dropped delegation, stripped task_classification) passes the suite. determinism pack DE-008 makes the delegation parameter contract governance-relevant; the plugin enforces it fail-closed at runtime, but only the pin protects the command template's instruction against drift. Verified on PR 815: the Step 5 build/test fix loop shipped with gate-wiring pins but without its delegation-shape pin.

## schema-contracts-20261102T051816-jay-flowers

Contract-drift pattern in unbound-force: the artifact envelope contract exists in four places — specs/009-shared-data-model (User Story 1, Scenario 4 required-fields list), schemas/envelope/README.md (Required Fields table), schemas/envelope/v1.0.0.schema.json (required array), and the Go writer internal/artifacts/artifacts.go. When a schema-required field carries `json:"...,omitempty"` and the convenience write path passes nil (WriteArtifact → WriteArtifactWithContext(..., nil)), every envelope from that path omits the key and silently fails validation against the project's own schema (issue #557). Fast triage verification: read the schema's required array, the struct tag, and the convenience wrapper's nil-default in one pass. Fix-direction guard: prefer realigning the writer (always emit the field) over weakening the schema's required list — the required list is spec-mandated (Spec 009) and `context` carries the Constitution Principle III "against what input" provenance (branch, commit, backlog_item_id).

## schema-contracts-20261102T051817-jay-flowers

Schema-contract drift pattern (unbound-force issue #557): the artifact envelope contract was defined twice — the writer struct internal/artifacts.Envelope (Context tagged `json:"context,omitempty"`, with WriteArtifact forwarding nil) and the schema-generator struct internal/schemas.EnvelopeSchema (non-pointer ContextSchema field, emitted as required in schemas/envelope/v1.0.0.schema.json). The conformance suite validated only hand-crafted sample envelopes (which included a context object), never envelopes produced by the real writer, so WriteArtifact(nil) output omitted the `context` key and violated the schema with every test green. Two generalizable rules: (1) a versioned contract should have a single source of truth for field required-ness — parallel struct definitions drift silently; (2) schema conformance tests should round-trip actual producer output through the validator, not curated fixtures.

## spec-decomposition-20261017T124833-jay-flowers

When a spec change introduces a MUST requirement that enumerates call sites (e.g., "/uf.unleash MUST perform agent delegation — Steps 2 (plan), 3 (tasks), per-task implement delegation, and Step 6 code-fix iterations — through uf_delegate_command"), decompose one task per enumerated site and pin each site's routing in a contract test. In PR #745 (unleash-deterministic-tools), the fourth enumerated site — the Step 8 code-fix loop — was never migrated: tasks 2.3 and 5.2 covered the first three sites, and TestUnleashCommand_ToolRoutingContracts pinned routing for Steps 2/3/5 but not the fix loop, so the miss was invisible to the test suite while the spec delta carried a MUST the command violated. The last item in an enumerated list is the one most likely to be untasked. Reviewers should verify each enumerated site directly in the deployed artifact (e.g., grep for the forbidden alternative "Task tool" alongside the mandated tool) rather than trusting task checkmarks alone.

## spec-traceability-20261104T145213-jay-flowers

When an OpenSpec delta adds MUST prose or THEN/AND clauses mandating exact user-visible message content (error text, guidance phrasing), verify at authoring and review time that a test pins that content: grep the mandated distinctive token across the test suite — zero matches means the requirement has no enforcement path and will silently regress on refactor. Concrete case (PR 949, unbound-force/unbound-force): the build-review-prompts FR-011 delta mandated that the diff_not_found message quote the path and say to copy it exactly rather than retype it; production emitted the guidance (review-dispatch/index.ts diffPathFailure, shared by build_review_prompts and read_diff_chunk) but grep for "retype" across .opencode/test returned zero matches — build-review-prompts.test.ts asserted only the error code, and read-diff-chunk.test.ts asserted the code and path quoting but not the guidance. Corollary to meta-prompt pack MP-003: a scenario whose THEN-clause no test executes is a scenario that cannot fail.

## test-architecture-20261028T202245-jay-flowers

Two coexisting precedents govern regression protection for instruction-artifact (command markdown) content in unbound-force, and they protect different things. Drift-parity tests (TestEmbeddedAssets_MatchSource, TestAssetPaths_MatchExpected) verify equality between the canonical .opencode/ copy and the internal/scaffold/assets/ mirror — not the presence of required content in either. Symmetric degradation (a future edit dropping guardrail or convention text from BOTH copies) passes every parity, registration, and count test. The stronger precedent lives in the same test file: TestSpecReviewPerFindingGateContracts and TestUnleashCommand_ToolRoutingContracts pin site-unique phrases in command markdown (session-resume guards, severity rules, delegation call shapes) with the stated design "Each phrase is site-unique so deleting one wiring fails this subtest"; TestDeterminismPack_DE008SpawnToolParameters and TestDivisorGuard_DelegationDisciplineSpawnParameters extend the pattern to agent and pack files. Meanwhile address-feedback-compression-guards shipped guard content with drift-parity + manual validation only, so both paths are sanctioned. Reviewer check: when a change introduces a command whose guardrails bound destructive git operations (e.g., force-push history rewrite in port-uf-rebase-pr), evaluate whether the pin precedent should apply — assert the load-bearing phrases (protect-block delimiters, session-resume guard, validation regex, force-with-lease-never-force, never-push-base) in the introducing change, because parity tests cannot detect symmetric content loss on safety-critical instruction text.

## test-coverage-20261025T183506-jay-flowers

When converting a silent no-op (nil return) into a visible result, states that were previously observationally identical become distinct — and tests usually pin only the side the change touched. In fix-init-speckit-sentinel, "sentinel exists + binary found" became a visible "already configured" subToolResult while "sentinel exists + binary missing" (LookPath gate) stayed result-less. The combined missing-binary case is the only test that can discriminate a gate-ordering regression (sentinel check moved ahead of the LookPath gate would report "already configured" for an absent tool), yet it was codified as a MUST scenario (FR-019 scenario 2) without a pinning test. When a change alters the observable boundary of a branch, enumerate the adjacent no-result gates upstream of that branch and pin the combined scenarios (gate triggered + branch state present), not just the branch you changed.

## test-fixtures-20261031T145549-jay-flowers

When a test builds a fixture by appending bytes to a tool-deployed file, the fixture's validity (e.g., YAML well-formedness of an appended list item) can depend on an unpinned property of the deployed artifact — such as a trailing newline — that no test asserts. Disposition and byte-identity assertions stay green even if that property regresses, so the fixture silently stops modeling the realistic scenario the spec describes while the test comment keeps claiming validity. Guard the precondition at the append site (e.g., bytes.HasSuffix(seeded, []byte("\n")) with t.Fatalf before appending) or drop the well-formedness claim from the comment. Observed in TestRun_ReviewerCapabilitiesPreservedOnRerun (internal/scaffold/scaffold_test.go), which appends a reviewers entry to the deployed .uf/reviewer-capabilities.yaml.

## test-maintainability-20261031T003533-jay-flowers

When a test suite pins file:line references to prose command files inside test names or comments (golden-output-shape.test.ts's site labels), nothing validates those labels against the files they reference, and they drift silently: every edit to a labeled file shifts labels below it, and prior changes leave labels stale that no current edit touches. Verified instance (forward-aggregate-correlation-id review, unbound-force, 2026-10-30): the change's edits to uf.unleash.md start at line 680, yet the pre-refresh golden labels still pointed get_progress at uf.unleash.md:55 and uf_unleash_branch_gate at :81 (actual locations :87 and :114 — stale from earlier changes); the label-refresh task re-derived every label from current file contents, fixing pre-existing staleness as a side effect. Rule: when any edit touches a file referenced by golden labels, re-derive all of that file's labels from current contents rather than applying only the current edit's delta — and note that a green suite does not imply label accuracy, because the tests assert call shapes, not the line numbers in their own titles.

## test-quality-20261024T160650-jay-flowers

Pin tests that guard command-prose contracts via strings.Contains on between()-extracted spans verify phrase presence, not per-site wiring. A generic feature-phrase Contains is satisfied by any single wiring site, and case or hyphenation variants (a capitalized "**Feature**" header, a hyphenated "feature-call" in a contract enumeration) silently dodge a lowercase pin. When pinning a feature wired into multiple gates or steps, enumerate one distinct phrase from each wiring site in the parameter table — the span machinery in internal/scaffold/scaffold_test.go states its purpose as proving "the tool is invoked by its consuming step, not merely mentioned elsewhere in the command". New prompt-only uf_delegate_command call sites need a dedicated delegation-shape subtest (precedent: "code-review fix loop delegates through uf_delegate_command", scaffold_test.go:430-444, pinning uf_delegate_command, "prompt:", "task_classification:", and the absence of "command_path:"), because step-span-level delegation pins are already satisfied by per-task delegations and cannot detect loop-specific regressions. Negative Contains pins ("command_path:" must not appear) also become punctuation-dependent once prose mentions the token to instruct its omission — scope such negatives to a dedicated loop span rather than the whole step.

## test-quality-20261025T124634-jay-flowers

Second instance of the span-pin phrase-presence trap (PR 815, build/test fix loop): a feature wired into three gates — quick-tier pre-flight (uf.unleash.md ~782), per-phase checkpoint (~1170), and the Step 6 soft gate (~1235, covered by the separate codeReviewStep span) — was pinned with one generic feature-phrase Contains plus a parameter table holding only quick-tier and loop-block phrases, leaving the phase-checkpoint wiring (green-supersession and resume re-entry semantics) undetectable by regression. Audit procedure for pin depth: for each wiring site of the pinned feature, delete that site's text (mentally or in a scratch copy) and confirm at least one assertion fails; if none fails, the site is unpinned. Parenthetical qualifiers that naturally distinguish wiring sites — 'run the build/test fix loop (above)' vs '(defined below the classification contract in this step)' vs '(defined in Step 5)' — make serviceable per-site pins without rewording the command template; hyphenated ('fix-loop') and capitalized ('Build/test fix loop') variants do not match a lowercase strings.Contains pin and provide no coverage.

## test-quality-20261025T124637-jay-flowers

Recurrence of the span-pin site-ambiguity trap (PR 815; extends learning/test-quality-20261024T160650-jay-flowers): the subtest 'blocking gates run the build/test fix loop before exiting' pinned the bare phrase 'build/test fix loop' over the Step 5 span while the feature is wired at two gates inside that span (quick-tier pre-flight ~uf.unleash.md:781, phase checkpoint ~:1170) — deleting the phase-checkpoint wiring, including the new checkpoint green-supersession semantics, leaves the suite green. Pre-flight check that prevents this: before adding a span pin, count case-sensitive occurrences of the exact pinned phrase inside the extracted span (grep the phrase against the command file and map hits to the span boundaries). If the count is greater than 1, the pin is site-ambiguous — replace it with one distinct phrase per wiring site. Ready-made anchors are the template's distinguishing parentheticals: 'build/test fix loop (defined below' for the quick gate, 'build/test fix loop (above)' for the phase checkpoint, 'build/test fix loop (defined in Step 5)' for Step 6. Nearby non-matches also matter: the capitalized loop-definition header ('Build/test fix loop') and hyphenated line-split mentions ('build/test fix-loop call') silently dodge a lowercase pin, so grepping the exact pinned string is the only reliable census.

## test-quality-20261025T131750-jay-flowers

Refinement to the delegation-shape pin pattern (learnings test-quality-20261024T160650, scaffold-pin-tests-20261025T124632): step-span pins in internal/scaffold/scaffold_test.go behave differently by assertion kind, and drift-mode audits must check each kind separately. Positive span pins (uf_delegate_command / "prompt:" present over the whole Step 5 span) are satisfied by ANY sibling call site — a dropped loop-specific delegation escapes undetected. Negative span pins ("command_path:" absent over the whole Step 5 span, scaffold_test.go:486-488) are span-GLOBAL: a template-notation command_path: addition to any call site in the step fails the suite, but the error message misattributes the failure to per-task delegation, and colon-less prose drift (e.g. "pass command_path when a repo command applies") escapes because the pin is punctuation-dependent. Only a loop-scoped span (precedent scaffold_test.go:430-444) attributes failures to the correct call site and supports precise positive-plus-negative delegation-shape assertions including task_classification:, which no other pin in the file covers.

## test-quality-20261025T133555-jay-flowers

When a command template gains a new subsection inside an existing pin's between() span and that subsection legitimately mentions a pinned token (e.g., a prompt-only delegation's omit-instruction naming `command_path`), a whole-step negative substring pin becomes punctuation-dependent: it passes only while the mention lacks the pin's suffix (the colon in "command_path:"), and any later rewording trips it with an error misattributed to the wrong delegation. Remedy: scope each negative assertion to the subsection it guards via a dedicated between() span — the pattern scaffold_test.go:430-444 already uses for the Step 6 code-review fix loop (between "enter the fix loop" and the INCONCLUSIVE-or-UNAVAILABLE bullet; its own template legitimately carries a bare `command_path` mention at uf.unleash.md base line 1315 inside that correctly-attributed span) — keeping one negative per delegation region so failure attribution stays correct. Observed on PR 815: the build/test fix-loop block (head uf.unleash.md:879-943) inserted "omit `command_path` and `checkpoint_step`" into the implementStep span guarded by the whole-span negative at scaffold_test.go:486.

## test-quality-20261025T185044-jay-flowers

Pin coverage must be mapped per spec-scenario step, not per paragraph or per gate. In the build/test fix-loop pin suite, the THEN outcomes (budget persistence, exit wiring) were pinned while the sole WHEN wiring instruction -- the resume re-entry rule ("the loop re-enters on a failed verdict") -- matched no pinned phrase; deleting it left the suite green. Two mechanical causes: (1) coverage partitioned by call-site scope (store-site, exit-site) leaves instructions that fall between scopes unpinned; (2) line-wrapped restatements ("never enter the\nloop.") dodge substring pins, so a phrase pinned once can be satisfied by an earlier unwrapped occurrence while a wrapped restatement of the same rule goes unpinned. When auditing pin suites: enumerate each scenario's WHEN and THEN steps, grep the test file for a site-unique phrase from each, and check whether any pinned phrase has multiple command-file occurrences (a wrapped or restated twin may be dodging it).

## test-quality-20261029T152228-jay-flowers

Extracting a shared input-assembly helper (e.g. deriveRunTimeoutMs for per-run timeouts) closes formula drift between tool paths but not argument-wiring drift: each path still independently chooses what to feed the helper, so each path needs its own test pinning its per-path arguments against a non-default configuration. When a path's every test runs against fixtures equal to the code defaults (scratch matrix 600 s == DEFAULT_LIMITS), wired and hardcoded values are indistinguishable — a hardcoded-defaults regression passes silently (redispatch per-run timeout: only the dispatch path had a 1200 s non-default test; redispatch had none, so the RD-FR-029 configured-limit scenario went unverified). Verification technique for paired review feedback (extraction + per-path pin): verify both halves independently — grep the path's test suite for the config token (per_run_timeout_tiers in dispatch-recovery.test.ts → zero matches) to detect a missing pin.

## test-quality-20261029T155631-jay-flowers

Dual-sourced derivation inputs need a divergent-values pin. When a pure function's input can be sourced from an invocation argument OR a config object whose defaults are identical (dispatch max_parallel_runs: the invocation input field and the matrix limits field both default to 4), tests at the default value are consistent with every plausible wiring because provenance records only the value actually fed in. Extend the non-default-config pin rule to any argument with a same-named, same-defaulted twin in scope at the call site: one test with the sources diverging (e.g. input 2 vs matrix cap 4) pins the sourcing — asserting both the provenance record and the downstream multiplier (1.15 vs 1.45).

