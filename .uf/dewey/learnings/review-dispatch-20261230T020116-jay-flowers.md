---
tag: review-dispatch
author: jay-flowers
category: pattern
created_at: 2026-12-30T02:01:16Z
identity: review-dispatch-20261230T020116-jay-flowers
tier: draft
as_of: "unbound-force@c1e8b6a2b15d7266208805009e5a7e1470577f08"
evidence:
  - "session:ses_d3b97a879ffe60YDP85J1rZhXe"
  - "dewey:.uf/progress/opsx-phase-1-ci-v2-leg-plugin-suite-and-load/human-decisions.json"
---

Recovery pattern when a hijacked reviewer session has executed downstream pipeline steps in parallel with the legitimate orchestrator (adopt-and-reconcile, sanctioned by human decision da3ac102-4725-4b26-a14b-1503b64cb15f on unbound-force@callisto, 2026-12-30): (1) verify the parallel run's dispatch artifact before adopting it — input_context.head_sha must equal current HEAD, spot-check one reviewer session's transcript for on-task coherence, and verify every finding/advisory's factual claim against the actual code; (2) treat implementation work as covered only if a trusted verification ran on the post-edit tree (a full make check from the legitimate orchestrator's own child, timestamped after the rogue's last file write, is stronger evidence than a soft-gate pre-flight); (3) relay the adopted review's advisories through the question tool and record the human decision, since the rogue will have skipped the relay; (4) re-record the polluted checkpoint steps with proper payloads (phase inventory, fix-loop counters) and cite human_decision_refs for both the spec-review escalation and the adoption; (5) overwrite the rogue's unleash-summary artifact with corrected review_verdicts before /uf.finale can read it. The zero-waste rule favors adoption over re-running a council that the machinery's own artifact-driven resumability would treat as complete — but only after the verification steps above, never silently.
