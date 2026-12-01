---
tier: draft
compiled_at: 2026-10-25T16:31:27Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - cross-command-consistency-20260623T195632-jay-flowers
  - stale-command-refs-20260929T214200-jay-flowers
  - documentation-pipeline-20261019T022450-jay-flowers
  - documentation-pipeline-20261019T022454-jay-flowers
  - documentation-pipeline-20261019T125054-jay-flowers
  - documentation-pipeline-20261019T182348-jay-flowers
  - documentation-pipeline-20261019T192216-jay-flowers
  - documentation-pipeline-20261019T192222-jay-flowers
  - documentation-pipeline-20261019T202640-jay-flowers
  - documentation-pipeline-20261019T204946-jay-flowers
  - documentation-pipeline-20261019T211515-jay-flowers
  - opsxrouter-pattern-codification-2026-10-19-documentation-pipeline-20261019T212032-jay-flowers
  - documentation-pipeline-20261020T000306-jay-flowers
  - documentation-pipeline-20261020T000308-jay-flowers
  - documentation-pipeline-20261020T001112-jay-flowers
  - documentation-pipeline-20261020T125028-jay-flowers
  - documentation-pipeline-20261020T125030-jay-flowers
  - documentation-pipeline-20261020T125033-jay-flowers
  - documentation-pipeline-20261020T161829-jay-flowers
  - documentation-pipeline-20261020T172443-jay-flowers
  - documentation-pipeline-20261020T195900-jay-flowers
  - documentation-pipeline-20261023T145641-jay-flowers
  - command-design-20261029T154732-jay-flowers
  - content-pipeline-20261031T213217-jay-flowers
  - content-pipeline-20261031T213219-jay-flowers
  - context-management-20261101T174945-jay-flowers
  - convention-packs-20261102T023808-jay-flowers
  - docs-synchronization-20261101T232103-jay-flowers
  - documentation-20261024T160645-jay-flowers
  - documentation-20261028T231756-jay-flowers
  - documentation-20261029T002848-jay-flowers
  - documentation-20261029T115912-jay-flowers
  - documentation-20261102T021407-jay-flowers
  - documentation-20261102T200844-jay-flowers
  - documentation-20261102T212349-jay-flowers
  - documentation-drift-20261102T021405-jay-flowers
  - documentation-drift-20261102T023806-jay-flowers
  - documentation-drift-20261104T152435-jay-flowers
  - documentation-drift-20261104T152439-jay-flowers
  - documentation-drift-20261104T152444-jay-flowers
  - documentation-gate-20261025T171520-jay-flowers
  - documentation-gate-20261025T183455-jay-flowers
  - documentation-gate-20261026T194939-jay-flowers
  - documentation-gate-20261027T011437-jay-flowers
  - documentation-gate-20261027T132015-jay-flowers
  - documentation-gate-20261027T135921-jay-flowers
  - documentation-gate-20261101T230102-jay-flowers
  - documentation-gate-20261102T020103-jay-flowers
  - documentation-gate-20261102T020105-jay-flowers
  - documentation-pipeline-20261025T164507-jay-flowers
  - documentation-pipeline-20261025T185035-jay-flowers
  - documentation-pipeline-20261030T194251-jay-flowers
  - documentation-pipeline-20261031T025132-jay-flowers
  - documentation-pipeline-20261102T151739-jay-flowers
  - documentation-pipeline-20261102T174755-jay-flowers
  - documentation-planning-20261102T013524-jay-flowers
  - documentation-surfaces-20261028T202235-jay-flowers
  - issue-triage-20261101T225744-jay-flowers
  - issue-triage-20261101T232112-jay-flowers
  - issue-triage-20261101T232114-jay-flowers
  - issue-triage-20261101T233554-jay-flowers
  - issue-triage-20261102T001321-jay-flowers
  - issue-triage-20261102T001557-jay-flowers
  - issue-triage-20261102T021959-jay-flowers
  - issue-triage-20261102T022009-jay-flowers
  - issue-triage-20261102T022017-jay-flowers
  - issue-triage-20261102T023544-jay-flowers
  - issue-triage-20261102T025516-jay-flowers
  - issue-triage-20261102T025522-jay-flowers
  - issue-triage-20261102T025711-jay-flowers
  - issue-triage-20261102T041010-jay-flowers
  - opsx-replicator-version-floor-20261027T190841-jay-flowers
  - opsxspawn-subtask-classification-params-20261026T023825-jay-flowers
  - quick-fix-push-state-catch-to-zero-20261025T195221-jay-flowers
  - scaffold-20261031T024141-jay-flowers
topic: documentation-pipeline
---

# Documentation Pipeline

## Current State (October 2026)

### Claim-level verification

The verification unit for a false-claim correction is the claim,
not the section. Grep the claim's signature text and paraphrases
(field names like `runs_completed`, not just tool names) across
all command files, scaffold mirrors, docs/, and AGENTS.md. False
tool-output claims live at two sites per command: the call-site
description ("The tool returns <fields>...") and the consumption
site ("use the <field> from..."); a sibling scope from one site
misses the other. After editing, re-grep at head SHA and require
zero surviving hits before writing any CHANGELOG scope sentence.

Triage every hit into three buckets: embedded prose copies of
the corrected claim (fix them); normative references citing a
corrected command's protocol sections (inherit the fix); bare
call instructions making no output claim (no action). replaceAll
only after verifying every occurrence is in scope (exclude
archived specs, changelogs, test logic); grep evidence cited in
specs is itself a claim -- quote actual results, never "no X
references". Cross-repo completion claims need target-repo
verification before past-tense recording; done means a committed
branch or PR with both tracking issue numbers, never uncommitted
website edits.

### Lockstep surfaces

A lockstep group declaring one factual constraint across
surfaces (manifest field, README prose, AGENTS.md bullet, spec
FR) must reconcile every surface to a single authoritative
upstream value, diffed as one check. Disjunctive ranges with
gaps (ini 7: ^22.22.2 || ^24.15.0 || >=26.0.0) cannot be any
single-value floor; declare the verbatim range. Value-asserting
tests ship in the same commit as the correction. Any
package.json bump must be paired with an AGENTS.md Technology
Stack update in the same change (now @opencode-ai/plugin
1.19.0, in sync).

### Enumeration sweeps

Enumeration drift outruns command-name greps: tier counts, step
numbers, and branch prefixes go stale in entry-point docs
(README, QUICKSTART, docs/) and the command's own frontmatter.
Sweep phrasings -- tier-count text ("two pipelines", "N tiers",
"both X and Y"), framework enumerations, external step
citations ("uf.unleash Step N" in AGENTS.md) -- keeping line
budgets stable so test anchors do not shift; the tracking
issue's impact list must cover every hit. When a spec bounds a
selection criterion (risk floors on tier routing), grep every
doc presenting it. Still-open gap: risk floors live in
uf.unleash.md and tier-routing SKILL.md but are missing from
the docs/usage.md workflow table and the AGENTS.md Quick row.

### In-change staleness feedback

Docs written earlier in a change go stale as review-phase fixes
land: corrections must feed back into CHANGELOG entries,
design.md claims, usage docs, and filed gate-issue bodies in
the same commit. Mid-review scope expansion requires
re-deriving the doc-gate task's scope phrase from the full
post-expansion surface. Identical `index <before>..<after>`
blob hashes across canonical/mirror hunks prove pair sync;
drift tests remain authoritative.

### Deferral routing (in-PR fix vs tracked follow-up)

