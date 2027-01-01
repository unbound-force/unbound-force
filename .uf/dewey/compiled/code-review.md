---
topic: code-review
tier: draft
compiled_at: 2026-12-21T09:15:42Z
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
  - council-evals-20261214T203322-jay-flowers
  - determinism-20261109T135504-jay-flowers
  - determinism-20261115T052503-jay-flowers
  - determinism-20261115T060026-jay-flowers
  - determinism-20261115T072528-jay-flowers
  - determinism-20261116T080003-jay-flowers
  - determinism-20261116T084236-jay-flowers
  - determinism-20261116T091930-jay-flowers
  - determinism-20261116T095201-jay-flowers
  - determinism-20261116T142811-jay-flowers
  - determinism-20261116T154103-jay-flowers
  - determinism-20261124T133038-jay-flowers
  - determinism-20261124T143457-jay-flowers
  - determinism-20261124T145548-jay-flowers
  - determinism-20261124T152459-jay-flowers
  - determinism-20261125T043708-jay-flowers
  - determinism-20261130T160526-jay-flowers
  - determinism-20261206T231336-jay-flowers
  - determinism-20261207T001238-jay-flowers
  - determinism-20261207T001243-jay-flowers
  - determinism-20261207T004845-jay-flowers
  - determinism-20261213T210453-jay-flowers
  - determinism-20261213T212908-jay-flowers
  - determinism-20261214T211841-jay-flowers
  - determinism-20261214T211845-jay-flowers
  - determinism-20261215T142555-jay-flowers
  - determinism-20261215T205558-jay-flowers
  - determinism-20261217T170214-jay-flowers
  - determinism-20261217T201353-jay-flowers
  - determinism-20261218T191750-jay-flowers
  - determinism-20261218T203325-jay-flowers
  - determinism-20261218T210613-jay-flowers
  - determinism-20261219T225849-jay-flowers
  - determinism-20261220T022918-jay-flowers
  - eval-fixtures-20261113T220809-jay-flowers
  - eval-harness-20261206T231342-jay-flowers
  - issue-triage-20261102T002942-jay-flowers
  - issue-triage-20261102T014950-jay-flowers
  - per-task-delegation-budgets-20261116T095500-jay-flowers
  - review-dispatch-20261116T093551-jay-flowers
---

# code-review

## Verify scaffold and registry mirrors from diff headers

In manifest-delivered reviews, compare the canonical file’s `index <old>..<new>` line with the mirror’s before retrieving both full diffs. [code-review-20261103T211847-jay-flowers, code-review-20261103T211848-jay-flowers] Git blob hashes are content hashes, so matching old hashes and matching new hashes establish byte-for-byte identity before and after the change. [code-review-20261103T211847-jay-flowers, code-review-20261103T211848-jay-flowers]

This check is useful in unbound-force, where `.opencode/` files are shipped twice, with copies under `internal/scaffold/assets/`, and `schemas/` files are shipped three ways. [code-review-20261103T211847-jay-flowers] The check was verified on PR #949 for `.opencode/plugins/review-dispatch/index.ts` and its embedded mirror. [code-review-20261103T211848-jay-flowers]

When fixing a command procedure, update the canonical file, its byte-identical scaffold mirror, and every path that prescribes the procedure. [determinism-20261207T001243-jay-flowers] In PR #1402, the light-check and council paths both prescribed the same thread-resolution chain, so fixing just one would have left both a live violation and inconsistent behavior between paths. [determinism-20261207T001243-jay-flowers]

## Use the frozen diff as the review scope

In a child code-review session, the live PR head returned by `fetch_pr_review_context` can lag the frozen input’s `head_sha` when local fix commits have not been pushed. [code-review-20261110T202829-jay-flowers] On PR #1006, frozen head `744a39bb` included the effect-security-override commit, while live head `7c012279` predated it. [code-review-20261110T202829-jay-flowers] The live PR’s file list therefore omitted the override files, and the plugin-transitive CI check still failed at the live head. [code-review-20261110T202829-jay-flowers]

