---
tier: draft
compiled_at: 2026-12-02T20:12:24Z
compiled_by: dewey-distill-auto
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
topic: spec-review
synthesis_model: gpt-6.2-sol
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

Do not generalize session resume to every pipeline entry point: PR #839 showed that pre-branch tier-routing variants have no durable state and require the work-item description again on rerun, and that a delegated child cannot surface a question-tool prompt directly, so the parent had to relay the spec-review gate. [code-review-20261026T194936-jay-flowers]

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

On re-review, identify the pattern behind each fix and grep the changed surfaces for every parallel instance, not just the sites on the original finding list. [code-review-20261027T135925-jay-flowers]
In PR #839, the first delegation gained an explicit `1800000` ms timeout while the second retained the silent 600,000 ms default, even though its commit-approval gate fires every run and the same-PR learning generalized the rule to every prescribed delegation. [code-review-20261027T135925-jay-flowers]
For a consumer-side contract sweep, start with every reference to the tool name and check each hit for the required fields; an absence search for obsolete wording cannot catch a silent omission, as the `task_classification` gap in the speckit-workflow skill and its scaffold mirror showed. [opsxspawn-subtask-classification-params-20261026T023822-jay-flowers]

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

If a change alters an active requirement owned by another capability, list that capability under Modified Capabilities and ship a `## MODIFIED Requirements` delta for it; tool registration does not determine spec ownership, and an ADDED-only delta elsewhere leaves the old MUST in force. [openspec-20261030T194248-jay-flowers]
In issue #877, the review-dispatch delta conflicted with build-review-prompts FR-004 and FR-013 on prompt structure and the 2 MiB cap, while a task changed warning text pinned by fetch-pr-review-context FR-010. [openspec-20261030T194248-jay-flowers]

For every MUST added or amended during review, verify that the task list names both the implementation surface and the test; a test row alone cannot make an already-completed implementation satisfy a new rule. [openspec-20261031T231019-jay-flowers]
MM-FR-001's credential-population check reached task 2.4's test list without reopening an implementation task for the pre-merge check in `loadModelMatrix`. [openspec-20261031T231019-jay-flowers]
A checked box is also not proof of the stated test level: in PR #860, `per_run_timeout_tiers` appeared in unit and schema tests but not in the dispatch integration suite that task 4.3 called for. [openspec-tasks-20261029T132816-jay-flowers]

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

Treat same-PR retrospectives as a gap inventory: for each added learning that describes this change, grep the shipped artifacts for the mechanism and verify the claim against the final diff; the learning may describe an intermediate state, and a contradiction needs resolution rather than an assumption that either side is stale. [code-review-20261026T194936-jay-flowers, code-review-20261029T115041-jay-flowers, code-review-20261029T115913-jay-flowers]
PR #868's own learnings led reviewers straight to three surviving defects—in the base-repository lookup, fresh-budget path, and pin-test coverage—while the remaining determinism deviation had already been adjudicated as a trade-off. [code-review-20261029T115041-jay-flowers]
The timeout change likewise still discarded the degraded flag and omitted the failed-restore branch that its retrospectives had identified. [code-review-20261029T115913-jay-flowers]
Before merging, backfill in-scope corrections or record why they are deferred in the change itself; the init-sentinel retrospective surfaced an overly exact not-invoked guard, a comment overstating the scaffold test's fidelity, and an unscheduled sentinel-present/binary-missing scenario. [retrospective-discipline-20261025T200958-jay-flowers]

When a default becomes conditional, audit registered tool parameter descriptions as well as internal comments, even if the input schema's shape is unchanged; RD-FR-037's host exception left a tier-default claim stale on the tool discovery surface. [review-dispatch-20261102T033334-jay-flowers]
When a read is described as bounded, trace the enforcement point on each delivery path: the 8 MiB capture cap bounds local diff writes, but `fetch_pr_review_context` persists the full PR diff under FR-005, so a cross-path requirement needs an explicit PR-path bound. [review-dispatch-20261030T211012-jay-flowers]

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

