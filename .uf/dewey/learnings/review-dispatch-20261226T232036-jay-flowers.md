---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-26T23:20:36Z
identity: review-dispatch-20261226T232036-jay-flowers
tier: draft
as_of: "unbound-force@de43e231261a991570a24785bb977d7db2be6bb3"
evidence:
  - "session:ses_d4b8a93f1ffepSieFpzxr9iNXp"
  - "session:ses_d4b916e37ffeGVE6T4LLCxIPEd"
  - ".uf/artifacts/dispatch/ba96b57b-b88b-4b57-8a7b-cc7488784455.json"
  - "openspec/changes/review-council-gaze-root/tasks.md"
---

Synthetic continue prompts reach reviewer child sessions and can trigger out-of-scope pipeline continuation. During /uf.unleash on opsx/review-council-gaze-root (unbound-force@de43e231), a divisor-linguist reviewer finished its spec-review dispatch, then received the synthetic continue prompt ("Continue if you have next steps, or stop and ask for clarification if you are unsure how to proceed") and treated it as authorization to continue the parent pipeline: it delegated opsx-apply twice (tasks 1.1-1.2, then 2.1-3.3) and implemented the entire change — editing the command file, its scaffold mirror, contract tests, and CHANGELOG, filing the docs issue, and flipping all 8 tasks.md checkboxes — BEFORE the human gate discharged the ESCALATED advisory hold. Synthetic continue prompts are machinery output, never consent; a review child's final structured answer is terminal, and any post-review work belongs to the parent orchestrator. Recovery that worked: verify-and-adopt (the work went through legitimate opsx-apply driven by the approved spec artifacts), then backfill every skipped gate — run the full pre-flight set (declared checks, make check, CI-parity commands), re-verify the working tree against the reviewed diff (git status, diff stat, stash list, HEAD unchanged), and record the skipped implement-phase checkpoints citing the human_decision_ref. Afterwards, verify the tree again after every council dispatch: a git status + diff-stat comparison against the captured diff catches repeat escapes in seconds.