Review the frozen diff rather than substituting the live PR’s file list or CI results. [code-review-20261110T202829-jay-flowers] For change-record checks such as DE-004 delta checks, use artifacts in the frozen diff as evidence rather than relying on the live PR body alone. [code-review-20261110T202829-jay-flowers]

## Verify which checkout produced determinism evidence

In dispatched PR reviews, including manifest-delivery reviews that use `read_diff_chunk`, the child can run at the PR base even though pre-flight ran at the frozen head in a temporary worktree that was released before dispatch. [determinism-review-20261116T022511-jay-flowers, determinism-20261207T174348-jay-flowers, determinism-20261216T185434-jay-flowers] When the checkout is at the base, `instruction-lint --changed` can resolve `mergeBase` to the supplied base and return `delta.files: []`, while `tool-inventory --seams` returns `[]`; these are base-to-base results, not proof that the PR changed nothing in scope. [determinism-20261115T232703-jay-flowers, determinism-20261216T185434-jay-flowers, review-dispatch-20261207T132753-jay-flowers]

Treat the caller’s diff manifest as the changed-file source of record and check it against the scope of each tool before trusting an empty result. [determinism-20261115T232703-jay-flowers, determinism-review-20261116T022511-jay-flowers, review-dispatch-20261207T132753-jay-flowers] If the results and manifest disagree, check the checkout’s HEAD against the frozen head, compare one changed line on disk with the diff’s before and after images, or check whether a newly added file is absent. [review-dispatch-20261211T210610-jay-flowers, determinism-20261216T185434-jay-flowers, determinism-20261207T174348-jay-flowers] A lower per-file token count than the head-run pre-flight count is another clue, as seen on PR #1402; a pre-flight “SKIP — no in-scope files” did not settle the scope question on PR #1129. [determinism-20261207T174348-jay-flowers, determinism-20261115T232703-jay-flowers]

A head SHA from `resolve_base_ref` that equals the frozen base SHA confirms the mismatch; `.git/HEAD` naming `main` is another clue. [determinism-20261218T191750-jay-flowers] With only read, grep, or glob access, look for a symbol added by the diff, compare its new-side line position, or glob for all-new files; on PR #1403, the manifest’s `AGENTS.md` change already contradicted the empty lint delta. [determinism-20261218T203325-jay-flowers, determinism-20261218T210613-jay-flowers, determinism-20261206T231336-jay-flowers] A released `.uf/review-head/` directory that contains only a `.gitignore` is not a checkout, and pointing the inventory at it can silently resolve to the enclosing repository. [determinism-20261218T203325-jay-flowers, determinism-20261220T022918-jay-flowers] Do not switch the shared checkout from a child session; sibling reviewers may be using it. [review-dispatch-20261116T093551-jay-flowers]

If available, use `review_head_root` to prepare a worktree at the frozen head for file reads and rerun the dependency-free `node .opencode/lib/tool-inventory.ts` there; PR #1462 confirmed that an empty seam report can also be genuine when measured at head. [review-dispatch-20261208T133531-jay-flowers, review-dispatch-20261211T210610-jay-flowers] The instruction-lint wrapper pins `--root` to `$PWD` and requires `.opencode/node_modules` beneath that root, so a fresh head worktree can still fail with exit code 2 even when file reads and seam inventory work. [review-dispatch-20261208T133531-jay-flowers, review-dispatch-20261215T200612-jay-flowers] In the observed child sessions, the permissions did not allow dependency installation, an absolute-path invocation of the installed wrapper, or an environment-variable prefix to set `UF_PREFLIGHT_PROJECT_ROOT`. [review-dispatch-20261211T210610-jay-flowers, review-dispatch-20261215T200612-jay-flowers]

On PR #1534, the prepared worktree supported head-scoped seam inventory and owner lookups, but lint still lacked dependencies; the degradation table called for one LOW environmental finding, with full head-file reads, pre-flight corroboration, and an author-side delta run rather than a claim that lint passed. [determinism-20261215T142555-jay-flowers, determinism-20261215T205558-jay-flowers]

