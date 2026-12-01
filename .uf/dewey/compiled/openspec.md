---
tier: draft
compiled_at: 2026-12-01T21:28:30Z
compiled_by: dewey-distill-auto
sources:
  - openspec-quality-20261010T161811-jay-flowers
  - openspec-design-drift-20261010T172633-jay-flowers
  - openspec-design-accuracy-20261010T172636-jay-flowers
  - openspec-design-drift-20261010T172837-jay-flowers
  - openspec-design-drift-20261010T185928-jay-flowers
  - openspec-20261014T151540-jay-flowers
  - openspec-20261014T165538-jay-flowers
  - openspec-20261014T165542-jay-flowers
  - openspec-20261014T171108-jay-flowers
  - openspec-20261014T171114-jay-flowers
  - openspec-20261015T123102-jay-flowers
  - openspec-20261015T164725-jay-flowers
  - openspec-20261016T222131-jay-flowers
  - openspec-20261016T222135-jay-flowers
  - openspec-20261016T222137-jay-flowers
  - openspec-20261017T031902-jay-flowers
  - openspec-20261017T033621-jay-flowers
  - openspec-20261017T222142-jay-flowers
  - openspec-20261017T222144-jay-flowers
  - openspec-20261019T164204-jay-flowers
  - opsxrouter-pattern-codification-2026-10-19-openspec-20261019T212030-jay-flowers
  - openspec-20261019T223604-jay-flowers
  - openspec-20261020T001116-jay-flowers
  - openspec-20261020T001444-jay-flowers
  - openspec-20261020T001452-jay-flowers
  - openspec-20261020T113857-jay-flowers
  - openspec-20261020T114849-jay-flowers
  - openspec-20261020T124802-jay-flowers
  - openspec-20261020T125032-jay-flowers
  - openspec-20261020T140943-jay-flowers
  - openspec-20261020T161825-jay-flowers
  - openspec-20261020T170545-jay-flowers
  - openspec-20261022T180734-jay-flowers
  - openspec-20261022T224959-jay-flowers
  - openspec-20261022T225010-jay-flowers
  - openspec-supersession-20261022T225016-jay-flowers
  - openspec-20261022T225029-jay-flowers
  - openspec-20261023T120151-jay-flowers
  - openspec-20261023T120157-jay-flowers
  - openspec-20261016T191152-jay-flowers
  - openspec-20261026T182018-jay-flowers
  - openspec-20261027T154816-jay-flowers
  - openspec-20261027T154826-jay-flowers
  - openspec-20261030T194255-jay-flowers
  - openspec-20261031T135823-jay-flowers
  - openspec-20261031T145545-jay-flowers
  - openspec-20261031T181043-jay-flowers
  - openspec-20261031T181045-jay-flowers
  - openspec-20261031T213216-jay-flowers
  - openspec-20261031T213223-jay-flowers
  - openspec-20261031T221010-jay-flowers
  - openspec-20261101T174938-jay-flowers
  - openspec-20261101T192327-jay-flowers
  - openspec-20261102T033331-jay-flowers
  - openspec-20261102T033332-jay-flowers
  - openspec-20261102T033333-jay-flowers
  - openspec-20261102T151734-jay-flowers
  - openspec-20261102T151736-jay-flowers
  - openspec-20261102T194531-jay-flowers
  - openspec-20261102T211404-jay-flowers
  - openspec-20261102T211406-jay-flowers
  - openspec-20261104T141205-jay-flowers
  - openspec-20261104T141211-jay-flowers
  - openspec-delta-review-20261031T213214-jay-flowers
  - openspec-deltas-20261027T011426-jay-flowers
  - openspec-deltas-20261027T011440-jay-flowers
  - openspec-tasks-20261104T141214-jay-flowers
  - openspec-workflow-20261030T211019-jay-flowers
  - spec-conventions-20261102T200843-jay-flowers
  - spec-governance-20261031T221006-jay-flowers
  - spec-governance-20261101T174940-jay-flowers
  - spec-governance-20261101T192325-jay-flowers
  - spec-review-20261102T033336-jay-flowers
