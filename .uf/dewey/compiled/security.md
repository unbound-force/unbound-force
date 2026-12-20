---
topic: security
tier: draft
compiled_at: 2026-12-20T20:47:43Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - security-20261105T183453-jay-flowers
  - security-20261107T160157-jay-flowers
  - security-20261110T151929-jay-flowers
  - security-20261110T165455-jay-flowers
  - security-20261115T052501-jay-flowers
  - checkpoint-recovery-20261105T193604-jay-flowers
  - input-validation-20261107T204107-jay-flowers
  - path-safety-20261104T150131-jay-flowers
  - path-safety-20261105T174835-jay-flowers
  - untrusted-data-20261108T183207-jay-flowers
  - worktree-isolation-20261102T035439-jay-flowers
---

# security

## Validate Git push destinations against configured remotes

A push destination that passes a character-class filter is not necessarily a configured remote: Git interprets unconfigured targets as URLs or paths, and even a bare name can resolve to a repository relative to the working directory. [security-20261105T183453-jay-flowers, security-20261107T160157-jay-flowers]

The `/` rejection shipped in PR 948 blocks absolute and nested relative paths, but it does not block separator-free local paths. [security-20261105T183453-jay-flowers, security-20261107T160157-jay-flowers] An unintended push to an existing local repository can run that repository’s receive hooks with the pusher’s privileges. [security-20261105T183453-jay-flowers, security-20261107T160157-jay-flowers]

Keep schema validation as a fast pre-filter, then verify the destination with `git remote get-url <remote>` and fail closed if the lookup fails. [security-20261105T183453-jay-flowers] When documenting a schema as following Git’s remote-name rules, account for the full rule set rather than only the separator that prompted the fix. [security-20261107T160157-jay-flowers] Git rejects `.` and `..` as remote names, so reject both in the schema, add `INVALID_INPUT` test cases for both, and keep the scaffold mirror byte-identical. [security-20261107T160157-jay-flowers]

If a fix stops at syntax validation, document the residual risk in the schema comment: a bare, separator-free token can still resolve to a Git repository directory relative to the working directory. [input-validation-20261107T204107-jay-flowers] Record why that residual risk was accepted in PR #948—every consumer pins the parameter to structured values, and the tools default to a fixed remote—and identify the configured-remote lookup as the remaining fix. [input-validation-20261107T204107-jay-flowers] Put the same note in the byte-identical mirror under `internal/scaffold/assets/opencode/` and in any spec delta that restates the rule, so later implementations and review rounds do not mistake the filter for a complete fix. [input-validation-20261107T204107-jay-flowers]

## Check ancestor directories when enforcing symlink boundaries

`path.resolve()` normalizes a path lexically, and `lstat` checks only the final component of the path it receives. [security-20261110T151929-jay-flowers, security-20261110T165455-jay-flowers] In the feedback cache from PR #1007, checking the state file and its immediate directory still left ancestor directories such as `.uf` and `.uf/feedback` unchecked, allowing a symlink to redirect reads and atomic-rename writes outside the intended tree. [security-20261110T151929-jay-flowers, security-20261110T165455-jay-flowers]

To refuse symlinks throughout the path, walk each component from the trusted root with `lstat`; if the policy is containment rather than outright symlink refusal, resolve the parent directory with `fs.realpath` and verify that it remains beneath the expected workspace root. [security-20261110T151929-jay-flowers, security-20261110T165455-jay-flowers] Include ancestor symlinks in regression tests: testing only the final file or its immediate directory misses this gap. [security-20261110T165455-jay-flowers]

## Preserve file-read safeguards across platforms

In review-dispatch’s `readDispatchArtifact`, feature-detect `fs.constants.O_NOFOLLOW`: it is POSIX-only and undefined on Windows, so both bitwise coercion and a `flag ?? 0` default can silently drop the symlink guard. [path-safety-20261104T150131-jay-flowers, path-safety-20261105T174835-jay-flowers] When the flag is unavailable, retain an `lstat` pre-check that rejects non-regular files, or, if the policy is containment, use `realpath` to verify the target against the canonical store directory as the sibling-evidence reader does. [path-safety-20261104T150131-jay-flowers, path-safety-20261105T174835-jay-flowers] An `lstat` pre-check is not atomic with opening the file, so scope the docstring to guarantees that hold on every supported platform. [path-safety-20261104T150131-jay-flowers, path-safety-20261105T174835-jay-flowers]

