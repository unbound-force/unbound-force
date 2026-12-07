---
tag: review-dispatch
author: jay-flowers
category: gotcha
created_at: 2026-12-07T00:12:34Z
identity: review-dispatch-20261207T001234-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

submit_review_findings rejects an empty findings array (Zod min 1 item), so a Divisor reviewer run that legitimately produces zero findings — e.g. divisor-linguist on a diff containing no instruction files — must not call the tool at all and carries its APPROVE verdict solely in its final text response. Do not fabricate a placeholder finding to satisfy the schema.
