---
topic: review-tooling
tier: draft
compiled_at: 2026-12-14T09:55:59Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - review-tooling-20261029T172414-jay-flowers
  - review-tooling-20261103T105812-jay-flowers
  - review-tooling-20261106T221502-jay-flowers
  - review-tooling-20261107T171003-jay-flowers
---

# review-tooling

## Verify absence with direct reads

The glob tool does not descend into dot-prefixed directories such as `.opencode/`, `.uf/`, and `.github/`, so “No files found” for `.opencode/commands/*.md` or `.uf/dewey/learnings/*.md` does not establish that the files are missing [review-tooling-20261029T172414-jay-flowers, review-tooling-20261107T171003-jay-flowers]. Read a named file by its explicit path before concluding it is missing [review-tooling-20261029T172414-jay-flowers]. If a review finding depends on a `.uf/` path being absent, control-test the glob on a known-populated path under `.uf/` and read the directory directly, which lists entries regardless of ignore rules [review-tooling-20261107T171003-jay-flowers]. A direct directory read revealed `.uf/artifacts/dispatch/` when content grep did not [review-tooling-20261107T171003-jay-flowers].

The grep wrapper has two other pitfalls: passing a file path searches its parent directory rather than just that file, and passing a nonexistent path produces “ripgrep execution failed” rather than an empty result [review-tooling-20261029T172414-jay-flowers]. Separately from glob’s hidden-directory blind spot, ripgrep-backed search that honors `.gitignore` silently skips workspace-state paths ignored by the root `.gitignore`, including `.uf/feedback/`, `.uf/progress/`, `.uf/sibling-clones/`, and `.uf/dewey/cache/` [review-tooling-20261106T221502-jay-flowers]. A no-match result from that search is not evidence of absence under those paths [review-tooling-20261106T221502-jay-flowers].

In the 2026-11-06 iteration-3 review of `chore/dewey-learnings-coffee-20261106`, a repository-wide search for `PLUGIN_TEST_NPM`, `osv_plugin_transitive`, and `checkManifestInstallConsistency` returned matches only under `.uf/dewey/learnings/`, but a direct read confirmed that the ignored `.uf/feedback/pr-957/state.json` contained all three references [review-tooling-20261106T221502-jay-flowers]. When a committed claim names a specific artifact or trace, read that path directly before treating a search miss as a contradiction; when documenting verification, say whether you used a gitignore-filtered search or plain `grep -r` so reviewers can reproduce it [review-tooling-20261106T221502-jay-flowers].

## Verify scaffold twins from diff headers

When both files in a byte-identical scaffold pair are modified in the same Git diff, compare the new-blob hashes in their `index <old-blob>..<new-blob>` headers: matching new-blob hashes establish byte identity without rereading the file contents [review-tooling-20261103T105812-jay-flowers]. In unbound-force PR #927, `.opencode/plugins/uf-finale/index.ts` and its scaffold twin both showed `index a3591437..74b97f23`, while `.opencode/plugins/review-dispatch/index.ts` and its twin both showed `index 2b78ac4b..8f26f5d7`, confirming parity with no extra diff chunk retrievals [review-tooling-20261103T105812-jay-flowers]. If only one file in a known byte-identical pair appears in the changed-file list, flag the scaffold drift as a review finding rather than treating parity as verified; the scaffold drift tests would also fail in CI [review-tooling-20261103T105812-jay-flowers].