Before granting a scope-cut sibling gap follow-up treatment:
(1) are the incomplete mandates lines the current diff added?
New mandates carry their failure-contract obligation, so
changed-line impact keeps the fix in-PR. (2) Does the change's
own record (CHANGELOG, proposal Impact) claim the behavior in
those siblings? Then deferral would merge a false record; port
the semantics or narrow the claim. Gaps in pre-existing,
untouched sibling text legitimately route to a tracked
follow-up. Unnamed "follow-up issues" have no enforcement path:
every deferral needs a filed issue by number or a tasks.md item
owning the filing, with the gap's scope verified by grepping
the deferred artifacts for the signature text. Issue-filing
tasks must mandate duplicate searches (label + keyword) across
target repos' trackers and anchor adjacent-issue scope to
immutable references; the docs label is "documentation".

## History

- Cross-command consistency (2026-06-23): reviewers flag DRY
  violations when shared command-file instructions differ in
  substance; copy from the most complete version.
- Proposals-array claim fixes (fix-triage-issue-dispatch-docs,
  PR 761, 2026-10-19): the false claim that `dispatch_review_runs`
  returns a validated `proposals` array survived at dispatch
  sections of uf.review-council, uf.review-pr, and uf.triage-issue
  while corrections landed elsewhere in the same files, and the
  CHANGELOG overclaimed the counts-only contract. All instances
  now scope to the consolidate_dispatch no-provenance payload
  (~333/~442/~345), each followed by "Never source the proposals
  from dispatch_review_runs".
- Two-tier text sweep (unleash-tier-routing, 2026-10-20): after
  the quick tier landed, stale "two tiers"/"both Speckit and
  OpenSpec" text survived in usage.md, architecture.md, README,
  QUICKSTART, and heroes.md; swept repo-wide, zero hits remain.
- Plugin-version lockstep fix (PR 761 feedback, 2026-10-19): the
  Node engine floor shipped as four surfaces carrying three
  values (manifest engines, AGENTS.md bullet, README, FR-007);
  reconciled, and AGENTS.md now documents plugin 1.19.0.
- Deferral rule (20261019T204946): legitimized tracked
  follow-ups for pre-existing gaps; diff-added mandates and
  record-claimed behaviors stay in-PR.

## command-design-20261029T154732-jay-flowers

Prescribed tool invocations in markdown workflow commands live at multiple layers: the governing rule (design decision or phase-0 bullet), the operative numbered steps, the terminal CHECKPOINT markers, and cross-reference prose claiming shape parity ('the same step and data shape ... write'). A fix that changes an invocation's data shape must be threaded through every layer; applying it only at the governing rule leaves operative steps contradicting it and makes the fix commit's completeness claim false. Observed in opsx/uf-fix-ci (PR 868, round 2): the exhaustion-marker fix (commit edb7ac9f) added the full two-field increment shape at 4.0 and design D8, but left 4.2's operative ` {"iteration": N}` (uf.fix-ci.md:901) and the Phase 4 CHECKPOINT (:1028) at the partial shape — a latent shallow-merge hazard because checkpoint state merges shallowly and a partial write cannot clear a stale flag. Verification technique: for every data-shape invariant, grep the command for every writer site of the invocation and diff the prescribed shapes; re-check every 'same shape as' cross-reference after the edit.

## content-pipeline-20261031T213217-jay-flowers

