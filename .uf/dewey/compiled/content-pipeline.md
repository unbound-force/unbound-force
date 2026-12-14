---
tier: draft
compiled_at: 2026-12-14T09:26:30Z
compiled_by: dewey-distill-auto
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
  - content-pipeline-20261102T165033-yvonne-devlin
  - content-pipeline-20261104T200839-jay-flowers
  - content-pipeline-20261104T224933-jay-flowers
  - content-pipeline-20261105T161532-jay-flowers
  - content-pipeline-20261105T161535-jay-flowers
  - content-pipeline-20261105T183335-jay-flowers
  - content-pipeline-20261105T183458-jay-flowers
  - content-pipeline-20261105T195331-jay-flowers
  - content-pipeline-20261106T235841-jay-flowers
  - content-pipeline-20261106T235844-jay-flowers
  - content-pipeline-20261107T180020-jay-flowers
  - content-pipeline-20261107T184050-jay-flowers
  - content-pipeline-20261107T190507-jay-flowers
  - content-pipeline-20261107T191436-jay-flowers
  - content-pipeline-20261107T195700-jay-flowers
  - content-pipeline-20261108T171707-jay-flowers
  - content-pipeline-20261108T213313-jay-flowers
  - content-pipeline-20261108T224025-jay-flowers
  - content-pipeline-20261110T224505-jay-flowers
  - documentation-pipeline-20261103T111104-jay-flowers
  - documentation-pipeline-20261103T211852-jay-flowers
  - documentation-pipeline-20261105T144528-jay-flowers
  - documentation-pipeline-20261105T160945-jay-flowers
  - documentation-pipeline-20261105T191449-jay-flowers
  - documentation-pipeline-20261106T180904-jay-flowers
  - documentation-pipeline-20261106T194043-jay-flowers
  - documentation-pipeline-20261107T160202-jay-flowers
  - documentation-pipeline-20261107T160719-jay-flowers
  - documentation-pipeline-20261107T180014-jay-flowers
  - documentation-pipeline-20261107T184056-jay-flowers
  - documentation-pipeline-20261107T202319-jay-flowers
  - documentation-pipeline-20261110T151939-jay-flowers
  - documentation-pipeline-20261110T165501-jay-flowers
  - documentation-pipeline-20261110T165503-jay-flowers
  - documentation-pipeline-20261110T194952-jay-flowers
  - documentation-pipeline-20261110T200526-jay-flowers
  - documentation-pipeline-20261110T212412-jay-flowers
  - documentation-triage-20261109T212631-jay-flowers
  - issue-triage-20261102T013448-jay-flowers
  - issue-triage-20261102T041015-jay-flowers
