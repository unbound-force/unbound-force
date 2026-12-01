---
tier: draft
compiled_at: 2026-10-25T16:27:44Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - documentation-gate-20261009T171033-jay-flowers
  - documentation-gate-20261010T140558-jay-flowers
  - documentation-gate-20261010T172857-jay-flowers
  - component-removal-documentation-20261011T022008-jay-flowers
  - documentation-gate-20261012T145518-jay-flowers
  - documentation-20261014T120913-jay-flowers
  - documentation-20261014T123134-jay-flowers
  - documentation-20261014T151529-jay-flowers
  - documentation-20261014T165443-jay-flowers
  - documentation-gate-20261014T165541-jay-flowers
  - documentation-gate-20261014T171112-jay-flowers
  - documentation-gate-20261014T173702-jay-flowers
  - documentation-gate-20261014T181318-jay-flowers
  - documentation-gate-20261014T181322-jay-flowers
  - documentation-gate-20261014T182421-jay-flowers
  - documentation-gate-20261014T182424-jay-flowers
  - documentation-gate-20261014T185718-jay-flowers
  - documentation-gate-20261015T123104-jay-flowers
  - documentation-20261015T135914-jay-flowers
  - documentation-gate-20261015T135915-jay-flowers
  - documentation-gate-20261015T141235-jay-flowers
  - documentation-triage-20261015T150712-jay-flowers
  - documentation-gate-20261015T161945-jay-flowers
  - documentation-gate-20261015T164721-jay-flowers
  - documentation-gate-20261015T234405-jay-flowers
  - documentation-gate-20261015T234416-jay-flowers
  - documentation-gate-20261016T115036-jay-flowers
  - documentation-gate-20261016T132704-jay-flowers
  - documentation-gate-20261016T132707-jay-flowers
  - documentation-gate-20261016T135618-jay-flowers
  - documentation-gate-20261016T151132-jay-flowers
  - documentation-20261016T152651-jay-flowers
  - documentation-gate-20261017T031855-jay-flowers
  - documentation-triage-20261017T033612-jay-flowers
  - documentation-gate-20261017T123527-jay-flowers
  - documentation-gates-20261017T222146-jay-flowers
  - documentation-gates-20261017T234706-jay-flowers
  - documentation-gate-20261019T022435-jay-flowers
  - documentation-gate-20261019T122049-jay-flowers
  - documentation-gate-20261019T153508-jay-flowers
  - documentation-gate-20261019T164207-jay-flowers
  - documentation-gate-20261019T171722-jay-flowers
  - documentation-gate-20261019T223127-jay-flowers
  - documentation-gate-20261020T001448-jay-flowers
  - documentation-gate-20261020T165713-jay-flowers
  - documentation-gate-20261020T170538-jay-flowers
  - documentation-gate-20261020T170546-jay-flowers
  - documentation-gate-20261020T182842-jay-flowers
  - documentation-gate-20261022T121705-jay-flowers
  - documentation-gate-20261022T130002-jay-flowers
  - documentation-20261022T180320-jay-flowers
  - documentation-gate-20261022T180737-jay-flowers
  - documentation-gate-20261022T200534-jay-flowers
  - documentation-gate-20261022T224955-jay-flowers
  - documentation-20261022T224957-jay-flowers
  - documentation-gates-20261022T225014-jay-flowers
  - documentation-gate-20261022T225027-jay-flowers
  - documentation-drift-20261023T155950-jay-flowers
  - documentation-20261023T162203-jay-flowers
  - documentation-20261023T202058-jay-flowers
  - documentation-20261023T211827-jay-flowers
  - documentation-gate-20261024T150858-jay-flowers
  - docs-gate-20261102T045331-jay-flowers
  - documentation-20261103T164613-jay-flowers
  - documentation-gate-20261014T220253-jay-flowers
  - documentation-gate-20261026T105139-jay-flowers
  - documentation-gate-20261026T105141-jay-flowers
  - documentation-gate-20261026T153159-jay-flowers
  - documentation-gate-20261026T212606-jay-flowers
  - documentation-gate-20261027T001602-jay-flowers
  - documentation-gate-20261027T011439-jay-flowers
  - documentation-gate-20261027T133940-jay-flowers
  - documentation-gate-20261027T154819-jay-flowers
  - documentation-gate-20261027T154823-jay-flowers
  - documentation-gate-20261027T182839-jay-flowers
  - documentation-gate-20261028T174457-jay-flowers
  - documentation-gate-20261029T172412-jay-flowers
  - documentation-gate-20261029T182746-jay-flowers
  - documentation-gate-20261030T212218-jay-flowers
  - documentation-gate-20261031T133106-jay-flowers
  - documentation-gate-20261031T221008-jay-flowers
  - documentation-gate-20261101T215711-jay-flowers
  - documentation-gate-20261101T221943-jay-flowers
  - documentation-gate-20261101T225405-jay-flowers
  - documentation-gate-20261101T233334-jay-flowers
  - documentation-gate-20261101T233336-jay-flowers
  - documentation-gate-20261101T233340-jay-flowers
  - documentation-gate-20261101T233618-jay-flowers
  - documentation-gate-20261101T233623-jay-flowers
  - documentation-gate-20261102T001434-jay-flowers
  - documentation-gate-20261102T001438-jay-flowers
  - documentation-gate-20261102T001553-jay-flowers
  - documentation-gate-20261102T013520-jay-flowers
  - documentation-gate-20261102T211409-jay-flowers
  - documentation-gate-20261103T191454-jay-flowers
  - documentation-gate-20261103T191456-jay-flowers
  - documentation-gates-20261101T221945-jay-flowers
  - documentation-gates-20261102T023722-jay-flowers
  - documentation-gates-20261102T055930-jay-flowers
  - documentation-gates-20261102T133013-jay-flowers
  - documentation-pipeline-20261101T233833-jay-flowers
  - issue-triage-20261101T225409-jay-flowers
  - issue-triage-20261101T225745-jay-flowers
  - issue-triage-20261102T010204-jay-flowers
  - issue-triage-20261102T011442-jay-flowers
  - issue-triage-20261102T025707-jay-flowers
topic: documentation-gate
---

# Documentation Gate

## Current State (October 2026)

### The gate stack

User-facing changes carry THREE stacked, independent pre-merge requirements — satisfying one
satisfies neither of the others:

1. **AGENTS.md Documentation gate** (bullet 2): docs issue against the CURRENT repo before PR
   merge. Exempts internal refactoring, test-only, CI-only, spec artifacts.
2. **Org constitution Cross-Repo Documentation rule** (v1.4.0,
   `.specify/memory/constitution.md:290-296`): tracking issue in unbound-force/website before
   the implementing PR merges. Exempts ONLY purely internal (refactoring, test-only, CI-only) —
   NO spec-artifacts exemption.
3. **Change-entry assessment gate**: CHANGELOG.md / AGENTS.md / README.md assessment before
   marking tasks complete; retrospective learnings (`.uf/dewey/learnings`, `.uf/dewey/compiled`)
   satisfy it.

