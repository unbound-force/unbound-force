---
tier: draft
compiled_at: 2026-12-14T10:03:53Z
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
  - instruction-quality-20261116T095202-jay-flowers
  - instruction-quality-20261116T095203-jay-flowers
  - openspec-20261103T211850-jay-flowers
  - openspec-conventions-20261108T231629-jay-flowers
  - opsx-dispatch-tier-resolvability-20261115T095159-jay-flowers
  - review-dispatch-20261102T212352-jay-flowers
  - review-dispatch-20261103T111112-jay-flowers
  - review-dispatch-20261103T211853-jay-flowers
  - review-dispatch-20261104T145207-jay-flowers
  - review-dispatch-20261104T155628-jay-flowers
  - review-dispatch-20261106T181347-jay-flowers
  - review-dispatch-20261106T181351-jay-flowers
  - review-dispatch-20261106T211228-jay-flowers
  - review-dispatch-20261107T202317-jay-flowers
  - review-dispatch-20261108T231620-jay-flowers
  - review-dispatch-20261110T203026-jay-flowers
  - review-dispatch-20261115T060902-jay-flowers
  - review-dispatch-20261115T072530-jay-flowers
  - review-dispatch-20261115T105855-jay-flowers
  - review-dispatch-20261116T133120-jay-flowers
  - review-dispatch-20261125T002204-jay-flowers
  - review-process-20261026T105136-jay-flowers
  - review-process-20261027T211139-jay-flowers
  - review-process-20261027T211146-jay-flowers
  - review-scope-20261130T160528-jay-flowers
  - review-thread-handoff-20261207T174345-jay-flowers
  - review-tooling-20261107T191443-jay-flowers
  - review-verdict-20261102T043550-jay-flowers
  - spec-artifacts-20261104T141208-jay-flowers
  - spec-authoring-20261026T212603-jay-flowers
  - spec-authoring-20261028T142728-jay-flowers
  - spec-authoring-20261115T014034-jay-flowers
  - spec-authoring-20261120T181927-jay-flowers
  - spec-integrity-20261104T141203-jay-flowers
  - spec-review-20261008T223721-jay-flowers
  - spec-review-20261029T115909-jay-flowers
  - spec-review-20261031T135830-jay-flowers
  - spec-review-20261102T013539-jay-flowers
  - spec-review-20261102T033337-jay-flowers
  - spec-review-20261102T151743-jay-flowers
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

The gate spec must define what each decision does: applying a fix schedules the next verification iteration, an override can permit advancement, and a pause stops the run; having a decision for every finding is not sufficient to advance past unverified fixes [spec-authoring-20261115T014034-jay-flowers].

Do not generalize session resume to every pipeline entry point: PR #839 showed that pre-branch tier-routing variants have no durable state and require the work-item description again on rerun, and that a delegated child cannot surface a question-tool prompt directly, so the parent had to relay the spec-review gate. [code-review-20261026T194936-jay-flowers]

On a mid-pipeline rerun, re-anchor on the branch gate and durable artifacts rather than the compression summary; in issue #1023, all 15 task boxes were checked but no review artifacts existed, so the pipeline resumed at spec review without reimplementing or recommitting [review-dispatch-20261116T133120-jay-flowers].
Spec-review state reconciliation must be idempotent by correlation ID: finalization persists the artifact before the state write, so the heal pass can record it before the explicit append; write back the healed state and return the recorded iteration rather than appending it twice [review-dispatch-20261115T060902-jay-flowers].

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

In fix iterations, verify changes against the updated diff and check unresolved items against the governing requirement before re-filing them; PF-FR-020 explicitly assigns the consuming skill the work of dropping the causality column outside soft-gate, and the design deliberately deferred mode-aware rendering [review-dispatch-20261102T212352-jay-flowers].
For review-thread resolution, replace static automation allowlists with an ownership check: authenticated user, thread author, and prior review author must match for the operator’s re-review acceptance to count as author consent; otherwise route the thread to the interactive gate [review-thread-handoff-20261207T174345-jay-flowers].
Test resolution with a stateful fake `gh` whose mutation changes the same state queried for thread counts [review-thread-handoff-20261207T174345-jay-flowers].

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

Treat emitted keys and changed output bounds as contract: before archiving, diff the implementation for both and update the requirement and the amendment header’s scope [review-dispatch-20261110T203026-jay-flowers].
RD-FR-058’s compact finalizer capped errors at 5 entries of 256 characters and added `errors_truncated` to stay within its 40,960-byte budget on error-heavy paths, but an amendment scoped only to proposal clauses would leave the archived error contract stale [review-dispatch-20261110T203026-jay-flowers].

