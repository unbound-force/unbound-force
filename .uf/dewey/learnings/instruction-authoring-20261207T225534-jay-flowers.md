---
tag: instruction-authoring
author: jay-flowers
category: gotcha
created_at: 2026-12-07T22:55:34Z
identity: instruction-authoring-20261207T225534-jay-flowers
tier: draft
as_of: "unbound-force@c1f8768753a30b66b8588be4874ed4f02447837b"
---

In a document-order command template, a step's prose execution window must match its physical position. A section appended after a step it is required to precede ("Run this step after X, before Y" placed after Y) makes the window unsatisfiable in document order: the deadline passes before the instruction is read, and agents resolve the contradiction differently — interleaving, running it late, or silently skipping — so whether the step's behavior executes is not reproducible across runs (a twice-test failure at the template level, not the step level). Verified in unbound-force PR #1402 (opsx/resolve-rejected-review-threads): /uf.review-pr §5a "Review Thread Resolution" was appended after §5, whose Lesson storage sub-step its window required it to precede, risking silent drops of RTH-FR-001/003 thread resolution on the full-council path. Fix pattern: position the section where it runs (or make the window state the actual position); cross-reference impact of renumbering is checkable with one repo-wide grep for the section number — historical CHANGELOG and archived openspec references to an old numbering describe past states and do not break.