Enumerate new error discriminants from production return sites and look for a direct assertion on each, rather than relying on aggregate coverage; PR #882's manifest reader and builder had assertions for nine of ten new codes, with `manifest_write_failed` missing despite a 94% statements floor. [review-dispatch-20261031T025137-jay-flowers]
Before filing a missing output-channel assertion, check sibling suites: the forward-correlation tests used metadata, but existing tests pinned the text summary and validation-failure form, explicit-ID precedence, malformed-ID rejection, and explicit-ID retrieval. [review-dispatch-20261031T003540-jay-flowers]
If a pure module must duplicate a numeric limit owned by a frozen schema module, put an executable pin in the tests: the owning schema must accept `LOCAL_BOUND` and reject `LOCAL_BOUND + 1`, catching drift in either direction without adding a production dependency or scaffold asset. [review-dispatch-20261029T134604-jay-flowers]

## Documentation Gates and Issue Triage

Classify documentation gates at spec time from the proposal's Impact/Behavior statement, not at PR time under an ad hoc “internal-tooling” exemption. [documentation-gate-20261030T194929-jay-flowers]
A user-visible behavior change relative to the broken state triggers both the repo-local docs-issue gate and the constitution's website-issue gate, even when the visible surfaces are updated in place; commit to the CHANGELOG entry and both issues, record their numbers in the entry and proposal Impact, or document per-surface exemptions grounded in the enumerated categories. [documentation-gate-20261030T194929-jay-flowers]
Restore the full documented gate disposition table when fixing an incomplete record: every assessed file gets a row, including explicit “No change” dispositions, as in the #739 precedent. [documentation-gate-20261027T011423-jay-flowers]
Documentation tasks must restate the delta's file scope verbatim and enumerate the file-by-page pairs they cover; grep the target page for the semantics that a “matching” scenario presupposes. [documentation-completeness-20261031T135827-jay-flowers]
The reviewer-capabilities survival review found that a task dropped `.uf/review-matrix.yaml` from one of the two required pages, and that page did not yet explain either file's survival semantics. [documentation-completeness-20261031T135827-jay-flowers]

For offline docs-issue triage, verify the FR range and behavior in the referenced delta, grep the command files for both current and superseded patterns, inspect the MCP tool schemas for tool-contract claims, and then grep user-facing docs to confirm the gap. [issue-triage-20261102T023725-jay-flowers]
Issue #717 passed those checks: FR-001 through FR-008 matched, all three commands required exactly one `consolidate_dispatch` call and prohibited direct `finalize_review_dispatch`, the schemas exposed the dual-mode provenance and kind-native result enums, and the tool was absent from user-facing usage and architecture docs. [issue-triage-20261102T023725-jay-flowers]
Use the delta as the contract and verify against shipped code before correcting an issue based on `tasks.md`: issue #676 correctly said HIGH for the heavy-tier-cap security advisory, even though task 2.3 still said MEDIUM. [issue-triage-20261102T025837-jay-flowers]

Derive a data-flow audit checklist from the target command's actual tool calls, and use scaffold provenance to find the mirror owner. [review-dispatch-20261102T013048-jay-flowers, review-dispatch-20261102T013050-jay-flowers]
For #756, speckit-testreview uses per-run `invoke_agent`, manual consolidation, and direct `finalize_review_dispatch`, so checks premised on `dispatch_review_runs` or `consolidate_dispatch` were vacuous; the real gap was the unnamed source of parent-harvested findings, and the lesson pipeline needed checking at its actual seams. [review-dispatch-20261102T013048-jay-flowers, review-dispatch-20261102T013050-jay-flowers]
The lesson submission schema has no `reference` field; `prepare_lesson_learning` supplies that value as a category, and the command's “scaffolded by gaze v1.4.6” marker identifies the mirror as a gaze asset rather than an in-repo copy. [review-dispatch-20261102T013048-jay-flowers, review-dispatch-20261102T013050-jay-flowers]

## Review-Dispatch Contracts and Recovery

