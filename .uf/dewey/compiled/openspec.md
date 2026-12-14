---
tier: draft
compiled_at: 2026-12-14T09:48:48Z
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
  - openspec-20261104T142420-jay-flowers
  - openspec-20261104T225830-jay-flowers
  - openspec-20261105T183449-jay-flowers
  - openspec-20261107T191428-jay-flowers
  - openspec-20261107T195538-jay-flowers
  - openspec-20261109T135459-jay-flowers
  - openspec-20261110T151953-jay-flowers
  - openspec-20261110T202823-jay-flowers
topic: openspec
synthesis_model: gpt-6.2-sol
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

Before merging bundled issue fixes on an `opsx/*` branch, record each fix in the governing change: name the issue in a What Changes bullet or Bundled fixes note, add a tasks.md item, and append `(Spec: <change-path>, Fixes: #N)` to its CHANGELOG entry as prescribed by the change's documentation task. [openspec-20261104T142420-jay-flowers] The change directory is the audit surface, not the commit log or issue tracker: PR 949 recorded #941, #945, and #943 but shipped #946 and #942 without the corresponding records. [openspec-20261104T142420-jay-flowers]

Derive the proposal's New/Modified/Removed inventory from the shipped deltas, not from conceptual impact: diff it in both directions against the current `specs/<capability>/spec.md` layout, and check the main-spec listing separately because validation does not compare proposal prose with the delta tree. [openspec-20261027T154816-jay-flowers, openspec-20261027T154826-jay-flowers, openspec-20261031T145545-jay-flowers] A Speckit architectural spec under `specs/` is not an OpenSpec baseline; replicator-version-floor cited one for `doctor-replicator-group` while shipping an ADDED delta under `doctor-replicator` and no delta for its declared New capability. [openspec-20261027T154826-jay-flowers] For a genuinely unclaimed capability with a single ADDED-only delta, declare that exact capability as New and Modified as none; reviewer-capabilities-init-survival instead listed two names while shipping only `scaffold-ownership`. [openspec-20261031T135823-jay-flowers, openspec-20261031T145545-jay-flowers, openspec-20261102T194531-jay-flowers] Whether a pending predecessor alone qualifies a capability for the proposal's Modified ledger remains disputed; see Open Conflicts. [openspec-20261031T135823-jay-flowers, openspec-20261102T194531-jay-flowers]

The delta spec is the durable baseline (design.md archives with the change): diff design term
definitions against the requirements derived from them, and annotate verbatim-pinned blocks with the
superseding task ID when a verification task amends them. Embedded validation commands (rg ban-list
regexes) must be mechanically derived from the canonical token enumeration. Evidence-recording
obligations must pin a concrete artifact destination ("the change record" is polysemous). Cross-change
constraint and risk-register "was corrected" claims are contracts — verify them against both files.

Every proposal bullet that introduces a tool-input contract needs a matching ADDED or MODIFIED requirement: unleash-interactive-clarify specified conditional `resolved_by`/`source` validation in proposal, design, and tasks, but left the archived spec weaker than the rejection tests. [openspec-deltas-20261027T011426-jay-flowers] For a “verbatim except designed clauses” claim, diff the replacement sentence by sentence against the current predecessor delta and compare the edits with the designed-clause inventory. [openspec-deltas-20261027T011426-jay-flowers] If a verbatim anchor and a new requirement use different names for the same gate, reconcile them with an explicit alias inside that inventory rather than leaving two unexplained labels in the baseline. [openspec-deltas-20261027T011440-jay-flowers]

Constitution is v1.4.0 with six principles (V: Security by Default; VI: Deterministic Execution,
2026-10-14). Stacked changes inherit the predecessor's Constitution Alignment template including
its principle count — re-derive the section from the current constitution version on every
amendment (fix-dispatch-verdict-derivation assessed only I-IV). A Dewey learning is the memory of
a defect, not its remediation: apply the prescribed artifact fix in the same iteration — an
unfixed advisory becomes a permanent false statement once the delta archives. /uf.finale must
commit untracked openspec/changes/ artifacts with the implementation edit. Gold-standard exemplar:
fetch-pr-review-context (trust boundaries, O_EXCL temp files, retryable errors, warnings, coverage).