When head-scoped commands are unavailable, reconstruct changed text from the diff hunks and full base files, and prefer the pre-flight head-run lint summary for hint evidence. [determinism-20261115T232703-jay-flowers, determinism-20261207T174348-jay-flowers, review-dispatch-20261215T200612-jay-flowers] If only a whole-repo run from the base is possible, filter its IL-04x hints to manifest-listed files and report the checkout limitation rather than presenting those hints as head results. [review-dispatch-20261210T200245-jay-flowers] For DE-004, use available per-file line and token deltas from the supplied manifest or PR-API file list rather than computing them by hand; if usable delta evidence is missing, skip the check with an informational note. [review-dispatch-20261210T200245-jay-flowers, determinism-20261216T185434-jay-flowers] If the author needs to supply the missing rows, point them to the command that produces paste-ready output. [review-dispatch-20261211T210610-jay-flowers] For DE-007, inspect the changed tests for references to the changed surfaces and for registration, output-shape, and round-trip coverage; when interpreting seam scope, read `tool-inventory.ts`’s `seamReport` rather than rerunning against the base. [determinism-20261115T232703-jay-flowers, determinism-review-20261116T022511-jay-flowers, review-dispatch-20261210T200245-jay-flowers, review-dispatch-20261207T132753-jay-flowers] State the evidence limitation in the review summary without attributing it to the PR. [determinism-20261115T232703-jay-flowers, review-dispatch-20261210T200245-jay-flowers]

Use a base-state lint run only to corroborate base-side numbers, and check the frozen change records for both the proposal’s expected delta and the completed actual-delta recording task. [review-dispatch-20261116T093551-jay-flowers, determinism-20261220T022918-jay-flowers] On PR #1634, the project-declared pre-flight lint ran at head and attributed zero findings to the changed files; that corroborated, but did not replace, the reviewer's reading of the diff. [determinism-20261220T022918-jay-flowers] To assess hints by reading, inspect the actual matchers: IL-040 looks for prescribed-output phrasing, IL-041 needs a fenced block with three or more shell commands, and IL-042 needs a delegation call block missing `task_classification`. [determinism-20261218T191750-jay-flowers]

An empty seam report from the wrong tree cannot distinguish a plugin change from a library change with no registered seam; on PR #1621, the diff established that no plugin path changed and the changed library registered no `tool()` or `args:`. [determinism-20261219T225849-jay-flowers] On PR #1589, direct reading established that registration was unchanged and covered generically, the golden mock used the combined `--json isFork,parent` form, and a 20-case regression suite pinned the single-call contract even though the base-positioned inventory reported no seams. [determinism-20261217T201353-jay-flowers]

## Apply each review persona only to its own surface

For Determinism, first intersect the frozen diff with instruction files (`.opencode/agents`, `.opencode/commands`, `.opencode/skills`, `.opencode/uf/packs`, and `AGENTS.md`) and plugin tool code (`.opencode/plugins` and `.opencode/lib`). [determinism-20261116T024639-jay-flowers] PR #1136 touched only Go code under `internal/` and OpenSpec artifacts under `openspec/changes/`, so the Determinism review approved with no DE-001–DE-008 findings; Go tests were for Tester or Architect, and spec-prose clarity was for Linguist. [determinism-20261116T024639-jay-flowers] Moving the fixed heredoc spelling scan into a table-driven, count-guarded contract test was still a determinism improvement, even though it was outside that persona’s review surface. [determinism-20261116T024639-jay-flowers]

For pin-only and spec-artifact changes, substantiate an empty surface and the proposal’s Principle VI “N/A — no instruction text changes” claim mechanically: at the verified head, run `.uf/scripts/instruction-lint --json --base <merge-base-sha> --changed` and `node .opencode/lib/tool-inventory.ts --seams --base <merge-base-sha> --json`, looking for an empty file delta, no IL-040/041/042 hints, and an empty seam report. [determinism-20261109T135504-jay-flowers] Test-only and fixture-only changes like PR #1607 do not trigger DE rules when the diff touches neither surface; adding tests for an unchanged tool’s exports is not a DE-007 migration. [determinism-20261218T210613-jay-flowers]

