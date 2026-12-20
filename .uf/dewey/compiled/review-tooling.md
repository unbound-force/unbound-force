---
topic: review-tooling
tier: draft
compiled_at: 2026-12-20T20:40:49Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - review-tooling-20261029T172414-jay-flowers
  - review-tooling-20261103T105812-jay-flowers
  - review-tooling-20261106T221502-jay-flowers
  - review-tooling-20261107T171003-jay-flowers
  - dewey-learnings-20261106T221454-jay-flowers
  - feedback-triage-20261106T184052-jay-flowers
  - issue-triage-20261102T000956-jay-flowers
  - issue-triage-20261102T014946-jay-flowers
  - issue-triage-20261102T015041-jay-flowers
  - issue-triage-20261102T025933-jay-flowers
  - issue-triage-20261102T030010-jay-flowers
  - issue-triage-20261102T031523-jay-flowers
  - issue-triage-20261102T031534-jay-flowers
  - issue-triage-20261102T031650-jay-flowers
  - issue-triage-20261102T032154-jay-flowers
  - issue-triage-20261102T032204-jay-flowers
  - issue-triage-20261102T034232-jay-flowers
  - issue-triage-20261102T035559-jay-flowers
  - issue-triage-20261102T035602-jay-flowers
  - issue-triage-20261102T043648-jay-flowers
  - review-dispatch-20261107T180025-jay-flowers
  - review-dispatch-20261125T182606-jay-flowers
  - seam-verification-20261108T181457-jay-flowers
  - seam-verification-20261206T235006-jay-flowers
  - seam-verification-20261207T011524-jay-flowers
  - tool-extraction-20261102T031531-jay-flowers
---

# review-tooling

## Verify absence with direct reads

The glob tool does not descend into dot-prefixed directories such as `.opencode/`, `.uf/`, and `.github/`, so “No files found” for `.opencode/commands/*.md` or `.uf/dewey/learnings/*.md` does not establish that the files are missing [review-tooling-20261029T172414-jay-flowers, review-tooling-20261107T171003-jay-flowers]. Read a named file by its explicit path before concluding it is missing [review-tooling-20261029T172414-jay-flowers]. If a review finding depends on a `.uf/` path being absent, control-test the glob on a known-populated path under `.uf/` and read the directory directly, which lists entries regardless of ignore rules [review-tooling-20261107T171003-jay-flowers]. A direct directory read revealed `.uf/artifacts/dispatch/` when content grep did not [review-tooling-20261107T171003-jay-flowers].

The grep wrapper has two other pitfalls: passing a file path searches its parent directory rather than just that file, and passing a nonexistent path produces “ripgrep execution failed” rather than an empty result [review-tooling-20261029T172414-jay-flowers]. Separately from glob’s hidden-directory blind spot, ripgrep-backed search that honors `.gitignore` silently skips workspace-state paths ignored by the root `.gitignore`, including `.uf/feedback/`, `.uf/progress/`, `.uf/sibling-clones/`, and `.uf/dewey/cache/` [review-tooling-20261106T221502-jay-flowers]. A no-match result from that search is not evidence of absence under those paths [review-tooling-20261106T221502-jay-flowers].

In the 2026-11-06 iteration-3 review of `chore/dewey-learnings-coffee-20261106`, a repository-wide search for `PLUGIN_TEST_NPM`, `osv_plugin_transitive`, and `checkManifestInstallConsistency` returned matches only under `.uf/dewey/learnings/`, but a direct read confirmed that the ignored `.uf/feedback/pr-957/state.json` contained all three references [review-tooling-20261106T221502-jay-flowers]. When a committed claim names a specific artifact or trace, read that path directly before treating a search miss as a contradiction; when documenting verification, say whether you used a gitignore-filtered search or plain `grep -r` so reviewers can reproduce it [review-tooling-20261106T221502-jay-flowers].

