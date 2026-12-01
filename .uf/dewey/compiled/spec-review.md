---
tier: draft
compiled_at: 2026-12-01T21:38:48Z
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

## Consent, Iteration, and Overrides

Spec review findings resolve through a per-finding human consent gate (issue #777, commit eeb7d09, 2026-10-23). Every finding presents four choices: Apply suggested fix / Override & continue / Show more context / Pause & exit. A bulk shortcut consents to all remaining LOW/MEDIUM fixes as **one consented action**; without it, a 15-finding review is 15 sequential questions. HIGH/CRITICAL findings are never fixed autonomously: each needs explicit consent or a recorded override. Session resume re-presents unresolved findings; the iteration cap is 3 per review mode. The first full-pipeline run (2026-10-22) had 15 findings: one HIGH overridden, two fixed, bulk at four.

Overrides carry forward by same file and same root cause. A waived subject re-reported later or in another mode resolves against the recorded override without re-asking; the pilot’s spec-review HIGH override resurfaced as code-review C1/C4. Define the carry-forward rule before the first override, or fresh reviewers re-report waived findings and fix-plus-override cycles exhaust the cap. Two iterations per mode sufficed in the pilot (spec: 15 findings → 6 advisories; code: 8 → 9). Record overrides in checkpoint data to survive compressions, delegate bulk fixes in one prompt, and accept post-approval LOW advisories as recorded. Post-approval edits invalidate approval; remaining advisories concentrate in test-pin hardening, which should be deferred rather than block approval. A changed gate condition stales every surface naming the old one: grep retired phrases repo-wide, fix live citations, and pin new fragments in drift tests.

Review workflow claims at the actual delegation boundary. PR #839 stated that delegated gates surface directly to the human and that paused runs resume from durable state. Its own review recorded that a delegated child could not surface the question-tool prompt, so the parent had to relay the gate, and that tier-routing branches reached before durable state exists need the work-item description supplied again on rerun. A review fix then gave `/uf.unleash` an explicit 1,800,000 ms timeout but left `/uf.finale` at the silent 600,000 ms default despite its every-run commit-approval gate. On re-review, grep the load-bearing clause and check **every call site** to which the fix applies, not just the example in the original finding. [code-review-20261026T194936-jay-flowers, code-review-20261027T135925-jay-flowers]

## Delta and Task Contracts

The delta is the durable record: input contracts and failure modes **MUST** live in the spec delta even when `design.md` and `tasks.md` document them. Design and tasks are derivations; reviewers and archive readers diff the delta. `fix-review-dispatch-recovery` had fully tested negative-input handling documented only in design/tasks. Every new tool **and** every parameter added to an existing tool needs malformed, nonexistent, and expired-state scenarios where applicable, especially for identifiers resolving into ephemeral temp directories. PR #776’s RD-FR-027 added `correlation_id` to existing `dispatch_status` and `consolidate_dispatch` without the mirrored rejection scenario despite Zod UUID validation and a test. Coverage follows the input contract, not tool novelty. Enumerate success, failure, and abort paths, and define matching rules concretely.

- **Modify the capability that owns the requirement.** If a change alters another capability’s active requirement, list that capability under Modified Capabilities and ship a `## MODIFIED Requirements` delta restating the affected requirement. Plugin registration does not determine spec ownership. In #877, an ADDED-only review-dispatch delta left conflicts with `build-review-prompts` FR-004’s 11-section structure and FR-013’s 2 MiB limit; a task also changed the warning pinned by `fetch-pr-review-context` FR-010. [openspec-20261030T194248-jay-flowers]
- **Give every amended MUST both implementation and test work.** For each new or changed scenario in a fix loop, find an implementation task and a test task that name it. In `model-matrix-delegation` iteration 3, MM-FR-001’s pre-merge credential-population check appeared in the spec and task 2.4’s test list, but completed tasks 2.1–2.3 did not implement it in `loadModelMatrix`. The test row alone made the plan look complete. [openspec-20261031T231019-jay-flowers]
- **Use spec FRs as the contract of record; verify shipped behavior separately.** Issue #676 correctly said the heavy-cap security-sensitive advisory was HIGH: FR-006 and the code agreed, deliberately making it surface in the verdict reason under Constitution V. Task 2.3’s MEDIUM was stale. [issue-triage-20261102T025837-jay-flowers]
- **Scope tasks to every consumer surface.** Find instruction consumers by grepping for the tool name, then check every hit for the changed fields. An upstream sync inventory missed `speckit-workflow/SKILL.md` and its mirror; an absence grep could not detect that those files never mentioned `task_classification`. Include MCP/Zod tool-discovery descriptions as well as internal comments: RD-FR-037 made the registered `dispatch_agent_run` tier default conditionally inaccurate even though the input schema shape was unchanged. [opsxspawn-subtask-classification-params-20261026T023822-jay-flowers, review-dispatch-20261102T033334-jay-flowers]

## Artifact-Claim Verification

- **Payload fields:** Verify names against implementation. A docs-accuracy change must not carry forward the text it corrects: `fix-triage-issue-dispatch-docs` nearly reinstated a nonexistent `reference` field its own design D2 refuted.
- **“Previously:” baselines:** Diff a MODIFIED requirement’s restated MUSTs against the prior change’s delta (Dewey indexes them). Verify paths, call-site counts, and section names against the working tree. Glob respects `.gitignore`, so use directory reads under `.opencode/test/` and `.specify/scripts/`.
- **Counts and removals:** Recount per handler against the diff before filing; heterogeneous handlers cause off-by-one errors. For removals, grep for zero remaining. Reconciliation notes do not apply themselves: `ts-plugin-coverage-gate` left two conflicting attributions of 94.58% in one proposal. After correcting an enumeration, grep for or delete stale count adjectives.
- **Terminology and retrofits:** Verify the real pattern first (`satisfies PluginModule`, not “default function returning `server()`”). Grep all artifacts in one pass, including every restating task, widened docs task, and constitution-verification summary.
- **Learnings are the correction record, not the correction.** Capturing one neither amends an artifact nor discharges a finding. Before merge, amend refuted claims (PR #733); before opening the PR, verify each learning naming a defect in the change’s artifacts was fixed or explicitly waived. Defer-to-future holds only when out of scope (#729).
- **Treat same-PR learnings as a list of known gaps to verify, not as proof of what ships.** For each added learning about the change, grep the final artifacts for the mechanism and verify the reported defect or contradiction against the final diff. Fix it, verify which account is correct, or explicitly record a justified deferral. PR #868’s own learnings pointed to three of four Guard findings (the D3 `baseRepository` error, R4 fresh-budget dead end, and incomplete pin-test coverage); the fourth was already adjudicated as a trade-off. The timeout change still discarded a degraded flag and dropped a failed-restore branch described in its learnings. The init-sentinel change likewise shipped a brittle exact-string guard, an overclaim about scaffold coverage, and an unscheduled sentinel-present/binary-missing test alongside learnings about those gaps. Mid-change notes describe the state at capture time; the final diff determines whether the finding remains. [code-review-20261026T194936-jay-flowers, code-review-20261029T115041-jay-flowers, code-review-20261029T115913-jay-flowers, retrospective-discipline-20261025T200958-jay-flowers]

## Documentation Gates and Audits

- **Classify documentation obligations at spec time.** Compare the proposal’s Impact/Behavior statement with the broken baseline. A user-visible behavior delta triggers both the repo-local `AGENTS.md` docs-issue gate and the constitution’s Cross-Repo Documentation website-issue gate; “internal tooling” is not an enumerated exemption. In-place prose and scaffold edits do not replace the CHANGELOG entry or either tracking issue. Record both issue numbers in the CHANGELOG and proposal Impact, or document a per-surface exemption grounded in the enumerated categories. The correlation-release precedent recorded Docs #808 and `unbound-force/website#319`; #872 exposed the anti-pattern of deferring classification to PR time. [documentation-gate-20261030T194929-jay-flowers]
- **Restore the full disposition record.** A fix for missing per-file dispositions must reproduce the documented table shape: one row for every assessed file, including explicit “No change” rows. The `unleash-interactive-clarify` fix followed the #739 precedent rather than answering only the cited gap. [documentation-gate-20261027T011423-jay-flowers]
- **Make the file-by-page matrix explicit.** Restate the delta’s file scope verbatim and enumerate each file × page pair. A “matching the documented semantics of X” scenario must have a referent on the target page. The reviewer-capabilities delta required symmetric seeding and survival coverage for both review-config files in `docs/architecture.md` and `docs/configuration.md`; task 2.2 named only `.uf/reviewer-capabilities.yaml` for the latter, where neither file’s survival semantics were documented. [documentation-completeness-20261031T135827-jay-flowers]
- **Verify tracking issues offline against the delta, commands, tool schemas, and user-facing docs.** Check that the cited FR range exists and matches the claim, grep commands for new behavior and absence of the superseded path, read the relevant MCP contracts, then grep `docs/` for the claimed gap. For #717, FR-001–008 matched, all three commands required `consolidate_dispatch` exactly once and prohibited direct `finalize_review_dispatch`, and `consolidate_dispatch` was missing from user-facing usage and architecture docs. The schemas exposed the dual-mode provenance contract and kind-native result enums (triage: VALID/INVALID/NEEDS-CLARIFICATION; feedback: ACCEPT/AUTHOR-DECIDES). [issue-triage-20261102T023725-jay-flowers]
- **Audit the target’s actual tool seams and scaffold owner.** In #756, `speckit.testreview.md` used per-run `invoke_agent`, manual consolidation (§3.5), and direct `finalize_review_dispatch` (§3.7), so checks premised on `dispatch_review_runs` or `consolidate_dispatch` were vacuous. The real gap was the unnamed source of child-submitted findings, unlike `uf.review-pr`’s named no-provenance retrieval path. Verify the §3.6 lesson pipeline on its own terms: `submit_lesson_proposal` accepts `information`, `tag`, and optional `category`, not `reference`; `prepare_lesson_learning` returns information, a generated `sibling-*` tag, and category `"reference"`. The command’s `scaffolded by gaze v1.4.6` marker identifies a Gaze-owned mirror, enforced by Gaze’s `TestEmbeddedAssetsMatchSource`, not an in-repo `uf.*` mirror. [review-dispatch-20261102T013048-jay-flowers, review-dispatch-20261102T013050-jay-flowers]

## Test Evidence and Common Finding Classes

Spec review catches different defect classes than code review. The most-missed delta elements are error-path scenarios and algorithm-level specificity: on 2026-06-22, 3 of 5 Divisor agents independently flagged missing temp-file cleanup on user abort, and 2 of 5 flagged underspecified PR-template matching. Other classes include preservation-contract false positives (carried values are LOW advisories; the finding is untracked follow-up debt), defense-in-depth ambiguity (which layer rejects which input class), unanchored security MUSTs, and untestable escape hatches (a bypass parameter needs a testable invalid-use example). Unified-diff blob hashes can prove mirror-pair byte identity; a mismatch proves drift despite green drift tests.

- **Verify coverage at the stated test level.** A checked box is a claim, not evidence. In PR #860, task 4.3 promised an integration test for per-entry tier bases, but `per_run_timeout_tiers` appeared only in unit/schema suites and never in the dispatch integration suite. Grep the suite at the required level for distinctive tokens before crediting coverage. [openspec-tasks-20261029T132816-jay-flowers]
- **Check sibling suites before filing a missing-pin finding.** The RD-CF-001 metadata tests did not need to duplicate RD-CR-002’s existing output assertions for `(correlation_id <id>)` and `(correlation_id none)`; status and consolidation suites already pinned explicit-ID precedence, malformed-ID rejection, and explicit-ID retrieval. Cite the existing assertion when accepting that split. [review-dispatch-20261031T003540-jay-flowers]
- **Enumerate structured error codes and their consumers.** Grep tests for every production discriminant; a 94% statements floor missed `manifest_write_failed`, the only unpinned code among ten in PR #882. For verdict-affecting codes, also grep for every matcher/tokenizer and trace the new value through its logic. In PR #920, `host_model_structural` has a model token but no availability token or `_not_found` suffix, so it does not trigger `availabilityError()`; `host_model_unavailable` still does. This preserves the UNAVAILABLE versus INCONCLUSIVE distinction if such an error reaches a persisted run; the observed early exits wrote no run file. [review-dispatch-20261031T025137-jay-flowers, review-dispatch-20261102T174750-jay-flowers]
- **Pin duplicated numeric bounds behaviorally.** If a pure module must mirror a limit owned by an impure or frozen module, import the owning schema in the test and assert `safeParse(LOCAL_BOUND)` succeeds and `safeParse(LOCAL_BOUND + 1)` fails. This catches drift in either direction without source-text regexes or a new scaffold asset. PR #860 used this approach for `MAX_TIMEOUT_MS` versus `TimeoutSchema`. [review-dispatch-20261029T134604-jay-flowers]

## Dispatch Contracts: Persistence, Validation, and Recovery

- **Review the full writer-to-finalizer path.** `consolidate_dispatch` explicitly maps `PersistedRunData` into the strict `DispatchRunSchema`; it does not validate raw run JSON as that schema. Run-file-only audit fields such as timeout provenance can stay on disk and be read by `dispatch_status` without entering the finalization payload. Document the intentional omission at the mapping site; undefined keys are omitted by JSON serialization, and passing unknown keys into the strict schema would fail. [review-dispatch-20261028T231752-jay-flowers]
- **Distinguish legitimate nullable fields from missing identity.** Finalization must accept a null `resolved_parent_variant` when the writer and schema permit it, but still require `resolved_parent_model` and cross-check it against `reported_model`. The overly strict variant check caused real INCONCLUSIVE verdicts (Dewey PR #135). Conversely, #901/RD-FR-037 was a writer defect: host-source dispatch had to record null requested model/provider/model ID/variant and a non-null resolved parent model on successful lookup. The fix reused `resolveHostModel`, bypassed review-matrix profiles for host source, returned sanitized retryable `host_model_unavailable` on resolution failure, and cancelled on abort without weakening the finalizer. Test legitimate nulls through artifact persistence, isolate the identity field in rejection tests, and use a scratch-session consolidation test to catch runs that dispatch successfully but cannot finalize. Sync the live plugin and scaffold copy byte-for-byte before expecting `TestEmbeddedAssets_MatchSource` to pass. [review-dispatch-20261031T221004-jay-flowers, review-dispatch-20261102T060902-jay-flowers]
- **Validate before storing and mirror the entire downstream constraint set.** OpenCode 1.19.0 did not enforce plugin tool arg schemas host-side. `submit_review_findings` and `submit_lesson_proposal` therefore validate inside `execute` and store nothing on failure. Invalid submissions previously surfaced only at finalization, after the children were gone. Consolidation now excludes invalid harvested submissions and warns, mirrors both per-run and aggregate 512-finding limits, and bounds diagnostics to 20 lines. In that fix loop, the parent filed docs issue #892 because children could not file issues; fixes went to `cobalt-crush-dev`, all included reviewers were re-dispatched under a fresh correlation ID, and iteration 1 moved REQUEST CHANGES to APPROVE WITH ADVISORIES. [review-dispatch-20261101T004131-jay-flowers]
- **Do not mistake a correlation lookup for a consistent session.** In the observed first-wins metadata bug, reusing a resolved correlation wrote new run files but retained the first plan in `session-metadata.json`; finalization rejected runs with no included plan entry and persisted no artifact. Compare run mode/timestamps against metadata. The verified recovery was to reproduce with a permitted mechanical retry, back up metadata, restore mode, profile, genuine planner entries, and coverage from the actual dispatch arguments, then retry identical consolidation within the two-retry bound. The finalizer still computes the verdict from the actual run files. [review-dispatch-20261019T161123-jay-flowers]
- **Gate archive-then-replace success on durable persistence.** A non-null executor return is insufficient if writes are best-effort. DR-FR-002/#771 sets `persisted` only after temp-write-and-rename; on failure, restore the archived run and report an error, with operator intervention required if restoration also fails. The regression makes the directory read-only from the child-prompt hook after archival, then checks both the reported outcome and the disk state, including the stranded case where only the superseded copy remains. [review-dispatch-20261102T011839-jay-flowers]
- **Keep backend swaps behind stable tool contracts and audit co-consumers.** The #755 design first extracted structured prose parsing into `read_assessment_fields`, allowing a later swap to validated payload fields without changing commands. Do not delete the shared labeled-field extractor when migrating that tool: `parseCoverageAttestation` still uses it for RD-FR-035 and has its own five-case suite. Recount adaptation scope against the tree; the shared test file had grown from the issue’s cited 31 cases to 41. [review-dispatch-20261102T014741-jay-flowers, review-dispatch-20261102T014744-jay-flowers]

## Evidence Delivery, Bounds, and Traceability

- **Trace each cap to the path that enforces it.** The 8 MiB `captureReviewDiff` cap bounds local writes, not PR ingestion: `fetch_pr_review_context` persists the complete PR diff under base FR-005. A spec covering both paths must state the PR-side bound explicitly rather than borrowing the local cap. [review-dispatch-20261030T211012-jay-flowers]
- **Use a bounded index, on-demand retrieval, and coverage attestation for large diffs.** Above 1,500 lines, #877’s local manifest delivery replaces inline diff text with a versioned, mode-`0o600` sidecar containing a SHA-256 digest, hunk-aligned chunks under a 256 KiB budget, deterministic `<path>#<index>` IDs, and relevance hints that guide but do not filter. `read_diff_chunk` confines reads to validated manifest paths, checks integrity fail-closed, and wraps output in untrusted-evidence delimiters. `Files Reviewed` is surfaced by consolidation as a quality advisory, and a named 300-second retrieval allowance prevents smaller prompts from shortening run windows. Golden tests preserve byte-identical inline prompts at or below the threshold. The design follows the council-review-action and session-notes manifest precedents. [review-dispatch-20261031T003108-jay-flowers]
- **Share both a threshold and its measurement.** Capture warnings and manifest routing import `DIFF_THRESHOLD` and `countDiffLines` from the same pure module, eliminating disagreement over a trailing empty segment. Test 1,500/1,501 lines from both sides and interpolate `MAX_CHUNK_BYTES` in rendered prose and tool descriptions instead of duplicating the literal. [review-dispatch-20261031T025130-jay-flowers]
- **Ship budget enforcement with its audit trail.** RD-FR-027/#751 surfaced per-run token usage ahead of prompt/evidence trimming (#770). Per-run token/context enforcement must emit `budget_skipped` in consolidation rather than dropping reviewers, preserve evidence delimiters and sibling/commit/SHA-256 provenance when truncating, and bound aggregate evidence across files and reviewers, not just each file. [review-dispatch-20261102T011427-jay-flowers]
- **Give captured evidence an explicit delivery slot.** A returned `checks[].output` field did not reach bash-denied reviewers reliably through `pre_flight_results`: prose instructions left formatting to the model and missed exit-0 advisory evidence. Render a separate `rendered_output` section in the tool beside `rendered` and insert it verbatim. Include executed checks (`exit_code` non-null) with non-whitespace output regardless of status. Fence untrusted multiline text with a `text` info string and a backtick run of `max(3, longest input run + 1)` so a line cannot close the block and masquerade as a heading or verdict. [preflight-declared-output-20261103T184626-jay-flowers]
- **Mirror instruction-layer traceability in the artifact schema.** Convention-pack citations were required in prose, but v1/v2 verdict findings had no `rule_id` and disallowed extra properties. An optional per-finding `rule_id` makes grounded citations auditable without forcing fabricated ones; top-level `convention_pack_used` cannot identify which of several auto-loaded packs motivated a finding. [review-dispatch-20261102T043556-jay-flowers]

## Security-Sensitive Classification

- **Keep one deterministic implementation.** Extract path → category / `security_sensitive` / `user_facing` classification into a tested pure `.opencode/lib/` primitive with thin plugin wrappers. Duplicated plugin implementations or model-reasoned prose can drift and silently assign security-relevant changes to lighter review; a shared function makes tier-routing decisions reproducible and auditable. [review-dispatch-20261102T025750-jay-flowers]
- **Inventory all consumers before narrowing a flag.** `security_sensitive` forces the heavy tier, auto-adds `divisor-adversary`, and emits a HIGH advisory if the heavy tier is capped. Go’s `internal/` and `cmd/` layout markers are not security signals: the broad segment rule flagged ordinary logic and scaffold files, while removing it without replacement could de-escalate `internal/gateway/` or `internal/sandbox/`. Use security-relevant subsystems and content-bearing path signals such as auth, credential, or crypto; update the live and scaffold copies together. Over-classification wastes review capacity; under-classification weakens the gate. [review-dispatch-20261102T035423-jay-flowers, review-dispatch-20261102T035428-jay-flowers, review-dispatch-20261102T035430-jay-flowers]
- **Test each classifier term with a hit and a near miss.** A true `api/auth.ts` fixture exercised the category route, not the overbroad path-segment term. A negative fixture such as `internal/scaffold/assets/x.md` would catch the broad match where line coverage or an unrelated positive outcome would not. [review-dispatch-20261102T035435-jay-flowers]

## History

- June 22: 3/5 agents flagged temp-file cleanup on abort — first most-missed-elements evidence (error paths, algorithm specificity).
- October 7: plugin terminology drift (`satisfies PluginModule`) caught after reaching five locations.
- October 14–17: count discipline; as-recorded advisories; the learning-vs-artifact gap (#729, #733); defense-in-depth; preservation contracts.
- October 19–20: field-name verification; retrofit sweeps; unanchored validation MUSTs; delta-carries-input-contracts (#751, PR #776).
- October 22: two-anchor review; escape-hatch testability; gate-change sweep; first full-pipeline run validated bulk shortcut and carry-forward.
- Policy: pre-Oct-22 auto-fix LOW/MEDIUM plus HIGH/CRITICAL dead-stop (REMOVED) → per-finding consent gate (issue #777, eeb7d09, Oct 23).