For CI-secret rewires, standalone shell extraction and CI YAML are outside the Determinism surface: the runner executes the extraction and environment wiring, not an agent following prose, so DE-005 does not apply to that sequence. [determinism-20261118T200805-jay-flowers] The `.eval/lib/key-from-opencode-config.sh` example put parsing, reference-versus-literal checks, and errors that never print secret content in the script, leaving the workflow to call it, mask the value, export it, and unset it. [determinism-20261118T200805-jay-flowers] The changed `AGENTS.md` rows documented the mechanism rather than prescribing a procedure, leaving only DE-004: include the per-file line and token deltas and `delta.totals` in the proposal Impact or PR description. [determinism-20261118T200805-jay-flowers]

A CI-only OpenSpec change such as #1194 can approve with no DE findings when its impact is workflows, ruleset settings, and a changelog entry: changed-path detection and job gating execute in the runner, satisfying Principle VI without a plugin owner or DE-007 seam tasks. [determinism-20261124T133038-jay-flowers, determinism-20261124T143457-jay-flowers, determinism-20261124T145548-jay-flowers] Verify that the proposal names the executable mechanism rather than treating an empty owner lookup as a gap; duplicated workflow blocks are an Architect concern, and a documented decision against a shared dependency is judgment that belongs in prose. [determinism-20261124T133038-jay-flowers, determinism-20261124T143457-jay-flowers, determinism-20261124T145548-jay-flowers] A one-time `gh api` ruleset migration with timing, rollback, read-back, and human escalation decisions is not a recurring judgment-free DE-005 chain. [determinism-20261124T143457-jay-flowers, determinism-20261124T145548-jay-flowers] Still require verification tasks for scenarios the design claims pin behavior: without `--no-renames`, a rename into the skip prefix can hide the old path and skip CI on a code deletion, even if indeterminate states otherwise fail safe. [determinism-20261124T152459-jay-flowers]

Linguist Code Review Mode can be skipped when the diff touches none of `.opencode/agents/*.md`, `.opencode/commands/*.md`, `.opencode/skills/*/SKILL.md`, `.opencode/uf/packs/*.md`, `AGENTS.md`, or `internal/scaffold/assets/opencode/**/*.md` mirrors; if dispatched anyway, it skips lint and approves with no findings. [review-dispatch-20261216T185231-jay-flowers] Eval pin bumps, spec contracts or data models under `specs/`, and `CHANGELOG.md` changes such as those in PR #1560 do not by themselves trigger that review mode; pin gatekeeping belongs to Guard or SRE, and documentation to Curator. [review-dispatch-20261216T185231-jay-flowers]

## Review deterministic behavior in specs and evals

In Spec Review Mode, a Go-only change with no instruction or plugin-tool delta does not trigger DE-004, DE-006, DE-007, or DE-008; instead, verify that the proposal classifies the fixed logic under Principle VI and assigns it to a named, tested owner. [determinism-20261130T160526-jay-flowers, determinism-20261213T212908-jay-flowers] For issue #1286, `FindStaleAgentModelPins` owns the comparison for both the init warning and doctor advisory, rather than allowing each caller to implement its own discovery, parsing, and comparison. [determinism-20261130T160526-jay-flowers] For `fix-init-gitignore-gaps`, the spec assigns an exact-equality filter over a closed constant set to `subvertingOpencodeGitignoreLines`, explicitly excluding substring matching and case-folding, and assigns exit-code routing to `checkOpencodeGitignoreVisibility`. [determinism-20261213T210453-jay-flowers, determinism-20261213T212908-jay-flowers] Its tasks pair those owners with table tests through injected `ReadFile`, `WriteFile`, and `ExecCmd` seams and exact CI-derived verification commands. [determinism-20261213T212908-jay-flowers]

An empty instruction delta confirms that no instruction file changed, not that existing instructions remain accurate: search consuming commands, skills, and packs for exact strings or behavior descriptions the tool change would invalidate. [determinism-20261115T072528-jay-flowers] The dispatch-tier-resolvability review found that the dispatch-advisor contract did not enumerate plan advisories and its existing fail-closed list already covered the rejection class, so no prose edit was needed. [determinism-20261115T072528-jay-flowers]

