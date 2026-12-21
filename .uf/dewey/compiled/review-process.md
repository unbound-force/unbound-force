---
topic: review-process
tier: draft
compiled_at: 2026-12-21T09:31:33Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - review-process-20261027T182841-jay-flowers
  - review-process-20261030T140016-jay-flowers
  - review-process-20261105T160435-jay-flowers
  - review-process-20261109T135506-jay-flowers
  - determinism-20261207T001238-jay-flowers
  - feedback-triage-20261107T170616-jay-flowers
  - feedback-triage-20261107T170618-jay-flowers
  - issue-triage-20261102T011432-jay-flowers
  - issue-triage-20261102T011834-jay-flowers
  - issue-triage-20261102T011835-jay-flowers
  - issue-triage-20261102T011838-jay-flowers
  - issue-triage-20261102T014418-jay-flowers
  - issue-triage-20261102T033601-jay-flowers
  - issue-triage-20261102T033626-jay-flowers
  - learning-harvest-20261105T222249-jay-flowers
  - learnings-harvest-20261105T222253-jay-flowers
  - review-dispatch-20261116T093551-jay-flowers
  - review-dispatch-20261128T174510-jay-flowers
  - review-dispatch-20261217T160609-jay-flowers
  - review-fix-sweep-20261102T230747-jay-flowers
  - review-methodology-20261107T160200-jay-flowers
  - review-process-20261107T162513-jay-flowers
  - review-tooling-20261030T010348-jay-flowers
  - review-verification-20261105T225119-jay-flowers
  - review-workflow-20261110T230604-jay-flowers
  - review-dispatch-20261219T220218-jay-flowers
  - review-dispatch-20261219T233605-jay-flowers
  - review-dispatch-20261220T014727-jay-flowers
---

# review-process

## Verify which revision you’re reviewing

Before using local file reads or grep to verify feedback on an unmerged PR, confirm that the checked-out commit matches the PR head; inspect `.git/HEAD` and check for artifacts introduced by the PR as a sanity check. [review-process-20261105T160435-jay-flowers, review-process-20261109T135506-jay-flowers] If the checkout is at the base ref, a missing new file or a match for a removed value describes the base, not the proposed change; verify the change against the caller-provided diff and parent-verified facts instead. [review-process-20261105T160435-jay-flowers, review-process-20261109T135506-jay-flowers]

In PR #949, the local checkout lacked both `.opencode/test/read-dispatch-artifact.test.ts` and the reader registration added by the PR; the complete `read_diff_chunk` results, one chunk per file, were authoritative. [review-process-20261105T160435-jay-flowers] In PR #972, the Divisor checkout was on `refs/heads/main`, while diff head `b702d429` carried the repin; grep for the removed SHA `8bdfb59` matched only the base-state workflow and pre-existing untracked Dewey learnings, not evidence that the fix was missing. [review-process-20261109T135506-jay-flowers]

Check grep and glob results against the diff or PR head before citing them as head-state evidence; in PR #948, grep returned legacy-path text and base line numbers from `.opencode/test/unleash-delegate.test.ts`, but the diff rewrote those exact lines. [review-methodology-20261107T160200-jay-flowers] A base checkout can still be authoritative for a different question: when a docs-only PR describes behavior that has already merged, use the diff for the proposed documentation and the base tree’s tool source or schema README to verify its accuracy. [review-workflow-20261110T230604-jay-flowers]

In a dispatched review, if the merge base equals HEAD and a known-changed file still contains base text, empty `instruction-lint --base <base> --changed` and `tool-inventory --seams --base <base>` results mean the tools cannot see the head, not that the PR has no instruction changes or tool seams. [review-dispatch-20261116T093551-jay-flowers, review-dispatch-20261128T174510-jay-flowers] In PR #1240, preflight ran in a separate head worktree at `c1bfbed`, but the reviewer was on base `444cb92`, where grep still found old workflows and scripts that the PR deleted. [review-dispatch-20261128T174510-jay-flowers] Use the caller’s diff manifest to reconstruct the changed instruction text against the base if the `.uf/review-head` worktree is no longer available, and disclose the mismatch in the review summary. [review-dispatch-20261116T093551-jay-flowers, review-dispatch-20261128T174510-jay-flowers] For DE-007, read the changed tests to see whether they reference each changed tool by layer; for DE-004, use the base-state linter output to corroborate base-side numbers. [review-dispatch-20261116T093551-jay-flowers] Do not check out the head from a child session, because sibling reviewers may share the working tree. [review-dispatch-20261116T093551-jay-flowers]

