---
topic: instruction-lint
tier: draft
compiled_at: 2026-12-14T09:44:36Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - instruction-lint-20261106T202500-jay-flowers
  - instruction-lint-20261107T160731-jay-flowers
  - instruction-lint-20261107T202322-jay-flowers
  - instruction-lint-20261108T180831-jay-flowers
  - instruction-lint-20261109T194243-jay-flowers
  - instruction-lint-20261109T202730-jay-flowers
  - instruction-lint-20261109T212618-jay-flowers
  - instruction-lint-20261109T212626-jay-flowers
  - instruction-lint-20261110T195033-jay-flowers
  - instruction-lint-20261114T235820-jay-flowers
  - instruction-lint-20261116T092005-jay-flowers
  - instruction-lint-20261116T093552-jay-flowers
---

# instruction-lint

## Scope, attribution, and review evidence

Use `.uf/scripts/instruction-lint --json --base <merge-base> --changed` for change-scoped evidence, and inspect both `delta.files` and the findings before attributing anything to a PR. [instruction-lint-20261109T194243-jay-flowers, instruction-lint-20261110T195033-jay-flowers]

Treat the pre-flight row as an advisory summary, not as the changed-file record: a merge-base fallback against a non-ancestor base can surface repo-wide debt, and the summary can also incorrectly place warnings outside the diff. [instruction-lint-20261109T194243-jay-flowers, instruction-lint-20261110T195033-jay-flowers] On PR #1000, `.uf/scripts/instruction-lint --json --base main --changed` returned empty `delta.files` and `findings` for six documentation files outside `.opencode/`, while the unscoped advisory run reported 1 error, 31 warnings, and 24 informational findings across the repository’s 90 instruction files. [instruction-lint-20261109T194243-jay-flowers] In the `opsx/full-lesson-proposals` review, pre-flight placed all 16 warnings outside the branch diff, but the scoped run found IL-030/IL-031 token-budget warnings in both changed command files. [instruction-lint-20261110T195033-jay-flowers]

An exit status of zero and an empty `delta.files` are not evidence of cleanliness when the caller’s diff manifest names changed instruction files: the Divisor Linguist checkout may be pinned to the PR base, with the head commit absent from the local object store. [instruction-lint-20261109T202730-jay-flowers, instruction-lint-20261116T093552-jay-flowers] Disclose the missing lint coverage in the review summary, check instruction clarity directly in the manifest chunks retrieved through `read_diff_chunk`, and cross-check tool contracts against the plugin source. [instruction-lint-20261109T202730-jay-flowers, instruction-lint-20261116T093552-jay-flowers] Derive review anchors from the new-side hunk start and added-line offsets rather than from the on-disk base version. [instruction-lint-20261116T093552-jay-flowers]

Changed-file scope is not changed-line scope: `--base` with `--changed` can report whole-file IL-030/IL-031 findings at line 1 and IL-050 findings on paragraphs the diff did not touch. [instruction-lint-20261114T235820-jay-flowers, instruction-lint-20261116T092005-jay-flowers] Report a whole-file budget finding when changed lines grew the measured quantity, and distinguish a pre-existing overage from one the change worsened. [instruction-lint-20261114T235820-jay-flowers] For IL-050, compare the anchor with the diff hunks and check the counterpart copies at base; if the duplication fully pre-exists, disclose that it was excluded under changed-line confinement rather than moving the anchor. [instruction-lint-20261114T235820-jay-flowers, instruction-lint-20261116T092005-jay-flowers] On PR #1145, the paragraph at `uf.run-pipeline-plan.md:131` already mirrored three other commands, and the segmentation change that skipped full-line HTML comments did not affect the match because none of the copies had an adjacent comment. [instruction-lint-20261116T092005-jay-flowers]

## CLI filters and self-describing output

