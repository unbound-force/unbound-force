---
tier: draft
compiled_at: 2026-12-14T09:18:30Z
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
  - change-management-20261107T195702-jay-flowers
  - change-records-20261108T224027-jay-flowers
  - change-records-20261110T234804-jay-flowers
  - changelog-20261110T195026-jay-flowers
  - command-authoring-20261105T225113-jay-flowers
  - commit-scope-20261105T174843-jay-flowers
  - commit-scope-20261110T231527-jay-flowers
  - dewey-learnings-20261106T221456-jay-flowers
  - documentation-20261108T231646-jay-flowers
  - documentation-pipeline-20261107T161034-jay-flowers
  - feedback-triage-20261107T205047-jay-flowers
  - governance-20261110T224514-jay-flowers
  - instruction-lint-20261110T152123-jay-flowers
  - instruction-quality-20261110T212610-jay-flowers
  - instruction-quality-20261115T230229-jay-flowers
  - intent-drift-20261105T202310-jay-flowers
  - issue-triage-20261102T001509-jay-flowers
  - issue-triage-20261102T003336-jay-flowers
  - issue-triage-20261102T035139-jay-flowers
  - prose-to-tool-migration-20261109T202710-jay-flowers
  - resilience-20261108T171650-jay-flowers
  - retrospective-learnings-20261029T115032-jay-flowers
  - review-dispatch-20261106T201707-jay-flowers
  - review-dispatch-20261115T232709-jay-flowers
  - review-dispatch-20261130T184230-jay-flowers
  - review-process-20261104T142418-jay-flowers
  - review-thread-handoff-20261207T043452-jay-flowers
  - security-governance-20261110T234756-jay-flowers
  - spec-authoring-20261026T194942-jay-flowers
  - spec-authoring-20261028T214432-jay-flowers
  - spec-governance-20261105T151818-jay-flowers
  - supply-chain-20261106T144759-jay-flowers
  - uf-workflow-20261026T214131-jay-flowers
  - uf-workflow-20261031T195243-jay-flowers
  - workflow-governance-20261027T132012-jay-flowers
topic: change-management
synthesis_model: gpt-6.2-sol
---

# Change Management

## Current State (October 2026)

### Commit scope and staging

- Commit only files directly related to the active spec or change (AGENTS.md Commit Scope rule).
  Never `git add -A` or `git add .` on feature branches — stage files explicitly by path.
- Dewey learnings produced during a change's workflow are directly related to that change and ship
  with the feature PR. Tooling scaffolds (`uf init` sync, convention-pack updates, command-directory
  renames, schema template updates) go on a separate branch (e.g. `chore/uf.init-sync`).
- Each logically independent change gets its own branch with its own justification. Unrelated bug
  fixes found mid-change, reverts of prior features, and spec amendments are separate concerns:
  bundling them invites scope-creep findings and blocks independent revert. A revert not traced to
  the active spec's tasks.md is a commit-scope violation regardless of functional relatedness.
- The full working-tree diff against upstream/main is reviewed as if it were a single commit; a
  branch with zero unique commits is not exempt from scope analysis.
- Scaffold drift tests (TestEmbeddedAssets_MatchSource) enforce byte-identical sync between
  canonical command/template files and their internal/scaffold/assets mirrors; every canonical edit
  MUST be mirrored within the same change.
- Before `/uf.finale`, compare the learning directory for the change's working dates with the PR's committed file list, stage any missing in-scope files explicitly, and derive review-context counts from the directory rather than the last commit [commit-scope-20261025T185038-jay-flowers]. On PR #815, the reviewed diff contained 14 learning files while the working tree held 25 dated that day, including untracked files from between-iteration work and child reviews [commit-scope-20261025T185038-jay-flowers].
- Do not stage the whole vault as a shortcut: check each file's `created_at` or filename timestamp against the change's creation date in `.openspec.yaml`, and check the body for references to prior PRs [commit-scope-20261027T132018-jay-flowers]. On PR #841, five of the 15 staged learnings came from PR #815; disclose an intentional vault flush in the PR description or send prior-work learnings to a separate chore branch [commit-scope-20261027T132018-jay-flowers].
- For a bulk addition, start the provenance audit with the earliest-timestamped learning or session-note samples and pair the timestamp with the PR or change named in the body [commit-scope-20261105T174843-jay-flowers, workflow-governance-20261027T132012-jay-flowers]. On PR #949, this exposed entries about PR #920 and the #889 model-matrix deployment rather than the active consumer-bounds change; apply the same provenance check to unexplained lockfile or config syncs [commit-scope-20261105T174843-jay-flowers].
- If generated artifacts are left untracked for a periodic sweep, account for permanent loss from `git clean -fd`, worktree removal or rotation, and re-cloning, not just delivery latency [resilience-20261108T171650-jay-flowers]. An ignored sidecar on the same checkout is not a durable backup; sweep at workflow boundaries or warn against destructive operations while artifacts are pending [resilience-20261108T171650-jay-flowers].

