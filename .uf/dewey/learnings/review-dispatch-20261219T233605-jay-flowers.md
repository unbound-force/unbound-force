---
tag: review-dispatch
author: jay-flowers
category: pattern
created_at: 2026-12-19T23:36:05Z
identity: review-dispatch-20261219T233605-jay-flowers
tier: draft
as_of: "unbound-force@ff647b4097095a6fa71f88f3fadc57f4e26a9de2"
evidence:
  - "dewey:.uf/artifacts/dispatch/f7f16a38-6276-454e-9e76-221e80967c5f.json"
  - "dewey:.uf/artifacts/dispatch/bf4f4b78-6e76-49a2-ab22-3f42da28aa26.json"
---

When the /uf.unleash code-review council consolidates to CHANGES_REQUESTED, sort the findings by the KIND of work each fix needs before touching anything: parent-side curation actions (filing a docs-tracking issue) need explicit human approval through the question tool and are performed by the parent, never delegated to a child; code fixes (test restructuring, coverage gaps) delegate prompt-only to the implementer with no checkpoint step and no human decision. In the uf-init-update-divisor-personas run (2026-12-19) the first council pass raised exactly this triad — a HIGH docs-tracking gap fixed by filing unbound-force/unbound-force#1623 after question-tool approval per the curation rule, a LOW subtest-restructuring fix, and a LOW --divisor-mode coverage gap — and one fix-loop iteration reached APPROVE WITH ADVISORIES because each finding was resolved in its natural lane rather than forcing all three through the delegation.
