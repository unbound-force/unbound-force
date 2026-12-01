---
tier: draft
compiled_at: 2026-12-01T21:14:20Z
compiled_by: dewey-distill-auto
sources:
  - issue-pr-traceability-20260929T220642-jay-flowers
  - issue-pr-traceability-20260929T220645-jay-flowers
  - commit-scope-discipline-20261011T023754-jay-flowers
  - commit-scope-20261012T140008-jay-flowers
  - commit-scope-20261012T145516-jay-flowers
  - commit-scope-bundling-20261012T145520-jay-flowers
  - commit-scope-review-20261012T151423-jay-flowers
  - commit-scope-review-patterns-20261012T151427-jay-flowers
  - issue-verification-20261015T135917-jay-flowers
  - change-management-20261019T125103-jay-flowers
  - change-management-20261019T182346-jay-flowers
  - change-management-20261019T182350-jay-flowers
  - change-management-20261019T192219-jay-flowers
  - change-management-20261019T204943-jay-flowers
  - change-management-20261020T000310-jay-flowers
  - address-feedback-20261026T215709-jay-flowers
  - change-management-20261104T142422-jay-flowers
  - change-records-20261031T195239-jay-flowers
  - change-records-20261031T195241-jay-flowers
  - changelog-accuracy-20261103T210015-jay-flowers
  - changelog-conventions-20261027T173240-jay-flowers
  - changelog-conventions-20261028T173422-jay-flowers
  - ci-integration-20261019T134427-jay-flowers
  - command-porting-20261028T202829-jay-flowers
  - commit-scope-20261025T185038-jay-flowers
  - commit-scope-20261027T132018-jay-flowers
  - config-migration-20261102T001503-jay-flowers
  - delegation-20261028T202836-jay-flowers
  - documentation-gate-20261028T231753-jay-flowers
  - gh-cli-20261102T194527-jay-flowers
  - issue-triage-20261101T215852-jay-flowers
  - issue-triage-20261101T215902-jay-flowers
  - issue-triage-20261101T222239-jay-flowers
  - issue-triage-20261101T222241-jay-flowers
  - issue-triage-20261101T225417-jay-flowers
  - issue-triage-20261102T001443-jay-flowers
  - issue-triage-20261102T003327-jay-flowers
  - issue-triage-20261102T003332-jay-flowers
  - issue-triage-20261102T003354-jay-flowers
  - issue-triage-20261102T003400-jay-flowers
  - issue-triage-20261102T004300-jay-flowers
  - issue-triage-20261102T011341-jay-flowers
  - issue-triage-20261102T013452-jay-flowers
  - issue-triage-20261102T014423-jay-flowers
  - issue-triage-20261102T021409-jay-flowers
  - issue-triage-20261102T023652-jay-flowers
  - issue-triage-20261102T023654-jay-flowers
  - issue-triage-20261102T024327-jay-flowers
  - issue-triage-20261102T031741-jay-flowers
  - issue-triage-20261102T032200-jay-flowers
  - issue-triage-20261102T041007-jay-flowers
  - issue-triage-20261102T041011-jay-flowers
  - issue-triage-20261102T041013-jay-flowers
  - issue-triage-20261102T041756-jay-flowers
  - issue-triage-20261102T044029-jay-flowers
topic: change-management
synthesis_model: gpt-6.2-sol
---

# Change Management

## Current State (November 2026)

### Commit scope, staging, and sequencing

