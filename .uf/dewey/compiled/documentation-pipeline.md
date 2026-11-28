---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - documentation-gate-20261102T020105-jay-flowers
  - documentation-pipeline-20261102T174755-jay-flowers
  - gh-cli-20261102T194527-jay-flowers
  - issue-triage-20261102T021705-jay-flowers
  - openspec-20261030T194934-jay-flowers
topic: documentation-pipeline
---

## documentation-gate-20261102T020105-jay-flowers

Cross-command references that cite a step by ordinal number alone (for example "/uf.unleash Step 8" in AGENTS.md) break silently when the target command's markdown sections are renumbered: the reference keeps parsing but repoints to the wrong step. The command-prose-pilot standard (unbound-force/unbound-force, openspec/changes/command-prose-pilot) requires name-based cross-references such as "the Code Review step of /uf.unleash" — a bare number MUST NOT be the only identifier, and numbers belong at the definition site of the numbered item. When review of a scoped change discovers legacy ordinal references in files outside the change's declared scope, record the conversion as a follow-up comment on the change's documentation-gate issue instead of expanding the change's file scope; the gate issue then carries both the delivery record and the deferred fix (unbound-force/unbound-force#747).

## documentation-pipeline-20261102T174755-jay-flowers

When a change introduces a new error/status code into a plugin whose artifacts are validated against the schemas/ registry (e.g., host_model_structural joining host_model_unavailable in review-dispatch run errors), the documentation-pipeline downstream check is two-step: (1) grep schemas/ for the sibling codes and inspect the constraint SHAPE — runError.code in schemas/review-dispatch/v1.0.0.schema.json is a pattern (^[a-z][a-z0-9_]*$), not an enum, so a new lowercase snake_case code validates with no schema change, whereas an enum constraint would have required a same-PR schema update; (2) check schema samples depicting the affected scenario for staleness, but only flag a sample when the change makes it newly misleading — valid-local-review-dispatch.json depicts a host-source run carrying host_model_unavailable inside runs[], while host-resolution failures are pre-execution early exits that write no run file; that illustrative-sample tension predates the 2026-11 split change (RD-FR-037 semantics) and stays out of diff-confinement scope.

## gh-cli-20261102T194527-jay-flowers

When a spec or change re-sources an existing field from a new wire vocabulary (e.g. ci_checks `status ← gh state`, uppercase SUCCESS/PENDING, replacing fixtures that spoke lowercase CheckRun-style "completed"), enumerate every downstream comparison written against the old vocabulary before freezing the consumer side. A frozen output *shape* ("{name, status, conclusion} unchanged") is not a frozen value *vocabulary*: the spec's own scenario output (status: "SUCCESS") fed into the untouched consumer (`check.status !== "completed"`, review-dispatch/index.ts:8030) yields ci_pending=true on fully green PRs. Verified in opsx/fix-uf-finale-ci-poll-gh-schema spec review: the consumer and the fixtures (fetch-pr-review-context.test.ts:271-274) still speak the never-verified lowercase vocabulary. The companion failure mode: exit-code-intolerance facts verified for one capability (gh pr checks exits 8 pending / 1 failing, JSON still on stdout) must be applied to *every* call site of that command in the same change, or the stated goal ("eliminating the degradation") silently holds only for green PRs.

## issue-triage-20261102T021705-jay-flowers

When triaging an issue whose plan includes an org-wide tool upgrade as a prerequisite, verify the actual per-repo version pins and scan the release notes of every major version the upgrade crosses. In unbound-force issue #730 (fullsend inference-gateway rollout), the "upgrade all four repos to v0.47.0+" step looked like a routine bump, but the oldest pins (v0.38.0) cross fullsend v0.46.0 — a breaking release that removes per-org installation, requires an explicit inference.auth in repos.yaml (repos without it fail install/status/converge; the fix is `fullsend repos set-default defaults.inference.auth vertex-wif`), and renames the Vertex install flags to --vertex-* with no aliases. v0.46.0 also ships an openai-wif repos-install auth option (GitHub only) that the issue's gateway-vs-long-lived-key framing never considered. Upgrade steps that cross breaking releases should be extracted into their own migration-tracked issue with rollback notes, not left as a checkbox inside an experimental rollout plan.

## openspec-20261030T194934-jay-flowers

When a tasks.md uses "apply the same pattern" shorthand across sibling files (task 2.1 sets the pattern; tasks 2.2-2.4 apply it to other files), each per-file task's parenthetical section enumeration must include every component of the pattern — capture prose, parameter pass-through at each call site, retry instructions, and any prose reclassification the primary task names — or explicitly defer to "all components of the 2.1 pattern". Partial enumerations read as exhaustive scope definitions to implementers and parallel [P] workers, so unlisted pattern components silently under-deliver, and contract-test locks scoped to the listed components will not catch the omission. Verified instance (forward-aggregate-correlation-id): tasks 2.2-2.4 omitted the design-D5 failure-mode reclassification required by the RD-CF-001 permanent-failure scenario, while three of the four target command files carry the identical "Permanent failure (a tool-reported error status, or a dispatch session that does not exist for a dispatch that executed runs)" classification clause that needed the edit.

