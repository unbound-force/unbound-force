---
tier: draft
compiled_at: 2026-10-25T16:44:45Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - spec-review-20260622T190439-jay-flowers
  - spec-review-20261007T185858-jay-flowers
  - review-accuracy-20261014T181315-jay-flowers
  - review-advisories-20261014T184915-jay-flowers
  - review-process-20261015T020321-jay-flowers
  - spec-review-20261015T182736-jay-flowers
  - spec-review-defense-in-depth-20261016T132702-jay-flowers
  - review-process-20261017T232054-jay-flowers
  - review-process-20261017T234714-jay-flowers
  - spec-review-20261019T022457-jay-flowers
  - spec-review-20261019T111102-jay-flowers
  - spec-review-20261019T122046-jay-flowers
  - spec-security-review-20261019T125050-jay-flowers
  - spec-review-20261019T164201-jay-flowers
  - review-technique-20261019T171719-jay-flowers
  - spec-review-20261019T223124-jay-flowers
  - spec-review-20261020T124800-jay-flowers
  - spec-review-20261022T180742-jay-flowers
  - spec-review-security-20261022T205110-jay-flowers
  - spec-review-20261022T205113-jay-flowers
  - spec-review-gates-20261022T225031-jay-flowers
  - opsx-spec-review-per-finding-gate-20261022T225039-jay-flowers
  - code-review-20261026T194936-jay-flowers
  - code-review-20261027T135925-jay-flowers
  - code-review-20261029T115041-jay-flowers
  - code-review-20261029T115913-jay-flowers
  - documentation-completeness-20261031T135827-jay-flowers
  - documentation-gate-20261027T011423-jay-flowers
  - documentation-gate-20261030T194929-jay-flowers
  - issue-triage-20261102T023725-jay-flowers
  - issue-triage-20261102T025837-jay-flowers
  - openspec-20261030T194248-jay-flowers
  - openspec-20261031T231019-jay-flowers
  - openspec-tasks-20261029T132816-jay-flowers
  - opsxspawn-subtask-classification-params-20261026T023822-jay-flowers
  - preflight-declared-output-20261103T184626-jay-flowers
  - retrospective-discipline-20261025T200958-jay-flowers
  - review-dispatch-20261019T161123-jay-flowers
  - review-dispatch-20261028T231752-jay-flowers
  - review-dispatch-20261029T134604-jay-flowers
  - review-dispatch-20261030T211012-jay-flowers
  - review-dispatch-20261031T003108-jay-flowers
  - review-dispatch-20261031T003540-jay-flowers
  - review-dispatch-20261031T025130-jay-flowers
  - review-dispatch-20261031T025137-jay-flowers
  - review-dispatch-20261031T221004-jay-flowers
  - review-dispatch-20261101T004131-jay-flowers
  - review-dispatch-20261102T011427-jay-flowers
  - review-dispatch-20261102T011839-jay-flowers
  - review-dispatch-20261102T013048-jay-flowers
  - review-dispatch-20261102T013050-jay-flowers
  - review-dispatch-20261102T014741-jay-flowers
  - review-dispatch-20261102T014744-jay-flowers
  - review-dispatch-20261102T025750-jay-flowers
  - review-dispatch-20261102T033334-jay-flowers
  - review-dispatch-20261102T035423-jay-flowers
  - review-dispatch-20261102T035428-jay-flowers
  - review-dispatch-20261102T035430-jay-flowers
  - review-dispatch-20261102T035435-jay-flowers
  - review-dispatch-20261102T043556-jay-flowers
  - review-dispatch-20261102T060902-jay-flowers
  - review-dispatch-20261102T174750-jay-flowers
  - review-dispatch-20261102T212352-jay-flowers
  - review-dispatch-20261103T164611-jay-flowers
  - review-dispatch-20261103T164617-jay-flowers
  - review-dispatch-20261104T143122-jay-flowers
  - review-dispatch-20261104T143125-jay-flowers
  - review-dispatch-20261104T143127-jay-flowers
  - review-dispatch-20261104T144148-jay-flowers
  - review-dispatch-20261104T145207-jay-flowers
  - review-dispatch-20261104T150134-jay-flowers
  - review-dispatch-20261104T155625-jay-flowers
  - review-dispatch-20261104T155628-jay-flowers
  - review-dispatch-20261104T155630-jay-flowers
  - review-fix-sweep-20261102T230747-jay-flowers
  - review-process-20261026T105136-jay-flowers
  - review-process-20261027T211139-jay-flowers
  - review-process-20261027T211146-jay-flowers
  - review-technique-20261029T155628-jay-flowers
  - review-tooling-20261030T010348-jay-flowers
  - spec-artifacts-20261104T141208-jay-flowers
  - spec-authoring-20261026T212603-jay-flowers
  - spec-authoring-20261028T142728-jay-flowers
  - spec-authoring-20261028T202231-jay-flowers
  - spec-integrity-20261104T141203-jay-flowers
  - spec-review-20261008T223721-jay-flowers
  - spec-review-20261027T011424-jay-flowers
  - spec-review-20261029T002852-jay-flowers
  - spec-review-20261029T060640-jay-flowers
  - spec-review-20261029T115909-jay-flowers
  - spec-review-20261031T135830-jay-flowers
  - spec-review-20261102T013522-jay-flowers
  - spec-review-20261102T013539-jay-flowers
  - spec-review-20261102T033337-jay-flowers
  - spec-review-20261102T151743-jay-flowers
  - spec-review-freshness-20261029T061542-jay-flowers
  - test-quality-20261029T115915-jay-flowers
topic: spec-review
---

# Spec Review

## Current State (October 2026)

### The Per-Finding Consent Gate

