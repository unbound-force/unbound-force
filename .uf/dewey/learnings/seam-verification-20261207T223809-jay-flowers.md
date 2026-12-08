---
tag: seam-verification
author: jay-flowers
category: gotcha
created_at: 2026-12-07T22:38:09Z
identity: seam-verification-20261207T223809-jay-flowers
tier: draft
as_of: "unbound-force@c1f8768753a30b66b8588be4874ed4f02447837b"
---

tool-inventory --seams reports layer coverage by filename heuristic (registration-surface.test.ts → registration, golden-output-shape.test.ts → output-shape); a suite like .opencode/test/review-threads.test.ts that carries output-shape substance (handler envelope assertions: status/data/error codes) and a genuine round-trip test (statefulGh shared mutable state across the resolve mutation and the count query) is classified "other", so missing: [output-shape, round-trip] is a false negative. When adjudicating DE-007, read the suite before treating the inventory's missing list as a verdict — the list is evidence only. Shipped instance: PR #1402 (resolve-rejected-review-threads), where all three seam layers were verified in substance while the inventory reported output-shape and round-trip missing for all four new tools.
