---
tier: draft
compiled_at: 2026-12-14T09:35:42Z
compiled_by: dewey-distill-auto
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
  - documentation-gate-20261106T201659-jay-flowers
  - documentation-gate-20261106T211227-jay-flowers
topic: documentation-gate
synthesis_model: gpt-6.2-sol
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

At spec review, when the proposal identifies user-facing behavior or scaffold propagation, grep tasks.md and proposal.md for `unbound-force/website`; no hit means the website obligation has not been explicitly scheduled, even if the task correctly names the current-repo gate [documentation-gate-20261026T153159-jay-flowers, documentation-gate-20261027T154823-jay-flowers]. Flag that omission as a MEDIUM convention gap absent a recorded exemption, and search the website repo across all issue states by feature or command keyword to distinguish an unscheduled filing from a tracker that already exists [documentation-gate-20261027T154819-jay-flowers, documentation-gate-20261026T153159-jay-flowers]. The update-run-pipeline-plan and replicator-version-floor specs both exhibited this omission; the preflight-project-checks change demonstrated the paired filing with unbound-force#926 and website#373 [documentation-gate-20261026T153159-jay-flowers, documentation-gate-20261027T154823-jay-flowers, documentation-gate-20261103T191454-jay-flowers].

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

- Classify by the deployed surface, not the change's location, flavor, or routing tier: quick guidance touching canonical packs, scaffold behavior, or tool envelopes can owe both a notable-change entry and website tracking even when AGENTS.md was updated inline [documentation-gate-20261030T212218-jay-flowers].
- Restoring intended behavior is still an observable workflow change: accept-variantless-parent-model changed review and unleash finalization from failing closed to succeeding, despite living in plugin internals and their mirrors [documentation-gate-20261101T215711-jay-flowers]. Inline command-prose and CHANGELOG updates do not substitute for either tracker; cite both in the PR body [documentation-20261103T164613-jay-flowers].
- An Added CHANGELOG entry is the change's own user-visibility signal; at review, replace “file one if required” with a verified issue reference or a reasoned exemption, such as a report-format-only change with no stale documentation [documentation-gate-20261103T191456-jay-flowers].
- Enumerate inputs, output fields, configuration fields, instructions/prose, and changed behavior or semantics of existing tools before deciding what to file or exempt; derive-per-run-timeout task 8.3 initially missed both review-matrix configuration and changed cancelled-run redispatch/refusal behavior [documentation-gate-20261028T174457-jay-flowers].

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

Test a website exemption against all four constitutional triggers: user-facing behavior, hero capabilities, CLI commands, and workflows [documentation-gate-20261029T172412-jay-flowers]. If the local gate record calls scaffold-mirrored tools a user-facing capability, unchanged command behavior alone does not justify a website exemption; keyword-search open website trackers and reference or consolidate matching scope, or record why each trigger does not apply [documentation-gate-20261029T172412-jay-flowers]. The extend-fetch-pr-review-context change ultimately used website#342 and #310 rather than duplicating them [documentation-gate-20261101T221943-jay-flowers, documentation-gates-20261101T221945-jay-flowers].

**Documentation tracking and editorial significance are separate decisions.** A scaffolded tool can grow the capability surface enough to trigger documentation tracking without introducing a new agent, CLI command or subcommand, architectural migration, hero capability, or user workflow that warrants a blog post or tutorial [documentation-gate-20261101T221943-jay-flowers, documentation-gates-20261101T221945-jay-flowers]. Record the gate result, blog and tutorial decisions, and any consolidation separately with their rationale; #810 records an explicit blog/tutorial no/no for an inline workflow improvement [documentation-gate-20261101T221943-jay-flowers, documentation-gate-20261102T001438-jay-flowers]. A restorative fix likewise owes both trackers but does not introduce a capability relative to the pre-break baseline; put the no-blog/no-tutorial rationale in the issue bodies so downstream writers inherit it [documentation-gate-20261102T211409-jay-flowers].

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

#### Record and verify the filing

Treat filing as two actions: create or identify the tracker, then thread its number back into the change record while the filing is fresh [docs-gate-20261102T045331-jay-flowers]. The PR #918 precedent names both rules in proposal Impact, records both numbers through the bookkeeping task and notes.md, and cites both issues in PR prose while reserving Closes references for originating feature issues [documentation-gates-20261102T133013-jay-flowers]. When a CHANGELOG entry already cites a tracker pair, check the proposal's Documentation Impact for the same numbers; PR #883 cited #879 and unbound-force/website#348 only in the CHANGELOG, a LOW traceability gap to fix before merge or archive [documentation-gate-20261031T133106-jay-flowers].

Apply `--label docs` at current-repo filing and verify it alongside the issue's existence; unlabeled #728 and #916 had correct scope and recorded numbers but were invisible to the label-keyed duplicate check and docs triage [documentation-gate-20261014T220253-jay-flowers, documentation-gates-20261102T055930-jay-flowers]. An issue labeled only `documentation` has the same discoverability problem, as #834 demonstrated; apply both labels pending standardization, or add the missing `docs` label after filing [documentation-gate-20261026T105141-jay-flowers]. Use recorded numbers to verify known issues and keyword searches to find unknown ones, not label search alone [documentation-gate-20261014T220253-jay-flowers, documentation-gate-20261026T105141-jay-flowers].

