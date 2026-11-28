---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - opencode-plugins-20261103T164609-jay-flowers
  - plugin-extraction-20261102T015044-jay-flowers
  - plugin-tooling-20261030T140011-jay-flowers
  - tolerant-gh-runner-20261102T230744-jay-flowers
  - tool-input-validation-20261103T164606-jay-flowers
topic: plugin-architecture
---

## opencode-plugins-20261103T164609-jay-flowers

The OpenCode plugin host does not enforce a tool's declared zod `args` shape before `execute()` runs — the declaration is documentation-grade for object-valued args. An arg that execute() destructures (e.g., the uf-workflow checkpoint tool's `phase`) must be re-validated inside execute through the plugin's shared `parseToolInput` seam; otherwise malformed input such as a bare `phase: 5` surfaces as downstream type garbage (`requires step "implement-phase-undefined"`) instead of a shape-naming `INVALID_INPUT` error.

## plugin-extraction-20261102T015044-jay-flowers

Plugin module extraction in unbound-force (verified while triaging #741, uf-workflow index decomposition): extracting cohesive modules from .opencode/plugins/*/index.ts into .opencode/lib/ follows the shipped 12-module lib precedent (branch-classification.ts, review-dispatch-artifact.ts, uf-workflow-types.ts, ...) and carries four per-extraction obligations the implementing change must hold: (1) a byte-identical scaffold mirror under internal/scaffold/assets/opencode/ (lib/ and plugins/ subtrees) enforced by scaffold_test.go drift detection; (2) registration in plugin_activation.go where applicable; (3) the 94% statements coverage floor on the .opencode/ vitest suite (governance-controlled); (4) an OpenSpec change, since moving code between modules requires a spec workflow per AGENTS.md. Refactor follow-up issues that cite provenance (review-council run ID + dispatch correlation ID), quantify structure claims (line counts, named symbols), and name the target extraction pattern triage as objectively VALID — every #741 claim verified at triage time (5,402-line index.ts, 27 tool({ registration sites, all named parser/artifact symbols present). Adjacent-scope issues targeting different files (#769, review-dispatch test helpers) are related, not duplicates; coordinate .opencode/lib/ module boundaries when both land.

## plugin-tooling-20261030T140011-jay-flowers

In a repo whose plugin source carries a byte-identical scaffold mirror, every duplication is doubled: a 3-copy prologue in .opencode/plugins/review-dispatch/index.ts is 6 copies once the internal/scaffold/assets mirror is counted, so DRY thresholds are effectively crossed earlier than they appear. When a change both extracts shared helpers (citing the DRY convention pack) and simultaneously adds new verbatim copies elsewhere in the same file, audit the change's TOTAL new-duplication footprint — planned consolidations and unplanned copies routinely co-occur. Review signal: "Mirrors X" comments in newly added code mark duplication debt, not exemption from it; count call sites of any copied block over ~10 lines, including mirror copies, before approving.

## tolerant-gh-runner-20261102T230744-jay-flowers

The durable pattern for consuming external-CLI JSON in OpenCode plugins (established by review-dispatch's runGhCommandTolerant and replicated for uf_finale_ci_poll on branch opsx/fix-uf-finale-ci-poll-gh-schema, 2026-11-02): invoke through an argument-array Bun.spawn runner with a per-invocation AbortSignal timeout that resolves {stdout, stderr, exitCode} without throwing; treat stdout that parses as a JSON array as authoritative data on ANY exit code; detect terminal shapes via narrow stderr markers pinned to the verified CLI version (gh's "no checks reported" for checkless PRs; "could not resolve to a PullRequest" for unresolvable PRs — deliberately NOT the looser prior-art alternation /not found|no pull request|could not find|.../, which misclassifies unrelated not-found stderrs such as HTTP 404 resource errors as non-retryable PR_NOT_FOUND and suppresses poll-loop retries); classify from the CLI's authoritative vocabulary field (bucket) with unknown values fail-closed as failed and surfaced verbatim so vocabulary drift is visible instead of burning a poll timeout; and preserve the tool's output contract by mapping wire fields onto the existing shape (conclusion sourced from state, url from link) so downstream consumers and golden-shape tests stay untouched. When this helper family is copied module-locally between plugins, both copies carry twin-pointer JSDoc naming each other with an extraction trigger ("a third consumer MUST trigger extraction into .opencode/lib/"), and the scaffold twins under internal/scaffold/assets/opencode/plugins/ are synced byte-identical (verified with diff).

## tool-input-validation-20261103T164606-jay-flowers

OpenCode plugin hosts do not enforce a tool's declared Zod arg shape before execute runs: structurally invalid arguments (e.g., checkpoint `phase: 5` where an object {number, verdict, inventory} is declared) reach execute and surface as misleading derived values ("requires step implement-phase-undefined", issue #936). Fix pattern: extract the arg schema as one shared constant, re-validate inside execute through the plugin's parseToolInput helper, and return INVALID_INPUT naming the expected shape. The declaration alone cannot catch it; the runtime re-check is the contract.

