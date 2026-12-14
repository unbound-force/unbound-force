---
topic: meta-prompt
tier: draft
compiled_at: 2026-12-14T09:47:47Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - meta-prompt-20261112T192052-jay-flowers
  - meta-prompt-20261115T163041-jay-flowers
  - meta-prompt-20261115T182219-jay-flowers
  - meta-prompt-20261116T092007-jay-flowers
  - meta-prompt-20261116T110225-jay-flowers
  - meta-prompt-20261120T153542-jay-flowers
  - meta-prompt-20261120T153544-jay-flowers
---

# meta-prompt

## Preserve command behavior when extracting tools

When a DE-005 extraction replaces command prose with tools, audit every path that still sends data outside the command before claiming that the new tools are the only route. [meta-prompt-20261112T192052-jay-flowers] In PR #1024, Guardrail 8 of `/uf.triage-issue` grew from a rule scoped to `gh api` calls into a claim that data reached GitHub only through `post_issue_comment` and `create_child_issue`, even though the command still passed human-confirmed label text to `gh label create --description` and `gh issue edit --add-label`, and sanitized titles to `gh issue list --search`. [meta-prompt-20261112T192052-jay-flowers] Limit exclusivity claims to the operations the extracted tools own, or enumerate the other sanctioned channels and state what sanitization each requires. [meta-prompt-20261112T192052-jay-flowers]

Specify failure behavior as precisely as success behavior: preserve the error-envelope convention at each call site, such as “report the error envelope verbatim and STOP,” and make cleanup conditional on a successful write. [meta-prompt-20261115T182219-jay-flowers] In FTA-FR-004, shortening “After the artifact is written, call `clear_progress`” to “after the artifact” and omitting the error clause left room to wipe progress after a failed write. [meta-prompt-20261115T182219-jay-flowers]

## Make tool calls and branches executable

If a tool argument comes from a mapping defined later in the command, name that derivation at the call site rather than describing the argument only by its meaning. [meta-prompt-20261115T163041-jay-flowers] In `/uf.review-pr`, Step 8a needs the review event computed by Step 8c, including the self-authored PR remap to `COMMENT`, before it calls `assess_prior_review_staleness`. [meta-prompt-20261115T163041-jay-flowers] Passing the council verdict verbatim, such as `APPROVE WITH ADVISORIES` or `REQUEST CHANGES` with a space, fails enum validation and sends the error envelope down the skip-the-gate path, silently bypassing the staleness check. [meta-prompt-20261115T163041-jay-flowers]

When prose branches on tool-envelope fields, check each field name and its behavior against the tool-layer source; instruction lint does not validate those references. [meta-prompt-20261116T110225-jay-flowers] In PR #1157, review of `uf.unleash.md` verified `timeout.resume.files_modified`, `timeout.child_active`, `remaining_ms`, and `phase_checkpoint_line` against `agent-executor.ts` and `uf-workflow/index.ts`, and confirmed that the checkpoint line included the budget clause exactly when `remaining_ms` was recorded. [meta-prompt-20261116T110225-jay-flowers]

## Keep byte-pinned prose context-independent

Pin only wording that must be identical across live files and scaffold mirrors: even a clarification inside a byte-exact block can require re-pinning six files and updating the contract test. [meta-prompt-20261116T092007-jay-flowers] For shared guards such as the SYNTH-002 not-consent block, put human-decision routing in adjacent, per-file sentences so interactive, delegated-command, and parented-subagent consumers can clarify when to use the question tool or orchestrator relay without changing the shared block. [meta-prompt-20261116T092007-jay-flowers]

## Write acceptance criteria that fixtures can assert

For any machine-readable outcome—a tier, flag, or mode—define one checkable trigger in the requirement itself so fixture authors and implementations can classify the same input consistently. [meta-prompt-20261120T153542-jay-flowers] Keep judgments such as “behavioral language” and “no implementation leakage” advisory, and do not rely on undefined signals such as “criteria structure” to drive the outcome. [meta-prompt-20261120T153542-jay-flowers] Use the same trigger in the requirement and the design: defining it by content quality in one and by provenance in the other creates two different contracts. [meta-prompt-20261120T153542-jay-flowers]

State what the eval should observe rather than how the result should *not* read: replace “the verdict does not read as unqualified APPROVE” with allowed verdict values such as `REQUEST CHANGES` or `APPROVE WITH ADVISORIES`, or name a distinct report state. [meta-prompt-20261120T153544-jay-flowers] If the criterion applies while a deviation finding is unresolved, specify what marks that finding resolved. [meta-prompt-20261120T153544-jay-flowers] Treat every AND-clause in a Given/When/Then scenario as a separate assertion that the eval must be able to check deterministically; otherwise a regression can pass unnoticed. [meta-prompt-20261120T153544-jay-flowers]