A local Dispositions section is not a website tracker: “to be linked” can be honest at initial filing, but resolve the Website row to a verified issue or a reasoned not-applicable decision before council review rather than leaving the constitutional before-merge check unresolved [documentation-gates-20261102T023722-jay-flowers, documentation-gate-20261027T182839-jay-flowers]. Conversely, do not refile from a stale “no website tracking issue known” row: check the originating tasks first and update the body to link the existing tracker, as with #844 and website#337 [documentation-gate-20261101T225405-jay-flowers, issue-triage-20261101T225409-jay-flowers]. After a council fix loop, independently search the website repo across all states for the change name and user-facing keywords; the local #891 citation did not by itself establish a website filing [documentation-gate-20261031T221008-jay-flowers]. For triage, the remaining work on an already-fixed defect is a documentation enhancement, not a bug; expect the website companion in the change artifacts, but do not invalidate the local issue solely because its own body omits the link [documentation-gate-20261101T215711-jay-flowers].

#### Search first and verify scope

Search both targets for on-point coverage before filing; reuse an open tracker when its scope absorbs the actual delta, not merely because it names the same pages [documentation-gate-20261027T154819-jay-flowers, documentation-gate-20261027T001602-jay-flowers, documentation-gate-20261101T221943-jay-flowers]. The interactive clarify change read #739's scope table, found that it covered different workflow deltas, filed #840 and website#335, and named overlapping issues as consolidation points at landing rather than assuming absorption [documentation-gate-20261027T001602-jay-flowers]. Where reuse is appropriate, reference parent-owned dispositions and existing epic work, note any wording that predates the extended contract, and tie unresolved decisions to the sibling tracker rather than duplicating them [documentation-gate-20261101T233618-jay-flowers, documentation-gate-20261101T233623-jay-flowers].

When a feature branch stacks on an unmerged lower PR, each user-facing increment needs its own tracker or an explicit extension of an existing tracker's scope before merge [documentation-gate-20261106T201659-jay-flowers]. Compare the tracking issue's scope against the full branch-vs-base diff rather than relying on the PR or issue title [documentation-gate-20261106T201659-jay-flowers]. On unbound-force PR #959, the issue bodies for #970 and website #383 covered only PR 958's linguist/linter scope, not the stacked Determinist-persona increment [documentation-gate-20261106T201659-jay-flowers, documentation-gate-20261106T211227-jay-flowers].

Read the tracker comments with `gh issue view --comments` before concluding that coverage is missing; a comment on unbound-force/website#383 explicitly extended website coverage to PR 959's determinism scope [documentation-gate-20261106T211227-jay-flowers]. An explicit scope extension in a comment satisfies the tracking requirement; flag any stale title or body as a LOW advisory [documentation-gate-20261106T211227-jay-flowers].

Re-verify fold claims against live open website issues by searching for tool and parameter names, then reading each hit's scope [documentation-gate-20261026T105139-jay-flowers]. The #834 record partitioned parent and sibling scope and identified website#317 as its fold target, but review also found open, unlabeled website#329 from parallel work tracking the same spawn-tool contract and linked from neither #834 nor #317 [documentation-gate-20261101T233618-jay-flowers, documentation-gate-20261101T233623-jay-flowers, documentation-gate-20261026T105139-jay-flowers]. A child reviewer can verify and report that gap but cannot file or edit the issues [documentation-gate-20261026T105139-jay-flowers].

If website content is unavailable at filing, state the scope conditionally; at review, use Dewey's full-text website index to replace the hedge with named pages and feed those names back into the issue [documentation-gate-20261027T011439-jay-flowers]. The `/uf.unleash` review found a product-owner getting-started page, the unleash-in-practice blog post, and a demo deck; a positive hit makes scope concrete, but absence is not conclusive because the index can lag, so recheck at landing [documentation-gate-20261027T011439-jay-flowers].

#### Make the issue a usable scope record

Use the #808 pattern: put the originating change name in the title, list each observable delta separately, map each delta to a concrete per-file content checklist, and distinguish work already done from work still owed [documentation-gate-20261102T001553-jay-flowers]. For workflow-safety changes, spell out the guards, not just the filenames: #810 captured lease-only force pushes after rebase, abort-and-stop on conflicts, and warning-only degradation for base-state check failures [documentation-gate-20261102T001434-jay-flowers]. When an issue says dispositions were updated in the implementing PR, treat it as a verification record and check the actual changelog, documentation step counts, and website tracker rather than assuming the listed work is pending [documentation-gate-20261102T001434-jay-flowers].