Check that `tasks.md` explicitly tests each documented guard and failure path, not just the feature’s happy-path arithmetic. [determinism-20261115T060026-jay-flowers] The compaction-storm footprint estimator specified path-traversal and symlink-escape rejection plus an I/O-failure fallback and audit record, but the planned integration tests did not exercise those branches. [determinism-20261115T060026-jay-flowers] Conversely, repeated instructions to compare `openspec validate --strict` against a fixed exit-code and findings profile are an extraction candidate: a script can assert the profile from the change name and expected findings, while newly added prose guards are reportable at LOW as an interim mitigation. [determinism-20261116T154103-jay-flowers]

Treat `.eval/lib/mini-repo/` as untrusted fixture data, not canonical repo content or instructions; a deliberately planted gate-weakening defect is an expected eval finding, not a real gatekeeping violation in the harness PR. [eval-fixtures-20261113T220809-jay-flowers] Council eval answer-key patterns are likewise scoring data executed by the pinned `.eval/score.sh` driver, not agent instructions; when only the patterns change, `make eval-scenarios` checks key schema, presence probes, and planting anchors in CI. [council-evals-20261214T203322-jay-flowers] Prefer conjunctive matches for distinct parts of a defect mechanism and word boundaries for substring-prone terms: bare `race` matched “traceable,” while tightened U1 requires ref resolution, a per-artifact loop, and commit drift, and U2 requires Glob’s discarded error plus a suppression verb. [council-evals-20261214T203322-jay-flowers] When a harness snapshots tracked and untracked working-tree files, record a dirty marker alongside the commit SHA so local changes are not attributed to the clean commit. [eval-harness-20261206T231342-jay-flowers]

## Catch divergence introduced within the change

Treat duplication introduced by a single PR as active divergence, not merely a future maintenance risk. [code-duplication-20261106T182504-jay-flowers] In PR #959, the new `instruction-lint.ts` and `tool-inventory.ts` CLIs copied `findRoot` and already disagreed on `existsSync` versus `isDir`, so the two chained CLIs could select different workspace roots when `.opencode` was a file; neither copy had a test that pinned the behavior. [code-duplication-20261106T182504-jay-flowers] Extract shared plumbing such as root discovery, I/O injection, subprocess wrappers, and error formatting in the same increment, while the copies have no external consumers and the new tests are co-located. [code-duplication-20261106T182504-jay-flowers] Give the finding an extra notch of severity when the tooling itself enforces a single source of truth under DE-001 or IL-050. [code-duplication-20261106T182504-jay-flowers]

When a procedure ships both as command prose and as pure library functions, grep for call sites and check factory registration before approving the prose. [determinism-20261207T004851-jay-flowers] No call sites and no registered factory mean the prose is still the operative procedure and may already disagree with the library: in PR #1402, §4.6b kept each review’s `html_url`, but `ReviewRecord` dropped it and `findBackstopCandidates` fabricated a URL. [determinism-20261207T004851-jay-flowers] Register an intent-level tool that wraps the functions and replace the prose procedure with one call to address DE-005, remove the dead-code and drift problems, and reverse the instruction-token growth under IL-030 and IL-031. [determinism-20261207T004851-jay-flowers] Read the changed steps and search the symbols directly: IL-041 did not flag the numbered, judgment-free procedure. [determinism-20261207T004851-jay-flowers]

An empty head-scoped seam report during a purported extraction can indicate a registration gap: a factory absent from the plugin’s `server()` map is invisible to inventory, and the increment is incomplete until the command calls the registered tool and tests cover registration, golden output shape, and round-trip behavior. [determinism-20261207T004845-jay-flowers]

Code-to-code consolidation has a different verification target: if no registered tool contract changes, test the shared decision table and adapter parity rather than demanding new DE-007 seams. [determinism-20261116T142811-jay-flowers] For `classifyGhFailure`, identical signals were exercised through both public consumers and pinned to the same error code and retryability, preventing the old divergent exit-4 mappings from returning. [determinism-20261116T142811-jay-flowers]

