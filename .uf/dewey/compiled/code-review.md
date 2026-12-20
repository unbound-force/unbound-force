---
topic: code-review
tier: draft
compiled_at: 2026-12-20T20:15:42Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - code-review-20261103T211847-jay-flowers
  - code-review-20261103T211848-jay-flowers
  - code-review-20261110T202829-jay-flowers
  - code-duplication-20261106T182504-jay-flowers
  - determinism-20261115T232703-jay-flowers
  - determinism-20261116T024639-jay-flowers
  - determinism-20261118T200805-jay-flowers
  - determinism-20261207T004851-jay-flowers
  - determinism-20261207T174348-jay-flowers
  - determinism-20261216T185434-jay-flowers
  - determinism-review-20261116T022511-jay-flowers
  - issue-triage-20261102T003356-jay-flowers
  - issue-triage-20261102T004304-jay-flowers
  - issue-triage-20261102T011856-jay-flowers
  - issue-triage-20261102T015035-jay-flowers
  - issue-triage-20261102T015037-jay-flowers
  - review-dispatch-20261207T132753-jay-flowers
  - review-dispatch-20261208T133531-jay-flowers
  - review-dispatch-20261210T200245-jay-flowers
  - review-dispatch-20261211T210610-jay-flowers
  - review-dispatch-20261215T200612-jay-flowers
  - review-dispatch-20261216T185231-jay-flowers
---

# code-review

## Verify scaffold and registry mirrors from diff headers

In manifest-delivered reviews, compare the canonical file’s `index <old>..<new>` line with the mirror’s before retrieving both full diffs. [code-review-20261103T211847-jay-flowers, code-review-20261103T211848-jay-flowers] Git blob hashes are content hashes, so matching old hashes and matching new hashes establish byte-for-byte identity before and after the change. [code-review-20261103T211847-jay-flowers, code-review-20261103T211848-jay-flowers]

This check is useful in unbound-force, where `.opencode/` files are shipped twice, with copies under `internal/scaffold/assets/`, and `schemas/` files are shipped three ways. [code-review-20261103T211847-jay-flowers] The check was verified on PR #949 for `.opencode/plugins/review-dispatch/index.ts` and its embedded mirror. [code-review-20261103T211848-jay-flowers]

## Use the frozen diff as the review scope

In a child code-review session, the live PR head returned by `fetch_pr_review_context` can lag the frozen input’s `head_sha` when local fix commits have not been pushed. [code-review-20261110T202829-jay-flowers] On PR #1006, frozen head `744a39bb` included the effect-security-override commit, while live head `7c012279` predated it. [code-review-20261110T202829-jay-flowers] The live PR’s file list therefore omitted the override files, and the plugin-transitive CI check still failed at the live head. [code-review-20261110T202829-jay-flowers]

Review the frozen diff rather than substituting the live PR’s file list or CI results. [code-review-20261110T202829-jay-flowers] For change-record checks such as DE-004 delta checks, use artifacts in the frozen diff as evidence rather than relying on the live PR body alone. [code-review-20261110T202829-jay-flowers]

## Verify which checkout produced determinism evidence

In dispatched PR reviews, including manifest-delivery reviews that use `read_diff_chunk`, the child can run at the PR base even though pre-flight ran at the frozen head in a temporary worktree that was released before dispatch. [determinism-review-20261116T022511-jay-flowers, determinism-20261207T174348-jay-flowers, determinism-20261216T185434-jay-flowers] When the checkout is at the base, `instruction-lint --changed` can resolve `mergeBase` to the supplied base and return `delta.files: []`, while `tool-inventory --seams` returns `[]`; these are base-to-base results, not proof that the PR changed nothing in scope. [determinism-20261115T232703-jay-flowers, determinism-20261216T185434-jay-flowers, review-dispatch-20261207T132753-jay-flowers]

Treat the caller’s diff manifest as the changed-file source of record and check it against the scope of each tool before trusting an empty result. [determinism-20261115T232703-jay-flowers, determinism-review-20261116T022511-jay-flowers, review-dispatch-20261207T132753-jay-flowers] If the results and manifest disagree, check the checkout’s HEAD against the frozen head, compare one changed line on disk with the diff’s before and after images, or check whether a newly added file is absent. [review-dispatch-20261211T210610-jay-flowers, determinism-20261216T185434-jay-flowers, determinism-20261207T174348-jay-flowers] A lower per-file token count than the head-run pre-flight count is another clue, as seen on PR #1402; a pre-flight “SKIP — no in-scope files” did not settle the scope question on PR #1129. [determinism-20261207T174348-jay-flowers, determinism-20261115T232703-jay-flowers]

