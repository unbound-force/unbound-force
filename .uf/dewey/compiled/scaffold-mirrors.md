---
topic: scaffold-mirrors
tier: draft
compiled_at: 2026-12-14T09:57:54Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-mirrors-20261105T144527-jay-flowers
  - scaffold-mirrors-20261105T174838-jay-flowers
  - scaffold-mirrors-20261105T183457-jay-flowers
  - scaffold-mirrors-20261106T235847-jay-flowers
  - scaffold-mirrors-20261107T191434-jay-flowers
  - scaffold-mirrors-20261107T195540-jay-flowers
  - scaffold-mirrors-20261108T213309-jay-flowers
  - scaffold-mirrors-20261109T202712-jay-flowers
  - scaffold-mirrors-20261110T165458-jay-flowers
---

# scaffold-mirrors

## Verify mirror parity from the diff

In unbound-force, canonical assets under `.opencode/` and `.uf/` have byte-identical embedded copies under `internal/scaffold/assets/` where the scaffold requires them [scaffold-mirrors-20261105T174838-jay-flowers, scaffold-mirrors-20261108T213309-jay-flowers].

For each expected pair, compare the `index <old-blob>..<new-blob>` lines in the Git diff’s file headers: matching post-image blob hashes establish that the resulting bytes match, while matching pre-image hashes also establish that the files started from identical content [scaffold-mirrors-20261105T174838-jay-flowers, scaffold-mirrors-20261107T195540-jay-flowers]. Do not require the entire line to match when one copy is new: in PR #948, the canonical lockfile had `00000000..4c66cfd6` and the existing mirror had `ea7f897b..4c66cfd6`, so their final content matched despite different starting states [scaffold-mirrors-20261106T235847-jay-flowers].

In a manifest-delivered review, retrieve the canonical chunk for substantive review and use the mirror’s header to check parity without fetching or rereading its body [scaffold-mirrors-20261105T183457-jay-flowers, scaffold-mirrors-20261107T191434-jay-flowers]. Search the saved patch for the canonical post-image hash, then confirm it appears in the header for the expected mirror path; if the hashes differ, inspect the mirror rather than assuming the copies are in sync [scaffold-mirrors-20261106T235847-jay-flowers, scaffold-mirrors-20261105T174838-jay-flowers, scaffold-mirrors-20261110T165458-jay-flowers].

## Review examples

- In PR #948, matching hashes verified all four command mirrors (`uf.finale`, `uf.fix-ci`, `uf.rebase-pr`, and `uf.unleash`) and the `uf-workflow` plugin mirror [scaffold-mirrors-20261105T144527-jay-flowers]. The shared blob `0f9560f6` also showed that `SKILL.md` moved from `.opencode/skill/` to `.opencode/skills/` without changing content, despite asymmetric manifest line counts [scaffold-mirrors-20261105T183457-jay-flowers].
- In PR #949, the plugin and schema each showed matching hash pairs across their corresponding canonical, `.uf/`, and embedded locations [scaffold-mirrors-20261105T174838-jay-flowers].
- In PR #1002, both plugin copies showed `abe2a1d5..65e2a498`, and both command copies showed `ee745efd..bd609271` [scaffold-mirrors-20261109T202712-jay-flowers].
- In PR #1007, the command, new library file, and plugin each matched their embedded copies without requiring a reread of the mirror chunk [scaffold-mirrors-20261110T165458-jay-flowers].

## Know what the scaffold tests cover

`TestCanonicalSources_AreEmbedded` walks only `.opencode/commands`, `.opencode/agents`, `.opencode/skills`, and `.opencode/uf/packs` [scaffold-mirrors-20261108T213309-jay-flowers]. When a new persona under `.opencode/agents/` is intended to remain repo-local, check for a `knownNonEmbeddedFiles` entry in `internal/scaffold/scaffold_test.go`, following the `divisor-linguist` and `divisor-determinism` precedents [scaffold-mirrors-20261108T213309-jay-flowers].

The test does not walk `.opencode/lib/`: repo-local CLI files such as `instruction-lint.ts`, `tool-inventory.ts`, and `cli-common.ts` do not need mirrors, while `internal/scaffold/assets/opencode/lib/` mirrors the 14 plugin-support modules [scaffold-mirrors-20261108T213309-jay-flowers].

Use the blob check as direct review evidence, and use `make check` and green CI as independent enforcement evidence for the pairs covered by drift and command-contract tests [scaffold-mirrors-20261106T235847-jay-flowers, scaffold-mirrors-20261107T191434-jay-flowers, scaffold-mirrors-20261110T165458-jay-flowers]. The header check still works when reviewers cannot run the suite or when coverage for a particular pair is uncertain [scaffold-mirrors-20261107T195540-jay-flowers, scaffold-mirrors-20261110T165458-jay-flowers].