When a retrospective identifies a bounded repair in the current change, add a tasks.md item and fix the artifact in the same iteration; accept-variantless-parent-model recorded the repair while still shipping the id-less requirement and a design non-goal defending the omission. [spec-governance-20261101T192325-jay-flowers] When introducing a convention pack, add a self-audit task that applies every new MUST to the artifacts in the same diff, and assign any required registration work explicitly. [openspec-20261031T213216-jay-flowers, openspec-20261031T213223-jay-flowers] The model-matrix-delegation audit illustrates what to check: allocation headers and ID lines, exact task file paths, `[P]` eligibility, per-phase suite checkpoints, and registration in the `AGENTS.md` Convention Packs inventory. [openspec-20261031T213216-jay-flowers, openspec-20261031T213223-jay-flowers]

### Requirement-ID allocation

IDs are allocation-managed, not free-form. Registry of record (openspec-20261023T120151):
RD-FR-001..008 in review-council-multi-model-fanout; RD-FR-009..018 reserved and RD-FR-019..024
allocated to review-matrix deltas (numbering note atop optional-profile-models/specs/
review-matrix.md); RD-FR-025..027 in fix-review-dispatch-recovery; DR-FR-001..003 in
dispatch-recovery. Next free: RD-FR-028+; a new prefix band needs an explicit numbering note.

Treat that next-free value as an October snapshot, not an allocator: later deltas already use RD-FR-028, RD-FR-032, and RD-FR-037. [openspec-20261101T174938-jay-flowers, openspec-20261102T033333-jay-flowers] Search requirement bodies as well as numbering notes in both flat and nested delta layouts: a note may cover the whole change from one file, and some allocating changes omit it altogether. [openspec-20261102T033333-jay-flowers] Check reservations too: the pending ci-causality-soft-gate change reserves FR-001..004 for `pre-flight`. [spec-conventions-20261102T200843-jay-flowers]

Before allocating IDs or naming capabilities, survey ALL active changes under openspec/changes/ — not
just openspec/specs/ — and honor explicit ID reservations; if base IDs live in an unarchived change,
reference them without renumbering or coordinate before either archives. A legacy unqualified FR-NNN
scheme (dispatch-review-runs) coexists; its FR-007 visually collides with RD-FR-007, so qualify legacy
references with the change name. IDs are load-bearing (tool descriptions and plugin source comments
cite them). Renumbering sweeps must cover spec deltas, tasks, design, proposal, CHANGELOG, AND
.uf/dewey/learnings/ — stale citations feed Dewey retrieval and mislead future reviews.

Audit the repo's overlay separately from native validation: check the opening delta header comment, the numbering allocation note, and the requirement opener `**ID: <CAP>-FR-NNN** This requirement MUST be satisfied.` under MP-002/MP-013/MP-014. [spec-conventions-20261102T200843-jay-flowers] Preserve a predecessor's ID line in every MODIFIED replacement; if the requirement was genuinely never numbered, document the exception in the allocation header, following the `dispatch_agent_run Tool` precedent rather than silently repeating the omission. [openspec-20261102T151734-jay-flowers, openspec-20261102T151736-jay-flowers] Advisor Host-Model Fallback stayed unnumbered through successive replacements because OpenSpec matches by requirement name and does not flag a missing ID. [openspec-20261102T151734-jay-flowers, openspec-20261102T151736-jay-flowers]

