---
tag: seam-verification
author: jay-flowers
category: pattern
created_at: 2026-12-07T13:27:51Z
identity: seam-verification-20261207T132751-jay-flowers
tier: draft
as_of: "unbound-force@c37e1d9c347d7c6a9c220380812d25d8670ca2de"
---

An empty `node .opencode/lib/tool-inventory.ts --seams` result is the mechanically correct evidence for a diff that changes only `.opencode/lib/**` and tests (no `.opencode/plugins/` files): seamReport marks a tool modified only when a plugin file's tool-definition range or registry line changes, so lib-only changes behind already-registered tools produce no seam entries. DE-007 review then falls to reading: confirm the registration surface is untouched, the tool's documented output envelope is unchanged, and the changed behavior has write→read round-trip coverage in the increment's own tests. PR #1408 precedent (feedback-triage-overlay-symlink): a symlink-policy change in feedback-replies.ts behind the registered write_feedback_triage_artifact tool reported seams: [], correctly — registration was covered generically by registration-surface.test.ts, the output shape by golden-output-shape.test.ts (pinned to uf.address-feedback.md §4.7), and round-trips by the retained write→read→next-round test plus the new overlay test that writes through the accepted link and reads the artifact back.