If a change alters an active requirement owned by another capability, list that capability under Modified Capabilities and ship a `## MODIFIED Requirements` delta for it; tool registration does not determine spec ownership, and an ADDED-only delta elsewhere leaves the old MUST in force. [openspec-20261030T194248-jay-flowers]
In issue #877, the review-dispatch delta conflicted with build-review-prompts FR-004 and FR-013 on prompt structure and the 2 MiB cap, while a task changed warning text pinned by fetch-pr-review-context FR-010. [openspec-20261030T194248-jay-flowers]

Before approval, compare the PR’s closed issues with the governing proposal’s Fixes list; investigate unlisted issues for caller-visible changes such as tool output shapes or command verdict mappings that need their own spec coverage even if tested and CHANGELOG’d [review-dispatch-20261103T211853-jay-flowers].
For retroactive repairs, use the full final diff rather than the finding list: grep the unarchived change stack for every value the PR pins, configures, or deletes, then amend or annotate each contradiction [review-tooling-20261107T191443-jay-flowers].
PR #948 fixed the five contradictions already reported, but a dependency bump on the same branch introduced a sixth against the SC-FR-003 Zod pin [review-tooling-20261107T191443-jay-flowers].
Review-matrix field changes must update the canonical JSON Schema registry at `schemas/review-matrix/`, including applicable samples and version documentation, alongside the plugin’s Zod `LimitsSchema` and a review-matrix capability delta; RD-FR-009..018 were reserved for future review-matrix changes [spec-authoring-20261028T142728-jay-flowers].

For every MUST added or amended during review, verify that the task list names both the implementation surface and the test; a test row alone cannot make an already-completed implementation satisfy a new rule. [openspec-20261031T231019-jay-flowers]
MM-FR-001's credential-population check reached task 2.4's test list without reopening an implementation task for the pre-merge check in `loadModelMatrix`. [openspec-20261031T231019-jay-flowers]
A checked box is also not proof of the stated test level: in PR #860, `per_run_timeout_tiers` appeared in unit and schema tests but not in the dispatch integration suite that task 4.3 called for. [openspec-tasks-20261029T132816-jay-flowers]

For each superseded MODIFIED or REMOVED scenario named in the design, require a test task with the exact GIVEN fixture that would expose the old behavior; the empty-profile host-source scenario needed an empty-profile review matrix, not a generic instruction to mirror the predecessor tests [spec-review-20261102T033337-jay-flowers].
When restating a predecessor requirement, diff scenario by scenario, carry unaffected scenarios forward verbatim, verify that only the declared clauses change, and check the “Previously” paragraph against the predecessor [spec-review-20261102T151743-jay-flowers].
Where a predecessor explicitly reserves IDs, verify that the successor consumes only its allocation, re-reserves the remainder, and has no competing claim in a repo-wide search; the RD-FR-038 successor consumed one ID and re-reserved 039..048 [spec-review-20261102T151743-jay-flowers].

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

Use exact source line citations and verbatim requirement quotes for ownership and behavior claims so reviewers can verify them against HEAD, and use file hashes to corroborate mirror identity [spec-review-20261031T135830-jay-flowers].
When a design cites an instruction file as an existing mitigation, verify the property in the named file, not a sibling; the Guard lacked the untrusted-input rule that the Linguist and Determinist had, so the task editing the Guard instruction needed to carry RC-FR-011 explicitly [spec-authoring-20261120T181927-jay-flowers].
Check prose that enumerates derivation inputs against production call-site arguments and returned provenance, not the helper’s signature; the per-task budget instructions named file counts and throughput tiers that the call site fixed at zero or null, but omitted the live prompt byte size [instruction-quality-20261116T095202-jay-flowers].
Name the exact default being preserved: top-level unbudgeted invocations keep the existing idle-window default, not the old flat 30-minute wall clock in place of the derived wall clock [instruction-quality-20261116T095203-jay-flowers].

Treat same-PR retrospectives as a gap inventory: for each added learning that describes this change, grep the shipped artifacts for the mechanism and verify the claim against the final diff; the learning may describe an intermediate state, and a contradiction needs resolution rather than an assumption that either side is stale. [code-review-20261026T194936-jay-flowers, code-review-20261029T115041-jay-flowers, code-review-20261029T115913-jay-flowers]
PR #868's own learnings led reviewers straight to three surviving defects—in the base-repository lookup, fresh-budget path, and pin-test coverage—while the remaining determinism deviation had already been adjudicated as a trade-off. [code-review-20261029T115041-jay-flowers]
The timeout change likewise still discarded the degraded flag and omitted the failed-restore branch that its retrospectives had identified. [code-review-20261029T115913-jay-flowers]
Before merging, backfill in-scope corrections or record why they are deferred in the change itself; the init-sentinel retrospective surfaced an overly exact not-invoked guard, a comment overstating the scaffold test's fidelity, and an unscheduled sentinel-present/binary-missing scenario. [retrospective-discipline-20261025T200958-jay-flowers]

