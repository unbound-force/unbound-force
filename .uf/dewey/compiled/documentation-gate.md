---
tier: draft
compiled_at: 2026-12-01T21:21:34Z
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
topic: documentation-gate
synthesis_model: gpt-6.2-sol
---

# Documentation Gate

## Current State (November 2026)

### Three requirements, two filing targets

User-facing changes have three independent documentation obligations. An inline docs update, a CHANGELOG entry, or satisfaction of one filing gate does not satisfy the other filing gate. [documentation-20261103T164613-jay-flowers, documentation-gate-20261103T191454-jay-flowers]

| Requirement | What must happen |
|---|---|
| **AGENTS.md Documentation gate (bullet 2)** | Before PR merge, file a `docs`-labeled tracking issue against the **current repo**. Internal refactoring, test-only changes, CI-only changes, and spec artifacts are exempt. [documentation-20261103T164613-jay-flowers] |
| **Org constitution Cross-Repo Documentation rule** | Before the implementing PR merges, have an on-point tracker in **`unbound-force/website`**. Test independently for changes to user-facing behavior, hero capabilities, CLI commands, or workflows. The constitution exempts only purely internal changes (refactoring, test-only, CI-only); it has no separate spec-artifact exemption. [documentation-gate-20261027T154823-jay-flowers, documentation-gate-20261029T172412-jay-flowers, documentation-gates-20261102T023722-jay-flowers] |
| **Change-entry assessment** | Before marking tasks complete, assess CHANGELOG.md, AGENTS.md, and README.md impact. Retrospective Dewey learnings (`.uf/dewey/learnings`, `.uf/dewey/compiled`) satisfy the assessment, not either filing requirement. [documentation-gate-20261103T191454-jay-flowers] |

The website rule is in the constitution’s Development Workflow section (v1.4.0, `.specify/memory/constitution.md:290-296`) and appeared in earlier AGENTS.md revisions (`specs/030-agents-md-guidance`). The current AGENTS.md wording, “against the current repo,” can sound exhaustive; Constitution Alignment sections that assess only numbered principles miss the workflow rule too.

### Classify the deployed surface, not the change’s label

