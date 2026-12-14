---
topic: review-process
tier: draft
compiled_at: 2026-12-14T09:55:42Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - review-process-20261027T182841-jay-flowers
  - review-process-20261030T140016-jay-flowers
  - review-process-20261105T160435-jay-flowers
  - review-process-20261109T135506-jay-flowers
---

# review-process

## Verify which revision you’re reviewing

Before using local file reads or grep to verify feedback on an unmerged PR, confirm that the checked-out commit matches the PR head; inspect `.git/HEAD` and check for artifacts introduced by the PR as a sanity check. [review-process-20261105T160435-jay-flowers, review-process-20261109T135506-jay-flowers] If the checkout is at the base ref, a missing new file or a match for a removed value describes the base, not the proposed change; verify the change against the caller-provided diff and parent-verified facts instead. [review-process-20261105T160435-jay-flowers, review-process-20261109T135506-jay-flowers]

In PR #949, the local checkout lacked both `.opencode/test/read-dispatch-artifact.test.ts` and the reader registration added by the PR; the complete `read_diff_chunk` results, one chunk per file, were authoritative. [review-process-20261105T160435-jay-flowers] In PR #972, the Divisor checkout was on `refs/heads/main`, while diff head `b702d429` carried the repin; grep for the removed SHA `8bdfb59` matched only the base-state workflow and pre-existing untracked Dewey learnings, not evidence that the fix was missing. [review-process-20261109T135506-jay-flowers]

## Check committed artifacts in uncommitted-local reviews

An uncommitted-local diff omits artifacts already committed on the feature branch, but the working tree contains both HEAD and uncommitted changes. [review-process-20261027T182841-jay-flowers] Read the working-tree file before either flagging a required documentation artifact as missing or accepting a review-context assertion that it exists. [review-process-20261027T182841-jay-flowers] In the replicator-version-floor review, the required entry was committed in HEAD `4b3d0fe0` and absent from the uncommitted-local diff; reading `CHANGELOG.md` lines 9–32 confirmed it was present and prevented a false finding. [review-process-20261027T182841-jay-flowers]

## Fix defects rather than just documenting them

Treat a review-council advisory recorded in a Dewey learning as known but unresolved unless the PR also fixes the defect. [review-process-20261030T140016-jay-flowers] In PR #874, the `TMPDIR` restore and the extraction of a helper into the shared test harness created in that PR were recorded in `.uf/dewey/learnings` but shipped unfixed, so a follow-up review raised them again as MEDIUM findings. [review-process-20261030T140016-jay-flowers] When the fix is smaller than the learning that records it, apply the fix in the same PR and keep the learning focused on the transferable insight. [review-process-20261030T140016-jay-flowers]
