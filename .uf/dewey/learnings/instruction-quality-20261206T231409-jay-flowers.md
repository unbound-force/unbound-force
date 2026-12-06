---
tag: instruction-quality
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:14:09Z
identity: instruction-quality-20261206T231409-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

Instruction prose that references another command's internal sections ("mirror Section 3.12", "Sections 4.6 and 7", "(1.3)") is unresolvable for the executing agent, which loads only its own command file. Worse, copying a sibling command's safety precondition through such a reference can invert its meaning when the two commands have different actors: in opsx/resolve-rejected-review-threads (PR #1402), uf.address-feedback §4.6b imported uf.review-pr's ownership equality (authenticated user == thread.author.login == prior review author). That rule is correct for the re-review path, where the command's runner IS the reviewing account — but the backstop's runner is the PR author and every candidate thread is authored by a reviewer, so the precondition makes the backstop's own confirmation gate unreachable (a structural no-op). Cross-file references should point inside the file's own section namespace, and any mirrored precondition must be re-derived for the local actor before it ships.
