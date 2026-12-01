---
tier: draft
compiled_at: 2026-12-01T21:18:33Z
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
topic: content-pipeline
synthesis_model: gpt-6.2-sol
---

# Content Pipeline

## Current State (November 2026)

### Documentation gate and verifiable dispositions

- Assess documentation impact and blog/tutorial significance separately. A repair that restores a user-visible workflow step triggers the documentation gate relative to the **broken runtime state**, even when its output contract is unchanged. Blog and tutorial thresholds instead compare against the **intended pre-break baseline**: restored capability is not new capability. A frozen contract can justify “no command-doc edits required,” not “no user-facing behavior change.” PR #744 is the precedent: CHANGELOG plus unbound-force/unbound-force#740 and unbound-force/website#310, with neither a blog nor a tutorial required. [content-pipeline-20261016T172845-jay-flowers, content-pipeline-20261102T194535-jay-flowers]
- The documentation gate has two issue halves that `tasks.md` planning tends to collapse: the in-repo issue under the AGENTS.md gate and the unbound-force/website issue under the org constitution’s Cross-Repo Documentation rule. Both must be filed before the implementing PR merges and carry the conventional `docs` label. [content-pipeline-20261102T194535-jay-flowers, content-pipeline-20261102T170225-jay-flowers, content-pipeline-20261102T200846-jay-flowers]
- For user-visible changes, model the full task set: CHANGELOG, in-repo docs issue, website issue, and tutorial issue only for a new multi-step workflow. Diff scaffolded-surface doc tasks against the canonical #751 tasks 8.4–8.7; partial enumeration narrows the gate.
- Content coverage must have an explicit, verifiable disposition. Cite the coverage vehicle by issue number, or delegate filing to a committed task that re-runs duplicate checks in the source repo and unbound-force/website at filing time. Record repo-qualified issue numbers in the change record. Bare yes/no assessments do not close triage. Exemplar: delegation-skill-enforcement tasks 5.4/5.5 (#791, website#317, replicator#143, tracker #742). This remains an advisory de facto standard, not codified in templates or commands.
- In the proposal, use a dedicated “Docs and guidance” item under What Changes to name all affected documentation. In Impact, make “Documentation gate” and “Content coverage” separate bullets, name the governing rules, and link the filing tasks and their pre-merge deadline. Give `tasks.md` a dedicated Documentation phase for the edits and both filings. Model-matrix-delegation iteration 3 demonstrates this structure, including configuration docs, CHANGELOG, AGENTS.md structural edits, and command guidance. At spec review, verify that the named files exist and search for duplicates before accepting the planned filings. [content-pipeline-20261031T231016-jay-flowers]
- Assess the full AGENTS.md gate file set—CHANGELOG.md, AGENTS.md, and README.md—including explicit “No change” rows where appropriate, as in #739. For example, README.md covers `/uf.unleash` tier routing, not the internal ask-gate interaction, so the interactive-clarify change was README-exempt and below both content thresholds. In that review, #739 and website#309/#310 were verified as open, relevant search-first references. [content-pipeline-20261027T011428-jay-flowers]
- Make any acknowledged but unfiled opportunity a required deliverable. A filing task that lists only the two docs issues does not carry optional “may fold these in” blog/tutorial follow-ups. Specify required `blog:` and `tutorial:` lines in the website issue body or assign a dedicated subtask. [content-pipeline-20261029T011832-jay-flowers]
- Word a decline against the specific threshold. “Below the blog threshold because no new user-observable behavior debuts” can coexist with “the scaffolded capability surface expands and triggers the documentation gate.” Avoid a broader “no user-facing capability” claim that contradicts another Impact bullet and then gets copied into the issue body. [content-pipeline-20261029T182743-jay-flowers]
- Quality-gate/CI-only changes are exempt from the documentation issue but must show four-artifact provenance: a gate-config provenance comment, a CHANGELOG entry, an AGENTS.md convention bullet, and an explicit exemption claim in the proposal/tasks. Exemplar: ts-plugin-coverage-gate #780 (statements floor 90→94).

### Significance thresholds and ownership

- A new agent, command, executed migration, or hero capability crosses the blog significance threshold. Pilots with deferred promotion phases sit below every threshold; their before/after deltas and comprehension A/B become evidence for the promotion change. Promotion changes (skill or convention-pack additions) cross every threshold at once; a convention-pack addition requires a website docs issue. Record a disposition in the pilot’s deferred follow-ons or a dated maintainer exemption. An unrecorded disposition reads as “not considered.”
- Announcing an unpromoted standard is premature when the validation evidence is directional, such as a small-sample A/B with a methodology deviation. The old FA-006 citation was phantom: the pack contains only FA-001..FA-004.
- A reference page can satisfy tutorial coverage when it teaches what users need for that slice. A new project-owned scaffold extension point warrants tutorial tracking when adoption requires both a strict schema and an end-to-end understanding of scope filtering, gate effects, or the soft-gate baseline contract. Combine `docs` and `tutorial` on the website issue where practical, as in website#350; the preflight-project-checks extension point (`.uf/preflight.yaml`) fits that pattern. The two pre-merge docs filings still apply (precedents: #916 + website#369 and #899 + website#362). [content-pipeline-20261031T231016-jay-flowers, content-pipeline-20261102T200846-jay-flowers]
- For a multi-slice rollout, each proposal should record a slice-specific disposition, identify which slice owns the capability-wide blog/tutorial decision, and name the event that reopens it. Evaluate the slice that actually reaches consumers, not just the one that introduces code. Model-matrix slice 2 (#889) broadened delivery from repo operators to `uf init` consumers by deploying the matrix, classifier agent, and meta-prompt pack to hero repos; that downstream debut is a fresh significance decision even if both slices share the same Unreleased section. [content-pipeline-20261101T134632-jay-flowers, content-pipeline-20261101T220855-jay-flowers]
- Compare sibling commands’ dispositions from the same release window. `/uf.fix-ci` initially declined a tutorial in #862 as a bounded single-command repair workflow, while `/uf.rebase-pr` had tutorial #855. If the rationale applies equally to both, either explain the distinction or align the dispositions by filing; `/uf.fix-ci` ultimately gained tutorial #870. If a decline depends on an incomplete command family, put a revisit trigger on the family-completion issue or a live tracker before it closes. PR #868 lacked that trigger for its blog decline tied to `/uf.rebase-pr` #851, while its tutorial follow-up was re-anchored to #870. [content-pipeline-20261029T115034-jay-flowers, content-pipeline-20261029T154738-jay-flowers, issue-triage-20261101T221536-jay-flowers]
- For announcements blocked on an in-flight epic, file a `blog` tracking issue in the repo where the trigger is observable, name the future website artifact, and state the trigger explicitly (for example, “when #716 closes”). PR-006 prohibits announcing unbuilt features; #742 shows how to record the maintainer’s deferral and capture evidence at review time: council run ID, dispatch correlation ID, measured ceremony reduction, LOC counts, ratification dates, and the gatekeeping authorization trail. An epic-gated future announcement is not a duplicate of a present-tense docs-sync issue for already-shipped work, such as #791, #781, or #834. [content-pipeline-20261102T014421-jay-flowers, issue-triage-20261102T014419-jay-flowers]

### Filing and reviewer verification

- Inline the filing procedure in any `tasks.md` task that schedules `gh issue create`: the open-issue keyword search in each target repo **without a label filter**, the disposition for related issues, the full create command with `--repo`, `--title`, and `--label`, and the body text listing user-visible changes and affected pages. Use the previous docs-gate issue body as a structural template where applicable. The `/uf.run-pipeline-plan` search found unlabeled #747 when `--label docs` returned only #728. If a new change overturns a prior open issue’s assessment, explicitly supersede it or close it with rationale, accounting for any follow-up it still tracks. [content-pipeline-20261026T172308-jay-flowers, content-pipeline-20261030T212230-jay-flowers]
- Compare deliverable type and scope, not just keyword overlap or the presence of a label. A reference-doc update and a structured walkthrough are complementary: `/uf.fix-ci` #862 and #873 are docs issues, while #870 is a tutorial for the six-phase workflow. Search without a label filter to catch mislabeled or unlabeled issues, then check whether a candidate covers the same deliverable and scope. [content-pipeline-20261026T172308-jay-flowers, issue-triage-20261101T221536-jay-flowers]
- A dispatched Curator can run read-only `gh issue list` searches but cannot answer the permission prompt for `gh issue create` from a child session. Emit a finding for each missing issue with the searches already run, their results, the complete create command, and the proposed body, so the parent session or developer can file without reconstructing the scope. [content-pipeline-20261030T212230-jay-flowers]
- Reviewers verify recorded issue numbers, never re-derive them: per-repo keyword/label search is blind to cross-repo filings and can produce false-positive HIGHs. Use one read-only `gh issue view <N> --repo <owner>/<repo>` per recorded number to confirm existence, open state, and title. The gate binds before merge, not at spec review; filing defers to PR time.
- Check labels as well as existence: use `gh issue view <N> --repo <owner>/<repo> --json labels` and compare against precedent. #919 and website#370 had accurate bodies and CHANGELOG references but no labels, unlike #778, #891, website#316, and website#360. Correct both repos before merge with `gh issue edit <N> --repo <owner>/<repo> --add-label docs`. [content-pipeline-20261102T170225-jay-flowers]
- Tracker snapshots in learnings are historical testimony of learning-creation time. Re-verify live state and cite the verification command’s output, not the learning, as finding evidence. #810 and website#320 gained the `docs` label after their learning was written.

### Documentation impact and final checks

- For delta specs, enumerate every MODIFIED or ADDED behavior and grep command and consumer surfaces for each behavior’s vocabulary: error codes, warning text, limit names, and tool names. Apply the inclusion criterion consistently to the results before classifying work as additive or as realignment. The review-dispatch-diff-manifest audit checked FR-004’s inlining behavior but missed FR-013’s size-limit behavior: `uf.address-feedback.md` §1.4 promised `prompt_size_exceeded`, which no longer applied to every delivery mode. [content-pipeline-20261030T211017-jay-flowers]
- For external-command schema alignment, add a “Verified not affected” sweep to proposal Impact, listing other call sites and documented invocations. Verify with a repo-wide grep for drifted vocabulary. In fix-uf-finale-ci-poll-gh-schema, `detailsUrl` identified plugin source, scaffold twin, fixtures, and change artifacts, but no matches in `.opencode/commands/` or `docs/`; the other command docs either listed valid `gh` fields or listed none. This justified no command-doc edits, not a gate exemption. [content-pipeline-20261102T194537-jay-flowers, content-pipeline-20261102T194535-jay-flowers]
- Step renumbering has repo-wide impact. Grep the command name everywhere; classify hits outside the command and its scaffold mirror as step-number, step-sequence, or line-anchor references. Treat each as live unless all `tasks.md` checkboxes are `[x]` and both review-passed markers are present; that combination marks implemented-but-unarchived artifacts under D9 spec immutability, so leave stale references there untouched. Update the command’s own description fields in the same commit: number-scoped audits miss numberless prose. Rewrap within the existing line budget to preserve golden line anchors and sync the scaffold mirror byte-identically.
- Recheck every numerical CHANGELOG claim against the final diff after any review iteration adds or removes tests, files, or commands. Cross-check against the pre-flight summary under FA-002. Sibling-evidence-agent-guidance still said “six new scaffold tests” after three advisory fixes brought the final count to nine. [content-pipeline-20261030T212228-jay-flowers]

### Persona routing

- Personas envoy/herald/scribe were discovered but not dispatched for review. Skip the full council for validated content types after 3+ reviews.

## History

- 2026-10-17 — Pilot-below-threshold rule: blog/tutorial obligations attach to the promotion change, not the pilot; cited “rule FA-006.”
- 2026-10-20 — Always-assess superseded pilot-only reasoning: unleash-tier-routing shipped a significant capability with every docs gate satisfied but no blog/tutorial evaluation anywhere.
- 2026-10-22 — Verifiable dispositions superseded bare yes/no (delegation-skill-enforcement shape); four-artifact provenance for exempt quality-gate changes (#780).
- 2026-10-23 — Reviewer discipline consolidated: cross-repo keyword blindness, verify-recorded-numbers recipe, #751 four-task template, two issue halves (website#319), historical snapshots, and step renumbering (PR 812).
- 2026-10-24 — Frontmatter/Description enumerations escaped three number-scoped audits, prompting the same-commit self-description rule.
- 2026-10-25 audit — FA-006 confirmed phantom (pack holds only FA-001..FA-004); the premature-announcement conclusion stands on directional evidence alone. Dispositions remained advisory, and the personas remained undispatched.

## Open Conflicts

### Model-matrix slice 1: Was content coverage recorded in the proposal?

- The PR #894 account says the repo-first proposal explicitly put the blog below threshold and treated the tutorial as satisfied by reference docs, with reasoning in `proposal.md` and website#358. [content-pipeline-20261101T134632-jay-flowers]
- The #889 review-council account says neither slice’s proposal recorded a content-coverage disposition, leaving the downstream debut unassessed and without a blog issue. [content-pipeline-20261101T220855-jay-flowers]