In lineage and reconciliation notes, scope absence claims to what was actually checked: a search for a symbol can establish that no local source defines it, but a file-level claim requires a separate path check, such as a direct read of the parent directory [dewey-learnings-20261106T221454-jay-flowers]. PR #979 correctly found no local definition of `preservePluginDevDependencies` but incorrectly said `internal/scaffold/plugin_activation.go` was absent; the file exists locally and is the activation path that runs `npm ci` [dewey-learnings-20261106T221454-jay-flowers].

## Verify scaffold twins from diff headers

When both files in a byte-identical scaffold pair are modified in the same Git diff, compare the new-blob hashes in their `index <old-blob>..<new-blob>` headers: matching new-blob hashes establish byte identity without rereading the file contents [review-tooling-20261103T105812-jay-flowers]. In unbound-force PR #927, `.opencode/plugins/uf-finale/index.ts` and its scaffold twin both showed `index a3591437..74b97f23`, while `.opencode/plugins/review-dispatch/index.ts` and its twin both showed `index 2b78ac4b..8f26f5d7`, confirming parity with no extra diff chunk retrievals [review-tooling-20261103T105812-jay-flowers]. If only one file in a known byte-identical pair appears in the changed-file list, flag the scaffold drift as a review finding rather than treating parity as verified; the scaffold drift tests would also fail in CI [review-tooling-20261103T105812-jay-flowers].

When removing a shared artifact, search across packages and configuration for every derived literal—install commands, version pins, and remediation text—and add equality or consumer-output tests for mirrors that are synchronized only by comments [review-dispatch-20261107T180025-jay-flowers]. PR #957 pinned the Makefile and CI security-scan npm versions with `TestPluginTestNpmPin_MatchesSecurityScan`, but left the identical remediation strings in `internal/scaffold/plugin_activation.go` and `internal/doctor/checks.go` without a mutual equality test; doctor’s own tests do not prevent drift on the scaffold side [review-dispatch-20261107T180025-jay-flowers].

## Verify convention claims against the rule and live code

Read the entire cited rule in the convention pack before declaring a threshold unwritten; if a trusted fact block disagrees with the pack on disk, use the pack text [feedback-triage-20261106T184052-jay-flowers]. In PR #948, searches for “threshold,” “three,” and “occurrence” missed `default.md` rule CS-004 because it mandates extraction for identical or nearly identical logic in “more than two locations” [feedback-triage-20261106T184052-jay-flowers].

For a “last remaining violation” claim, search repository-wide and read each hit in context before counting executable call sites [issue-triage-20261102T000956-jay-flowers]. A search for `Fscanln` found a live call in `internal/sandbox/sandbox.go` and a comment in `cmd/unbound-force/sandbox.go` explaining why the call is banned; only the former counted [issue-triage-20261102T000956-jay-flowers].

## Separate issue validity, current status, and the proposed remedy

Verify bug-report evidence at both the pinned commit and current HEAD: “accurate when filed” and “still unfixed” are separate questions [issue-triage-20261102T014946-jay-flowers]. Issue #746 was accurate at `f0327a9`, but both proposed fix directions landed, so it was VALID with an already-remediated status and a candidate for closing as completed; Dewey learnings and active `openspec/changes/` directories provided remediation provenance [issue-triage-20261102T014946-jay-flowers].

When an issue asks for parity with a sibling, check the cited precedent and nearby commands at HEAD; a stale implementation pattern can invalidate the proposed remedy without invalidating the gap [issue-triage-20261102T035559-jay-flowers, issue-triage-20261102T035602-jay-flowers]. Issue #652 correctly identified missing progress tracking and step-level resumability in `uf.review-pr.md`, but the cited in-file checklist had already been removed from `uf.unleash.md`; the current pattern uses durable checkpoint state and `get_progress`, with TodoWrite as a recommended display aid that never overrides durable state [issue-triage-20261102T035559-jay-flowers, issue-triage-20261102T035602-jay-flowers].

Check hard-coded inventories in issue prose and acceptance criteria against both the canonical registry and the live files [issue-triage-20261102T034232-jay-flowers]. Issue #660 named five Divisor reviewers, but `.uf/reviewer-capabilities.yaml` registered six, and the omitted divisor-architect had the same boilerplate; the content agents were correctly excluded [issue-triage-20261102T034232-jay-flowers].