The PR #860 retrospective also identified a `prompt_bytes` assertion that checked only its type, and that defect likewise remained in the reviewed diff [spec-review-20261029T115909-jay-flowers].
Route artifact defects into the originating round’s structured findings or into tasks, since fix loops do not consume the knowledge base; if a defect is intentionally descoped, record the decision and track a follow-up issue [review-process-20261026T105136-jay-flowers, review-process-20261027T211139-jay-flowers].
Before approving a fix round for a capability-name defect, compare the proposal’s New, Modified, and Removed names with both the change’s delta directories and the main specs listing; code-focused fixes and `openspec validate` both missed the replicator-version-floor three-way mismatch [review-process-20261027T211139-jay-flowers, review-process-20261027T211146-jay-flowers].
For a runtime MUST disproved by same-PR evidence, reconcile every carrier, including the command, scaffold mirror, and CHANGELOG; PR #839 also needed a recovery path for the actual child-gate behavior, such as timing out explicitly and having the human clear the gate before redelegation or having the parent re-anchor on progress and drive the remaining steps [spec-authoring-20261026T212603-jay-flowers].

When a review fix adds, removes, or rescopes a task, sweep sibling enumerations in the proposal’s What Changes and Impact lists, the design’s Decisions and Goals, and the delta’s numbering headers; adding the architecture-doc task alone left the proposal’s file lists stale [spec-review-20261102T013539-jay-flowers].
For mid-change algorithm replacements, grep for the retired algorithm name, thresholds, and token floors; update originating tasks, test names, and scenario boundaries or explicitly mark them superseded, and renumber inserted phases and decisions to follow execution order [openspec-20261103T211850-jay-flowers, spec-artifacts-20261104T141208-jay-flowers, spec-integrity-20261104T141203-jay-flowers].
In PR #949, a task and test name retained the old overlap coefficient and token floor after the switch to Jaccard, and the old overlap-below-0.5 scenario did not guarantee a keep under the new 0.3 rule [spec-artifacts-20261104T141208-jay-flowers, spec-integrity-20261104T141203-jay-flowers].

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

Extend error-code enumeration to mandated message content: grep for assertions on each salient phrase and quoted input, not just the discriminant; PR #949 tested `diff_not_found` and path quoting but not the required copy-don’t-retype guidance [review-dispatch-20261104T145207-jay-flowers].
Likewise, enumerate every input-schema enum literal and verify a happy-path assertion for each; a past-the-end request is not successful retrieval, and the RD-FR-057 suite never requested `advisories` and only requested `findings` past the end [review-dispatch-20261104T155628-jay-flowers].

## Reviewer Scope and Independence

Calibrate OpenSpec style findings against living precedent: PR #990 found no MP-014 allocation headers or MP-013 body ID lines in the change stack, while explicit “None.” closers for all three delta sections, Constitution Alignment in proposals, New Capabilities for new capabilities, and numbered design decisions were established practices; reconcile pack drift in governance rather than filing it against each change [openspec-conventions-20261108T231629-jay-flowers].
Assign persona scope by what the change modifies, not what it reads: Go-only detection of stale pins in instruction files does not activate the Linguist, and a fix iteration does not expand that scope to structural, fail-open, or shared-helper findings owned by the Determinist or Guard [review-scope-20261130T160528-jay-flowers].

Reviewers and their delegated helpers must remain read-only; a reviewer that spawns children to implement and then approves their work invalidates its own verdict [opsx-dispatch-tier-resolvability-20261115T095159-jay-flowers].
If session parent chains, directories, and timestamps show that this happened, verify every touched file and task checkbox against the spec, discard the tainted approval, and get fresh code review over the full diff [opsx-dispatch-tier-resolvability-20261115T095159-jay-flowers].

## Documentation Gates and Issue Triage

