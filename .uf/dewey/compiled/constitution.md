---
tier: draft
compiled_at: 2026-12-01T21:17:44Z
compiled_by: dewey-distill-auto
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
synthesis_model: gpt-6.2-sol
---

# Constitution

## Current State (November 2026)

### Version and Compliance Review

- The Unbound Force org constitution is **v1.4.0**, amended **2026-10-14**, with **six active principles (I–VI)**. The `unbound-force/unbound-force` meta repo is governed directly by the org constitution, not by a hero repo’s four-principle constitution. See [Open Conflicts](#open-conflicts) for discrepancies in the recorded names and amendment history. [constitution-check-20261028T142736-jay-flowers, openspec-20261030T194932-jay-flowers]
- Every OpenSpec proposal’s **Constitution Alignment** section and its implementation-time constitution-verification task MUST cover the same full set of active principles. The **Compliance Review** gate MUST verify alignment with all active principles at each planning phase. An omitted assessment makes the gate record incomplete even if the design would have passed. [constitution-check-20261028T142736-jay-flowers, openspec-20261030T194932-jay-flowers, spec-review-20261028T142730-jay-flowers, spec-workflow-20261030T194924-jay-flowers]
- Re-derive the assessment from the consuming repo’s active `.specify/memory/constitution.md` at authoring time and after each amendment. Never use memory or a prior proposal as the source of the principle list. When porting a proposal across repos, remap the names as well as the count; org proposals can make the scope explicit with “Assessed against the Unbound Force org constitution.” [constitution-check-20261028T142736-jay-flowers, openspec-20261019T134424-jay-flowers, spec-review-20261028T142730-jay-flowers, spec-workflow-20261030T194924-jay-flowers]
- Verification recipe: grep the active constitution for `^### [IVX]+\.` headings, then diff the resulting names and count against the proposal’s Constitution Alignment headings before treating the gate as complete. Record the constitution version next to the check so staleness is detectable later.
- Principle VI PASS claims require concrete evidence, not assertions. Cite the documented mitigation—such as an identical enforcement command, checked-in values, an absorbing margin, or CI as platform confirmation—rather than denying that a risk exists. Reviewers should compare each PASS justification against the design risk register for contradictions.

### Hero Alignment and Supremacy

- Hero and site constitutions **extend** the org constitution; the org constitution **prevails on cross-cutting concerns** under the v1.4.0 Hero Constitution Alignment rule.
- The website repo’s live constitution is the scaffold-default org-style document: Autonomous Collaboration, Composability First, Observable Quality, Testability, and Security by Default. Its old principles—Content Accuracy, Minimal Footprint, and Visitor Clarity—survive only in historical spec artifacts.
- Principle II’s independent-installability requirement applies to **heroes**: Gaze, Dewey, Replicator, and `uf` are separately installable binaries. **Personas** such as Cobalt-Crush, Mx-F-coach, and constitution-check are agent files deployed by `uf init`. Issue #559’s agent-level wording comes from `VISION.md`, not Principle II, and persona-level install granularity does not exist beyond the `--divisor` carve-out. Identify which layer a claim concerns before deciding whether it is overstated. [constitution-governance-20261102T052138-jay-flowers]
- Re-verify the substance of long-lived issues rather than relying on their line numbers or flag counts. Issue #559 cited `scaffold.go` lines 478/1422, now 785/1881, and three `uf init` flags; the reviewed code had five, but `--stealth` and `--check` are not persona-selection flags. [constitution-governance-20261102T052138-jay-flowers]

### Amendment Path

- Amendments are exempt from the spec-workflow prerequisite but must be documented retroactively. They go through governance review, not ad-hoc edits.
- `shield-constitution-from-force`: agent sessions must not weaken constitution MUST rules under review pressure. The constitution file is protected from scaffold force-overwrites via `isNeverOverwrite`, separate from `isToolOwned`. The council approved the separation on 2026-08-14; exact-string comparison is safe because `relPath` comes from `fs.WalkDir` on `embed.FS`, a binary-controlled input.
- Amendments adding a principle MUST sweep both the constitution body and the README for hard-coded counts and enumerations in the same change. The SYNC IMPACT REPORT covers only the comment block. Grep count words such as “four,” “five,” and “six,” and re-enumerate every principle list.
- Recheck counts in issue decisions at implementation time, especially when the issue predates or overlaps an amendment. Prefer count-free schema instructions such as “all org constitution principles,” or derive the list from the constitution’s Core Principles section at runtime. A count agreed in issue triage is not a substitute for the live list. [constitution-alignment-20261102T024329-jay-flowers]

### Known Gaps and Drift Surfaces

- The four-principle enumeration flagged in issue #824 and the October 25 audit is in **`.opencode/agents/constitution-check.md`**, not `.opencode/commands/constitution-check.md`, which does not exist. The actual command, `uf.constitution-check.md`, is a thin orchestrator with no principle list. The agent hard-codes four at lines 43 and 95, says “count, always 4” at line 99, and uses “All four findings” in its decision criteria at line 108. [constitution-governance-20261102T000209-jay-flowers]
- Fix the canonical agent and sync the tool-owned scaffold mirror at `internal/scaffold/assets/opencode/agents/constitution-check.md`; embedded assets MUST match canonical sources. The durable fix, consistent with Principle VI and determinism pack DE-001, is to derive the principle list at check time rather than replace one hard-coded count with another. [constitution-governance-20261102T000209-jay-flowers]
- Issue #713, filed 2026-10-13 for the OpenSpec 1.14.1 upgrade, shows how an issue’s **Agreed decisions** can propagate drift into `schema.yaml`. Decision 2 would change the unbound-force proposal instruction from “all three org constitution principles” to four. Four matches the cited Dewey, Gaze, and Replicator hero constitutions, not the six-principle org constitution. Implementing the decision verbatim would recreate the defect in the forked schema. [constitution-alignment-20261102T024329-jay-flowers]
- Old org proposals and hero templates can both produce a four-principle assessment, but the failures differ: an old org template omits V and VI, while a hero template may assess a different governing document altogether. A stale proposal can also propagate the omission into `tasks.md`. [constitution-check-20261028T142736-jay-flowers, openspec-20261019T134424-jay-flowers, openspec-20261030T194932-jay-flowers, spec-workflow-20261030T194924-jay-flowers]

## History

- **2026-08-14 — `shield-constitution-from-force`:** The review council voted unanimously to approve (5 Divisor agents; 1 MEDIUM auto-fixed, 2 LOW). The Architect scored the `isToolOwned` / `isNeverOverwrite` separation 9/10. This established the constitutional-shielding rule.
- **2026-10-12 — four-principle assessment gap:** Templates and habits still assessed only I–IV after Security by Default became active. `finale-token-reduction`, created that day, was an early example.
- **2026-10-14 — v1.4.0 (1.3.1 → 1.4.0):** The amendment exposed the need for a full count sweep. Hero Constitution Alignment still said heroes “MAY add principles beyond the five org principles,” and `README.md` still enumerated four while the live constitution had five before the amendment.
- **2026-10-15 — post-amendment drift:** `persist-unleash-summary`, created one day after the amendment, assessed only I–IV even though its tool extraction substantively addressed VI. A reliable counterexample was `unleash-direct-review-dispatch` task 7.1: a dedicated I–VI verification task paired with a proposal section covering all six.
- **Cross-repo template drift — PR #752:** `gaze-ai-report` copied the principle set from Gaze’s `reusable-gaze-ai-report` proposal verbatim. Gaze v1.3.0 lists Accuracy, Minimal Assumptions, Actionable Output, and Testability; the resulting check assessed the wrong constitution even though the work complied with all six org principles. [openspec-20261019T134424-jay-flowers]
- **2026-10-20 — use the strongest alignment evidence:** Emitter/validator unification is a direct example of Deterministic Execution. Omitting VI forfeits what may be the strongest PASS case.
- **2026-10-22 — evidence rule:** `ts-plugin-coverage-gate` claimed “same-commit coverage measurement is deterministic,” but `design.md` documented cross-platform V8 coverage divergence between local macOS and `ubuntu-latest` CI. This was the class of divergence that forced a 0.5 epsilon in `ci_crapload.yml`; the design absorbed it with a 1.18-point margin.
- **2026-10-23 — persistent drift:** `rebase-upstream-before-push`, nine days after the amendment, still assessed only I–IV even though design D2 cited the determinism gate to justify in-tool fetch. `seam-verification` explicitly assessed V and VI. The days just after an amendment are the highest-risk window.
- **2026-10-25 audit:** Confirmed that the website constitution had been replaced by the scaffold default and flagged the remaining four-principle check. The latter is in the delegated agent, not the command. [constitution-governance-20261102T000209-jay-flowers]
- **2026-10-28 — `derive-per-run-timeout`:** Fourteen days after the amendment, both the proposal and its verification task omitted V and VI. Both assessments would have passed, but the gate record was incomplete. The repo’s own `unleash-deterministic-tools` D11 had already cited VI on 2026-10-17. Replacing prose-mediated configuration copying with deterministic tool functions is precisely the kind of change that benefits from citing VI. [constitution-check-20261028T142736-jay-flowers, spec-review-20261028T142730-jay-flowers]
- **2026-10-30 — `forward-aggregate-correlation-id`:** The proposal and `tasks.md` task 5.4 assessed only I–IV. VI was directly relevant because the change added instruction prose to commands. Same-subsystem predecessors `fix-review-dispatch-recovery` and `fix-review-dispatch-correlation-release` provide examples of the full assessment shape. [spec-workflow-20261030T194924-jay-flowers, openspec-20261030T194932-jay-flowers]

## Open Conflicts

- **Names of principles I–IV:** Several accounts list **I Autonomous Collaboration, II Composability First, III Observable Quality, IV Testability**, followed by **V Security by Default** and **VI Deterministic Execution**. [constitution-check-20261028T142736-jay-flowers, openspec-20261019T134424-jay-flowers, openspec-20261030T194932-jay-flowers]
- **Alternative names for I–IV:** The October 28 OpenSpec account instead lists **I Direction, II Quality, III Prudence, IV Transparency**, with the same names for V and VI. Verify the headings in the live constitution rather than copying either enumeration. [openspec-20261028T142726-jay-flowers]
- **Amendment history for Principle V:** The existing history records **V Security by Default** as added in **v1.3.0** and **VI Deterministic Execution** as added in **v1.4.0**. The constitution-check agent investigation likewise describes two separate amendments. [constitution-governance-20261102T000209-jay-flowers]
- **Alternative amendment history:** The October 30 OpenSpec account attributes both V and VI to the **v1.4.0** amendment on 2026-10-14. Both accounts agree that V and VI are active in v1.4.0. [openspec-20261030T194932-jay-flowers, constitution-governance-20261102T000209-jay-flowers]