A CHANGELOG-entry task alone satisfies neither filing gate. AGENTS.md phrases its gate as
"against the current repo," which reads as the complete requirement; the website rule lives in
the constitution's Development Workflow section and earlier AGENTS.md revisions
(specs/030-agents-md-guidance), so tasks citing "the documentation gate" singular skip it —
Constitution Alignment sections assess only numbered principles and miss it too.

### What triggers the gates (user-facing breadth)

- Any tool registered in a plugin's `server()` is user-facing even if consumed only by sibling
  tools (#696, fetch-pr-review-context, HIGH, blocked APPROVE). Plugin tool output, TUI-visible
  behavior, result envelopes, and scaffold-mirrored assets count too — bug fixes included;
  "behavioral bugfix, no structural or usage change" addresses content impact only, and defect
  fixes that alter observable behavior count (previously-null output now populated).
- `.opencode/skills/` and `.opencode/uf/packs/` additions alter agent and review-council
  behavior repo-wide; "does not propagate via `uf init`" is not "not user-facing." Constitution
  amendments (website constitution page; hero alignment) and convention-pack additions
  (specs/030 data-model lists "New convention pack added") are likewise gated.
- Scaffold mirrors inherit the underlying change's status: byte-identical mirrors of internal
  refactors are exempt; mirrors of user-visible changes deploy as user-facing via `uf init`.
- Countable-set changes (principles, packs) need a repo-wide ordinal-count grep excluding
  point-in-time records; live `.opencode/` hits are drift-enforced against scaffold twins
  (chore-branch delivery), so extend the docs-gate issue in the same change
  (constitution-check.md's stale "four org principles").

### Exemptions and how to claim them auditably

Blanket behavior-neutral instruction-prose exemptions (granted Oct 17 for command-prose rewrites
with preserved contracts) were replaced Oct 17-22 by auditable exempt-or-file decisions: (a)
named exempting rule, (b) no-user-facing-surface determination with basis, (c) PR-description
record, (d) change-entry artifacts still shipped (CHANGELOG entry; AGENTS.md convention
sentence). Pattern: ts-plugin-coverage-gate task 3.3 (CI-only exemption).

"The decision noun is not the artifact" (determinism pack DE-008): a checked documentation task
recording a "documentation-issue decision" with no issue numbers and no exemption rationale is
unsatisfied — HIGH even when CHANGELOG/AGENTS assessment is complete (unleash-pipeline-hardening
7.3; delegation-skill-enforcement 5.3; spec-review-per-finding-gate 3.3, incl. the named-action
variant: "file the issue" checked [x] with no recorded number). Exemption claims must be
reconciled against the change's own behavior-delta statements and can be outlived — a maintainer
may file later without updating the record (#789 after a dated "no repo docs issue" exemption).

### Filing and verification discipline

- **Record both issue numbers at filing time** — tasks.md task line, CHANGELOG "Docs: #N"
  trailer, or proposal Documentation Impact. A checked checkbox is not evidence; reviewers
  verify read-only via `gh issue view <N> --json number,title,state,labels,url`.
- **Labels**: website repo uses `docs` (live-verified Oct 25 2026). Main repo has BOTH `docs`
  (20 open) and `documentation` (13 open); dual-labeling is the emerging fix (#778 precedent).
  Verify filings by issue number, never label-filtered search alone — label filters missed #736,
  #720, #762, #781, #810, plus unlabeled #789/website#303/website#320. The Curator's canonical
  duplicate check is `gh issue list --label docs`; dispatched review sessions prohibit issue
  creation (parent executes filings), so missing-issue findings embed the full `gh issue create`
  command.
- **Duplicate avoidance attaches to every target** — authors duplicate-check the unfamiliar
  website target and skip their own repo, where predecessors live (#728/#710/#706; website
  #234/#262/#300/#302/#307 named in task 8.2 for mechanical verification). Consolidation is
  verified against the target issue body, never the task record; hedge words ("may absorb")
  signal unperformed consolidation; the fix is a scope-table edit on the umbrella issue (#743
  item 3 extending #739). Missing scope row = LOW; missing issue = HIGH.
- **Canonical docs-gate task shape** (task 8.2 exemplar; executed by seam-verification 4.4):
  per-file dispositions for docs/usage.md, docs/architecture.md, docs/heroes.md, AGENTS.md,
  README.md — the FULL gate file set including "no update needed + why" — plus duplicate-checks
  of both targets, recorded numbers, and blog/tutorial reassessment at filing with dated
  maintainer decisions. A docs-gate issue with a Dispositions section is the change's
  documentation blast-radius manifest (#810), verifiable from one `gh issue view`.
- **Review-phase fixes feed back into earlier-written docs**: a fix commit extending a failure
  contract (PR #812, commit 8359baa, retryable BASE_SYNC_COUNT envelope) leaves the CHANGELOG
  entry, usage sentences, and gate-issue bodies (#810, website#320) stale until re-checked in
  the same commit; design corrections feed back into design.md (D8's false "no external
  references" claim).
- **Derived surface lists**: grep the repo for the changed syntax — including conceptual
  phrasings, not just exact old labels (docs/heroes.md:117 survived an exact-label grep) — not
  merely pages named in the tracking issue; teaching surfaces often live in command/skill files
  the issue omits.

### Known open gaps

- uf.agent-brief.md still lists a stale "Website gate" in its 8-rule checklist; the main-repo
  label namespace is unstandardized; learnings do not propagate into new change authoring
  without an enforcing checklist (delegation-skill-enforcement regressed to a two-file
  assessment two days after the canonical shape was documented).

## History

- **Jun 5 2026 (cfd5b68)**: AGENTS.md "Website gate" renamed to the current-repo Documentation
  gate, moving the cross-repo requirement into the constitution — the root cause of persistent
  single-gate filings.
- **Sep 29 2026 (e2edd46)**: note added that retrospective Dewey learnings satisfy the
  CHANGELOG/AGENTS/README assessment gate.
- **Oct 9-12**: docs deliverables named in proposals systematically deferred past
  implementation; docs-gate tasks absent from tasks.md; #696 established plugin tools as
  user-facing.
- **Oct 14**: two-gate stacking first articulated; fix-tui-git-output-leak task 3.4 checked [x]
  while the website issue was never filed (website issue #305 predated it) and #710 was never
  updated — establishing record-the-number discipline and the PR #718/#717/website#303 label-gap
  case.
- **Oct 15-16**: dual-filing precedents (unleash-direct-review-dispatch 6.2/6.3;
  dispatch-finalize-determinism 4.4/4.6; #728+website#307; #739+website#309; PR #744
  #740+website#310); task 8.2 exemplar codified; label asymmetry documented with reversals — the
  filing flow was observed labeling `documentation` while the canonical check used `docs` (and
  earlier the reverse); coexisting labels quantified (12 `docs` vs 8 `documentation` open).
- **Oct 17-22 exemption hardening**: blanket instruction-prose exemptions replaced by auditable
  exempt-or-file decisions; scaffold-mirror inheritance rule stated; "decision noun is not the
  artifact" classified HIGH (Oct 22); ts-plugin-coverage-gate task 3.3 demonstrated the
  auditable exemption.
- **Oct 20-24 label failures and feed-back rules**: #720/#762/#781 invisible to `--label docs`
  (query returned 16, none of the three); dual-label precedent #778 (PR #783); unlabeled #789
  surfacing only via keyword search; #810/website#320 filed with empty label sets; review-phase
  fixes must extend CHANGELOG/docs/gate-issue bodies in the same commit; Dispositions-section
  blast-radius manifest (#810).
- **Oct 25 audit**: live verification of the gate stack, label state (website `docs`; main repo
  20 `docs` / 13 `documentation`), and the stale uf.agent-brief.md Website-gate entry.

## docs-gate-20261102T045331-jay-flowers

In unbound-force repositories, the documentation gate is complete only when the filed docs-issue numbers are threaded back into the change record: the CHANGELOG entry's trailing reference (Docs: #NNN, unbound-force/website#NNN) and the proposal.md Impact Docs bullet. Filing the issues satisfies the gate's existence check, but when issues are filed after the CHANGELOG entry and proposal are authored — the common late-workflow ordering — the numbers never make it into the record, and the traceability chain exists only in GitHub keyword search. Treat issue filing as a two-step act: create the issue, then record its number in the CHANGELOG entry and proposal Impact section. Docs issues should also be created with the docs label so label-filtered triage (gh issue list --label docs) can discover them; the divisor-curator duplicate-issue check and the docs pipeline both key on that label.

## documentation-20261103T164613-jay-flowers

A defect-fix PR that updates CHANGELOG.md and command prose inline still owes the docs-gate tracking issues when it touches user-facing surface. In unbound-force/unbound-force, AGENTS.md requires a `docs`-labeled issue in the current repo for user-facing changes before PR merge (exemptions: internal refactoring, test-only, CI-only, spec artifacts), and the org constitution's Cross-Repo Documentation rule requires a tracking issue in unbound-force/website for changes affecting user-facing behavior or hero capabilities. Filing both before merge keeps the exemption review honest; the PR body should cite both issue numbers.

## documentation-gate-20261014T220253-jay-flowers

In unbound-force/unbound-force, the documentation gate's duplicate-check workflow discovers prior docs issues via `gh issue list --label docs --state open`. An issue filed without the `docs` label is invisible to that query: #728 (filed 2026-10-14 for the unleash-direct-review-dispatch change) is OPEN with correct content but unlabeled, and did not appear in the docs-labeled list — it was only confirmable via the issue number recorded in tasks.md. When verifying documentation-gate compliance, resolve filings by the issue number recorded in the tasks artifact rather than by label search alone, and confirm the `docs` label is applied when filing (`gh issue edit N --repo unbound-force/unbound-force --add-label docs`). Note the convention is repo-specific: unbound-force/website docs issues (e.g., #302, #307) are conventionally unlabeled, so do not flag missing labels there.

## documentation-gate-20261026T105139-jay-flowers

A documentation-gate record's website-coverage fold claim must be re-verified against the website repo's live open issues at review time, by keyword search rather than label filter. In PR #837 (spawn-subtask-classification-params, unbound-force/unbound-force), the Task 4.2 record and gate issue #834 asserted the spawn-tool website coverage folded into unbound-force/website#317 ("no new website issue"); in fact unbound-force/website#329 — filed the same day from the parallel tool-side replicator#143 workflow, tracking the identical forge_spawn_subtask contract (task_classification/skill/skill_absent_reason, failure codes) — was open, unlabeled, and unlinked from both the record and #317. Fold rationales go stale the moment a parallel workflow files an on-point tracker. Child reviewers cannot file or edit issues, so the verification path is: keyword-search the website repo's open issues for the contract's parameter and tool names (label filters also miss unlabeled issues like #329), then check each hit's scope against the fold claim before treating the cross-repo gate as satisfied.

## documentation-gate-20261026T105141-jay-flowers

Recurrence of the docs-label gotcha (learning documentation-20261023T162203): gate issues are still filed without the `docs` label that label-keyed duplicate checks depend on. unbound-force/unbound-force#834 (spawn-subtask-classification-params documentation-gate issue, filed 2026-10-25) carries only the `documentation` label and is absent from `gh issue list --repo unbound-force/unbound-force --label docs --state open` results (verified 2026-10-26), while the parent gate issue #791 and siblings #781/#778 carry both labels; the same-day unbound-force/website#329 was filed with an empty label set entirely. Until #825 standardizes the label namespace, gate-issue filing should apply both `docs` and `documentation` labels (or label after the fact with `gh issue edit <N> --add-label docs`), and duplicate checks should search by keyword rather than label alone.

## documentation-gate-20261026T153159-jay-flowers

Recurrence of the two-halves documentation-gate conflation at spec-authoring time (2026-10-26, openspec/changes/update-run-pipeline-plan task 3.3): a tasks.md doc-gate task authored four days AFTER the two-halves learnings (content-pipeline-20261023T145632-jay-flowers, documentation-gates-20261022T225014-jay-flowers) still named only the in-repo docs issue — stored learnings do not reach spec-authoring time, so the both-repositories enumeration must be enforced at spec review. Spec-review-mode detection recipe: when a change's proposal Impact section claims user-facing behavior or scaffold propagation, grep the change directory for "unbound-force/website"; zero hits in tasks.md/proposal.md means the constitutional Cross-Repo Documentation half is unscheduled. Confirm with `gh issue list --repo unbound-force/website --state all --search "<command-or-feature keyword>"` — zero results verifies nobody filed it outside the spec (run-pipeline-plan returned zero website issues in any state on 2026-10-26). The complete pattern is templated by rebase-upstream-before-push: in-repo docs issue #810 paired with unbound-force/website#320, both referenced in the change record.

## documentation-gate-20261026T212606-jay-flowers

A single change can ship an empirical retrospective learning and instruction text that directly contradict each other, because the learning is stored during the retrospective — after the command/spec/design/CHANGELOG text was authored from design assumptions — and nothing reconciles them before PR submission. Verified on update-run-pipeline-plan (unbound-force/unbound-force PR 839, 2026-10-26): learning uf-workflow-20261026T182050 recorded that delegated children cannot surface question-tool prompts (two whole-pipeline /uf.unleash delegations timed out at the 30-minute cap, the first hung at the spec-review per-finding gate, parent had to relay), while the command file, its scaffold mirror, the spec's ADDED 'Direct Human Gate Surfacing' requirement, design D3, the CHANGELOG entry, and the docs-gate issue bodies filed under task 3.3 all claimed gates surface directly through parented child sessions. The docs gate verified documentation presence (CHANGELOG, mirror sync, filed issues), not accuracy of the claim against the change's own evidence — a checked doc-gate task can therefore ship a contradiction. Recipe: before PR submission, for each learning stored during the change, grep every documentation artifact the change ships (command file, scaffold mirror, spec delta, design doc, CHANGELOG entry, filed docs-issue bodies) for present-tense claims about the behavior the learning observed; scope, correct, or remove contradictions in every location, re-sync the drift-detection mirror, and correct the filed issue bodies. Precedence rule: a stored learning with observed specifics (timestamps, timeouts, task state, workaround performed) outranks instruction prose authored from an unverified design assumption; correct the prose, not the learning, unless new evidence shows the learning wrong.

## documentation-gate-20261027T001602-jay-flowers

Section overlap is not delta absorption: when a documentation-gate search-first considers consolidating into an open issue (reference-not-duplicate), the consolidation precedent does not transfer just because the open issue scopes the same docs sections. unleash-interactive-clarify task 6.2 (2026-10-27) found that #739's scope table pins the deterministic-tool migration deltas (tool-driven steps, artifact-first resume, unleash-summary artifact) for the same docs/usage.md and docs/architecture.md sections the clarify ask gate supersedes ("Exits to human judgment only when it encounters ambiguity, review failures, or merge conflicts"), so the marker-superset consolidation (which referenced #739 for a workflow delta that change's scope arguably absorbed) did not apply — the scope table's enumerated deltas, viewed via gh issue view, are the ground truth. Verdict: file both gate targets fresh (unbound-force#840 + unbound-force/website#335, cross-referenced, overlapping siblings referenced for consolidation-at-landing), and name the open issue as the consolidation point inside the filed issue rather than presuming absorption. Extends the documentation-gate learning family (per-file dispositions + both targets recorded in tasks.md at filing time; Dewey MCP was unavailable at storage time, so this learning was written directly to the vault file convention).

## documentation-gate-20261027T011439-jay-flowers

Website-side docs-gate issues filed from the meta-repo can be de-conditionalized at review time with Dewey's indexed website content: the filing session (Dewey MCP unavailable, search-first limited to the website repo's open gh issues) had to hedge its issue scope — "If the website documents the /uf.unleash pipeline..." — but the review session's Dewey full-text search over the website index confirmed the affected pages directly (content/docs/getting-started/product-owner, content/blog/unleash-in-practice, a demo deck), turning a hypothetical scope into a named-page checklist. Presence in the index is sufficient to make the issue concrete; absence is not conclusive (disk-website indexes lag), so re-verify at landing. Filing-time scope hedging under unavailable tooling is honest; review-time verification should close it and feed the page names back into the issue.

## documentation-gate-20261027T133940-jay-flowers

Filed docs-gate issue bodies are the one claim-carrying surface of a change that lives outside the git diff, so a review-feedback fix commit can reconcile a falsified behavioral claim across every file surface — command, byte-identical scaffold mirror, spec delta, design, proposal, tasks, and CHANGELOG, with the amended doc-gate task still checked [x] — while both filed issues retain the pre-correction claim, and a diff-scoped reviewer sees none of the gap. Verified on update-run-pipeline-plan (PR #839, checked 2026-10-27 via gh issue view): fix commit 1c11f8b corrected the gate-surfacing claim in every in-repo surface, yet in-repo docs issue #838 still read "gates inside delegated commands surface directly to the human from the delegated child sessions" and unbound-force/website#332 "the question surfaces directly to the operator" — the exact claim the change's own learning (uf-workflow-20261026T182050: two whole-pipeline delegations hung at question gates until the 30-minute cap) disproved — while the amended task 3.3 requires both bodies to enumerate "(question-tool prompts inside a parented child do not surface)". Reviewer recipe: whenever a fix commit amends a doc-gate task's issue-body enumeration, or reconciles a claim the change's own learnings falsified, read the filed issues out-of-band (gh issue view <N> --repo <repo> --json body) and diff each body's behavioral claims against the corrected enumeration before approving; the repair is also out-of-band (gh issue edit <N> --body-file) and cannot ride in the fix commit, so both the correction and its verification need an explicit step. Complements uf-workflow-20261026T214955 and compiled/documentation-gate, which prescribe extending gate-issue bodies in the same commit: those state the rule; this adds the detection mechanism for the surface the diff cannot show.

## documentation-gate-20261027T154819-jay-flowers

The unbound-force documentation gate for user-facing changes is two-target, not one: (a) a docs-labeled issue in the current repo (AGENTS.md documentation gate rule) and (b) a GitHub issue in unbound-force/website (org constitution v1.4.0 Development Workflow Cross-Repo Documentation rule). tasks.md files should carry a single gate-assessment task covering both targets with search-first consolidation — the established wording pattern is: file documentation issues against the current repo AND unbound-force/website, search for existing open issues first and extend them instead of filing duplicates, cover CHANGELOG.md, README.md, and AGENTS.md impact, and mark tasks complete only once both issues exist. Precedents: unleash-deterministic-tools task 8.2, unleash-interactive-clarify task 6.2, clarification-marker-superset task 5.2, delegation-skill-enforcement. Exemption from the website target requires a recorded rationale (seam-verification precedent: internal-only change, users interact through the host CLI). A task covering only the current-repo target with no recorded exemption rationale is a convention gap at MEDIUM severity in spec review.

## documentation-gate-20261027T154823-jay-flowers

Spec-review heuristic for the stacked documentation gates: a documentation task that correctly names and scopes the AGENTS.md repo-local gate ("file a documentation issue against this repo") can still leave the org constitution's Cross-Repo Documentation gate (unbound-force/website tracking issue, MUST exist before the implementing PR merges for user-facing changes) entirely untasked. Single-gate scoping is the subtler conflation form: unlike a targetless "file a documentation issue" task, a task citing the AGENTS.md gate with the correct repo target reads as complete. Observed in replicator-version-floor spec review (2026-10-27): task 3.2 cited the AGENTS.md gate while no task, Impact entry, or constitution-alignment note covered the website gate. Review check for a spec that self-identifies as user-facing: grep tasks.md and proposal.md for "unbound-force/website" — sibling-change convention (unleash-deterministic-tools task 8.2, unleash-interactive-clarify task 6.2, unleash-direct-review-dispatch task 6.3) names the repo explicitly, so absence of the string means the second gate is untasked and needs a search-first file-or-reference task recording both issue numbers, or a recorded exemption rationale (none applies to user-facing CLI output changes; the constitution exempts only purely internal, test-only, or CI-only changes). Extends learnings documentation-gates-20261022T225014 and documentation-gate-20261014T185718, which cover the general conflation and its implementation-phase form.

## documentation-gate-20261027T182839-jay-flowers

A docs-gate issue with a Dispositions section does not by itself satisfy the org constitution's Cross-Repo Documentation gate. In unbound-force/unbound-force (replicator-version-floor review, 2026-10-27), the local docs-gate issue (#844) followed the model Dispositions pattern yet still left its Website line as an unresolved conditional ("no website tracking issue known for this change; link one here if the website documents uf doctor output"), and tasks.md carried only one docs-issue task targeting the current repo — so the constitution's before-merge website-repo MUST reached the review council unresolved, at the last checkpoint where it can still be verified. Rule: the Website disposition line must resolve to a filed issue number or an explicit not-applicable decision with rationale before the review council runs, and tasks.md needs one task per gate, each recording its filed issue number at filing time (exemplar: dispatch-finalize-determinism tasks 4.4/4.6).

## documentation-gate-20261028T174457-jay-flowers

When a spec's documentation-gate task enumerates user-facing surfaces for a file-or-exempt classification, enumerate by surface type exhaustively: input contracts, output fields, configuration fields, instruction/prose changes, AND behavior/semantics changes to existing tools. The derive-per-run-timeout spec review series caught two successive omissions in the same task 8.3 enumeration — review-matrix config fields (iteration 3) and the redispatch_failed_runs recovery behavior change, cancelled runs becoming re-run targets with changed refusal semantics (iteration 4) — because the enumeration covered structural surface types but not the semantic surface of changed tool behavior. An exemption rationale is only as complete as the enumeration it is required to address, so any user-facing surface omitted from the enumeration is a surface an exemption can silently skip.

## documentation-gate-20261029T172412-jay-flowers

Cross-repo documentation-gate exemptions self-contradict when the same spec classifies the changed surface as user-facing for the sibling gate: the unbound-force org constitution's Cross-Repo Documentation rule triggers independently on four conditions (user-facing behavior, hero capabilities, CLI commands, workflows), so an exemption resting solely on "observable command behavior unchanged" leaves the other triggers unaddressed — and scaffold-mirrored plugin tools (shipped byte-identical to every uf-init consumer) are deployed capability surface, not purely internal plumbing. Seen in spec review of openspec/changes/extend-fetch-pr-review-context (2026-10-29): the proposal filed the repo-local docs issue because "new plugin tools are user-facing capability surface" while exempting the website issue because "/uf.fix-ci's observable behavior is unchanged" — the same surface cannot be user-facing for one gate and beneath the other's threshold unless the rationale addresses the differing trigger lists. Exemptions also inherit the search-first convention: keyword-search the website repo's open issues for the affected command/tool names before claiming the threshold is unmet (unbound-force/website#342 carried the /uf.fix-ci command reference and #310 tracked plugin tool parameter behavior — both on-point, both unmentioned), then reference/consolidate or record the per-trigger exemption basis.

## documentation-gate-20261029T182746-jay-flowers

A spec's documentation-impact assessment task should verify the full user-facing docs surface, not a fixed five-file list (AGENTS.md, docs/usage.md, docs/architecture.md, README.md, QUICKSTART.md). In unbound-force/unbound-force the docs/ tree also carries heroes.md, cli-reference.md, configuration.md, fullsend-setup.md, and RELEASE_PROCESS.md. Cheap verification recipe for additive plugin-tool changes: grep docs/ plus README.md and QUICKSTART.md for the tool names, the affected command name, and the raw mechanics strings the change replaces (e.g. "gh pr checks", "gh run view") — zero matches outside internal learnings-review retrospectives confirms the no-change disposition extends to the unnamed files. Record the sweep result in the docs-gate issue so the disposition's completeness is auditable, extending the 2026-10-27 superseded-sentence sweep practice (learning documentation-gate-20261027T132015) to no-change scope verification.

## documentation-gate-20261030T212218-jay-flowers

Guidance-flavored changes still trip the user-facing documentation gates when they touch canonical convention packs, scaffold behavior, or plugin tool envelopes — the gates bind to deployment surfaces, not to the change's flavor. quick/sibling-evidence-agent-guidance updated AGENTS.md but initially left two obligations unmet at review time: no CHANGELOG.md Unreleased entry (repo convention: "All notable changes to this project are documented in this file", format `- <change-name>: <summary>` with Spec:/Docs: citations) and no unbound-force/website documentation issue (constitution Cross-Repo Documentation rule: required before the implementing PR merges for changes affecting workflows, CLI/scaffold behavior, or hero capabilities). Assess the documentation gate against every surface the change touches — canonical pack rules, scaffold assets (uf init output), tool output contracts — not just the repo's own AGENTS.md; quick-tier routing does not exempt these surfaces.

## documentation-gate-20261031T133106-jay-flowers

Documentation-gate issue numbers have two recording surfaces in this repo: the CHANGELOG entry and the proposal's Documentation Impact section (see learnings documentation-gates-20261022T225014 and the port-uf-rebase-pr spec scenario: 'both issue numbers appear in the CHANGELOG entry and proposal.md's Impact section'). Changes whose tasks defer docs-gate classification to PR time (e.g., a task step saying 'record the decision in the PR description') reliably land the issue numbers only in the CHANGELOG entry — the proposal is never amended when the issues are filed, breaking the both-places pattern. Review heuristic: for any change citing 'Docs: #N' in its CHANGELOG entry, grep the proposal's Impact section for the same issue numbers; flag divergence at LOW severity before merge/archive. Verified in forward-aggregate-correlation-id code review (PR #883, 2026-10-31): the CHANGELOG entry cited #879 + unbound-force/website#348, but proposal.md's Impact section carried neither number.

## documentation-gate-20261031T221008-jay-flowers

Documentation-gate satisfaction in unbound-force repos is two-tracked: the in-repo docs issue (repo AGENTS.md documentation gate) and the unbound-force/website tracking issue (org constitution Cross-Repo Documentation rule) are separate obligations — filing one does not satisfy the other, and both must exist before PR merge for user-facing changes. Repair changes responding to a council 'missing documentation-issue' finding are at risk of partial satisfaction: the fix-loop author files the in-repo issue, cites it in CHANGELOG and proposal, and the artifact record then reads as gate-complete while the website issue is missing. Observed on quick/accept-variantless-parent-model (2026-10-31): in-repo #891 was filed and cited, but no website issue existed (verified by searching unbound-force/website across open and closed states for the change's keywords); precedent PR #744 satisfied both tracks (#740 + website#310). Curator verification step before accepting any docs-gate claim: search unbound-force/website across all states for the change name and its user-facing keywords, not just the in-repo tracker.

## documentation-gate-20261101T215711-jay-flowers

Documentation-gate applicability for defect fixes in unbound-force/unbound-force turns on observable workflow deltas, not on where the changed code lives. The accept-variantless-parent-model fix lives in plugin internals (.opencode/plugins/review-dispatch plus its internal/scaffold mirror), yet it changes observable /uf.review-pr, /uf.review-council, and /uf.unleash Step 6 behavior — finalization now succeeds for variantless parent models instead of failing closed INCONCLUSIVE with "requires resolved parent model and variant" — so the AGENTS.md current-repo documentation-issue gate applies and the internal-refactoring exemption does not. Triage categorization for such issues: enhancement (the remaining actionable work is documentation), not bug (the defect is already fixed; the change artifacts record the fix as shipped, tested, and council-approved). Structural note: the documentation gate is a citation pair — the council fix loop for this change demanded "both documentation-gate issue citations" in the OpenSpec artifacts, i.e. the current-repo docs issue (unbound-force/unbound-force #891) plus the unbound-force/website tracking issue required by the org constitution's Cross-Repo Documentation rule. A Curator triaging a current-repo docs-gate issue should expect the website companion to be cited in the change artifacts even when the issue body itself does not reference it, and should not mark the issue invalid for that omission.

## documentation-gate-20261101T221943-jay-flowers

Documentation-gate triage pattern (verified while triaging unbound-force/unbound-force#873): a governance documentation gate and content-pipeline significance thresholds answer different questions and must be evaluated separately. New plugin tools shipped to every consumer via the scaffold mirror are user-facing capability surface, so the repo documentation gate fires (file the tracking issue with dispositions and a docs-surface assessment) even when the change is an internal extraction that preserves all observable command behavior and the blog/tutorial significance thresholds legitimately do not trip. For cross-repo website tracking, follow the spec-planned search-first rule: run a recorded pass over open unbound-force/website issues, then create a new tracker only when no on-point one exists (fix-review-dispatch-recovery created website#313 when none existed); when on-point trackers exist, reference and consolidate on them (extend-fetch-pr-review-context consolidated on website#342 and #310) rather than duplicating — linked open trackers satisfy the tracking intent of the constitution's cross-repo documentation rule while duplicate filing violates zero-waste. Record each evaluation (gate fired, blog declined, tutorial declined, consolidation) with its threshold reasoning so every disposition is independently auditable.

## documentation-gate-20261101T225405-jay-flowers

When triaging documentation-impact tracking issues (the AGENTS.md documentation-gate artifact), cross-check the originating change's tasks.md for recorded issue numbers before treating a "no website tracking issue known" disposition as current. Documentation-gate issues are filed early (before PR merge) while the sibling unbound-force/website issue may be filed later and recorded only in the change's tasks.md, leaving the issue body's disposition section as the stale side of the pair. Verified during triage of unbound-force/unbound-force#844 (replicator-version-floor docs impact, filed 2026-10-27): the issue body says no website tracking issue is known, but the change's tasks.md task 3.2 — marked complete by 2026-10-28 — records unbound-force/website#337 as the filed website counterpart. The #739 per-surface disposition pattern anticipates this via its "confirmed or updated in the implementing PR" acceptance criterion, so the fix is linking the recorded number in the implementing PR rather than re-filing.

## documentation-gate-20261101T233334-jay-flowers

An audit checklist that hardcodes an enumeration of governance rules provides false assurance after the rules change, because nothing couples the enumeration to its source. uf.agent-brief.md's audit metric has required a "Website gate" behavioral rule since AGENTS.md renamed that gate to the current-repo Documentation gate on 2026-06-05 (cfd5b68, cross-repo requirement moved to the constitution's Cross-Repo Documentation rule); the stale entry survived ~4.5 months and now yields false positives (the audit flags the deliberately-relocated gate as missing) and false negatives (the 8-rule list omits the since-added Determinism gate and Commit scope rules), and contradicts the command's own create-mode template, which emits no Website gate. Rule enumerations consumed by audit logic need the drift discipline already applied to scaffold mirrors: derive the expected list from the authoritative source (AGENTS.md/constitution) or drift-test the enumeration against it. Hand-maintained checklists are verification-by-prose that rots silently.

## documentation-gate-20261101T233336-jay-flowers

Restated governance rule lists inside command files drift silently when the governance itself is renamed or restructured. unbound-force issue #825 (verified against the validated documentation-gate compiled article): AGENTS.md's "Website gate" was renamed to the current-repo Documentation gate (commit cfd5b68, Jun 5 2026) and the cross-repo requirement moved into the org constitution, yet uf.agent-brief.md's audit checklist still demanded a "Website gate" rule months later — contradicting the command's own create-mode template, which no longer inserts one, so auditing a freshly generated AGENTS.md produces a phantom missing-rule flag. Scaffold mirrors are protected by byte-parity drift tests, but prose restatements of governance inside command files carry no such guard and surface only via knowledge-base audits. When a command must restate a rule list, update every copy in the same change — the live .opencode/commands/ file AND its internal/scaffold/assets/ embedded mirror — and prefer referencing the authoritative AGENTS.md/constitution section over duplicating its contents.

## documentation-gate-20261101T233340-jay-flowers

Frozen governance-rule enumerations inside command-file checklists drift silently from the authoritative AGENTS.md/constitution rule set whenever gates are renamed, added, or split, and nothing catches the drift until an audit. unbound-force/unbound-force#825: uf.agent-brief.md line 386 still verifies an 8-rule list containing a "Website gate" that was renamed away on 2026-06-05 (commit cfd5b68, moving the website-issue requirement to the org constitution's Cross-Repo Documentation rule) and omits Determinism gate and Commit scope from the current 10-rule Behavioral Rules; the drift survived four months and two rule additions until the 2026-10-25 knowledge-base audit. Restated gate lists must either be derived from the authoritative source at run time or swept whenever a gate-changing change lands; mirrored scaffold copies under internal/scaffold/assets/ must be swept in the same commit; and a gate rename should file a follow-up against every instruction file that restates the rule list.

## documentation-gate-20261101T233618-jay-flowers

When a change extends a contract that sibling changes' documentation trackers already cover (parent docs-gate issue, website docs issue, epic blog tracker), the extending change's docs-gate issue avoids tracker proliferation by explicitly partitioning scope: parent-owned per-file dispositions are referenced, not duplicated; the website-side need folds into the existing website issue with a forward-accuracy note when that issue's wording predates the extension; and residual decisions are explicitly coupled to the sibling issue's open questions so they resolve together. Verified on spawn-subtask-classification-params (unbound-force/unbound-force#834, 2026-10-26): its overlap check against #791/#742/#830/website#317 found no duplicates; its per-file dispositions match the change's recorded task-4.2 gate record; the CHANGELOG entry is present (CHANGELOG.md:828); and its website line resolves to open website#317 with a note that #317's Guard-check bullet predates the change and should document the spawn tool's parameter parity (unbound-force/replicator#143) when written — the extension folded into the existing tracker instead of a duplicate filing.

## documentation-gate-20261101T233623-jay-flowers

A per-change documentation-gate issue is well-formed when it: (1) records per-file dispositions with reasoning — residual decisions tracked explicitly, pre-existing gaps deferred to their existing trackers rather than duplicated; (2) performs an explicit pre-filing overlap check against related gate issues (parent-change gate issue, epic trackers, website-side coverage); and (3) reuses existing cross-repo website coverage instead of filing a duplicate when the change extends an existing contract rather than adding a documentation surface — recording any staleness in the reused issue so eventual documentation reflects the extended contract. Validated triaging unbound-force/unbound-force#834 (gate record for spawn-subtask-classification-params): every material claim — CHANGELOG completion in-change, per-file dispositions, overlap check, website-coverage reuse via unbound-force/website#317 — was corroborated by the change's proposal.md Task 4.2 record in the Dewey-indexed knowledge graph, and the unexplained #787 refs-line entry resolved to the parent delegation-skill-enforcement change via the change's design context.

## documentation-gate-20261102T001434-jay-flowers

Documentation-gate issues for workflow-safety changes are strongest when their dispositions capture the destructive-operation guards, not just file names. unbound-force/unbound-force#810 (tracking the rebase-upstream-before-push OpenSpec change) is a well-formed example: it records that /uf.finale's new sync-with-base step pushes with git_push_force_with_lease only (never --force) after a rebase, aborts rebase conflicts via git_rebase_abort and stops, and degrades base-state check failures (e.g. offline fetch) to a warning rather than a hard block — then maps each artifact affected (CHANGELOG.md, docs/usage.md, docs/architecture.md), records explicit no-op determinations with rationale for AGENTS.md and README.md, and references the cross-repo website tracking issue (unbound-force/website#320). Triage tip: when a docs-gate issue states dispositions were "updated in the implementing PR", the issue is a verification record, not a work order — verify the claims against repository state (changelog entry present, doc step counts match, website issue exists, e.g. via the knowledge graph) instead of assuming pending documentation work.

## documentation-gate-20261102T001438-jay-flowers

A change that inserts a gate step plus a plugin tool into an existing slash-command workflow (rebase-upstream-before-push: /uf.finale step 4 sync-with-base with uf_finale_base_state, 8-to-9 step renumbering) sits below the blog and tutorial significance thresholds: no new agent, no new CLI command or subcommand, no architectural migration, and no new workflow paradigm — engineers keep following the already-documented command, whose docs/usage.md row is updated. The correct docs-gate disposition is an explicit "blog: no / tutorial: no" recorded in the issue's Dispositions section with the threshold rationale, so the content-coverage decision is auditable rather than silently skipped. Verified while triaging unbound-force/unbound-force #810 (2026-11-01): the issue carried the no/no with the inline-flow-enhancement rationale, and the tracked surfaces (CHANGELOG.md Unreleased/Added, docs/usage.md workflow + pipeline diagram + quick-reference, docs/architecture.md pipeline rows, website cross-reference unbound-force/website#320) matched the change's actual user-facing surface.

## documentation-gate-20261102T001553-jay-flowers

Documentation-gate issues are fastest to triage and execute when they follow the #808 pattern (unbound-force/unbound-force, change fix-review-dispatch-correlation-release): the title embeds the originating change name (searchable, duplicate-resistant), the body enumerates each user-facing behavior delta as a separate bullet, maps deltas to concrete documentation targets as a per-file checklist stating the specific content needed, and records doc work already completed under other tasks (e.g., the CHANGELOG entry) so remaining scope is unambiguous. This complements the docs-label and filed-issue-number-recording guidance: with the #808 structure, a triaging agent can verify each delta against the shipped tool contracts and each target against the repo without reading the change's artifacts, and implementers work the checklist without re-deriving scope — the triage verdict becomes evidence-based rather than a judgment call.

## documentation-gate-20261102T013520-jay-flowers

Docs-sweep gate issues are scoped to the governance artifact's version at filing and go stale as the artifact advances — execute the sweep against the artifact's current state, not the issue's stated version. Issue #762 scopes its sweep to the DE-005/DE-006 rules determinism.md gained at v1.1.0 (router-pattern-codification, PR #768), but the pack now sits at v1.4.0 with DE-007 (Seam Verification) and DE-008 (Delegation Skill Enforcement) added by successor changes. An executor enumerating only DE-005/DE-006 produces a rule inventory stale on arrival unless the docs explicitly scope to the pre-1.1.0 set — the issue's acceptance criteria permit exactly that scoping, which is also the lower-maintenance alternative, since docs that mirror governance rule inventories acquire a sync obligation on every future DE-NNN addition. Before sweeping, confirm the successor bumps carried their own gate records (#781 covers DE-007 at v1.2.0) so per-change scoping stays coherent. Extends learning issue-triage-20261102T011437-jay-flowers (triage-time pack-frontmatter verification and duplicate discrimination) with the execution-time hazard.

## documentation-gate-20261102T211409-jay-flowers

Restorative bug fixes that reinstate user-visible behavior do NOT qualify for the documentation-gate no-change exemption (that exemption covers internal refactoring, test-only, CI-only, and spec-artifact changes only). The fix-uf-finale-ci-poll-gh-schema change demonstrates the full compliant pattern for a restorative fix: (1) file BOTH an in-repo `docs` issue AND a `unbound-force/website` `docs` issue before the implementing PR merges; (2) thread both issue numbers into the CHANGELOG trailing reference alongside `Fixes: #N`; (3) record the docs disposition in the proposal's Impact section (task 5.3-style sub-items); (4) decline blog/tutorial opportunities with explicit rationale — a restorative change measured against the pre-break baseline is not a new capability. The crisp distinction is dual: restored behavior needs documenting (docs gate: YES) but only new capabilities need announcing (content pipeline: NO). Propagate the decline rationale into the filed issue bodies themselves ("no blog post or tutorial is requested") so downstream writers inherit the disposition.

## documentation-gate-20261103T191454-jay-flowers

The AGENTS.md documentation gate has two halves that come due at different times: assess documentation impact (CHANGELOG entry, AGENTS.md structural updates, README description changes; Dewey learnings satisfy that half) and file a per-change docs issue against the current repo before PR merge — plus, per the org constitution's Cross-Repo Documentation rule, a tracking issue in unbound-force/website for workflow-affecting changes (the preflight-project-checks precedent paired unbound-force#926 with website#373. Both gates target different repositories; satisfying one does not satisfy the other.

## documentation-gate-20261103T191456-jay-flowers

A CHANGELOG 'Added' entry is the project's own user-visibility signal: when a change records one, the AGENTS.md documentation-issue gate (file an issue against the current repo for user-facing changes before PR merge) applies by the same classification. A PR body that defers the decision — "file one if the docs gate requires it" — leaves the gate undecided at review time, so the reviewer must either see the filed issue reference or a recorded exemption rationale (e.g., report-format-only change with no stale documentation to update).

## documentation-gates-20261101T221945-jay-flowers

Unbound Force documentation gate vs. content-pipeline significance thresholds: adding new plugin tools (MCP-style capability surface shipped to every uf init consumer via the scaffold mirror) fires the AGENTS.md documentation gate even when the divisor-curator blog/tutorial significance thresholds (new agent, new CLI command or subcommand, architectural migration, new hero capability, new user workflow) do not trip — the command workflow can be fully preserved while the capability surface grows. Decision rule from the extend-fetch-pr-review-context change (#861 origin, #873 docs tracker): file the repo documentation issue; decline blog and tutorial with explicit threshold evaluations; consolidate website tracking on existing on-point open issues found by search-first resolution (website#342/#310) rather than filing duplicates; and record the full docs-surface assessment as a follow-up comment on the documentation issue. The gate's user-facing test is capability surface (scaffold-mirror distribution), not workflow change.

## documentation-gates-20261102T023722-jay-flowers

Unbound Force enforces two distinct documentation gates for user-facing changes, and triagers should check both: (1) AGENTS.md's Documentation gate requires a documentation issue in the current repo before PR merge; (2) the org constitution's Cross-Repo Documentation rule requires a tracking issue in the unbound-force/website repository before the implementing PR merges. A docs issue in the meta repo (e.g., one enumerating a spec's user-facing behavior changes with a what-needs-documenting checklist) satisfies gate 1 and should reference the website issue for gate 2. A "to be linked" note is acceptable at issue-creation time, but the website issue must exist before the implementing PR merges — a missing website link at merge time is the actual gate violation, not the meta-repo issue's existence or placement.

## documentation-gates-20261102T055930-jay-flowers

Documentation-gate tracking issues must carry the repo's docs label at filing time to stay visible to label-based triage. In unbound-force/unbound-force (2026-11-02, init-override-stubs-gitignore-sync review), doc-gate issue #916 was filed with correct title and scope and recorded in the change's notes.md, but carried no labels — while every other open docs issue in the repo carries the `docs` label (30/30 surfaced by `gh issue list --label docs --state open` at review time) and the model-matrix-delegation precedent #893 carried it. An unlabelled doc-gate issue is invisible to the label search that Curator duplicate-checks and docs triage rely on, risking duplicate filing and silently untracked documentation-gate work even though the gate's substance (issue exists, open, referenced in notes.md and the PR body) is satisfied. Fix at filing: include `--label docs` in the `gh issue create` command for doc-gate issues. Fix at review: when checking the documentation gate, verify the label alongside the issue's existence.

## documentation-gates-20261102T133013-jay-flowers

The complete two-gate documentation chain for a user-facing unbound-force change is verified across four artifacts, not just the issue tracker: (1) the proposal's Impact section names both gates (repo-local docs issue per AGENTS.md + unbound-force/website sync issue per the org constitution's Cross-Repo Documentation rule); (2) a bookkeeping task files both issues before PR merge and records their numbers; (3) the change's notes.md carries both issue numbers with their gate mappings; (4) the PR body references both issues in prose while Closes refs stay reserved for the originating feature issues. CHANGELOG entries follow the repo convention of citing the Spec path and Fixes refs only — docs-issue numbers are not required in CHANGELOG entries (the port-uf-rebase-pr scenario that required them there was change-specific; model-matrix-scaffold-deployment and init-override-stubs-gitignore-sync both omit them). Verified in the PR #918 Curator review: unbound-force/unbound-force#916 + unbound-force/website#369, both open and filed before merge.

## documentation-pipeline-20261101T233833-jay-flowers

Documentation-gate issues can have their premise invalidated when the behavior they were filed to describe changes again before the docs are written. Precedent: unbound-force/unbound-force#478 asked to document the constitution-only `.specify/` outcome of the uf init sentinel bug; the fix-init-speckit-sentinel change then restored full Speckit delegation, changing that behavior, so #827 was filed to supersede it (same pages, updated behavior) and #478 was closed. Supersession hygiene for documentation issues: the replacement issue names the superseded issue and states why the scope shifted (same pages, changed behavior), and the superseded issue is closed so the same pages are never tracked in two open issues. Corollary for triage: fix changes restore intended behavior rather than adding capability, so companion blog/tutorial issues are correctly absent while the documentation gate still applies (see learning content-pipeline-20261016T172845-jay-flowers).

## issue-triage-20261101T225409-jay-flowers

Unbound Force user-facing changes carry two distinct documentation gates: (1) the AGENTS.md documentation gate — a tracking issue in the current repo — and (2) the org constitution's Cross-Repo Documentation rule — an issue in the unbound-force/website repository before the implementing PR merges. When triaging documentation-impact issues, cross-check the linked change's tasks.md rather than trusting the issue body alone: completed gate tasks record the filed issue numbers there (replicator-version-floor task 3.2 records both unbound-force/unbound-force#844 and unbound-force/website#337), and the docs-issue body can be stale relative to that record — issue #844's website disposition said "no website tracking issue known" even though website#337 had already been filed. Flag stale website dispositions for a body update linking the filed website issue; the constitutional gate is likely already satisfied.

## issue-triage-20261101T225745-jay-flowers

In unbound-force repositories, the documentation gate produces a docs-tracking issue for each user-facing change (for example, issue #856 "docs: /uf.rebase-pr ported command" for the port-uf-rebase-pr change). Follow-on tutorial issues for the same command keyword-collide with these gate issues in duplicate searches but serve complementary scopes: the gate issue tracks reference documentation for the change, while the tutorial issue requests a task-oriented walkthrough. When triaging documentation issues, compare scope (reference vs. tutorial) before classifying as duplicate, and cross-reference related pairs so the two efforts do not produce overlapping prose.

## issue-triage-20261102T010204-jay-flowers

Unbound Force meta-repo triage gotcha: two documentation gates apply to user-facing changes and they target different repositories. The repo-level AGENTS.md documentation gate requires a docs issue against the current repo (unbound-force/unbound-force) before PR merge, while the org constitution v1.4.0 Cross-Repo Documentation rule additionally requires a tracking issue in the unbound-force/website repository for changes affecting user-facing behavior, hero capabilities, CLI commands, or workflows — also before the implementing PR merges. A docs-tracking issue filed in the meta repo (e.g., issue #789, the referenced deferral target for the spec-review per-finding decision gate change) satisfies the repo gate but not the constitutional website-repo requirement. When triaging or auditing docs issues in the meta repo, check whether a companion unbound-force/website issue exists or is referenced before considering documentation tracking complete.

## issue-triage-20261102T011442-jay-flowers

Documentation-gate record issues across distinct changes share heavy keyword overlap ("docs:" prefix, convention-pack rule ids like DE-00X, "pack/skill additions"), so Phase 1 keyword duplicate candidates are frequently false positives. Verified triaging unbound-force/unbound-force#781 (seam-verification, DE-007, parent change #765): the nearest duplicate candidate #791 tracks a different change (delegation-skill-enforcement, DE-008), and the change's own metrics.md duplicate check pre-filing found #762/#720 as nearest neighbors with different scope. Recipe: disambiguate docs-gate records on the parent change reference (#NNN / opsx branch) and the specific pack rule id before classifying duplicate; a shared DE-rule vocabulary alone is a topical match, not duplication.

## issue-triage-20261102T025707-jay-flowers

unbound-force AGENTS.md carries two identically-named "Documentation gate" bullets with different satisfaction conditions: (1) an impact-assessment gate (CHANGELOG/AGENTS/README updates) that retrospective Dewey learnings explicitly satisfy, and (2) a filing gate that MUST file a documentation issue in the current repo for user-facing changes before PR merge. Learnings satisfy only the first. Verified while triaging docs-gate issue #690 (filed for change #687 / PR #691): the PR's documentation footprint (CHANGELOG Fixed entry, openspec/changes/fix-stale-base-ref artifacts, 4 dewey learnings) satisfied the assessment gate, while #690 remains the open tracker for the actual user-facing docs/ updates (resolve_base_ref fallback behavior, review-council base-ref handling, Key Files Changed removal). When triaging documentation issues, do not close a docs-gate issue as satisfied by shipped learnings or a CHANGELOG entry — those satisfy the assessment gate, not the documentation work the issue tracks.