If available, use `review_head_root` to prepare a worktree at the frozen head for file reads and rerun the dependency-free `node .opencode/lib/tool-inventory.ts` there; PR #1462 confirmed that an empty seam report can also be genuine when measured at head. [review-dispatch-20261208T133531-jay-flowers, review-dispatch-20261211T210610-jay-flowers] The instruction-lint wrapper pins `--root` to `$PWD` and requires `.opencode/node_modules` beneath that root, so a fresh head worktree can still fail with exit code 2 even when file reads and seam inventory work. [review-dispatch-20261208T133531-jay-flowers, review-dispatch-20261215T200612-jay-flowers] In the observed child sessions, the permissions did not allow dependency installation, an absolute-path invocation of the installed wrapper, or an environment-variable prefix to set `UF_PREFLIGHT_PROJECT_ROOT`. [review-dispatch-20261211T210610-jay-flowers, review-dispatch-20261215T200612-jay-flowers]

When head-scoped commands are unavailable, reconstruct changed text from the diff hunks and full base files, and prefer the pre-flight head-run lint summary for hint evidence. [determinism-20261115T232703-jay-flowers, determinism-20261207T174348-jay-flowers, review-dispatch-20261215T200612-jay-flowers] If only a whole-repo run from the base is possible, filter its IL-04x hints to manifest-listed files and report the checkout limitation rather than presenting those hints as head results. [review-dispatch-20261210T200245-jay-flowers] For DE-004, use available per-file line and token deltas from the supplied manifest or PR-API file list rather than computing them by hand; if usable delta evidence is missing, skip the check with an informational note. [review-dispatch-20261210T200245-jay-flowers, determinism-20261216T185434-jay-flowers] If the author needs to supply the missing rows, point them to the command that produces paste-ready output. [review-dispatch-20261211T210610-jay-flowers] For DE-007, inspect the changed tests for references to the changed surfaces and for registration, output-shape, and round-trip coverage; when interpreting seam scope, read `tool-inventory.ts`’s `seamReport` rather than rerunning against the base. [determinism-20261115T232703-jay-flowers, determinism-review-20261116T022511-jay-flowers, review-dispatch-20261210T200245-jay-flowers, review-dispatch-20261207T132753-jay-flowers] State the evidence limitation in the review summary without attributing it to the PR. [determinism-20261115T232703-jay-flowers, review-dispatch-20261210T200245-jay-flowers]

## Apply each review persona only to its own surface

For Determinism, first intersect the frozen diff with instruction files (`.opencode/agents`, `.opencode/commands`, `.opencode/skills`, `.opencode/uf/packs`, and `AGENTS.md`) and plugin tool code (`.opencode/plugins` and `.opencode/lib`). [determinism-20261116T024639-jay-flowers] PR #1136 touched only Go code under `internal/` and OpenSpec artifacts under `openspec/changes/`, so the Determinism review approved with no DE-001–DE-008 findings; Go tests were for Tester or Architect, and spec-prose clarity was for Linguist. [determinism-20261116T024639-jay-flowers] Moving the fixed heredoc spelling scan into a table-driven, count-guarded contract test was still a determinism improvement, even though it was outside that persona’s review surface. [determinism-20261116T024639-jay-flowers]

For CI-secret rewires, standalone shell extraction and CI YAML are outside the Determinism surface: the runner executes the extraction and environment wiring, not an agent following prose, so DE-005 does not apply to that sequence. [determinism-20261118T200805-jay-flowers] The `.eval/lib/key-from-opencode-config.sh` example put parsing, reference-versus-literal checks, and errors that never print secret content in the script, leaving the workflow to call it, mask the value, export it, and unset it. [determinism-20261118T200805-jay-flowers] The changed `AGENTS.md` rows documented the mechanism rather than prescribing a procedure, leaving only DE-004: include the per-file line and token deltas and `delta.totals` in the proposal Impact or PR description. [determinism-20261118T200805-jay-flowers]

Linguist Code Review Mode can be skipped when the diff touches none of `.opencode/agents/*.md`, `.opencode/commands/*.md`, `.opencode/skills/*/SKILL.md`, `.opencode/uf/packs/*.md`, `AGENTS.md`, or `internal/scaffold/assets/opencode/**/*.md` mirrors; if dispatched anyway, it skips lint and approves with no findings. [review-dispatch-20261216T185231-jay-flowers] Eval pin bumps, spec contracts or data models under `specs/`, and `CHANGELOG.md` changes such as those in PR #1560 do not by themselves trigger that review mode; pin gatekeeping belongs to Guard or SRE, and documentation to Curator. [review-dispatch-20261216T185231-jay-flowers]

