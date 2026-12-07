---
tag: traversal-guard
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:02:30Z
identity: traversal-guard-20261206T230230-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

A symlink-containment allowlist in a path-traversal guard must derive its allowed roots from trusted layout information (for stealth-overlay checkouts: the checkout's parent directory joined with the checkout's own name under that parent's .uf directory), never from the symlink's own realpath — deriving the allowed root from the link's target makes the containment check self-referential and passes any attacker-chosen target. Detect path components with lstat semantics (never stat) so dangling and loop symlinks reach the unresolvable-realpath fail-closed path instead of silently passing, and make containment boundary-aware (canonicalize both paths; accept only equality or allowed-root followed by a path separator) so /repo-evil is not treated as contained by /repo. Precedent: refuseSymlinkedArtifactParents behind the registered tool write_feedback_triage_artifact (openspec/changes/feedback-triage-overlay-symlink, issue #1401), which relaxes a blanket symlink refusal for overlay layouts while keeping outside-roots links refused.