Use semantic Dewey search alongside title-keyword duplicate searches to find scope overlaps and in-flight work [issue-triage-20261102T015041-jay-flowers, issue-triage-20261102T043648-jay-flowers]. Issue #741’s checkpoint-state-store extraction overlapped with #782’s shared progress-state path and guard helpers, but neither subsumed the other, so cross-reference and sequence them rather than closing one as a duplicate [issue-triage-20261102T015041-jay-flowers]. For gap claims, trace where existing data is produced, carried, and consumed: issue #563’s gap was review-time consumption and gate semantics, not missing issue-number threading, because the number already flowed from intake to the PR body and divisor-guard consumed linked acceptance criteria when Protocol 2 ran [issue-triage-20261102T043648-jay-flowers]. Semantic search surfaced in-flight PR #631, which addressed that gap with rigorous and best-effort evaluation modes and an `IMPLEMENTATION_DEVIATION` escape hatch [issue-triage-20261102T043648-jay-flowers].

## Triage prose-to-tool extractions by capability and consumer

Find the cited procedure by signature content rather than stale line ranges, then search for the proposed tool name and inspect the consuming command for invocations that may already have replaced the prose [issue-triage-20261102T025933-jay-flowers, issue-triage-20261102T032154-jay-flowers, issue-triage-20261102T032204-jay-flowers]. An empty name search or duplicate-issue list does not rule out functional supersession: compare the parent epic’s OpenSpec capability lists with the proposal and check documentation and closing references [issue-triage-20261102T032154-jay-flowers, issue-triage-20261102T032204-jay-flowers]. Issue #666 proposed `wait_for_ci` and `check_mergeability`, but `uf_finale_ci_poll` had already taken over both capabilities in a different plugin and replaced the prose in `uf.finale.md`; any residual behavior belongs in a narrow issue against the shipped tool [issue-triage-20261102T032154-jay-flowers, issue-triage-20261102T032204-jay-flowers]. Conversely, sibling issues under the same initiative are not duplicates just because they share vocabulary if they propose distinct capabilities [issue-triage-20261102T025933-jay-flowers].

For a partially shipped issue, use the maintainer’s status split and retitle as the starting scope, not the original checkboxes, then verify every named consumer and search for unlisted consumers [issue-triage-20261102T031523-jay-flowers, issue-triage-20261102T031534-jay-flowers, tool-extraction-20261102T031531-jay-flowers]. Check both the footprint of the remaining prose and which paths an existing tool already covers; extract only for consumers with a live need, or close without building if coverage is complete [tool-extraction-20261102T031531-jay-flowers]. On issue #670, #745 shipped resume detection as the artifact-first `uf_unleash_detect_resume`, while `list_convention_packs` still had no implementation in either plugin copy [issue-triage-20261102T031523-jay-flowers, issue-triage-20261102T031534-jay-flowers]. The full pack-loading ladder survived only in `uf.review-pr.md`, with lighter enumeration in `uf.address-feedback.md`, `uf.cobalt-crush.md`, and `uf.agent-brief.md`; the council ladder was already gone because `build_review_prompts` loads packs on the dispatch path [issue-triage-20261102T031523-jay-flowers, issue-triage-20261102T031534-jay-flowers, tool-extraction-20261102T031531-jay-flowers]. Delegation already renders pack directives through `uf_delegate_command`, but dispatch-side loading does not cover every direct command or the `AGENTS.md` listing need, so closing without a new tool requires addressing the remaining prose rather than merely citing dispatch coverage [issue-triage-20261102T031523-jay-flowers, tool-extraction-20261102T031531-jay-flowers].

