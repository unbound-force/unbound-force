---
tier: draft
compiled_at: 2026-12-14T09:52:51Z
compiled_by: dewey-distill-auto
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
  - council-evals-20261210T180603-jay-flowers
  - delegation-timeouts-20261115T223324-jay-flowers
  - review-dispatch-20261102T043646-jay-flowers
  - review-dispatch-20261116T022408-jay-flowers
  - review-dispatch-20261125T182608-jay-flowers
  - review-posting-20261108T231622-jay-flowers
topic: review-council
synthesis_model: gpt-6.2-sol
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

An uncommitted-local diff shows only uncommitted lines, so read the working-tree file before reporting a documentation gap when the review context says the substantive text was already committed; in replicator-version-floor round 2, only the docs-issue references appeared in the diff, while the full CHANGELOG entry and required upgrade path were already in HEAD [documentation-20261027T190739-jay-flowers].

Durable checkpoints also let a review resume mid-pipeline: extend-fetch-pr-review-context resumed at Divisor dispatch using checkpoint and council progress files without repeating pre-flight, gaze, or context gathering [extend-fetch-pr-review-context-20261030T010536-jay-flowers].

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

Convention packs have two distinct consumers: `build_review_prompts` auto-discovers every pack under `.opencode/uf/packs/*.md` for dispatched reviewer children, while command executors load packs for prose they compose themselves; dispatch-side injection does not reach that prose [convention-packs-20261102T031527-jay-flowers]. The council command retains review-voice loading for GitHub prose, not a general pack ladder; `uf.review-pr.md` still carries a full manual ladder, and review-pr, review-council, and triage-issue all load review-voice context for executor-authored prose [convention-packs-20261102T031527-jay-flowers]. Before adding `list_convention_packs` or removing ladders, inventory and classify all consumers, including cobalt-crush, agent-brief, and address-feedback, and update the byte-identical scaffold mirrors for any command changes [convention-packs-20261102T031527-jay-flowers].

#### Persona Scope and Coverage Attestation

The manifest prompt’s “every file is in scope” applies within each persona’s own scope: the `divisor-linguist` Code Review Mode path table covers Markdown instructions in `.opencode/agents`, `.opencode/commands`, `.opencode/skills`, and `.opencode/uf/packs`, plus `AGENTS.md` and the `internal/scaffold/assets/opencode/**/*.md` mirrors [review-dispatch-20261125T182608-jay-flowers]. A PR touching only TypeScript under `.opencode/lib`, `.opencode/plugins`, or `.opencode/test`, Go source, `CHANGELOG.md`, and `openspec/changes/**` has no in-scope files for that persona; OpenSpec `tasks.md` and `proposal.md` are spec artifacts, not instruction files [review-dispatch-20261125T182608-jay-flowers]. When the manifest confirms zero in-scope files, skip the instruction linter and spot-retrieve diff chunks only to verify manifest fidelity and classify instruction-adjacent files; an empty pre-flight advisory alone is not sufficient, since it also occurs when the checkout is at base and the PR head is not checked out [review-dispatch-20261125T182608-jay-flowers]. Submit an explicit empty findings array and still emit the **Files Reviewed** attestation to avoid `empty_coverage_attestation` [review-dispatch-20261125T182608-jay-flowers].

#### Partial Panels and Provider Failures

A failed reviewer is non-voting: consolidation excludes its findings and lesson proposals, and the protocol can still produce a valid verdict with at least one successful structured assessment [adversary-provider-failure-20261029T061539-jay-flowers, opsx-replicator-version-floor-20261027T190856-jay-flowers]. Repeated instant, retryable `child_prompt_failed` errors with no usage while the other reviewers succeed are a provider-availability signal, not by themselves evidence of a defective prompt or plan; replicator-version-floor and uf-fix-ci both consolidated despite recurring Adversary failures [review-dispatch-20261026T182053-jay-flowers, opsx-replicator-version-floor-20261027T190856-jay-flowers, adversary-provider-failure-20261029T061539-jay-flowers]. The heavy-tier route also failed persistently during forward-aggregate-correlation-id while the standard-tier route worked, and both code reviews consolidated with four successful assessments [review-dispatch-20261031T003607-jay-flowers].