topic: openspec
synthesis_model: gpt-6.2-sol
---

# OpenSpec

## Current State (November 2026)

### Change lifecycle and artifact discipline

A change’s artifacts—`proposal.md`, `design.md`, `tasks.md`, and `specs/` deltas—form one contract. When a design decision evolves during implementation, grep the whole change directory for the old terminology and update every reference. In `fetch-pr-review-context`, D2 replaced BunShell template literals with `Bun.spawn` argument arrays; review still flagged stale references as MEDIUM intent drift even though the implementation was superior. A decision that reverses a proposal mechanism must be reconciled in the same change (`unleash-tier-routing` D6).

Check `[P]` markers for same-file collisions across the whole task group, and repeat the check whenever a task is added; late reconciliation tasks are the usual culprit. Keep coverage modality identical across proposal, design, and tasks: tests for a new observable surface should be MUST in all three. In `fix-tui-git-output-leak`, a design-level “MAY add a test” and a conditional task created a legitimate skip path. Existing tests cannot cover a field that does not yet exist, and “No test changes required” must be judged against the new surface, not just the one removed.

The delta spec is the durable baseline; `design.md` archives with the change. Compare design definitions with the requirements derived from them, and annotate verbatim-pinned blocks with the superseding task ID when verification amends them. Mechanically derive embedded validation commands, such as `rg` ban-list regexes, from the canonical token list. Pin evidence-recording obligations to a concrete artifact: “the change record” is ambiguous. Verify cross-change constraint and risk-register claims that something “was corrected” against both files.

Trace proposal bullets that change observable behavior to ADDED or MODIFIED requirements, not merely to design decisions and tests. `unleash-interactive-clarify` specified conditional `resolved_by`/`source` validation in the proposal, design, and tasks but not the delta, leaving rejection tests stronger than the durable contract. For a “verbatim except designed clauses” promise, diff the delta against the actual predecessor and match each change to the declared clause inventory; this verified exactly four intended changes in that review. If inherited wording and a new requirement name the same entity differently, reconcile them within that budget—for example, by adding a parenthetical alias for the Step 4 “spec auto-fix consent gate” / “per-finding spec review decision gate.” [openspec-deltas-20261027T011426-jay-flowers, openspec-deltas-20261027T011440-jay-flowers]

The constitution is v1.4.0 with six principles (V: Security by Default; VI: Deterministic Execution, 2026-10-14). Stacked changes inherit their predecessor’s Constitution Alignment template, including its principle count; re-derive the section from the current version on every amendment. `fix-dispatch-verdict-derivation` assessed only I–IV. `/uf.finale` must commit untracked `openspec/changes/` artifacts with the implementation edit. `fetch-pr-review-context` remains the gold-standard exemplar for trust boundaries, `O_EXCL` temp files, retryable errors, warnings, and coverage.

A Dewey learning records a defect; it does not repair it. When a retrospective prescribes a bounded fix to the current change, add an owning task and make the fix in the same iteration. `accept-variantless-parent-model` recorded the remedy for its ID-less ADDED requirement while still shipping the omission and a design rationale the learning refuted. Once archived, that omission would require another change to repair. [spec-governance-20261101T192325-jay-flowers, openspec-20261101T174938-jay-flowers]

### Capability inventory and the two ledgers

The October baseline had three main specs under `openspec/specs/`: `ci`, `graphthulhu-distribution`, and `review-council`, alongside roughly 150 unarchived changes. Normative requirements therefore live in two ledgers: main specs and active change deltas. Before creating a capability, search `openspec/specs/`, `openspec/changes/archive/`, and every active change’s deltas. A parallel `review-dispatch-consolidation` capability fragmented `dispatch-finalization`; placement is cheap to rename at review time but becomes a migration after archive.