- Commit only files directly related to the active spec or change (AGENTS.md Commit Scope rule). Never `git add -A` or `git add .` on feature branches — stage files explicitly by path.
- Dewey learnings produced during a change's workflow are directly related to that change and ship with the feature PR. Tooling scaffolds (`uf init` sync, convention-pack updates, command-directory renames, schema template updates) go on a separate branch (e.g. `chore/uf.init-sync`).
- Before `/uf.finale`, compare the learning vault for the change's working-date range with the PR's committed changed-file list. Stage relevant late arrivals by path, including learnings created after the last fix-loop head, and derive any learning count from the actual directory rather than the last review snapshot. PR #815's reviewed head carried 14 learnings while the working tree held 25 dated that day [commit-scope-20261025T185038-jay-flowers].
- Do not stage the vault wholesale. Compare learning timestamps with the change's `.openspec.yaml` creation date and check the bodies for earlier PR references. If older retrospective learnings are intentionally being flushed, disclose that in the PR description; otherwise ship them on a separate chore branch. On PR #841, five of the 15 staged learnings belonged to earlier PR #815 [commit-scope-20261027T132018-jay-flowers].
- Each logically independent change gets its own branch with its own justification. Unrelated bug fixes found mid-change, reverts of prior features, and spec amendments are separate concerns: bundling them invites scope-creep findings and blocks independent revert. A revert not traced to the active spec's tasks.md is a commit-scope violation regardless of functional relatedness.
- The full working-tree diff against upstream/main is reviewed as if it were a single commit; a branch with zero unique commits is not exempt from scope analysis.
- Scaffold drift tests (`TestEmbeddedAssets_MatchSource`) enforce byte-identical sync between canonical command/template files and their `internal/scaffold/assets` mirrors; every canonical edit MUST be mirrored within the same change.
- When a maintainer adopts pre-existing working-tree drift (e.g. a governance-gated pinned-dependency bump) into an in-flight spec change, the proposal must task commit sequencing explicitly: the spec-artifact commit excludes the adopted files (preserving the spec/implement phase boundary), and the gate-coupled lockstep set (manifest, scaffold mirrors, enforcement-test expectations, provenance testdata, AGENTS.md/README lines) lands as one atomic commit so no pushed commit leaves the pin-enforcement gate inconsistent (a manifest-vs-test-expectation mismatch fails `make check`).
- Commit the change's spec artifacts BEFORE adopted implementation commits — or rebase immediately while the branch is unpushed — so history preserves spec-before-implementation ordering. Repair is trivial pre-push (commit + rebase); unrecoverable once pushed.

### Artifact and checkbox reconciliation