## Check committed artifacts in uncommitted-local reviews

An uncommitted-local diff omits artifacts already committed on the feature branch, but the working tree contains both HEAD and uncommitted changes. [review-process-20261027T182841-jay-flowers] Read the working-tree file before either flagging a required documentation artifact as missing or accepting a review-context assertion that it exists. [review-process-20261027T182841-jay-flowers] In the replicator-version-floor review, the required entry was committed in HEAD `4b3d0fe0` and absent from the uncommitted-local diff; reading `CHANGELOG.md` lines 9–32 confirmed it was present and prevented a false finding. [review-process-20261027T182841-jay-flowers]

Uncommitted-local diff capture also excludes untracked files outside the feature directory; stage a new test file outside that directory with `git add` before recapturing the diff, then verify that the file appears in the diff manifest. [review-dispatch-20261220T014727-jay-flowers]

## Fix defects rather than just documenting them

Treat a review-council advisory recorded in a Dewey learning as known but unresolved unless the PR also fixes the defect. [review-process-20261030T140016-jay-flowers] In PR #874, the `TMPDIR` restore and the extraction of a helper into the shared test harness created in that PR were recorded in `.uf/dewey/learnings` but shipped unfixed, so a follow-up review raised them again as MEDIUM findings. [review-process-20261030T140016-jay-flowers] When the fix is smaller than the learning that records it, apply the fix in the same PR and keep the learning focused on the transferable insight. [review-process-20261030T140016-jay-flowers]

Before closing a council iteration, compare each newly harvested learning’s prescriptive clauses with the checks that actually shipped: a learning can preserve a finding that never made the consolidated list, since children cannot submit findings after consolidation. [review-verification-20261105T225119-jay-flowers] In PR #955, iteration 1 shipped the `HEAD_MERGE_REF` cross-check, but only the harvested learning called for verifying that `HEAD_REMOTE` resolved to the PR’s head repository; that missing check survived to iteration 3. [review-verification-20261105T225119-jay-flowers]

Before reporting a fix to a re-review council, verify its observable effect: execute the action, capture the verification output, and only then mark the checklist item complete and claim the fix in the review context. [review-dispatch-20261220T014727-jay-flowers] In the second `review-matrix-source-of-truth` code-review iteration, the context claimed that tracking issue #1631 had received the docs label, but the labeling command had never run; the curator checked with `gh issue view`, found no labels, and raised the advisory again. [review-dispatch-20261220T014727-jay-flowers]

## Sweep all affected artifacts after a review fix

When a review fix changes behavior, wording, or scope, grep the change directory for the superseded phrase or pattern and update every affected artifact in the same pass: implementation, spec deltas, regression tests, CHANGELOG, design decisions, proposal bullets, and tasks. [review-fix-sweep-20261102T230747-jay-flowers, review-tooling-20261030T010348-jay-flowers] On `opsx/fix-uf-finale-ci-poll-gh-schema`, the implementation, FCP-FR-002 spec delta, test, and CHANGELOG all reflected the tightened PR-not-found stderr match, but `design.md` D5 and `proposal.md` item 5 still described the loose match; all four second-round reviewers flagged the contradiction despite the regression test bounding the practical risk. [review-fix-sweep-20261102T230747-jay-flowers] In `extend-fetch-pr-review-context`, fixing the blog-decline wording in task 5.1 left the proposal’s Content pipeline bullet and task 5.3’s fixed file-list scope unchanged, so the follow-up review found the same defect again. [review-tooling-20261030T010348-jay-flowers]

When a change reverses planner behavior, treat the planner’s instruction file as a behavior contract and diff it before the spec claims “no instruction or command prose changes.” [review-dispatch-20261219T220218-jay-flowers] In the `review-matrix-source-of-truth` spec review, a membership gate that skipped agents outside the matrix contradicted three decision points in `.opencode/skills/dispatch-advisor/SKILL.md`: Plan Contract promised one host-model run for agents absent from both explicit and advisor configuration, Full Panel included every discovered review-capable persona, and Fail Closed returned INCONCLUSIVE for an unknown discovered agent. [review-dispatch-20261219T220218-jay-flowers] Include the skill’s scaffold mirror under `internal/scaffold/assets/opencode/skills/` in the change’s mirror-sync task list. [review-dispatch-20261219T220218-jay-flowers]

## Split composite feedback by remedy and workflow tier