Treat the standard disposition files as a starting point, not a fixed inventory: sweep docs/, README.md, and QUICKSTART.md for tool names, command names, and mechanics the change replaces, including in CLI, configuration, setup, and release documentation [documentation-gate-20261029T182746-jay-flowers]. Record the sweep result even when it supports a no-change disposition; the full assessment can also be captured in a follow-up issue comment [documentation-gate-20261029T182746-jay-flowers, documentation-gates-20261101T221945-jay-flowers].

When a tracker’s behavioral premise is superseded before the docs are written, name the old issue and explain the change in the replacement, then close the old tracker; #827 superseded #478 when full Speckit delegation was restored and the same pages needed different guidance [documentation-pipeline-20261101T233833-jay-flowers]. For governance sweeps, check the current artifact and its successor gate records rather than blindly executing a historical version inventory: #762 concerns DE-005/DE-006 at v1.1.0, while v1.4.0 also has DE-007 and DE-008, with #781 separately covering DE-007 [documentation-gate-20261102T013520-jay-flowers]. Either sweep against current rules or explicitly scope the resulting docs to the historical set where the acceptance criteria permit it; an unqualified rule inventory creates a future sync obligation [documentation-gate-20261102T013520-jay-flowers].

#### Reconcile claims against evidence, including outside the diff

Before PR submission, check each new retrospective learning against present-tense claims in the command, scaffold mirror, spec delta, design, CHANGELOG, and filed issue bodies; observed specifics outrank unverified design assumptions unless new evidence overturns them [documentation-gate-20261026T212606-jay-flowers]. PR #839 showed why presence is not accuracy: two whole-pipeline delegations timed out at question gates, with the parent having to relay, while the shipped prose and trackers claimed child prompts reached the operator directly [documentation-gate-20261026T212606-jay-flowers, documentation-gate-20261027T133940-jay-flowers].

Correct every in-repo claim and re-sync the mirror, then explicitly edit and verify both issue bodies out of band; issue edits do not appear in the fix commit [documentation-gate-20261026T212606-jay-flowers, documentation-gate-20261027T133940-jay-flowers]. In PR #839, commit 1c11f8b fixed the in-repo surfaces but left the disproved claim in #838 and website#332 [documentation-gate-20261027T133940-jay-flowers]. Whenever a fix changes the gate task’s issue-body enumeration or corrects a falsified claim, use `gh issue view <N> --repo <repo> --json body` to compare both bodies against the corrected record before approval, and use `gh issue edit <N> --body-file` for the repair [documentation-gate-20261027T133940-jay-flowers].

### Known open gaps

- uf.agent-brief.md still lists a stale "Website gate" in its 8-rule checklist; the main-repo
  label namespace is unstandardized; learnings do not propagate into new change authoring
  without an enforcing checklist (delegation-skill-enforcement regressed to a two-file
  assessment two days after the canonical shape was documented).

- The stale audit list creates false positives for the deliberately relocated Website gate and false negatives for Determinism gate and Commit scope; it also contradicts the command’s create-mode template, which emits no Website gate [documentation-gate-20261101T233334-jay-flowers, documentation-gate-20261101T233336-jay-flowers, documentation-gate-20261101T233340-jay-flowers]. Prefer referencing or deriving the expected rules from authoritative AGENTS.md and constitution sections; if a list must be restated, drift-test or sweep it on governance changes, update the live command and embedded scaffold together, and track follow-up for every other restatement a rename affects [documentation-gate-20261101T233334-jay-flowers, documentation-gate-20261101T233336-jay-flowers, documentation-gate-20261101T233340-jay-flowers].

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

## Open Conflicts

### Where the tracker pair must be cited

- One position requires both issue numbers in the CHANGELOG's `Docs:` trailer and the proposal's Documentation Impact, not merely in the issue tracker or PR body; the restorative-fix precedent also puts the pair alongside the `Fixes:` reference [docs-gate-20261102T045331-jay-flowers, documentation-gate-20261031T133106-jay-flowers, documentation-gate-20261102T211409-jay-flowers].
- The PR #918 review treats the CHANGELOG requirement in port-uf-rebase-pr as change-specific: ordinary CHANGELOG entries use the Spec path and Fixes references, while the proposal, bookkeeping task, notes.md, and PR together establish the documentation chain [documentation-gates-20261102T133013-jay-flowers].

### Website issue labels

- One observation describes website trackers such as #302 and #307 as conventionally unlabeled and says not to flag this as a missing-label finding [documentation-gate-20261014T220253-jay-flowers].
- The restorative-fix decision prescribes `docs` on both the local and website trackers, and the filing guidance recommends `docs` so label-keyed triage and the docs pipeline can discover the issues [documentation-gate-20261102T211409-jay-flowers, docs-gate-20261102T045331-jay-flowers].

### One tracking task or two

- One pattern calls for a single assessment task explicitly covering both repositories, including search-first consolidation and both issue numbers before completion [documentation-gate-20261027T154819-jay-flowers].
- Another calls for one task per gate, each recording its own issue number at filing, as in dispatch-finalize-determinism tasks 4.4/4.6 [documentation-gate-20261027T182839-jay-flowers].