Trace each field from producer to persistence, projection, and consumer; a field on disk is not automatically part of the finalization payload. [review-dispatch-20261028T231752-jay-flowers]
Consolidation explicitly maps `PersistedRunData` into strict `DispatchRunSchema`, so run-file-only audit fields can remain outside the strict schema and undefined fields can be omitted by serialization; document intentional omissions at the mapping site. [review-dispatch-20261028T231752-jay-flowers]
For instruction-layer features that must be auditable, add the corresponding artifact field in the same change: pack citations remained prompt-only because the strict review-verdict finding schema had no per-finding rule reference. [review-dispatch-20261102T043556-jay-flowers]
An optional `rule_id` preserves grounded citations without inducing fabricated ones, and a top-level `convention_pack_used` cannot identify which of several co-loaded packs motivated a finding. [review-dispatch-20261102T043556-jay-flowers]

Do not rely on host-side argument validation at a persistence boundary: OpenCode 1.19.0 accepted missing severity and unknown keys, so the submission tools must `safeParse` inside execution, return field errors, and store nothing invalid. [review-dispatch-20261101T004131-jay-flowers]
The defensive consolidation layer must mirror both entry shape and downstream cardinality, excluding invalid submissions with warnings and capping per-run and consolidated findings at the finalizer's 512 limit with bounded diagnostics. [review-dispatch-20261101T004131-jay-flowers]
In that fix loop, the parent filed docs issue #892 because children could not, and each fix iteration redispatched the included reviewers with a fresh correlation ID. [review-dispatch-20261101T004131-jay-flowers]

Keep persistence, dispatcher provenance, and finalizer validation aligned per run source: a successful host run requires a resolved parent model matching the reported identity, but a null resolved parent variant is valid when the provider reports none. [review-dispatch-20261031T221004-jay-flowers, review-dispatch-20261102T060902-jay-flowers]
RD-FR-037 fixed a dispatcher-side gap by reusing `resolveHostModel` for host runs, leaving requested model/provider/model ID/variant null, bypassing the review-matrix profile, and distinguishing retryable host lookup failure from cancellation. [review-dispatch-20261102T060902-jay-flowers]
Pin acceptance through provenance-carrying consolidation and artifact persistence, not just the per-run executor; isolate identity rejection by supplying a non-null secondary variant, and use the default null-variant fixture to exercise acceptance. [review-dispatch-20261031T221004-jay-flowers, review-dispatch-20261102T060902-jay-flowers]
Keep the live plugin and scaffold asset byte-identical; if the edit and mirror sync are in separate phases, the drift test is expected to be red until the mirror is synced. [review-dispatch-20261102T060902-jay-flowers]

When a new error value can feed verdict logic, enumerate consumers that compare or tokenize it and trace both the new and neighboring values through the actual predicates. [review-dispatch-20261102T174750-jay-flowers]
In PR #920, `availabilityError` sees “model” but no availability token in `host_model_structural`, so it does not classify structural trouble as availability, while `host_model_unavailable` still does; early exits did not persist a run file, making this a latent verdict property rather than an observed bug. [review-dispatch-20261102T174750-jay-flowers]

A reused correlation ID can leave first-dispatch session metadata alongside newer run files, causing consolidation to reject included reviewers against the old plan and return INCONCLUSIVE without persisting an artifact. [review-dispatch-20261019T161123-jay-flowers]
Confirm the mismatch between run mode/timestamps and `session-metadata.json` with the permitted mechanical retry; the verified recovery backed up the metadata, restored the exact mode, profile, planner-issued entries, and coverage from the session's dispatch call, then retried identical consolidation so the finalizer computed the verdict from real runs. [review-dispatch-20261019T161123-jay-flowers]
In archive-then-replace recovery, require an explicit `persisted` result set only after write-temp-then-rename; a non-null executor return is not proof of a durable replacement. [review-dispatch-20261102T011839-jay-flowers]
DR-FR-002 restores the archived run on replacement failure and reports operator intervention if restoration also fails; the regression test makes the session directory read-only after archiving and checks both the reported outcome and the preserved prior file under `superseded/` when no active file remains. [review-dispatch-20261102T011839-jay-flowers]

