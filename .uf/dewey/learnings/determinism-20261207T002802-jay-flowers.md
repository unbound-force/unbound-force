---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T00:28:02Z
identity: determinism-20261207T002802-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

When a review dispatch runs in uncommitted-local mode (frozen head_sha equals base_sha, so the branch has no commits beyond the merge base), `node .opencode/lib/tool-inventory.ts --seams --base <ref> --json` returns an empty seam list even though the caller's diff modifies `.opencode/lib/*.ts` behind registered plugin tools — with no committed diff to scan, working-tree modifications do not surface. An empty seam list in that mode is therefore not evidence that no tool code changed: cross-check the caller's changed-files list and verify DE-007's needed layers by reading whether the change adds or edits tests referencing the changed tool (registration surface, documented output shape, write→read round-trips), then state the evidence scope in the review summary. Observed 2026-12-06 on the feedback-triage-overlay-symlink review: seams [] while `.opencode/lib/feedback-replies.ts` (behind the registered `write_feedback_triage_artifact`) carried working-tree changes; the reading leg confirmed golden-output-shape.test.ts shape pins and feedback-replies.test.ts round-trip coverage, including new round-trip tests for the changed symlink behavior.
