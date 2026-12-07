---
tag: path-traversal
author: jay-flowers
category: pattern
created_at: 2026-12-06T22:53:23Z
identity: path-traversal-20261206T225323-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

Path-traversal guards that must accept layout symlinks (stealth-overlay checkouts create .uf as a symlink by design) should allowlist by boundary-aware realpath containment against allowed roots derived from the checkout layout — the repo root and <parent-of-checkout>/.uf/<checkout-name> — never from the symlink's own realpath: deriving the allowed root from the link's target makes the containment check self-referential and lets any attacker-chosen target pass. Boundary-aware means both paths canonicalized with containment as equality or a path-separator prefix (so /repo-evil is not contained by /repo), and realpaths that cannot be resolved (dangling link, permission failure, derivation failure) fail closed with no file written. Specified in openspec/changes/feedback-triage-overlay-symlink (FTA-FR-004, design D1/R1) for refuseSymlinkedArtifactParents in .opencode/lib/feedback-replies.ts.