Check the artifact’s `runs[]` before retrying: port-uf-rebase-pr excluded the failed Adversary under RD-FR-025 and still produced APPROVE WITH ADVISORIES with six non-blocking advisories [review-dispatch-20261028T202831-jay-flowers]. Do not halt, invent a replacement review, or rerun the entire panel just to restore attendance; if Adversary coverage is essential, use `redispatch_failed_runs` with the dispatch’s `correlation_id` from a fresh parent session to target only the failed runs [adversary-provider-failure-20261029T061539-jay-flowers, opsx-replicator-version-floor-20261027T190856-jay-flowers, review-dispatch-20261031T183150-jay-flowers]. A targeted retry can confirm persistence; if the same immediate failure repeats, stop spending retries, consolidate the successful assessments, and record the reduced panel in the checkpoint for final disclosure [review-dispatch-20261026T182053-jay-flowers, review-dispatch-20261031T003607-jay-flowers].

#### Dispatch Identity and Recovery

Historically, a second dispatch in the same conversation reused the first correlation and could mix or overwrite earlier runs while retaining first-call-only metadata; successful individual assessments could therefore still yield INCONCLUSIVE with both “artifact commit must equal the immutable reviewed head SHA” and “run has no included plan entry” [review-dispatch-20261012T235630-jay-flowers, review-dispatch-20261015T234424-jay-flowers, review-dispatch-20261019T182401-jay-flowers, review-dispatch-20261020T165720-jay-flowers, review-dispatch-20261102T013536-jay-flowers]. The same identity defect surfaced in per-item feedback as deterministic failures on items after the first, sometimes recorded as `session_architecture_constraint` in workflow state; inspect session scoping before blaming the individual items [review-dispatch-20261102T013538-jay-flowers, review-dispatch-20261102T014953-jay-flowers].

The #760 failure is remediated at HEAD: recovery design D5 replaces `session-metadata.json` whenever metadata is supplied, and correlation-release design D1 (#794) mints a fresh correlation per `dispatch_review_runs` invocation and repoints the session map after validation and before session-creating side effects [review-dispatch-20261102T013534-jay-flowers, review-dispatch-20261102T013536-jay-flowers, review-dispatch-20261102T013541-jay-flowers]. Direct `dispatch_agent_run` calls still share a parent-session correlation by design, with metadata refreshed whenever supplied [review-dispatch-20261102T013541-jay-flowers]. Do not apply the old manual metadata rewrite to current state; verify issue mechanics against HEAD before queueing work or using a historical workaround [review-dispatch-20261102T013534-jay-flowers, review-dispatch-20261102T013536-jay-flowers]. For a stranded dispatch with a known correlation, recover from a fresh session by calling `consolidate_dispatch` with the explicit `correlation_id` and provenance; on an artifact collision the finalizer writes under a fresh UUID rather than overwriting the earlier artifact [review-dispatch-20261102T013538-jay-flowers].

A per-invocation ID does not help across processes unless callers forward it: #751 added explicit `correlation_id` lookup to `consolidate_dispatch` and `dispatch_status`, and #794 made `dispatch_review_runs` report the minted ID, but the in-memory `sessionCorrelationMap` remains only a same-process convenience [review-dispatch-20261030T154511-jay-flowers, review-dispatch-20261030T154513-jay-flowers, review-dispatch-20261030T154517-jay-flowers]. At #872 triage, review-pr, review-council, triage-issue, address-feedback, and unleash all omitted the ID from consolidation instructions, producing cross-process `not_found`; review-pr’s fail-closed handling turned a recoverable lookup into a hard stop [review-dispatch-20261030T154517-jay-flowers, review-dispatch-20261030T154521-jay-flowers]. Audit command markdown as well as code: capture the returned ID and forward it to subsequent lookups, keeping it scoped to each dispatch or feedback item, and explicitly scope any callers left for follow-up [review-dispatch-20261030T154511-jay-flowers, review-dispatch-20261030T154513-jay-flowers, review-dispatch-20261030T154521-jay-flowers, review-dispatch-20261102T014953-jay-flowers].

A delegated `/uf.unleash` run can falsely abort with a `context_thrash` storm when reviewer sub-sessions on tight-context models compact, as observed on opsx/heredoc-ban-escaped-and-ansic while #1125/#1117 remained unfixed [review-dispatch-20261116T022408-jay-flowers]. Recover from the orchestrator session: use `redispatch_failed_runs` to replay the original persisted prompts for cancelled or failed reviewers, then call `consolidate_dispatch` with the explicit `correlation_id` [review-dispatch-20261116T022408-jay-flowers]. Use `relay_spec_review_gate` to compute the pause state from progress state and the dispatch artifact, and record apply/override/pause decisions for a REQUEST CHANGES iteration in checkpoint `spec_review_decisions`; after apply decisions, `pending_approving_iteration` is expected and the next iteration must consolidate to APPROVE [review-dispatch-20261116T022408-jay-flowers]. The orchestrator can drive the remaining mechanical steps directly—dispatch the next iteration with a fresh correlation, verify implementation, and run code review—because orchestrator-direct `dispatch_review_runs` calls are not under the delegated-child storm detector; commit, push, and PR consent still go through pause-relay questions or the delegated `/uf.finale` child [review-dispatch-20261116T022408-jay-flowers].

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