### Adopting drift and commit sequencing

- When a maintainer adopts pre-existing working-tree drift (e.g. a governance-gated
  pinned-dependency bump) into an in-flight spec change, the proposal must task commit sequencing
  explicitly: the spec-artifact commit excludes the adopted files (preserving the spec/implement
  phase boundary), and the gate-coupled lockstep set (manifest, scaffold mirrors,
  enforcement-test expectations, provenance testdata, AGENTS.md/README lines) lands as one atomic
  commit so no pushed commit leaves the pin-enforcement gate inconsistent (a manifest-vs-test-
  expectation mismatch fails `make check`).
- Commit the change's spec artifacts BEFORE adopted implementation commits — or rebase immediately
  while the branch is unpushed — so history preserves spec-before-implementation ordering. Repair
  is trivial pre-push (commit + rebase); unrecoverable once pushed.
- After a rebase, match every remaining changed file to the active change's impact inventory: if the base absorbed a commit, move any leftover record-keeping to its own change record or chore branch before review [commit-scope-20261110T231527-jay-flowers]. On full-lesson-proposals, the override had landed on main, but the branch still carried a CHANGELOG entry, provenance-test assertions with no task or proposal Impact entry, and a rollback note referring to a commit the branch no longer carried [commit-scope-20261110T231527-jay-flowers].

### Artifact and checkbox reconciliation

- When work lands as a dedicated commit before tasks.md is authored or updated, reconcile the
  checklist against that commit's actual file set: grep tasks.md for unchecked items whose files
  appear in the commit's diff. Unchecked-but-complete markers are fail-closed drift (they block
  archive/resume gates) and reviewers must flag them.