## Catch divergence introduced within the change

Treat duplication introduced by a single PR as active divergence, not merely a future maintenance risk. [code-duplication-20261106T182504-jay-flowers] In PR #959, the new `instruction-lint.ts` and `tool-inventory.ts` CLIs copied `findRoot` and already disagreed on `existsSync` versus `isDir`, so the two chained CLIs could select different workspace roots when `.opencode` was a file; neither copy had a test that pinned the behavior. [code-duplication-20261106T182504-jay-flowers] Extract shared plumbing such as root discovery, I/O injection, subprocess wrappers, and error formatting in the same increment, while the copies have no external consumers and the new tests are co-located. [code-duplication-20261106T182504-jay-flowers] Give the finding an extra notch of severity when the tooling itself enforces a single source of truth under DE-001 or IL-050. [code-duplication-20261106T182504-jay-flowers]

When a procedure ships both as command prose and as pure library functions, grep for call sites and check factory registration before approving the prose. [determinism-20261207T004851-jay-flowers] No call sites and no registered factory mean the prose is still the operative procedure and may already disagree with the library: in PR #1402, §4.6b kept each review’s `html_url`, but `ReviewRecord` dropped it and `findBackstopCandidates` fabricated a URL. [determinism-20261207T004851-jay-flowers] Register an intent-level tool that wraps the functions and replace the prose procedure with one call to address DE-005, remove the dead-code and drift problems, and reverse the instruction-token growth under IL-030 and IL-031. [determinism-20261207T004851-jay-flowers] Read the changed steps and search the symbols directly: IL-041 did not flag the numbered, judgment-free procedure. [determinism-20261207T004851-jay-flowers]

## Verify issue scope and deferred findings against current source

Before issuing a triage verdict, verify every cited code anchor with targeted reads or searches. [issue-triage-20261102T003356-jay-flowers] On issue #801, this confirmed the runtime-version type, the unpinned installer path, the plugin-review check, the broken-lock fixture, and the embedded package manifest pin with its provenance fixture. [issue-triage-20261102T003356-jay-flowers] If the work is unambiguous but a scope bullet has no matching acceptance criterion, recommend a split without blocking on clarification, as with the installer bullet in #801. [issue-triage-20261102T003356-jay-flowers]

For centrally filed migration issues, use the umbrella phase checklist to verify scope and resolve “this repo” against the named sibling, not the tracker’s host repository. [issue-triage-20261102T004304-jay-flowers] Under umbrella #797, the Phase 3 passes were #802 for dewey, #803 for gaze, #804 for replicator and agent-kit, and #805 for the website; only #804 included dual-emission, while #803 was verification-only with native conversion deferred to Phase 5. [issue-triage-20261102T004304-jay-flowers] The no-plugins claim in #803 matched gaze’s instruction-only surface, not the plugin-bearing repository where the issue was filed. [issue-triage-20261102T004304-jay-flowers]

Re-verify deferred findings against the current tree rather than assuming the filing snapshot still describes the work. [issue-triage-20261102T011856-jay-flowers] For #769, later fixes had already introduced the shared `withBun` helper and aggregate-dispatch fixture factory and migrated 2 of the 7 named suites, narrowing the job from extraction to migration, but `read-diff-chunk.test.ts` added a new copy site and the plugin grew from 5,992 to 8,634 lines. [issue-triage-20261102T011856-jay-flowers] For CS-004, search for definitions rather than usages: usage results can truncate and mix migrated importers with local copies. [issue-triage-20261102T011856-jay-flowers]

For deferred refactors, look for the original review run ID, dispatch correlation ID, maintainer deferral decision, and named symbols; verify those symbols by name because line references drift, and measure the current file directly. [issue-triage-20261102T015035-jay-flowers, issue-triage-20261102T015037-jay-flowers] An unbound-force plugin extraction should follow the `.opencode/lib/` precedent, account for a byte-identical mirror under `internal/scaffold/assets/opencode/`, and cover registration in `scaffold_test.go` and `plugin_activation.go`. [issue-triage-20261102T015035-jay-flowers, issue-triage-20261102T015037-jay-flowers] By triage, the `uf-workflow` entry point in #741 had grown from about 3,700 lines to 5,402 lines and had 27 tool registration sites, strengthening the case for decomposition; a valid deferred finding still needs scheduled implementation. [issue-triage-20261102T015035-jay-flowers, issue-triage-20261102T015037-jay-flowers]