Spec review findings resolve through a per-finding human consent gate
(issue #777, commit eeb7d09, 2026-10-23). Every finding presents four
choices: Apply suggested fix / Override & continue / Show more context /
Pause & exit. A bulk shortcut consents to all remaining LOW/MEDIUM
fixes as ONE consented action — the usability valve without which a
15-finding review is 15 sequential questions. HIGH/CRITICAL findings
are never fixed autonomously: each needs explicit consent or a
recorded override. Session resume re-presents unresolved findings;
the iteration cap is 3 per review mode. First full-pipeline run
(2026-10-22): 15 findings — one HIGH overridden, two fixed, bulk at four.

### Iteration and Override Semantics

Overrides carry forward by same file and same root cause: a waived
subject re-reported later or in another mode (the pilot's spec-review
HIGH override re-surfaced as code-review C1/C4) resolves against the
recorded override without re-asking — define the rule before the
first override, or fresh reviewers re-report waived findings each
iteration and fix+override cycles exhaust the cap. Two iterations
per mode sufficed (spec: 15 findings -> 6 advisories; code: 8 -> 9);
record overrides in checkpoint data to survive compressions,
delegate bulk fixes in one prompt, and accept post-approval LOW
advisories as-recorded — post-approval edits invalidate approval;
remaining advisories concentrate in test-pin hardening (defer, not
block). A changed gate condition stales every surface naming the
old one: grep retired phrases repo-wide, fix live citations, pin
new fragments in drift tests.

### Delta Content Requirements

The delta is the durable record: input contracts and failure modes
MUST live in the spec delta even when design.md and tasks.md document
them — design and tasks are derivations; reviews and archive readers
diff the delta (fix-review-dispatch-recovery's fully tested
negative-input handling lived only in design/tasks). Negative-input
scenarios follow the input contract: every new tool AND every
parameter added to a pre-existing tool needs malformed / nonexistent
/ expired-state scenarios; filesystem-resolving identifiers over
ephemeral temp directories especially. PR #776's RD-FR-027 added
correlation_id to pre-existing dispatch_status and
consolidate_dispatch without the mirrored rejection scenario despite
Zod UUID validation and a test — extending args is an input-contract
change exactly like adding a tool; coverage follows the contract,
not tool novelty. Deltas must enumerate all exit paths (success,
failure, abort) and define matching rules concretely.

### Artifact-Claim Verification

Claims inside spec artifacts require re-verification:
- Payload field names against the implementation: a docs-accuracy
  change must not carry forward the text it corrects —
  fix-triage-issue-dispatch-docs nearly re-institutionalized a
  nonexistent 'reference' field its own design D2 refuted.
- "Previously:" baselines: diff a MODIFIED requirement's restated
  MUSTs against the prior change's delta (Dewey indexes them) and
  verify every file path, call-site count, and section name against
  the working tree (glob respects .gitignore, so use directory reads
  under .opencode/test/ and .specify/scripts/).
- Count claims: recount per-handler against the diff before filing
  (heterogeneity causes off-by-one); for removals, grep zero remaining.
- Reconciliation notes are not self-executing: grep every occurrence
  of a disputed value (ts-plugin-coverage-gate left two conflicting
  attributions of 94.58% in one proposal); corrected enumerations
  leave stale count adjectives elsewhere — grep or delete them.
- Terminology: verify the real pattern first (satisfies
  PluginModule, not "default function returning server()") and grep
  all artifacts in one pass; declared retrofits sweep every restating
  task, widened docs task, and constitution-verification summary.
- Learnings are the correction record, not the correction: capturing
  one neither amends an artifact nor discharges a finding — cross-
  check accepted learnings against in-flight artifacts and amend
  refuted claims before merge (PR #733); pre-PR, verify each learning
  naming a defect in this change's artifacts was fixed or explicitly
  waived. Defer-to-future holds only when out of scope (#729).

### Common Finding Classes

Spec review catches different defect classes than code review; the
most-missed delta-spec elements are error-path scenarios and
algorithm-level specificity — in one review (2026-06-22) 3 of 5
Divisor agents independently flagged missing temp-file cleanup on
user abort, 2 of 5 underspecified PR-template matching. Other
classes: preservation-contract false positives (carried values are
LOW advisories; the finding is untracked follow-up debt); defense-
in-depth layer ambiguity (which layer rejects which input class);
unanchored security MUSTs; untestable escape hatches (a bypass
parameter needs a testable invalid-use example). Mirror-pair byte
identity is provable from unified-diff blob hashes — a mismatch
proves drift despite green drift tests.

## History

- June 22: 3/5 agents flagged temp-file cleanup on abort — first
  most-missed-elements evidence (error paths, algorithm specificity).
- October 7: plugin terminology drift (satisfies PluginModule)
  caught after reaching five locations.
- October 14-17: count discipline; as-recorded advisories; the
  learning-vs-artifact gap (#729, #733); defense-in-depth; preservation contracts.
- October 19-20: field-name verification; retrofit sweeps; unanchored
  validation MUSTs; delta-carries-input-contracts (#751, PR #776).
- October 22: two-anchor review; escape-hatch testability; gate-change
  sweep; first full-pipeline run validated bulk shortcut + carry-forward.
- Policy: pre-Oct-22 auto-fix LOW/MEDIUM + HIGH/CRITICAL dead-stop
  (REMOVED) -> per-finding consent gate (issue #777, eeb7d09, Oct 23).

## code-review-20261026T194936-jay-flowers

A feature PR that commits retrospective Dewey learnings captured during its own spec/code-review cycles ships the freshest empirical evidence about the change alongside the artifacts — reviewers must cross-check every same-PR learning against the shipped text before approving. Verified on update-run-pipeline-plan (PR #839, 2026-10-26): the shipped command asserted "human gates inside delegated commands surface directly to the human" and that a paused-exit re-run "resumes from its durable state", while same-PR learnings recorded that delegated children cannot surface question-tool prompts (a whole-pipeline delegation hung at the spec-review gate and the parent had to relay it) and that the tier-routing pre-branch variants have no durable state and need the work-item description re-supplied on re-run. The learnings (stored 18:20) postdated the artifact text; nothing reconciled them, so the PR carried a protocol and its refutation together. Reviewer recipe: for each learning file added in a diff, grep the change's shipped artifacts for the mechanism the learning describes; a contradicting hit means the artifacts were not updated after the learning was captured — flag the contradiction for resolution (verify one side or fix the other) rather than treating either as stale by assumption.

## code-review-20261027T135925-jay-flowers

A review-fix correction applied to one instance of a repeated pattern must be audited against every parallel instance of that pattern in the changed surfaces — the defect class binds per call site, not per command. Verified on update-run-pipeline-plan iteration 2 (PR #839, 2026-10-27): iteration-1 finding B required the delegation timeout to be stated; the fix added "Set timeout: 1800000" to Delegation 1 (/uf.unleash) while Delegation 2 (/uf.finale) — whose commit-approval gate fires on every run, making the delegation always run to its timeout — retained the silent 600,000 ms default, even though the same PR's learning uf-workflow-20261027T133936 generalizes the rule to "every prescribed delegation." Reviewer recipe for fix-loop re-reviews: for each iteration-N finding, identify the pattern class the fix addresses, enumerate every other instance of that pattern in the diff's changed surfaces (grep the load-bearing clause, not the reviewer's fix list), and verify the fix generalized to all of them; co-shipped learnings captured during the review often state the generalized rule that a partial fix fails to meet. Complements uf-workflow-20261026T214950 (enumerating transcription sites at fix time) and address-feedback-20261026T215709 (twin-item atomic fixes): those cover authoring the fix; this covers re-reviewing its completeness.

## code-review-20261029T115041-jay-flowers

Review meta-pattern: when a PR ships its own retrospective learnings (`.uf/dewey/learnings/*.md` authored within the same change), treat them as a pre-registered gap inventory rather than noise. Cross-check each learning's 'observed in <this change>' entry against the artifacts it describes — the author has already located the known weaknesses, so the reviewer's job becomes verifying whether each self-identified gap was actually mitigated in the shipped code. Observed in PR #868 (opsx/uf-fix-ci): 3 of the Guard's 4 findings matched the PR's own learnings — spec-review-20261029T060640 flagged the design D3 baseRepository error, command-design-20261029T060637 flagged the R4 fresh-budget dead end, and command-contract-tests-20261029T060642 flagged the incomplete pin-test coverage. In each case the artifact still carried the flaw and the learning was the fastest pointer to it; the fourth finding (residual determinism deviation) was the one gap the learnings had already fully adjudicated as a documented trade-off.

## code-review-20261029T115913-jay-flowers

Retrospective learnings captured mid-change describe intermediate code states, not necessarily the shipped state. Review technique: when a diff carries both implementation and retrospective learnings from the same workflow, read each learning that names a concrete defect as a candidate finding and verify it against the final diff. On opsx/derive-per-run-timeout (2026-10-29) this surfaced two shipped defects — redispatch_failed_runs discarding resolveTimeoutLimits' degraded flag and dropping restorePriorRunFile's failed-restore branch — that the change's own learnings described in present tense. Learnings authored during a fix-loop describe the state at capture time; only the diff is the merged state.

## documentation-completeness-20261031T135827-jay-flowers

OpenSpec documentation tasks must restate the file scope of their spec-delta requirements verbatim, and spec reviewers should verify that a 'matching the documented semantics of X' scenario actually has a referent on the target page. In the reviewer-capabilities-init-survival spec review (2026-10-31), proposal.md and the scaffold-ownership spec delta both required 'symmetric seeding and survival semantics for both review-config files' in docs/architecture.md AND docs/configuration.md, but tasks.md 2.2 drifted to naming only .uf/reviewer-capabilities.yaml for configuration.md — while docs/configuration.md documents neither review-config file's survival semantics today (purpose-only table at lines 272-277, zero ownership/re-run/survive matches in the file). Executing the task as written would leave the verification scenario's 'matching the documented semantics of .uf/review-matrix.yaml' clause with no referent on that page. Rule: when a requirement mandates documentation for N files across M pages, each docs task enumerates exactly which file x page pairs it covers; before approving, grep the target page for the semantics a 'matching X' scenario presumes.

## documentation-gate-20261027T011423-jay-flowers

Documentation-gate per-file disposition records must restore the predecessor's documented shape, not just the finding that triggered them: when a spec-review finding says a docs-gate record lacks per-file dispositions, the fix must reproduce the full documented disposition-table pattern (every assessed file as a row, including explicit "No change" entries, per the #739 gate-assessment-table pattern) rather than a minimal finding-specific answer. Observed during the unleash-interactive-clarify spec review iteration 1 (2026-10-26, branch opsx/unleash-interactive-clarify): the compliant fix restored the complete per-file disposition shape from the marker-superset precedent instead of answering only the cited gap.

## documentation-gate-20261030T194929-jay-flowers

Spec-review check for documentation gates: when a spec's only documentation-gate task defers the classification to PR time ("determine whether a documentation issue is required or the <ad-hoc> exemption applies"), derive the answer at spec time from the proposal's own Impact/Behavior statement. Any recorded user-visible workflow behavior delta relative to the broken state (e.g., "cross-session consolidation becomes reliable instead of failing closed") means both documentation gates apply — the AGENTS.md repo-local docs-issue gate and the constitution's Cross-Repo Documentation website-issue gate — because their enumerated exemptions all require no user-facing behavior change, and categories like "internal-tooling" are not enumerated anywhere. The gate commitment is also independent of content-edit needs: a change whose visible surfaces (command prose, scaffold mirrors, plugin description) are updated in place still needs the CHANGELOG entry plus both tracking issues, with issue numbers recorded in the CHANGELOG entry and proposal Impact section (family precedent: fix-review-dispatch-correlation-release, a purely plugin-internal fix, recorded Docs #808 + unbound-force/website#319). A deferred classification task repeats the decision-only-task anti-pattern (learning documentation-gate-20261022T121705) at planning time; specs should commit to the artifacts or record a per-surface exemption rationale grounded in the gates' enumerated categories. Verified during the forward-aggregate-correlation-id spec review (2026-10-30, issue #872).

## issue-triage-20261102T023725-jay-flowers

Documentation-tracking issues that reference an OpenSpec change can be triaged objectively without network access by checking three repo anchors: (1) the referenced openspec/changes/<name>/ spec delta — confirm the FR range exists and its requirements match the issue's behavioral claims; (2) the affected .opencode/commands/ files — grep for the claimed behavior being present (e.g., "consolidate_dispatch exactly once") and superseded patterns being absent (e.g., --slurp, direct finalize_review_dispatch calls); (3) the MCP tool schemas in the review environment — consolidate_dispatch's dual-mode provenance contract and the kind-native workflow_result enums (triage: VALID/INVALID/NEEDS-CLARIFICATION, feedback: ACCEPT/AUTHOR-DECIDES) are directly readable from tool definitions, so tool-behavior claims in issues are checkable without reading plugin source. A final grep of docs/ for the tool name confirms whether the documentation gap is real (issue #717: consolidate_dispatch appears only in learnings review files, never in user-facing docs/usage.md or docs/architecture.md). Issue #717 passed all checks: FR-001 through FR-008 matched, all three commands carry the one-call mandate and the finalize_review_dispatch prohibition, and the docs gap is confirmed.

## issue-triage-20261102T025837-jay-flowers

When verifying documentation-issue claims against a completed OpenSpec change, cross-check tasks.md descriptions against the spec deltas and the implementation before treating a mismatch as an issue error. In the tier-gated-agent-count change, tasks.md task 2.3 records the heavy-cap security-sensitive advisory as MEDIUM severity, while spec FR-006 and the shipped review-dispatch code (advisories.push with severity: "HIGH") both specify HIGH — deliberately, per Constitution V (Security by Default), so the advisory surfaces in the verdict reason. Issue #676 correctly documented HIGH because it was verified against the spec and code. Spec FRs are the contract of record; task descriptions can carry stale values from earlier design iterations within the same change.

## openspec-20261030T194248-jay-flowers

In the unbound-force repo, an OpenSpec change that alters behavior governed by another capability's active requirement set must declare that capability in its proposal's Modified Capabilities section and ship a ## MODIFIED Requirements delta restating the affected requirement. A tool living in one plugin can be specced across several capability deltas: build_review_prompts is registered by the review-dispatch plugin but its prompt structure (11-section FR-004) and 2 MiB diff cap (FR-013) are governed by the build-review-prompts capability, and fetch_pr_review_context's warning text by fetch-pr-review-context FR-010. ADDED-only deltas in a different capability leave the merged requirement set prescribing behavior the code no longer implements. Review symptom to check: a task that narrows or reinterprets another capability's MUST (e.g. "the 2 MiB MAX_DIFF_BYTES check applies to the inline path only") with no corresponding MODIFIED delta and no capability declaration — seen in the review-dispatch-diff-manifest spec review (issue #877), where RD-FR-032/035 contradicted build-review-prompts FR-004/FR-013 and task 2.3 changed fetch-pr-review-context FR-010's pinned warning string.

## openspec-20261031T231019-jay-flowers

When a spec-review iteration amends a MUST requirement mid-flight, propagate the amendment into the task decomposition — a new MUST scenario needs both an implementation task and a test task. Adding only the test row leaves the plan of record unable to go green: the tasked test fails against the completed implementation with no open task carrying the fix. On the model-matrix-delegation iteration-3 review (2026-10-31), MM-FR-001's tracked-role credential-population rule landed in the spec and in task 2.4's test enumeration, but no task implemented the pre-merge population check in loadModelMatrix (tasks 2.1–2.3 were already marked complete). Review procedure: for each MUST scenario added or amended during a review iteration, grep the task list for both an implementation surface and a test row naming it — a test row alone is a coverage false positive.

## openspec-tasks-20261029T132816-jay-flowers

A tasks.md clause enumerating integration tests can be silently satisfied at a weaker test level while its checkbox reads [x]. In the derive-per-run-timeout change (PR #860), task 4.3's "per-entry tiers derive different bases" clause was covered only by resolveBaseWindowMs unit tests and planner LimitsSchema parsing; the dispatch integration suite carried zero references to per_run_timeout_tiers, because the unit suites already referenced the config key and the clause was mapped to the nearest existing coverage instead of the clause's stated test level. Verification technique: for each enumerated test clause, grep the suite at the clause's STATED test level for the clause's distinctive config tokens (here: per_run_timeout_tiers in dispatch-review-runs.test.ts returned zero matches while review-dispatch.test.ts and run-timeout.test.ts held all 12). A checkbox is a claim, not evidence.

## opsxspawn-subtask-classification-params-20261026T023822-jay-flowers

2026-10-26, branch opsx/spawn-subtask-classification-params: when a consumer-side contract change sweeps instruction surfaces, derive the consumer inventory from a name-based sweep of every file referencing the tool, never from the scope of the upstream sync commit. The code-review council (divisor-architect, MEDIUM) found .opencode/skills/speckit-workflow/SKILL.md and its scaffold mirror still instructing spawn-call composition without task_classification because the inventory came from replicator's 19ca1d6 sync scope plus the uf.unleash template. A stale-wording-absence grep cannot detect silent parameter omission — a file passes the sweep by never mentioning classification at all. Sweep for the tool name first, then check each hit for the contract fields.

## preflight-declared-output-20261103T184626-jay-flowers

A tool that captures a field is not enough to get it to a bash-denied divisor. The skill's report template has to give that field a place, or the evidence never reaches `pre_flight_results`. uf_preflight_declared_checks returned `checks[].output` from the start, but the pre-flight Phase 5 template only had the Execution Results table. The skill said, in prose, to "include each non-PASS check's output", so the model had to choose placement, fencing and trimming (a DE-003 violation). It also dropped advisory checks that exit 0, whose output (bash-impact IMPACT rows) is the evidence. The fix pattern is to render a second string in the tool (`rendered_output`) next to the table rows (`rendered`), give it its own named report section, and have the skill insert it verbatim. For multi-line untrusted output in markdown, use a fence of max(3, longest backtick run + 1) backticks and a `text` info string, so no output line can close the block and inject headings or a fake verdict. This is the fenced-block twin of the codeSpan rule for table cells. Filter on "executed (exit_code not null) with non-whitespace output", not on status. Learned on branch opsx/preflight-declared-output on 2026-11-03, while wiring fullsend-ai's divisor-fullsend to judge bash-env-contract finding lines.

## retrospective-discipline-20261025T200958-jay-flowers

When a change's retrospective captures a learning that prescribes a concrete fix for code in the same change, apply the fix before merging rather than shipping the learning and the violating code together. On opsx/fix-init-speckit-sentinel, three learnings produced during the change each documented a gap still present in the change's own diff: assertion-depth prescribed prefix matching for negative not-invoked guards while TestInitSubTools_SpecifySkipped kept the exact-string comparison that had already required re-syncing twice; scaffold-testing warned that guard-test comments must not claim exact fidelity to Run()'s filtered write set while TestSimpleToolsSentinelsNotScaffolded claimed 'enumerates exactly the paths Run() can scaffold'; test-coverage identified the unpinned FR-019 scenario-2 (sentinel exists + binary missing) that tasks.md never scheduled. A learning captured alongside un-remediated code is a self-inconsistency reviewers must flag — either backfill the one-line fixes into the change or record in the change why each remediation is deferred.

## review-dispatch-20261019T161123-jay-flowers

Review-dispatch first-wins session-metadata bug (opsx/clarification-marker-superset, 2026-10-19): when dispatch_review_runs is invoked into an already-resolved dispatch session (same correlation id), it writes the new run files into the session directory under $TMPDIR/opencode/dispatch-<correlation>/ but does NOT overwrite session-metadata.json — the finalizer then validates the new runs against the FIRST dispatch's plan and rejects included reviewers with "run <id> has no included plan entry", producing a failed INCONCLUSIVE consolidation with no persisted artifact. Diagnosis: dispatch_status resolves the stale correlation; read the session dir — run files carry the new mode/timestamps while session-metadata.json still holds the old mode/profile/plan. Verified repair: prove the defect deterministic with the permitted mechanical retry, back up session-metadata.json (e.g. session-metadata.json.bak-<old-mode>), patch mode, change_profile, the plan entries (include the agents that actually ran, with their genuine planner-issued models/tiers/reasons), and coverage to the exact values passed to the session's own dispatch_review_runs call, then retry the identical consolidate — the finalizer computes the verdict from the real run files on disk; nothing is hand-computed. Two bound retries suffice for the identical-call limit.

## review-dispatch-20261028T231752-jay-flowers

When adding a field to review-dispatch run files (PersistedRunData), the strict zod DispatchRunSchema used by consolidation does not parse the raw run file — consolidate_dispatch maps fields explicitly into the schema shape (index.ts ~line 3901, runs.map(...)). Run-file-only audit fields (prompt, post_submission_abort, discarded_submissions, and now timeout provenance) are therefore safe to add to PersistedRunData WITHOUT touching DispatchRunSchema: the field persists in run-*.json (JSON.stringify drops the key when undefined, keeping older writers byte-compatible), readers like dispatch_status read it leniently off PersistedRunData, and the strict finalization payload never sees it. The reverse is the trap: adding the field to the raw run file AND expecting DispatchRunSchema to accept it would break consolidation, because the schema is .strict() and rejects unknown keys. Pattern observed in derive-per-run-timeout (RD-FR-030): field added to PersistedRunData, deliberately not mapped in the consolidate runs.map, with a comment at the mapping site stating the omission is intentional.

## review-dispatch-20261029T134604-jay-flowers

When a pure, dependency-free module must respect a numeric bound owned by an impure module (e.g., a zod schema's .max() literal), re-declaring the bound as a local constant leaves the coupling comment-only and drift-silent. The executable pin belongs in the test file, which carries no purity constraint: import the owning schema there and assert safeParse(LOCAL_BOUND).success === true && safeParse(LOCAL_BOUND + 1).success === false — a behavioral equality check that catches drift in both directions (bound raised or lowered on either side) and survives refactors, unlike source-text regex parsing. The shared-constant alternative is heavier when the owning module is deliberately frozen by the change's design: it touches the frozen file and adds a new scaffold-asset surface (embedded copy, asset enumeration, drift-table entry). Observed in derive-per-run-timeout (PR #860, reviewer item 11): run-timeout.ts:39 MAX_TIMEOUT_MS mirrors agent-executor.ts:18 TimeoutSchema's max with comment-only coupling; confirmed valid with the test-file safeParse pin as the scope-preserving fix.

## review-dispatch-20261030T211012-jay-flowers

When a spec claims a tool-side read is "bounded by existing caps", verify which code path enforces each cap before accepting the claim: in the review-dispatch plugin the 8 MiB diff cap is a captureReviewDiff write cap on the local-capture path only (.opencode/lib/review-diff.ts), while fetch_pr_review_context persists the complete PR diff with no size cap (base FR-005). Requirements spanning both delivery paths must state the PR-path bound explicitly instead of citing capture-side caps.

## review-dispatch-20261031T003108-jay-flowers

The diff-manifest delivery mode implemented for local review dispatch (opsx/review-dispatch-diff-manifest, issue #877) is a reusable pattern for bounding reviewer prompt size without losing coverage: above the existing 1500-line DIFF_THRESHOLD, build_review_prompts stops inlining the full diff (a 2 MiB diff is roughly 500K tokens, beyond any model's context window) and instead persists a machine-parseable manifest beside the diff (<diff_path>.manifest.json, 0o600, schema version, SHA-256 digest, hunk-aligned chunk coordinates under a 256 KiB per-chunk budget, deterministic <path>#<index> chunk ids, persona-relevance hints that guide but never filter), serves content through a confined read_diff_chunk tool (manifest-path-validated, no arbitrary filesystem reads, fail-closed integrity checks, output wrapped in untrusted-evidence delimiters exactly like inline delivery), adds a **Files Reviewed**: coverage attestation to the manifest-mode response contract that consolidate_dispatch surfaces as an advisory quality signal, and grants a named 300-second MANIFEST_RETRIEVAL_ALLOWANCE_MS in per-run timeout derivation so the smaller prompts do not shrink run windows. At or below the threshold the prompts are byte-for-byte identical to the pre-change assembly, pinned by golden tests. The same shape — bounded index in the prompt, on-demand tool retrieval, attestation of what was actually consumed — mirrors the council-review-action prepare-diff.sh precedent and the opencode-session-notes manifest pattern, and generalizes to any multi-agent pipeline drowning on large payloads.

## review-dispatch-20261031T003540-jay-flowers

Before flagging a missing lock on a tool-output channel, grep the suite for existing assertions on that channel: in the forward-aggregate-correlation-id review (2026-10-30), the one-line summary carrier '(correlation_id <id>)' initially appeared untested because the new RD-CF-001 suite reads the ID only from dispatch.metadata — but .opencode/test/dispatch-review-runs.test.ts:780-781 (RD-CR-002 suite, #794) already pins response.output toContain('(correlation_id ${correlationId})'), :807 pins the '(correlation_id none)' validation-failure variant, dispatch-status.test.ts:265 pins explicit-ID precedence over the session map, dispatch-status.test.ts:316 pins malformed-ID rejection, and consolidate-dispatch.test.ts:1663 pins explicit-ID payload retrieval. New suites that capture values via the metadata channel correctly avoid duplicating channel-format assertions when a sibling observability suite pins them — check sibling suites first to avoid false coverage-gap findings, and cite the pre-existing lock when accepting the layering.

## review-dispatch-20261031T025130-jay-flowers

When two code paths must agree on a threshold, hoist both the constant AND the measurement function into one shared pure module. In review-diff-manifest, defining DIFF_THRESHOLD and countDiffLines together in .opencode/lib/review-diff-manifest.ts and importing both into the plugin made the capture-path exceeds_threshold warning fire exactly when manifest delivery engages, eliminating divergence from the legacy split("\n").length count (which counted the trailing empty segment). Boundary tests at exactly 1500/1501 lines pin the shared boundary from both sides. The pattern should extend to MAX_CHUNK_BYTES: interpolate the value into rendered prose (renderDiffManifestSection, tool descriptions) instead of hardcoding "256 KiB" literals so recalibration cannot cause documentation drift.

## review-dispatch-20261031T025137-jay-flowers

Test-review pattern — error-code enumeration: when a change adds structured error codes (or any error discriminant) to a tool or API, enumerate every code literal the new production code returns and grep the test suite for each; the codes with zero test-file matches are the coverage gaps, and a statements-coverage floor (94% here) will not surface a single uncovered branch. Applied to review-dispatch PR #882 (manifest diff delivery): 9 of 10 new fail-closed codes had explicit assertions in read-diff-chunk.test.ts; only manifest_write_failed (the persistDiffManifest write-failure branch in buildReviewPrompts) was missed — found in minutes by enumeration rather than by reading tests. Mechanical enough to script as a pre-dispatch checklist step for any plugin change that introduces error codes.

## review-dispatch-20261031T221004-jay-flowers

Finalization validators must not enforce stricter field requirements than the persistence-layer schema they validate against. validateRunModel in review-dispatch rejected successful host and host-resolved advisor runs unless BOTH resolved_parent_model and resolved_parent_variant were non-null, while the writer contract (resolveHostModel in .opencode/lib/agent-executor.ts, absent-variant fallback returning variant: string | undefined) and NullableVariantSchema legitimately produce null variants when the provider reports none (e.g. enmaas/rits/zai-org/glm-5-3). The mismatch fail-closed real dispatches into INCONCLUSIVE verdicts (observed on unbound-force/dewey PR #135). Fix pattern: when relaxing a provenance check, keep the identity-bearing field required (resolved_parent_model stays non-null and cross-checked against reported_model via the expectedModel/model_mismatch machinery) and relax only fields the schema sanctions as null. Test pattern: cover the relaxed path with an end-to-end acceptance test through the full finalizer — the sample fixture (schemas/review-dispatch/samples/sample-review-dispatch.json) defaults resolved_parent_variant to null, so tests that leave the field untouched genuinely exercise the null-variant path including schema validation and artifact persistence; conversely, rejection tests should set the secondary field to a non-null value to prove the rejection is driven by the identity field alone.

## review-dispatch-20261101T004131-jay-flowers

On quick/fix-review-submission-validation, root-caused and fixed the code-review-no-success stranding that hit the quick/accept-variantless-parent-model dispatch (correlation_id 32730f90-6358-4ab7-8c21-e70493a18fba): OpenCode 1.19.0 does NOT enforce plugin tool arg schemas host-side, so a plugin tool that persists child-submitted data MUST safeParse its args inside execute before storing anything. The submit_review_findings and submit_lesson_proposal tools trusted the host to validate, GLM 5.3 reviewer children submitted findings omitting the required severity key (and in another dispatch an extra unrecognized key — proving .strict() was not enforced either), the tools replied "N finding(s) submitted", and the invalid data only surfaced at finalize_review_dispatch's strict schema check — 12 invalid severity fields (6 findings x per-run + top-level), rejected three times, with the child sessions long gone and no retry possible. The fix: both submit tools now safeParse against their declared schemas and return a descriptive per-field error storing nothing (modeled on capture_review_diff's existing self-validation pattern), and consolidate_dispatch excludes schema-invalid harvested submissions with invalid_submissions_excluded warnings, plus run_findings_overflow and consolidated_findings_overflow cardinality caps mirroring the finalizer's .max(512) bounds and 20-line bounded diagnostics, so the emitted payload is always finalize-shaped by entry and by count. Broader lessons for authoring plugin tools in this repo: never trust host-side validation at a persistence boundary — declare the schema for the LLM's benefit, then re-parse at execute; and when building a defense-in-depth layer in front of a strict final gate, mirror the FULL downstream constraint set (shape AND cardinality), not just per-entry shape. The review-council fix loop also proved itself: the parent files the docs-gate tracking issue itself (children cannot create issues; #892 filed for this change), fix iterations delegate to cobalt-crush-dev then re-dispatch all included reviewers with a fresh correlation_id, and iteration 1 flipped REQUEST CHANGES (1 HIGH + 2 MEDIUM + 1 LOW) to APPROVE WITH ADVISORIES.

## review-dispatch-20261102T011427-jay-flowers

Review-dispatch budget enforcement must ship with its audit trail in the same increment. The fix-review-dispatch-recovery change (issue #751) deliberately sequenced observability first — RD-FR-027 surfaces per-run token usage in dispatch_status — and deferred prompt/evidence trimming to issue #770. When extending budget_usd usage-aware skipping to per-run token/context budgets: (1) budget-skipped reviewers must surface as budget_skipped run status in consolidation, never silently omitted, or the budget silently disables review coverage — a security-relevant bypass control; (2) sibling-evidence truncation must preserve the untrusted-evidence delimiters and provenance (sibling, commit, sha256) so trimmed evidence stays verifiable; (3) existing evidence bounds are per-file, not per-run aggregate — the aggregate (files × reviewers) is the unbounded axis that per-run budgets must cap.

## review-dispatch-20261102T011839-jay-flowers

Archive-then-replace recovery flows must gate their success outcome on an explicit persistence signal, never on a non-null executor return. When the executor's run-file write is best-effort (catch-and-continue), a silent write failure after the prior record has been archived leaves the plan entry with no active record while the caller reports success with an id that was never durably written. Shipped fix pattern (unbound-force review-dispatch, DR-FR-002 / issue #771): the shared executor returns a `persisted` boolean set only after a write-temp-then-rename completes; the recovery tool checks `!outcome.persisted`, restores the archived prior file to its active path, and reports an error outcome instead (operator-intervention-required when the restore also fails). Regression-test injection technique: chmod the session directory read-only from inside the child-prompt hook after the archive step, so the replacement write fails deterministically and the test can assert both the reported outcome and the on-disk stranded state (no active run file, prior run preserved under superseded/).

## review-dispatch-20261102T013048-jay-flowers

Triage verification of unbound-force/unbound-force#756 (speckit-testreview dispatch-data-flow audit): .opencode/commands/speckit.testreview.md contains zero dispatch_review_runs and zero consolidate_dispatch references — it orchestrates per-run invoke_agent calls, manual consolidation (§3.5), and direct finalize_review_dispatch (§3.7) — so audit checklist items targeting those two tools are null checks. Its lesson-proposal prose is accurate against the plugin contracts: submit_lesson_proposal takes {information, tag, optional category} with no reference field, and prepare_lesson_learning returns information, a generated sibling-* tag, and the hardcoded category "reference" (.opencode/lib/review-dispatch-lesson-proposal.ts, LESSON_CATEGORY). The substantive open audit surface is the findings-retrieval prose: the command never names the mechanism by which the parent obtains child-submitted findings for deduplication and finalize-payload construction (invoke_agent returns child text directly; submit_review_findings writes the dispatch store), unlike the corrected uf.review-pr §5a/5b which names the no-provenance consolidate_dispatch retrieval. Mirror caveat: speckit.testreview.md is absent from this repo's internal/scaffold/assets/opencode/commands/ mirror set and carries the "scaffolded by gaze v1.4.6" marker — its byte-identical mirror pair lives in the gaze repo, so remediation "scaffold mirror sync" is a cross-repo gaze concern, not the in-repo sync pattern from fix-triage-issue-dispatch-docs tasks 3.1-3.2.

## review-dispatch-20261102T013050-jay-flowers

Dispatch data-flow documentation audits must be scoped by the target file's actual tool seams, not by the false-claim pattern corrected in sibling commands. Verified while triaging #756 (speckit-testreview audit): .opencode/commands/speckit.testreview.md contains zero dispatch_review_runs and zero consolidate_dispatch references — it drives dispatch via per-run invoke_agent plus direct finalize_review_dispatch — so audit checklist items premised on those tools are vacuous, while its real unaudited surface is the unnamed findings source in its consolidation step (§3.5) and the prepare_lesson_learning/dewey_store_learning lesson pipeline (§3.6). Structural corollary: this file's scaffold mirror is cross-repo — it is gaze-scaffolded (provenance marker "scaffolded by gaze v1.4.6"; mirror lives in gaze's internal/scaffold/assets, enforced by gaze's TestEmbeddedAssetsMatchSource), whereas unbound-force's internal/scaffold/assets/opencode/commands/ mirrors only the uf.* commands. "Scaffold mirror sync" for speckit.testreview.md therefore means syncing the gaze repo's embedded copy, not an in-repo mirror.

## review-dispatch-20261102T014741-jay-flowers

Backend-swap decoupling pattern (verified in issue #755 lineage, openspec/changes/fix-triage-issue-dispatch-docs design D4 + task 5.4): when a tool must surface structured fields that child agents emit as prose (bold-label structured-response contracts), first extract the parsing into an executable tool with a stable input/output contract, then land the durable design as a pure backend swap — persist the validated fields in the run records / consolidation payload and read them from the payload, leaving the command layer untouched. The stable tool contract is what makes the second increment zero-command-change; the payload schema replaces fragile prose-format dependence (parseAssessmentFields bold-label regions in .opencode/plugins/review-dispatch/index.ts) with a schema-validated contract. Triage corroboration: design.md D4 explicitly reserved the payload extension as task 5.4's follow-up, and task 5.4's checkbox marks the tracking issue as filed — the issue under triage is that deliverable.

## review-dispatch-20261102T014744-jay-flowers

Backend-swap coupling in the review-dispatch plugin: the labeled-field text-extraction mechanism (extractAssessmentFieldValue in .opencode/plugins/review-dispatch/index.ts) is shared by parseAssessmentFields (read_assessment_fields' FR-003 backend, fix-triage-issue-dispatch-docs design D4) and parseCoverageAttestation (RD-FR-035, consumed by consolidate_dispatch's coverage-attestation advisory). Issue #755 swaps read_assessment_fields from persisted-text parsing to payload fields — the swap must keep the labeled-field extraction layer intact for parseCoverageAttestation even after read_assessment_fields stops calling it; deleting the text-parsing path wholesale would break RD-FR-035 and its 5-case parseCoverageAttestation suite in .opencode/test/review-dispatch-read-assessment-fields.test.ts. General rule: verify co-consumers of a shared mechanism before removing any "old backend". Related scope note: that test file now carries 41 it() cases across four describes (parseAssessmentFields 26, parseCoverageAttestation 5, read_assessment_fields tool 8, integration 2), while issue #755 cites 31 — test-adaptation scope cited in tracking issues goes stale as the same file accrues later features (RD-FR-035 landed after filing).

## review-dispatch-20261102T025750-jay-flowers

Security-relevant deterministic classification must have a single implementation. In unbound-force, the path → category/security_sensitive/user_facing classification feeds review-dispatch tier routing (lightweight/standard/heavy) and reviewer selection. Duplicating that classifier across plugins (review-dispatch's change-profile computation vs. a re-implemented uf-workflow classify_paths) creates drift risk: the copy that under-classifies security-sensitive changes silently routes security-relevant diffs to lighter review with no audit trail — a weakened gate invisible to CI. The mitigation is the shared-primitives pattern the repo already uses (classifyBranch, matchTaskLine, sanitizeSlug): extract the classifier to .opencode/lib/ as one tested pure function and expose only thin wrappers, so every tier-routing decision traces to a single source of truth. A secondary security gain of tool-extraction itself: inline prose classification is re-reasoned by the LLM each run and can drift after context compression; a tool makes the security-sensitive determination deterministic and auditable (Constitution Principle VI / DE-001).

## review-dispatch-20261102T033334-jay-flowers

When a change conditions or scopes a tool's default behavior, audit the registered tool parameter description strings (the MCP/zod descriptions that form the tool-registry discovery surface) alongside internal code doc comments — \"input schema unchanged\" does not mean \"description text still accurate\". In the host-fallback-provenance change (RD-FR-037), scoping the fix as \"no schema changes\" left dispatch_agent_run's registered tier description (\"Defaults to \"standard\" when neither is provided\") conditionally inaccurate for source: host entries, while the spec deltas and the tasked internal doc comments carried the exception. Tool descriptions live in the plugin file that mirrors byte-identical into the scaffold asset, so the update is a one-line task extension — but only if the spec tasks it.

## review-dispatch-20261102T035423-jay-flowers

In review-dispatch (.opencode/plugins/review-dispatch/index.ts), the change-profile `security_sensitive` flag has three consumers, not one: `diffTier` forces the heavy review tier, `shouldAugment` auto-adds divisor-adversary as a reviewer, and dispatch planning emits a HIGH advisory when tier_caps.heavy caps a security-sensitive change. An issue or fix targeting only the visible consumer (tier forcing) can silently change reviewer composition: narrowing the flag's path heuristics (e.g., the over-broad `/(^|\/)(cmd|internal)(\/|$)/` segment match from issue #656) also removes the Adversary from changes in packages like internal/gateway and internal/sandbox whose file names do not match the `/(secret|token|key)/` keyword regex. Enumerate every consumer of a classification flag before changing its inputs — over-inclusive classification is a cost bug, but over-narrowed classification is a security bug.

## review-dispatch-20261102T035428-jay-flowers

Go's `internal/` layout convention collides with path-based security-sensitivity heuristics. In unbound-force (Go), all business logic lives under `internal/` (artifacts, config, coveragegate, doctor, gateway, homebrew, sandbox, scaffold, schemas, setup, textutil), so review-dispatch's `profileDiff()` predicate `/(^|\/)(cmd|internal)(\/|$)/` marks nearly every business-logic PR — including scaffold embedded markdown and schema tests — as security_sensitive, forcing the heavy review tier (`diffTier`: security_sensitive || lines > 300 || files > 10). Verified at .opencode/plugins/review-dispatch/index.ts lines 1195–1231 while triaging issue #656 (observed on PR #653). Design rule: security-sensitive path heuristics must key on security-relevant subsystem names (e.g., internal/gateway/, internal/sandbox/) or content keywords (secret|token|key|auth|credential|crypto), never on Go package-layout markers like `internal` or `cmd`. Narrowing must stay precise in both directions — under-classification silently routes security-relevant diffs to lighter review, a weakened gate with no audit trail.

## review-dispatch-20261102T035430-jay-flowers

Path-based security-sensitivity heuristics must not treat language-convention directories as security signals. Go's `internal/` directory is the standard location for ALL business logic (the compiler enforces its import-visibility semantics), so a heuristic matching `/(^|\/)(cmd|internal)(\/|$)/` flags virtually every substantive Go PR as security-sensitive — forcing the heavy review tier, escalating divisor-adversary, and emitting tier-cap advisories — making the flag carry no signal. Verified in unbound-force/unbound-force issue #656: profileDiff() sets security_sensitive at .opencode/plugins/review-dispatch/index.ts:1227-1231, mirrored byte-identically at internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts:1230 (drift tests require both copies updated together). Security-relevance detection should key on content-bearing signals (secret/token/key/auth/credential/crypto path keywords, security-relevant package names such as gateway/sandbox, api/handler/middleware/routes segments) rather than import-visibility conventions.

## review-dispatch-20261102T035435-jay-flowers

Classification rules that feed tier or severity routing need per-rule regression tests: one fixture where the rule fires and one near-miss fixture where it must not. In unbound-force's review-dispatch plugin, the security_sensitive term /(^|\/)(cmd|internal)(\/|$)/ flags virtually every Go PR (all business logic lives under internal/), making the flag effectively always-true and the lightweight/standard tiers unreachable — yet the plugin suite never failed, because its only security_sensitive fixture (api/auth.ts) exercises the category route, not the path-segment regex. An over-broad term in a boolean classifier is invisible to line coverage and to outcome assertions that happen to expect true; only a near-miss fixture (e.g. internal/scaffold/assets/x.md must NOT set the flag) makes narrowing or broadening the rule detectable. When triaging or reviewing classifier changes, verify every rule term has a dedicated true-case and false-case fixture before considering the classifier tested.

## review-dispatch-20261102T043556-jay-flowers

Schema-layer drift from instruction-layer intent: convention-pack rule IDs were designed (specs/005-the-divisor-architecture research R3) for machine-traceable findings citation and trend analysis, and review-pr-command SC-004 requires findings to cite pack rules — but the review-verdict schema's finding object (both v1.0.0 and v2.0.0: severity/category/description/file/line, additionalProperties:false) never gained a rule reference field, so citation compliance stayed prompt-dependent and unauditable (verified via repo-wide grep: rule_id appears nowhere). Generalizable rule: when a capability is added to reviewer instruction (packs, prompts, commands), mirror it in the artifact schema in the same change, or the capability silently degrades to prose. Design note for the fix: the field must be optional — a required rule_id on LLM-generated findings induces fabricated citations for findings with no rule basis, corrupting the traceability data the field exists to provide; optionality keeps the grounded subset honest and makes absence itself auditable signal. Note also that the top-level convention_pack_used string cannot carry this provenance: directory auto-discovery co-loads every pack into each review prompt, so only the per-finding rule ID (whose prefix maps into the global prefix namespace) identifies which co-loaded pack motivated a finding.

## review-dispatch-20261102T060902-jay-flowers

The #901 host-fallback provenance fix (unbound-force review-dispatch plugin, new requirement RD-FR-037, branch opsx/host-fallback-provenance, 2026-11-02) established the pattern for dispatcher/finalizer contract alignment: whenever the dispatch core gains a new run-source kind (source "host" joining "explicit" and "advisor"), the dispatcher must record exactly the provenance shape the finalizer's validateRunModel enforces for that source — for host runs, null requested_model/provider/model_id/variant plus a non-null resolved_parent_model after successful host lookup (RD-FR-008 as modified by the accept-variantless-parent-model change). The defect was dispatcher-side only; the finalizer's invariants were already correct, so the fix mirrored the #693 advisor branch's shared resolveHostModel() inheritance into a source === "host" branch (review-matrix profile bypass, sanitized retryable host_model_unavailable on resolution failure, cancelled on abort) rather than touching the finalizer or planner. Two operational notes for future applications of this pattern: keep the live plugin .opencode/plugins/review-dispatch/index.ts and the scaffold asset internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts byte-identical (the Go drift gate TestEmbeddedAssets_MatchSource enforces it; batch the mirror sync into the scaffold phase and accept an intentionally red drift gate between the live edit and the sync), and pin the behavior at the unit seam with a provenance-carrying consolidation test over a scratch dispatch session that includes a host-source run file — that test is the reproduction of the "dispatchable but unfinalizable" failure class that no per-run test can catch.

## review-dispatch-20261102T174750-jay-flowers

When a change introduces a new error code into a tool-result contract that feeds verdict projection or classification consumers, the security review must enumerate every code-matching consumer and execute its decomposition logic against the new code rather than trusting the design doc's claim. In split-host-resolution-failure-classes (PR #920), the new host_model_structural code interacts with availabilityError() in review-dispatch/index.ts, which splits the code on underscores and requires a provider/model/runtime token AND an availability token (unavailable/availability/timeout/unsupported) or a _not_found suffix. Verified by decomposition: ["host","model","structural"] has "model" but no availability token, so availabilityError returns false — a structural cause reads as a configuration problem, not an availability blocker, keeping noSuccessResult's UNAVAILABLE-vs-INCONCLUSIVE projection honest. The symmetric check also confirmed host_model_unavailable still classifies as availability (correct for transient). General rule for reviewers: for any new enum-like output value, grep for consumers that string-match or tokenize the value, and trace the new value through each consumer's logic explicitly — the fact that early exits write no run file made this a latent property rather than a live bug, but the same code reaching a persisted run error would have made it verdict-affecting.

## review-dispatch-20261102T212352-jay-flowers

Guard review of fix iterations (iteration 2+): before re-flagging an item left unfixed from a previous round, check the spec's FR text — it may be spec-sanctioned behavior adjudicated by design rather than a defect. In opsx/preflight-project-checks iteration 2, SKILL.md's "drop the last column outside soft-gate" prose initially looked like an unresolved determinism gap (mechanical step left in agent prose), but PF-FR-020 explicitly defines `rendered` as soft-gate-format rows with the consuming skill dropping the causality column outside soft-gate, and the design notes record the mode-aware-rendering refinement as deliberately deferred. Re-flagging it would have demanded churn against the change's own acceptance criteria. Procedure: verify each iteration-1 finding's fix against the updated diff, and for adjudicated items confirm the spec text sanctions the behavior before treating them as persistent findings.

## review-dispatch-20261103T164611-jay-flowers

When a strict `.strict()` zod schema guards a persisted artifact shape but the same schema also validates host-assembled finalization input, provenance fields the plugin itself emits (e.g., `read_only` on dispatch runs) leak into inputs and hard-reject payloads (unbound-force/unbound-force#931: 54 rejections across 39 sessions). Fix this at the input boundary with a `z.preprocess` that strips exactly the known plugin-emitted key before the strict schema, rather than widening the canonical schema: the persisted artifact contract stays strict and the input boundary stays explicit.

## review-dispatch-20261103T164617-jay-flowers

Before changing a plugin tool's observable error code, grep the unarchived OpenSpec change deltas (openspec/changes/*/specs/) for the existing code literal — those deltas are live contracts for the capability even before archiving. If the new code refines a failure case the spec scenarios do not cover (PR #937: diff_not_found splitting off from path_validation_failed for missing-in-allowed-directory diff paths), the existing scenarios usually remain accurate — FR-011 in build-review-prompts governs locations where those codes surface, so grep both the deltas and the consuming requirement text before the rename.

## review-dispatch-20261104T143122-jay-flowers

read_dispatch_artifact enforces its 64 MiB ARTIFACT_MAX_FILE_BYTES bound by lstat before readFile, so the rejection branch is testable without materializing 64 MiB: fs.truncate an existing valid artifact to 64*1024*1024 + 1 bytes (sparse on APFS/ext4/tmpfs) and assert {status: "error", code: "invalid_artifact"} — the size check fires before any read. Generalizes to any lstat/stat-based size guard that precedes the read: test it with sparse truncation at limit+1 (the boundary strictly greater than the limit, since the check is info.size > limit). Remember that the .opencode suite's 94% statements and 85% branches floors never surface a single uncovered error branch — size-limit and I/O-catch branches in the review-dispatch plugin have repeatedly needed dedicated tests (prior instance: learning/review-dispatch-coverage-20261009T031707-jay-flowers, MAX_PROMPT_BYTES branch at 84.93% vs an 85% branch floor).

## review-dispatch-20261104T143125-jay-flowers

In the review-dispatch plugin, spec requirement bodies enumerate more fail-closed conditions than their scenario blocks repeat: RD-FR-057's body requires rejection of artifacts over 64 MiB (ARTIFACT_MAX_FILE_BYTES, plugins/review-dispatch/index.ts), but its 'Reader fails closed' scenario lists only no-artifact / unparseable / symlink / schema-failure — so the scenario-first suite added in PR #949 (.opencode/test/read-dispatch-artifact.test.ts) covered every scenario condition and still left the size branch unexercised. Aggregate coverage floors (94% statements, 85% branches in .opencode/vitest.config.ts) cannot surface a single uncovered branch. When testing a bounded reader, derive the test list from the requirement body's full condition enumeration, not from the scenarios. Size-limit branches are cheap to test because the bound is checked on lstat size before readFile: fs.truncate the artifact to bound+1 bytes (sparse) and assert the fail-closed error shape. Recurrence of learning/review-dispatch-coverage-20261009T031707-jay-flowers (build_review_prompts MAX_PROMPT_BYTES), which shows the prior lesson alone did not prevent the pattern.

## review-dispatch-20261104T143127-jay-flowers

Byte-size ceilings in tools are cheaply testable without writing large files: fs.truncate (node:fs/promises) extends an existing small fixture to limit+1 bytes and POSIX ftruncate leaves a hole (sparse on APFS/ext4), so an lstat-based size check rejects before any read — e.g. PR 949's read_dispatch_artifact ARTIFACT_MAX_FILE_BYTES (64 MiB) branch at .opencode/plugins/review-dispatch/index.ts:6285, asserted as {status: "error", code: "invalid_artifact"}. Generalizable rule: when a spec MUST clause enumerates fail-closed conditions, map every enumerated condition to a named test, because (a) the scenario block may list fewer conditions than the requirement body — RD-FR-057's "Reader fails closed" scenario omits the 64 MiB ceiling its own MUST clause enumerates, and the suite verified the scenario list instead of the clause — and (b) aggregate coverage floors (94% statements, 85% branches in .opencode/vitest.config.ts) never surface a single uncovered branch. Reinforces learning review-dispatch-coverage-20261009T031707-jay-flowers.

## review-dispatch-20261104T144148-jay-flowers

Capped-collection regression tests must pin the retention policy, not just cardinality. When a spec FR mandates WHICH N entries survive a cap (e.g., first-512 in collection order), `toHaveLength(N)` plus warning-count assertions cannot distinguish first-N from last-N (`slice(-N)`) or offset-N (`slice(k)`) retention — all keep length N and identical overflow warnings. Pin the policy with boundary content spot checks on the first and last kept entries (`arr[0]` carries the earliest fixture marker, `arr[N-1]` the Nth), on both the retrieval result and the persisted artifact. Give fixtures unique per-index markers so the spot checks are unambiguous. Precedent: .opencode/test/consolidate-dispatch.test.ts run_findings_overflow and consolidated_findings_overflow pin keep-first via `findings[511].description === "Finding 511"` plus first-dropped-absent checks; the RD-FR-054 proposals-overflow test initially omitted them (PR 949 review feedback, thread PRRT_kwDORVoNbc6zVoG8).

## review-dispatch-20261104T145207-jay-flowers

Spec-traceability pattern — error-message content enumeration: when a spec delta's THEN-clauses mandate error-message CONTENT (quote the supplied value, include guidance phrases), grep the test suite for each salient content phrase in addition to the error-code literal. A code can have assertions while its mandated content has none, and a statements-coverage floor cannot surface this because the branch executes — only the output content is unasserted. Found on PR 949: diff_not_found had code+path-quoting assertions in read-diff-chunk.test.ts and a code-only assertion in build-review-prompts.test.ts, while the spec-mandated copy-don't-retype guidance (shared diffPathFailure builder in review-dispatch/index.ts) had zero matches for 'retype' across .opencode/test. Extends learning/review-dispatch-20261031T025137-jay-flowers (error-code enumeration) from discriminants to message content.

## review-dispatch-20261104T150134-jay-flowers

Hardening Node file readers against path-swap TOCTOU (PR 949, RD-FR-057 readDispatchArtifact): an lstat(path) guard followed by readFile(path) is two path resolutions — a rename or symlink swap between them bypasses both the regular-non-symlink and the size guards, so the fail-closed contract is enforced against a possibly different inode. Fix pattern: open with O_NOFOLLOW (ELOOP rejects a symlinked final component at open time), fstat the returned FileHandle (isFile + size on the opened inode), and read from the handle (fh.readFile) so guards and read share one inode. Gotcha: fs.constants.O_NOFOLLOW is POSIX-only — undefined on Windows — and `flags | undefined` silently coerces to 0, dropping the guard with no error; branch on flag availability and keep the lstat path where the flag is absent. Preserve errno mappings (ENOENT -> not_found, others -> invalid_artifact): the plugin-suite tests assert error codes via toMatchObject, not messages, so an ELOOP surfacing through the existing catch keeps them green. Any fix to a scaffolded plugin asset must land in both the .opencode/ original and its byte-identical internal/scaffold/assets/ mirror or drift detection fails.

## review-dispatch-20261104T155625-jay-flowers

When writing the suite for a bounded section-serving reader like read_dispatch_artifact, enumerate the reader's full section domain (every enum value) and assert served entry content in-bounds, not only past-the-end: the PR #949 suite requested `advisories` never and `findings` only at offset 5 past a 1-entry total, so the selector ternary's advisories branch had no content-selecting test while the paging machinery was well covered via proposals. Two traps compound this pattern: (1) sample payloads often carry empty sections — the review-dispatch sample has advisories: 0 — so a naive "request the section" test against the unmodified sample is vacuous (it asserts another empty page); inject entries first, mirroring existing fixture helpers like proposals(count, length). (2) Assert the reader's own contract — full, untruncated entries (e.g. a consolidated finding with its run_ids) — not the compact/truncated shapes of other projections (consolidate_dispatch's summary retrieval), which describe a different consumer surface. Extends learnings review-dispatch-20261104T143125 (derive the test list from the requirement body's full condition enumeration, not the scenarios) from error branches to section-selector coverage.

## review-dispatch-20261104T155628-jay-flowers

Make reader-tool coverage enumeration mechanical: list every literal in the tool's input-schema enum (or every error code) and grep the test suite for each literal; the literals with zero happy-path matches are the coverage gaps, and the .opencode suite's 94 percent statements floor never surfaces them. On PR 949's RD-FR-057 suite (.opencode/test/read-dispatch-artifact.test.ts), this enumeration finds section "advisories" never requested and section "findings" requested only past-the-end (offset 5 of a 1-entry section), even though RD-FR-056 requires the triage consumer to read both sections through the tool. Third recurrence of scenario-derived test lists missing requirement-body-enumerated conditions (after learning/review-dispatch-20261104T143125-jay-flowers and the RD-FR-057 oversize-bound gap): judgment-based derivation keeps missing them, so the enumeration belongs in a mechanical pre-merge checklist step (grep each enum literal), extending learning/review-dispatch-20261031T025137-jay-flowers from error codes to all input-schema enum literals.

## review-dispatch-20261104T155630-jay-flowers

Selector-surface coverage enumeration: when a change ships a tool whose contract fans out over an enumerated set (section selectors, error codes, modes), enumerate every value the production code branches on and grep the new test suite for a success-path request of each; values with zero matches are the coverage gaps even when every spec-enumerated scenario passes. Applied to read_dispatch_artifact on PR #949 (review-dispatch-consumer-bounds): all three RD-FR-057 scenarios passed while two of five section selector values had no success-path coverage — advisories was never requested, and findings was requested only past the end, an assertion the equal-length runs array would also satisfy. The consumer contract (RD-FR-056) reads those exact sections live, so the gap was load-bearing. Extends the error-code enumeration pattern (learning/review-dispatch-20261031T025137-jay-flowers) from error discriminants to selector discriminants; empty-path assertions must not be counted as coverage of a selector's success path.

## review-fix-sweep-20261102T230747-jay-flowers

When a review-fix pass tightens or changes specified behavior, sweep every artifact of the change, not just the code: implementation, spec deltas, regression tests, and CHANGELOG — AND the prose artifacts (design.md decisions, proposal.md "What Changes" items). On branch opsx/fix-uf-finale-ci-poll-gh-schema (2026-11-02), the code-review round-1 fix tightened the PR-not-found stderr pattern in the code, the FCP-FR-002 spec delta, the regression test, and the CHANGELOG, but left design.md D5 and proposal.md item 5 describing the superseded loose four-phrase pattern — and all four round-2 reviewers (adversary, architect, curator, guard) independently flagged the intra-change contradiction: the design record was documenting exactly the defect class the fix had removed, so a future maintainer implementing from D5 would reintroduce it. The verdict was still APPROVE WITH ADVISORIES because the added regression test bounded the practical risk, but the entire advisory cluster was preventable with a fix-pass checklist step that greps the change directory for text describing the superseded behavior.

## review-process-20261026T105136-jay-flowers

A retrospective learning that documents an open review finding does not close the finding. On branch opsx/spawn-subtask-classification-params, the committed learning recorded that the code-review council found .opencode/skills/speckit-workflow/SKILL.md and its scaffold mirror still composing forge_spawn_subtask calls without task_classification — yet the final PR diff neither fixed those files nor recorded a descope decision or a tracked follow-up issue, so the gap shipped unfixed and untracked because the learning read as methodology capture rather than as an open item. When a retrospective names a defect, either fix it in the same change or descope it explicitly with a tracked issue, and re-check the final diff against every finding the retrospective mentions before submitting.

## review-process-20261027T211139-jay-flowers

A spec-artifact defect captured only as a Dewey learning is not a remediation item. On opsx/replicator-version-floor (2026-10-27), the specs-mode review observed the proposal/delta capability three-way mismatch (declared New `replicator-version-floor` with no delta dir; declared Modified `doctor-replicator-group` with no main spec in openspec/specs/; actual delta `specs/doctor-replicator/` matching neither declaration) and stored it as learning openspec-20261027T154826 — but the round-1 code fix loop consumed only the code-round findings, so the mismatch reached the PR and the archive boundary unfixed. Fix loops consume findings and tasks, not the knowledge base. Rule: when a review round observes an artifact defect, surface it as a structured finding in that round's consolidated payload (or a tasks.md item) even when the insight is also stored as a learning; otherwise the knowledge is preserved while the defect ships.

## review-process-20261027T211146-jay-flowers

Fix-loop blind spot for artifact-metadata findings: in the replicator-version-floor change (2026-10-27), specs-mode review correctly identified the three-way capability-name mismatch — proposal.md declaring New `replicator-version-floor` and Modified `doctor-replicator-group` versus a shipped ADDED delta at specs/doctor-replicator/spec.md against a capability absent from openspec/specs/ — but the round-2 delegated fix run (one judgment run applying all findings at once) repaired the website gate, docs surfaces, the Detail-field spec-visibility gap, and test extensions without reconciling the proposal/delta names, and code round 2 returned APPROVE WITH ADVISORIES without re-flagging it, so the mismatch shipped in the PR (flagged again at PR review). Rename/metadata findings in spec artifacts are invisible to code-focused fix runs and to `openspec validate` (ADDED deltas against new capability directories validate cleanly). Rule: when a specs-mode finding is routed to a fix loop, the next review round must re-verify artifact-name alignment explicitly — enumerate the proposal's New/Modified/Removed capability names and diff them against both the change's specs/ delta directories and the openspec/specs/ main-specs listing — before returning an approving verdict.

## review-technique-20261029T155628-jay-flowers

To verify scaffold-mirror byte-identity during review without reading every copy: inspect the diff's `index <old>..<new>` blob hashes. When the same new blob hash appears at every mirror location for a file (e.g., run-timeout.ts blob b243d2d7 in .opencode/lib/ and internal/scaffold/assets/opencode/lib/; v3.schema.json blob 2f7c79c1 across schemas/, .uf/schemas/, and the embedded registry), the copies are byte-identical by git content addressing. New files show 0000000 as the old hash; mirrors absent from the diff were already synced. This turns mirror-sync verification from repeated file reads into diff inspection.

## review-tooling-20261030T010348-jay-flowers

When a mid-change review (spec review or council iteration) produces a fix that changes how a disposition is worded or scoped, retrofit the fix into every artifact carrying the defect signature — not only the downstream carrier the reviewer pointed at. In the extend-fetch-pr-review-context change, a spec-review fix differentiated the blog-decline wording in task 5.1's issue text, but proposal.md's Content pipeline bullet and tasks.md 5.3's fixed file-list scope kept the original undifferentiated patterns; the follow-up review re-found the same defect class in the unretrofitted artifacts. After applying a review fix, grep the change's artifacts for the defect signature (the exact phrase or pattern) and fix every hit in the same pass.

## spec-artifacts-20261104T141208-jay-flowers

A mid-change algorithm revision is only fully landed when every artifact that restates the rule is reconciled in the same increment: the original tasks.md task text (which reads as live instruction, not history), test names that embed the old threshold, and phase/decision numbering shifted by the insertion. In PR 949 (review-dispatch-consumer-bounds), the review-loop task 5.2 switched proposal dedup from overlap coefficient >= 0.5 with a 4-token floor to Jaccard >= 0.3 with a 6-token floor; design.md D2 recorded the supersession as rejected-alternative history, but task 1.2 restated the old rule uncited, one added test name kept "fewer than four tokens" while citing RD-FR-055, and the inserted phase 5 / design D7 landed physically before phase 4 / D6 without renumbering — a linear reader reconstructed two contradictory dedup rules. Fix pattern for review follow-ups that supersede an earlier task's rule: restate the final rule in the earlier task or add an explicit "(superseded by N.M)" cross-reference, rename tests whose names embed the replaced threshold, and renumber inserted phases/decisions so numbering follows execution order (MP-018).

## spec-authoring-20261026T212603-jay-flowers

A PR that ships both protocol-prescribing artifacts and retrospective learnings must reconcile them before submission: check each MUST-level runtime claim in the spec/command against the learnings' verified observations from the same change. Verified on update-run-pipeline-plan (PR 839, 2026-10-26, feedback item 1): design D3 assumed parented child sessions surface question-tool gates, and that assumption was codified as the ADDED 'Direct Human Gate Surfacing' requirement in the spec delta, the command text, the byte-identical scaffold mirror, and the CHANGELOG — while the same PR's learning (uf-workflow-20261026T182050) recorded the opposite from the change's own implementation: delegated children cannot surface question-tool prompts, and the whole-pipeline /uf.unleash delegation hung at the spec-review gate until the 30-minute cap. The claim predated and was disproved by the implementation, but no artifact was reconciled. Reviewer recipe: when a PR adds both protocol artifacts and dewey learnings, grep each runtime-behavior MUST against the learnings; a contradiction is a blocking multi-surface inconsistency, and the fix must propagate through every surface carrying the claim plus add a recovery path for the real behavior (explicit delegation timeout; human clears the gate interactively on the branch before re-delegating, or the parent re-anchors via get_progress/parse_tasks and drives the remaining steps). Related prior pattern: security-gate-delegation-20261014T220250 (parent delegation models must match child gate mechanics).

## spec-authoring-20261028T142728-jay-flowers

The review matrix has a canonical JSON Schema registry at schemas/review-matrix/ (v2/v3 schemas, boundary samples in samples/, README version-history table) alongside the plugin's zod LimitsSchema in .opencode/plugins/review-dispatch/index.ts. Any change that adds or alters review-matrix fields must update BOTH surfaces - plus a review-matrix capability delta in the OpenSpec change (RD-FR-009..018 are reserved for future review-matrix changes per optional-profile-models) - or the two schema representations drift apart.

## spec-authoring-20261028T202231-jay-flowers

When a review iteration corrects a deliverable against a repo-wide convention, propagate the correction into every artifact that pins the deliverable's format — not just the deliverable. Verified on port-uf-rebase-pr code review (2026-10-28): spec-review iteration 2 added the convention-required `Fixes: #851` to the shipped CHANGELOG entry and captured the convention as a learning, but the spec's Documentation-updates requirement, task 3.4, and proposal.md's Impact bullet still pin the reference line as (Spec: ...) + (Docs: ...) only — a grep for "Fixes" across the change's openspec/ directory returns nothing. Because design D1 designates the delta spec as the sanctioned fallback source when the staged .local-sources/ file is unavailable, re-deriving the CHANGELOG entry from the pins regenerates the exact incomplete output the iteration fixed. Reviewer check: after any review-driven deliverable fix, grep every pinning artifact (spec requirement, task text, proposal bullet) for the corrected element before closing the iteration; a fix that lives only in the deliverable leaves the fallback contract encoding the bug.

## spec-integrity-20261104T141203-jay-flowers

When a review loop replaces an algorithmic rule mid-change, the revision must supersede every artifact carrying the earlier rule — originating task text, test names, and scenario boundary wording — or mark them superseded in place. In unbound-force PR 949 (review-dispatch-consumer-bounds), the loop replaced the proposal-dedup rule (overlap coefficient >= 0.5 / 4-token floor → Jaccard >= 0.3 / 6-token floor / negation guard) but left the originating task stating the old rule while citing the requirement that carries the new one, a test named "fewer than four tokens", and a scenario GIVEN worded as overlap < 0.5 — which is not a sufficient keep-condition under Jaccard 0.3 (equal-size sets sharing 49% score 0.325 and merge). Audit pattern: after a review-loop rule change, grep the change directory for every carrier of the old rule's distinctive constants — threshold numbers, token floors, similarity-measure names — and supersede each one.

## spec-review-20261008T223721-jay-flowers

The OpenSpec spec review auto-fix policy (LOW and MEDIUM findings auto-fixed, HIGH and CRITICAL block) works well in practice. During the fix-stale-base-ref change, 10 findings (5 MEDIUM, 5 LOW) were auto-fixed in a single pass, covering missing constitution alignment sections, incomplete impact documentation, and missing documentation gate tasks. The auto-fixes were verified by the code review council which found no issues introduced by the spec-level fixes. Key auto-fixes included adding Principle V (Security by Default) assessment to proposal.md and adding documentation gate task 3.3 to tasks.md.

## spec-review-20261027T011424-jay-flowers

Before accepting a change's MODIFIED requirement anchors as complete, map the full requirement-ownership chain: grep each rewritten requirement's header and key normative phrases across openspec/changes/** to enumerate every unarchived change that carries the requirement live, and confirm the change carries a MODIFIED delta for (or explicitly reconciles with) each owner. Observed during the unleash-interactive-clarify spec review iteration 1 (2026-10-26, branch opsx/unleash-interactive-clarify): the "Guardrail consistency" requirement had a second live owner (unleash-deterministic-tools) beyond the initially mapped one, found only by ownership-chain enumeration. Refined in the iteration-2 form (openspec-consistency gotcha): grep the header plus the normative phrase (e.g. "### Requirement: Guardrail consistency" + "single legitimate mid-pipeline") across openspec/changes/**.

## spec-review-20261029T002852-jay-flowers

Spec-review pattern (observed in openspec/changes/uf-fix-ci, 2026-10-28): when a change's design/assessment prose states a safety invariant — e.g., "every mutation (rebase, commit, push, rerun) behind a human question-tool gate" — the invariant is only real if it is threaded into all three operational layers: (a) the FR scenarios' GIVEN/WHEN/THEN ordering, (b) the proposal's numbered behavior sequence, and (c) tasks.md phase ordering with explicit gate citations per phase. In uf-fix-ci, D6/Goals/Security/Constitution-V all promised a gate before the rebase, but FR-004 specified the rebase with no gate, FR-005 scoped its gate "before any fix executes" (code-fix scenarios only), and tasks.md ordered Phase 3 (rebase, task 1.4, no gate cited) before Phase 4 (the MANDATORY GATE, task 1.5) — so a sequential implementer would rebase and force-push-with-lease without human confirmation. Verification technique: walk the tasks.md phase order and each FR's scenario order against the invariant, not the design-decision prose; the design section is where the invariant is born, the FRs and task phases are where it lives or dies. Same audit applies to iteration-sequence summaries (FR-005's "fix → commit → push → re-poll" omitted the FR-006 council gate between commit and push).

## spec-review-20261029T060640-jay-flowers

When a CLI JSON field turns out not to exist and a workaround is adopted (e.g., deriving a PR's base repository from the PR `url` because `gh pr view --json` exposes no `baseRepository` field), the correction must be threaded through all four artifact layers — spec FRs, proposal, tasks, AND the design-decision (D-number) prose that first stated the wrong fact. Observed in openspec/changes/uf-fix-ci: design D3 still claimed "gh pr view returns headRepository and baseRepository" after spec FR-002, proposal step 3, tasks 1.2, and the command had all been corrected to the url-derivation. Cross-artifact consistency walks anchored on FR scenario order and task phase order miss design-decision prose because it reads as rationale, not contract. Verification technique: diff every tool/field/API name a design decision asserts against the pinned invocations in spec.md and the command before approving the change.

## spec-review-20261029T115909-jay-flowers

Learnings shipped inside a change's own diff can name defects that remain in the final state. PR #860 (opsx/derive-per-run-timeout) committed two learnings — review-dispatch-20261028T231749-jay-flowers and review-dispatch-20261028T231758-jay-flowers — documenting the redispatch degraded-flag drop, the pre-resolution restoration failure-branch drop, and the prompt_bytes typeof-only assertion as defects; all three persist in the reviewed diff. A learning records observation-time state, not evidence that a fix later landed. When reviewing a diff that carries .uf/dewey/learnings entries naming defects, grep each named defect against the final code state before treating the learning as purely historical — defect-naming learnings double as a ready-made verification checklist for the reviewer.

## spec-review-20261031T135830-jay-flowers

Spec artifacts that cite exact line numbers and quote requirement text verbatim can be machine-verified at review time, making Guard intent-drift review cheap and high-confidence. The reviewer-capabilities-init-survival OpenSpec change cited scaffold.go:672-674 (tool-owned branch), scaffold.go:675-679 (project-owned matrix branch), scaffold_test.go:2800 (ownership table entry with exact comment text), scaffold_test.go:2312/1933-1974/3457-3458 (test references), index.ts:1897 (plugin remediation message, with MANIFEST_PATH confirmed at line 100), and Spec 005 FR-023 — every citation verified accurate against HEAD, and the embedded/deployed reviewer-capabilities.yaml byte-identity was confirmed via matching file hashes. Recommend exact line citations plus verbatim quotes as the standard for ownership/behavior-change proposals so reviewers verify rather than trust.

## spec-review-20261102T013522-jay-flowers

When a design decision is strengthened mid-flight (e.g., expanding a CLI flag-conflict set from three to four flags), the operative artifacts (spec delta FRs, tasks) usually get updated, but the proposal's restatements — What Changes items and the Done-means acceptance summary — are easy to miss because they are prose context rather than normative text. In OpenSpec changes, after any design-level strengthening, grep every artifact in the change directory for each restatement of the acceptance contract (conflict sets, preservation guarantees, file lists); the proposal is what reviewers verify against. Caught in the init-override-stubs-gitignore-sync spec review: proposal.md omitted --stealth from the --overrides conflict set (lines 70 and 106-107) while design D5, SC-FR-012, and task 4.2 all carried four conflicts.

## spec-review-20261102T013539-jay-flowers

OpenSpec spec-review iteration fixes must propagate to every sibling artifact that enumerates the same information. Observed in init-override-stubs-gitignore-sync iteration 2 (2026-11-01): the iteration-1 fix that added task 6.4 (docs/architecture.md Managed-files refresh) was applied to tasks.md only; proposal.md's What Changes item 10 and Impact Modified list still omitted docs/architecture.md, resurfacing as a MEDIUM cross-artifact documentation-impact inconsistency in the next review iteration. When a review fix adds, removes, or re-scopes a task, sweep the sibling artifacts — proposal What Changes/Impact file lists, design Decisions/Goals, spec delta numbering headers — for enumerations covering the same files and requirements, and update them in the same fix.

## spec-review-20261102T033337-jay-flowers

When an OpenSpec change carries a MODIFIED-entry scenario that falsifies predecessor behavior (e.g. host-fallback-provenance's 'Host source with empty profile uses host model' superseding advisor-host-model-fallback's 'Non-advisor with empty profile rejected'), the tasks.md test mapping must pin the new scenario's exact GIVEN — including the fixture that distinguishes it (here: the empty-profile review matrix). ADDED-requirement scenarios routinely get named sub-tests, but MODIFIED-entry scenarios are easily left to an ambiguous 'mirror the predecessor block' instruction that breaks down as soon as another sub-test deviates from the predecessor's fixture convention, leaving the falsified text without a regression lock. Reviewer check: for every MODIFIED/REMOVED scenario named in the design's supersession rationale (D6-style), confirm some task specifies the fixture under which the old outcome would be observable pre-fix.

## spec-review-20261102T151743-jay-flowers

When reviewing an OpenSpec delta whose MODIFIED entries supersede a predecessor change's text, verify two chains before approving. First, the MP-014 numbering chain: the predecessor's 'reserved for future' range must be consumed exactly by the successor's allocation — host-fallback-provenance reserved RD-FR-038..048, and split-host-resolution-failure-classes allocates RD-FR-038 while re-reserving 039..048 — and a repo-wide grep for the allocated id must show no competing claim (verified clean for RD-FR-038 on 2026-11-02). Second, predecessor-text fidelity: read the predecessor delta and diff the restated requirement scenario-by-scenario to confirm the MODIFIED entry changes only the clauses the change intends (matching the header's 'narrows only X' claim), carries every other scenario forward verbatim, and ends with an accurate Previously paragraph. On split-host-resolution-failure-classes both chains held: all nine RD-FR-037 scenarios carried forward with only the failure clause narrowed, the Advisor Host-Model Fallback requirement inherited its unnumbered shape faithfully from advisor-host-model-fallback through host-fallback-provenance, and both Previously paragraphs accurately described the superseded contracts.

## spec-review-freshness-20261029T061542-jay-flowers

uf_unleash_detect_resume reports a completed spec review as incomplete (spec_review: false, resume_from: spec_review) when spec artifacts gain any working-tree changes beyond tasks.md checkbox edits after the approving specs-mode dispatch was recorded — even when the checkpoint claims the step complete and the approving artifact exists with an ancestor-or-equal head SHA. On opsx/uf-fix-ci (October 2026) the specs council approved at commit 83ca1562, then implementation made accuracy edits to the spec delta (adding the bucket field to the pinned gh pr checks invocation), the design's deviation inventory, and the proposal, all held staged for /uf.finale; detect_resume consequently flagged the spec review stale. Two facts resolve the flag: the code-mode council at the current HEAD with uncommitted: true reviewed the same edited content and approved it, and once /uf.finale commits the staged edits the spec artifacts become git-clean so the recorded ancestor head satisfies freshness again. When the operator has adjudicated both reviews complete, proceed on the operator's work order, document the freshness discrepancy in the session output, and do not re-dispatch a redundant specs council over content the code council already approved at the identical state.

## test-quality-20261029T115915-jay-flowers

Retrospective learnings committed inside a change's PR can prescribe fixes the shipped diff does not actually contain. In the derive-per-run-timeout review (PR #860), three .uf/dewey/learnings/*.md files committed with the change each named a specific fix (pin prompt_bytes to Buffer.byteLength; wire the degraded flag through redispatch; assert whole-KiB floor boundaries), yet none of those fixes appeared in the shipped test or source files. Before APPROVE, a reviewer must diff each in-change learning's prescription against the shipped files: a learning that names a fix pattern documents an open gap, not a closed one. Treat in-diff learnings as claims requiring verification against the diff, not evidence of completion.

