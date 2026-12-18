---
tag: instruction-clarity
author: jay-flowers
category: pattern
created_at: 2026-12-18T19:17:55Z
identity: instruction-clarity-20261218T191755-jay-flowers
tier: draft
as_of: "unbound-force@d787c61117757905d7d3943e377e7e48b8caf0e9"
---

A new terminal state added mid-command must be carried into every downstream template that renders that state's field, or the state renders differently across runs. Observed: unbound-force PR #1594 gave /uf.finale step 7 a CI_POLL_TIMEOUT path that proceeds to step 9, whose summary template hardcodes "**Checks:** passed" with exactly one path variant (the Option-4 merge-conflict skip); the pending-at-timeout state has no defined **Checks:** rendering, so one run prints a false "passed" directly above "Next: gh pr merge --rebase --delete-branch" while another invents wording. When adding a branch that reaches a prescribed-output step, grep that step's template for every field the branch's state changes and add the variant beside the existing ones.