Keep the strict `--only` check: exit status 2 for a path that matches no lintable file prevents a typo from silently filtering away findings. [instruction-lint-20261107T160731-jay-flowers] Before handing a diff-driven path list to that filter, remove deleted and renamed-away paths that no longer exist in the working tree; otherwise one missing path can turn the entire scoped run into a tool failure and suppress evidence for every remaining file. [instruction-lint-20261107T160731-jay-flowers] Review deletions separately for issues such as references that now point to missing files. [instruction-lint-20261107T160731-jay-flowers]

The `.uf/scripts/instruction-lint` wrapper uses `UF_PREFLIGHT_PROJECT_ROOT` to resolve the linter and `node_modules`, but passes `--root "$PWD"` to select the tree being linted, so a merge-base baseline and the primary checkout can share a toolchain. [instruction-lint-20261107T202322-jay-flowers] Emit the resolved input root, filter scope, and tool version in the `--json` envelope itself; context attached by wrappers or reviewer personas does not make a raw saved capture attributable. [instruction-lint-20261107T202322-jay-flowers]

## Fence validation and remediation

Validate fence balance per artifact and report an odd marker count or unterminated final fence as an error. [instruction-lint-20261108T180831-jay-flowers] A stray marker flips the linter’s prose/code state, so it can skip real prose and scan code examples as prose; treat a clean scoped result on an odd-parity artifact as a tool failure, not evidence. [instruction-lint-20261108T180831-jay-flowers] On PR #959, a doubled closing fence left `.opencode/agents/divisor-linguist.md` with 7 markers, and the scoped run reported no errors or warnings while treating about 120 lines of prose as fenced. [instruction-lint-20261108T180831-jay-flowers]

Do not clear IL-021 marker/body mismatches by changing a rule’s RFC 2119 force: reclassification is a governance gate reserved for a recorded maintainer decision, as documented in ADR-003. [instruction-lint-20261109T212618-jay-flowers] Baseline cleanup can rewrite IL-022/IL-023 wording when the rewrite preserves the existing normative force. [instruction-lint-20261109T212618-jay-flowers]

When remediating deployed wording, search the repository for every copy, including fenced templates and scaffold mirrors, because IL-023-class prose checks exempt fenced content. [instruction-lint-20261109T212626-jay-flowers] PR #1001 fixed “language appropriate to” in four deployed files but missed the Step 6 `taskstoissues` guardrails template at `uf.init.md:815` and its mirror under `internal/scaffold/assets`, even though ADR-002 designates Step 6 as the source of truth. [instruction-lint-20261109T212626-jay-flowers]

## Near-duplicate detection

Separate candidate retrieval from verification in `checkDuplicates`: a shingle appearing in *m* paragraphs is walked *m* times and can admit roughly *m*² candidate pairs, while verification recomputes full-shingle Jaccard for each retrieved pair. [instruction-lint-20261106T202500-jay-flowers] Skip posting lists longer than `MAX_POSTING = 64` only during retrieval to bound the scan at O(n·k·cap); keep all shingles in verification so the score for any retrieved pair is unchanged. [instruction-lint-20261106T202500-jay-flowers] At a Jaccard threshold of 0.85 over paragraphs of 40 or more words, common shingles are treated like search stop words: they offer little discrimination, but suppressing them can still affect which pairs reach verification. [instruction-lint-20261106T202500-jay-flowers]

Pair capped retrieval with an O(n) exact-duplicate pass keyed on a sorted shingle-set hash or normalized-text hash, so verbatim copies can still cluster when every shared shingle is over the cap. [instruction-lint-20261106T202500-jay-flowers] Test that exact copies still cluster above the cap, and separately pin the accepted recall cliff: near-identical copies that share only over-cap shingles produce no candidates and no finding. [instruction-lint-20261106T202500-jay-flowers] Name that recall cliff in a code comment so the missing findings are understood as intentional boilerplate filtering rather than a guarantee of complete recall. [instruction-lint-20261106T202500-jay-flowers]
