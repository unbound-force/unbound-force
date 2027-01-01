---
tag: spec-decomposition
author: jay-flowers
category: gotcha
created_at: 2026-12-20T02:29:21Z
identity: spec-decomposition-20261220T022921-jay-flowers
tier: draft
as_of: "unbound-force@9ce229d33dd023875b9987d36a1d9c444ea8f2a6"
---

When an OpenSpec design's Testing Strategy bundles several artifacts into one assertion bullet (\"snapshot the scaffold template comments and the README wording\"), task decomposition can silently keep only the first artifact. In the review-matrix-source-of-truth change, design.md's bundled Template/README bullet became tasks.md task 3.3 carrying only the scaffold-template pin (TestRDFR070_TemplateDocumentsMembershipDecides); the README half was dropped, leaving RD-FR-071's verbatim-sentence scenario with zero automated coverage while its twin RD-FR-070 got a careful positional test. Decompose multi-artifact testing commitments into one task per artifact, or finish spec review with a traceability pass that maps every design Testing-Strategy bullet to a named test.