Under MP-002 identifier stability, do not assign a new ID when modifying a requirement that is unnumbered in the canonical spec. [openspec-20261109T135459-jay-flowers] Follow fix-pinact-gaze-pin: use the MP-014 header to give the unnumbered predecessor's live location (`openspec/specs/ci/spec.md:46` in that change), explain why no ID exists to reuse, identify the grep-verified unclaimed range reserved for future numbered changes, and point to the sibling capabilities' numbered requirements. [openspec-20261109T135459-jay-flowers] Start the MODIFIED body directly with normative text and end it with a Previously paragraph quoting the unnumbered live text verbatim. [openspec-20261109T135459-jay-flowers]

A requirement first established by ADDED needs a fresh ID even if it descends from an orphan MODIFIED entry; the no-renumbering rule protects existing IDs and does not excuse leaving a new requirement unnumbered. [openspec-20261101T174938-jay-flowers, spec-governance-20261101T192325-jay-flowers] Check the highest allocation and reservations across the capability's pending deltas, allocate the next available ID, and rerun `openspec validate --strict`; the ID line fits within the 500-character ADDED description budget. [openspec-20261101T174938-jay-flowers, spec-conventions-20261102T200843-jay-flowers] In fix-uf-finale-ci-poll-gh-schema, restarting at FR-001 collided with the fetch-pr-review-context origin's FR-001..FR-010 and ignored the extension's FR-013..FR-016. [openspec-20261102T194531-jay-flowers]

Do not copy the generic “this change allocates no FR ids” header from a modify-only delta that reuses existing IDs into a delta with ADDED requirements; read the latest allocation header, allocate from and update the reserved range, and give every new requirement its `**ID: XX-FR-NNN** This requirement MUST be satisfied.` opener. [openspec-20261110T202823-jay-flowers] The initial plugin-lock-advisories delta copied that header even though init-override-stubs-gitignore-sync reserved SC-FR-016..018 for future scaffold changes, leaving the additions without IDs that later amendments could cite. [openspec-20261110T202823-jay-flowers]

### Supersession & deferred validation

The archive step syncs only the archiving change's own delta; it never rewrites requirements introduced
by other changes, and per-capability conflict detection stays silent across capabilities. Record
supersession where the archive-time reader looks: annotate the superseded sibling's delta with
superseded-by references at the specific stale requirement lines (the only order-independent
enforcement point), pin archive order in the proposal's Sequencing section, and add deferred-validation
tasks (the task 9.2/9.3 pattern from unleash-direct-review-dispatch / unleash-deterministic-tools). A
note written only in the superseding change's artifacts is never read by the sibling's archive step.