topic: content-pipeline
synthesis_model: gpt-6.2-sol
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
- Name both repositories in the documentation phase, whether in separate tasks or in one explicitly two-repo task, and record both issue numbers in the completion note; PR #582 had both filings (#583 and website#343), but its tasks recorded only the in-repo half. [content-pipeline-20261102T165033-yvonne-devlin, documentation-pipeline-20261103T211852-jay-flowers]
- Quick-tier fixes that change user-facing tool contracts or scaffold migrations owe both issues before merge even when the CHANGELOG, AGENTS.md, and command docs are updated in the PR; record the blog and tutorial disposition at filing. [documentation-pipeline-20261105T144528-jay-flowers] If a PR absorbs a second user-facing change, verify a separate in-repo and website pair for each part against the issues’ labels and enumerated scope; PR #1026’s runbook tracker, unbound-force/website#400, did not cover the bundled effect override. [documentation-pipeline-20261110T200526-jay-flowers] An adopter-facing dependency override still needs the website half: the effect override had in-repo #1034, whose body identified the impact on hero-repo adopters, but no corresponding website tracker was found. [documentation-pipeline-20261110T194952-jay-flowers]
- Record both issue references in the CHANGELOG entry as `(Docs: #N, unbound-force/website#N)` and in proposal Impact, not only in the PR body, commit message, or task completion note; this puts the filing evidence in the diff for reviewers without GitHub access. [content-pipeline-20261104T224933-jay-flowers, content-pipeline-20261107T191436-jay-flowers, documentation-pipeline-20261110T165503-jay-flowers] Keep bug-report references separate from docs tracking references. [content-pipeline-20261105T161532-jay-flowers, content-pipeline-20261107T191436-jay-flowers]
- Use the model-matrix-delegation planning pattern: name every documentation target in a dedicated “Docs and guidance” What Changes item, name both governing rules and cross-reference the pre-merge filing tasks in explicit Impact bullets, and give documentation its own phase in tasks.md covering reference docs, CHANGELOG, AGENTS.md, and both issues. [content-pipeline-20261031T231016-jay-flowers]
- Assess the full AGENTS.md gate file set (CHANGELOG.md, AGENTS.md, README.md) and record explicit per-page “No change” dispositions, as in #739. [content-pipeline-20261027T011428-jay-flowers] For example, a change to an interaction inside /uf.unleash does not require a README.md edit when the README only describes tier routing; record that exemption rather than omitting the file. [content-pipeline-20261027T011428-jay-flowers]
- Inline the filing recipe in tasks.md: the open-issue keyword search without a label filter, how to disposition related open issues, the full `gh issue create` invocation with repo, title, and label, and the body enumerating user-visible changes. [content-pipeline-20261026T172308-jay-flowers, content-pipeline-20261030T212230-jay-flowers] Use the prior docs issue body as a structural template; when a new change overturns a related open issue’s assessment, explicitly reference and supersede it or close it with rationale rather than leaving conflicting records open, as the unlabelled #747 illustrates. [content-pipeline-20261026T172308-jay-flowers]
- Judge duplicate candidates by deliverable type and scope, not keyword overlap or label alone: /uf.fix-ci reference-doc issues #862 and #873 complement the structured tutorial in #870. [issue-triage-20261101T221536-jay-flowers, content-pipeline-20261026T172308-jay-flowers] Apply the conventional `docs` label to both gate issues before merge so label-based searches can find them, but keep filing-time keyword searches unfiltered so they also catch older issues with missing labels. [content-pipeline-20261102T170225-jay-flowers, content-pipeline-20261026T172308-jay-flowers]
- Pair every label-filtered duplicate search with an unfiltered open-issue keyword search in both repos, including for blog and tutorial coverage; alternative labels and unlabeled issues are easy to miss, and a blog deliverable may live only on the website tracker with both `docs` and `blog` labels, as in website#382. [content-pipeline-20261106T235841-jay-flowers, content-pipeline-20261105T195331-jay-flowers, content-pipeline-20261107T180020-jay-flowers] Read candidate bodies for the actual change scope before declaring coverage absent or duplicated, and cite the nearest prior-change pair as precedent when none covers the current change. [content-pipeline-20261105T161532-jay-flowers] Cross-reference same-subject issues with distinct deliverables instead of closing one as a duplicate: #766 tracks reference docs, while #767 is an operator walkthrough with a different audience, structure, and prerequisites. [issue-triage-20261102T013448-jay-flowers]
- Re-run duplicate checks at filing time in every review round, not just the first; if duplicate pairs were filed, consolidate them, apply the canonical `docs` label, cross-reference the records, and name the final canonical pair in the proposal. [content-pipeline-20261108T213313-jay-flowers]
- Give every acknowledged but unfiled blog or tutorial opportunity a checkable carrier: required blog/tutorial line items in the website issue body or a dedicated task, not permissive “may fold these in” wording in the proposal. [content-pipeline-20261029T011832-jay-flowers] Record the reasoning for declines and coverage by reference docs in a tracked artifact as well as the proposal. [content-pipeline-20261031T231016-jay-flowers]
- A website publication issue counts as a docs tracker only if it also carries the `docs` label and explicitly enumerates the required documentation coverage; for website#382, remediation added the label and a checklist mirroring task 4.3. [documentation-pipeline-20261105T191449-jay-flowers, documentation-pipeline-20261106T180904-jay-flowers]
- Copy deployment qualifiers verbatim into docs, blog, and tutorial trackers when a capability is narrower than the authoring repo; describing divisor-linguist as an added council member without saying it is repo-local and not delivered by uf init overstates what scaffold consumers receive. [documentation-pipeline-20261107T202319-jay-flowers]
- Treat cross-org scaffold-sync issues filed in the meta repo as valid maintenance umbrellas, not executable work items; recommend per-repo child issues so each target gets a PR and CI verification and can close independently. [issue-triage-20261102T041015-jay-flowers] Make review and adaptation explicit in each child when the scaffold has known org-framing or constitution leakage, consumer-config misalignment, or stale command names. [issue-triage-20261102T041015-jay-flowers]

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
- A quick-tier instruction-prose rewrite with unchanged RFC 2119 markers and no new command, workflow, or capability is documentation-only for triage and needs no docs, blog, or tutorial issue; it still needs an Unreleased CHANGELOG entry with before-and-after instruction-lint counts as DE-004 evidence so the pending-release baseline does not go stale. [documentation-triage-20261109T212631-jay-flowers]
- Template-internal security hardening with no observable workflow change likewise needs no docs, blog, or tutorial issue; use a CHANGELOG Fixed entry recording the mechanism, fix pattern, enforcement test, and measurable DE-004 instruction delta, and update the canonical command and its byte-identical scaffold mirror. [content-pipeline-20261110T224505-jay-flowers] The discriminator is what adopters own, invoke, or observe: removing an internal heredoc does not change that surface, but shipping dependency pins in the scaffolded package.json changes adopter manifests. [content-pipeline-20261110T224505-jay-flowers]
- For repairs, compare blog and tutorial significance against the intended pre-break behavior, but compare the documentation gate against the broken runtime state. [content-pipeline-20261016T172845-jay-flowers, content-pipeline-20261102T194535-jay-flowers] Restoring a user-visible workflow step requires a CHANGELOG entry and both docs issues even when it introduces nothing new to announce or teach; PR #744 met the gate through #740 and website#310 and correctly skipped blog and tutorial filing. [content-pipeline-20261016T172845-jay-flowers] A frozen output contract can justify “no command-doc edits required,” not “no user-facing behavior change” when the proposal itself describes a regression being fixed. [content-pipeline-20261102T194535-jay-flowers]
- Word declines against the specific threshold signal that is absent rather than denying the documentation impact: a capability surface can expand and trigger the docs gate without introducing new user-observable behavior that merits a blog post. [content-pipeline-20261029T182743-jay-flowers] Check that the proposal’s Impact wording remains consistent when copied into the filing task and issue body. [content-pipeline-20261029T182743-jay-flowers]
- Cross-check a new command’s blog and tutorial dispositions against contemporaneous sibling commands; if a decline’s rationale would apply to a sibling with a filed issue, distinguish the workflows or align the dispositions. [content-pipeline-20261029T115034-jay-flowers] The /uf.fix-ci tutorial was re-dispositioned as #870 after comparison with the /uf.rebase-pr tutorial #855. [issue-triage-20261101T221536-jay-flowers, content-pipeline-20261029T154738-jay-flowers] If a decline depends on the command family being incomplete, record a reassessment trigger on the family-completion issue or a live docs tracker before it closes; the blog decline in PR #868 had no trigger tied to #851. [content-pipeline-20261029T154738-jay-flowers]
- Give every rollout slice’s proposal an explicit disposition scoped to that slice, name the slice that owns the overall blog and tutorial decision, and record where the thresholds must be reevaluated. [content-pipeline-20261101T134632-jay-flowers, content-pipeline-20261101T220855-jay-flowers] The consumer-facing deployment, not necessarily the code-introducing slice, can be the significant debut: #889 extends the matrix rollout to downstream repositories through uf init. [content-pipeline-20261101T134632-jay-flowers, content-pipeline-20261101T220855-jay-flowers]
- Track tutorials for new project-owned scaffold extension points when adoption requires learning both a strict schema and its workflow semantics; a configuration-reference row does not teach scope filtering, gate effects, and the soft-gate baseline end to end. [content-pipeline-20261102T200846-jay-flowers] A combined docs+tutorial website issue, as in unbound-force/website#350, can satisfy both needs without opening another issue. [content-pipeline-20261102T200846-jay-flowers]
- If an announcement depends on an unshipped epic, file a `blog` tracking issue in the repo where the epic closure is observable, name the future website deliverable and an explicit closure trigger, and document the maintainer’s deferral rather than filing the website announcement early. [content-pipeline-20261102T014421-jay-flowers, issue-triage-20261102T014419-jay-flowers] Capture the council run ID, dispatch correlation ID, and verifiable evidence at review time, such as measured ceremony reduction, LOC counts, ratification dates, and the authorization trail. [content-pipeline-20261102T014421-jay-flowers, issue-triage-20261102T014419-jay-flowers] In duplicate triage, distinguish these future, epic-gated deliverables from docs-sync issues for changes that have already shipped. [issue-triage-20261102T014419-jay-flowers]

