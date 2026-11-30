---
tier: draft
compiled_at: 2026-10-25T16:39:19Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - content-pipeline-20261017T232053-jay-flowers
  - content-pipeline-20261020T125031-jay-flowers
  - content-pipeline-20261022T192850-jay-flowers
  - content-pipeline-20261022T205117-jay-flowers
  - content-pipeline-20261023T114010-jay-flowers
  - content-pipeline-20261023T120154-jay-flowers
  - content-pipeline-20261023T133532-jay-flowers
  - content-pipeline-20261023T145632-jay-flowers
  - content-pipeline-20261023T171914-jay-flowers
  - content-pipeline-20261023T202101-jay-flowers
  - content-pipeline-20261024T150101-jay-flowers
  - content-pipeline-20261016T172845-jay-flowers
  - content-pipeline-20261026T172308-jay-flowers
  - content-pipeline-20261027T011428-jay-flowers
  - content-pipeline-20261029T011832-jay-flowers
  - content-pipeline-20261029T115034-jay-flowers
  - content-pipeline-20261029T154738-jay-flowers
  - content-pipeline-20261029T182743-jay-flowers
  - content-pipeline-20261030T211017-jay-flowers
  - content-pipeline-20261030T212228-jay-flowers
  - content-pipeline-20261030T212230-jay-flowers
  - content-pipeline-20261031T231016-jay-flowers
  - content-pipeline-20261101T134632-jay-flowers
  - content-pipeline-20261101T220855-jay-flowers
  - content-pipeline-20261102T014421-jay-flowers
  - content-pipeline-20261102T170225-jay-flowers
  - content-pipeline-20261102T194535-jay-flowers
  - content-pipeline-20261102T194537-jay-flowers
  - content-pipeline-20261102T200846-jay-flowers
  - issue-triage-20261101T221536-jay-flowers
  - issue-triage-20261102T014419-jay-flowers
topic: content-pipeline
---

# Content Pipeline

## Current State (October 2026)

### Verifiable dispositions