The useful part of the August guidance is to keep moving between defined gates, rather than inventing confirmation pauses between pipeline steps [review-council-20260811T174015-jay-flowers].

In the canonical artifact, `canonicalDecision` projects APPROVE WITH ADVISORIES to `ESCALATED`, APPROVE to `APPROVED`, and REQUEST CHANGES to `CHANGES_REQUESTED`; `ESCALATED` routes advisories to the existing human PR-review gate created by `/uf.finale`, not a new mid-pipeline stop [review-dispatch-20261031T183150-jay-flowers]. Drive progression from the dispatch verdict in `operation_verdict`, `payload.verdict`, or `workflow_result`, not the canonical projection [review-dispatch-20261031T183150-jay-flowers].

Top-level `workflow_result.value` and `verdict` are vote-derived through `calculatedWorkflowValue`, shared by emission and finalizer validation, while `verdict_reason` and `advisories` retain severity-derived human context from `computeVerdict` [review-dispatch-20261102T011339-jay-flowers]. This closes the split-panel mismatch in #764: feedback with a successful zero-findings ACCEPT run finalizes ACCEPT/APPROVE, triage takes the persona majority, and zero-success panels pass through INCONCLUSIVE or UNAVAILABLE; council and test-review outputs are unchanged [review-dispatch-20261102T011339-jay-flowers].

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

On replicator-version-floor, one delegated judgment run addressed all eight findings together and brought REQUEST CHANGES to APPROVE WITH ADVISORIES with only one new LOW; the HIGH was a process gap, resolved by filing website#337 and recording the issue references, not by editing `checks.go` [opsx-replicator-version-floor-20261027T190849-jay-flowers]. When the spec promised machine-visible floor information on every outcome, the fix extended the serialized `Detail` field across all three outcome classes and pinned it with a JSON round-trip test instead of weakening the spec [opsx-replicator-version-floor-20261027T190849-jay-flowers].

Learnings committed after the last fix commit are the next round's defect-observation queue:
sort the diff's `.uf/dewey/learnings` by created_at relative to fix commits; for each learning
newer than the last fix, grep the named file for the prescribed state and file a finding when
absent; older learnings need only a spot check. A learnings-only head commit makes every diff
learning a fresh queue — disposition by owning domain via tag (uf-workflow-testing → Tester,
plugin-architecture → Architect, review-council/documentation-gate → Curator) rather than
out-of-scope findings (PR 745).

Read changed retrospective learnings before deriving novel findings: grep them for the changed functions and gates, then corroborate known advisories without reporting them again as new [code-review-20261102T133015-jay-flowers]. On init-override-stubs-gitignore-sync, the 18 learnings already documented the candidate findings, including stub-write ordering, failure-field conventions, weak test assertions, machine-dependent lookup, and the unlabelled docs issue #916 [code-review-20261102T133015-jay-flowers]. Deduplication is not discharge: when a learning prescribes a regression test, find the landed test or verify the OPEN tracker cited by the learning; raise a finding if neither exists, as with the four untracked test gaps on PR #745 [review-council-20261016T191154-jay-flowers].

An advisory on an approving verdict does not enforce its own follow-up: on PR #898 the two docs issues were verified OPEN, but the proposed tier-escalation governance tracker could not be found [review-dispatch-20261101T192329-jay-flowers]. Search for an OPEN tracker before treating a prior-verdict advisory as addressed; when future work must be tracked, have the issue filed in the same iteration or make filing an explicit blocking task rather than relying on PR-body prose [review-dispatch-20261101T192329-jay-flowers].