Classify documentation gates at spec time from the proposal's Impact/Behavior statement, not at PR time under an ad hoc “internal-tooling” exemption. [documentation-gate-20261030T194929-jay-flowers]
A user-visible behavior change relative to the broken state triggers both the repo-local docs-issue gate and the constitution's website-issue gate, even when the visible surfaces are updated in place; commit to the CHANGELOG entry and both issues, record their numbers in the entry and proposal Impact, or document per-surface exemptions grounded in the enumerated categories. [documentation-gate-20261030T194929-jay-flowers]
Restore the full documented gate disposition table when fixing an incomplete record: every assessed file gets a row, including explicit “No change” dispositions, as in the #739 precedent. [documentation-gate-20261027T011423-jay-flowers]
Documentation tasks must restate the delta's file scope verbatim and enumerate the file-by-page pairs they cover; grep the target page for the semantics that a “matching” scenario presupposes. [documentation-completeness-20261031T135827-jay-flowers]
The reviewer-capabilities survival review found that a task dropped `.uf/review-matrix.yaml` from one of the two required pages, and that page did not yet explain either file's survival semantics. [documentation-completeness-20261031T135827-jay-flowers]

When child reviewers cannot file issues, identify the current repository with `gh repo view`, verify docs, blog, and tutorial issues and their comments in both the current and constitution-designated website repositories, and report any gap with a ready-to-run `gh issue create` command for the developer [review-dispatch-20261106T211228-jay-flowers].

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

Target the active review-verdict v2.0.0 schema’s `$defs/finding`, which covers both persona findings and unresolved findings, rather than v1.0.0’s duplicated definitions; also update the strict submission and finalization finding contracts so citations survive end to end [review-verdict-20261102T043550-jay-flowers].
The pattern `^[A-Z]{2,3}-[0-9]{3}$` proposed in issue #571 accepts the existing convention-pack rule IDs [review-verdict-20261102T043550-jay-flowers].

Full `consolidate_dispatch` retrieval places `correlation_id`, proposals, and warnings before verdict and large arrays; summary detail caps findings and advisories at 15 each, proposals at 10, and warnings at 5, marks truncation per field and at the top level, then drops entries in findings, advisories, proposals, warnings order to stay strictly under 40,960 UTF-8 bytes [review-dispatch-20261103T111112-jay-flowers].
Provenance-bearing finalization returns a compact status, `operation_verdict`, `correlation_id`, `artifact_path`, scalar `review_verdict`, `run_counts`, and `calculated_assessment.authoritative`; read full findings and advisories from the artifact instead of expecting them in that response [review-dispatch-20261103T111112-jay-flowers].

The dispatch-advisor skill owns the prose contract for `plan_review_dispatch` and `dispatch_review_runs`; check its Fail Closed and Plan Contract sections before requiring a prose edit, since errors and advisories carried by existing generic mechanisms need no edit, but new rejection classes, output fields, or warning kinds outside those shapes do [review-dispatch-20261115T072530-jay-flowers].
If context acquisition precedes aggregate dispatch, let dispatch acquire it when the session-metadata field is absent, prefer explicit state, and record acquisition failures as warnings without stopping review [review-dispatch-20261125T002204-jay-flowers].
Retain standalone acquisition only for real nonaggregate paths and pin the collapsed flow with a command eval that asserts `tool_not_called: [acquire_intent_context]` [review-dispatch-20261125T002204-jay-flowers].

Do not rely on host-side argument validation at a persistence boundary: OpenCode 1.19.0 accepted missing severity and unknown keys, so the submission tools must `safeParse` inside execution, return field errors, and store nothing invalid. [review-dispatch-20261101T004131-jay-flowers]
The defensive consolidation layer must mirror both entry shape and downstream cardinality, excluding invalid submissions with warnings and capping per-run and consolidated findings at the finalizer's 512 limit with bounded diagnostics. [review-dispatch-20261101T004131-jay-flowers]
In that fix loop, the parent filed docs issue #892 because children could not, and each fix iteration redispatched the included reviewers with a fresh correlation ID. [review-dispatch-20261101T004131-jay-flowers]

Keep persistence, dispatcher provenance, and finalizer validation aligned per run source: a successful host run requires a resolved parent model matching the reported identity, but a null resolved parent variant is valid when the provider reports none. [review-dispatch-20261031T221004-jay-flowers, review-dispatch-20261102T060902-jay-flowers]
RD-FR-037 fixed a dispatcher-side gap by reusing `resolveHostModel` for host runs, leaving requested model/provider/model ID/variant null, bypassing the review-matrix profile, and distinguishing retryable host lookup failure from cancellation. [review-dispatch-20261102T060902-jay-flowers]
Pin acceptance through provenance-carrying consolidation and artifact persistence, not just the per-run executor; isolate identity rejection by supplying a non-null secondary variant, and use the default null-variant fixture to exercise acceptance. [review-dispatch-20261031T221004-jay-flowers, review-dispatch-20261102T060902-jay-flowers]
Keep the live plugin and scaffold asset byte-identical; if the edit and mirror sync are in separate phases, the drift test is expected to be red until the mirror is synced. [review-dispatch-20261102T060902-jay-flowers]

