---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T00:54:22Z
identity: determinism-20261207T005422-jay-flowers
tier: draft
as_of: "unbound-force@6fa8517802ca56c6dcfda35345a6f8e208313650"
---

tool-inventory --seams detects tool modification only through the plugin registration file (.opencode/plugins/&lt;name&gt;/index.ts registry lines and factory ranges); a change confined to a lib implementation file (e.g., .opencode/lib/feedback-replies.ts feeding uf-workflow's write_feedback_triage_artifact) reports an empty seams list even though a registered tool's behavior changed. For such diffs, review DE-007 by reading: confirm the three layers still reference the tool — registration via the generic registration-surface suite, documented output shape via golden-output-shape.test.ts, round-trips via the behavior tests in the diff — and verify the changed behavior's tests landed in the same increment.
