---
tag: uf-unleash-delegation
author: jay-flowers
category: pattern
created_at: 2026-12-24T18:41:32Z
identity: uf-unleash-delegation-20261224T184132-jay-flowers
tier: draft
as_of: "unbound-force@13c7371b4e3936427318bff25ae35cd9dc02d193"
---

Under the uf.unleash escalated-advisory hold (SYNTH-004), the pattern that keeps per-task implement delegations flowing: pass the recorded human decision as human_decisions [{question, answer}] on every uf_delegate_command call (the machinery stamps a fresh decision_id the child's implement checkpoint cites), and include human_decision_ref naming the recorded decision_id on the orchestrator's own implement-phase-N checkpoint records — both were required to lift the hold after a spec review consolidated to APPROVE WITH ADVISORIES. A second reliable sub-pattern from the same run (opsx/review-pr-ci-gaze-report, 2026-12-24): task children whose final summaries run long die with child_empty_response (finish reason length, retryable) with no disk changes; adding an explicit bound to the prompt ("keep your final summary under 300 words") fixed a dead delegation for task 1.2 on retry. Also effective: coverage-audit test tasks (build the requirement-to-test matrix first, fill only genuine gaps) prevented duplicating 64 existing tests while still finding 2 real gaps.
