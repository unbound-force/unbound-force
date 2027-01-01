---
topic: git-tooling
tier: draft
compiled_at: 2026-12-20T20:25:06Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - git-tooling-20261105T144524-jay-flowers
  - git-tooling-20261105T163854-jay-flowers
  - git-tooling-20261105T163856-jay-flowers
  - git-tooling-20261107T165845-jay-flowers
  - git-20261105T195801-jay-flowers
  - git-20261105T195805-jay-flowers
  - git-choreography-20261105T195803-jay-flowers
  - git-choreography-20261105T195807-jay-flowers
  - git-tool-hardening-20261103T213118-jay-flowers
  - git-tool-hardening-20261103T213121-jay-flowers
  - gitignore-20261214T003151-jay-flowers
  - input-validation-20261107T165843-jay-flowers
  - plugin-testing-20261108T171722-jay-flowers
---

# git-tooling

## Force-push leases

Git ignores `--force-if-includes` when `--force-with-lease` carries an explicit expected value; the flag only adds protection to the ref-only form, `--force-with-lease=<ref>`. [git-tooling-20261105T144524-jay-flowers]

In explicit-lease mode, callers must record `expected_sha` before any fetch that could move the remote-tracking ref. [git-tooling-20261105T144524-jay-flowers] Before pushing, verify that the value resolves to a local commit with `rev-parse --verify <sha>^{commit}` and return `EXPECTED_SHA_UNKNOWN` if verification fails. [git-tooling-20261105T144524-jay-flowers] By default, pair the ref-only lease with `--force-if-includes`. [git-tooling-20261105T144524-jay-flowers]

The default lease uses the current remote-tracking value, so a background fetch can move that value; `--force-if-includes` rejects the push if the fetched tip has not been integrated locally. [git-tool-hardening-20261103T213121-jay-flowers]

## Push argument validation

Validate `branch` and `remote` separately: hierarchical branch names such as `feat/x` and `quick/name` require `/`, but a slash-bearing push target such as `/tmp/repo` can be interpreted by Git as a local repository path rather than a configured remote. [git-tooling-20261105T163854-jay-flowers, git-tooling-20261105T163856-jay-flowers] Reusing `PushRefNameSchema` without narrowing it can silently copy commits to a local repository, while banning `/` in the shared schema would break valid branch pushes. [git-tooling-20261105T163856-jay-flowers]

Derive `RemoteNameSchema` from the shared guard, apply it to every `remote` field, and keep the separate `:` rejection that blocks URLs. [git-tooling-20261105T163854-jay-flowers] Match the full rejection set of Git’s `valid_remote_nick`: reject empty names, `.` and `..`, and directory separators. [git-tooling-20261107T165845-jay-flowers] A slash-only check misses `.` and `..`, which Git can resolve to the current and parent repositories. [git-tooling-20261107T165845-jay-flowers]

Reject malformed targets at parse time with `INVALID_INPUT` rather than querying `git remote`; unknown but well-formed remote names can fail at push time. [git-tooling-20261105T163854-jay-flowers] Add an `INVALID_INPUT` table row for each rejected shape, including `/tmp/repo`, the empty string, `.`, and `..`. [git-tooling-20261105T163854-jay-flowers, git-tooling-20261107T165845-jay-flowers]

For both `git_push` and `git_push_force_with_lease`, reject ref-name arguments with a leading `-`, whitespace, or the refspec separator `:`; passing an argv array prevents shell injection but does not prevent Git from interpreting an argument as an option. [git-tool-hardening-20261103T213118-jay-flowers] Return `BRANCH_MISMATCH` unless `symbolic-ref -q HEAD` reports exactly `refs/heads/<branch>`, and fail closed on detached HEAD. [git-tool-hardening-20261103T213118-jay-flowers]

When a guard cites an external validation model, implement every rejection rule relevant to the failure mode or document why it is out of scope, and test the model’s boundary values explicitly. [input-validation-20261107T165843-jay-flowers] Rejecting path-like push targets matters because a local push can run the target repository’s hooks with the pusher’s privileges. [input-validation-20261107T165843-jay-flowers]

## Keeping schema changes in sync

