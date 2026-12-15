---
tag: seam-verification
author: jay-flowers
category: pattern
created_at: 2026-12-15T14:25:56Z
identity: seam-verification-20261215T142556-jay-flowers
tier: draft
as_of: "unbound-force@ae1bbb16c9a0136393a1bfc81beb6de71642097c"
---

DE-007 Layer 2 (documented output shape) has a discoverable house surface: golden-output-shape.test.ts entries that cite the instruction site documenting each tool's output (e.g. "resolve_base_ref [uf.review-council.md:132]"). Pinning the golden envelope in the plugin's unit-test file instead (PR #1534: uf_workflow_project_context envelope tests at .opencode/test/uf-workflow.test.ts:498-522) verifies the substance — the exact envelope is asserted and CI-enforced — but tool-inventory --seams derives its output-shape layer from the golden file, so the tool reports missing: ["output-shape"] on every future audit. Place the Layer-2 golden entry in golden-output-shape.test.ts citing its instruction doc sites so the --seams audit stays clean and the shape registry remains the single discoverable inventory; alternatively teach the inventory to classify envelope-assertion tests in plugin unit-test files as the output-shape layer.