AGENTS.md's documentation-gate phrasing ("file a documentation issue against the current repo") restates the gate more narrowly than the org constitution's Cross-Repo Documentation rule, which requires an issue in unbound-force/website for user-facing changes before PR merge. A change whose documentation phase cites only the AGENTS.md phrasing plans one issue where two are required, and the constitutional website issue is silently dropped. Established practice (unbound-force PR #744): file both the in-repo docs issue and the unbound-force/website issue. When authoring a change's documentation tasks, derive the issue obligations from the org constitution's Development Workflow section (Cross-Repo Documentation), not from AGENTS.md's restatement alone.

## content-pipeline-20261031T213219-jay-flowers

Spec-change documentation phases scoped to docs/configuration.md and CHANGELOG.md miss AGENTS.md updates for structural additions: new tracked .uf config files, schema registry directories, and repo-local convention packs all change AGENTS.md's Project Structure or Convention Packs content. The Convention Packs list in AGENTS.md is the discovery surface for repo-local governance packs (the determinism.md precedent): a pack authored without a list entry exists on disk but is undiscoverable to agents that read AGENTS.md to determine applicable packs. Run the full documentation-gate triad (CHANGELOG / AGENTS.md / README) against the change's structural surface — every new tracked path and every new pack file — not just the user-facing configuration docs.

## context-management-20261101T174945-jay-flowers

During context-limit compression churn in long agent pipelines, tool results narrated in un-injectable live-tail messages can be confabulated into compress summaries and then mistaken for durable truth — twice in one /uf.unleash run on quick/accept-variantless-parent-model (2026-11-01): a fabricated APPROVE consolidation (correlation 2a3556dd — no artifact, no dispatch store entry, db_search showed the UUID only in my own compress inputs) and a fabricated capture/make-check round (diff path fd606da3 — no file on disk; invented test counts). Guards that caught both: after capture_review_diff/dispatch_review_runs/consolidate_dispatch, verify the returned diff_path/artifact path EXISTS on disk (ls) before treating the result as real; treat opencode.db (db_search) as ground truth for whether a tool call actually happened (query the correlation_id/diff UUID globally); after any context churn, re-verify pivotal results against durable state (files, checkpoint records) rather than trusting compressed summaries. Also append a correction to any progress note that recorded a phantom result as fact.

## convention-packs-20261102T023808-jay-flowers

Convention-pack listings in unbound-force/unbound-force drift because each pack deployment updates only some of the surfaces that enumerate the pack set. Triage of issue #719 (verified 2026-11-01): the ci-convention-pack change originally left AGENTS.md, docs/usage.md, and docs/architecture.md stale; later changes fixed the ci and python entries, but both docs pages had re-drifted to 15 of 18 packs (determinism.md, meta-prompt.md, meta-prompt-custom.md missing). AGENTS.md stays exhaustive only because the determinism-codification change added an explicit "AGENTS.md pack listing is exhaustive" requirement naming the previously unlisted ci.md and ci-custom.md. Hand-maintained pack enumerations in docs/ carry no equivalent guard — the durable fix generates the listings from .opencode/uf/packs/ directory contents or extends the exhaustiveness requirement to docs/usage.md and docs/architecture.md.

## docs-synchronization-20261101T232103-jay-flowers

In unbound-force/unbound-force, the /uf.unleash autonomous-pipeline description is duplicated across docs/usage.md (Go Fully Autonomous section, exit clause at lines 179-181) and docs/architecture.md (Autonomous Mode section, exit clause at lines 453-455 as of 2026-11-01), with each copy line-wrapped independently — the architecture.md copy wraps mid-phrase, so grepping the full quoted sentence finds only the usage.md copy. When verifying or implementing docs issues that quote this passage: search for the shortest stable fragment (e.g. "encounters ambiguity, review"), expect cited line numbers to drift between filing and triage (issue #840's citations drifted ~27/~13 lines within five days), and treat any /uf.unleash clarify/exit-semantics change as requiring lockstep edits to both copies plus consolidation with overlapping open docs issues (#739, #840).

## documentation-20261024T160645-jay-flowers

In the unbound-force meta repo, a complete CHANGELOG entry plus in-command documentation does not satisfy the documentation gate for user-facing workflow changes. The org constitution's Cross-Repo Documentation rule requires a tracking issue in unbound-force/website before the implementing PR merges, and repo practice also files a companion docs issue against unbound-force/unbound-force (e.g., tier routing #772 + website #314; delegation contract #791 + website #317). Changes to .opencode/commands/*.md and their internal/scaffold/assets/ mirrors are user-facing (scaffolded into consumer projects via uf init) and trigger the requirement. Review signal: a PR body with no issue references and a CHANGELOG entry with no "Fixes: #N" citation means the docs issue was most likely never filed — verify with gh issue list (label docs + text search) in both repos before concluding it exists.

## documentation-20261028T231756-jay-flowers

Change-record verification figures go stale across review fix-loops. A CHANGELOG entry authored at documentation-task time (before the code-review fix loop) carries quantitative self-reports — test counts, coverage percentages — that the fix-loop's added tests silently invalidate. Observed on opsx/derive-per-run-timeout (2026-10-28): the entry recorded plugin coverage 95.27% statements / 88.1% branches and 127 dispatch-suite tests, while the post-fix-loop verification measured 95.35% / 88.23% against the same 94/85 floors. Pattern: whenever a review fix-loop adds or modifies tests, refresh every quantitative claim in the change record from the final verification run before merge — the record must describe the merged state, not an intermediate one. Reviewer technique for the same class: when a diff carries both a change record with metrics and pre-flight verification output, diff the two number sets; a mismatch almost always means the record predates the last test-adding iteration.

## documentation-20261029T002848-jay-flowers

In the unbound-force meta repo, adding a slash command touches documentation surfaces beyond the command tables that spec FR-012-style requirements usually cover: (1) AGENTS.md Project Structure maintains an exact slash-command count - verified 'Slash commands (32 files)' against exactly 32 committed .opencode/commands/*.md files (33 on disk with an in-flight uncommitted command); (2) QUICKSTART.md 'What Gets Scaffolded' maintains the scaffolded-command count ('11 commands'), which tracks the internal/scaffold command inventory that scaffold_test.go counts; (3) docs/architecture.md's 'Scaffolded Files - Slash commands' section lists the tool-owned commands uf init deploys; (4) CHANGELOG.md user-facing entries carry dual footers - '(Spec: openspec/changes/<name>/)' plus '(Docs: #<repo-issue>, unbound-force/website#<website-issue>)' - verified on the replicator-version-floor entry. Spec changes that add command files should include tasks to bump or update all inventory surfaces; verification is one glob of .opencode/commands/*.md against the AGENTS.md count. CLAUDE.md does not exist in this repo (checked 2026-10-28), so precedent conditional checks against it are moot.

## documentation-20261029T115912-jay-flowers

During Divisor code review, documentation-gate compliance cited in CHANGELOG entries (e.g. "documentation gates filed as in-repo issue #NNN") is a claim, not evidence. Before approving, verify each cited issue exists and is open via `gh issue view <N> --repo <owner>/<repo> --json number,title,state,labels,body`, and run a duplicate check via `gh issue list --label docs --search "<keyword>" --state open`. A dangling or mis-numbered citation means the AGENTS.md documentation gate was not actually satisfied even though the CHANGELOG says it was. Cross-repo citations (e.g. unbound-force/website#NNN per the constitution Cross-Repo Documentation rule) need an explicit --repo override or gh resolves against the current repo and fails misleadingly. In PR #860 (derive-per-run-timeout) both cited issues (#859 in-repo, unbound-force/website#341) verified as OPEN and content-accurate, so the gate held.

## documentation-20261102T021407-jay-flowers

User-facing docs/ enumerations of scaffolded assets are a second, un-enforced inventory alongside AGENTS.md's authoritative list. In unbound-force/unbound-force, the convention-pack listings in docs/architecture.md (~line 218, "Scaffolded Files" → Convention packs, and ~line 708, "Pack Types") and docs/usage.md (~line 243, "Customization") omit both determinism.md (determinism-codification, PR #723) and meta-prompt.md/meta-prompt-custom.md (model-matrix-scaffold-deployment), while AGENTS.md's Convention Packs section lists all 18 pack files. Each adding change updated the AGENTS.md listing but not the docs/ enumerations, and no drift test binds docs listings to the scaffold manifest, so they drift silently. Recipe: any change that adds a pack, skill, or scaffolded asset MUST grep docs/ for the enumeration sections (architecture.md Scaffolded Files and Pack Types, usage.md Customization, cli-reference.md uf init prose) and update or explicitly scope them within the same change. Prevention: prefer pointer-style references ("see .opencode/uf/packs/") over enumerated file listings in user-facing docs — the same count-free discipline that prevents ordinal-principle drift in instruction files.

## documentation-20261102T200844-jay-flowers

A scaffold-seeded config template whose commented example block is the primary field documentation is a user-facing docs surface that must enumerate every schema field. In preflight-project-checks, .uf/preflight.yaml's example block documented 6 of 7 fields (missing timeout_seconds, default 600 / max 3600) while docs/configuration.md and the zod schema carried all 7 — the copy-paste starting point was the incomplete surface. Review check: diff the template's commented fields against the schema's field list. Fixes must edit the canonical file and its scaffold mirror together (byte-identity is spec-pinned and drift-test-enforced).

## documentation-20261102T212349-jay-flowers

Extension-point changes must ship the execution contract in the authoring surface, not only in spec/design artifacts and the tracked website issue. Triage pattern for documentation review: enumerate the new capability's spec-mandated contract elements (environment variables, cwd semantics per run mode, exit codes) and grep for each in the user-facing authoring docs — the seeded template and the configuration-reference row — because those are the only documents every extension consumer reads. Mode-dependent details are the gap magnets. Verified on preflight-project-checks (unbound-force, opsx branch, council iteration 2): PF-FR-009's UF_PREFLIGHT_PROJECT_ROOT reached the spec delta, design.md D5, a lib code comment, a unit test, and website issue #373, yet was absent from the .uf/preflight.yaml template whose comment block teaches the rest of the schema — leaving stealth-install check authors with no in-repo way to learn the only correct config-discovery mechanism (cwd is the merge-base worktree during soft-gate baseline re-runs, where git-excluded .uf/ trees do not exist). The recommended fix must edit the canonical file and its byte-identical scaffold mirror together, or the drift test fails.

## documentation-drift-20261102T021405-jay-flowers

Per-change documentation issues can go stale on arrival when the documented artifact grows incrementally after the founding change: unbound-force issue #720 (docs coverage for the determinism-codification change) describes .opencode/uf/packs/determinism.md as carrying "rules DE-001..DE-004" — accurate for the founding change — but the pack now carries DE-001..DE-008 after three later governance changes (router-pattern DE-005/DE-006, seam-verification DE-007, delegation-enforcement DE-008), each with its own docs issue (#762, #781, #791). Docs implemented from a founding-change issue must re-verify rule and artifact enumerations against the artifact's current state at implementation time, or scope the enumeration explicitly; acceptance criteria phrased as "mention X or explicitly scope the list" tolerate this drift, fixed enumerations in issue bodies do not.

## documentation-drift-20261102T023806-jay-flowers

Convention-pack listing surfaces (AGENTS.md Convention Packs list, docs/usage.md pack listing, docs/architecture.md Pack Types section) drift from the deployed pack set every time a new pack pair lands: the ci/ci-custom and python/python-custom deployments left all three surfaces stale in unbound-force/unbound-force (issue #719). Two consequences: pack-deploying changes must sweep every listing surface, not only AGENTS.md; and docs-gap issues can be silently and partially remediated by later changes while staying open — #719's AGENTS.md omission was fixed by subsequent pack deployments, and its predicted pack-directory count (15 files) was stale within weeks (18 after the determinism pack and meta-prompt pair landed). When fixing or re-triaging pack-listing gap issues, re-verify each named surface and recount from .opencode/uf/packs/ instead of trusting issue-stated counts.

## documentation-drift-20261104T152435-jay-flowers

A tool-output shape change must update four documentation surfaces in the same change or the command templates drift: the rendering code, the tool description, the CHANGELOG entry, and the command-template decision-point examples. PR 949's #946 fix (dispatch_review_runs non-ok summaries now ending with " — error: <message> (retryable: <bool>)") updated the first three but left all four dispatch command templates (.opencode/commands/uf.review-pr.md, uf.address-feedback.md, uf.review-council.md, uf.triage-issue.md) and their byte-identical internal/scaffold/assets/opencode/commands/ mirrors documenting only the success form — 8 files total. The drift-detection suite enforces canonical↔scaffold byte parity, not command-prose↔tool-behavior consistency, so the gap passes every gate; only the tool description (a separate channel) keeps executors informed. When changing any tool's caller-visible summary line, grep the documented output shape across both .opencode/commands/ and internal/scaffold/assets/opencode/commands/ and update every hit in lockstep.

## documentation-drift-20261104T152439-jay-flowers

The dispatch_review_runs one-line-summary shape is documented in five command templates, not four: besides uf.review-council, uf.review-pr, uf.triage-issue, and uf.address-feedback (inline code spans that line-wrap mid-phrase, so single-phrase greps miss them), uf.unleash.md carries two more sites (spec-review dispatch ~683-687, code-review dispatch ~1621-1624), each with a byte-parity scaffold mirror under internal/scaffold/assets/opencode/commands/. When a PR changes the tool's caller-visible summary line (e.g. #946's " — error: <message> (retryable: <bool>)" suffix) and also edits the documenting paragraphs, audit every site in the same PR: grep per-clause for wrapped fragments ("dispatch_review_runs:" and "(correlation_id <id>)" separately) across .opencode/commands/ and the scaffold mirror tree, then sync the mirrors byte-identically — drift tests enforce mirror parity, but nothing enforces doc-shape currency. PR 949 (2026-11-04) shipped the suffix in the tool description, CHANGELOG, and tests while all ten command-template sites kept the success-only form; the reviewer feedback named eight of the ten.

## documentation-drift-20261104T152444-jay-flowers

When a PR changes a tool's caller-visible output format (e.g. dispatch_review_runs's one-line summary gaining the #946 failure suffix " — error: <message> (retryable: <bool>)"), the change must also update every decision-point example that documents that output. In this repo that means the parallel dispatch-protocol paragraphs of all four command templates (uf.review-council, uf.review-pr, uf.triage-issue, uf.address-feedback) plus their byte-identical internal/scaffold/assets/opencode/commands/ mirrors — drift tests enforce mirror parity, so a canonical-only edit fails make check. The tool description and CHANGELOG alone are not sufficient: the command templates are the procedural docs executors use to capture and parse the line, and no test enforces template-to-tool-description parity for output examples, so that drift is caught only by review. Verify a doc fix across all four templates and both copies in the same change.

## documentation-gate-20261025T171520-jay-flowers

A documentation-gate task that files an issue in a sibling repository must encode BOTH closure requirements in the task line itself: recording the filed issue number in the change artifacts at filing time, AND applying the target repo's standard label (`docs`). Learnings documentation-gate-20261014T173702 (label half) and documentation-gate-20261020T001448 (cross-reference half) each document one half; in PR 815 (unleash-build-test-fix-loop), tasks.md 3.2 encoded only the cross-reference half, so the check-off passed while unbound-force/website#322 shipped with no labels — even though all 20 of its open docs-tracking siblings (#254-#320, including the /uf.unleash siblings #307/#309/#314/#317) carry `docs`. Verified 2026-10-25: `gh issue list --repo unbound-force/website --label docs` omits #322, so label-filtered duplicate checks are blind to the very issue they must find. Review-side verification must query the referenced issue's labels directly (`gh issue view N --json labels`), because a label-filtered list cannot surface an unlabeled issue; and the label requirement must live in the checked-off task text (or the exemplar task pattern), not only in tribal knowledge, or the cross-reference half gets verified and the label half silently regresses.

## documentation-gate-20261025T183455-jay-flowers

When closing a documentation issue as superseded by a new docs issue, diff the old issue's page list against the new issue's page list item-by-item before recording a "same pages" equivalence claim. Interim fixes may have already resolved some of the old items (making the closure safe for those), but any dropped items need an explicit disposition — carried into the new issue's page list, or noted as resolved/no-longer-applicable — otherwise the closure silently orphans scope with no open tracking issue. Observed on opsx/fix-init-speckit-sentinel (2026-10-25): #478 (which included README.md items) was closed as superseded by #827 (whose page list covers docs/architecture.md, docs/cli-reference.md, docs/usage.md, QUICKSTART.md but not README.md) under a "same pages" claim; the un-resolved README ask (mention the starter constitution in the `uf init` description) became untracked. Extends the two-gate learnings (documentation-gate-20261022T121705, documentation-gates-20261022T225014): the gates require both issues to exist AND the supersession trail to preserve the union of the tracked scope.

## documentation-gate-20261026T194939-jay-flowers

A retrospective learning shipped in the same diff as the instruction text it corrects cannot substitute for fixing that text. Verified on update-run-pipeline-plan (2026-10-26, PR #839 review): the rewritten /uf.run-pipeline-plan command's paused-exit re-run step claims "the child resumes from its durable state" for all eleven variants, while the change's own learning (uf-workflow-20261026T182020) documents that the two tier-routing variants exit before any durable checkpoint exists and that "no routing context" must not be read as omitting the work-item description — yet the command, its scaffold mirror, the spec delta, design D4, and both filed docs issues all carried the unqualified claim, and none of the issue bodies mentioned the re-run prompt-content requirement. Draft-tier learnings are knowledge capture, not procedure of record; scaffold-propagated command text executes from what it says, not from what the vault knows. Reviewer check: when a diff adds both instruction text and a learning that corrects or narrows it, diff the learning's claim against every artifact restating the instruction (command, scaffold mirror, spec, design, filed docs issues) and require either a text fix or a recorded accepted-trade-off before merge.

## documentation-gate-20261027T011437-jay-flowers

Docs-gate verification greps of superseded sentences under-report on hard-wrapped Markdown: this repo's user-facing docs wrap at ~70 columns, so the same sentence splits across lines differently per file. During the unleash-interactive-clarify review (2026-10-27), grepping the full phrase "ambiguity, review failures" matched docs/usage.md:153 but missed docs/architecture.md:438-440, where the identical sentence wraps as "encounters ambiguity, / review failures, or merge conflicts" — a full-sentence single-line grep would have falsely shown architecture.md clean even though the task record's disposition was accurate. Verify per-file disposition tables by reading the cited line ranges or grepping a fragment too short to wrap; full-sentence single-line greps are not a valid completeness check for hard-wrapped docs.

## documentation-gate-20261027T132015-jay-flowers

Disposition tables in docs-gate issues verify accuracy, not completeness: a per-page assessment table (the #739 gate-assessment-table pattern) records dispositions only for files the filer thought to assess, so verifying only the cited rows can miss stale copies of the superseded sentence in user-facing files the table never names. Completeness technique from the unleash-interactive-clarify review (PR #841, 2026-10-27): after verifying each cited disposition by reading the cited line ranges, sweep a wrap-safe fragment of the superseded sentence (per documentation-gate-20261027T011437 — e.g. "ambiguity" or "review failures", never the full sentence, which ~70-column hard-wrapping splits) across the entire user-facing docs surface — docs/ plus README.md, QUICKSTART.md, docs/heroes.md — not just the table's cited files. The sweep confirmed exactly the two tracked copies (docs/usage.md:152-154, docs/architecture.md:438-440, both tracked by #840) and cleared unlisted QUICKSTART.md, whose only /uf.unleash coverage is an abstraction-level command-list bullet. Cross-repo analogue: a source-filtered Dewey semantic search (source_id "disk-website") de-conditionalizes a hedged issue scope ("If the website documents...") into a named-page checklist — it confirmed content/blog/unleash-in-practice.md (What /unleash Does, 1. Clarify, Where It Pauses exit-point table) and content/docs/getting-started/common-workflows.md (Pipeline step-1 Clarify row) as carrying the superseded exit-to-judgment behavior for website#335. Rule: cite the sweep results in the review record so a disposition table's completeness is auditable, not just its accuracy.

## documentation-gate-20261027T135921-jay-flowers

A claim-reconciliation fix must enumerate the compressed summary surfaces, not only the normative artifacts: a command file carries at least two claim surfaces (the ## Description bullets and the protocol body), and the proposal's What Changes items plus checked tasks.md task text restate delegation outcomes in shorthand — so a fix scoped to the protocol section, spec delta, and design leaves the summaries asserting the superseded behavior while the corrected normative text sits in the same file, and the byte-identical scaffold mirror propagates the contradiction to every uf init deployment. Verified on update-run-pipeline-plan iteration 2 (PR #839, 2026-10-27): the iteration-1 fix reframed Delegation 2's expected outcome to "a designed handoff at the commit-approval gate" in the command's Per-Item Pipeline Protocol, the spec delta, and design D5, but the same command's ## Description still read "The child session commits, pushes, and creates the PR" (line 37) while proposal.md What Changes item 5 and tasks.md task 1.4 still read "expected outcome is a PR URL" — three surfaces carrying the claim the fix corrected elsewhere. Recipe: when applying a reviewer correction to a behavioral claim, grep each load-bearing clause of both the old and new phrasing (subject + verb, e.g. "child session commits", "expected outcome") across every artifact the diff adds — including ## Description and frontmatter summaries, proposal What Changes items, and completed task text — because summary surfaces restate claims just as normatively for any reader who stops early.

## documentation-gate-20261101T230102-jay-flowers

A docs-gate issue's "no references today" grep claim is a point-in-time assertion that later changes can invalidate without the filing being wrong — verifying it against the current tree can produce a false falsification. Verified while triaging unbound-force/unbound-force #838 (2026-11-01): its 2026-10-26 body asserted grep found no run-pipeline-plan references in AGENTS.md/README.md/docs/, but docs/configuration.md:300 now names the command — the reference sits in the Delegation Model Matrix section added by the later model-matrix-delegation change (docs gate #893; post-dates the filing per CHANGELOG ordering) and describes model selection, a behavior update-run-pipeline-plan did not alter. Recipe: when a present-day grep hits a file a docs-gate issue cleared, establish chronology first (CHANGELOG entry order, docs-gate issue numbering) and read the hit's scope; a later-change hit with unrelated scope leaves both the filing claim (true then) and the no-update conclusion intact, and the new reference's accuracy belongs to the later change's docs gate — file no correction against the earlier issue. Corollary: no-update grep assertions in filed issue bodies should carry their as-of date so staleness reads as staleness.

## documentation-gate-20261102T020103-jay-flowers

Docs-gate issues that track follow-up fixes can be silently partial-addressed by unrelated later changes — only a fresh read of the tracked artifact reveals it. Issue #747 (2026-10-17) tracked converting AGENTS.md's two stale "`/uf.unleash` Step 8" review-council references to the name-based form; the later unleash-tier-routing change fixed those same references via task 10.4 as a number correction ("Step 6, Code Review"), leaving the prescribed name-based form unapplied while the issue body still describes the pre-fix "Step 8" state. Two compounding staleness modes: absolute claims in the body age ("no references to /uf.run-pipeline-plan exist in docs/" no longer holds — docs/configuration.md:300 references it), and intervening changes renumber the anchored values the issue cites. Recipe: when triaging or executing a docs-gate follow-up, re-read the tracked artifact's current text and re-run the body's verification claims before acting; when a change fixes a tracked defect by different means, cross-reference the tracking issue so triagers can distinguish "done" from "done differently". Operational note: in this environment the Grep tool returned no matches for patterns verbatim-present on AGENTS.md:213 and :252 — verify AGENTS.md text with a direct read, not grep.

## documentation-gate-20261102T020105-jay-flowers

Cross-command references that cite a step by ordinal number alone (for example "/uf.unleash Step 8" in AGENTS.md) break silently when the target command's markdown sections are renumbered: the reference keeps parsing but repoints to the wrong step. The command-prose-pilot standard (unbound-force/unbound-force, openspec/changes/command-prose-pilot) requires name-based cross-references such as "the Code Review step of /uf.unleash" — a bare number MUST NOT be the only identifier, and numbers belong at the definition site of the numbered item. When review of a scoped change discovers legacy ordinal references in files outside the change's declared scope, record the conversion as a follow-up comment on the change's documentation-gate issue instead of expanding the change's file scope; the gate issue then carries both the delivery record and the deferred fix (unbound-force/unbound-force#747).

## documentation-pipeline-20261025T164507-jay-flowers

Unbound Force docs companion issues must carry the `docs` label at creation time. The Curator's website-issue and duplicate-issue checks search `gh issue list --label docs --search <keyword> --state open`, so an unlabeled companion issue evades every label-filtered search: it reads as a missing documentation issue (false HIGH) or invites duplicate filing. Observed on PR 815 (unleash-build-test-fix-loop): companion issue unbound-force/unbound-force#819 was filed without the label; the iteration-1 curator flagged it, and the label was verified present at iteration 2. When filing a docs issue via `gh issue create`, always pass `--label "docs"`; when the companion issue is filed by another agent or by hand, verify the label — not just the issue's existence — before treating the AGENTS.md documentation gate as satisfied.

## documentation-pipeline-20261025T185035-jay-flowers

Documentation-gate tracking issues go stale when later review-feedback commits redesign the mechanism the issue describes. PR #815 (unleash-build-test-fix-loop): unbound-force/website#322 was filed after council iteration 1 describing the fix-loop budget as "recorded in gate checkpoint data (`iteration` field)"; iteration 2's HIGH fix (the checkpoint tool zod-strips undeclared structured phase fields) migrated the budget to gate-distinct free-form data keys (data.fixLoopPhase[N], quick-fix-budget/data.fixLoopQuick, data.fixLoopPreflight), scaffold_test.go now pins "iteration:" absent, and the CHANGELOG/command/mirror were all synced — but the issue body was never re-verified, leaving the work order that scopes the website documentation instructing a mechanism the repo's own tests forbid. Recipe: when a review-feedback fix changes a mechanism a filed docs/blog/tutorial issue describes, re-verify that issue's body (field names, key names, thresholds) in the same commit that updates the CHANGELOG — treat filed tracking issues as a fourth surface in the command/mirror/CHANGELOG claim-sync grep (extends documentation-pipeline-20261019T202640), and cite the tracking-issue number in the fix commit so the sync is auditable.

## documentation-pipeline-20261030T194251-jay-flowers

User-facing changes to the review-dispatch plugin (and other scaffolded .opencode assets) in unbound-force/unbound-force carry two cumulative documentation-issue gates that specs must both schedule: the repo-local AGENTS.md documentation gate (in-repo issue, label docs) and the org constitution v1.4.0 Cross-Repo Documentation rule (unbound-force/website issue, created before the implementing PR merges). The gates target different repositories — satisfying one does not satisfy the other. fix-review-dispatch-recovery set the dual-filing precedent (in-repo #766 + website#313, plus tutorial #767); fix-review-dispatch-correlation-release later regressed to in-repo-only (task 5.5), and review-dispatch-diff-manifest's original task 7.2 repeated the omission. Signal to watch for at spec review: a proposal that labels its own change "user-facing" but whose documentation phase schedules only one issue. Both scheduled filings should carry the inlined recipe from learning content-pipeline-20261026T172308-jay-flowers (unfiltered duplicate keyword search, disposition of related open issues, full gh command with label/title, body enumerating user-visible changes).

## documentation-pipeline-20261031T025132-jay-flowers

Reviewer-side verification of documentation-gate claims: when a change's notes.md or proposal claims that docs/blog/tutorial issues were filed, those claims are untrusted until verified. Verify each claimed issue at review time with `gh issue view <N> --repo <owner>/<repo> --json number,title,state,labels` — a claimed-but-missing, closed, or unlabeled issue means the gate is unfilled (HIGH, REQUEST CHANGES). Before treating a missing issue as a gap, also run `gh issue list --label <label> --state open` to check for existing coverage; a matching open issue counts even if the notes did not cite it. In the review-dispatch-diff-manifest review (PR #882, 2026-10-30), both claimed issues (unbound-force/unbound-force#880 and unbound-force/website#349) verified OPEN with the docs label, converting would-be HIGH findings into a clean APPROVE WITH ADVISORIES.

## documentation-pipeline-20261102T151739-jay-flowers

When an OpenSpec change alters a user-visible tool-result contract (new error code, changed retryable semantics), the complete documentation threading spans three mutually consistent artifacts: (1) proposal.md's Impact section names every affected documentation surface with line-accurate references verified against the live file (e.g. docs/configuration.md L296-312 citing the section that exists there and stating exactly what it currently documents); (2) a numbered design decision (e.g. D10) restates the documentation delta and names the constitutional obligation; (3) tasks.md carries executable documentation tasks — a CHANGELOG entry with its content prescribed in the task, the docs-page update with the exact semantics to add, and a documentation-gate task that files BOTH tracking issues (the in-repo docs issue and the unbound-force/website issue, per the org constitution's Cross-Repo Documentation rule rather than AGENTS.md's narrower single-issue restatement) with precedent issue-pair citations and both issue numbers recorded in the PR body. Verified on the split-host-resolution-failure-classes spec review (2026-11-02): all three artifacts were consistent, the cited section and line range matched the live file exactly, and the spec avoided the known one-issue-where-two-required gotcha.

## documentation-pipeline-20261102T174755-jay-flowers

When a change introduces a new error/status code into a plugin whose artifacts are validated against the schemas/ registry (e.g., host_model_structural joining host_model_unavailable in review-dispatch run errors), the documentation-pipeline downstream check is two-step: (1) grep schemas/ for the sibling codes and inspect the constraint SHAPE — runError.code in schemas/review-dispatch/v1.0.0.schema.json is a pattern (^[a-z][a-z0-9_]*$), not an enum, so a new lowercase snake_case code validates with no schema change, whereas an enum constraint would have required a same-PR schema update; (2) check schema samples depicting the affected scenario for staleness, but only flag a sample when the change makes it newly misleading — valid-local-review-dispatch.json depicts a host-source run carrying host_model_unavailable inside runs[], while host-resolution failures are pre-execution early exits that write no run file; that illustrative-sample tension predates the 2026-11 split change (RD-FR-037 semantics) and stays out of diff-confinement scope.

## documentation-planning-20261102T013524-jay-flowers

Spec documentation-impact task lists anchored to recalled passages go silently stale when a change alters CLI flag semantics or file-ownership behavior — passage recall misses sibling surfaces that describe the same behavior. In the unbound-force meta repo (init-override-stubs-gitignore-sync spec review, 2026-11-01), Phase 6 named the four configuration.md "never seeded" passages and a flag-table row, but missed docs/cli-reference.md's --force row ("Overwrite all existing files", falsified by the new never-reset per-developer override class), the cli-reference ownership intro's two-class model, and docs/architecture.md's Managed files listing ("appended", stale once the managed block gained upgrade-in-place semantics). Review technique: at spec review time, grep docs/ for the changed behavior's vocabulary — flag names and ownership verbs ("appended", "overwritten", "skipped", "updated", "deployed", "seeded") — and verify every match is either covered by a docs task or verified unaffected; anchor doc tasks to surfaced lines, not recalled ones.

## documentation-surfaces-20261028T202235-jay-flowers

When a UF slash command is added, the complete documentation-surface set is enumerable by grepping a sibling command name (e.g. `uf.address-feedback` or `uf.review-pr`) across all Markdown and filtering to live surfaces. The row-bearing set is exactly three tables — AGENTS.md PR Review Commands, docs/usage.md Quick Reference, docs/architecture.md Review Commands — plus the AGENTS.md Project Structure command-count annotation and the scaffold mirror + expectedAssetPaths registration (byte-identical pair, verifiable via identical git blob hashes in the diff). Non-surfaces that mention sibling commands but must NOT receive the new command: README.md (delegates command reference to docs/usage.md; its multi-model fan-out sentence names only the dispatch commands), docs/heroes.md Divisor capability list (review-posting capability, not a command enumeration — it omits address-feedback and triage-issue too), the review-voice convention packs (govern commands that post review prose), the review-context SKILL command-to-skill table, QUICKSTART.md (no slash-command mentions), and historical openspec/.uf artifacts. Verified on the port-uf-rebase-pr review (2026-10-28): all three tables carried the new row, the "Slash commands (33 files)" annotation matched the actual directory count (33 entries), scaffold commands (12) matched expectedAssetPaths, and the CHANGELOG final line matched the fix-review-dispatch-correlation-release precedent shape "(Spec: …, Fixes: #N, Docs: #N, unbound-force/website#N)".

## issue-triage-20261101T225744-jay-flowers

Docs-labeled and tutorial-labeled issues opened for the same underlying change are complementary content-pipeline artifacts, not duplicates. Docs issues track reference-documentation sync (what changed, which pages need updating); tutorial issues track guided workflow walkthroughs (audience, structure, prerequisites). In triage, keyword-overlap duplicate candidates across these two labels — e.g., a docs issue and a tutorial issue for the same ported slash command — must be verified for distinct labels and distinct deliverables before either is marked duplicate. When both are valid, recommend cross-referencing the pair so the tutorial covers the end-to-end workflow and decision points while the docs issue covers command-level reference detail.

## issue-triage-20261101T232112-jay-flowers

Docs-issue triage verification pattern for interaction-model changes: when a change alters an autonomous command's interaction model (e.g., /uf.unleash Speckit clarify moving from exit-on-ambiguity to an interactive ask gate with defer fallback), every docs passage enumerating that command's exit conditions goes stale simultaneously — the same superseded sentence appeared verbatim in both docs/usage.md ("Go Fully Autonomous") and docs/architecture.md ("Autonomous Mode"), as surfaced by issue #840. Verify by (1) grepping docs/ for the quoted superseded sentence rather than trusting cited line numbers (line citations drifted ~20 lines within days of filing; verbatim sentence quotes are the durable reference), (2) confirming the source change's tasks.md shows the behavior actually landed (all checkboxes complete with recorded CI-parity runs), and (3) checking whether the docs issue was filed by the change's own documentation gate with a consolidate-with-overlapping-issue strategy (#840 was filed by unleash-interactive-clarify task 6.2, which deliberately made no in-change docs edits and directed consolidation with #739's rewrite of the same sections to avoid competing edits and merge conflicts).

## issue-triage-20261101T232114-jay-flowers

When verifying docs issues that cite superseded passages, anchor on the quoted text rather than the cited line numbers: line citations drift as files change. Verifying unbound-force issue #840 (filed 2026-10-27, checked 2026-11-01), both quoted passages were present verbatim but had drifted ~20 lines from their citations (docs/usage.md cited 152-154, actual 173-181; docs/architecture.md cited 438-440, actual 448-455). Wrapped prose also defeats single-line grep: the phrase "Exits to human judgment" matched usage.md but missed architecture.md, where it wraps across lines 453-455 — locate wrapped passages by reading a window around the section, not by grep alone. The verbatim quote doubles as the fix's acceptance anchor: the update is done when the quoted text no longer appears and the replacement describes the new behavior.

## issue-triage-20261101T233554-jay-flowers

Documentation-gap issues claiming a constraint is "missing from" summary docs can be verified with a single repo-wide grep of the constraint term: the match set establishes the authoritative sources (and surfaces any locations the issue under-cites), while non-matches confirm the claimed gaps. Verified on unbound-force issue #826 (tier-routing risk floors missing from docs/usage.md workflow table and AGENTS.md Quick row): grep for the risk-floor term confirmed documentation in .opencode/skills/tier-routing/SKILL.md (Phase 4, four escalate-only signals), .opencode/commands/uf.unleash.md, and mechanical enforcement in .opencode/plugins/uf-workflow/index.ts (ROUTE_RISK_FLOOR rejection with table-driven tests), while docs/usage.md and AGENTS.md returned zero matches — and the validated documentation-pipeline compiled article plus learning documentation-pipeline-20261020T195900 independently recorded the same gap from the PR #784 audit. The grep also cheaply bounds scope: website docs already carried the floors, so the two cited locations were the complete gap.

## issue-triage-20261102T001321-jay-flowers

Documentation-companion issues for a new workflow mechanism should scope a terminology-collision check against the user-facing docs tree, not just coverage. Triage of unbound-force/unbound-force#819 (/uf.unleash build/test fix loop, PR #815 companion) found that user-facing docs describe /uf.unleash in docs/usage.md, docs/architecture.md, docs/configuration.md, and docs/heroes.md, yet none cover the new automatic build/test fix loop — while the phrase "fix loop" is already canonicalized in the same docs for a different mechanism: /uf.fix-ci's human-gated "Gated fix loop" (docs/usage.md:101, docs/architecture.md:550). The docs work therefore needs both new coverage and a distinct canonical term for the automatic loop, or readers will conflate automatic causality-classified delegation with human-gated CI diagnosis (content pack VB-003, terminology consistency). Recipe: when triaging or executing a docs-companion issue, grep the docs tree for the mechanism's short name; a hit belonging to an unrelated feature means the issue should mandate a disambiguating canonical term rather than reusing the colliding phrase.

## issue-triage-20261102T001557-jay-flowers

When triaging documentation-gate issues that catch user-facing docs up to a shipped behavior change, verify the gap direction before sizing the work: grep the target docs for BOTH stale descriptions of the old behavior AND absence of the new behavior. In unbound-force/unbound-force#808 (per-invocation dispatch correlation lifecycle, follow-up to #794/PR #809), the docs were silent rather than stale — README.md, docs/usage.md, and docs/architecture.md contained no text implying the old one-correlation-per-conversation binding — so the issue's "update stale text" checkbox was a verified no-op while the "add lifecycle documentation" checkboxes carried all the work. A silent-docs gap needs new sections; a stale-docs gap needs rewrites; conflating the two misestimates the task.

## issue-triage-20261102T021959-jay-flowers

Documentation issues go stale between filing and execution in fast-moving repos; their tool names and schemas must be verified against the live registration before any docs are written from them. Unbound-force issue #736 (filed 2026-10-15) asks to document a `persist_unleash_summary` tool and a seven-field flat artifact schema; within days the unleash-deterministic-tools change absorbed that tool into `write_unleash_summary` (eight parameters, richer artifact adding change_name/tier/feature_dir/review_verdicts/learnings_stored alongside whatWasBuilt/howToVerify/testResults), and unleash-pipeline-hardening removed the duplicate `persist_unleash_summary` registration entirely — the live uf-workflow tool map registers only `write_unleash_summary`, and scaffold drift tests fail on any command-prose reference to the superseded name. Docs transcribed from the issue text alone would publish a nonexistent tool name and an incomplete schema. Rule for triage and execution: when a documentation issue names specific tools, commands, or schemas, cross-check them against the current code/tool registration first and treat the issue checklist as intent, not source of truth.

## issue-triage-20261102T022009-jay-flowers

Docs-issue triage must re-verify tool identifiers named in an issue against the current registered surface before the issue is executed, because spec-time names go stale when a later change absorbs the mechanism. Verified on unbound-force/unbound-force issue #736 (docs: persisted unleash summaries): it names `persist_unleash_summary` per its openspec/changes/persist-unleash-summary spec (FR-001..FR-008), but the unleash-deterministic-tools change (PR #745) absorbed that tool into the 8-parameter `write_unleash_summary` ("the mechanism of record"), and the later unleash-pipeline-hardening change removed the redundant alias registration — the uf-workflow tool map (.opencode/plugins/uf-workflow/index.ts) registers only write_unleash_summary, and internal/scaffold/scaffold_test.go's step-10 test errors if command prose references the superseded name. Executing the issue as titled would document an unregistered tool and violate FA-001/VB-004 (content reflects current state). Verification recipe for docs issues naming tools: repo-grep the identifier; the plugin tool-map registration and scaffold drift tests are the authoritative current-name sources; CHANGELOG supersession entries record the history. Disposition: update the issue (title, summary bullet, tool-reference checklist item, schema list) rather than close it — the docs gap itself remained real (docs/ had zero unleash-summary mentions while code, connecting tests, and scaffold mirrors all shipped). Where the absorbing change carries its own docs issue (#739, whose artifact-contract scope fix was deferred to #743), reconcile ownership so the durable artifact contract (.uf/artifacts/unleash-summary/<slug>.json: producer write_unleash_summary, consumer uf_finale_pr_context) is documented exactly once.

## issue-triage-20261102T022017-jay-flowers

Documentation-gap issues that track a shipped change are most actionable when they enumerate each documentation surface explicitly — command-reference updates, the artifact contract (path scheme, schema fields, failure posture), consumer-side behavior changes, and tool-reference entries — and link both the originating spec and the cross-repo website issue. unbound-force issue #736 (persist-unleash-summary docs) exemplifies the pattern: its four-item checklist maps one-to-one onto the doc surfaces of the change and records the already-filed website issue (unbound-force/website#308), so the issue is directly executable as a single docs PR without further scoping.

## issue-triage-20261102T023544-jay-flowers

Docs-tracking issues that reference different merged PRs can touch the same documentation files without being duplicates. In triage of unbound-force/unbound-force #706 (document checkpoint/get_progress/clear_progress tools from PR #705), duplicate candidates #739 (deterministic-tool migration docs, PR #716 Increment 2) and #740 (restored tool parameter behavior) also modify uf.unleash/uf.finale documentation, but each documents a distinct shipped change. Duplicate detection for documentation issues must compare the underlying change being documented (the referenced PR/change record), not the files touched.

## issue-triage-20261102T025516-jay-flowers

When triaging documentation-gate issues for plugin tools, follow-up "extend-" changes create two traps. (1) Duplicate discrimination: sibling docs issues from the extend change name different tools in the same plugin — e.g., unbound-force #873 (fetch_pr_checks/fetch_failed_run_logs, from extend-fetch-pr-review-context) vs #696 (fetch_pr_review_context, from fetch-pr-review-context) — so plugin-family keyword overlap is not duplication; the subject tool, not the plugin, discriminates. (2) Contract-version drift: the extend change may also have MODIFIED the original tool (extend-fetch-pr-review-context made pr_number optional, added current-branch resolution and PR-repair output fields), so a docs issue citing the original spec must be implemented against the tool's current contract, not the cited spec's original FR set. Cross-check the live tool registration surface (the dispatched reviewer's own MCP registry exposes the current input/output schema) to confirm both existence and current shape before scoping the docs work.

## issue-triage-20261102T025522-jay-flowers

Triage of documentation-gate issues in the unbound-force meta repo: when multiple docs issues target tools in the same plugin family (e.g., review-dispatch's fetch_pr_review_context in #696 vs fetch_pr_checks/fetch_failed_run_logs in #873), duplicate determination must compare the exact tool names enumerated in each issue body, not the plugin family or issue-title keywords. Issues that enumerate their documentation surface (input/output schema, structured error codes, scaffold dual-copy sync impact) and cite the originating openspec/changes/<name>/ spec make the validity determination objective: the gap is verifiable by grepping docs/ for the tool name and confirming the tool's registration in .opencode/plugins/<plugin>/index.ts. One non-blocking check worth applying: later opsx "extend" changes can modify a tool's contract (e.g., extend-fetch-pr-review-context made pr_number optional and added output fields) after the docs issue was filed, so the doc work should describe the current tool contract rather than the schema summary quoted in the issue body.

## issue-triage-20261102T025711-jay-flowers

Validating a documentation-gap issue requires verifying both sides: the behavior actually shipped (grep commands, plugins, and CHANGELOG) and the user-facing docs are actually silent (grep docs/ for the behavior's vocabulary). A CHANGELOG entry satisfies the changelog obligation but not the user-docs obligation — check docs/ separately. Base-ref resolution and prescribed command-output sections are user-facing operational behavior even when implemented as internal plugin tooling: they determine what local reviews diff against and what output users see. Verified on unbound-force issue #690 (companion to fix-stale-base-ref): resolve_base_ref's three-level fallback (upstream/main → origin/main → main, replacing hardcoded main in /uf.review-council's local path) and the Key Files Changed removal from the /uf.unleash demo shipped in PR #691, yet docs/ contains no base-ref documentation, and the fix-stale-base-ref CHANGELOG entry — unlike neighboring entries citing "Docs: #NNN" — carries no docs-issue reference, corroborating the open gap.

## issue-triage-20261102T041010-jay-flowers

Retro-agent issues proposing new AGENTS.md guidance can be corroborated beyond their cited PR evidence by checking whether the repository's own change history already enforces the convention by example. Issue #609 (add test-pattern reuse guidance to AGENTS.md Testing Conventions) cites PR #594's duplicate fence-extraction test as the triggering incident; the repo's history independently confirms the claim — openspec/changes/add-speckit-ref-assertion-test/tasks explicitly directs new content-assertion tests to be "modeled on TestGuardrailTemplates_CommandSpecificContent" with mustContain/mustNotContain tables, showing the table-driven guardrailBlock pattern is the established convention that AGENTS.md merely fails to document. Verdict signal: when proposed guidance restates a convention already enforced by example in prior tasks.md/spec artifacts but absent from AGENTS.md, the documentation gap is objective and the issue is a straightforwardly actionable enhancement. Implementation note for such issues: proposed bullets that embed line-number references (~6605) go stale — reference the struct or test by name only.

## opsx-replicator-version-floor-20261027T190841-jay-flowers

Docs-gate issues in the unbound-force repo follow the "Documentation impact — <change-name>" pattern with per-surface dispositions (one disposition line per docs surface: docs/cli-reference.md, docs/usage.md, docs/architecture.md, README.md, AGENTS.md, content coverage thresholds, website target); `documentation` is the gate-issue label; docs/cli-reference.md is the primary user-facing surface for CLI output changes while usage.md carries one-liners only; always dedupe-scan open issues first before filing (~40 open docs issues at any time — scan by keyword via `gh issue list --state open` + search). On the website repo (unbound-force/website) the label set differs (blog/docs/tutorial/release-ready/next-release/llm_assisted — no `documentation` label), so file website tracking issues without the label rather than creating one. Observed on opsx/replicator-version-floor (2026-10-27): repo-local gate issue unbound-force/unbound-force#844 and website tracking issue unbound-force/website#337, both following the pattern; the constitution's Cross-Repo Documentation gate requires the website issue to exist before the implementing PR merges for user-facing changes.

## opsxspawn-subtask-classification-params-20261026T023825-jay-flowers

2026-10-26, branch opsx/spawn-subtask-classification-params (re-stored on behalf of Swarm workers whose Dewey instance was down): governance markdown in this repo is hard-wrapped at ~72 columns and uses real em-dashes — verify em-dash bytes (U+2014, e2 80 94) with od -tx1 before exact-match edits, and use rg -Un multiline patterns to grep phrases that wrap across lines. The determinism pack (.opencode/uf/packs/determinism.md) and determinism-first skill (.opencode/skills/determinism-first/SKILL.md) are repo-local files with no scaffold mirror (knownNonEmbeddedFiles), unlike commands and agents which carry byte-identical mirrors under internal/scaffold/assets/.

## quick-fix-push-state-catch-to-zero-20261025T195221-jay-flowers

Curation-gate waiver handling (branch quick/fix-push-state-catch-to-zero, 2026-10-25): the AGENTS.md documentation-issue gate deadline is before PR merge, not before review approval, so a review council HIGH finding for a missing docs tracking issue can be waived by the user through the parent's curation question gate (child agents are forbidden from creating issues; only the parent may propose the curation action with explicit human approval). Record the waiver — severity, description, justification — in the re-dispatch's existing_reviews so the curator treats the finding as dispositioned instead of re-flagging it; on this branch that carried iteration 2 straight to APPROVE WITH ADVISORIES without burning a second fix cycle on an out-of-scope process gate.

## scaffold-20261031T024141-jay-flowers

Scaffold-appended AGENTS.md guidance sections that key idempotency on a heading marker alone silently no-op on repos carrying an organic same-named section while reporting "already configured" — evidenced 2026-10-30 by dewey's "## Sibling Repositories" org-repos table vs unbound-force's new permission-safety section (ensureAGENTSmdSiblingSection). The repo's own spec 030 (agents-md-guidance) already established the two-signal pattern for guidance injection: a primary heading match plus a semantic fallback phrase, with the block treated as present only when either matches. When adding ensure*-style append functions: (1) probe for a tool-specific content phrase (e.g., "acquire_sibling_evidence") or emit a distinct "heading present, content differs" action so operators can distinguish suppression from prior deployment; (2) check redundant delivery surfaces before setting severity — the sibling guidance also ships via the tool-owned canonical content pack (FA-005 in content.md), so the append collision degrades rather than defeats deployment; (3) reviewer move: grep sibling repos' AGENTS.md files for the heading name before approving a heading-only idempotency probe.

