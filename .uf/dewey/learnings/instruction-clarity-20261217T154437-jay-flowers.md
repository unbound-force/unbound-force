---
tag: instruction-clarity
author: jay-flowers
category: gotcha
created_at: 2026-12-17T15:44:37Z
identity: instruction-clarity-20261217T154437-jay-flowers
tier: draft
as_of: "unbound-force@2f57348e539c11d20dc0e35757f5fcb131659fa3"
---

Scrubbing a tool's name out of instruction prose can silently demote a checkable decision branch to an uncheckable one. unbound-force PR #1563 (name scrub) turned AGENTS.md's Commit-scope line, which named a personal tool as the actor ("[the tool] opens once a day per checkout (open one by hand without it)"), into "automation opens once a day per checkout (open one by hand without it)": the fallback still branches on the actor's presence, but the actor is now an anonymous mass noun, so an executing agent cannot verify whether "it" runs on its checkout and may defer the by-hand learnings PR on collector-less checkouts — learnings then sit untracked, exposed to git clean -fdx loss. When genericizing a named actor in an instruction that gates a branch on that actor's presence, re-key the branch to an observable outcome ("open one by hand when no learnings PR has appeared for this checkout") so the instruction stays decidable without the name. The dewey sibling's equivalent line ("automation may open once a day per checkout") shows the same phrasing spreading; "may" at least asserts possibility rather than presence.
