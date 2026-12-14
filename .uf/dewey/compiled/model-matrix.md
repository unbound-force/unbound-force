---
topic: model-matrix
tier: draft
compiled_at: 2026-12-14T09:48:08Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - model-matrix-20261101T134638-jay-flowers
  - model-matrix-20261115T043230-jay-flowers
  - model-matrix-20261115T114031-jay-flowers
  - model-matrix-20261115T221644-jay-flowers
---

# model-matrix

## Keep classifier bypasses inside the cascade

When explicit selection must bypass an auxiliary engine but primary resolution must remain pure, put the bypass predicate in the engine’s entry point rather than at its call sites. [model-matrix-20261101T134638-jay-flowers]

In PR #894, `ClassifierCascade.classify()` in `.opencode/lib/model-matrix.ts` calls `classifierRunState()` to determine whether classification should run. [model-matrix-20261101T134638-jay-flowers] An explicit model, profile, or pack; a yielding agents pin; static plan/tasks kinds; `classifier.enabled: false`; or no configured matrix all yield a not-run state without calling either classifier engine or consulting the cache. [model-matrix-20261101T134638-jay-flowers] The plugin can therefore call `cascade.classify()` unconditionally before `resolveSelection()`, and the not-run reason is recorded in the audit trail. [model-matrix-20261101T134638-jay-flowers] In review, check that new callers cannot accidentally skip the bypass by forgetting a guard. [model-matrix-20261101T134638-jay-flowers]

## Recover from unreachable delegation providers

In the kestrel workspace and on the @coffee workstation, classifier-resolved `uf_delegate_command` calls selected an unreachable endpoint at `models.corp.redhat.com` and failed with “Cannot connect to API.” [model-matrix-20261115T043230-jay-flowers, model-matrix-20261115T221644-jay-flowers] In kestrel, each affected child failed twice with `child_message_error` before doing any work; on @coffee, judgment-classified calls surfaced `DELEGATE_FAILED`. [model-matrix-20261115T043230-jay-flowers, model-matrix-20261115T221644-jay-flowers]

Retry once, then pass a known-reachable model explicitly instead of continuing to retry matrix resolution. [model-matrix-20261115T043230-jay-flowers] The explicit model `enmaas/rits/zai-org/glm-5-3` worked in both environments. [model-matrix-20261115T043230-jay-flowers, model-matrix-20261115T221644-jay-flowers] The delegation audit trail records the override as `selection_source: explicit-model`. [model-matrix-20261115T043230-jay-flowers] On @coffee, a convention pack that resolves to a profile also worked (`pack: "go"` for Go work), and deterministic delegations with `skill` or `skill_absent_reason` bypassed the cascade without either override. [model-matrix-20261115T221644-jay-flowers]

If the task tool reports “Subagent depth limit reached (1),” Swarm worktree parallelism is unavailable at that depth; run `[P]`-marked tasks sequentially through `uf_delegate_command` instead. [model-matrix-20261115T221644-jay-flowers] Clean up any partially created worktree and release any communications reservation before falling back. [model-matrix-20261115T221644-jay-flowers]

## Reload the host after matrix schema changes

A child of a long-lived host can fail with `MATRIX_INVALID` when the host’s loaded `uf-workflow` plugin predates a schema change in `.uf/model-matrix.yaml`. [model-matrix-20261115T114031-jay-flowers] This occurred on `opsx/compaction-storm-on-a-tight-context-mode` after the branch added `selection.footprint_margin_tokens` and `delegation.storm_threshold`: the older schema rejected the top-level `selection` and `delegation` keys. [model-matrix-20261115T114031-jay-flowers] Restart the host or delegate from a fresh session so the plugin loads the extended schema. [model-matrix-20261115T114031-jay-flowers]

For that branch, a temporary workaround was to truncate both `.uf/model-matrix.yaml` and `internal/scaffold/assets/uf/model-matrix.yaml` to the first 46 lines, ending at `classifier: {}`. [model-matrix-20261115T114031-jay-flowers] The omitted knobs were optional and had identical defaults, so the shortened files validated under both the old and new schemas. [model-matrix-20261115T114031-jay-flowers] Instruct the delegate not to touch, stage, or commit either file; after delegation, restore both from `/tmp/opencode/matrix-backup/` and verify that `git diff` is empty. [model-matrix-20261115T114031-jay-flowers] Keep this temporary change out of staging, diffs submitted for review, and commits. [model-matrix-20261115T114031-jay-flowers]
