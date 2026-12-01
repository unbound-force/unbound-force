---
tier: draft
compiled_at: 2026-10-25T16:37:24Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - shield-constitution-from-force-20260814T213259-jay-flowers
  - constitution-alignment-20261012T000225-jay-flowers
  - constitution-amendment-20261014T123136-jay-flowers
  - constitution-alignment-20261015T234402-jay-flowers
  - constitution-alignment-20261015T234407-jay-flowers
  - constitution-check-20261015T234410-jay-flowers
  - constitution-20261020T001445-jay-flowers
  - constitution-alignment-20261022T180739-jay-flowers
  - constitution-20261023T171911-jay-flowers
  - constitution-alignment-20261102T024329-jay-flowers
  - constitution-check-20261028T142736-jay-flowers
  - constitution-governance-20261102T000209-jay-flowers
  - constitution-governance-20261102T052138-jay-flowers
  - openspec-20261019T134424-jay-flowers
  - openspec-20261028T142726-jay-flowers
  - openspec-20261030T194932-jay-flowers
  - spec-review-20261028T142730-jay-flowers
  - spec-workflow-20261030T194924-jay-flowers
topic: constitution
---

# Constitution

## Current State (October 2026)

### Version and Principles

- Org constitution is **v1.4.0**, amended 2026-10-14, with **six principles**: I Autonomous
  Collaboration, II Composability First, III Observable Quality, IV Testability,
  V Security by Default (added v1.3.0), VI Deterministic Execution (added v1.4.0).
- Every OpenSpec proposal's Constitution Alignment section MUST assess all six principles;
  the Compliance Review gate requires verification against "all active org principles".
  Re-derive the assessment from the current constitution version on every amendment — never
  from memory or a peer proposal's shape.
- Verification recipe: grep the active `.specify/memory/constitution.md` for `^### [IVX]+\.`
  headings to get the current principle count and names, then diff against the proposal's
  Constitution Alignment headings before treating the gate as complete. Record the
  constitution version next to the check so staleness is detectable later.
- Principle VI PASS claims require concrete evidence, not assertions: ground each PASS in
  the documented mitigation (identical enforcement command, checked-in values, absorbing
  margins, CI as platform confirmation) rather than denial that a risk exists. Reviewers
  should diff every PASS justification against the change's design risk register for
  contradictory overclaims.

### Hero Alignment and Supremacy

- Hero and site constitutions **extend** the org constitution; the org constitution
  **prevails on cross-cutting concerns** (Hero Constitution Alignment rule, v1.4.0).
- The website repo's constitution is now the scaffold-default org-style document
  (Autonomous Collaboration, Composability First, Observable Quality, Testability, Security
  by Default); the old website principles (Content Accuracy, Minimal Footprint, Visitor
  Clarity) survive only in historical spec artifacts.

### Amendment Path

- Amendments are exempt from the spec-workflow prerequisite but retroactively documented;
  they route through governance review, not ad-hoc edits.
- `shield-constitution-from-force`: agent sessions must not weaken constitution MUST rules
  under review pressure. The constitution file is protected from scaffold force-overwrites
  via a dedicated `isNeverOverwrite` classification, separated from `isToolOwned`
  (council-approved 2026-08-14; exact-string comparison is safe because `relPath` comes
  from `fs.WalkDir` on `embed.FS`, a binary-controlled input).
- Amendments adding a principle MUST sweep the constitution body AND README for hard-coded
  counts and enumerations in the same change — the SYNC IMPACT REPORT covers only the
  comment block. Grep ordinal count words ("four", "five", "six") and re-enumerate every
  principle list.

### Known Gaps

- `constitution-check.md:43/95` still enumerates "the four org principles" against the
  six-principle v1.4.0 constitution (open per the 2026-10-25 audit).
- Stale-template trap: proposals patterned on pre-amendment peers inherit a four-principle
  (I-IV) assessment shape; the newest principle is often the one a change most directly
  exercises.

## History

- **2026-08-14 — shield-constitution-from-force**: review council unanimous APPROVE
  (5 Divisor agents; 1 MEDIUM auto-fixed, 2 LOW); Architect scored 9/10 for the
  isToolOwned/isNeverOverwrite separation. Established the constitutional-shielding rule.
- **v1.3.0 — Principle V added (Security by Default)**: four-principle assessments became
  governance gaps; first found 2026-10-12 when templates and habits still assessed only
  I-IV (e.g., finale-token-reduction, created 2026-10-12).