When tightening a tool-argument schema, update the schema refinement, the `INVALID_INPUT` table, the byte-identical scaffold mirror under `internal/scaffold/assets/opencode/`, and every artifact that restates the rule, including the pinning openspec delta and the CHANGELOG entry. [git-tooling-20261107T165845-jay-flowers] Drift tests enforce scaffold identity, but stale wording in the other artifacts can reintroduce the validation gap in a future implementation. [git-tooling-20261107T165845-jay-flowers]

For the workflow plugin, mirror changes from `.opencode/plugins/uf-workflow/index.ts` to `internal/scaffold/assets/opencode/plugins/uf-workflow/index.ts`; changing only the canonical copy fails the drift tests. [input-validation-20261107T165843-jay-flowers]

## Divergence checks after URL fetches

When `git fetch <url> <ref>` fetches a tip without an explicit destination ref, it records the tip in `FETCH_HEAD` without creating or updating a remote-tracking ref. [git-20261105T195801-jay-flowers, git-20261105T195805-jay-flowers, git-choreography-20261105T195803-jay-flowers, git-choreography-20261105T195807-jay-flowers] Neither `git status` nor `@{upstream}` reads `FETCH_HEAD`, so an upstream-based divergence check can miss the fetched state. [git-choreography-20261105T195803-jay-flowers] This can happen after `gh pr checkout` of a cross-fork PR when the fork is not configured as a named remote and `branch.<name>.remote` holds its URL. [git-20261105T195801-jay-flowers, git-choreography-20261105T195807-jay-flowers]

For a pre-push gate whose target may be a URL, run `git rev-list --left-right --count HEAD...FETCH_HEAD` immediately after fetching the target ref, before another fetch replaces `FETCH_HEAD`. [git-20261105T195805-jay-flowers, git-choreography-20261105T195807-jay-flowers] The tab-separated counts are local-only commits on the left and remote-only commits on the right; a nonzero right-hand count means an ordinary push to the fetched tip would not be a fast-forward. [git-20261105T195805-jay-flowers, git-choreography-20261105T195807-jay-flowers]

In PR #955, feedback item 3 identified this failure in `/uf.address-feedback` Section 4.4: the gate relied on `git status` even though Section 1.2.1 allows `HEAD_REMOTE` to be a URL. [git-20261105T195805-jay-flowers, git-choreography-20261105T195803-jay-flowers] The `uf.rebase-pr` Phase 3 workflow and its OpenSpec requirement already use `FETCH_HEAD` for URL-fetched PR heads. [git-choreography-20261105T195803-jay-flowers]

## Self-ignoring scaffold files

Inside `.opencode/.gitignore`, either `.gitignore` or `/.gitignore` matches the ignore file itself, while `package.json` or `/package.json` matches the plugin manifest in the same directory. [gitignore-20261214T003151-jay-flowers] OpenCode plugin activation wrote these patterns, keeping the untracked scaffold-deployed ignore file out of commits in the case documented by unbound-force issue #1465 and PR #1467. [gitignore-20261214T003151-jay-flowers]

Detect and repair this in tool code: `uf doctor` runs `env LC_ALL=C git -C <dir> check-ignore -q -- .opencode/.gitignore`, reports Warn for exit 0 (ignored) and Pass for exit 1 (not ignored), and checks for the locale-stable not-a-repository diagnostic before handling other errors. [gitignore-20261214T003151-jay-flowers] In the scaffold merge path, normalize trailing carriage returns and remove only lines exactly equal to `.gitignore`, `/.gitignore`, `package.json`, or `/package.json`; do not use substring or case-insensitive matching, so other user patterns survive. [gitignore-20261214T003151-jay-flowers]

## Testing Git command behavior

Mocked `GitExec` tests verify the argv issued, not whether Git accepts it or how it interprets pathspecs; the registration-only `scratch-smoke` layer does not exercise that behavior either. [plugin-testing-20261108T171722-jay-flowers] For example, `git reset -- <pathspec>` can fail with “pathspec did not match any files” when nothing under the path is in the index, as can happen on a fresh checkout. [plugin-testing-20261108T171722-jay-flowers] When a plugin adds a new Git command sequence, use real-Git integration tests in a temporary repository to cover the no-match case, a path that exists but is untracked, and a pre-staged path. [plugin-testing-20261108T171722-jay-flowers]