- When work lands as a dedicated commit before tasks.md is authored or updated, reconcile the checklist against that commit's actual file set: grep tasks.md for unchecked items whose files appear in the commit's diff. Unchecked-but-complete markers are fail-closed drift (they block archive/resume gates) and reviewers must flag them.
- Tasks generated by tooling may reference external tools that do not exist in this repo (the openspec CLI's source lives elsewhere; it is invoked by `uf init` via `initSimpleTool`). Mark such tasks N/A and adapt them to what is implementable: `.openspec.yaml`, scaffold templates, and command files such as `uf.finale.md`.
- For parallel-worktree Forge subtasks, assign disjoint files. Workers commit in their own worktrees and the coordinator cherry-picks; workers do not update `tasks.md` checkboxes [changelog-conventions-20261027T173240-jay-flowers].

### SHA citation hygiene

- Commit SHAs written into governance artifacts (CHANGELOG entries, spec annotations, proposal/design text) go stale the moment the feature branch is rebased: re-picked commits leave every in-repo citation pointing at a reflog-only orphan that will not exist on the merged PR, breaking rollback paths documented against those SHAs.
- At `/uf.finale` — or immediately after any rebase, while the branch is unpushed — grep the change's governance artifacts for hex SHA patterns and verify each with `git rev-parse --verify <sha>^{commit}`. Prefer describing lockstep commits by purpose in living documents; keep exact SHAs in the PR body, which can still be edited.

### Fix loops and change-record accuracy

- Fix-loop iterations that adopt reviewer-requested refactors or doc corrections silently invalidate spec-artifact and CHANGELOG claims written against the base diff ("no existing X changes", "the only edit is Y", per-section enumerations). After every fix-loop commit, re-diff each enumerated claim against the cumulative base..head diff, and amend the unarchived OpenSpec delta (or add tasks) for any scope expansion before the next iteration or archive.
- A change's own factual claims must be true at merge (content pack FA-001). When reviewer feedback exposes a gap the CHANGELOG claims as covered, the spec-scope defense ("FR-NNN intentionally scoped the siblings to X") does not warrant deferral: either make the claim true by porting the already-shipped semantics — amending the unarchived delta so the port traces to spec — or correct the claim; deferring leaves a false changelog claim plus the gap.
- Close feedback against the **root cause**, not just the files named in each item. When `address-feedback` overlap notes identify siblings, fix them in one commit sweep and run the shared checks against the combined scope before marking either addressed. On PR #839, items 4 and 5 split one false unconditional `/uf.unleash` resume promise across eight sites: the command and mirror, the delta requirement and re-run scenario, design D4 and Goals, task 1.3, and proposal What Changes item 4. A passing mirror test alone would have left the predecessor delta asserting the wrong durable contract; check both mirror drift and spec-to-command consistency [address-feedback-20261026T215709-jay-flowers].
- Before submission and approval, verify PR-body and commit-message claims against the cumulative `base..head` diff. Search for identifying paths, flag names, or numeric ranges, then inspect the supporting hunk; changed-line review alone misses claims about absent work. If the work is missing, ship it if in scope or correct the record. If it moved to a separate chore branch, replace the claim with an explicit branch or PR cross-reference so release notes do not misattribute it. PR #890 claimed an asset-count range change from `[71-75]` to `[73-77]` for 78 assets, but the scaffold test had only the regression-test and `TestIsToolOwned` hunks, and neither `cmd/` nor the assets changed [change-records-20261031T195239-jay-flowers, change-records-20261031T195241-jay-flowers].
- For fixes already bundled into a spec-governed PR, compare the PR closes-list with the proposal's `Fixes` line and look for CHANGELOG entries without a `Spec`/`Fixes` tail. Repair the record under MP-009: add a What Changes bullet or bundled-fixes note per fix, a traceable `tasks.md` entry per fix, and the appropriate references on each CHANGELOG entry. This is a documentation repair, not a code change. PR #949 recorded #941, #945, and #943 but also shipped #946 (`dispatchSummaryLine` error suffix) and #942 (`uf.review-pr` self-authored verdict mapping) as standalone commits with spec-less entries [change-management-20261104T142422-jay-flowers].

### CHANGELOG conventions and evidence

- In `unbound-force`, place entries under `## Unreleased` in the appropriate `Added`, `Removed`, `Changed`, or `Fixed` subsection; insert new `Added` entries first, directly below the heading. Use `- <change-name>: <summary>` with the OpenSpec change ID, wrap at 70 characters with two-space continuation indentation, leave no blank lines between entries, use ASCII `--` for em dashes, and backtick code. End with a two-space-indented `(Spec: openspec/changes/<name>/)` reference, adding `Fixes: #NNN` when `.openspec.yaml` records an originating issue. Use a subject-only `docs(changelog): <imperative summary>` for changelog-only commits [changelog-conventions-20261027T173240-jay-flowers].
- When a spec pins an exact format by precedent, check the format against the **current change's metadata**, including originating, docs-gate, and website-sync issues. `port-uf-rebase-pr` copied the `Spec` and `Docs` format from `replicator-version-floor`, which had no originating issue; the port itself had `originating_issue: 851` and needed `Fixes: #851` [changelog-conventions-20261028T173422-jay-flowers].
- Measure DE-004 skill-size deltas with `git diff --numstat` against the actual baseline instead of copying predictions from the proposal or tasks. On PR #944, the predicted `589 → 598` (+9) became `+15/-5`, or `589 → 599` (+10) [changelog-accuracy-20261103T210015-jay-flowers].
- Refresh precise coverage and test counts after the final fix-loop verification, or state that the required floor cleared rather than pinning a figure. `derive-per-run-timeout` went from 95.27% statements / 88.1% branches to 95.35% / 88.23% after six test groups were added [documentation-gate-20261028T231753-jay-flowers].
- Make regression-protection claims checkable: name the test file and the behaviors it pins. The `rebase-upstream-before-push` entry's claims map directly to `.opencode/test/uf-finale.test.ts`: upstream preference, origin-only fallback, symbolic-ref fallback to `main`, offline `BASE_SYNC_FETCH`, `BASE_SYNC_COUNT`, and ahead/behind counts [issue-triage-20261102T001443-jay-flowers].

## Implementation and rollout patterns

### Port commands with their deployment and safety controls

- Before delegating work that needs an out-of-workspace source, copy it byte-identically into a workspace-local scratch directory such as `.local-sources/`, exclude it through `.git/info/exclude`, and tell the child to read only the staged copy. A delegated `read` outside the workspace hung rather than erroring on `port-uf-rebase-pr`. Before submission, verify no tracked scratch files, scratch blobs on refs, scratch commits, or scratch-path references in shipped artifacts [command-porting-20261028T202829-jay-flowers, delegation-20261028T202836-jay-flowers].
- Port to the canonical command shape: `uf.review-pr.md`-style frontmatter description, protect block, session-resume guard, argument validation before any tool call, phased execution, and guardrails. Use deterministic plugin tools under DE-001 (`git_fetch`, `git_rebase`, `git_rebase_abort`, `git_push_force_with_lease`) rather than restating shell choreography. Mirror the command byte-identically under `internal/scaffold/assets/opencode/commands/`, register it in `scaffold_test.go`'s `expectedAssetPaths`, and update the AGENTS.md command table and Project Structure count, `docs/usage.md`, `docs/architecture.md`, and the CHANGELOG with its spec and issue references. For the rebase port, force-push only with a lease and only to the PR head, fail closed on ambiguous conflicts, and never merge, approve, or close the PR [command-porting-20261028T202829-jay-flowers].

### Pin dependencies and verify changed interfaces end to end

- Pin a sibling repo's reusable GitHub Actions workflow to the full 40-character merge-commit SHA under Constitution Principle V, even if the publisher recommends a mutable release tag. In the consuming change's `design.md`, record the source PR, merge SHA, and verification run ID for CI-002 authoring-time evidence (e.g. `gaze-ai-report`, PR #300, merge SHA beginning `c133b118`, run `39239267809`). Use Dependabot's `github-actions` ecosystem to manage the `uses:` pin; when a tagged release contains the workflow, add a version comment without moving the pin [ci-integration-20261019T134427-jay-flowers].
- When a field keeps its shape but changes its wire vocabulary, enumerate all downstream comparisons and fixtures before freezing the consumer. In `fix-uf-finale-ci-poll-gh-schema`, keeping `{name, status, conclusion}` while sourcing `status` from `gh state` made uppercase `SUCCESS` trip the old `check.status !== "completed"` pending check. Verify command exit behavior at every affected call site as well: `gh pr checks` can exit 8 for pending or 1 for failing while still returning JSON on stdout [gh-cli-20261102T194527-jay-flowers].

### Plan configuration cutovers and scaffold rollouts

- In an org-wide default cutover tracker, specify pre-start gates (stable upstream plugin API, no open critical compatibility bugs, prior-phase dogfood complete), an all-at-once conversion rule per file (any new-shape field means the whole file is read in that shape), and rollback by revertible commits plus a time-limited security-fixes-only branch from the pre-cutover commit. OpenCode v2 Phase 5 (#807) specified a 90-day archival window. Explicitly restore security-relevant rules in the new schema, such as `external_directory: ask`, rather than assuming new defaults preserve the old posture [config-migration-20261102T001503-jay-flowers].
- If a migration motivates a replacement installer by pointing to an unpinned or unverified download, give the replacement an explicit pinning or integrity-verification acceptance criterion. Phase 2 issue #801 identified the existing unpinned `latest` installer but did not specify pinning for the opt-in v2 path [issue-triage-20261102T003354-jay-flowers].
- Treat cross-repo scaffold refreshes as coordination umbrellas, not meta-repo implementation dispatches. Enumerate remaining targets and route work to a PR in each target repo, where `uf init` output is reviewed and adapted. In the complytime sweep (#591), open defects involving org-specific content leaks (#526/#527/#530), schema/config mismatch (#528), and stale pre-`uf.*` references (#589) were rollout watch items, not duplicates or validity blockers. Prefer fixing the embedded source before refreshing to avoid repeating corrections across targets; if refreshing first, retain the review gate and check portability, command prefixes, schema/config alignment, and deliberate KEEP/DROP decisions for local customizations [issue-triage-20261102T041007-jay-flowers, issue-triage-20261102T041011-jay-flowers, issue-triage-20261102T041013-jay-flowers].
- Scaffolded text injections can silently stop matching when upstream regenerates files. Check `generatedBy` against the installed tool version, require an anchor-reconciliation plan, and consider splitting disjoint workstreams. On #713, an OpenSpec 1.2.0-to-1.14.1 gap exposed injection drift, and the instructions' hard-coded four-principle count was already stale against constitution v1.4.0's six. Avoid hard-coded ordinal counts in governance instructions; when fixing a drift-enforced instruction and its mirror, split the scaffold sync into its own tracked chore so docs-only work need not wait [issue-triage-20261102T024327-jay-flowers, issue-triage-20261102T021409-jay-flowers].
- When changing a file's deployment status, revise its self-description in the same increment. The `meta-prompt.md` pack from #888 described itself as repo-local, deferred determinism rules to `determinism.md`, and explicitly shipped no `-custom.md` companion. The #889 proposal to deploy it via `alwaysDeployedPacks` with a `meta-prompt-custom.md` template would reverse the first and third stances; check the header and Custom Rules section rather than silently leaving them behind [issue-triage-20261101T215852-jay-flowers].

## Issue triage and traceability

### Deferred scope and duplicate detection

- Anchor a deferred-scope issue in the parent acceptance criterion quoted verbatim, the PR that shipped the partial capability, and the design's recorded Non-Goals. Compare the follow-up acceptance criteria with **every** item the predecessor explicitly deferred to that issue; include omitted items or re-defer them with new tracking. For #889, `model-matrix-delegation` SC-FR-007 deferred both the meta-prompt pack and the classifier subagent, but the issue omitted the agent [issue-triage-20261101T222239-jay-flowers, issue-triage-20261101T215902-jay-flowers].
- Read the Non-Goals section for its named tracker even if keyword search returns no duplicates. If a review-era issue and a design-doc tracker cover the same deferral, reconcile them before scheduling: the design-named tracker is canonical; close the earlier one as a duplicate or retain its distinct remainder. That was the issue with #584 and the #869 harness-wiring tracker for acceptance criteria from #514/PR #582 [issue-triage-20261102T041756-jay-flowers, issue-triage-20261101T222239-jay-flowers].
- Extract optional work that needs a different spec tier or changes a protected gate value (coverage ratchet, CI enforcement, severity definition, threshold) into its own tracking issue. A note saying “needs its own spec” documents intent but does not keep implementers from executing an inline optional item. In #869, separate the unenforced 90.7% `internal/gate` coverage ratchet from FullSend wiring rather than treating the wiring issue itself as defective. Docs and website issue gates apply to the implementing PR for user-facing wiring, not to the tracker [issue-triage-20261101T222239-jay-flowers, issue-triage-20261101T222241-jay-flowers].
- A documented determinism trade-off is an objective enhancement when the source constitution check identifies the deferred steps and links the tracker, DE-001/Principle VI require those mechanical steps to become tested tools, current command/plugin and active-spec searches confirm the gap, and the tracker makes the Conflict Resolution deferral actionable under zero-waste. For #842, existing pause/block rendering did not establish a consumer-side extractor. Do not split a checklist whose items share the same trade-off, command, and integration point; add a DE-007 seam-verification task for each prose-to-tool increment covering registration, documented output shape, and round-trips [issue-triage-20261101T225417-jay-flowers].
- For maintainer-approved review-loop deferrals, record the trigger, exact follow-up action, evidence the work will use, and machine-checkable provenance. Issue #742 tied an epic-level website blog issue to closure of #716 and recorded ceremony, LOC and tool counts, constitution and design references, and curator-run and dispatch-correlation IDs so later content can be checked under FA-001/FA-004 [issue-triage-20261102T014423-jay-flowers].
- For an epic child, search by capability as well as proposed tool name, read the current command and plugin to identify the actual mechanism, and inspect both active and archived OpenSpec changes whose `.openspec.yaml` names the **parent epic**. Confirm task completion before assuming the work remains unimplemented. Issue #666 proposed `wait_for_ci` and `check_mergeability` in `uf-workflow`; `finale-token-reduction` delivered the capability as `uf_finale_ci_poll` in `uf-finale` while citing epic #659, leaving the child stale but open [issue-triage-20261102T032200-jay-flowers].

### Verify artifacts and substance, not just references

- Check the PR branch or indexed PR/review record before treating an empty working-tree glob as evidence of absence. While triaging #583 on an unrelated branch, the `uf-gate` spec, package, and command were absent locally but present in open PR #582 [issue-triage-20261102T044029-jay-flowers].
- Distinguish stale line numbers from incorrect load-bearing details. Relocate the prose by its substantive markers and note its new location; reject or clarify only if the substantive claim is wrong. Issue #667's original `uf.finale.md` range no longer identified PR-body assembly, but section 6 still matched the description. At spec time, enumerate full parity against the acceptance criteria and current prose, including inputs added since filing (`unleashSummary`, Known Issues, `templateSections`); reuse `uf_finale_pr_context`'s `templateSections` rather than having `generate_pr_body` read the template again [issue-triage-20261102T031741-jay-flowers].
- `gh issue list` paginates (~30 newest per page); verify referenced issues with `gh issue view <N> --json state` before flagging stale references (website issues #234/#262 were open despite being off page 1).

### Migration phase trackers

- For centrally filed migration trackers, resolve the actual target from the title's repository prefix, Goal, and umbrella reference, not the host repo or the phrase “this repo.” Under OpenCode v2 umbrella #797, #802 targets dewey and #803 targets gaze; #802's “No plugins in this repo” describes the target, not the meta repo hosting the issue. Placement alone is not grounds for NEEDS-CLARIFICATION where the target and done-when checks are objective [issue-triage-20261102T003327-jay-flowers].
- Compare sibling scope with the umbrella's phase list rather than demanding boilerplate parity. Gaze #803 verifies the same v1-shaped tree under both binaries and tracks compatibility failures upstream; replicator #804 additionally needs agent-kit dual emission because it scaffolds consumer files. The umbrella reference, migration label, explicit Phase 5 native-shape deferral (D1), and preassigned upstream failure ownership make these differing scopes verifiable [issue-triage-20261102T004300-jay-flowers].
- Keep causally linked implementation and verification work together when one done-when criterion binds it. Phase 2 #801 links the embedded-mirror pin, doctor recognition, provenance fixtures, dual-emission drift tests, and opt-in installer through `uf init` working on both runtimes. Confirm deliberate consolidation such as #714 workstream 3 against the umbrella checklist; split only what can ship and be verified independently [issue-triage-20261102T003400-jay-flowers].
- Apply documentation and content obligations to the phase that ships user-visible changes. Verification-only trackers such as dewey #802 require the same committed v1-shaped tree under both binaries and route failures upstream; they do not trigger local CHANGELOG/AGENTS/README edits, docs issues, or content work. Those obligations attach to conversion where applicable, and migration-wide blog coverage belongs at the umbrella level [issue-triage-20261102T003332-jay-flowers].

### Documentation trackers

- Map each docs checklist item to a requirement or scenario in the referenced spec delta. An item without an FR anchor is either out-of-scope content or a missing spec requirement worth raising. For example, #778's six checklist items map to FR-009 through FR-012 for vote- and severity-derived dispatch finalization; its website #316 counterpart is complementary, not a duplicate [issue-triage-20261102T011341-jay-flowers].
- Search the code **and** website repos for all open docs trackers for the change, and read their full comment threads. Compare actual tool and artifact scope, not keywords or document genre. If every section maps to existing scope, classify the request as duplicate and fold its audience, narrative, and prerequisites into the surviving tracker. The stranded-dispatch tutorial #767 was covered by code-repo #766 and website #313, with partial overlap in #808 [issue-triage-20261102T013452-jay-flowers, issue-triage-20261102T023652-jay-flowers].
- Update an open tracker rather than filing a competing issue when later changes alter the behavior it documents; corroborate the scope-update comment with an inline supersession note in the originating `tasks.md`. For #710, `fix-tui-git-output-leak` added envelope-only output, `uf_finale_stage`'s `{fileCount, files}` return, and silent `uf_finale_ci_poll` to the existing docs scope linked to website #306. Distinct increments such as #739 (`unleash` migration and summary) and #810 (`uf_finale_base_state`) remain siblings, not duplicates [issue-triage-20261102T023652-jay-flowers, issue-triage-20261102T023654-jay-flowers].

## History

- 2026-09-29 — traceability basics (issue-pr-traceability): openspec-generated tasks referencing external tools marked N/A and adapted to repo-local surfaces; byte-identical mirror sync for uf.finale.md and openspec templates established as a commit obligation.
- 2026-10-11/12 — commit-scope cluster from review-council cases: unrelated fixes on chore branches, reverts on their own `opsx/revert-*` branches, no bundling of feature + revert + spec amendment, working-tree diffs reviewed as single commits.
- 2026-10-15 — verification hygiene: `gh issue list` paginates (~30 newest per page); verify referenced issues with `gh issue view <N> --json state` before flagging stale references (website issues #234/#262 were open despite being off page 1).
- 2026-10-16/17 — PR 745 (unleash-deterministic-tools): five-round fix-loop review exercising the scope and staging rules in practice (retro-staged plugin files, in-session gate change ratified by a maintainer comment on the PR); previewed the claim-invalidation problems codified on PR 761.
- 2026-10-19 — pin-bump adoption sequence on fix-triage-issue-dispatch-docs: a maintainer-approved, governance-gated @opencode-ai/plugin 1.19.0 bump was adopted into the in-flight change and four failure modes surfaced in one day — untasked commit sequencing (design D7 deferred the question), lockstep commit 0868c22d landing while spec artifacts remained uncommitted (head_sha pointed at an implementation-only commit), task 3.4 unchecked despite shipped mirrors (flagged by four reviewers independently), and SHA citations orphaned when the rebase re-picked 0868c22d as c3b24ca6.
- 2026-10-19/20 — PR 761 (fix-triage-issue-dispatch-docs) feedback triage and fix loops produced the claim-accuracy rules: FA-001 enforcement (only triage-issue §2.3:283-302 carried transient/permanent/all-skip semantics while CHANGELOG lines 923-924 claimed four-command coverage; correct resolution was porting the semantics, not a follow-up), and fix-loop invalidation (the proposal's "only plugin-side edit" claim falsified by the readRunFiles extraction and assessmentFieldMarker hardening; per-section CHANGELOG claims failed for review-pr, which finalizes directly via finalize_review_dispatch in §5b and is single-mode per FR-005).