Derive the proposal’s New/Modified/Removed inventory from the shipped deltas, not from conceptual impact. Check both directions: every declared capability must have a matching delta, and every delta must be declared under its exact capability name. The current convention is `specs/<capability>/spec.md`; older changes use `specs/<capability>.md`, and one change can use both layouts. Search both when inspecting predecessors or allocations. A Speckit architectural spec under top-level `specs/` is not an OpenSpec baseline. `openspec validate` does not reconcile proposal prose with delta directories; the mismatches in `replicator-version-floor` and `reviewer-capabilities-init-survival` illustrate why this is a manual check. See **Open Conflicts** for classification when the only baseline is pending. [openspec-20261027T154816-jay-flowers, openspec-20261027T154826-jay-flowers, openspec-20261031T135823-jay-flowers, openspec-20261031T145545-jay-flowers, openspec-20261102T033332-jay-flowers, openspec-20261102T194531-jay-flowers]

Keep a plugin’s tool requirements in the capability that owns its surface; for example, `plugin-tools` in `finale-token-reduction` governs the `uf-finale` tools. Extend that capability rather than introducing duplicate per-tool governance, or explicitly reconcile the earlier delta as in `fix-tui-git-output-leak`. The command name alone is not an ownership key: `run-plan-command` and `run-pipeline-plan` both describe the same command surface, but `update-run-pipeline-plan` targets the former because its predecessor delta actually owns the four requirement headings being changed. [openspec-20261102T194531-jay-flowers, openspec-20261026T182018-jay-flowers]

### Requirement-ID allocation and the spec-writing overlay

IDs are allocation-managed, not free-form. The October 23 registry of record (`openspec-20261023T120151`) listed `RD-FR-001..008` in `review-council-multi-model-fanout`, `RD-FR-009..018` as reserved, `RD-FR-019..024` allocated to review-matrix deltas in the `optional-profile-models/specs/review-matrix.md` numbering note, `RD-FR-025..027` in `fix-review-dispatch-recovery`, and `DR-FR-001..003` in `dispatch-recovery`. Its then-next-free range was `RD-FR-028+`; a new prefix band needs an explicit numbering note.

Do not use that snapshot as a current next-free pointer: later examples include `RD-FR-028`, `RD-FR-032`, and `RD-FR-037`, and allocation notes are unevenly applied. Some changes use a single note for multiple deltas, and some allocating changes lack notes. Before allocating, grep all live and pending deltas in both layouts for actual IDs and reservations. The same check applies to legacy bands: `fetch-pr-review-context` already had `FR-001..010` plus `FR-013..016` from its extension, and `ci-causality-soft-gate` reserves `FR-001..004` for `pre-flight`. [openspec-20261101T174938-jay-flowers, openspec-20261102T033333-jay-flowers, openspec-20261102T194531-jay-flowers, spec-conventions-20261102T200843-jay-flowers]

Honor explicit reservations. If base IDs live in an unarchived change, reference them without renumbering or coordinate before either archives. The legacy unqualified `FR-NNN` scheme in `dispatch-review-runs` coexists with the prefixed scheme; qualify legacy references with the change name because `FR-007` visually collides with `RD-FR-007`. IDs are load-bearing: tool descriptions and plugin source comments cite them. A renumbering sweep must include deltas, tasks, design, proposal, `CHANGELOG`, and `.uf/dewey/learnings/`; stale citations feed Dewey retrieval and mislead future reviewers.

Native OpenSpec headings can pass strict validation while violating the repo’s MP-002/MP-013/MP-014 overlay. Check delta header comments and allocation notes explicitly, and verify requirement bodies open with the prescribed `**ID: <CAP>-FR-NNN** This requirement MUST be satisfied.` line. A MODIFIED entry must retain the predecessor’s ID. If a legacy requirement genuinely never had one, record that exception in the allocation header rather than silently propagating it; `dispatch_agent_run Tool` is the precedent, and `Advisor Host-Model Fallback` illustrates the gap persisting through successive restatements. [spec-conventions-20261102T200843-jay-flowers, openspec-20261102T151734-jay-flowers, openspec-20261102T151736-jay-flowers]

