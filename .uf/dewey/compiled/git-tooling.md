---
topic: git-tooling
tier: draft
compiled_at: 2026-12-14T09:42:40Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - git-tooling-20261105T144524-jay-flowers
  - git-tooling-20261105T163854-jay-flowers
  - git-tooling-20261105T163856-jay-flowers
  - git-tooling-20261107T165845-jay-flowers
---

# git-tooling

## Force-push leases

Git ignores `--force-if-includes` when `--force-with-lease` carries an explicit expected value; the flag only adds protection to the ref-only form, `--force-with-lease=<ref>`. [git-tooling-20261105T144524-jay-flowers]

In explicit-lease mode, callers must record `expected_sha` before any fetch that could move the remote-tracking ref. [git-tooling-20261105T144524-jay-flowers] Before pushing, verify that the value resolves to a local commit with `rev-parse --verify <sha>^{commit}` and return `EXPECTED_SHA_UNKNOWN` if verification fails. [git-tooling-20261105T144524-jay-flowers] By default, pair the ref-only lease with `--force-if-includes`. [git-tooling-20261105T144524-jay-flowers]

## Push argument validation

Validate `branch` and `remote` separately: hierarchical branch names such as `feat/x` and `quick/name` require `/`, but a slash-bearing push target such as `/tmp/repo` can be interpreted by Git as a local repository path rather than a configured remote. [git-tooling-20261105T163854-jay-flowers, git-tooling-20261105T163856-jay-flowers] Reusing `PushRefNameSchema` without narrowing it can silently copy commits to a local repository, while banning `/` in the shared schema would break valid branch pushes. [git-tooling-20261105T163856-jay-flowers]

Derive `RemoteNameSchema` from the shared guard, apply it to every `remote` field, and keep the separate `:` rejection that blocks URLs. [git-tooling-20261105T163854-jay-flowers] Match the full rejection set of Git’s `valid_remote_nick`: reject empty names, `.` and `..`, and directory separators. [git-tooling-20261107T165845-jay-flowers] A slash-only check misses `.` and `..`, which Git can resolve to the current and parent repositories. [git-tooling-20261107T165845-jay-flowers]

Reject malformed targets at parse time with `INVALID_INPUT` rather than querying `git remote`; unknown but well-formed remote names can fail at push time. [git-tooling-20261105T163854-jay-flowers] Add an `INVALID_INPUT` table row for each rejected shape, including `/tmp/repo`, the empty string, `.`, and `..`. [git-tooling-20261105T163854-jay-flowers, git-tooling-20261107T165845-jay-flowers]

## Keeping schema changes in sync

When tightening a tool-argument schema, update the schema refinement, the `INVALID_INPUT` table, the byte-identical scaffold mirror under `internal/scaffold/assets/opencode/`, and every artifact that restates the rule, including the pinning openspec delta and the CHANGELOG entry. [git-tooling-20261107T165845-jay-flowers] Drift tests enforce scaffold identity, but stale wording in the other artifacts can reintroduce the validation gap in a future implementation. [git-tooling-20261107T165845-jay-flowers]