- Tasks generated by tooling may reference external tools that do not exist in this repo (the
  openspec CLI's source lives elsewhere; it is invoked by `uf init` via initSimpleTool). Mark such
  tasks N/A and adapt them to what is implementable: .openspec.yaml, scaffold templates, and
  command files such as uf.finale.md.
- For parallel-worktree forge subtasks, give workers disjoint files and have them commit in their own worktrees; the coordinator cherry-picks their commits, and workers leave `tasks.md` checkboxes alone [changelog-conventions-20261027T173240-jay-flowers].
- When a review fix adds an executable or user-visible surface, update `tasks.md`, the design risk register or decision, and the documentation-issue scope in the same commit, even if the CHANGELOG and user docs are already current [change-management-20261107T195702-jay-flowers]. On PR #957, the daily transitive scan landed in `ci_scheduled.yml`, but task 4.4 still named only `ci_security.yml`, the design described push/PR-only coverage, and documentation issues #964/#382 were not extended [change-management-20261107T195702-jay-flowers].

### SHA citation hygiene

- Commit SHAs written into governance artifacts (CHANGELOG entries, spec annotations,
  proposal/design text) go stale the moment the feature branch is rebased: re-picked commits leave
  every in-repo citation pointing at a reflog-only orphan that will not exist on the merged PR,
  breaking rollback paths documented against those SHAs.
- At /uf.finale — or immediately after any rebase, while the branch is unpushed — grep the change's
  governance artifacts for hex SHA patterns and verify each with `git rev-parse --verify
  <sha>^{commit}`. Prefer describing lockstep commits by purpose in living documents; keep exact
  SHAs in the PR body, which can still be edited.
- Reusable GitHub Actions workflows are a distinct case: pin the sibling repo's workflow to its full 40-character merge SHA under Constitution Principle V, even if the publisher recommends a mutable release tag [ci-integration-20261019T134427-jay-flowers]. Record the source PR, merge SHA, and verification run in `design.md` so reviewers can verify CI-002 without API access; the gaze-ai-report example used PR #300, `c133b118...`, and run `39239267809` [ci-integration-20261019T134427-jay-flowers]. Manage these pins through Dependabot's `github-actions` ecosystem and, when a tagged release contains the workflow, add a version comment without moving the pin [ci-integration-20261019T134427-jay-flowers].
- When moving a reusable workflow or action pin, compare the referenced file's blob SHA at both commits using `git rev-parse <sha>:<path>` or the GitHub contents API; matching blobs prove the referenced definition is byte-identical regardless of intervening commits [supply-chain-20261106T144759-jay-flowers]. PR #972 used that proof when moving the Gaze workflow pin across 16 upstream commits to the v2.3.0 tag commit [supply-chain-20261106T144759-jay-flowers].

### Fix-loop claim invalidation

- Fix-loop iterations that adopt reviewer-requested refactors or doc corrections silently
  invalidate spec-artifact and CHANGELOG claims written against the base diff ("no existing X
  changes", "the only edit is Y", per-section enumerations). After every fix-loop commit, re-diff
  each enumerated claim against the cumulative base..head diff, and amend the unarchived OpenSpec
  delta (or add tasks) for any scope expansion before the next iteration or archive.
- A change's own factual claims must be true at merge (content pack FA-001). When reviewer
  feedback exposes a gap the CHANGELOG claims as covered, the spec-scope defense ("FR-NNN
  intentionally scoped the siblings to X") does not warrant deferral: either make the claim true
  by porting the already-shipped semantics — amending the unarchived delta so the port traces to
  spec — or correct the claim; deferring leaves a false changelog claim plus the gap.
- When dispatch overlap notes identify feedback items with the same root cause, resolve them in one commit sweep and run shared verification over the combined scope before marking either addressed [address-feedback-20261026T215709-jay-flowers]. On PR #839, items 4 and 5 split a false `/uf.unleash` resume claim across eight sites: the command and mirror, the delta's requirement and re-run scenario, design D4 and Goals, task 1.3, and proposal What Changes item 4 [address-feedback-20261026T215709-jay-flowers]. Passing `TestEmbeddedAssets_MatchSource` proves only that the two command copies agree; check spec-to-command consistency too, because later changes validate behavior against predecessor deltas and can inherit a contradiction left there [address-feedback-20261026T215709-jay-flowers].
- Before submission and approval, verify PR-body and commit-message claims against the cumulative base-to-head diff by searching for identifying paths, ranges, or flags; review limited to changed lines cannot catch claims about absent work [change-records-20261031T195239-jay-flowers, change-records-20261031T195241-jay-flowers]. PR #890 claimed an asset-count test correction from `[71-75]` to `[73-77]` for a 78-asset inventory, but there were no `cmd/` changes and neither of the two `scaffold_test.go` hunks made that correction [change-records-20261031T195239-jay-flowers, change-records-20261031T195241-jay-flowers]. Include missing work only if it belongs in the change; otherwise amend the record, and explicitly link to the branch or PR for work moved to a separate chore so release notes do not credit the wrong PR [change-records-20261031T195239-jay-flowers, change-records-20261031T195241-jay-flowers].
- Derive the PR change list from the committed diff's stat or numstat rather than session memory; commit any in-scope working-tree fix that a local green run depended on, or explicitly exclude it from the change record [uf-workflow-20261031T195243-jay-flowers]. In PR #890, `TestRunInit_FreshDir` actually asserted `[74-78]` at both base and head, with a comment deriving 79 assets [uf-workflow-20261031T195243-jay-flowers].
- Compare the PR's closes list with the proposal's Fixes line and the CHANGELOG's spec and issue references [change-management-20261104T142422-jay-flowers]. PR #949 recorded #941, #945, and #943 in the proposal but also shipped #946 and #942 with CHANGELOG entries lacking spec references [change-management-20261104T142422-jay-flowers]. For fixes already bundled into the change, close this record gap under MP-009 with a proposal bullet or bundled-fixes note, a task per fix, and the appropriate Spec/Fixes tail on each entry; reconciliation itself needs no code change [change-management-20261104T142422-jay-flowers].
- In the review driver, enumerate every closed issue against What Changes, the design decisions, the FR delta, `tasks.md`, and the CHANGELOG's Spec references [review-process-20261104T142418-jay-flowers]. Treat tool-output changes and review-verdict mappings as audit-trail obligations, not incidental edits; on PR #949, the relevant documentation task was already checked despite the missing references [review-process-20261104T142418-jay-flowers].
- If a fix round changes a governance field's meaning, reconcile the unarchived spec definition as well as the enforcement test and its comment, and check whether multiple feedback items can be resolved by one supersession annotation [feedback-triage-20261107T205047-jay-flowers]. On PR #948, items 2 and 8 converged on SC-FR-003 after a lock hash changed from a rollback target to a current-state anchor; claims that old values were absent had to distinguish the removed pre-bump hash from the retained pre-hardening hash [feedback-triage-20261107T205047-jay-flowers].
- Before replacing a shared mechanism, search active OpenSpec changes for the old text; if an unarchived sibling owns the contradicted requirement, update its delta or put a coordination note in both changes, and record the dependency in the new design so archive order cannot revive the contradiction [spec-governance-20261105T151818-jay-flowers]. A new MODIFIED delta cannot validate against requirement text that has not yet reached the canonical spec [spec-governance-20261105T151818-jay-flowers].
- Once a sibling delta is open for reconciliation, sweep the whole file for the replaced command, removed artifact filename, and renamed identifiers, including requirements, lockstep lists, migration plans, rollout, and adoption guidance [documentation-pipeline-20261107T161034-jay-flowers]. PR #957 corrected a lockstep enumeration but left a Migration Plan prescribing `npm ci` and claiming lockfile-based CI after the change switched to a lockless install [documentation-pipeline-20261107T161034-jay-flowers].

## Learning-to-deliverable reconciliation

- Before submission, compare each new retrospective learning's factual claims and referenced artifacts with the shipped command, mirror, spec, design, and CHANGELOG as applicable; a learning added after the checklist is complete still triggers this pass [spec-authoring-20261026T194942-jay-flowers, uf-workflow-20261026T214131-jay-flowers]. Correct the deliverable or correct or narrow the learning so both can be true [spec-authoring-20261026T194942-jay-flowers]. On update-run-pipeline-plan, the learnings recorded that delegated children could not surface question prompts and that pre-branch pauses saved no durable state, contradicting the shipped handling of human gates and resume [spec-authoring-20261026T194942-jay-flowers, uf-workflow-20261026T214131-jay-flowers].
- A learning is not a fix: in the next review round, check its prescribed correction against head, classify the defect as fixed or open, and raise a finding rather than an advisory if it remains [change-records-20261108T224027-jay-flowers, retrospective-learnings-20261029T115032-jay-flowers]. Apply an in-change correction before submission or record an explicit accepted deferral naming the debt and why it is not fixed now [spec-authoring-20261028T214432-jay-flowers]. PR #959 still had stale DE-004 counts and an unrecorded IL-043 severity rule after both defects were captured as learnings; the port-uf-rebase-pr retrospective likewise called for correcting format pins while the spec was mutable, but the artifacts still omitted `Fixes: #851` [change-records-20261108T224027-jay-flowers, spec-authoring-20261028T214432-jay-flowers].
- For imported learnings, check concrete examples inside conditional or hypothetical prose as carefully as direct assertions; a named local artifact can still assert branch-only state and need a Lineage note or branch attribution [dewey-learnings-20261106T221456-jay-flowers]. The coffee-lineage sweep missed an example describing the scaffolded manifest as derived without devDependencies, although the embedded manifest in the receiving repo was a byte copy [dewey-learnings-20261106T221456-jay-flowers].

## CHANGELOG conventions and evidence

- Under `## Unreleased`, use the applicable Added, Removed, Changed, or Fixed heading; insert new Added entries newest-first directly beneath `### Added` [changelog-conventions-20261027T173240-jay-flowers]. Start with `- <change-name>: <summary>` using the OpenSpec change ID, wrap at 70 characters with two-space continuation indentation, leave no blank line between entries, use ASCII `--` for em dashes, and put code in backticks [changelog-conventions-20261027T173240-jay-flowers]. End with `(Spec: openspec/changes/<name>/)` and include `Fixes: #NNN` when `.openspec.yaml` records an originating issue; for a changelog-only commit, use a subject-only `docs(changelog): <imperative summary>` [changelog-conventions-20261027T173240-jay-flowers].
- For user-facing changes, include the pre-merge documentation issue as a Docs reference in the parenthesized footer, with the website issue when applicable; complete prose does not excuse a missing Spec path under the documentation gate [documentation-20261108T231646-jay-flowers]. The stop-shipping-plugin-lock entry uses `(Spec: openspec/changes/stop-shipping-plugin-lock/, Docs: #964, unbound-force/website#382)` [documentation-20261108T231646-jay-flowers].
- When a spec pins a format by precedent, check each conditional field against the current change's own originating issue, docs-gate issue, and website-sync metadata [changelog-conventions-20261028T173422-jay-flowers]. The port-uf-rebase-pr spec copied Spec and Docs references from replicator-version-floor but omitted `Fixes: #851`: the precedent had no originating issue, while the port did [changelog-conventions-20261028T173422-jay-flowers].
- Measure DE-004 line deltas with `git numstat` against the verified baseline rather than copying spec-phase estimates [changelog-accuracy-20261103T210015-jay-flowers]. On PR #944, the predicted `589 -> 598 lines (+9)` for `.opencode/skills/pre-flight/SKILL.md` was repeated in the CHANGELOG, but the final diff was +15/-5, yielding 599 lines [changelog-accuracy-20261103T210015-jay-flowers].
- Refresh precise coverage and test counts at final verification after the fix loop, or record that the floor was cleared instead [documentation-gate-20261028T231753-jay-flowers]. The derive-per-run-timeout entry recorded 95.27% statement and 88.1% branch coverage, but six added test groups moved the final measurements to 95.35% and 88.23% [documentation-gate-20261028T231753-jay-flowers].
- Name the test file and the specific behaviors it pins so regression claims are easy to verify [issue-triage-20261102T001443-jay-flowers]. The rebase-upstream-before-push entry for #810 maps directly to tests in `.opencode/test/uf-finale.test.ts`: upstream preference, origin-only fallback, fallback to `main` on symbolic-ref failure, offline `BASE_SYNC_FETCH`, `BASE_SYNC_COUNT`, and ahead/behind counts [issue-triage-20261102T001443-jay-flowers].
- For a security-pin fix riding a feature branch, compare non-feature commits with the added CHANGELOG entries and search tracked files for the advisory ID; a feature-only documentation task can miss a rationale recorded only in a commit message [changelog-20261110T195026-jay-flowers]. If the pin still ships in the branch, add a concise entry naming the override, advisory, and updated pin surfaces, as needed for the effect@4.0.0-beta.103 override for GHSA-chp3-j5qr-2vfr when it was riding full-lesson-proposals [changelog-20261110T195026-jay-flowers].
- When a quick-tier security fix intentionally ships an interim prose procedure, the Constitution's Conflict Resolution rule still requires a written trade-off: close Principle V immediately, state that Principle VI tool extraction is deferred, and name the tracked extraction issue and its DE-007 seam layers [change-records-20261110T234804-jay-flowers, governance-20261110T224514-jay-flowers, security-governance-20261110T234756-jay-flowers]. The originating issue prescribing prose does not waive that obligation; PR #1024 closing #1011 lacked the trade-off and follow-up record, leaving a weaker interim form alongside the tool-routed approach in #1007 [security-governance-20261110T234756-jay-flowers, governance-20261110T224514-jay-flowers].

## Command ports and integration changes

- For a delegated port, copy the verified source into a workspace-local scratch directory such as `.local-sources/`, exclude it via `.git/info/exclude`, and tell the child to use only that copy; reads outside the workspace can hang rather than fail [command-porting-20261028T202829-jay-flowers, delegation-20261028T202836-jay-flowers]. Before opening the PR, verify that the scratch input left no tracked files, blobs on refs, commits, or shipped references [delegation-20261028T202836-jay-flowers].
- Follow the repo's command conventions: frontmatter, protect block, session-resume guard, argument validation before tool calls, phased execution, and explicit guardrails [command-porting-20261028T202829-jay-flowers]. The port for #851 replaced hand-written Git choreography with `git_fetch`, `git_rebase`, `git_rebase_abort`, and `git_push_force_with_lease` under DE-001; it preserved force-with-lease only on the PR head, fail-closed conflict handling, and the prohibition on merging, approving, or closing the PR [command-porting-20261028T202829-jay-flowers]. Mirror the command byte-identically into `internal/scaffold/assets/opencode/commands/`, register it in `scaffold_test.go`'s `expectedAssetPaths`, and update the AGENTS.md command table and count, usage and architecture docs, and CHANGELOG in the same change [command-porting-20261028T202829-jay-flowers].
- When adding an ordering or branch-keying invariant for a tool, grep its name and check every call site, including guard preambles, progress sections, TodoWrite resume text, phase steps, and the mirror [intent-drift-20261105T202310-jay-flowers]. PR #955 added the invariant in Progress Tracking and Section 1.2.1 but left an unconditional pre-checkout `get_progress` in the resume guard [intent-drift-20261105T202310-jay-flowers].
- Compare every load-bearing control recorded in a committed learning with the shipped command prose before approval [command-authoring-20261105T225113-jay-flowers]. PR #955 documented that the push remote must match the PR head repository, but the command checked only the ref name; a fork's branch name alone cannot establish repository identity [command-authoring-20261105T225113-jay-flowers].
- When extracting a procedure into a tool, find earlier learnings that name the extraction as their fix vehicle and compare their documented failure modes against the tool's actual gates, not just the prose it replaces [prose-to-tool-migration-20261109T202710-jay-flowers]. PR #1002 faithfully ported the prose gates but omitted the repository-identity check intended for #965 and did not record the remaining gap in the design risks [prose-to-tool-migration-20261109T202710-jay-flowers].
- When an existing field takes values from a new wire source, audit all consumer comparisons and fixtures before freezing the contract: preserving `{name, status, conclusion}` does not preserve the value vocabulary [gh-cli-20261102T194527-jay-flowers]. In the CI polling spec review, feeding `status: "SUCCESS"` into an unchanged comparison against `"completed"` marked green PRs as pending [gh-cli-20261102T194527-jay-flowers]. Apply verified CLI exit behavior at every affected call site: `gh pr checks` can exit 8 for pending or 1 for failing while still emitting JSON on stdout [gh-cli-20261102T194527-jay-flowers].
- When a tool's consent guard depends on the caller classifying a review author, do not populate the trusted classification from the author being evaluated [review-thread-handoff-20261207T043452-jay-flowers]. In PR #1402, allowlisting the prior review author bypassed the human-consent branch for resolvable threads, while an empty allowlist sent the automation account's threads through consent and broke replay for #1399 [review-thread-handoff-20261207T043452-jay-flowers]. Because GitHub reports both humans and the automation account as type User, the design needs a configured automation identity, a tool-level self-ownership rule, or explicit consent rather than a different allowlist value [review-thread-handoff-20261207T043452-jay-flowers].

## Review scope and dispatch evidence

- Before capturing an uncommitted code-review diff, stage the change's files explicitly by path and verify `total_files` against the intended set; `capture_review_diff` includes untracked and ignored files only within the feature directory [review-dispatch-20261130T184230-jay-flowers]. One 843-line review diff silently omitted two untracked Go files containing 727 lines of core implementation [review-dispatch-20261130T184230-jay-flowers].
- On a stacked branch, confirm which PR owns each artifact before flagging missing spec, CHANGELOG, or documentation coverage; a stale base can pull unmerged sibling files into the head diff [review-dispatch-20261106T201707-jay-flowers]. On PR #959, the diff included `divisor-linguist.md` from PR #958; use content searches or file-level globs, confirm the stack in the PR description or learnings, and read the closest predecessor's proposal and tasks rather than relying on branch-name spec discovery [review-dispatch-20261106T201707-jay-flowers].
- For review tiering, discount verified byte-identical mirror or generated-copy lines and size the substantive canonical change; this does not waive the sync check [issue-triage-20261102T035139-jay-flowers]. On PR #653, two scaffold syncs contributed 1083 of 1337 diff lines and inflated a roughly 20-meaningful-line change into a heavy review tier [issue-triage-20261102T035139-jay-flowers].
- Before issuing a path-scoped approval on the basis that no files are in scope, treat the supplied manifest as untrusted and corroborate it with `git diff --name-only <base_sha> <head_sha>` and the pre-flight instruction-lint row [instruction-quality-20261115T230229-jay-flowers]. On PR #1127, all three sources agreed that none of the 49 changed files matched the instruction-file path table [instruction-quality-20261115T230229-jay-flowers].
- A clean changed-mode instruction-lint run is PR evidence only if the checkout carries the PR head; the delta is relative to the merge base with local HEAD, so a base checkout can produce an empty `delta.files` and an unrelated checkout can produce misleading scope [instruction-lint-20261110T152123-jay-flowers, instruction-quality-20261110T212610-jay-flowers, review-dispatch-20261115T232709-jay-flowers]. Verify checkout and delta first; if head is absent, the delta is empty on a base checkout, or the run covered unrelated files, report the Step 1 evidence caveat rather than treating zero findings as a pass [instruction-lint-20261110T152123-jay-flowers, instruction-quality-20261110T212610-jay-flowers, review-dispatch-20261115T232709-jay-flowers]. Report the checkout mismatch as one LOW note and prefer the pre-flight's detached head/base comparison; do not switch branches in a shared review dispatch or manually reproduce the linter's checks [instruction-quality-20261110T212610-jay-flowers, instruction-lint-20261110T152123-jay-flowers, review-dispatch-20261115T232709-jay-flowers]. Where local tooling cannot see head, rely on recorded head-state lint evidence if available and use judgment review for substantive findings [review-dispatch-20261115T232709-jay-flowers, instruction-lint-20261110T152123-jay-flowers].

## Issue triage and deferral tracking

- Verify a deferred acceptance criterion against the parent story's verbatim criterion, the delivering PR, and the design's Non-Goals entry, as with #869, parent #514, and PR #582 [issue-triage-20261101T222239-jay-flowers]. Compare a follow-up's acceptance criteria with the predecessor spec's complete deferral list; #889 omitted the classifier agent even though SC-FR-007 deferred it alongside the meta-prompt pack, so add the omitted work or explicitly re-defer it with a new tracker [issue-triage-20261101T215902-jay-flowers]. If a review-era tracker and the design-named tracker diverge, treat the design-named one as canonical and close the earlier duplicate or retain only its distinct scope, as with #584 and #869 [issue-triage-20261102T041756-jay-flowers].
- Extract optional protected gate changes—coverage ratchets, CI enforcement, severity definitions, or thresholds—into separate tracked scope even when an inline note says they need their own spec [issue-triage-20261101T222239-jay-flowers, issue-triage-20261101T222241-jay-flowers]. The optional `internal/gate` coverage ratchet in #869 was documented at 90.7% but not enforced and did not belong in the harness wiring issue [issue-triage-20261101T222241-jay-flowers].
- For a deferred determinism trade-off such as #842, verify that the originating constitution check points back to the issue, that the named mechanical procedures fall under DE-001 and Constitution Principle VI, and that grepping the current producer and consumer code and checking active changes confirms the gap [issue-triage-20261101T225417-jay-flowers]. Treat verified behavior-preserving work as an objective enhancement and the tracked issue as the zero-waste resolution; keep one checklist if the items share a trade-off, command, and integration point, and require DE-007 seam checks for registration, output shape, and round trips on each extraction [issue-triage-20261101T225417-jay-flowers].
- A maintainer-approved review deferral should record its trigger, exact future action, verifiable evidence, and machine-checkable run and dispatch provenance [issue-triage-20261102T014423-jay-flowers]. For #742, that meant filing an epic-level website blog issue when #716 closed, with evidence such as ceremony reduction, tool and line counts, the constitution amendment and design decision, and the curator run and dispatch correlation IDs [issue-triage-20261102T014423-jay-flowers].
- Do not infer missing work from an empty glob on the current branch: #583 cited spec artifacts and a command present on open PR #582, not on the unrelated checkout [issue-triage-20261102T044029-jay-flowers]. For an epic child, search proposed names and inspect the current mechanism, then match active and archived `.openspec.yaml` originating issues to the parent epic and verify completed tasks [issue-triage-20261102T032200-jay-flowers]. Issue #666 was still open even though Phase 3 of #659 delivered its capability as `uf_finale_ci_poll` in a different plugin [issue-triage-20261102T032200-jay-flowers].
- Judge prose-to-tool proposals by substantive behavior, not stale line ranges: relocate accurate references and flag only load-bearing mismatches as blockers [issue-triage-20261102T031741-jay-flowers]. For #667, the PR-body assembly prose had moved; at spec time, enumerate full acceptance-criteria parity, including newer summary preferences, Known Issues, and template sections, and reuse `uf_finale_pr_context`'s `templateSections` instead of having the generator re-read the template [issue-triage-20261102T031741-jay-flowers].

## Documentation tracking and triage

- For deferred user-facing wiring, apply the same-repo docs issue and cross-repo website issue gates to the implementing PR, not the tracking issue [issue-triage-20261101T222239-jay-flowers]. For a merged spec-driven change, map each docs checklist item to a delta requirement or scenario; an unmapped item suggests either out-of-scope documentation or missing spec coverage [issue-triage-20261102T011341-jay-flowers]. The six items in #778 mapped to FR-009 through FR-012, and its website counterpart #316 was complementary, not a duplicate [issue-triage-20261102T011341-jay-flowers].
- Read all comments and compare enumerated behaviors, not shared keywords, before declaring a tracker stale or duplicate [issue-triage-20261102T023652-jay-flowers, issue-triage-20261102T023654-jay-flowers]. When behavior changes while a docs issue is open, update its scope in a comment and mark superseded behavior in the originating tasks rather than filing a competing tracker [issue-triage-20261102T023652-jay-flowers, issue-triage-20261102T023654-jay-flowers]. Issue #710 incorporated envelope-only output, the `uf_finale_stage` return shape, and silent `uf_finale_ci_poll`, with website #306 linked; #739 and #810 remained separate increments with distinct tool scope [issue-triage-20261102T023652-jay-flowers, issue-triage-20261102T023654-jay-flowers].
- Search open trackers in both the code and website repos and map each section of a new request to existing scope [issue-triage-20261102T013452-jay-flowers]. All five sections of the stranded-dispatch tutorial request #767 were covered by #766 and website #313, with partial overlap in #808; fold audience, prerequisites, and narrative requirements into the surviving tracker rather than treating genre alone as new content scope [issue-triage-20261102T013452-jay-flowers].

## Migration, governance, and scaffold rollouts

- Resolve centrally filed migration issues by their title's repo prefix, goal, and umbrella reference, not by the hosting repo or an ambiguous “this repo”: under #797, #802 targeted dewey and #803 targeted gaze [issue-triage-20261102T003327-jay-flowers]. Verify scope differences against the umbrella checklist: replicator #804 needed agent-kit dual emission, while gaze #803 called for verification under both binaries on the same committed config, with compatibility failures routed upstream and native conversion deferred to Phase 5 [issue-triage-20261102T004300-jay-flowers]. When a phase explicitly leaves the committed tree unchanged, attach documentation updates and tracking issues to the user-facing conversion, not the verification pass; migration-wide blog coverage belongs to the umbrella [issue-triage-20261102T003332-jay-flowers].
- For duplicate screening, compare the target repo named in the issue body and its umbrella relationship, not just the title keywords: the Phase 3 verification trackers #802, #803, #804, and #805 are parallel repo-specific work items, not duplicates of one another or of parent #797 [issue-triage-20261102T003336-jay-flowers].
- Keep migration work bundled when its pieces enable or verify one another and share a done-when test [issue-triage-20261102T003400-jay-flowers]. In #801, the pin, doctor check, provenance fixture, dual-emission drift tests, and opt-in installer shared a dual-runtime verification goal; the umbrella checklist confirmed that absorbing #714's workstream was deliberate consolidation [issue-triage-20261102T003400-jay-flowers]. If the issue cites an unpinned or unverified download as motivation, explicitly require pinning or integrity verification for the replacement path rather than assuming it: #801 named the unpinned opencode install as its motivation, yet left unspecified whether its proposed opt-in v2 installer pins a version [issue-triage-20261102T003354-jay-flowers].
- Put cutover safeguards in the tracker: require upstream API stability, no open critical compatibility bugs, and prior-phase dogfooding; treat any file using a new-shape field as wholly new-shape; and map rollback to revertible commits plus a pre-cutover, security-fixes-only branch with a defined archival window [config-migration-20261102T001503-jay-flowers]. The #807 plan used a 90-day window; explicitly carry forward security-relevant ask rules such as `external_directory` rather than assuming new defaults preserve the old posture [config-migration-20261102T001503-jay-flowers].
- Split time-deferred cleanup from immediate cutover work and make the trigger conditions the cleanup issue's acceptance criteria, including the elapsed support window and a named method for verifying zero remaining consumers [issue-triage-20261102T001509-jay-flowers]. This lets #807's cutover close without orphaning support-branch archival or legacy server removal [issue-triage-20261102T001509-jay-flowers].
- When changing a governance file's distribution, check its header and Custom Rules notes and update reversed design statements in the same increment [issue-triage-20261101T215852-jay-flowers]. Issue #889 proposed deploying the #888 meta-prompt pack and a custom companion despite the pack describing itself as repo-local with no companion; the pack separately deferred determinism rules to `determinism.md` [issue-triage-20261101T215852-jay-flowers].
- Avoid hard-coded constitution principle counts; when stale instruction text is mirrored into scaffold assets, split the synchronized correction into a dedicated chore issue rather than blocking docs-only work [issue-triage-20261102T021409-jay-flowers]. For generated assets, compare the `generatedBy` marker with the installed tool, require an anchor-reconciliation plan, and consider splitting workstreams in disjoint subsystems [issue-triage-20261102T024327-jay-flowers]. Issue #713 exposed silently missed post-init text injections across the OpenSpec 1.2.0-to-1.14.1 gap and fix instructions already stale against the six-principle v1.4.0 constitution [issue-triage-20261102T024327-jay-flowers].
- Treat a meta-repo scaffold refresh such as #591 as a valid coordination umbrella: enumerate remaining targets and route execution to per-repo issues or PRs, not a code-agent PR against the meta repo [issue-triage-20261102T041007-jay-flowers, issue-triage-20261102T041013-jay-flowers]. Known source defects are rollout dependencies, not duplicate trackers; fix them before refreshing when practical because `uf init` propagates embedded content and otherwise creates repeated correction or a second pass [issue-triage-20261102T041007-jay-flowers, issue-triage-20261102T041011-jay-flowers]. Keep human review-and-adapt on every target PR to check for org-specific leakage, current `uf.*` prefixes, schema/config alignment, and deliberate retention or removal of local customizations [issue-triage-20261102T041007-jay-flowers, issue-triage-20261102T041013-jay-flowers].

## History

- 2026-09-29 — traceability basics (issue-pr-traceability): openspec-generated tasks referencing
  external tools marked N/A and adapted to repo-local surfaces; byte-identical mirror sync for
  uf.finale.md and openspec templates established as a commit obligation.
- 2026-10-11/12 — commit-scope cluster from review-council cases: unrelated fixes on chore
  branches, reverts on their own `opsx/revert-*` branches, no bundling of feature + revert + spec
  amendment, working-tree diffs reviewed as single commits.
- 2026-10-15 — verification hygiene: `gh issue list` paginates (~30 newest per page); verify
  referenced issues with `gh issue view <N> --json state` before flagging stale references
  (website issues #234/#262 were open despite being off page 1).
- 2026-10-16/17 — PR 745 (unleash-deterministic-tools): five-round fix-loop review exercising the
  scope and staging rules in practice (retro-staged plugin files, in-session gate change ratified
  by a maintainer comment on the PR); previewed the claim-invalidation problems codified on PR 761.
- 2026-10-19 — pin-bump adoption sequence on fix-triage-issue-dispatch-docs: a maintainer-approved,
  governance-gated @opencode-ai/plugin 1.19.0 bump was adopted into the in-flight change and four
  failure modes surfaced in one day — untasked commit sequencing (design D7 deferred the
  question), lockstep commit 0868c22d landing while spec artifacts remained uncommitted (head_sha
  pointed at an implementation-only commit), task 3.4 unchecked despite shipped mirrors (flagged
  by four reviewers independently), and SHA citations orphaned when the rebase re-picked 0868c22d
  as c3b24ca6.
- 2026-10-19/20 — PR 761 (fix-triage-issue-dispatch-docs) feedback triage and fix loops produced
  the claim-accuracy rules: FA-001 enforcement (only triage-issue §2.3:283-302 carried
  transient/permanent/all-skip semantics while CHANGELOG lines 923-924 claimed four-command
  coverage; correct resolution was porting the semantics, not a follow-up), and fix-loop
  invalidation (the proposal's "only plugin-side edit" claim falsified by the readRunFiles
  extraction and assessmentFieldMarker hardening; per-section CHANGELOG claims failed for
  review-pr, which finalizes directly via finalize_review_dispatch in §5b and is single-mode per
  FR-005).

## Open Conflicts

- **Quick-tier trade-off record location:** One account requires the CHANGELOG entry itself to carry the justification and bound extraction follow-up because a quick-tier branch has no spec or plan [change-records-20261110T234804-jay-flowers]. Another accepts either the CHANGELOG entry or the PR body, provided the record names the trade-off and follow-up issue [governance-20261110T224514-jay-flowers].
