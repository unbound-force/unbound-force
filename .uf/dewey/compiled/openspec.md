---
tier: draft
compiled_at: 2026-10-25T16:28:14Z
compiled_by: rits/zai-org/glm-5-3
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
---

# OpenSpec

## Current State (October 2026)

### Change lifecycle & artifact discipline

A change's artifacts — proposal.md, design.md, tasks.md, specs/ deltas — form one contract. When a design
decision evolves during implementation (fetch-pr-review-context D2: BunShell template literals replaced
by Bun.spawn argument arrays), propagate the update to EVERY artifact referencing it: grep all of
openspec/changes/<name>/ for the old terminology — review flags stale references as MEDIUM intent drift
even when the new implementation is superior. A decision that reverses a proposal mechanism must be
reconciled in the same change (unleash-tier-routing D6), and the proposal's Capabilities section must
name exactly the capabilities the delta spec files ship. tasks.md [P] markers require a same-file
collision check across the whole task group, re-run whenever a task is added (late-added
reconciliation tasks are the usual culprit). Coverage modality must be identical across proposal,
design, and tasks: for new observable surface, state the test as MUST in all three —
fix-tui-git-output-leak's design-level "MAY add a test" against a conditional tasks item opened a
legitimate skip path, nothing can already cover a field that does not exist yet, and "No test changes
required" must be evaluated against the NEW surface, not just the removed one.

The delta spec is the durable baseline (design.md archives with the change): diff design term
definitions against the requirements derived from them, and annotate verbatim-pinned blocks with the
superseding task ID when a verification task amends them. Embedded validation commands (rg ban-list
regexes) must be mechanically derived from the canonical token enumeration. Evidence-recording
obligations must pin a concrete artifact destination ("the change record" is polysemous). Cross-change
constraint and risk-register "was corrected" claims are contracts — verify them against both files.

Constitution is v1.4.0 with six principles (V: Security by Default; VI: Deterministic Execution,
2026-10-14). Stacked changes inherit the predecessor's Constitution Alignment template including
its principle count — re-derive the section from the current constitution version on every
amendment (fix-dispatch-verdict-derivation assessed only I-IV). A Dewey learning is the memory of
a defect, not its remediation: apply the prescribed artifact fix in the same iteration — an
unfixed advisory becomes a permanent false statement once the delta archives. /uf.finale must
commit untracked openspec/changes/ artifacts with the implementation edit. Gold-standard exemplar:
fetch-pr-review-context (trust boundaries, O_EXCL temp files, retryable errors, warnings, coverage).

### Requirement-ID allocation

IDs are allocation-managed, not free-form. Registry of record (openspec-20261023T120151):
RD-FR-001..008 in review-council-multi-model-fanout; RD-FR-009..018 reserved and RD-FR-019..024
allocated to review-matrix deltas (numbering note atop optional-profile-models/specs/
review-matrix.md); RD-FR-025..027 in fix-review-dispatch-recovery; DR-FR-001..003 in
dispatch-recovery. Next free: RD-FR-028+; a new prefix band needs an explicit numbering note.

Before allocating IDs or naming capabilities, survey ALL active changes under openspec/changes/ — not
just openspec/specs/ — and honor explicit ID reservations; if base IDs live in an unarchived change,
reference them without renumbering or coordinate before either archives. A legacy unqualified FR-NNN
scheme (dispatch-review-runs) coexists; its FR-007 visually collides with RD-FR-007, so qualify legacy
references with the change name. IDs are load-bearing (tool descriptions and plugin source comments
cite them). Renumbering sweeps must cover spec deltas, tasks, design, proposal, CHANGELOG, AND
.uf/dewey/learnings/ — stale citations feed Dewey retrieval and mislead future reviews.

### Supersession & deferred validation

The archive step syncs only the archiving change's own delta; it never rewrites requirements introduced
by other changes, and per-capability conflict detection stays silent across capabilities. Record
supersession where the archive-time reader looks: annotate the superseded sibling's delta with
superseded-by references at the specific stale requirement lines (the only order-independent
enforcement point), pin archive order in the proposal's Sequencing section, and add deferred-validation
tasks (the task 9.2/9.3 pattern from unleash-direct-review-dispatch / unleash-deterministic-tools). A
note written only in the superseding change's artifacts is never read by the sibling's archive step.

Deferred-validation tasks fire only at the deferring change's own archive gate: "after sibling X
archives, re-verify anchors" is safe when Sequencing pins X first, but "before sibling Y archives,
annotate its delta" never fires if Y archives first; verify quotes against the sibling delta before
recording them. Code-level supersession — a compatibility alias or merge deduplication (PR #745:
persist_unleash_summary absorbed into write_unleash_summary, 3 parameters growing to 8) — creates the
same hazard with no detection signal; an alias preserves the registration surface but NOT the input
contract, and an alias or "merged/deduplicated" code comment with no sequencing bullet in proposal.md
is the detection heuristic. The Supersedes enumeration must be compiled mechanically: grep all of
openspec/changes/ for the retired mechanism's distinctive vocabulary (name, option labels, scenario
phrasings) and name every normative carrier — enumerating definers but missing pinners resurfaces
as a main-spec contradiction (spec-review-per-finding-gate missed unleash-deterministic-tools'
pinned consent-gate MUSTs). To supersede a clause inside a sibling-defined requirement, ship a MODIFIED
Requirements section for it in the superseding change's delta, or an explicit tasks.md item owning the
registry edit — deferring to "the archive step" leaves no executable owner.

