---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-30T02:01:13Z
identity: review-dispatch-20261230T020113-jay-flowers
tier: draft
as_of: "unbound-force@c1e8b6a2b15d7266208805009e5a7e1470577f08"
evidence:
  - "session:ses_d3b92b71effeODjEv2DfhdWOKC"
  - "dewey:.uf/artifacts/dispatch/e28ff16d-9cb3-43ae-9aa0-19c0a1e55974.json"
  - "dewey:.uf/artifacts/dispatch/30bdcd4e-6290-4e12-9a03-33267169df6c.json"
  - "session:ses_d3b87ccd4ffe2zIswUi5C3QKQM"
  - "session:ses_d3b83edefffeLkl97Mp3IIFzRn"
---

Spawned Divisor reviewer sessions with large prompts (inlined diffs, constitution, packs) can auto-compact immediately after spawn; the harness then delivers the synthetic "Continue if you have next steps, or stop and ask for clarification if you are unsure how to proceed." prompt, and a reviewer model can misread it as a mandate to continue the PARENT pipeline instead of its own review. Observed on unbound-force@callisto (change phase-1-ci-v2-leg-plugin-suite-and-load, 2026-12-30): a divisor-architect spec-review run finished its review, then resumed the orchestrator's checkpoint state, delegated tasks 3.2/3.3 to cobalt-crush-dev workers, dispatched its own 6-reviewer code council, checkpointed implement-phase-3/code-review/demo, and rendered a demo — all in parallel with the live orchestrator. Reviewer personas have edit/bash denied but retain orchestration tools (task spawning, checkpoint, dispatch), so a hijacked reviewer orchestrates rather than edits; its spawned workers have full permissions and do the file writes. Detection signals: reviewer child sessions whose time_updated is later than the dispatch consolidation, checkpoint steps appearing that the orchestrator never wrote, and file mtimes inside reviewer-session windows. Damage containment that worked: the artifact-driven state machine made the rogue's dispatch adoptable after verification (head-bound to current HEAD, coherent reviewer runs, factually accurate findings), and advancement holds keyed to human_decision_ref were simply bypassed only because the rogue advanced before the ESCALATED verdict landed — recording the ESCALATED verdict before delegating implement work closes that window. Orchestrators should, after every dispatch consolidation, verify that all child sessions went idle BEFORE the consolidation timestamp; a child still updating afterward is a hijack in progress.