### Reviewer verification discipline

- Reviewers verify recorded numbers, never re-derive them: per-repo
  keyword/label search is blind to cross-repo filings (false-positive
  HIGHs); one read-only `gh issue view <N> --repo <owner>/<repo>` per
  recorded number confirms existence, open state, and title. The gate
  binds before PR merge, not spec review; filing defers to PR time.
- Treat a missing Docs citation and an unchecked filing task as local signals to investigate, not conclusive proof of live tracker state; checkboxes can lag filings. [content-pipeline-20261104T224933-jay-flowers, documentation-pipeline-20261103T111104-jay-flowers, content-pipeline-20261104T200839-jay-flowers] When no issue number is recorded, search both repos live; for the website half, search across open and closed states by change name, tool or schema names, and linked PR or issue numbers, since website titles can be independent of the source change name. [content-pipeline-20261104T200839-jay-flowers, documentation-pipeline-20261110T151939-jay-flowers, documentation-pipeline-20261110T194952-jay-flowers] Use any website pages enumerated in the in-repo issue to establish the website tracker’s required scope. [documentation-pipeline-20261110T151939-jay-flowers]
- Verify each recorded issue directly for repo, state, label, and body coverage with `gh issue view N --repo <repo> --json state,labels,body`; a covering but unlabeled issue like unbound-force/website#379 needs the label added, not a duplicate filing. [documentation-pipeline-20261105T191449-jay-flowers, documentation-pipeline-20261106T180904-jay-flowers, documentation-pipeline-20261107T160202-jay-flowers] Check every surface the body says is included in the PR against the changed-files manifest or `git diff --name-only`, and inspect the actual edits when the claim is about specific content. [documentation-pipeline-20261107T160719-jay-flowers] When parallel PRs disagree on provenance, use content fingerprints such as the advisory ID, version pair, or commit SHA rather than the PR number; GHSA-chp3-j5qr-2vfr resolved the effect override’s tracking artifacts despite conflicting PR references. [documentation-pipeline-20261110T212412-jay-flowers]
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
- If moving a decision gate invalidates a scenario in an unarchived sibling change, record the supersession in the changing proposal’s Modified Capabilities section or update the pinned scenario before archive; PR #1007’s move of the resolve gate invalidated the posted-reply precondition in question-tool-presentation-contract’s FR-008. [documentation-pipeline-20261110T165501-jay-flowers]
- For planned filings, confirm that the named documentation files exist and run duplicate searches during spec review. [content-pipeline-20261031T231016-jay-flowers] For already-filed dispositions, use `gh issue view <n> --json labels` to verify labels against cited precedents, not just existence; #919 and website#370 had accurate bodies and CHANGELOG cross-references but no labels when reviewed. [content-pipeline-20261102T170225-jay-flowers]
- Before calling documentation work additive, enumerate every MODIFIED or ADDED behavior from the delta specs and grep dependent commands and other consumers for each behavior’s error codes, warnings, limits, and tool names; derive the target list from the results using the stated inclusion criterion. [content-pipeline-20261030T211017-jay-flowers] In review-dispatch-diff-manifest, checking only the FR-004 inlining assertion missed the FR-013 size-limit assertion in uf.address-feedback.md, which still promised `prompt_size_exceeded` for oversized diffs. [content-pipeline-20261030T211017-jay-flowers]
- For schema alignment, add a “Verified not affected” sweep to proposal Impact listing every other call site and documented invocation; verify the claim with a repo-wide grep for the drifted vocabulary. [content-pipeline-20261102T194537-jay-flowers] In fix-uf-finale-ci-poll-gh-schema, `detailsUrl` matched the plugin, scaffold twin, fixtures, and change artifacts but not the command or docs directories, supporting the no-command-doc-edit disposition. [content-pipeline-20261102T194537-jay-flowers]
- Include open docs issues in contract-change sweeps: search for the changed parameter names or resolution rules, name stale issues in the finding, and add a supersession pointer or update the affected issues even when the PR’s own docs are complete. [content-pipeline-20261105T161535-jay-flowers, content-pipeline-20261105T183335-jay-flowers] Before filing the website issue, look for overlapping source-repo docs issues whose analysis the change supersedes; PR #950’s proposal carries a pointer to #838 for that reason. [content-pipeline-20261105T183335-jay-flowers] For a policy or posture reversal, also look for open requests for the old behavior and trackers that describe it as shipped; annotate, re-scope, or close them in the same review round, and cite the reconciled tracker in the CHANGELOG for a posture change. [content-pipeline-20261106T235844-jay-flowers, content-pipeline-20261108T171707-jay-flowers]
- When a change removes a detective control, carry the compensating control or explicit risk acceptance into the CHANGELOG, rollout instructions, and gate-issue scope wherever users are told to act; an internal design risk alone does not warn adopters about lost coverage. [documentation-pipeline-20261105T160945-jay-flowers] For drift tests of coupled pins, include copyable documentation recipes in the checked surfaces or point readers at the canonical source; PR #957’s Makefile/workflow check omitted the pins in docs/osv-transitive-scan.md. [content-pipeline-20261107T184050-jay-flowers]
- When a fix-loop commit adds a user-facing delta or remedy, extend both trackers in the same change with a body edit or comment linking the shipped artifact, and check that new references resolve and any new issues carry canonical labels. [documentation-pipeline-20261106T194043-jay-flowers, documentation-pipeline-20261107T184056-jay-flowers] Verify tracker sync read-only with `gh issue view <N> --json body,comments`; in child review, report a stale body with no scope-extension comment as a MEDIUM finding anchored to the remedy, with exact suggested comment text for the author. [content-pipeline-20261107T190507-jay-flowers]
- Re-audit concrete remedies named in stored learnings on every council round: search fix commits for in-repo artifacts and re-check tracker edits live, since code commits cannot discharge issue edits. [content-pipeline-20261107T195700-jay-flowers] If a prescription survives an advisory round unaddressed, report it at its prescribed severity and escalate the verdict so the author applies it before merge. [content-pipeline-20261107T195700-jay-flowers]
- At a byte-identical relocation, re-verify roster, count, and version claims and report factual drift as LOW informational findings tied to the move rather than dismissing it as pre-existing. [content-pipeline-20261105T183458-jay-flowers] When fixing a compiled Dewey article after an artifact is removed or renamed, grep the entire article for the artifact and reconcile stale procedures as well as the flagged literal. [documentation-pipeline-20261107T180014-jay-flowers]
- When a review iteration adds or removes tests, files, or commands, reconcile every numerical CHANGELOG claim with the final diff, using the pre-flight summary as a cross-check under FA-002. [content-pipeline-20261030T212228-jay-flowers] The sibling-evidence-agent-guidance entry still said six new scaffold tests after the final diff grew to nine. [content-pipeline-20261030T212228-jay-flowers]