Give each remedy its own disposition rather than forcing one verdict on a composite comment. [feedback-triage-20261107T170616-jay-flowers, feedback-triage-20261107T170618-jay-flowers, review-process-20261107T162513-jay-flowers] In PR #957 item 4, accept the drift guard for the Makefile `PLUGIN_TEST_NPM` pin and its `ci_security.yml` `osv_plugin_transitive` twin: a comment linking the two cannot fail on a one-sided bump, but a `findProjectRoot`-based parity test following `TestEmbeddedAssets_MatchSource` can, and single-sourcing the CI step through the Makefile variable avoids duplication altogether. [feedback-triage-20261107T170616-jay-flowers, feedback-triage-20261107T170618-jay-flowers] Leave recording `npm@11.6.2` `dist.integrity` to the author under accepted-risk class A7; if adopted, prefer an enforced record or include the resolution command and an explicit re-resolution requirement on bumps rather than leaving a bare hash that can silently go stale. [feedback-triage-20261107T170616-jay-flowers, feedback-triage-20261107T170618-jay-flowers]

When feedback asks for both an in-PR content repair and a preventive CI gate, land the docs-only repair in the current PR and route the gate to a tracked, spec-governed follow-up that references the review; `AGENTS.md` requires a spec for CI changes, and commit scope rules keep them out of a docs chore branch. [review-process-20261107T162513-jay-flowers] The learning truncation recurred from PR #949 to PR #968 after `cd603598` repaired the sentences without shipping a gate. [review-process-20261107T162513-jay-flowers] Check that the literal remedy is feasible before planning it: re-exporting is not an option when the source sessions and dispatch artifacts are available only on the authoring machine. [review-process-20261107T162513-jay-flowers]

When the `/uf.unleash` code-review council consolidates to CHANGES_REQUESTED, sort findings by the kind of work each fix requires before acting. [review-dispatch-20261219T233605-jay-flowers] For curation actions such as filing a docs-tracking issue, the parent must obtain explicit human approval through the question tool and perform the action itself, never delegating it to a child. [review-dispatch-20261219T233605-jay-flowers] Delegate code fixes to the implementer by prompt only, with no checkpoint or human decision. [review-dispatch-20261219T233605-jay-flowers] In the `uf-init-update-divisor-personas` run, the parent addressed the HIGH docs-tracking gap by filing `unbound-force/unbound-force#1623` after approval, while the implementer handled the two LOW fixes: subtest restructuring and a `--divisor-mode` coverage gap. [review-dispatch-20261219T233605-jay-flowers] Routing each finding to the appropriate owner brought the council to APPROVE WITH ADVISORIES after one fix-loop iteration. [review-dispatch-20261219T233605-jay-flowers]

## Validate harvested learnings before committing

Read each harvested `.uf/dewey/learnings/*.md` body before committing and confirm it ends in a complete sentence; terminal punctuation is a quick check, but a mid-word ending calls for recovery from the source proposal in the dispatch artifact or manual completion if the original is unavailable. [learning-harvest-20261105T222249-jay-flowers, learnings-harvest-20261105T222253-jay-flowers] In PR #955 commit `64457c88`, five of six first-iteration council learnings ended mid-word, while all 30 feedback-assessment learnings were complete; the defect was concentrated in the child-proposal harvest batch, and no gate checked completeness. [learning-harvest-20261105T222249-jay-flowers, learnings-harvest-20261105T222253-jay-flowers]

## Use mechanism and current-state evidence in issue triage

Compare duplicate candidates by what they constrain or deliver, not by topic keywords. [issue-triage-20261102T011432-jay-flowers, issue-triage-20261102T014418-jay-flowers] For review-dispatch context exhaustion, manifest-based on-demand diffs in issue #880 (RD-FR-032) bound the diff channel, per-run prompt and sibling-evidence trimming in issue #770 bounds assembly volume, and usage-aware skipping through `budget_usd` or token budgets bounds execution cost; these are complementary remedies. [issue-triage-20261102T011432-jay-flowers] For a deferred follow-up, corroborate the parent incident, the deferring change’s Non-Goals entry, and the shipped prerequisite; in review-dispatch recovery, repository evidence included D6 usage reporting in `dispatch_status` and `consolidate_dispatch`, the `budget_skipped` run status, and the Non-Goals entry in `fix-review-dispatch-recovery`. [issue-triage-20261102T011432-jay-flowers]