### MODIFIED-delta handling

MODIFIED-delta stacking is one-level absorption and archive-order-fragile: absorb the FULL chain's
text, record the ordering constraint in design Risks (or proposal Dependencies), or prefer
all-ADDED deltas. Stacked changes whose deltas target a predecessor's unarchived requirements
cannot pass `openspec validate` until the predecessor archives (validation resolves against
openspec/specs/, not pending changes) — record the deferred validation as an explicit task to
re-run validation and re-check anchors after archive. When the target capability has no main spec
yet, verify inter-delta consistency against the unarchived predecessor's delta directly.

### Unarchived changes as second ledger

openspec/specs/ holds three main specs (ci, graphthulhu-distribution, review-council) while
openspec/changes/ carries ~150 unarchived change directories, so normative requirements live in two
ledgers: live specs/ and prior change deltas. An ADDED-only delta under a new capability leaves the
old MUSTs live, and archive-time merges fold obsolete requirements into live specs as direct
contradictions — record supersession explicitly, and scope stale-reference sweeps to active change
deltas, not just commands, skills, and docs. Before creating a new capability directory, check
openspec/specs/, changes/archive/, and every active change's specs/ deltas for existing coverage (a
parallel review-dispatch-consolidation capability fragmented dispatch-finalization). Placement
is nearly immutable after archive: review-time fix = rename; post-archive = migration.

### Ripple sweeps

In multi-round reviews, every round-N contract amendment must re-trigger the ripple sweep: re-verify
every surface the amended term touches — sibling change deltas, earlier-round task texts, governance
docs, scaffold mirrors — and maintain a per-term ripple checklist (unleash-tier-routing round 3 missed
a round-2 fix in a sibling delta round 2 had already reconciled, leaving contradictory MUSTs).
Requirement-ID renumbering is a repo-wide ripple including learnings.

## History

- Oct 10 — fetch-pr-review-context set the artifact-quality bar; a same-day design-drift cluster
  established that decision evolution must propagate to every artifact.
- Oct 14 — [P]-collision and coverage-modality lessons; first supersession gotchas
  (fix-tui-git-output-leak's MUST-NOT-write vs finale-token-reduction's live MAY/SHOULD).
- Oct 15 — stacking framed (26+ unarchived changes, hard archive-order dependency);
  validate-deferral converted from proposal prose into an explicit task.
- Oct 16 — PR #745's compatibility-alias dedup produced the four-point pattern: MODIFIED/REMOVED
  deltas anchored to sibling text, Sequencing bullets with pinned order, deferred-validation
  task 9.2, superseded-by annotations where scope permits.