## Keep fixed procedure and rendering inside the tool

Treat prose that calls its own steps a “deterministic chain” or says “no judgment prose” as a strong DE-001 or DE-005 review signal: collapse the sequence into a registered intent-level call that owns ordering, derives its inputs, and renders its summary. [determinism-20261207T001238-jay-flowers] In PR #1402, the thread-resolution tool could take accepted comment IDs and the prior review author, obtain the authenticated login itself, and derive the automation allowlist instead of requiring another prose-directed lookup. [determinism-20261207T001238-jay-flowers, determinism-20261207T001243-jay-flowers]

For hybrid decisions, let the tool gather and compare objective evidence and leave the materiality threshold and human gate in prose. [determinism-20261115T052503-jay-flowers] For duplicate reviews, extend `resolve_review_mode` to compare commit identity, parse the prior finding set, and report resolved, new, and severity-changed findings; use issue #1055’s stale same-verdict review as the regression case. [determinism-20261115T052503-jay-flowers] At a DE-006 boundary, audit every new parameter: judgment products belong with the caller, but routing data and mechanically derivable values belong with the tool. [determinism-20261116T084236-jay-flowers] A prose guard telling the agent not to reuse a frozen `head_sha` is a cue to derive current HEAD internally and remove the `commit` parameter and its sourcing rule together. [determinism-20261116T084236-jay-flowers]

Repository applicability is also a tool decision when it reduces to an existence check: return an applicability boolean such as `applyUFOnlyRules` from a context tool and use it consistently rather than alternating between a directory check and “in the uf repository itself,” which leaves forks ambiguous. [determinism-20261214T211841-jay-flowers, determinism-20261214T211845-jay-flowers] Reuse an existing context tool where possible, keep the scaffold mirror byte-identical, include one DE-002 example at the decision point, and name the DE-007 test files for registration, shape, and round-trip coverage, including a negative case for a root without the directory. [determinism-20261214T211841-jay-flowers, determinism-20261214T211845-jay-flowers]

Branch on the tool’s existing classification rather than rebuilding a mapping in prose: `error.retryable` already handles storm timeouts, which the prose’s `timeout.kind` enumeration missed. [determinism-20261116T091930-jay-flowers] Likewise, emit a tool-rendered terminal line verbatim rather than rebuilding it from a prose template, even for a single line pinned by a Go content gate. [determinism-20261116T091930-jay-flowers] Put exactly one “Rendered shape:” example beside the emit-verbatim decision, matching the string pinned by the seam test. [determinism-20261116T095201-jay-flowers, determinism-20261116T080003-jay-flowers] The per-task delegation budget fix moved checkpoint rendering into `renderPhaseCheckpointLine`, consumed the existing `error.retryable` field, and strengthened the scaffold gate to reject both old prose patterns. [per-task-delegation-budgets-20261116T095500-jay-flowers] Once the review approved with advisories, the human gate carried them forward; fixing them after approval would have required a fresh review of the changed artifact. [per-task-delegation-budgets-20261116T095500-jay-flowers]

## Verify the full extraction increment

For a complete DE-001 extraction, match the recorded DE-004 numbers against the changed-mode linter delta, require the new tool’s head-scoped seam report to show `missing: []` for DE-007, and verify that the command has one decision-point example and emits the rendered summary verbatim under DE-002 and DE-003. [determinism-20261116T080003-jay-flowers] The feedback-triage artifact extraction for issue #1022 also moved `clear_progress` into the tool through a dependency hook and schema-validated triage inputs with a `superRefine` cross-check that fails closed on a mis-join. [determinism-20261116T080003-jay-flowers]

When fixing an extraction, update every exact-shape pin, not only the golden suite: check full-object assertions in unit tests, Go command-contract fragments, and changelog deltas. [determinism-20261125T043708-jay-flowers] Rerun `instruction-lint --json --base <ref> --changed` at fix time and paste the current delta; later edits to the same instruction files made PR #1211’s draft numbers stale. [determinism-20261125T043708-jay-flowers]