- Content coverage must be an explicit, verifiable disposition: cite the
  coverage vehicle by issue number, delegate filing to a committed task
  that re-runs duplicate checks in the source repo and
  unbound-force/website at filing time, and record repo-qualified issue
  numbers in the change record. Bare yes/no assessments do not close
  triage. Exemplar: delegation-skill-enforcement tasks 5.4/5.5 (#791,
  website#317, replicator#143, tracker #742). Not yet codified in
  templates/commands — the de facto standard, still advisory.
- The documentation gate has two issue halves that tasks.md planning
  collapses: the in-repo docs issue (label docs) and the unbound-force/
  website issue (org constitution Cross-Repo Documentation rule), both
  filed before the implementing PR merges. OpenSpec tasks for user-visible
  changes model the full set — CHANGELOG entry, in-repo docs issue,
  website issue, tutorial issue only for a new multi-step workflow
  (canonical: #751 tasks 8.4-8.7); scaffolded-surface changes get their
  doc tasks diffed against it — partial enumeration narrows the gate.

### Significance thresholds

- Thresholds decide the blog moment: a new agent, command, executed
  migration, or hero capability crosses them. Pilots with deferred
  promotion phases sit below every threshold; their before/after deltas
  and comprehension A/B become evidence material for the promotion
  change. Promotion changes (skill or convention-pack additions) cross
  every threshold at once — a convention-pack addition requires a website
  documentation issue, not exempt. Record a disposition in the pilot's
  follow-ons (deferred items or a dated maintainer exemption); an
  unrecorded disposition reads as "not considered."
- Announcing an unpromoted standard is premature when validation evidence
  is directional (small-sample A/B with methodology deviation); the old
  FA-006 citation was phantom — the pack holds only FA-001..FA-004.
- Quality-gate/CI-only changes are exempt from the documentation issue
  but must show four-artifact provenance: gate-config provenance comment,
  CHANGELOG entry, AGENTS.md convention bullet, explicit exemption claim
  in proposal/tasks. Exemplar: ts-plugin-coverage-gate #780 (statements
  floor 90→94). Repair changes compare significance against the pre-break
  baseline and may still need issues when user-visible behavior changes.

### Reviewer verification discipline

- Reviewers verify recorded numbers, never re-derive them: per-repo
  keyword/label search is blind to cross-repo filings (false-positive
  HIGHs); one read-only `gh issue view <N> --repo <owner>/<repo>` per
  recorded number confirms existence, open state, and title. The gate
  binds before PR merge, not spec review; filing defers to PR time.
- Learnings' tracker snapshots are historical testimony of learning-
  creation time; re-verify live state and cite the verification command's
  output — not the learning — as finding evidence (#810 and website#320
  gained the docs label after their learning was written).
- Step-renumbering changes have repo-wide blast radius: grep the command
  name everywhere; classify hits outside the command file and its scaffold
  mirror as step-number, step-sequence, or line-anchor references;
  disposition each historical vs live (all tasks.md checkboxes [x] plus
  both review-passed markers = implemented-but-unarchived under D9
  spec-immutability, leave stale; otherwise live); update the command's
  own description fields in the same commit — number-scoped audits never
  touch numberless prose — rewrapping within the existing line budget so
  golden line anchors do not shift; sync the scaffold mirror
  byte-identically.

### Persona routing

- Personas envoy/herald/scribe: discovered but not dispatched for review;
  skip the full council for validated content types after 3+ reviews.

## History

- 2026-10-17 — pilot-below-threshold rule: blog/tutorial obligations
  attach to the promotion change, not the pilot; cited "rule FA-006."
- 2026-10-20 — always-assess supersedes pilot-only reasoning:
  unleash-tier-routing shipped a significant capability with every docs
  gate satisfied but no blog/tutorial evaluation anywhere.
- 2026-10-22 — bare yes/no superseded by verifiable dispositions
  (delegation-skill-enforcement shape); four-artifact provenance for
  exempt quality-gate changes (#780).
- 2026-10-23 — reviewer discipline consolidates: cross-repo keyword
  blindness, verify-recorded-numbers recipe, #751 four-task template,
  two issue halves (website#319), snapshots, step-renumbering (PR 812).
- 2026-10-24 — command self-description gap: frontmatter/Description
  enumerations escaped three number-scoped audits; same-commit rule.
- 2026-10-25 audit — FA-006 confirmed phantom (pack holds only
  FA-001..FA-004); premature-announcement stands on directional evidence
  alone; dispositions remain advisory; personas undispatched.

## content-pipeline-20261016T172845-jay-flowers

When triaging blog/tutorial opportunities for a repair change that restores previously-intended behavior (e.g., fix-tool-args-schema-mismatch converting parameters: plain objects to zod args: shapes, restoring model-invokable uf-workflow/uf-finale tools), content-pipeline significance thresholds compare against the intended pre-break baseline, not the broken interim state: restored capability is not new capability. No blog issue is required (no new agent, CLI command, architectural migration, or hero capability) and no tutorial issue is required (no new command workflow, tool integration, or workflow pattern). The documentation gate still applies because user-visible workflow behavior changes relative to the broken state — requiring the CHANGELOG entry plus both documentation issues (in-repo and unbound-force/website per the org constitution's Cross-Repo Documentation rule). Verified in the PR #744 review: gates satisfied via #740 + website#310, and both content-pipeline checks correctly skipped.

## content-pipeline-20261026T172308-jay-flowers

When a tasks.md doc-gate task schedules `gh issue create`, the filing procedure must be inlined, not left to implementer discretion. Verified on update-run-pipeline-plan task 3.3 (2026-10-26, spec review iteration 2): the task named both required issues (in-repo + website) but omitted the duplicate search, `--label "docs"`, the in-repo issue title, and body content. The live duplicate check surfaced open unlabeled issue #747 ("Docs gate: command-prose-pilot rewrite of /uf.run-pipeline-plan") — the prior change's docs-gate issue for the same command file, whose recorded assessment ("behavioral contract preserved; website exempt") the new change overturns, and whose comment tracks pending AGENTS.md follow-up work. Two compounding traps: (1) label-filtered duplicate searches miss unlabeled docs issues — #747 appears only in the unfiltered keyword search while `--label docs` returns only #728 — so the scheduled search must run unfiltered by keyword; (2) each change filing its own docs issue for the same file accumulates open issues carrying stale, contradictory assessments unless the new issue explicitly references and supersedes (or closes with rationale) the prior one. Recipe for tasks that schedule issue filings: inline (a) the unfiltered open-issue keyword search command, (b) a disposition clause for any related open issue, (c) the full gh command including --label and --title, and (d) the body content enumerating user-visible changes; the prior change's docs-gate issue body is the structural template.

## content-pipeline-20261027T011428-jay-flowers

When a spec's documentation task (tasks.md §6 / proposal Impact→Docs) records gate exemptions for a user-facing workflow change, verify it covers the full AGENTS.md documentation-gate file set (CHANGELOG.md, AGENTS.md, README.md) rather than only the files with obvious impact. In unbound-force/unbound-force, README.md documents /uf.unleash only at the tier-routing level (Specification Framework table), so pipeline-step interaction changes (e.g., the unleash-interactive-clarify ask gate) are README-exempt — but the exemption should be recorded in the task, matching the #739 gate-assessment-table pattern (per-page assessment rows including explicit "No change" entries). Verified during the unleash-interactive-clarify spec review (2026-10-26): in-repo docs target #739 and website counterparts #309/#310 all exist, are open, and are the correct search-first references; blog/tutorial thresholds are correctly not triggered (no new agent, CLI command, architectural migration, or hero capability — the ask gate modifies an existing command step's interaction).

## content-pipeline-20261029T011832-jay-flowers

OpenSpec proposals that acknowledge blog/tutorial content opportunities in the Impact section but defer filing with permissive "may fold these in" language leave those follow-ups without a task-level carrier. Observed in openspec/changes/uf-fix-ci (proposal.md Impact "Content pipeline" bullet): the named carrier task (3.4, file both stacked documentation-gate issues) enumerates only the repo-local docs issue and the unbound-force/website tracking issue, not the acknowledged blog/tutorial items — so spec-time acknowledgment has no implementation-time verifiable deliverable. Pattern: when a proposal acknowledges content opportunities it does not file, anchor them to a concrete deliverable in the filing task — e.g., a labeled line-item list (blog:, tutorial:) specified as required content of the website tracking-issue body, or a dedicated sub-task — so "acknowledged" converts to checkable work instead of silently dropping.

## content-pipeline-20261029T115034-jay-flowers

Content-pipeline dispositions (blog/tutorial filed vs. declined) for a new command should be cross-checked against the dispositions recorded for sibling commands in the same family during the same window. Observed on opsx/uf-fix-ci (unbound-force repo, October 2026): the change declined the tutorial opportunity with recorded rationale anchored in docs issue #862 ("bounded single-command repair workflow; gates documented in command reference and docs/usage.md"), while the sibling post-PR command /uf.rebase-pr — same command family, disposition recorded one day earlier — carries an open tutorial issue (#855, "recovering a conflicted PR with /uf.rebase-pr"). Per-command assessment in isolation produces family-level asymmetries that read as inconsistency to documentation consumers scanning the post-PR command set. When a decline's rationale would apply equally to a sibling whose opportunity was filed (or vice versa), the disposition should either distinguish the sibling explicitly (e.g., the rebase-pr tutorial covers the git-recovery workflow both commands share, so a fix-ci tutorial would be redundant) or align with it by filing the tracking issue.

## content-pipeline-20261029T154738-jay-flowers

Content-pipeline dispositions with family-relative rationale (e.g., "complements the existing command set, below the blog significance threshold") expire silently when the referenced family completes: the disposition carriers (docs-sync tracking issues) close on sync completion and carry no content follow-up, so nothing re-surfaces the assessment when its premise changes. When recording a decline whose rationale depends on an incomplete family, anchor a revisit trigger at disposition time — a note on the family-completion issue or on the live docs tracker before it closes — so the significance assessment is re-run at the premise-changing event. Observed on opsx/uf-fix-ci (PR #868): the blog decline's premise (/uf.rebase-pr #851 unimplemented) had no revisit trigger, while the tutorial disposition was correctly re-anchored to a live issue (#870) after round-1 review; complements content-pipeline-20261029T115034 (sibling disposition cross-check) by adding the temporal dimension.

## content-pipeline-20261029T182743-jay-flowers

Content-pipeline dispositions (blog/tutorial declined) must be worded against the threshold being applied and must not contradict the same proposal's documentation-gate framing. In the extend-fetch-pr-review-context spec review (2026-10-29, iteration 2), the blog-decline rationale "no new user-facing capability debuts" sat in the same Impact section as the documentation-gate bullet "user-facing capability surface changes (new plugin tools shipped to every uf-init consumer via the scaffold mirror)". Both dispositions were individually correct — the documentation gate triggers on any capability-surface change while the blog significance threshold requires a new user-observable capability — but the undifferentiated wording reads as a contradiction, and the filing task copies the disposition verbatim into the docs-issue body, propagating it into the tracked record. Pattern: word declines as "below the blog/tutorial significance threshold because [threshold signal absent]" while separately acknowledging "the capability surface expands (documentation-gate bar) without new user-observable behavior".

## content-pipeline-20261030T211017-jay-flowers

When a spec change declares MODIFIED requirements for a capability, the documentation-impact verification for dependent command prose MUST grep for assertions of each modified behavior, not just the most prominent one — otherwise the work gets misclassified as purely additive and affected files drop out of scope. Verified on review-dispatch-diff-manifest spec review iteration 2 (2026-10-30): the change modifies both FR-004 (diff section becomes delivery-mode-dependent) and FR-013 (2 MiB oversized-diff rejection becomes delivery-mode-dependent) in the build-review-prompts capability. Task 7.1's verification predicate checked only inlining assertions ("no current command prose asserts the complete diff is inlined in every prompt" — true), concluded "additive documentation, not realignment" (false), and omitted uf.address-feedback.md from its expected-targets list — yet uf.address-feedback.md §1.4 lines 191-193 assert the FR-013 behavior verbatim ("the dispatch path enforces its read-time size limit and surfaces oversized diffs as the structured `prompt_size_exceeded` error"), which the change falsifies for over-threshold diffs. Recipe: (a) enumerate every MODIFIED/ADDED requirement behavior declared in the change's delta specs; (b) for each behavior, grep the command/consumer surface for its vocabulary — error codes, warning substrings, limit names, tool names; (c) only then classify the documentation work as additive vs realignment and enumerate expected targets from the grep results, applying the task's own inclusion criterion consistently (commands that drive the dispatch, not just commands the author recalls). A criterion-based mechanical search beats recall for scoping documentation targets, and the criterion must match the grep actually run.

## content-pipeline-20261030T212228-jay-flowers

CHANGELOG numerical claims go stale when review-iteration advisory fixes add artifacts after the entry is written. Verified on sibling-evidence-agent-guidance (quick tier, review iteration 2, 2026-10-30): the entry said "with six new scaffold tests" while the final diff added nine TestEnsureAGENTSmdSiblingSection_* functions — iteration 2 appended ReadFailure, WriteFailure, and NoTrailingNewline without refreshing the count, and the pre-flight record ("all 9 ... 6 original + 3 new") contradicted the shipped entry. Recipe: when any post-entry iteration adds or removes tests, files, or commands, re-verify every count in the CHANGELOG entry against the final diff before submission (FA-002 numerical consistency); the pre-flight summary's counts are the cross-check source.

## content-pipeline-20261030T212230-jay-flowers

A Curator reviewer running inside a dispatched review council cannot file the docs/blog/tutorial issues it recommends: `gh issue create` carries permission "ask", and a parented child session cannot answer an ask — the exact wedge mode the sibling-evidence change exists to prevent. Working pattern (verified 2026-10-30 on the sibling-evidence-agent-guidance council run): execute the read-only duplicate searches yourself (`gh issue list` is allowed — run them UNFILTERED by keyword, not just --label docs, per learning content-pipeline-20261026T172308-jay-flowers), then emit each missing issue as a finding whose recommendation carries the complete filing recipe — the already-executed search commands and results, the full `gh issue create` command with --repo/--title/--label, and the body enumerating user-visible changes and affected pages — so the parent session or developer can file verbatim without re-deriving scope.

## content-pipeline-20261031T231016-jay-flowers

Spec changes that satisfy the Curator's documentation-gate and content-coverage review follow the model-matrix-delegation pattern (openspec/changes/model-matrix-delegation, iteration 3): (1) a dedicated "Docs and guidance" What-Changes item naming every documentation target (docs/configuration.md, CHANGELOG.md, AGENTS.md structural updates, command guidance); (2) explicit "Documentation gate" and "Content coverage" bullets in the proposal Impact section that name the AGENTS.md gate and the org constitution Cross-Repo Documentation rule, and cross-reference the issue-filing tasks with before-PR-merge timing; (3) a dedicated Documentation phase in tasks.md covering config docs, CHANGELOG, AGENTS.md structural edits, the in-repo docs issue, and the cross-repo website issue. Content-coverage dispositions (below blog threshold; tutorial satisfied by configuration reference docs) carry reasoning and land in a tracked artifact (the website issue), which satisfies the spec-review content checklist with no findings. Verification pattern: reviewer confirms the named target files exist in-repo and runs duplicate-issue searches before accepting the planned filings.

## content-pipeline-20261101T134632-jay-flowers

Content-coverage dispositions (blog/tutorial threshold decisions) recorded for a partial-slice change should name the completing slice as an explicit re-evaluation trigger. In the model-matrix-delegation change (PR #894), the proposal's Content coverage bullet correctly dispositioned blog below threshold and tutorial satisfied-by-reference-docs for the repo-first slice, with the reasoning recorded in proposal.md and unbound-force/website#358 — but slice 2 (#889, deploying the matrix and meta-prompt pack to hero repos via uf init) expands the audience from one repo's operators to every uf init consumer, which reopens the significance thresholds (new tool integration arriving in downstream repos). Without a named trigger, the evaluation burden silently transfers to the slice-2 change's own review — the same loss mode recorded in content-pipeline-20261020T125031 (tier routing shipped with documentation gates satisfied but no content evaluation anywhere). Pattern: scope every content-coverage disposition to the capability's full delivery plan and name the slice where the threshold question reopens.

## content-pipeline-20261101T220855-jay-flowers

In multi-slice capability rollouts, each slice's proposal should carry an explicit content-coverage disposition that names which slice owns the blog/tutorial coverage decision for the capability. Observed in model-matrix-scaffold-deployment (#889, slice 2): the deployment slice — not the code-introducing slice — is what makes a capability reach consumers (uf init began deploying the matrix, the model-matrix-classifier agent, and the meta-prompt pack to every hero repo), so it is the slice that meets blog significance thresholds; yet neither slice 1's nor slice 2's proposal dispositioned content coverage, leaving the capability's debut (both slices unreleased in the same CHANGELOG Unreleased section) unassessed and no blog issue filed (verified: only #742 and #423 carry the blog label). Without a named owner, each slice assumes another slice handled the content decision and the debut passes by omission. (Lesson proposal from divisor-curator, #889 review-council dispatch.)

## content-pipeline-20261102T014421-jay-flowers

Announcement/blog issues that depend on an in-flight epic should be filed as tracking issues in the repo where the epic trigger is observable, carry an explicit trigger condition ("when #N closes"), and preserve the supporting evidence at review time rather than at write time. Triage of unbound-force/unbound-force#742 showed why: the content pack (PR-006) forbids announcing unbuilt features, so the website issue cannot be filed until the epic ships; deferring it with the evidence list (council run id, dispatch correlation id, measured ceremony reduction, LOC counts, ratification dates, gatekeeping authorization trail) captured while fresh means the eventual post rests on recorded facts instead of reconstruction, and the maintainer deferral decision stays documented in the issue body.

## content-pipeline-20261102T170225-jay-flowers

Documentation-gate tracking issues must carry the repo's conventional `docs` label to stay discoverable by the content pipeline's label-based duplicate checks. Verified during the split-host-resolution-failure-classes review (2026-11-02): the change's in-repo issue #919 and website issue #370 were filed with accurate bodies and correct CHANGELOG cross-references but zero labels, while all four precedent issues the change's own tasks.md cited (#778, #891, website#316, website#360) carry the `docs` label, and both repos maintain large label-scoped landscapes (36 open docs-labeled issues in unbound-force/unbound-force, 50 in unbound-force/website). Full-text search (`gh issue list --search "<term>"`) finds the unlabeled issues, but the label filter (`--label docs`) does not. Curator verification of a documentation disposition should therefore check `gh issue view <n> --json labels` against the cited precedents, not just issue existence; the filing-side fix is `gh issue edit <n> --add-label docs` on both repos before PR merge.

## content-pipeline-20261102T194535-jay-flowers

Documentation-gate exemptions in repair-change specs must compare against the broken runtime state, not the frozen contract. A bugfix that restores a user-visible workflow step triggers the documentation gate even when the tool's output contract is byte-frozen: fix-uf-finale-ci-poll-gh-schema tasks.md 5.3 claimed "no user-facing behavior change (output contract frozen per design D4)" while the same proposal's Principle I alignment called the breakage "an autonomy regression this change eliminates" — the spec review (2026-11-02) flagged the contradiction as HIGH. Precedent learning/content-pipeline-20261016T172845-jay-flowers (PR #744, fix-tool-args-schema-mismatch) already established the split: the documentation gate compares workflow behavior against the broken state (CHANGELOG entry plus both docs issues — in-repo per the AGENTS.md documentation gate, unbound-force/website per the constitution's Cross-Repo Documentation rule), while only the blog/tutorial significance thresholds compare against the pre-break baseline (restored capability is not new capability). Rule: a frozen output contract justifies "no command-doc edits required", never "no user-facing behavior change"; and docs-gate disposition wording must not contradict the proposal's own constitution-alignment framing.

## content-pipeline-20261102T194537-jay-flowers

Schema-alignment changes should carry a "Verified not affected" sweep in the proposal's Impact section listing every other call site and documented invocation of the re-aligned external command, and reviewers can verify it with one repo-wide grep of the drifted vocabulary. In the fix-uf-finale-ci-poll-gh-schema spec review (2026-11-02), grepping `detailsUrl` bounded every artifact layer asserting the old gh pr checks schema (plugin source, scaffold twin, test fixtures, the change's own artifacts) and returned zero matches in .opencode/commands/ and docs/ — validating the proposal's "No command-doc edits required" claim (uf.review-pr.md:125 documents name,state,description,link, all valid gh 2.91.0 fields; uf.run-pipeline-plan.md and uf.fix-ci.md carry no field lists). Pattern extends learning/issue-triage-20261101T233554's grep-verification technique from documentation-gap issues to schema-drift documentation-impact claims.

## content-pipeline-20261102T200846-jay-flowers

New project-owned scaffold extension points in unbound-force warrant tutorial tracking beyond the dual docs gate (in-repo docs-labeled issue plus cross-repo unbound-force/website issue before PR merge; precedent #916 + website#369, #899 + website#362). Adopting an extension point requires learning a strict schema plus semantics — scope filtering, gate effects, soft-gate baseline contract — that a configuration-reference row does not teach end-to-end. Precedent: reviewer-capabilities-init-survival filed a combined docs+tutorial website issue (unbound-force/website#350); preflight-project-checks (.uf/preflight.yaml, motivated by fullsend-ai's bash env-contract breakages) is the same shape. Riding the tutorial label on the gate's website issue satisfies both needs without issue sprawl.

## issue-triage-20261101T221536-jay-flowers

Content-pipeline duplicate checks must compare deliverable type, not just keyword overlap: in the unbound-force meta repo, tutorial-label issues and docs-label issues for the same command are complementary work items, not duplicates. Precedent: /uf.rebase-pr carries a tutorial issue (#855) alongside its command documentation; /uf.fix-ci carries docs issues (#862 command docs, #873 plugin-tool docs) plus tutorial issue #870, whose origin note explicitly cites the #855 asymmetry as the reason for re-disposition. A keyword search for the command name surfaces all of them — only a same-label, same-scope issue constitutes a duplicate. Verified in the #870 triage: candidates #862/#873 were correctly assessed as non-duplicates because they track reference documentation while #870 tracks a structured walkthrough of the command's six-phase workflow.

## issue-triage-20261102T014419-jay-flowers

Deferred content-pipeline recommendations from review councils in unbound-force/unbound-force arrive as tracking issues with a distinctive shape: a trigger condition tied to an epic close ("when #716 closes"), a target artifact in the unbound-force/website repository, the `blog` label, council provenance (curator run id plus dispatch correlation id), and a verifiable evidence list. These are valid deferred-action items and must not be conflated with docs-coverage sync issues (e.g. #791, #781, #834), which track documentation gaps for already-shipped changes. In duplicate searches, the distinguishing signals are the epic-gated trigger and the future-tense content deliverable versus a present-tense documentation update request.