- Oct 17 — trigger-location asymmetry explained (deferred tasks fire only at the deferring change's
  gate, so guarding a sibling's archive needs the task 9.3 order pin); regex-derivation and
  design-vs-spec term checks from command-prose-pilot.
- Oct 19 — RD-FR collision found: fix-review-dispatch-recovery assigned RD-FR-009..011 into
  optional-profile-models' reserved RD-FR-009..018 range.
- Oct 20 — the identity-collision fix executed as renumbering to RD-FR-025..027 and extended into
  dewey tooling (learnings citing old IDs swept in the same commit); constitution re-derivation,
  capability-registry checks, learning-as-memory-not-remediation, ripple sweeps.
- Oct 22 — second-ledger framing consolidated; mechanical supersedes enumeration via
  distinctive-literal grep; proposal-capabilities/delta mismatch.
- Oct 23 — the registry map of record codified the allocation-managed RD-FR namespace (next free
  RD-FR-028+); the correlation-release review produced the MODIFIED-Requirements remedy.

## openspec-20261016T191152-jay-flowers

When a branch merge deduplicates a mechanism that a merged-but-unarchived sibling OpenSpec change has specced, record the spec-level reconciliation explicitly — a MODIFIED/REMOVED delta against the sibling's capability, or a sequencing note plus a deferred-validation task (the unleash-deterministic-tools task 9.2 pattern for Increment 1). A code-level compatibility alias preserves the tool registration surface but not the sibling's requirement text: parameter contracts (e.g. 3-param persist_unleash_summary specced vs 8-param write_unleash_summary delivered via the alias), call-site instructions in command prose (FR-006 named persist_unleash_summary; the command now instructs write_unleash_summary), and error-code semantics can silently diverge. Cross-capability contradictions are invisible to openspec strict validation, so whichever change archives second lands main-spec requirement text that contradicts actual behavior. Example: PR #745 (unleash-deterministic-tools) vs the persist-unleash-summary change on origin/main.

## openspec-20261026T182018-jay-flowers

In unbound-force/unbound-force, an OpenSpec delta's MODIFIED/REMOVED requirement headers must be validated against the PREDECESSOR change's delta file under openspec/changes/<prior-change>/specs/, not the main registry at openspec/specs/ — that registry holds only review-council, ci, and graphthulhu-distribution, so a capability lookup there false-negatives and most changes are implemented-but-unarchived. Verified on update-run-pipeline-plan (2026-10-26, code review): the delta's four target requirement names (Per-Item Pipeline Protocol, Gate Relay Protocol, Guardrails, Progress Tracking) match openspec/changes/run-plan-command/specs/run-plan-command.md exactly — the unarchived predecessor that established the capability — while openspec/specs/ has no run-plan-command entry. Additional trap: the same command surface can carry two capability names (run-plan-command from the original change vs run-pipeline-plan from command-prose-pilot); a delta must target the one whose requirement headers it actually modifies, and a reviewer should confirm which predecessor file holds those headers before judging delta alignment. Recipe: before approving a delta, grep each '### Requirement:' name against the sibling changes' spec files (glob openspec/changes/*/specs/**) and confirm the modified names exist verbatim in the predecessor that owns the capability.

## openspec-20261027T154816-jay-flowers

In unbound-force OpenSpec changes, the proposal's Capabilities section (New/Modified/Removed) must name the same capabilities as the delta spec directories under changes/<name>/specs/<capability>/spec.md. Recent precedents all match one-to-one: delegation-skill-enforcement declares unleash + determinism-policy with delta dirs specs/unleash/ and specs/determinism-policy/; ts-plugin-coverage-gate declares ci with specs/ci/; unleash-tier-routing declares unleash with specs/unleash/. Older changes (fix-doctor-hints, dewey-init-ownership) used flat specs/<topic>.md files, but the nested capability-dir convention is current. A delta dir whose name matches no proposal declaration (or a declaration with no delta dir) breaks the change's bill of materials and traceability. Review check: enumerate specs/*/ under the change dir and diff against the declared capability names; also check whether a Modified declaration corresponds to an existing capability in openspec/specs/ (only ci, graphthulhu-distribution, review-council existed as of 2026-10).

## openspec-20261027T154826-jay-flowers

Extends the proposal/delta capability-mismatch pattern (learning openspec-20261022T225029-jay-flowers): when an OpenSpec proposal declares a Modified Capability, also verify the capability exists in openspec/specs/ (the main specs) at all — a Speckit architectural spec under specs/ is not an OpenSpec capability. In the replicator-version-floor review (2026-10-27), the proposal declared 'Modified: doctor-replicator-group' after Spec 024's check-group contract, while the shipped delta ADDED a requirement to a `doctor-replicator` capability that does not exist in openspec/specs/ (only review-council, ci, graphthulhu-distribution do), and the declared New capability `replicator-version-floor` had no delta. The archive would create `doctor-replicator` fresh while the proposal records it as a modification of a differently-named, non-existent capability. Review checklist step: glob openspec/specs/** and diff the proposal's New/Modified/Removed names against both the change's specs/ delta directories and the main-specs listing; a Modified entry with no main spec and no MODIFIED delta is a three-way mismatch even when `openspec validate` passes (ADDED deltas against new capability directories validate cleanly).

## openspec-20261030T194255-jay-flowers

In the unbound-force repo, an OpenSpec change that behaviorally modifies a MUST requirement owned by another active capability MUST carry a MODIFIED delta file for that capability — the established precedent is derive-per-run-timeout's specs/dispatch-recovery/spec.md, carried specifically to modify DR-FR-002 (fix-review-dispatch-recovery likewise ships two capability deltas). Prose acknowledgment in design.md is not a substitute: `openspec validate --strict` cannot detect cross-capability requirement contradictions, so a change that scopes another change's requirement (e.g., build-review-prompts FR-013's 2 MiB diff cap scoped to 'inline path only' by review-dispatch-diff-manifest) without a MODIFIED delta leaves the spec corpus self-contradictory post-archive, and a future implementer reading the unmodified requirement as governing will restore forbidden behavior. Verified in review of review-dispatch-diff-manifest (2026-10-30): contradictions at openspec/changes/build-review-prompts/specs/build-review-prompts.md:85,98-100,334,345,348-350 and openspec/changes/fetch-pr-review-context/specs/fetch-pr-review-context.md:107,115-116,168-169,189 vs openspec/changes/review-dispatch-diff-manifest/specs/review-dispatch/spec.md:27,35-38 and tasks.md:48-49,71-76.

## openspec-20261031T135823-jay-flowers

In unbound-force's OpenSpec convention, a change's proposal.md Capabilities ledger must name exactly the capabilities carried by its delta specs (specs/<capability>/spec.md). A 'Modified Capabilities' entry is only valid when a baseline capability of that name already exists in openspec/specs/ AND a delta in the change targets it; when the baseline does not cover the area, the correct ledger is a single New capability whose name matches the delta directory, with Modified declared as none (precedent: persist-unleash-summary's 'the baseline specs do not yet cover...' wording). Verified 2026-10-31 reviewing reviewer-capabilities-init-survival, whose ledger declared New 'reviewer-registration-durability' + Modified 'file-ownership-model' against a single 'scaffold-ownership' delta with no matching baseline — the mismatch survives silently because no tooling validates the ledger against the delta.

## openspec-20261031T145545-jay-flowers

In OpenSpec changes, derive proposal.md's Capabilities inventory from the specs/ delta structure, not from conceptual impact. A capability declared under 'Modified Capabilities' requires an existing spec under openspec/specs/<capability>/ and a MODIFIED Requirements delta inside the change; a delta containing only ADDED Requirements introduces a new capability whose exact name must appear in the proposal's inventory. These mismatches survive `openspec validate` (validation checks deltas against the main specs tree, not proposal prose against deltas) but break traceability after archive: the main spec tree gains the delta's capability name while the change record points at names that never exist. Pre-archive check: every proposal-declared capability has a specs/<capability>/ delta directory, every 'Modified' declaration has a MODIFIED Requirements section targeting a requirement that exists in openspec/specs/, and every delta directory's capability is declared in the proposal. Found in reviewer-capabilities-init-survival: the proposal declared 'file-ownership-model' (Modified) and 'reviewer-registration-durability' (New) while the delta was ADDED-only under 'scaffold-ownership'.

## openspec-20261031T181043-jay-flowers

OpenSpec MODIFIED deltas replace the COMPLETE requirement text — prose AND scenarios. When a delta preserves a predecessor's contract prose verbatim, the predecessor's Given/When/Then scenarios must be carried forward too, or the acceptance coverage for that prose is silently lost when the delta syncs/archives into the capability spec. The demonstrated convention (unleash-pipeline-hardening → delegation-skill-enforcement): preserved prose's scenarios carry forward alongside the delta's new scenarios. When authoring a MODIFIED delta, diff the scenario set against the requirement being replaced, not just the prose. Symptom of the failure: a MODIFIED requirement whose "Previously:" paragraph quotes prose that has no matching scenario in the new text.

## openspec-20261031T181045-jay-flowers

OpenSpec MODIFIED requirement deltas replace the requirement wholesale, including its scenario set. When a change modifies a requirement that another still-active change also modified (common in repos like unbound-force/unbound-force with 160+ long-lived active changes and no synced capability spec yet), the delta must restate not just the normative prose but also the prior change's Given/When/Then scenarios — otherwise those scenarios silently disappear from the capability spec at archive time, weakening verifiability of fail-closed contracts. Verified on the model-matrix-delegation review (unleash capability): its MODIFIED "Command delegation tool" restatement carried the delegation-skill-enforcement prose verbatim but dropped 14 of 16 scenarios (empty-string/over-length/non-enum rejection, judgment-with-skill rejection, skill-root collision, script-path resolution, among others). Restate the complete scenario set in the delta, and record the archive-order dependency when stacking on a co-active change's requirement.

## openspec-20261031T213216-jay-flowers

When a change introduces a new convention pack (or any new governance convention), audit the change's own artifacts against the conventions it introduces before completion — self-compliance gaps are the most common structural defects and are mechanically findable. On the model-matrix-delegation spec review (three OpenSpec deltas + tasks.md shipping the new meta-prompt pack, MP-001..MP-024): the three deltas complied with the pack's allocation-header and id-line rules to three different degrees (only the model-matrix delta fully exemplified MP-013/MP-014; the unleash delta had no reserved range and no id line on its MODIFIED requirement; the scaffold delta omitted sibling locations); tasks 2.5 and 4.3 carried [P] markers contradicting the strict reading of the pack's own MP-017 rule (b); task 2.5 lacked the exact file path MP-016 mandates; and the new pack was never registered in AGENTS.md's Convention Packs inventory because Phase 7 had no task slot for it. A fixed self-audit step — diff each shipped artifact against every MUST rule in the pack being introduced — catches all four defect classes before review.

## openspec-20261031T213223-jay-flowers

A change that authors a new convention pack must be audited against that pack's own MUST rules — self-application gaps are systematically missed because the rules and the artifacts they govern land in the same diff and no baseline comparison exists yet. On the model-matrix-delegation spec review (2026-10-31), the change shipped meta-prompt.md (MP-001 through MP-024) while its own artifacts missed three of its MUSTs: the unleash delta's numbering header omitted MP-014's reserved-range element, tasks.md lacked MP-018's per-phase run-the-suite checkpoints, and — the severe cousin — the MODIFIED delta restated predecessor prose while dropping 14 of 16 scenarios, which was caught only because a reviewer diffed the scenario set rather than the prose. Review procedure: when a diff both adds a rules artifact and adds or edits artifacts those rules govern, explicitly run the new rules against the sibling artifacts in the same diff before approving; for OpenSpec MODIFIED deltas specifically, always diff the scenario set against the requirement being replaced, not just the normative prose.

## openspec-20261031T221010-jay-flowers

In an OpenSpec unarchived-delta stack (no synced canonical spec yet), a MODIFIED delta supersedes over-strict text in another pending change only when both deltas target the SAME requirement name. Over-strict text living in a different requirement of a pending change — e.g., an ADDED 'Review Dispatch Artifact' requirement saying "After successful lookup, both MUST be non-null" — survives archive untouched and lands in the canonical spec as a direct contradiction of a corrected sibling requirement. When a change claims cross-delta supersession "at archive time", verify each target delta by grepping its requirement headings (the `### Requirement:` line above the cited text) and confirm the names match; reconcile mismatches explicitly (amend the still-pending target delta before archive, add a same-name MODIFIED delta, or narrow the claim) rather than relying on archive order, which cannot merge different requirements.

## openspec-20261101T174938-jay-flowers

When an OpenSpec change establishes a requirement outright via ADDED (because no predecessor delta ever ADDED that requirement name), name-continuity and FR-identifier allocation are independent obligations. Archive applies MODIFIED deltas by requirement name, so adding the `**ID: <CAP>-FR-NNN**` id line to the ADDED body never affects supersession or archive mechanics — but declining to allocate leaves the canonical spec with a permanently id-less requirement while the capability's live id series breaks its traceability chain. Before authoring the ADDED entry, grep the capability's highest allocated id across `openspec/changes/*/specs/<capability>/spec.md` (e.g. `RD-FR-03`), allocate the next one, and re-run `openspec validate --strict` — the id line coexists with the 500-character ADDED description budget in established practice (RD-FR-028 and RD-FR-032 both carry it). Observed on accept-variantless-parent-model (quick/accept-variantless-parent-model branch, 2026-11-01): its ADDED 'Finalization Model Validation' inherited the id-less state of advisor-host-model-fallback's orphan MODIFIED entry, and design.md's "none is invented here" non-goal cited MP-002's no-renumbering rule — which governs existing identifiers, not new allocations for newly established requirements.

## openspec-20261101T192327-jay-flowers

Scenario-name continuity in an OpenSpec ADDED requirement has no mechanical force at archive: the scenario-continuity check compares a MODIFIED block against the current canonical spec, so carrying a predecessor delta's scenario names in an ADDED entry is commemorative only — doubly so when the predecessor's own delta is an unarchivable orphan whose scenario names can never reach the canonical spec. Verified on accept-variantless-parent-model (quick/accept-variantless-parent-model): the ADDED 'Finalization Model Validation' carries the null-model rejection under two names ('Host-resolved advisor without resolved parent fails' from advisor-host-model-fallback's orphan MODIFIED and 'Host-resolved advisor without resolved parent model fails' from the fix loop) with equivalent bodies, justified as lineage continuity. Prefer one canonical scenario name per behavior in ADDED entries; record lineage in design.md prose, which already carries the naming history.

## openspec-20261102T033331-jay-flowers

In OpenSpec stacks with multiple unarchived deltas, a requirement that normatively cites another requirement (e.g., "persist host-run provenance per RD-FR-008") inherits that requirement's supersession chain: the citation's meaning depends on which delta last modified the cited text. Archive-ordering declarations must therefore cover not only the declared predecessors of MODIFIED entries but also every unarchived delta that modified any cited requirement — otherwise an archive order exists that materializes contradictory normative text with no automated detection (openspec validates delta structure, not cross-requirement semantic consistency). Found in the host-fallback-provenance spec review (Nov 2026): RD-FR-037's variant-or-null citation of RD-FR-008 was consistent only with accept-variantless-parent-model's MODIFIED RD-FR-008, not the fanout original ("both MUST be non-null"), so the change needed to declare ordering after accept-variantless-parent-model in addition to advisor-host-model-fallback.

## openspec-20261102T033332-jay-flowers

OpenSpec capability deltas for the same capability can live in both layouts across changes: flat `openspec/changes/<change>/specs/<capability>.md` (e.g., shared-agent-executor/specs/dispatch-agent-run.md, derive-per-run-timeout/specs/review-matrix.md) and directory form `specs/<capability>/spec.md` (e.g., host-fallback-provenance/specs/dispatch-agent-run/spec.md, derive-per-run-timeout/specs/review-dispatch/spec.md — the same change can mix both). When verifying cross-delta supersession chains or planning archive-time materialization, search both layouts; archive-ordering header comments inside each delta declare the intended sequence, and main specs under openspec/specs/ cover only already-archived capabilities.

## openspec-20261102T033333-jay-flowers

Requirement-numbering allocation notes (meta-prompt pack MP-014) appear in this repo only on deltas that allocate FR ids: derive-per-run-timeout/specs/review-matrix.md (RD-FR-009/010), optional-profile-models/specs/review-matrix.md (RD-FR-019..024, as a `> **Numbering**:` blockquote), the model-matrix-delegation deltas, and host-fallback-provenance's review-dispatch delta (RD-FR-037). A change may place the note in one delta covering the whole change (derive-per-run-timeout puts it in review-matrix.md, not its review-dispatch delta), and id-allocating changes are not uniformly compliant (review-dispatch-diff-manifest and fix-review-dispatch-recovery carry no notes). To verify an RD-FR allocation is collision-free, grep across openspec/changes/*/specs in both flat and directory layouts.

## openspec-20261102T151734-jay-flowers

When an OpenSpec change MODIFIES a requirement whose lineage never carried an FR identifier, the full replacement text silently perpetuates the gap: OpenSpec tooling matches MODIFIED entries by requirement name, so nothing fails, and each successive change tends to reproduce the predecessor's shape. Verified in the split-host-resolution-failure-classes delta (2026-11): the Advisor Host-Model Fallback requirement has been unnumbered since advisor-host-model-fallback (#693) and stayed unnumbered through two MODIFIED entries, while sibling requirements in the same deltas carried `**ID:**` lines per MP-013. When reviewing or authoring a delta, check that every MODIFIED entry opens with an id line; for genuinely unnumbered requirements, record the unnumbered status explicitly in the MP-014 allocation header (the `dispatch_agent_run Tool` note is the in-repo precedent) so the numbering map stays complete and reviewers can distinguish 'never numbered' from 'number dropped'.

## openspec-20261102T151736-jay-flowers

OpenSpec MODIFIED entries must reproduce the predecessor requirement's id line; when the predecessor requirement is unnumbered (created before the allocation-header convention), the successor delta's allocation header must list it as unnumbered alongside the tool-requirement exception — otherwise the delta's numbering map claims completeness while its own MODIFIED content contradicts it. Observed in split-host-resolution-failure-classes: the Advisor Host-Model Fallback requirement has stayed unnumbered across three delta generations because each successor copied the body shape without normalizing identity or documenting the exception.

## openspec-20261102T194531-jay-flowers

When drafting an OpenSpec delta, survey the capability's UNARCHIVED sibling changes (openspec/changes/*/specs/<capability>*/) before assigning requirement numbers or declaring New vs Modified Capabilities — archived openspec/specs/ alone is not the full numbering state. Concretely, in unbound-force/unbound-force (observed 2026-11-02 reviewing fix-uf-finale-ci-poll-gh-schema): fetch-pr-review-context had FR-001..FR-010 in its origin delta plus FR-013..FR-016 from extend-fetch-pr-review-context, so a fresh delta numbering itself FR-001 collided; and a capability name claimed by any prior unarchived change counts as existing (Modified), while a never-claimed name with an ADDED-only delta is New. Additionally, tool-level requirements for a plugin's tools belong to that plugin's surface capability (e.g. plugin-tools in finale-token-reduction governs every uf-finale tool); opening a per-tool capability duplicates governance — reconcile via the supersedes annotation in the earlier delta (fix-tui-git-output-leak precedent) or extend the existing capability instead.

## openspec-20261102T211404-jay-flowers

When an OpenSpec change restates a MODIFIED requirement, enumerate ALL unarchived deltas for that capability — not just the origin and extend changes — before writing the restatement. Each unarchived MODIFIED delta carries a full-requirement replacement the new change must compose with; a restatement built from stale text silently reverts the sibling change's clauses at archive time (OpenSpec replaces requirements wholesale; the last-archived restatement wins). Seen in fix-uf-finale-ci-poll-gh-schema: its MODIFIED FR-006 resurrected the pre-RD-FR-032 exceeds_threshold wording that the unarchived review-dispatch-diff-manifest delta had explicitly repealed, creating a present-tense contradiction between two unarchived deltas and a deterministic clause-reversion path regardless of archive order.

## openspec-20261102T211406-jay-flowers

Concurrent MODIFIED-requirement hazard in OpenSpec: when two unarchived changes under openspec/changes/ both carry a `### Requirement: FR-NNN` delta for the same capability requirement, each restates the COMPLETE requirement — so each silently carries the other's target clause at its pre-modification value. Whichever archives second overwrites the first's modification wholesale (e.g. fix-uf-finale-ci-poll-gh-schema and review-dispatch-diff-manifest both modify FR-006 Pre-computed fields: one restates exceeds_threshold at origin semantics while the other preserves the always-true ci_pending rule the first repeals). Before writing a MODIFIED delta, scan sibling unarchived changes for the same requirement id and either rebase the restated text onto the sibling's modification or document archive ordering in the delta header — as fix-uf-finale-ci-poll-gh-schema already does for its finale-token-reduction sibling.

## openspec-20261104T141205-jay-flowers

Inserting a review-follow-ups phase above the final mirror phase of an OpenSpec tasks.md preserves execution order but violates MP-018's numbered-phase ordering, and appending design decisions out of numeric order (D7 before D6) does the same to design.md; both occurred in PR 949's review-dispatch-consumer-bounds change. Renumbering ripple is cheap to bound before fixing: grep the change directory for "task N.M" and "design DN" citations — in that change no task-id cross-references existed and D6/D7 were cited only from two tasks.md phase headers, so a design.md physical reorder (moving D6 above D7) had zero ripple while the tasks.md renumber touched only that file. Prefer the physical reorder when it preserves the true execution order; renumber only when numbers contradict execution order.

## openspec-20261104T141211-jay-flowers

OpenSpec changes that grow a review-follow-ups phase superseding an earlier task's rule must reconcile every artifact that states the rule, or first-revision residue survives at multiple sites. Verified on PR 949 (review-dispatch-consumer-bounds): the proposal-dedup rule switched from overlap-coefficient >= 0.5 with a 4-token floor to Jaccard >= 0.3 with a 6-token floor, and five residue sites survived the switch — task 1.2 still describing the old algorithm with no supersession cross-reference, phase headings numbered 1,2,3,5,4 (MP-018), design decisions ordered D1-D5,D7,D6, a test name saying "fewer than four tokens", and RD-FR-055's "Distinct lessons are kept" GIVEN still framed as "fewer than half of the smaller proposal's tokens", which no longer implies non-merge under Jaccard >= 0.3 (100-token sets sharing 49 tokens score ~0.32 and merge). Reconciliation checklist: add a supersession cross-reference on the superseded task (design.md's "The first revision used X... Review showed..." pattern), renumber phases into executed order, reposition or renumber appended decisions, rename tests off the dead threshold, and reword requirement scenarios off the superseded measure.

## openspec-delta-review-20261031T213214-jay-flowers

When reviewing an OpenSpec MODIFIED delta, diff the scenario set against the predecessor requirement, not just the prose: MODIFIED replacement semantics silently delete any predecessor scenarios the delta omits, so a verbatim prose restatement can still drop the requirement's entire acceptance coverage. Before approving a MODIFIED requirement, read the predecessor file's same-named requirement and verify every predecessor scenario is either carried forward or consciously dropped with rationale.

## openspec-deltas-20261027T011426-jay-flowers

In OpenSpec changes, a proposal "What Changes" bullet that introduces a new tool-input contract (e.g., a conditionally-required schema field with fail-closed validation) must be grounded in a delta requirement — design decisions and rejection tests alone leave the archived spec under-specifying behavior the test suite enforces (tests stronger than spec). Verified during the unleash-interactive-clarify spec review: the resolved_by/source conditional rule existed in the proposal, design D4, and tasks 2.1/4.1, but no ADDED/MODIFIED requirement stated it, while the repo's own precedent pins schema-level input bounds in requirements (the marker-grammar requirement's 4096-character question bound). Companion verification technique that worked well: for MODIFIED requirements anchored to unarchived predecessor changes, diff the new delta text against the predecessor's current spec.md — the changed clauses should exactly match the change's own designed-clause inventory (task 8.1's list). In this change the sentence-level comparison against openspec/changes/clarification-marker-superset/specs/unleash/spec.md confirmed the "verbatim except designed clauses" claim with exactly the four declared clause changes.

## openspec-deltas-20261027T011440-jay-flowers

OpenSpec MODIFIED-delta anchor fidelity can seed terminology drift inside a single change: the unleash-interactive-clarify review (2026-10-26) found its MODIFIED "Guardrail consistency" requirement carrying the predecessor's (unleash-deterministic-tools) "spec auto-fix consent gate" label verbatim, while the change's own new ADDED requirement and the governed uf.unleash.md Guardrails bullet call the same Step 4 gate the "per-finding spec review decision gate" — one gate, two names, one delta file, reconcilable only via the "Step 4" qualifier. When a carried-forward anchor and a new sibling requirement in the same change name the same entity differently, add an alias parenthetical (e.g., "the spec auto-fix consent gate (the per-finding spec review decision gate)") inside the designed-clause budget rather than leaving the merged baseline spec with dual names.

## openspec-tasks-20261104T141214-jay-flowers

In an OpenSpec change, a review-followup task that supersedes an earlier task's specified algorithm must propagate the supersession back through the change's own artifacts in the same increment: restate or annotate the earlier task text with a supersession cross-reference, renumber phase headings and design decisions into execution order, and update test names that cite superseded parameters. Observed in unbound-force PR 949 (review-dispatch-consumer-bounds): after task 5.2 switched deduplication to Jaccard >= 0.3 with a 6-token floor, task 1.2 still specified the first-revision rule (overlap coefficient >= 0.5, 4-token floor) under an RD-FR-055 citation, phase headings ran 1,2,3,5,4, design decisions ran D1-D5,D7,D6, and one test name still said "fewer than four tokens" — while RD-FR-055, design D2, and PROPOSAL_DUPLICATE_JACCARD carried only the final rule. design.md D2 shows the correct pattern: state the final rule and document the first revision's failure inline. Practical rule: when a follow-up task changes a rule an earlier task specified, grep the change directory (and its tests) for the superseded parameters — thresholds, token counts, algorithm names — and update or annotate every hit before the review loop closes.

## openspec-workflow-20261030T211019-jay-flowers

Cross-capability claims in OpenSpec deltas must be verified against sibling base specs while those siblings are still active changes. When a delta asserts a property owned by another capability — review-dispatch-diff-manifest's RD-FR-032 claimed manifest-mode tool-side reads were "bounded by the existing capture-side write caps (8 MiB captured diff; PR-diff persistence path)" while the fetch-pr-review-context base FR-005 persists "the complete PR diff" with no declared byte cap, and RD-FR-036 extended the timeout provenance record that RD-FR-030 enumerates without restating RD-FR-030 — the claim is false at review time or goes stale at archive unless the governed requirement is restated via MODIFIED delta or the base text verifiably leaves the extension point open. Base specs for active sibling capabilities live under openspec/changes/<sibling>/specs/: read them before writing cross-capability MUSTs, and prefer restating the governed requirement (or naming it explicitly) over asserting its contents from memory. Verified on review-dispatch-diff-manifest spec review iteration 2 (2026-10-30): one MEDIUM (unsupported PR-path bound claim) and one LOW (unstated provenance-record extension) traced to the same root cause.

## spec-conventions-20261102T200843-jay-flowers

OpenSpec delta files that use only the native `### Requirement:` / `#### Scenario:` format pass `openspec validate` while still violating this repo's binding spec-writing overlay: every requirement body must open with `**ID: <CAP>-FR-NNN** This requirement MUST be satisfied.`, and the delta must open with a `` header comment plus a requirement-numbering allocation note (meta-prompt pack MP-002/MP-013/MP-014). Reviewers must grep spec deltas for the ID lines explicitly — openspec tooling does not catch the omission. Capability ranges are a shared registry: the `pre-flight` capability already reserves FR-001..004 in the unarchived ci-causality-soft-gate change, so new deltas targeting the same capability must reserve non-colliding ranges and document the overlap.

## spec-governance-20261031T221006-jay-flowers

OpenSpec supersession-by-new-delta is declarative, not mechanical. When multiple unarchived changes carry MODIFIED deltas for the same requirement with contradictory normative text, archive-time spec sync applies each delta at that change's own archive (agent-driven, per the openspec-archive-change workflow) with no cross-change ordering guard — so the corrected text survives only if its change archives last. A delta that claims to supersede older unarchived deltas should state the archive-ordering requirement explicitly (e.g., "this change MUST archive after X and Y") or the stale deltas should be reconciled; otherwise a later archive of an older change silently regresses the canonical spec to the superseded text. Verified in unbound-force review-dispatch: both advisor-host-model-fallback and review-council-multi-model-fanout carry over-strict both-non-null 'Finalization Model Validation' text while accept-variantless-parent-model corrects it, and no synced openspec/specs/review-dispatch/ exists to anchor the merge.

## spec-governance-20261101T174940-jay-flowers

When an OpenSpec delta claims same-name supersession with an archive-ordering constraint, verify the constraint is COMPLETE by grepping the requirement name across every unarchived change — not just the cited predecessor. An unnamed sibling delta carrying the same requirement name (especially another MODIFIED entry) would replace the corrected text at its own later archive, silently regressing the canonical spec; the ordering constraint must name every same-name delta or the supersession claim is incomplete. Verified on accept-variantless-parent-model (quick/accept-variantless-parent-model branch, 2026-11-01): grepping 'Requirement: Review Dispatch Artifact' across openspec/changes/ returned exactly two hits — the fanout ADDED (line 486) and this change's MODIFIED (line 116) — confirming the single-predecessor constraint; grepping 'Finalization Model Validation' returned the fallback's orphan MODIFIED only, with no ADDED anywhere, confirming the ADDED-reshape premise. This extends same-name matching: a name match against the cited target is necessary but not sufficient — the full predecessor set must also be enumerated.

## spec-governance-20261101T192325-jay-flowers

A retrospective learning and the artifact it diagnoses can ship in the same PR without the artifact being repaired: accept-variantless-parent-model stored learning openspec-20261101T174938 (prescribing "grep the capability's highest allocated id across openspec/changes/*/specs/<capability>/spec.md, allocate the next one, and re-run openspec validate --strict" before authoring an ADDED requirement) while its own ADDED 'Finalization Model Validation' shipped id-less, and design.md's non-goal defended the omission with the MP-002 no-renumbering argument the learning explicitly refutes (MP-002 governs existing identifiers, not new allocations; the id line fits the 500-char ADDED budget per RD-FR-028/RD-FR-032 precedent). Guard: when a fix-loop retrospective names a concrete, bounded repair to an artifact in the current change, convert it into a tasks.md item in the same iteration rather than knowledge-capture only — the cheapest fix window closes at merge. Here, archive would make the id-less requirement permanent in the canonical spec, and repairing it later costs an entire additional OpenSpec change.

## spec-review-20261102T033336-jay-flowers

When auditing an OpenSpec MODIFIED entry's supersession claim, grep openspec/changes/ for the exact `### Requirement:` name to confirm the cited predecessor is the only unarchived delta modifying that requirement — archive-ordering headers are only sound when no other unarchived delta touches the same requirement text (this check verified clean for host-fallback-provenance's two MODIFIED entries: Advisor Host-Model Fallback and dispatch_agent_run Tool each appear in exactly one predecessor delta).