For a genuinely new ADDED requirement, allocate the next available ID and rerun `openspec validate --strict`, even if an orphan MODIFIED predecessor used the same name without an ID. Archive matches by requirement name, not ID; the no-renumbering rule protects existing IDs, not omissions in newly established requirements. The ID line fits the 500-character ADDED description budget, as `RD-FR-028` and `RD-FR-032` demonstrate. Likewise, scenario-name continuity checks apply to MODIFIED entries against the canonical spec, not to ADDED entries. Use one canonical scenario name per behavior in an ADDED entry and record lineage in design prose rather than duplicating equivalent scenarios under two names. [openspec-20261101T174938-jay-flowers, openspec-20261101T192327-jay-flowers, spec-governance-20261101T192325-jay-flowers]

### Reviewing MODIFIED and REMOVED deltas

Find each target by its exact `### Requirement:` heading and owning capability. When the baseline is unarchived, verify the heading verbatim against the predecessor’s actual delta, not just the registry. For `update-run-pipeline-plan`, the four anchors—Per-Item Pipeline Protocol, Gate Relay Protocol, Guardrails, and Progress Tracking—were in `run-plan-command/specs/run-plan-command.md`, with no corresponding main capability yet. Search both delta layouts and check ordering comments in the relevant files. [openspec-20261026T182018-jay-flowers, openspec-20261102T033332-jay-flowers]

A MODIFIED block replaces the **entire requirement**, including its scenario set. Diff prose, ID, and Given/When/Then scenarios against the requirement being replaced. Carry forward acceptance coverage for retained clauses, or document why a scenario is deliberately dropped. `model-matrix-delegation` copied the predecessor’s delegation-tool prose but dropped 14 of 16 scenarios; `unleash-pipeline-hardening` → `delegation-skill-enforcement` demonstrates carrying preserved scenarios forward alongside new ones. A “Previously:” paragraph is not a substitute for scenario coverage. [openspec-20261031T181043-jay-flowers, openspec-20261031T181045-jay-flowers, openspec-delta-review-20261031T213214-jay-flowers, openspec-20261031T213223-jay-flowers]

Stacked MODIFIED deltas perform one-level absorption; absorb the full chain’s text, record archive ordering in design Risks or proposal Dependencies, or prefer all-ADDED deltas where they do not leave conflicting requirements live. Validation resolves against `openspec/specs/`, not pending changes. When a pending predecessor owns an anchor, add an explicit post-predecessor task to rerun validation and recheck the anchors; verify inter-delta consistency directly in the meantime.

Before restating a requirement, grep **all** active changes for the exact heading and its ID, not just the named origin and extension. Include every same-name predecessor in the ordering constraint or reconcile its delta in place. Archive applies each full replacement at that change’s own gate with no cross-change ordering guard. Ordering alone cannot compose two stale replacements: whichever archives last can undo the other change’s clause. In `fix-uf-finale-ci-poll-gh-schema` versus `review-dispatch-diff-manifest`, the two `FR-006` replacements could revert either the corrected `exceeds_threshold` wording or the corrected `ci_pending` rule. Rebase onto the combined contract and pin the resulting order; if the search finds only an orphan MODIFIED entry and no original ADDED requirement, do not assume changing the order can establish the missing anchor. [openspec-20261102T211404-jay-flowers, openspec-20261102T211406-jay-flowers, spec-governance-20261031T221006-jay-flowers, spec-governance-20261101T174940-jay-flowers, spec-review-20261102T033336-jay-flowers]

### Supersession, cross-capability claims, and archive gates

Archive syncs only the archiving change’s own delta, and strict validation cannot detect semantic contradictions across capabilities. A same-name MODIFIED block cannot retire text under a different heading: an over-strict clause in `Review Dispatch Artifact` survives a correction to `Finalization Model Validation`. For each claimed supersession, locate the heading above the stale clause and either amend the actual pending source, ship a MODIFIED/REMOVED delta targeting that exact requirement, or narrow the supersession claim. An ADDED-only delta under a new capability does not retire the old MUSTs. [openspec-20261031T221010-jay-flowers, spec-governance-20261031T221006-jay-flowers, openspec-20261030T194255-jay-flowers]

