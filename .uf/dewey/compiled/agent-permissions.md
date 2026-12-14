---
topic: agent-permissions
tier: draft
compiled_at: 2026-12-14T09:17:36Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - agent-permissions-20261106T175259-jay-flowers
  - agent-permissions-20261106T202500-jay-flowers
  - agent-permissions-20261107T202326-jay-flowers
  - agent-permissions-20261108T185730-jay-flowers
  - agent-permissions-20261108T213301-jay-flowers
  - agent-permissions-20261108T224015-jay-flowers
---

# agent-permissions

## How OpenCode matches bash permissions

OpenCode matches bash permission globs against the full command string, and the last matching rule wins. [agent-permissions-20261106T202500-jay-flowers]

A trailing `*` does not stop at a command or argument boundary: `git diff*` covers both additional arguments to `git diff` and the same-prefix command `git difftool`. [agent-permissions-20261106T175259-jay-flowers, agent-permissions-20261106T202500-jay-flowers]

This matters even with `edit: deny`: `git diff` can write a file through `--output`, and `git difftool` can invoke an external command through `--extcmd`. [agent-permissions-20261106T175259-jay-flowers, agent-permissions-20261106T202500-jay-flowers]

Adding a read-only flag to the allow prefix does not make a trailing-star rule safe: `git diff --name-only*` and `git diff --stat*` still accept an appended output flag. [agent-permissions-20261106T175259-jay-flowers, agent-permissions-20261106T202500-jay-flowers]

## Choose the smallest bash surface

For read-only reviewers that receive their inputs through the dispatch prompt or manifest tools, prefer `bash: deny` outright, following the Divisor precedent. [agent-permissions-20261106T202500-jay-flowers]

When bash access is necessary, limit it to the read-only commands named in the persona’s documentation, and update any fallback instructions in the same commit so they do not direct the persona to commands it cannot run. [agent-permissions-20261106T175259-jay-flowers, agent-permissions-20261106T202500-jay-flowers]

For a deny-by-default persona reading untrusted PR prose, use exact, star-free entries for commands such as `git diff` when a fixed set of invocations suffices, and reserve trailing-star allows for commands without write-capable flags or risky same-prefix subcommands, such as `git status*`. [agent-permissions-20261106T175259-jay-flowers]

Exact entries become brittle when callers need flexible invocations; if a broader prefix allow is necessary, constrain it with both command-specific and terminal denies. [agent-permissions-20261106T202500-jay-flowers]

## Order both layers of denies

Place command-specific denies after the allow they constrain: for a broad `git diff*` allow, keep `git diff --output*` and `git difftool*` below it because those forms do not need shell metacharacters. [agent-permissions-20261106T202500-jay-flowers, agent-permissions-20261107T202326-jay-flowers]

Finish every bash permission map with catch-all denies after the last allow or ask rule: `*>*` and `*<*` for redirection and process substitution, `*|*` for pipes, `*;*` and `*&*` for separators and backgrounding, and `*$(*` plus a backtick-matching glob for command substitution. [agent-permissions-20261106T202500-jay-flowers, agent-permissions-20261108T185730-jay-flowers]

The terminal rules apply across all prefixes, not just the command that motivated the hardening. [agent-permissions-20261106T202500-jay-flowers]

## Treat newlines as a separate boundary

Terminal metacharacter rules alone only cover single-line commands: a subsequent line can contain a command without any of the denied characters. [agent-permissions-20261108T213301-jay-flowers, agent-permissions-20261108T224015-jay-flowers]

In the repository’s `instruction-lint-preflight.test.ts` model, `decide()` compiles globs to anchored regexes with the `s` flag, so a trailing star can span a newline; an unanchored regex model can also accept multiline input by matching only the allowed first line. [agent-permissions-20261108T213301-jay-flowers, agent-permissions-20261108T224015-jay-flowers]

Verify the actual engine’s multiline behavior before relying on these rules for a new allow, and explicitly test an input containing a newline and an otherwise unmatched second line. [agent-permissions-20261108T213301-jay-flowers, agent-permissions-20261108T224015-jay-flowers]

If multiline input can pass, reject it before matching or add a terminal glob that matches a literal newline, using the YAML key `*\n*`, and include that rule in the guard test’s `terminal` list. [agent-permissions-20261108T213301-jay-flowers, agent-permissions-20261108T224015-jay-flowers]

The linguist persona’s residual risk is documented in issue #971, but that acceptance does not carry over to a new allow, especially when an argument such as `--match` is assembled from analysis of untrusted input. [agent-permissions-20261108T213301-jay-flowers]

## Test every persona and every rule relationship

Permission-block tests should assert both that the terminal deny block comes last and that every command-specific deny exists at a higher index than its covering allow. [agent-permissions-20261107T202326-jay-flowers]

In PR #958, checking only the terminal block meant that deleting or moving either command-specific deny could pass the suite while reopening file-write or execution capabilities. [agent-permissions-20261107T202326-jay-flowers]

Discover every `.opencode/agents/*.md` file that declares a bash map rather than testing a single precedent persona. [agent-permissions-20261108T185730-jay-flowers]

PR #959 tested only `divisor-linguist.md` while adding trailing-star `node` allows to `divisor-determinism.md` without terminal denies, even though its `--match` argument was composed from untrusted diff text; `divisor-curator.md` already failed the same convention. [agent-permissions-20261108T185730-jay-flowers]

Keep a multiline decision case alongside the metacharacter cases: PR #959’s DDP-FR-004 test covered metacharacters but did not test newlines. [agent-permissions-20261108T224015-jay-flowers]
