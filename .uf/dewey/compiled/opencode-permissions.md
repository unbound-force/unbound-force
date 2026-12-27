---
topic: opencode-permissions
tier: draft
compiled_at: 2026-12-27T23:25:09Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - opencode-permissions-20261106T175302-jay-flowers
  - opencode-permissions-20261106T201652-jay-flowers
  - opencode-permissions-20261108T180806-jay-flowers
  - bash-permissions-20261102T050949-jay-flowers
  - bash-permissions-20261102T050952-jay-flowers
  - permission-gating-20261102T050954-jay-flowers
  - permission-rules-20261102T050956-jay-flowers
  - agent-wedge-20261030T212253-jay-flowers
---

# opencode-permissions

## Bash rule order and exact matching

OpenCode evaluates `bash` permission globs in frontmatter insertion order, and the last matching rule wins, so put broad rules first and narrow exceptions last. [opencode-permissions-20261106T175302-jay-flowers]

A prefix allow such as `git diff*` is not a read-only permission: it matches `git diff --output`, which can write a file despite `edit: deny`. [opencode-permissions-20261106T175302-jay-flowers, opencode-permissions-20261106T201652-jay-flowers] Narrowing the allow to `git diff --name-only*` does not fix the problem, because the trailing `*` still matches appended flags. [opencode-permissions-20261106T175302-jay-flowers] The broader `git diff*` pattern also matches `git difftool --extcmd`, which permits arbitrary command execution. [opencode-permissions-20261106T201652-jay-flowers]

To block the output flag with a compensating deny, first verify that the matcher supports mid-string globs, then place `*--output*` as the final entry in the `bash` map so a later allow cannot override it. [opencode-permissions-20261106T175302-jay-flowers] Alternatively, use exact-match entries without a trailing `*` and update the command fallbacks in the agent body to use the permitted forms. [opencode-permissions-20261106T175302-jay-flowers]

## Gate every accepted CLI flag form

OpenCode matches Bash permission globs against the full command line, so `gh api * -f *` requires a literal space after `-f`. [permission-rules-20261102T050956-jay-flowers] Cobra/pflag CLIs such as `gh` accept glued shorthand values: `-ftitle=x` is equivalent to `-f title=x`. [bash-permissions-20261102T050949-jay-flowers] In unbound-force issue #569, spaced-only `-f` and `-F` rules missed glued request fields, leaving the broader `"gh api*": "allow"` rule in effect; because `gh api` defaults to POST when request fields are present, the mutation ran without prompting. [bash-permissions-20261102T050952-jay-flowers, permission-gating-20261102T050954-jay-flowers]

Put the wildcard directly after the short flag (`-f*`, `-F*`): it can absorb a space, an attached value, or an equals sign and value. [bash-permissions-20261102T050949-jay-flowers, bash-permissions-20261102T050952-jay-flowers] For example, `gh api * -f*` covers both spaced and glued fields; if it also matches flag-shaped input, prompting is the safer default for a mutation gate. [permission-rules-20261102T050956-jay-flowers]

Check spaced, glued, equals, and applicable case variants for every flag class, not just method flags. [bash-permissions-20261102T050952-jay-flowers, permission-rules-20261102T050956-jay-flowers] The refine-bash-permissions rules for unbound-force #531 covered glued `-X` method flags and equals forms for `--field` and `--raw-field`, but left short data flags spaced-only. [bash-permissions-20261102T050952-jay-flowers] The spec reflected the same gap: FR-002 included glued `-XPOST` scenarios, while FR-003 had no glued short-data-flag scenario. [permission-gating-20261102T050954-jay-flowers]

When triaging a report about machine-local or gitignored configuration, corroborate the quoted rules against the canonical spec, design artifacts, and CHANGELOG rather than the local file; `opencode.json` is gitignored in fork workspaces. [permission-gating-20261102T050954-jay-flowers]

## Verify the cumulative head of stacked PRs

A security learning recorded in an upper PR does not fix files inherited from a lower PR; verify each branch’s actual head and its cumulative diff against the merge base. [opencode-permissions-20261106T201652-jay-flowers] In unbound-force PR #959, `divisor-determinism.md` had been switched to exact-match entries for the Git rules, but `divisor-linguist.md:11`, inherited from PR #958, still carried the trailing-star allow. [opencode-permissions-20261106T201652-jay-flowers]

Before opening a PR, search the cumulative branch head for the offending pattern behind every security learning that names a file and line. [opencode-permissions-20261106T201652-jay-flowers] If the same tree does not contain the fix, treat the finding as open even if the learning is already documented. [opencode-permissions-20261106T201652-jay-flowers]

## Test every persona with a Bash allow

Permission-hardening tests should discover all files matching `.opencode/agents/*.md` and verify that every frontmatter with a Bash allow ends its `bash` map with the required metacharacter denies, after all allows. [opencode-permissions-20261108T180806-jay-flowers] In unbound-force PR #959, `instruction-lint-preflight.test.ts` checked only `divisor-linguist.md`, so it stayed green when `divisor-determinism.md` shipped trailing-star Node allows without the terminal `*;*`, `*|*`, `*>*`, and `*$(*` denies. [opencode-permissions-20261108T180806-jay-flowers]

## Keep delegated work clear of permission asks

OpenCode child sessions with a parent cannot answer permission asks, so a tool call that triggers an ask, such as reading a file outside the workspace, stalls the child until it times out. [agent-wedge-20261030T212253-jay-flowers] On reading-stone on 2026-10-30, agents following convention-pack rules FA-003 and FA-004 read sibling repositories under `~/Projects/github/unbound-force/<sibling>`, stalling the delegated `uf.unleash` child for 30 minutes and returning only `DELEGATE_FAILED` with no pointer to the child session. [agent-wedge-20261030T212253-jay-flowers]

The unbound-force fix, shipped as `quick/sibling-evidence-agent-guidance`, directs agents to declared in-workspace resources: `.uf/sibling-repos.yaml`, the origin-verified and commit-pinned `acquire_sibling_evidence` tool, `.uf/sibling-clones/<name>/`, and `.uf/sibling-cache/<name>/`. [agent-wedge-20261030T212253-jay-flowers] That guidance is recorded in convention-pack rule FA-005, research steps in the specify, plan, and pipeline commands, and the “Sibling Repositories” section of `AGENTS.md`. [agent-wedge-20261030T212253-jay-flowers]

Include `child_session_id` in `DELEGATE_FAILED` and `DELEGATE_CANCELLED` envelopes so a stalled child can be diagnosed. [agent-wedge-20261030T212253-jay-flowers] When a delegated child times out with `DELEGATE_FAILED`, use `child_session_id` to inspect the child session before assuming the work never ran: the reading-stone child had completed all edits before its timeout fired. [agent-wedge-20261030T212253-jay-flowers]
