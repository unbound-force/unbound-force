---
tag: review-threads
author: jay-flowers
category: gotcha
created_at: 2026-12-07T04:34:50Z
identity: review-threads-20261207T043450-jay-flowers
tier: draft
as_of: "unbound-force@c2d987ccd282efce4208188e895a673e9e2835a0"
---

Fail-closed automation detection in review-thread consent gates breaks on GitHub account typing: an org's shared reviewing account (e.g., uf-divisor) is account type User with MEMBER association — not Bot, not [bot]-suffixed — so a guard that classifies only Bot/allowlisted/[bot]-suffix as automation treats its threads as human-authored. The tempting workaround — populating the tool's automation_allowlist with the operator's own login so self-authored threads auto-resolve — semantically overloads a field documented as "logins of reviewing automation", contradicts the guard prose beside it, and neuters the consent gate for human operators; passing [] instead breaks acceptance scenarios where that User-typed account must resolve its own threads. Reconciling design: derive consent from ownership inside the tool — threads whose author equals the authenticated operator (who must also equal prior_review_author per the ownership check) resolve on the operator's own re-review acceptance, which IS the author's explicit consent; the human-thread guard stays fail-closed for threads authored by anyone else; the allowlist reverts to its documented purpose and drops out of command call templates entirely (DE-006: no caller-pre-computed routing constants at the tool boundary).