- **Tools, outputs, and semantics count.** Any tool registered in a plugin’s `server()` is user-facing, even if only sibling tools consume it (#696, `fetch-pr-review-context`, HIGH, blocked APPROVE). Plugin output, TUI-visible behavior, result envelopes, and scaffold-mirrored assets count. Enumerate input contracts, output fields, configuration fields, instruction prose, and changed behavior or refusal semantics. In `derive-per-run-timeout` task 8.3, successive reviews found missing review-matrix configuration fields and missing `redispatch_failed_runs` semantics: cancelled runs became eligible for rerun and refusal behavior changed. An exemption can silently skip any surface the task omits. [documentation-gate-20261028T174457-jay-flowers]
- **Defect fixes count when behavior changes or is restored.** “Behavioral bugfix, no structural or usage change” addresses content impact, not filing applicability; a previously null output becoming populated is observable. `accept-variantless-parent-model` lived in plugin internals and their scaffold mirror, but `/uf.review-pr`, `/uf.review-council`, and `/uf.unleash` Step 6 now finalize instead of failing closed as INCONCLUSIVE for a variantless parent model. `fix-uf-finale-ci-poll-gh-schema` likewise needed both trackers even though it restored intended behavior. Updating command prose and CHANGELOG inline does not waive filing. [documentation-gate-20261101T215711-jay-flowers, documentation-gate-20261102T211409-jay-flowers, documentation-20261103T164613-jay-flowers]
- **Guidance and mirrors inherit the underlying change’s status.** Byte-identical mirrors of internal refactors are exempt; mirrors of user-visible changes deploy through `uf init`. Additions under `.opencode/skills/` and `.opencode/uf/packs/` change agent and review-council behavior repo-wide even if they do not propagate via `uf init`. Constitution amendments can affect the website constitution page and hero alignment. Convention-pack additions also count (`specs/030` data model: “New convention pack added”). Quick-tier routing does not exempt canonical pack rules, scaffold behavior, or plugin tool envelopes. `quick/sibling-evidence-agent-guidance` updated AGENTS.md but initially lacked an Unreleased entry and a website tracker; the notable-change entry format is `- <change-name>: <summary>`, with applicable references. [documentation-gate-20261030T212218-jay-flowers]
- **Use the change’s own visibility signals.** A CHANGELOG `Added` entry is evidence that the project considers the change user-facing. “File one if the docs gate requires it” is not a decision at review time: require a tracker reference or a reasoned exemption, such as a report-format-only change with no stale docs. A website exemption based only on unchanged command behavior is incomplete if the same spec calls scaffold-distributed tools user-facing capability. Address each constitutional trigger and keyword-search the website’s open issues before deciding; review of `extend-fetch-pr-review-context` found on-point website#342 and #310 that the exemption had not addressed. [documentation-gate-20261103T191456-jay-flowers, documentation-gate-20261029T172412-jay-flowers]

### Plan and record the decision

1. **Name both targets at spec review.** Require an explicit file-or-reference action for the current repo and `unbound-force/website`, or a recorded exemption for the target that does not apply. For proposals claiming user-facing behavior or scaffold propagation, grep `tasks.md` and `proposal.md` for `unbound-force/website`. No hit means the website half is unscheduled; it does not prove no one filed it. Search `gh issue list --repo unbound-force/website --state all --search "<command-or-feature keyword>"` to check for an external filing. `update-run-pipeline-plan` task 3.3 repeated the omission four days after the pattern was documented, and `replicator-version-floor` task 3.2 looked complete because it correctly cited AGENTS.md. Treat the unscheduled website half without an exemption as MEDIUM at spec review. [documentation-gate-20261026T153159-jay-flowers, documentation-gate-20261027T154819-jay-flowers, documentation-gate-20261027T154823-jay-flowers]
2. **Make exemptions auditable.** Blanket behavior-neutral instruction-prose exemptions, granted Oct 17 for command rewrites with preserved contracts, were replaced Oct 17–22 by an exempt-or-file decision: name the exempting rule, explain why no user-facing surface is affected, record the decision in the PR description, and still ship the applicable change-entry artifacts (e.g., a CHANGELOG entry and AGENTS.md convention sentence). `ts-plugin-coverage-gate` task 3.3 is the CI-only example. For the website target, record a separate rationale; `seam-verification` used an internal-only determination where users interact through the host CLI. Compare any exemption to the change’s own behavior-delta statements. A later filing can outlive an earlier exemption, as #789 did. [documentation-gate-20261027T154819-jay-flowers, documentation-gate-20261029T172412-jay-flowers]
3. **Treat filing as two steps: obtain the tracker, then record its number.** Record both numbers at filing time in the gate task or designated bookkeeping record. Update the proposal’s Impact/Docs section and cite both in the PR body; where `notes.md` is used, map each number to its rule there. Keep `Closes` refs for the originating feature issues, not the docs trackers. If a CHANGELOG `Docs:` trailer is required or used, thread the same pair into it (`Docs: #NNN, unbound-force/website#NNN`), alongside `Fixes: #N` where applicable. Late filing is when these references most often get lost: PR #883 cited #879 and website#348 in CHANGELOG but neither in proposal Impact, a LOW traceability finding. PR #918 provides a four-artifact example (proposal, task, notes, PR body) for #916 and website#369. See **Open Conflicts** for whether the CHANGELOG trailer is universally required. [docs-gate-20261102T045331-jay-flowers, documentation-gate-20261031T133106-jay-flowers, documentation-gate-20261102T211409-jay-flowers, documentation-gates-20261102T133013-jay-flowers, documentation-20261103T164613-jay-flowers]
4. **Verify the artifacts, not the checkbox.** Use `gh issue view <N> --repo <repo> --json number,title,state,labels,url` to confirm each tracker by number. “Documentation-issue decision” is not the artifact (determinism pack DE-008): a checked task with no numbers and no exemption rationale is HIGH even if the change-entry assessment is complete. Examples include `unleash-pipeline-hardening` 7.3, `delegation-skill-enforcement` 5.3, and `spec-review-per-finding-gate` 3.3, including the checked “file the issue” variant. A fix loop can repeat the error by filing only the local issue: `quick/accept-variantless-parent-model` cited #891 while an all-state website search found no counterpart. PR #744 (#740 + website#310) and `preflight-project-checks` (#926 + website#373) show the paired pattern. [documentation-gate-20261031T221008-jay-flowers, documentation-gate-20261103T191454-jay-flowers]

A website line may say “to be linked” when the local tracker is first created. Resolve it to an issue number or a reasoned not-applicable decision before council review, and verify the website tracker exists before merge where required. A Dispositions heading does not count as evidence by itself. Conversely, a stale body is not proof of a missing filing: #844 still said “no website tracking issue known” after `replicator-version-floor` task 3.2 recorded website#337. Check the originating task, verify the number live, and update the body rather than re-filing. A local tracker is not invalid merely because its body omits a companion that is cited in the change record. [documentation-gates-20261102T023722-jay-flowers, documentation-gate-20261027T182839-jay-flowers, documentation-gate-20261101T225405-jay-flowers, issue-triage-20261101T225409-jay-flowers, documentation-gate-20261101T215711-jay-flowers]

## Search first, then file or consolidate

- **Search every target.** Search both the familiar current repo and the website repo; authors have checked the unfamiliar website target while missing local predecessors #728/#710/#706. Task 8.2 names website#234/#262/#300/#302/#307 for mechanical verification. The Curator’s canonical duplicate pass is `gh issue list --label docs --state open`, but it is not a coverage test. Follow it with keywords for the change, command, tool, and distinctive contract terms. Use an all-state website search when checking a claimed missing counterpart. Dispatched reviewers cannot create issues; findings should give the parent the complete `gh issue create` command, and the parent performs filings or edits. [documentation-gate-20261014T220253-jay-flowers, documentation-gate-20261026T105139-jay-flowers, documentation-gate-20261031T221008-jay-flowers]
- **Apply and verify `docs` on current-repo filings.** Include `--label docs` at creation, or repair with `gh issue edit <N> --repo unbound-force/unbound-force --add-label docs`. The Curator and docs pipeline depend on that label. Main-repo `docs` and `documentation` coexist; applying both is the interim practice where appropriate pending #825, not a reason to omit `docs`. #728 and #916 were unlabeled, and #834 carried only `documentation`; each could be verified directly while missing from the `docs` query. #791/#781/#778 have carried both labels. Earlier label-filter failures also included #736, #720, #762, #781, and #810, plus unlabeled #789, website#303, and website#320. Never infer nonexistence from a label query; see **Open Conflicts** for website labeling. [docs-gate-20261102T045331-jay-flowers, documentation-gate-20261014T220253-jay-flowers, documentation-gate-20261026T105141-jay-flowers, documentation-gates-20261102T055930-jay-flowers]
- **Consolidate by behavior delta, not page overlap.** Read each candidate’s live body and scope table. If an on-point open tracker already covers the contract, link it, add the new delta or a forward-accuracy note, and identify which dispositions the parent owns and which open decisions must resolve together. Verify the actual body edit, not “may absorb” in the task record. The #743 item 3 fix was a scope-table edit on #739; a missing row is LOW, a missing issue HIGH. `unleash-interactive-clarify` task 6.2 found that #739 covered deterministic-tool migration, artifact-first resume, and the unleash-summary artifact, not the clarify ask gate, despite touching the same usage and architecture sections. It filed #840 and website#335, cross-linked siblings, and named the landing-time consolidation point. [documentation-gate-20261027T001602-jay-flowers, documentation-gate-20261101T233618-jay-flowers, documentation-gate-20261101T233623-jay-flowers]
- **Recheck a fold at review time.** #834 is a useful example of partitioned scope: it checked #791/#742/#830 and website#317, referred to parent-owned dispositions rather than duplicating them, and noted that #317’s Guard-check wording predated spawn-tool parameter parity. Task 4.2 and the design context corroborated the recorded plan and resolved #787 as the parent change. But PR #837’s live review found same-day, unlabeled website#329 from the parallel replicator#143 workflow, covering the same `forge_spawn_subtask` parameters (`task_classification`, `skill`, `skill_absent_reason`) and failure codes, unlinked from #317 and the change record. A well-formed record proves what was planned, not what the live tracker set contains. Compare live scopes before accepting a fold; then link or reconcile the coverage actually in use. [documentation-gate-20261101T233618-jay-flowers, documentation-gate-20261101T233623-jay-flowers, documentation-gate-20261026T105139-jay-flowers]
- **Supersede obsolete work explicitly.** #478 described the constitution-only `.specify/` outcome of the `uf init` sentinel bug. After `fix-init-speckit-sentinel` restored full Speckit delegation, #827 named the changed premise and superseded #478, which was closed. If the pages are the same but the behavior to document has changed, state why and close the obsolete tracker rather than leaving both open. [documentation-pipeline-20261101T233833-jay-flowers]

## Make the tracker a documentation map

Use the #808 shape: put the originating change name in the title; bullet each user-facing delta separately; map each delta to a concrete per-file edit or a reasoned no-op; and distinguish completed work from remaining work. Record searched siblings, reused coverage, residual decisions, and the website resolution. For workflow-safety changes, spell out safeguards and degraded behavior, not just file names. #810 captured `/uf.finale`’s lease-only post-rebase push (never `--force`), conflict abort-and-stop, and warning-only base-state check failures, and mapped these to CHANGELOG, usage, architecture, reasoned AGENTS.md/README.md no-ops, and website#320. If dispositions say “updated in the implementing PR,” verify the changelog, text, step counts, and tracker against repository state; the issue may be a verification record rather than a work order. If a defect is already fixed and the remaining work is documentation, categorize the tracker as an enhancement, not a bug. [documentation-gate-20261102T001553-jay-flowers, documentation-gate-20261102T001434-jay-flowers, documentation-gate-20261101T215711-jay-flowers]

The task 8.2 exemplar, executed by `seam-verification` 4.4, called for per-file dispositions for `docs/usage.md`, `docs/architecture.md`, `docs/heroes.md`, AGENTS.md, and README.md, even where no change was needed; duplicate checks on both targets; both numbers; and filing-time blog/tutorial reassessment with dated maintainer decisions. Treat that list as a starting point, not a ceiling. Sweep `docs/`, README.md, and QUICKSTART.md, including `cli-reference.md`, `configuration.md`, `fullsend-setup.md`, and `RELEASE_PROCESS.md`. Search for tool and command names, replaced mechanics such as `gh pr checks` and `gh run view`, and conceptual phrasing, not only exact old labels (`docs/heroes.md:117` survived an exact-label grep). Include teaching surfaces in command and skill files, even if the issue did not name them. Record the sweep and any zero-match result so that no-change dispositions are auditable. The #810 Dispositions section is a blast-radius manifest verifiable with one issue view. [documentation-gate-20261029T182746-jay-flowers, documentation-gate-20261102T001434-jay-flowers]

When filing from the meta-repo without website content access, a conditional scope can be honest. Close the uncertainty at review: Dewey full-text search turned a hypothetical `/uf.unleash` scope into named targets in the product-owner getting-started docs, the Unleash in Practice blog post, and a demo deck. Feed confirmed page names back into the tracker. A hit is useful evidence; an absent hit does not prove no coverage because disk-website indexes can lag. Recheck at landing. [documentation-gate-20261027T011439-jay-flowers]

### Decide blog and tutorial coverage separately

Gate applicability is about user-facing behavior or capability, not whether the change merits a new post or tutorial. Evaluate blog and tutorial thresholds separately and record the reasons in the Dispositions section or a follow-up comment. Consider new agents, CLI commands or subcommands, architectural migrations, hero capabilities, and new user workflows. `extend-fetch-pr-review-context` (#861, docs #873) shipped tools via the scaffold without changing the command workflow: it needed the local tracker, declined blog/tutorial, and reused on-point website#342/#310. `fix-review-dispatch-recovery` filed website#313 when no tracker fit. [documentation-gate-20261101T221943-jay-flowers, documentation-gates-20261101T221945-jay-flowers]

An inline step and plugin tool in an existing workflow are not necessarily a new workflow: #810 recorded “blog: no / tutorial: no” for `/uf.finale`’s new sync-with-base step, `uf_finale_base_state`, and eight-to-nine-step renumbering. A restorative fix is likewise measured against the intended pre-break behavior: document the restoration but do not treat it as a new capability. For `fix-uf-finale-ci-poll-gh-schema`, the full pattern was both pre-merge filings, both references alongside `Fixes:`, proposal Impact dispositions, and explicit “no blog post or tutorial is requested” wording in the tracker bodies. [documentation-gate-20261102T001438-jay-flowers, documentation-gate-20261102T211409-jay-flowers, documentation-pipeline-20261101T233833-jay-flowers]

## Reconcile evidence and review fixes before approval

A gate can prove documentation exists without proving it is accurate. On PR #839, `uf-workflow-20261026T182050` recorded that two whole-pipeline `/uf.unleash` delegations hit the 30-minute cap; the first hung at the spec-review per-finding question gate and the parent had to relay. The command, scaffold mirror, spec’s Direct Human Gate Surfacing requirement, design D3, CHANGELOG, and both issue bodies had claimed direct surfacing. Before submission, compare every retrospective learning from the change against present-tense claims in all shipped artifacts, including proposal and tasks. Concrete observations outrank unverified design assumptions unless newer evidence disproves them. Correct or narrow each claim and re-sync the mirror. [documentation-gate-20261026T212606-jay-flowers, documentation-gate-20261027T133940-jay-flowers]

**Issue bodies are outside the git diff.** PR #839 fix commit `1c11f8b` reconciled the in-repo artifacts, but #838 and website#332 still asserted direct surfacing despite amended task 3.3 requiring both to state that question-tool prompts in parented children do not surface. Whenever a fix changes the gate task’s body requirements or corrects a falsified behavior claim, read **both** bodies with `gh issue view <N> --repo <repo> --json body`, compare them to the corrected claims, and explicitly arrange any `gh issue edit <N> --body-file <file>` and subsequent verification. Do this in the same review-fix round; the issue edits cannot ride in the commit. The same feedback rule applies to PR #812 commit `8359baa` and its retryable `BASE_SYNC_COUNT` envelope: recheck CHANGELOG, usage, #810, and website#320. Feed design corrections back into `design.md` too, as with D8’s false “no external references” claim. [documentation-gate-20261027T133940-jay-flowers]

## Governance drift and open gaps

- **Derive rule lists or test for drift.** `uf.agent-brief.md`’s hardcoded eight-rule audit checklist (line 386, #825) still demanded the old “Website gate” months after the Jun 5 rename. It flags a freshly generated AGENTS.md even though its own create template omits that rule, and misses the Determinism gate and Commit scope in the current ten-rule list. Byte-parity tests protect the live command against its scaffold twin, not either copy against the authority. Prefer referencing or deriving rules from AGENTS.md and the constitution, or drift-test the enumeration. On renames, sweep restatements, update `.opencode/commands/` and `internal/scaffold/assets/` together, and file follow-up for every instruction file that still restates the list. [documentation-gate-20261101T233334-jay-flowers, documentation-gate-20261101T233336-jay-flowers, documentation-gate-20261101T233340-jay-flowers]
- **Sweep against current governance, not a tracker’s historical version.** #762 was scoped to DE-005/DE-006 in `determinism.md` v1.1.0 (`router-pattern-codification`, PR #768); by v1.4.0, DE-007 (Seam Verification) and DE-008 (Delegation Skill Enforcement) had been added. Verify the current artifact and successor records (#781 covers DE-007 at v1.2.0). Either describe the current inventory or explicitly limit the historical scope where acceptance criteria allow it; #762 permits a pre-v1.1.0 scope. Mirroring a live inventory creates a recurring sync obligation. For countable sets such as principles and packs, grep repo-wide for ordinal/count language, exclude point-in-time records, and include live/scaffold twins in the same change and docs issue (`constitution-check.md`’s stale “four org principles,” handled through chore-branch delivery). [documentation-gate-20261102T013520-jay-flowers]
- **Enforce at authoring or spec review.** Stored learnings alone did not stop `update-run-pipeline-plan` from omitting the website target, and `delegation-skill-enforcement` regressed to a two-file assessment two days after the canonical task shape was documented. The main-repo label namespace also remains unstandardized. [documentation-gate-20261026T153159-jay-flowers, documentation-gate-20261026T105141-jay-flowers]

## Open Conflicts

- **Is a CHANGELOG `Docs:` trailer required on every gated change?** One position requires both numbers in the CHANGELOG trailer **and** proposal Impact, treating a filing without that write-back as incomplete; the restorative-fix example follows it. [docs-gate-20261102T045331-jay-flowers, documentation-gate-20261031T133106-jay-flowers, documentation-gate-20261102T211409-jay-flowers] The other says normal CHANGELOG convention is `Spec` and `Fixes` only, with docs numbers in the task, notes, and PR body and both gates named in proposal Impact. It treats the `port-uf-rebase-pr` requirement as change-specific and cites `model-matrix-scaffold-deployment` and `init-override-stubs-gitignore-sync` as examples without trailers. [documentation-gates-20261102T133013-jay-flowers]
- **Are website trackers expected to carry `docs`?** The Oct 14 account says website issues such as #302/#307 are conventionally unlabeled and not to flag that. [documentation-gate-20261014T220253-jay-flowers] The Oct 25 live audit records website `docs` use; the restorative-fix pattern explicitly calls for a website `docs` issue, and filing guidance calls for `docs` for label-based discovery. [documentation-gate-20261102T211409-jay-flowers, docs-gate-20261102T045331-jay-flowers] Unlabeled website filings still occur (#329), so label-only verification is insufficient under either position. [documentation-gate-20261026T105139-jay-flowers]
- **One bookkeeping task or one per filing gate?** One convention calls for a single assessment task naming both targets and tracking them to completion. [documentation-gate-20261027T154819-jay-flowers] The other calls for one task per gate and points to `dispatch-finalize-determinism` 4.4/4.6. [documentation-gate-20261027T182839-jay-flowers] Both require an explicit resolution for each target and recording the number at filing time. [documentation-gate-20261027T154819-jay-flowers, documentation-gate-20261027T182839-jay-flowers]

## History

- **Jun 5, 2026 (cfd5b68):** AGENTS.md’s “Website gate” became the current-repo Documentation gate and the cross-repo requirement moved to the constitution, setting up the recurring single-gate reading. [documentation-gate-20261101T233334-jay-flowers, documentation-gate-20261101T233336-jay-flowers, documentation-gate-20261101T233340-jay-flowers]
- **Sep 29 (e2edd46):** Added the note that retrospective Dewey learnings satisfy the CHANGELOG/AGENTS/README assessment.
- **Oct 9–12:** Proposals named docs deliverables that were deferred past implementation; tasks.md omitted gate tasks. #696 established plugin tools as user-facing.
- **Oct 14:** The two filing gates were first articulated together. `fix-tui-git-output-leak` task 3.4 was checked although website#305 predated the change, no new website issue was filed, and #710 was not updated. This established record-the-number discipline and the PR #718/#717/website#303 label-gap case. The Oct 14 #728 filing also demonstrated why a number recorded in tasks.md beats a label lookup. [documentation-gate-20261014T220253-jay-flowers]
- **Oct 15–16:** Dual-filing precedents included `unleash-direct-review-dispatch` 6.2/6.3, `dispatch-finalize-determinism` 4.4/4.6, #728+website#307, #739+website#309, and PR #744’s #740+website#310. Task 8.2 codified the exemplar. Filing and duplicate-check labels diverged in both directions; the main repo had 12 open `docs` versus 8 `documentation`.
- **Oct 17–22:** Blanket instruction-prose exemptions gave way to auditable decisions; scaffold-mirror inheritance was stated; “decision noun is not the artifact” was classified HIGH on Oct 22; `ts-plugin-coverage-gate` 3.3 demonstrated an auditable exemption.
- **Oct 20–24:** `--label docs` returned 16 results and missed #720/#762/#781. PR #783’s #778 showed dual-labeling; keyword search surfaced unlabeled #789; #810 and website#320 were filed with empty label sets. Review-fix feedback and the #810 Dispositions manifest became part of the practice.
- **Oct 25 audit:** Live verification confirmed the stack, website `docs` use, 20 `docs` / 13 `documentation` in the main repo, and the stale `uf.agent-brief.md` Website-gate entry.
- **Oct 26–Nov 3:** Spec and code reviews exposed unscheduled website work, stale fold claims, inaccurate out-of-diff issue bodies, and late-filing citation gaps. Triage verified once-missing companions by number rather than re-filing, and restorative-fix examples separated tracking requirements from announcement thresholds. [documentation-gate-20261026T153159-jay-flowers, documentation-gate-20261026T105139-jay-flowers, documentation-gate-20261027T133940-jay-flowers, documentation-gate-20261031T133106-jay-flowers, documentation-gate-20261101T225405-jay-flowers, documentation-gate-20261102T211409-jay-flowers]