- **2026-10-14 — v1.4.0 (1.3.1 → 1.4.0, Principle VI Deterministic Execution)**:
  amendment-sweep requirement discovered — Hero Constitution Alignment said heroes "MAY
  add principles beyond the five org principles" (stale once VI landed), and README.md
  still enumerated four while the live constitution had five.
- **2026-10-15 — drift cluster**: persist-unleash-summary, created one day post-amendment,
  assessed only I-IV although its design substantively addressed VI via tool extraction.
  Reliable pattern: a dedicated verification task enumerating I-VI
  (unleash-direct-review-dispatch task 7.1) plus a proposal section covering all six.
- **2026-10-20**: six-principle enumeration restated; Principle VI is often the strongest
  PASS to cite (emitter/validator unification is exactly Deterministic Execution) —
  omitting it forfeits the change's best alignment citation.
- **2026-10-22 — evidence rule**: ts-plugin-coverage-gate's Principle VI PASS ("same-commit
  coverage measurement is deterministic...") was contradicted by design.md's documented
  cross-platform V8 coverage divergence (macOS local vs ubuntu-latest CI — the class that
  forced a 0.5 epsilon in ci_crapload.yml) absorbed by a 1.18-point margin.
- **2026-10-23 — persistent drift**: rebase-upstream-before-push, nine days post-amendment,
  still assessed only I-IV while its design D2 cited the determinism gate as rationale for
  in-tool fetch (contrast: seam-verification assessed V and VI explicitly). The
  highest-risk window is the days just after an amendment.
- **2026-10-25 audit**: website constitution confirmed replaced by the scaffold-default
  org-style document; constitution-check.md's four-principle enumeration remains the
  known open gap.

## constitution-alignment-20261102T024329-jay-flowers

Issue plans can carry stale constitution-principle counts into deliverables. Issue #713 (openspec 1.14.1 upgrade, filed 2026-10-13) agrees in Decision 2 to fix the unbound-force schema.yaml proposal instruction "all three org constitution principles" by writing FOUR — but the live org constitution (v1.4.0, amended 2026-10-14) defines SIX principles (I-VI, including V Security by Default and VI Deterministic Execution), and "four" matches only the hero constitutions (dewey/gaze/replicator each define four per sibling evidence). Implementing Decision 2 as written would replace one stale count with the next and recreate the defect in the forked schema. When triaging or implementing count-bearing fixes sourced from issues authored before or during a constitution amendment, re-verify the count against .specify/memory/constitution.md at implementation time and prefer count-free phrasing ("all org constitution principles") or runtime derivation from the constitution's Core Principles section. New carrier surface: an issue's "Agreed decisions" section feeding an openspec schema.yaml proposal instruction. Extends constitution-20261023T171911-jay-flowers and governance-drift-20261102T000211-jay-flowers (same pattern in Constitution Check sections and the constitution-check agent).

## constitution-check-20261028T142736-jay-flowers

Constitution checks go stale by version. The Unbound Force org constitution v1.4.0 (amended 2026-10-14) carries six principles: I Autonomous Collaboration, II Composability First, III Observable Quality, IV Testability, V Security by Default, VI Deterministic Execution. Proposals whose Constitution Alignment section enumerates only I–IV were written from a pre-V/VI template and fail the Compliance Review gate, which MUST verify alignment with all active principles at each planning phase (observed in the derive-per-run-timeout spec review, 2026-10-28: both omitted assessments would have passed, but the gate record was incomplete). Enumerate principles from the current constitution file at authoring time, never from memory or a prior proposal's section.

## constitution-governance-20261102T000209-jay-flowers

Issue #824 (and the validated compiled/constitution article) misattributes the four-principle enumeration to .opencode/commands/constitution-check.md — that path does not exist; the command file uf.constitution-check.md is a thin orchestrator with no principle list. The enumeration lives in .opencode/agents/constitution-check.md (line 43 "For each of the four org principles (I, II, III, IV)", line 95, line 99 "count, always 4", line 108 decision criteria "All four findings"), to which the command delegates; the cited line numbers 43/95 match the agent file exactly. A fix must also sync the tool-owned scaffold mirror at internal/scaffold/assets/opencode/agents/constitution-check.md per the drift-detection convention (embedded assets MUST match canonical sources). The durable fix per Principle VI / determinism pack DE-001 is deriving the principle list from the constitution document at check time instead of hardcoding a count — the hardcoded count is what let the template go stale through two amendments (V Security by Default in v1.3.0, VI Deterministic Execution in v1.4.0).

## constitution-governance-20261102T052138-jay-flowers