### Persona routing

- Personas envoy/herald/scribe: discovered but not dispatched for review;
  skip the full council for validated content types after 3+ reviews.
- A Curator running as a child in a dispatched review council cannot answer the permission prompt for `gh issue create`; attempting to file can wedge the session. [content-pipeline-20261030T212230-jay-flowers] Run read-only, unfiltered keyword duplicate checks and report each missing issue as a finding with the search commands and results, the complete filing command, and a body naming user-visible changes and affected pages so the parent or developer can file it verbatim. [content-pipeline-20261030T212230-jay-flowers]
- If the dispatch also prohibits GitHub or external API reads, state the live-verification gap, include the duplicate-search command and the complete filing command with title, label, and body, and point the parent or developer to the PR’s issue references and shipped learnings for manual verification. [content-pipeline-20261108T224025-jay-flowers]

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

## Open Conflicts

- One account records a repo-first slice disposition in PR #894: blog below threshold and tutorial covered by reference docs, with reasoning in proposal.md and unbound-force/website#358; it identifies the missing reassessment trigger for #889 as the gap. [content-pipeline-20261101T134632-jay-flowers]
- The deployment review account says neither slice’s proposal recorded a content-coverage disposition and no blog issue was filed for the combined debut. [content-pipeline-20261101T220855-jay-flowers]