Compile the Supersedes list mechanically: grep all of `openspec/changes/` for distinctive mechanism names, option labels, and scenario phrases. Include every normative carrier, not just the defining requirement. `spec-review-per-finding-gate` missed consent-gate MUSTs pinned in `unleash-deterministic-tools`. To supersede a clause inside a sibling-defined requirement, give the change a MODIFIED section or an explicit task owning the registry edit; “the archive step” is not an executable owner.

When a change behaviorally alters another capability’s MUST, carry a MODIFIED delta for that capability; `derive-per-run-timeout` does this for `DR-FR-002`. A design acknowledgment is not enough. Also verify factual claims about another capability against its actual base text: `review-dispatch-diff-manifest` scoped `build-review-prompts`’ 2 MiB cap to the inline path without restating the governed requirement, asserted a PR-diff persistence cap where the base required the complete diff without a byte cap, and extended a timeout provenance record without restating the requirement that enumerated it. Restate the governed text unless it demonstrably leaves the extension point open. [openspec-20261030T194255-jay-flowers, openspec-workflow-20261030T211019-jay-flowers]

Normative citations inherit the cited requirement’s supersession chain. Include relevant pending modifiers of cited requirements in the archive-order audit, not just the direct predecessors of the new change’s MODIFIED entries. `host-fallback-provenance`’s `RD-FR-037` citation of `RD-FR-008` depended on `accept-variantless-parent-model`’s variant-or-null wording, not the original both-non-null wording, so the order also needed to name that change. [openspec-20261102T033331-jay-flowers]

Record supersession where the archive-time reader will see it: put `superseded-by` annotations at the stale requirement lines in the affected sibling delta, pin order in the proposal’s Sequencing section, and use explicit deferred-validation tasks (the `unleash-direct-review-dispatch` / `unleash-deterministic-tools` task 9.2/9.3 pattern). The in-place annotation is the order-independent enforcement point; a note only in the superseding change is not read by the sibling’s archive step. Deferred tasks run at the deferring change’s own gate: “after X archives, re-verify anchors” works when X is pinned first, but “before Y archives, annotate Y’s delta” cannot fire if Y archives first. Verify quotations against the sibling delta before recording them.

Merge deduplication and compatibility aliases need the same reconciliation. PR #745 absorbed `persist_unleash_summary` into `write_unleash_summary`: the alias preserved registration, not the three- versus eight-parameter contract, `FR-006`’s call-site instructions, or error-code semantics. An alias or “merged/deduplicated” comment without a proposal Sequencing bullet is a review signal. For a merged, unarchived sibling, use a targeted MODIFIED/REMOVED delta or explicitly sequence and assign deferred reconciliation; a code-only fix can still leave whichever spec archives second contradicting the implementation. [openspec-20261016T191152-jay-flowers]

### Ripple sweeps and self-audits

Every round-N contract amendment must re-trigger the ripple sweep. Maintain a per-term checklist covering sibling deltas, earlier tasks, governance docs, and scaffold mirrors. `unleash-tier-routing` round 3 missed a sibling delta that round 2 had already reconciled, leaving contradictory MUSTs. Requirement-ID renumbering also ripples into stored learnings.

When a review follow-up replaces an earlier rule, grep the change and its tests for retired algorithm names, thresholds, and token counts. Update or cross-reference the earlier task, state the final decision and explain the failed first revision, and revise both test names and scenario premises. In PR #949, `review-dispatch-consumer-bounds` switched from overlap coefficient ≥ 0.5 with a four-token floor to Jaccard ≥ 0.3 with a six-token floor. An old “fewer than half of the smaller proposal’s tokens” premise no longer implied non-merge: two 100-token sets sharing 49 tokens have Jaccard ≈ 0.32. “Fewer than four tokens” also survived in a test name. [openspec-20261104T141211-jay-flowers, openspec-tasks-20261104T141214-jay-flowers]

