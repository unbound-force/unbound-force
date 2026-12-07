---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T00:12:33Z
identity: determinism-20261207T001233-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

When a review's caller-supplied diff modifies a .opencode/lib implementation file behind a registered plugin tool but tool-inventory --seams reports an empty list (no plugin tool added/modified/removed — the registration in .opencode/plugins/uf-workflow/index.ts is unchanged), the empty list must not be read as "no tool code changed": the caller's diff names a lib path, so the changed tool code is still in determinism review scope. DE-007 then verifies by reading whether the change adds or edits tests that reference the changed tool and exercise the changed seams (write→read round-trips and the documented output shape), per the tool-behavior-refinement calibration (learning determinism-20261115T231102: a refinement that changes no plugin registration verifies its changed seams through its normal test tasks). Precedent: feedback-triage-overlay-symlink (issue #1401) — seams: [] while .opencode/lib/feedback-replies.ts narrowed refuseSymlinkedArtifactParents behind the unchanged write_feedback_triage_artifact registration; the round-trip verification lived in the modified feedback-replies.test.ts (overlay-success realpath assertions, outside-roots refusals, dangling-link fail-closed) and the output shape stayed pinned by the unchanged golden-output-shape.test.ts.