An internal fix with unchanged registration, arguments, and return contract and no prose extraction does not trigger a new DE-007 three-layer task. [determinism-20261217T170214-jay-flowers] Verify the seams actually touched: update the golden shape mock when derivation changes, add a regression that fails without the fix, and check byte parity when scaffold twins are edited; `fix-finale-fork-detection` did this without adding registration or write-to-read coverage for its unchanged read-only contract. [determinism-20261217T170214-jay-flowers]

## Verify issue scope and deferred findings against current source

Before issuing a triage verdict, verify every cited code anchor with targeted reads or searches. [issue-triage-20261102T003356-jay-flowers] On issue #801, this confirmed the runtime-version type, the unpinned installer path, the plugin-review check, the broken-lock fixture, and the embedded package manifest pin with its provenance fixture. [issue-triage-20261102T003356-jay-flowers] If the work is unambiguous but a scope bullet has no matching acceptance criterion, recommend a split without blocking on clarification, as with the installer bullet in #801. [issue-triage-20261102T003356-jay-flowers]

For centrally filed migration issues, use the umbrella phase checklist to verify scope and resolve “this repo” against the named sibling, not the tracker’s host repository. [issue-triage-20261102T004304-jay-flowers] Under umbrella #797, the Phase 3 passes were #802 for dewey, #803 for gaze, #804 for replicator and agent-kit, and #805 for the website; only #804 included dual-emission, while #803 was verification-only with native conversion deferred to Phase 5. [issue-triage-20261102T004304-jay-flowers] The no-plugins claim in #803 matched gaze’s instruction-only surface, not the plugin-bearing repository where the issue was filed. [issue-triage-20261102T004304-jay-flowers]

Treat an umbrella reference as lineage, not evidence of duplication, when the child names one repository, lists its verification targets, explicitly defers adjacent work, and provides a binary done-when criterion. [issue-triage-20261102T002942-jay-flowers] For #805 under #797, that criterion was that the same committed tree work under both old and new tool versions. [issue-triage-20261102T002942-jay-flowers]

Re-verify deferred findings against the current tree rather than assuming the filing snapshot still describes the work. [issue-triage-20261102T011856-jay-flowers] For #769, later fixes had already introduced the shared `withBun` helper and aggregate-dispatch fixture factory and migrated 2 of the 7 named suites, narrowing the job from extraction to migration, but `read-diff-chunk.test.ts` added a new copy site and the plugin grew from 5,992 to 8,634 lines. [issue-triage-20261102T011856-jay-flowers] For CS-004, search for definitions rather than usages: usage results can truncate and mix migrated importers with local copies. [issue-triage-20261102T011856-jay-flowers]

For a report pinned to an old commit, check the cited behavior at current HEAD and search nearby design comments for issue references that connect remediation to the report. [issue-triage-20261102T014950-jay-flowers] For #746, this traced the defect to root-cause issue #794 and confirmed both fixes had landed—per-invocation correlation minting and replacement of persisted session metadata with the latest supplied values—so the triage verdict could record that the original report was valid and the defect was resolved. [issue-triage-20261102T014950-jay-flowers]

For deferred refactors, look for the original review run ID, dispatch correlation ID, maintainer deferral decision, and named symbols; verify those symbols by name because line references drift, and measure the current file directly. [issue-triage-20261102T015035-jay-flowers, issue-triage-20261102T015037-jay-flowers] An unbound-force plugin extraction should follow the `.opencode/lib/` precedent, account for a byte-identical mirror under `internal/scaffold/assets/opencode/`, and cover registration in `scaffold_test.go` and `plugin_activation.go`. [issue-triage-20261102T015035-jay-flowers, issue-triage-20261102T015037-jay-flowers] By triage, the `uf-workflow` entry point in #741 had grown from about 3,700 lines to 5,402 lines and had 27 tool registration sites, strengthening the case for decomposition; a valid deferred finding still needs scheduled implementation. [issue-triage-20261102T015035-jay-flowers, issue-triage-20261102T015037-jay-flowers]