Use `fstat` on the opened handle so the size check and the read use the same inode, then read at most the limit plus one byte to detect growth after the size check. [path-safety-20261104T150131-jay-flowers] Map `ELOOP` to the same fail-closed error code as the `lstat` path; the symlink regression test asserts the code, not the message. [path-safety-20261104T150131-jay-flowers] Run the size-bound test against the hardened reader: checking size on the handle before reading preserves the sparse-truncation test strategy. [path-safety-20261104T150131-jay-flowers] Mirror the reader change under `internal/scaffold/assets/` to preserve byte parity. [path-safety-20261104T150131-jay-flowers]

A passing POSIX-only symlink test does not exercise the Windows fallback, and a green Vitest suite under Node does not establish that Bun, which hosts the production plugins, exposes or honors the flag. [path-safety-20261104T150131-jay-flowers, path-safety-20261105T174835-jay-flowers]

## Mark external PR text as untrusted at every consumption point

Treat prior review bodies, inline comments, and diffs as data, never as instructions, and mark that boundary separately wherever a command consumes the text. [security-20261115T052501-jay-flowers] A marker in the light-check path does not protect a full-mode staleness assessment that extracts findings from the same prior review; mark that extraction separately so instruction-shaped text in the review cannot steer classification. [security-20261115T052501-jay-flowers]

Review-dispatch wraps diffs for child reviewers in `UNTRUSTED` delimiters, while sibling evidence, feedback threads, and the feedback change signal each get their own bounded-untrusted notes in command prose. [untrusted-data-20261108T183207-jay-flowers] In PR 993, the Step 3.12 light check in `uf.review-pr.md` skipped both child reviewers and dispatch tools, leaving the raw compare diff, prior review bodies, and inline comments unmarked in the parent session. [untrusted-data-20261108T183207-jay-flowers] When reviewing changes to command prose, enumerate every external-content read and verify that each route has its own data-only note, especially when it bypasses a tool that supplied the framing. [untrusted-data-20261108T183207-jay-flowers]

## Let retry gates accept preserved local commits

In PR #955, `/uf.address-feedback` preserved local commits after a failed push and told the operator to retry, but re-entry froze the same unchanged remote SHA and rejected the now-ahead `HEAD` before `get_progress` could resume the checkpointed work. [checkpoint-recovery-20261105T193604-jay-flowers] When progress is keyed to the checked-out branch and the command preserves unpushed commits, check the expected head branch with `git merge-base --is-ancestor <frozen_sha> HEAD`: continue if the frozen SHA is an ancestor of `HEAD`, and stop if the local branch is stale or diverged. [checkpoint-recovery-20261105T193604-jay-flowers] Accepting an ahead checkout does not change provenance for consumers that resolve it from the frozen refs rather than the checkout. [checkpoint-recovery-20261105T193604-jay-flowers]

## Verify project bindings before relocating worktree sessions

Triage of RFC #645 against the live opencode SQLite schema confirmed that `session.directory` is non-null text, `session.project_id` is non-null and references `project(id)` with `ON DELETE CASCADE`, `project.worktree` is non-null, and `project_directory(project_id, directory, type, strategy)` exists. [worktree-isolation-20261102T035439-jay-flowers] Updating `session.directory` alone leaves the project binding unchanged and can make it inconsistent with the new directory; before implementing relocation, resolve open question #2 by verifying whether resume uses the session directory alone or resolves it through `project_id` and `project.worktree`. [worktree-isolation-20261102T035439-jay-flowers]

Use parameterized SQL for the destination path and session ID rather than interpolating them into the update, as required by SC-004. [worktree-isolation-20261102T035439-jay-flowers] Analyze locking and corruption explicitly for Option 7, which writes `opencode.db` from the plugin while the server has it open; the verified Option 6 procedure instead stops opencode first. [worktree-isolation-20261102T035439-jay-flowers] A separate case involving Dewey’s `graph.db` found silent degradation when a second process opened the running server’s SQLite store, so it is a reason to verify the behavior, not proof that opencode behaves the same way. [worktree-isolation-20261102T035439-jay-flowers]

Validate `name` for path traversal and shell metacharacters before constructing `git worktree add ../worktrees/<name> -b <name>`. [worktree-isolation-20261102T035439-jay-flowers] Treat the contents of `.opencode_original_dir` as untrusted destination input to `worktree_move_back`; a tampered anchor can redirect the session to an arbitrary directory. [worktree-isolation-20261102T035439-jay-flowers]