If a clause being superseded belongs to a requirement that is not yet canonical, put a header note in the superseded delta naming the superseding requirement, or open a tracking issue for archive-time reconciliation. [openspec-20261110T151953-jay-flowers] In feedback-reply-tools (PR #1007), the proposal-only note superseding the reject+prefix recording clause of feedback-loop-scope's AFS-FR-002 did not prevent the older MUST from becoming canonical verbatim when the earlier change archived. [openspec-20261110T151953-jay-flowers]

When templating superseded-by annotations, include “That change MUST archive after this change” only where the superseding change actually restates the requirement text, and mirror every ordering assertion in the proposal's What Changes section, design decisions, and delta header comments. [openspec-20261107T191428-jay-flowers] In retroactive-push-skill-contracts (PR 948), the illustrative spawn-subtask-classification-params annotation asserted a constraint absent from all four central surfaces. [openspec-20261107T191428-jay-flowers]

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

For merge deduplication, check command call-site instructions and error-code semantics as well as parameters: in PR #745, FR-006 still named `persist_unleash_summary` while the command instructed `write_unleash_summary`. [openspec-20261016T191152-jay-flowers] When a change narrows or otherwise changes another capability's MUST, carry a MODIFIED delta for the owning capability rather than just acknowledging the change in design.md; derive-per-run-timeout did this for DR-FR-002, while review-dispatch-diff-manifest's inline-only scope for build-review-prompts' FR-013 left competing requirements. [openspec-20261030T194255-jay-flowers] Read the sibling's actual base text before relying on a cross-capability guarantee or extending an enumerated contract: the claimed capture-side cap did not appear in fetch-pr-review-context's FR-005, and RD-FR-036 extended the timeout provenance record without restating RD-FR-030. [openspec-workflow-20261030T211019-jay-flowers]

Archive sequencing must cover normative citations as well as direct MODIFIED targets: the meaning of “per RD-FR-008” depends on which pending replacement is active. [openspec-20261102T033331-jay-flowers] In host-fallback-provenance, RD-FR-037's variant-or-null contract required ordering after accept-variantless-parent-model as well as advisor-host-model-fallback. [openspec-20261102T033331-jay-flowers]

### MODIFIED-delta handling

MODIFIED-delta stacking is one-level absorption and archive-order-fragile: absorb the FULL chain's
text, record the ordering constraint in design Risks (or proposal Dependencies), or prefer
all-ADDED deltas. Stacked changes whose deltas target a predecessor's unarchived requirements
cannot pass `openspec validate` until the predecessor archives (validation resolves against
openspec/specs/, not pending changes) — record the deferred validation as an explicit task to
re-run validation and re-check anchors after archive. When the target capability has no main spec
yet, verify inter-delta consistency against the unarchived predecessor's delta directly.

When no canonical capability exists and the amendment cannot be expressed as MODIFIED, the review-dispatch-consumer-bounds pattern is to allocate a fresh FR range in the MP-014 header, name the reservation it draws from, and restate the amended clauses in full under ADDED Requirements. [openspec-20261104T225830-jay-flowers] Each new requirement body names the base requirement IDs it amends and states an explicit conflict rule. [openspec-20261104T225830-jay-flowers]

For MODIFIED and REMOVED anchors, grep each exact `### Requirement:` heading across pending spec files and verify it verbatim in the predecessor that owns it; two capabilities can describe the same command without owning the same headings. [openspec-20261026T182018-jay-flowers] For example, update-run-pipeline-plan's four target headings are owned by `run-plan-command`, not the `run-pipeline-plan` capability from command-prose-pilot. [openspec-20261026T182018-jay-flowers] Search both `specs/<capability>.md` and `specs/<capability>/spec.md`: even a single change, such as derive-per-run-timeout, can mix layouts. [openspec-20261102T033332-jay-flowers]

Same-name matching is necessary but not sufficient: enumerate every pending delta carrying the exact heading, not merely the cited predecessor, and name every relevant change in the archive-order constraint unless its stale text is reconciled directly. [openspec-20261031T221010-jay-flowers, spec-governance-20261031T221006-jay-flowers, spec-governance-20261101T174940-jay-flowers, spec-review-20261102T033336-jay-flowers] A sequencing declaration is not an automated guard: a stale same-name MODIFIED delta archived later can overwrite the correction, while a contradiction under a different heading survives regardless of order. [openspec-20261031T221010-jay-flowers, spec-governance-20261031T221006-jay-flowers] For the latter, amend the pending delta, ship a MODIFIED entry under the actual affected heading, or narrow the supersession claim. [openspec-20261031T221010-jay-flowers] Before choosing ADDED to repair an orphan MODIFIED entry, search the exact heading across pending changes to confirm that no predecessor actually established it. [spec-governance-20261101T174940-jay-flowers]

In a delta-of-delta stack, quote the current stacked text in the MODIFIED requirement's Previously paragraph, including any intervening sibling's pin bump or rollback-SHA refresh, rather than defaulting to the original author's text. [openspec-20261105T183449-jay-flowers] The design's archive-order statement must name every unarchived predecessor carrying the replaced text, including siblings whose files were not edited, because archiving does not automatically verify canonical text. [openspec-20261105T183449-jay-flowers]

Compose concurrent replacements before pinning order: if each sibling retains the old value of the clause the other changes, either archive order loses a fix. [openspec-20261102T211404-jay-flowers, openspec-20261102T211406-jay-flowers] The competing FR-006 replacements in fix-uf-finale-ci-poll-gh-schema and review-dispatch-diff-manifest illustrate the failure: one resurrected `exceeds_threshold` semantics that the other repealed, while the other retained the always-true `ci_pending` rule. [openspec-20261102T211404-jay-flowers, openspec-20261102T211406-jay-flowers]

MODIFIED replaces the complete requirement, including scenarios, so diff the scenario set as well as the prose and carry forward every still-valid scenario or document why it is deliberately dropped. [openspec-20261031T181043-jay-flowers, openspec-20261031T181045-jay-flowers, openspec-delta-review-20261031T213214-jay-flowers] Model-matrix-delegation copied its predecessor's prose but dropped 14 of 16 scenarios, including input rejection and skill-resolution cases. [openspec-20261031T181045-jay-flowers, openspec-20261031T213223-jay-flowers] In an ADDED requirement, inherited scenario names have no mechanical continuity benefit: use one canonical scenario per behavior and record lineage in design.md rather than carrying equivalent scenarios under separate names. [openspec-20261101T192327-jay-flowers]

After every edit to a MODIFIED restatement, recount the delivered `#### Scenario:` headers and update the numbering preamble to distinguish verbatim carry-forwards from replacements and additions; future archivers use that claim to verify scenario continuity. [openspec-20261107T195538-jay-flowers] PR 948's retroactive unleash delta claimed twenty-four carry-forwards but delivered twenty-six headers: twenty-three scenarios carried forward verbatim, and three new #934-driven fallback scenarios replaced the collision scenario. [openspec-20261107T195538-jay-flowers]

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

Tool-level requirements belong with the plugin's surface capability: `plugin-tools` in finale-token-reduction already governs the uf-finale tools, so extend it or explicitly reconcile its earlier requirements rather than creating parallel per-tool governance. [openspec-20261102T194531-jay-flowers]

### Ripple sweeps

In multi-round reviews, every round-N contract amendment must re-trigger the ripple sweep: re-verify
every surface the amended term touches — sibling change deltas, earlier-round task texts, governance
docs, scaffold mirrors — and maintain a per-term ripple checklist (unleash-tier-routing round 3 missed
a round-2 fix in a sibling delta round 2 had already reconciled, leaving contradictory MUSTs).
Requirement-ID renumbering is a repo-wide ripple including learnings.

When a follow-up changes an algorithm, grep the change and its tests for the retired algorithm, thresholds, and token counts; annotate the superseded task, update test names, and check that each scenario's GIVEN still implies the intended outcome under the new rule. [openspec-20261104T141211-jay-flowers, openspec-tasks-20261104T141214-jay-flowers] In PR 949, switching from overlap coefficient >= 0.5 with a 4-token floor to Jaccard >= 0.3 with a 6-token floor left stale wording in task 1.2, a test name, and RD-FR-055's distinct-proposals scenario. [openspec-20261104T141211-jay-flowers, openspec-tasks-20261104T141214-jay-flowers] Check phase and decision ordering at the same time: grep task and decision citations before editing, prefer a physical reorder when it preserves execution order, and renumber when the numbers themselves contradict that order. [openspec-20261104T141205-jay-flowers]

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

## Open Conflicts

- **Archived baseline required for the proposal's Modified ledger.** A Modified entry requires a matching capability in `openspec/specs/` and a corresponding MODIFIED Requirements delta targeting that baseline. [openspec-20261027T154826-jay-flowers, openspec-20261031T135823-jay-flowers, openspec-20261031T145545-jay-flowers]
- **A pending baseline also qualifies for the proposal's Modified ledger.** A capability already claimed by an unarchived predecessor counts as existing and should be declared Modified even if no main spec has synced yet. [openspec-20261102T194531-jay-flowers]