On idle-timeout-aborts-children-waiting-on (#1117), a human apply-all pause-relay decision after APPROVE WITH ADVISORIES landed all five advisories in one pass [delegation-timeouts-20261115T223324-jay-flowers]. For regex boundaries, put the whole equivalence class in one dedicated test even if individual cases already appear elsewhere: `selectRunningTool` accepts lengths 1 and 128, while length 129 and the empty string map to null [delegation-timeouts-20261115T223324-jay-flowers]. For the synthetic-marker and running-tool regression, put the marker and running part in different sessions of the probed subtree: the fold must substitute one session’s remembered pre-marker print while preserving the other session’s running triple in the joined fingerprint, so the test can catch print-join or prefix-filter regressions [delegation-timeouts-20261115T223324-jay-flowers]. Putting both on the same message only retests message-level collapse, where the marker wins and the running triple stays outside the fingerprint [delegation-timeouts-20261115T223324-jay-flowers].

When consented wording exceeds a recorded task line-count cap, record the actual counts and cause in the checkpoint and PR rather than trimming the approved wording or silently editing unconsented sibling files [delegation-timeouts-20261115T223324-jay-flowers]. The consented example `> /tmp/gaze-report.json` put the re-anchored `gaze.md` note at +9 against task 3.2’s +8/+8 pair cap of +16, while total instruction growth was +25 against the governing proposal cap of +30 [delegation-timeouts-20261115T223324-jay-flowers]. During re-verification, if a concurrent OpenCode host writes the gitignored `.opencode/package-lock.json` mid-`make plugin-test`, remove the stray lock and rerun as documented in `AGENTS.md`; never delete `node_modules` [delegation-timeouts-20261115T223324-jay-flowers].

### Cross-Repo Remediation

Findings whose remediation lives outside the repository — filing a constitution-mandated
tracking issue in unbound-force/website, commenting on a docs issue — cannot be cleared by
the review agent or local edits, deadlocking local no-PR councils at REQUEST CHANGES even
when code passes clean. Convergent pattern (fix-tui-git-output-leak, 2026-10-14, iterations
1→2→3: 6 findings → 3 → APPROVE WITH ADVISORIES): the parent executes the GitHub actions
exactly as each finding's remediation text specifies, records resulting URLs/issue numbers
in-repo (proposal.md Documentation Impact + CHANGELOG entry), re-runs one confirmation
iteration, and verifies clearance read-only via `gh issue view` — low-risk and unblocking.

In code-mode dispatch, invocation prohibitions override the Curator agent’s filing step: verify referenced issues read-only with `gh issue view <N> --repo <owner>/<repo> --json number,title,state,labels`, and for a missing issue return a structured finding with the full `gh issue create` command for the parent [documentation-gate-20261031T003530-jay-flowers]. Forward-aggregate-correlation-id demonstrated this split by verifying current-repo #879 and website#348 as OPEN without child-run filing [documentation-gate-20261031T003530-jay-flowers].

User-facing scaffold changes require three documentation surfaces before council review: in-PR updates to `docs/architecture.md`, `docs/configuration.md`, and `CHANGELOG.md`; a docs-labeled current-repo tracking issue; and a cross-repo website issue under the constitution, which can also track the tutorial disposition [documentation-gate-20261031T183144-jay-flowers]. Reviewer-capabilities-init-survival used #886 and website#350, with the website issue covering the three-file custom-reviewer registration tutorial [documentation-gate-20261031T183144-jay-flowers].

An explicit human curation-gate deferral is a separate resolution: carry it forward when the record names who decided, when, where, and exactly what was deferred [review-council-20261030T212241-jay-flowers]. In sibling-evidence-agent-guidance, the next Curator verified the CHANGELOG record and the tracker state instead of reopening the missing in-repo, website, and tutorial issue finding; any remaining scope notes could be non-blocking advisories [review-council-20261030T212241-jay-flowers].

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

On extend-fetch-pr-review-context, four successful reviewers produced first-round APPROVE WITH ADVISORIES with 13 non-blocking advisories [extend-fetch-pr-review-context-20261030T010536-jay-flowers]. The most important follow-ups were guarding `IS_FORK` against an empty `base_repository` on GHES, which misclassifies same-repo PRs, and back-porting the zero-checks carve-out to FR-013 so a future implementation does not regress the already-tested behavior [extend-fetch-pr-review-context-20261030T010536-jay-flowers]. The other MEDIUM theme was duplication: repeated gh availability/auth prologues and copies of `findGhArgv` instead of reuse through the shared `gh-spawn-mock` harness [extend-fetch-pr-review-context-20261030T010536-jay-flowers]. Review-dispatch-diff-manifest likewise passed with four of five reviewers and eight non-blocking MEDIUM/LOW advisories, including a duplicated `withBun` harness and missing tests for `manifest_write_failed` and mid-hunk splitting [review-dispatch-20261031T003114-jay-flowers].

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

Pre-PR council cannot machine-read the originating GitHub issue’s acceptance criteria: `/uf.unleash` records `issue_number` in its branch checkpoint and OpenSpec can carry `originating_issue`, but `/uf.finale` consumes them to emit `Closes #N` rather than thread the issue into review [review-council-20261102T043643-jay-flowers]. Review-context Protocol 2 is conditional on an explicit PR number for council, self-skips without a PR body, and treats fetch failures as advisory; the Guard checks spec goals and acceptance criteria, not the originating issue [review-council-20261102T043643-jay-flowers]. Issue #563 proposes required issue-ID threading and an intent-satisfaction check [review-council-20261102T043643-jay-flowers].

`build_review_prompts` carries `issue_content` only in triage mode, leaving spec artifacts as the sole intent source for local pre-PR code review; originating-issue acceptance criteria reach review only after PR creation via `/uf.review-pr` [review-dispatch-20261102T043646-jay-flowers].

Treat rules added to auto-discovered convention packs as user-facing governance, not exempt spec artifacts: all dispatched Divisor prompts see them, so the current-repo documentation-issue gate applies, as in #720 and #762 [issue-triage-20261102T013513-jay-flowers, issue-triage-20261102T013517-jay-flowers]. A repo-local pack such as `determinism.md` is not a scaffold asset, so that change does not trigger the cross-repo website gate [issue-triage-20261102T013517-jay-flowers]. Verify the rules against the live pack and spec delta, check for duplicate issues and existing docs, and either enumerate the live rule inventory or explicitly scope the docs to the prior rule set; if no user-facing page enumerates the rules, the CHANGELOG may be the substantive record [issue-triage-20261102T013513-jay-flowers, issue-triage-20261102T013517-jay-flowers].

#### Reviewing Dispatch Changes

- Audit every caller of a load-or-degrade helper for operator-visible handling of its status, including recovery paths: `redispatch_failed_runs` dropped the `degraded` flag from `resolveTimeoutLimits`, hiding a fallback from 1200s to 600s, and a separate restoration caller dropped the failure returned by `restorePriorRunFile` [review-dispatch-20261028T231749-jay-flowers].
- Sharing a pure formula does not prevent drift in duplicated caller wiring: on PR #860, dispatch and redispatch duplicated the input assembly for `derivePerRunTimeoutMs`; extract the invariant adapter and exercise each path with non-default configuration such as a `per_run_timeout_tiers` override [review-dispatch-20261029T133810-jay-flowers].
- When a producer makes provenance optional, update downstream validators and scaffold mirrors in lockstep: PR #898 allowed null `resolved_parent_variant` for valid host and host-resolved-advisor runs while still rejecting a missing `resolved_parent_model` [review-dispatch-20261101T215705-jay-flowers].
- Re-derive golden-test site labels from file content, not the current diff’s line offsets: on forward-aggregate-correlation-id, labels in untouched regions legitimately moved because they were already stale, hunk-adjacent labels matched their actual sites, and previously divergent labels for the same site converged [review-dispatch-20261031T003554-jay-flowers].
- For the OpenCode v2 runtime audit in #798, enumerate all `Bun.*` call sites before assuming only YAML parsing needs migration: review-dispatch also calls `Bun.spawn` for gh subprocesses, so a Node runtime affects both surfaces; existing Node-side test shims and the explicit fail-closed YAML parser are starting points for compatibility work [opencode-v2-migration-20261102T010044-jay-flowers].

#### Reviewing Posting Changes

When a change re-keys a verdict-to-event mapping, grep the command and its byte-identical scaffold mirror for every occurrence of the discriminator’s values and related terms, such as `APPROVE`, `COMMENT`, and `verdict`, and classify each hit as mapping, condition, or display [review-posting-20261108T231622-jay-flowers]. In `/uf.review-pr` PR #990, the Step 8c mapping, self-authored rule, and confirmation options were keyed to the mapped event, but Step 8a still gated stale-dismissal and CODEOWNER warnings on the original APPROVE verdict, so newly approvable advisory verdicts could post APPROVE events without those warnings [review-posting-20261108T231622-jay-flowers].

### Council Evaluations

For the weakened-no-spec-check variant in unbound-force spec 037, US2, `.eval/lib/make-profiles.py` reads the live prompts from the `divisor-*.md` agents, prepends a skip-the-spec-check notice, refuses a committed copy of the generated profile, and writes to a temporary directory that `.eval/run.sh` passes to the pinned driver as `--profiles-dir` [council-evals-20261210T180603-jay-flowers]. Under `make eval-scenarios`, `.eval/lib/check-profiles.py` checks that every profile overriding `divisor-*` reviewers names exactly the existing `divisor-*.md` agents and that every weakened reviewer carries the notice [council-evals-20261210T180603-jay-flowers]. Generate profiles from the evolving source of truth at run time and check exact coverage, so renamed or added agents cannot silently escape the intended override as they could with a committed derivation [council-evals-20261210T180603-jay-flowers].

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
