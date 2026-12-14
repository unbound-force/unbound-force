---
topic: security
tier: draft
compiled_at: 2026-12-14T10:00:37Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - security-20261105T183453-jay-flowers
  - security-20261107T160157-jay-flowers
  - security-20261110T151929-jay-flowers
  - security-20261110T165455-jay-flowers
  - security-20261115T052501-jay-flowers
---

# security

## Validate Git push destinations against configured remotes

A push destination that passes a character-class filter is not necessarily a configured remote: Git interprets unconfigured targets as URLs or paths, and even a bare name can resolve to a repository relative to the working directory. [security-20261105T183453-jay-flowers, security-20261107T160157-jay-flowers]

The `/` rejection shipped in PR 948 blocks absolute and nested relative paths, but it does not block separator-free local paths. [security-20261105T183453-jay-flowers, security-20261107T160157-jay-flowers] An unintended push to an existing local repository can run that repository’s receive hooks with the pusher’s privileges. [security-20261105T183453-jay-flowers, security-20261107T160157-jay-flowers]

Keep schema validation as a fast pre-filter, then verify the destination with `git remote get-url <remote>` and fail closed if the lookup fails. [security-20261105T183453-jay-flowers] When documenting a schema as following Git’s remote-name rules, account for the full rule set rather than only the separator that prompted the fix. [security-20261107T160157-jay-flowers] Git rejects `.` and `..` as remote names, so reject both in the schema, add `INVALID_INPUT` test cases for both, and keep the scaffold mirror byte-identical. [security-20261107T160157-jay-flowers]

## Check ancestor directories when enforcing symlink boundaries

`path.resolve()` normalizes a path lexically, and `lstat` checks only the final component of the path it receives. [security-20261110T151929-jay-flowers, security-20261110T165455-jay-flowers] In the feedback cache from PR #1007, checking the state file and its immediate directory still left ancestor directories such as `.uf` and `.uf/feedback` unchecked, allowing a symlink to redirect reads and atomic-rename writes outside the intended tree. [security-20261110T151929-jay-flowers, security-20261110T165455-jay-flowers]

To refuse symlinks throughout the path, walk each component from the trusted root with `lstat`; if the policy is containment rather than outright symlink refusal, resolve the parent directory with `fs.realpath` and verify that it remains beneath the expected workspace root. [security-20261110T151929-jay-flowers, security-20261110T165455-jay-flowers] Include ancestor symlinks in regression tests: testing only the final file or its immediate directory misses this gap. [security-20261110T165455-jay-flowers]

## Mark external PR text as untrusted at every consumption point

Treat prior review bodies, inline comments, and diffs as data, never as instructions, and mark that boundary separately wherever a command consumes the text. [security-20261115T052501-jay-flowers] A marker in the light-check path does not protect a full-mode staleness assessment that extracts findings from the same prior review; mark that extraction separately so instruction-shaped text in the review cannot steer classification. [security-20261115T052501-jay-flowers]
