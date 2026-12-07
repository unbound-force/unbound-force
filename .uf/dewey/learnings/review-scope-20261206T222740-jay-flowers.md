---
tag: review-scope
author: jay-flowers
category: context
created_at: 2026-12-06T22:27:40Z
identity: review-scope-20261206T222740-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

The Linguist's scaffold-mirror scope is extension-gated. The instruction-files table covers internal/scaffold/assets/opencode/**/*.md — markdown mirrors of instruction prose. A change that syncs a TypeScript scaffold asset under the same tree (e.g., internal/scaffold/assets/opencode/lib/feedback-replies.ts in the feedback-triage-overlay-symlink change, reviewed 2026-12-06) proposes no instruction-file changes even though the path prefix pattern-matches the mirror row: the .ts mirror is tool code owned by the Architect/Tester/Determinist. Spec Review Mode over such a change yields no findings and APPROVE. This extends learning review-scope-20261130T160528-jay-flowers (subject-matter adjacency to instruction-consuming tooling does not activate Instruction Quality scope) from Go implementations to scaffolded TypeScript tool code.