Keep tasks phases numbered in execution order and design decisions in numeric order. Before moving or renumbering, grep for `task N.M` and `design DN` citations. In PR #949, phases ran 1, 2, 3, 5, 4 and D7 preceded D6. Moving D6 above D7 preserved its references; renumbering phases to match the true execution order affected only `tasks.md`. Prefer a physical reorder when it preserves execution order; renumber when the identifiers themselves contradict that order. [openspec-20261104T141205-jay-flowers, openspec-20261104T141211-jay-flowers, openspec-tasks-20261104T141214-jay-flowers]

When a change introduces a convention pack, add a self-audit that checks every new MUST against every governed artifact in the same diff. In `model-matrix-delegation`, the new MP-001..MP-024 pack exposed its own change’s inconsistent allocation headers and IDs (including missing reserved ranges and sibling locations), invalid `[P]` markers, a missing exact task path, missing per-phase suite checkpoints, and no task to register the pack in `AGENTS.md`’s Convention Packs inventory. Check scenario preservation separately even when the replacement prose looks verbatim. [openspec-20261031T213216-jay-flowers, openspec-20261031T213223-jay-flowers]

## Open Conflicts

### Classifying a capability whose only baseline is unarchived

- **Main-spec rule:** A proposal’s Modified entry requires a matching installed capability in `openspec/specs/` and a corresponding MODIFIED requirement delta. Where the baseline does not cover the area and the delta is ADDED-only, declare the exact shipped capability as New. [openspec-20261027T154816-jay-flowers, openspec-20261027T154826-jay-flowers, openspec-20261031T135823-jay-flowers, openspec-20261031T145545-jay-flowers]
- **Pending-ledger rule:** A capability already claimed by an unarchived change counts as existing for proposal classification and should be declared Modified; check actual anchors against the owning predecessor delta even if the main registry has no entry. [openspec-20261102T194531-jay-flowers, openspec-20261026T182018-jay-flowers]

## History

- Oct 10 — `fetch-pr-review-context` set the artifact-quality bar; a same-day design-drift cluster established that decision evolution must propagate to every artifact.
- Oct 14 — `[P]` collision and coverage-modality lessons; first supersession gotchas (`fix-tui-git-output-leak`’s MUST-NOT-write versus `finale-token-reduction`’s live MAY/SHOULD).
- Oct 15 — Stacking framed with 26+ unarchived changes and a hard archive-order dependency; validation deferral moved from proposal prose into an explicit task.
- Oct 16 — PR #745’s compatibility-alias dedup produced the four-point pattern: MODIFIED/REMOVED deltas anchored to sibling text, Sequencing bullets with pinned order, deferred-validation task 9.2, and `superseded-by` annotations where scope permits.
- Oct 17 — Trigger-location asymmetry explained: deferred tasks fire only at the deferring change’s gate, so guarding a sibling’s archive needs the task 9.3 order pin. `command-prose-pilot` supplied the regex-derivation and design-vs-spec term checks.
- Oct 19 — `fix-review-dispatch-recovery` was found to have assigned `RD-FR-009..011` in `optional-profile-models`’ reserved `RD-FR-009..018` range.
- Oct 20 — The collision was fixed by renumbering to `RD-FR-025..027` and sweeping Dewey learnings in the same commit; constitution re-derivation, capability-registry checks, learning-as-memory-not-remediation, and ripple sweeps were captured.
- Oct 22 — Second-ledger framing consolidated; mechanical Supersedes enumeration via distinctive-literal grep and proposal/delta capability mismatch checks.
- Oct 23 — The registry map of record codified the allocation-managed `RD-FR` namespace (then-next-free `RD-FR-028+`); the correlation-release review produced the MODIFIED Requirements remedy.
