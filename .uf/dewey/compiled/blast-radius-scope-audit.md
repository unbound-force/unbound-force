---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - opencode-v2-migration-20261102T010044-jay-flowers
  - review-tooling-20261103T105812-jay-flowers
topic: blast-radius-scope-audit
---

## opencode-v2-migration-20261102T010044-jay-flowers

Triaging unbound-force#798 (OpenCode v2 Phase 0 spike) against the repo verified the issue's named Bun risk but revealed it is under-scoped: beyond createBunYamlParser (.opencode/lib/reviewer-manifest.ts:166, consumed by review-dispatch, uf-workflow, and invoke-agent), production code in .opencode/plugins/review-dispatch/index.ts invokes Bun.spawn directly for every gh-CLI subprocess call (runGhCommand and its siblings, ~line 7614 onward — 45 Bun.* matches suite-wide). If the OpenCode v2 plugin runtime is node rather than bun, both Bun.YAML and Bun.spawn break, so a v2 runtime audit keyed only to "replace YAML parsing" would miss the subprocess surface. The "confirm the v2 plugin runtime (bun vs node)" check should enumerate all Bun.* call sites, not just the parser. Mitigations already in the tree to extend: the Node-side vitest suite ships Bun shims (.opencode/test/helpers/bun-runtime.ts, gh-spawn-mock.ts, yaml-subset.ts) and createBunYamlParser fails closed with an explicit "Bun.YAML.parse is unavailable; reviewer manifest parsing requires Bun 1.3.x or newer" error — a Node-compat seam pattern that already exists.

## review-tooling-20261103T105812-jay-flowers

When a PR edits files that have byte-identical scaffold twins (e.g. `.opencode/plugins/<name>/index.ts` and `internal/scaffold/assets/opencode/plugins/<name>/index.ts`), reviewers can verify twin parity deterministically from the diff headers alone: each file section of a git diff carries an `index <old-blob>..<new-blob>` line, and matching new-blob hashes across both file sections prove byte-identity without reading or diffing the file contents a second time. Applied to unbound-force PR #927 (fix-uf-finale-ci-poll-gh-schema): `.opencode/plugins/uf-finale/index.ts` and its scaffold twin both showed `index a3591437..74b97f23`, and `.opencode/plugins/review-dispatch/index.ts` plus its twin both showed `index 2b78ac4b..8f26f5d7` — parity confirmed with zero extra chunk retrievals. Caveats: the proof holds when both twins are modified in the same diff; if only one twin of a known pair appears in the changed-file list, parity is broken and is a review finding (the scaffold drift tests would also fail in CI).