## Evidence Delivery, Budgets, and Classification

For large diffs, use a bounded index in the prompt, confined on-demand retrieval, and an attestation of what was consumed. [review-dispatch-20261031T003108-jay-flowers]
Issue #877 keeps prompts byte-identical at or below 1500 lines with golden tests; above that threshold it persists a versioned, mode `0o600` manifest with a SHA-256 digest, deterministic hunk-aligned chunk IDs, a 256 KiB chunk budget, and persona hints that guide but never filter coverage. [review-dispatch-20261031T003108-jay-flowers]
`read_diff_chunk` validates the manifest path and integrity, rules out arbitrary file reads, and wraps chunks as untrusted evidence; consolidation surfaces **Files Reviewed** as an advisory, and `MANIFEST_RETRIEVAL_ALLOWANCE_MS` adds 300 seconds so smaller prompts do not shorten review windows. [review-dispatch-20261031T003108-jay-flowers]
Share the threshold and the measurement function, not just the constant: shared `DIFF_THRESHOLD` and `countDiffLines` keep the capture warning and manifest switch aligned despite trailing newlines, with 1500/1501 boundary tests; interpolate `MAX_CHUNK_BYTES` into rendered descriptions instead of restating the literal. [review-dispatch-20261031T025130-jay-flowers]

Ship budget enforcement and its audit trail together: show budget-skipped reviewers as `budget_skipped` in consolidation, cap aggregate evidence per run rather than relying on per-file bounds, and preserve provenance (sibling identity, commit, and digest) and untrusted-evidence delimiters when trimming. [review-dispatch-20261102T011427-jay-flowers]
The recovery change deliberately shipped token-use observability through RD-FR-027 before deferring prompt and evidence trimming to issue #770. [review-dispatch-20261102T011427-jay-flowers]

A captured field is not delivered evidence until the report template has a place for it: render `rendered_output` alongside the execution table, insert it verbatim in a named pre-flight section, and include every executed check with non-whitespace output, including exit-zero advisories, so bash-denied reviewers receive it in `pre_flight_results`. [preflight-declared-output-20261103T184626-jay-flowers]
For multiline untrusted Markdown output, use a `text` fence with one more backtick than the longest run in the output, with a minimum of three, so output cannot terminate the block and pose as report structure. [preflight-declared-output-20261103T184626-jay-flowers]

For structured child output, put prose extraction behind a stable tool contract first, then switch the backend to validated persisted fields without changing command callers. [review-dispatch-20261102T014741-jay-flowers]
Before deleting an old backend, check co-consumers: issue #755's swap for `read_assessment_fields` must retain labeled-field extraction for `parseCoverageAttestation` under RD-FR-035, and the affected suite had grown from the issue's 31 cases to 41. [review-dispatch-20261102T014744-jay-flowers]

Use one tested pure path classifier with thin wrappers for tier routing and reviewer selection; duplicate implementations and model-interpreted prose can silently under-classify security-sensitive changes. [review-dispatch-20261102T025750-jay-flowers]
Before narrowing security-sensitivity inputs, enumerate all consumers: the flag forces the heavy tier, adds the Adversary reviewer, and emits a HIGH advisory when the heavy tier is capped. [review-dispatch-20261102T035423-jay-flowers, review-dispatch-20261102T035430-jay-flowers]
Go's `internal/` and `cmd` layout markers are not security signals: prefer security-relevant subsystems such as gateway or sandbox and meaningful path keywords, preserving coverage for those packages as broad layout matches are removed from the live and mirrored classifier. [review-dispatch-20261102T035423-jay-flowers, review-dispatch-20261102T035428-jay-flowers, review-dispatch-20261102T035430-jay-flowers]
Pin each routing-rule term with a dedicated positive and near-miss fixture; a positive auth fixture and line coverage did not exercise the overbroad directory rule, while an ordinary scaffold asset makes a useful negative case. [review-dispatch-20261102T035435-jay-flowers]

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