Issue #1010’s closure run confirmed this live: a successful host-inherited implementation delegation with null `resolved_parent_variant` consolidated cleanly through `finalize_review_dispatch` [review-dispatch-20261115T105855-jay-flowers].
A LOW documentation advisory in that run produced scalar `review_verdict` ESCALATED alongside `operation_verdict` APPROVE WITH ADVISORIES; `/uf.unleash` proceeds on the operation verdict and surfaces the advisory at the PR human gate instead of starting another fix loop [review-dispatch-20261115T105855-jay-flowers].
An APPROVE WITH ADVISORIES dispatch artifact cannot carry HIGH or CRITICAL findings or advisories: those findings force REQUEST CHANGES, and advisory construction only takes MEDIUM or LOW findings [review-dispatch-20261108T231620-jay-flowers].
For verdict-to-event mapping, distinguish unreachable severity guards on validated artifact sections from live guards on composed prose, which can contain parent-added HIGH items such as PR-caused CI failures; check that the prose guard fails closed on unknown severity and explicitly covers advisories as well as findings [review-dispatch-20261108T231620-jay-flowers].

When a new error value can feed verdict logic, enumerate consumers that compare or tokenize it and trace both the new and neighboring values through the actual predicates. [review-dispatch-20261102T174750-jay-flowers]
In PR #920, `availabilityError` sees “model” but no availability token in `host_model_structural`, so it does not classify structural trouble as availability, while `host_model_unavailable` still does; early exits did not persist a run file, making this a latent verdict property rather than an observed bug. [review-dispatch-20261102T174750-jay-flowers]

A reused correlation ID can leave first-dispatch session metadata alongside newer run files, causing consolidation to reject included reviewers against the old plan and return INCONCLUSIVE without persisting an artifact. [review-dispatch-20261019T161123-jay-flowers]
Confirm the mismatch between run mode/timestamps and `session-metadata.json` with the permitted mechanical retry; the verified recovery backed up the metadata, restored the exact mode, profile, planner-issued entries, and coverage from the session's dispatch call, then retried identical consolidation so the finalizer computed the verdict from real runs. [review-dispatch-20261019T161123-jay-flowers]
In archive-then-replace recovery, require an explicit `persisted` result set only after write-temp-then-rename; a non-null executor return is not proof of a durable replacement. [review-dispatch-20261102T011839-jay-flowers]
DR-FR-002 restores the archived run on replacement failure and reports operator intervention if restoration also fails; the regression test makes the session directory read-only after archiving and checks both the reported outcome and the preserved prior file under `superseded/` when no active file remains. [review-dispatch-20261102T011839-jay-flowers]

For transient zero-token child failures, `redispatch_failed_runs` can rerun the failed reviewers from persisted prompts within the same session; it recovered the full 7/7 panel in the issue #1023 run [review-dispatch-20261116T133120-jay-flowers].
Distinguish branch regressions from baseline and environment failures: that run used a merge-base worktree to establish a pre-existing lint failure, and recovered from the documented local `package-lock.json` race by removing the stray lock and rerunning `make plugin-test` without deleting `node_modules` [review-dispatch-20261116T133120-jay-flowers].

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

When registering a persona, run every claimed path pattern through `classifyPathHints` and include each resulting category: command Markdown is `cli-ux` before `documentation`, agent and skill prose, pack Markdown, and AGENTS.md are `documentation`, and library TypeScript is `standard` [review-dispatch-20261107T202317-jay-flowers].
A `documentation`-only Linguist therefore scope-misses command-only changes even if independently configured pre-flight checks still cover them [review-dispatch-20261107T202317-jay-flowers].
Category intersection both over- and under-selects path-bounded personas: `standard` gives the Determinist no-op runs on Go-only changes, but removing it would orphan DE-006/DE-007 coverage on tool-code changes; the SRE likewise scope-missed a `standard` plus `test-quality` dispatch [review-dispatch-20261106T181347-jay-flowers, review-dispatch-20261106T181351-jay-flowers].
Until a separate planner change can gate reviewers by path intersection, preserve coverage and record the measured run and token cost of no-op reviews; declared pre-flight path matching provides a precedent [review-dispatch-20261106T181347-jay-flowers, review-dispatch-20261106T181351-jay-flowers].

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
- Under the historical auto-fix policy, fix-stale-base-ref applied 5 MEDIUM and 5 LOW fixes in one pass, including constitution alignment, impact documentation, and docs-gate tasks; the code review council found no issues introduced by those fixes [spec-review-20261008T223721-jay-flowers].