Treat council follow-ups with a curator run ID, dispatch artifact correlation ID, original severity, and explicit maintainer deferral trigger as enhancement trackers rather than questions or opinions. [issue-triage-20261102T014418-jay-flowers] Confirm the referenced epic or change with a Dewey search over `openspec/changes/` and the issue index, verify the cited evidence in the repository, and distinguish individual feature documentation issues from an epic-level blog-post tracker. [issue-triage-20261102T014418-jay-flowers] Curator run and correlation IDs in these records are internal references, not secrets, and need not be redacted in triage output. [issue-triage-20261102T014418-jay-flowers]

Before scheduling a bug fix, search subsystem learnings and compare their timestamps against the filing date, then grep the current tree for the requested behavior, flags, gate comments, or test titles. [issue-triage-20261102T011834-jay-flowers, issue-triage-20261102T011835-jay-flowers, issue-triage-20261102T011838-jay-flowers] For issue #771, a learning captured roughly 17 hours after filing described the `outcome.persisted` verification in `redispatch_failed_runs`; the current-tree check confirmed PR #776 had landed the persistence gate, prior-file restore on failure, write-temp-then-rename in `executeDispatchRun`, and the regression test in `dispatch-recovery.test.ts`, in both the active plugin and its byte-identical scaffold twin. [issue-triage-20261102T011834-jay-flowers, issue-triage-20261102T011835-jay-flowers, issue-triage-20261102T011838-jay-flowers] The fixing change can cite only the parent issue—as the code comments cited #751—so check whether the PR’s closing keywords actually included the follow-up; an accurate report remains VALID even after the fix lands, and the correct action is to close it as completed with a link to the fixing PR. [issue-triage-20261102T011838-jay-flowers]

For architecture and refactor issues, reread the cited files at current HEAD, compare any pinned line counts, grep for the old mechanism, check whether existing skills, agents, or tools already serve the proposed role, and confirm the acceptance criteria are still executable. [issue-triage-20261102T033601-jay-flowers, issue-triage-20261102T033626-jay-flowers] Check resolution provenance in Dewey, change directories, and compiled pages, as well as later governance that might disallow the proposed mechanism, such as Constitution Principle VI and DE-005 for judgment-free driver agents. [issue-triage-20261102T033601-jay-flowers] Issue #658 accurately described the child driver at filing, but `unleash-direct-review-dispatch` at `877d5e7` eliminated that session through direct parent dispatch; issue #662 proposed extracting a `Task` prompt that later disappeared when `uf.review-pr.md` moved to named skills and Divisor council fan-out. [issue-triage-20261102T033601-jay-flowers, issue-triage-20261102T033626-jay-flowers] Close such reports as superseded, citing the resolving change and commit when verified, rather than calling the filing invalid or adding an agent that would have no caller. [issue-triage-20261102T033601-jay-flowers, issue-triage-20261102T033626-jay-flowers]

## Put deterministic review steps behind intent-level tools

Treat command prose that calls its own step a “deterministic chain — no judgment prose” or says “collect candidates deterministically (no judgment prose)” as a strong DE-005/DE-001 signal: by the twice-test, the work belongs in a tool rather than a sequence of agent calls. [determinism-20261207T001238-jay-flowers] For PR 1402’s review-thread handoff, `uf.review-pr.md` §3.12 items 4–5 and §5a prescribed a separate `gh api user` step solely to feed `authenticated_user` into the next call; feedback triage confirmed the CRITICAL DE-005 finding. [determinism-20261207T001238-jay-flowers] Use one registered intent-level tool that takes only judgment outputs such as accepted comment IDs and prior review author, derives the authenticated login through its own gh executor, owns the ordering, and renders the prescribed summary line; `post_feedback_replies` is the shipped sibling precedent. [determinism-20261207T001238-jay-flowers]

## Verify review-thread ownership against the GraphQL schema

GitHub’s `PullRequestReviewThread` has no `author` field, so selecting it fails the entire `reviewThreads` query; in issue #1575, this caused the fetch in `.opencode/lib/review-threads.ts` to fail closed, disabling resolution on `/uf.review-pr` re-reviews and leaving the global count at `Unresolved threads (all): unknown`. [review-dispatch-20261217T160609-jay-flowers] Select `author { login }` on the `PullRequestComment` nodes inside the comments connection and derive ownership from `comments.nodes[0].author.login`, never a later commenter. [review-dispatch-20261217T160609-jay-flowers] If the thread has no comments or the first comment’s author is missing, use an empty login so the consent check fails closed and the thread stays open; preserve these semantics in queries used by `find_backstop_candidates` and `resolve_accepted_review_threads`. [review-dispatch-20261217T160609-jay-flowers]