Composability claims in unbound-force operate at two layers that are easy to conflate during triage: heroes (repo-level tools — Gaze, Dewey, Replicator, uf — each a separately installable binary) and personas (agent files deployed by `uf init` — Cobalt-Crush, Mx-F-coach, constitution-check). Constitution Principle II v1.4.0 guarantees independent installability for *heroes* ("Every hero MUST be independently installable"), which is satisfied by the separate binaries; the *agent*-level wording the composability audit in issue #559 quotes comes from VISION.md, and persona-level install granularity genuinely does not exist beyond the `--divisor` carve-out. When triaging or reviewing composability-gap claims, first identify which layer the quoted text targets before classifying a claim as overstated. Related drift hazard: long-lived issues cite line numbers and flag counts that go stale as the codebase evolves (#559 cited scaffold.go L478/L1422 — now L785/L1881 — and three `uf init` flags; there are now five, though `--stealth`/`--check` are not persona-selection flags). Re-verify substance, not coordinates.

## openspec-20261019T134424-jay-flowers

OpenSpec proposal templates ported across Unbound Force sibling repos must remap the Constitution Alignment section to the consuming repo's constitution. The gaze hero constitution (v1.3.0) has four principles (Accuracy, Minimal Assumptions, Actionable Output, Testability); the org constitution in unbound-force/unbound-force (v1.4.0) has six (Autonomous Collaboration, Composability First, Observable Quality, Testability, Security by Default, Deterministic Execution). PR #752's gaze-ai-report proposal copied the gaze principle set verbatim from gaze's reusable-gaze-ai-report change, producing a Constitution Check that assessed the wrong governing document even though the work itself complied with all six org principles. This repo's sibling proposals head the section "Assessed against the Unbound Force org constitution" — authors and reviewers should verify the principle names in any Constitution Alignment section match the constitution of the repo the spec lives in, especially when a change consumes artifacts authored in a sibling repo.

## openspec-20261028T142726-jay-flowers

OpenSpec proposal Constitution Alignment sections must assess ALL principles in the active org constitution, not copy a sibling change's section. Since v1.4.0 (2026-10-14) the Unbound Force org constitution has six principles (I Direction, II Quality, III Prudence, IV Transparency, V Security by Default, VI Deterministic Execution); older changes carry four-principle assessments, so copying one silently omits V and VI. Verify the principle count in .specify/memory/constitution.md before writing or copying an alignment section.

## openspec-20261030T194932-jay-flowers

OpenSpec proposals in the unbound-force meta repository must enumerate all six active org constitution principles (I Autonomous Collaboration, II Composability First, III Observable Quality, IV Testability, V Security by Default, VI Deterministic Execution) in their Constitution Alignment section — not the four principles used by hero-repository constitutions. The meta repo is governed by the org constitution directly (v1.4.0 added Principles V and VI on 2026-10-14), and the Compliance Review gate MUST verify every active principle at each planning phase. Proposals patterned on the hero four-principle template silently skip V and VI even when the design substantively addresses them; the correct shape is visible in same-subsystem predecessors (fix-review-dispatch-recovery, fix-review-dispatch-correlation-release), and the implementation-time constitution-verification task must enumerate the same full set.

## spec-review-20261028T142730-jay-flowers

Constitution Alignment sections in spec proposals go stale silently after org constitution amendments. The Unbound Force org constitution v1.4.0 (amended 2026-10-14) defines six active principles, but proposals patterned on older or hero-repo four-principle templates assess only I–IV. Observed in derive-per-run-timeout (created 2026-10-28, 14 days post-amendment): its Constitution Alignment section and its verification task both omitted V (Security by Default) and VI (Deterministic Execution), even though the repo's own prior change record (unleash-deterministic-tools D11, 2026-10-17) already cited Principle VI. When authoring or reviewing spec artifacts, verify the alignment section enumerates every currently active principle — and note that a change advancing a newly added principle (e.g., deterministic tool-layer functions replacing prose-mediated configuration copying) gains its strongest alignment argument by citing it.

## spec-workflow-20261030T194924-jay-flowers

Spec proposals authored after an org constitution amendment can carry a stale Constitution Alignment section. The forward-aggregate-correlation-id proposal (created 2026-10-30) assessed only the four pre-amendment principles (I-IV) while the org constitution v1.4.0 (amended 2026-10-14) carries six, omitting V Security by Default and VI Deterministic Execution — the latter directly material to a change that adds instruction prose to commands. The stale enumeration also propagated into tasks.md's constitution-verification task (5.4). Constitution Alignment sections and their verification tasks must be derived from the constitution file's current principle list at authoring time, never from a remembered or templated set.