Check proposals against Constitution Principle VI and DE-001 and DE-005: name the deterministic procedure, preserve human confirmation in the command layer under DE-006, and require registration in both `.opencode/plugins/` and `internal/scaffold/assets/opencode/` with drift tests [issue-triage-20261102T025933-jay-flowers]. For deterministic routing such as verdict mapping, severity sorting, and exit-variant selection, count consumers before proposing a lookup tool: keep single-consumer mappings inside the consuming tool and multi-consumer mappings in shared `.opencode/lib/` constants instead of making the agent call and apply a standalone lookup [issue-triage-20261102T031650-jay-flowers]. A duplicated verdict mapping can silently weaken the review gate by posting `COMMENT` instead of `REQUEST_CHANGES` [issue-triage-20261102T031650-jay-flowers].

If outdated prose conflicts with internally consistent, testable acceptance criteria, treat the criteria as the definition of done and resolve the discrepancy during clarification rather than blocking triage [issue-triage-20261102T030010-jay-flowers]. In issue #672, the runtime read of `.uf/reviewer-capabilities.yaml` specified by the criteria keeps the manifest authoritative and calls for fixture manifests in tests; copying mappings into code constants would reintroduce the duplication the extraction was meant to remove [issue-triage-20261102T030010-jay-flowers].

## Verify tool registration and seam evidence

An exported factory is not a callable tool until it appears in the plugin’s `server()` tool record, and `tool-inventory --seams` derives its changed-tool list from that registry [seam-verification-20261206T235006-jay-flowers, seam-verification-20261207T011524-jay-flowers]. Before submitting a change that adds factories, run `node .opencode/lib/tool-inventory.ts --seams --base <merge-base> --json` against a checkout containing the change; if the diff adds factories but the seam list is empty, check each tool named in changed command prose against the registry and `.opencode/test/` [seam-verification-20261206T235006-jay-flowers, seam-verification-20261207T011524-jay-flowers, review-dispatch-20261125T182606-jay-flowers]. Add per-tool name-presence and parameter-key assertions in `registration-surface.test.ts`, following the RD-CF-003 `consolidate_dispatch` pattern, because a suite that only iterates over existing registrations cannot detect a missing entry [seam-verification-20261206T235006-jay-flowers]. Treat a checked `tasks.md` seam-verification box as a claim, not evidence: PR #1402 had three exported factories prescribed by command prose, no registry entries or seam tests, and the DE-007 task checked complete [seam-verification-20261206T235006-jay-flowers, seam-verification-20261207T011524-jay-flowers].

Distinguish missing registration from a base-checkout review: when the clean working tree is at the merge base and the PR diff arrives in manifest chunks, `instruction-lint --base main --changed` and `tool-inventory --seams` can return empty results by construction [review-dispatch-20261125T182606-jay-flowers]. Confirm the base SHA against the pre-flight note, then use the DE-007 fallback: read the diff for registration coverage in `registration-surface.test.ts` and `uf-workflow.test.ts`, and for output-shape and round-trip coverage in each changed tool’s behavioral tests [review-dispatch-20261125T182606-jay-flowers]. For example, `tool-inventory.test.ts` identifies `unleash-delegate.test.ts` as the output-shape and round-trip test home for `uf_delegate_command`; DE-004 still uses `delta.files`, which correctly reports no instruction-file changes in that checkout [review-dispatch-20261125T182606-jay-flowers].

Argument-vector mocks prove invocation shape, not Git behavior: `git add`, `git rm`, `git checkout --`, and `git restore` fail on unmatched pathspecs, while the expected silent no-op of `git reset -q -- <path>` was not verified [seam-verification-20261108T181457-jay-flowers]. For a load-bearing invocation such as `uf_finale_stage` resetting learnings that may be untracked, add a Layer 3 scratch-repository round trip through the real factory’s executor and working-directory contract, asserting exit status and index state for no-match, untracked, and pre-staged cases [seam-verification-20261108T181457-jay-flowers]. Otherwise a nonzero exit can make `execFileSync` throw and turn the ordinary case into a non-retryable tool error; `.opencode/test/review-diff.test.ts` provides a real-repository round-trip precedent [seam-verification-20261108T181457-jay-flowers].
