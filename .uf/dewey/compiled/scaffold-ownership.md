---
topic: scaffold-ownership
tier: draft
compiled_at: 2026-12-14T09:58:15Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-ownership-20261031T183148-jay-flowers
  - scaffold-ownership-20261102T035446-jay-flowers
  - scaffold-ownership-20261102T035448-jay-flowers
  - scaffold-ownership-20261102T040932-jay-flowers
  - scaffold-ownership-20261102T040940-jay-flowers
---

# scaffold-ownership

## Ownership and overwrite rules

The scaffold taxonomy distinguishes tool-owned, project-owned, and user-owned files, but `isToolOwned` is a boolean: it cannot distinguish project-owned from user-owned files. [scaffold-ownership-20261031T183148-jay-flowers]

Project-owned and user-owned files survive plain `uf init` re-runs, but `isToolOwned=false` does not protect them from `--force`. [scaffold-ownership-20261102T035446-jay-flowers] In `internal/scaffold/scaffold.go`, the `isNeverOverwrite` guard runs before the force branch, so `--force` can reset every scaffold asset to its canonical content except the permanently protected `.specify/memory/constitution.md`. [scaffold-ownership-20261102T035446-jay-flowers, scaffold-ownership-20261102T040940-jay-flowers]

Check any claim about force protection against `isNeverOverwrite`, not `isToolOwned`. [scaffold-ownership-20261102T035446-jay-flowers] Issue #649 triage found two misleading examples in `scaffold.go`: the comment for `uf/review-matrix.yaml` implies that force cannot replace it, and the stale-command-reference warning says force re-scaffolds only tool-owned files. [scaffold-ownership-20261102T035446-jay-flowers] The documented contract in `docs/configuration.md` is that the matrix survives plain re-init and is reset to canonical only by `--force`. [scaffold-ownership-20261102T035446-jay-flowers]

## Keep test labels aligned with the taxonomy

When a change introduces or revises the ownership taxonomy, update the classification comments in test tables in the same change. [scaffold-ownership-20261031T183148-jay-flowers] In #884, the flipped `TestIsToolOwned` row for `uf/reviewer-capabilities.yaml` retained the adjacent row’s “User-owned” label even though `docs/architecture.md`, `docs/configuration.md`, and the production comment for `isToolOwned` classified it as project-owned. [scaffold-ownership-20261031T183148-jay-flowers] The row comment is the only part of the test that records that distinction, so a passing boolean assertion cannot catch a stale ownership label. [scaffold-ownership-20261031T183148-jay-flowers]

## Make schema drift visible

For structural config whose consumer branches on `version:`, skip-if-present ownership needs either a scaffold-time warning when the on-disk file differs from the canonical copy or an explicit consumer error on version mismatch. [scaffold-ownership-20261102T035448-jay-flowers] Silently accepting both versions leaves repositories on old schemas without telling users that behavior or policy may differ from the current defaults. [scaffold-ownership-20261102T035448-jay-flowers]

Issue #649 illustrates the failure mode: a v2 `uf/review-matrix.yaml` with inline model identities survives plain re-init while the canonical matrix is v3. [scaffold-ownership-20261102T035446-jay-flowers, scaffold-ownership-20261102T035448-jay-flowers] The scaffold skip path records a `Skipped` disposition with a generic force hint but does not compare the on-disk matrix with the canonical copy. [scaffold-ownership-20261102T035446-jay-flowers] At dispatch time, the review-dispatch plugin’s Zod union accepts both v2 and v3, so stale configuration can degrade dispatch without a version error. [scaffold-ownership-20261102T035448-jay-flowers] The reviewer-capabilities work in #884/#886 shows a fail-closed alternative: the consumer names the missing entry and the exact file to edit. [scaffold-ownership-20261102T035448-jay-flowers]

## Explain why each file was skipped

Distinguish permanently protected files, tool-owned files whose content is already identical, and project- or user-owned files preserved by plain re-init. [scaffold-ownership-20261102T040932-jay-flowers, scaffold-ownership-20261102T035446-jay-flowers] The constitution protection added in #495 put protected skips in the same undifferentiated `Result.Skipped` bucket, so `printSummary` tells users to “use --force to overwrite” a file the flag cannot overwrite. [scaffold-ownership-20261102T040932-jay-flowers] Give permanently protected files a distinct explanation, such as “protected: governance file, never overwritten,” and keep them in `Result.Skipped` as required by SC-001 by annotating the reason or tracking protection in parallel. [scaffold-ownership-20261102T040932-jay-flowers, scaffold-ownership-20261102T040940-jay-flowers]

When adding a protection class, audit the result model, summary templates, flag help, and website ownership docs together. [scaffold-ownership-20261102T040932-jay-flowers, scaffold-ownership-20261102T040940-jay-flowers] Replace blanket claims such as “Overwrite all existing files” with the actual scope: all scaffold assets except those guarded by `isNeverOverwrite`. [scaffold-ownership-20261102T040932-jay-flowers, scaffold-ownership-20261102T040940-jay-flowers]

## Open Conflicts

- **Implemented behavior and maintainer decision:** During #585 triage, the maintainer confirmed that the constitution’s protection from `--force` is intentional and chose to fix the messaging. [scaffold-ownership-20261102T040940-jay-flowers]
- **In-flight specification:** The `fix-constitution-scaffold` OpenSpec change still says in FR-003 that “Force mode overwrites constitution”; that requirement needs reconciliation before the messaging fix lands. [scaffold-ownership-20261102T040940-jay-flowers]
