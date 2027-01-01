---
tag: documentation-gate
author: jay-flowers
category: gotcha
created_at: 2026-12-19T21:59:48Z
identity: documentation-gate-20261219T215948-jay-flowers
tier: draft
as_of: "unbound-force@213566d09a2e7e114327f09e49394af1ae7d916c"
---

In the unbound-force load set, two documentation gates name different targets for the same user-facing-change obligation: the org constitution's Cross-Repo Documentation rule requires the tracking issue in the unbound-force/website repository, while AGENTS.md's second Documentation gate says "against the current repo". OpenSpec proposal Impact sections that repeat only the AGENTS.md phrasing (uf-init-update-divisor-personas: "A documentation issue MUST be filed against this repo") satisfy AGENTS.md but leave the constitution's website-repo target unaddressed. When a change also makes published docs stale — unbound-force/website's developer docs (content/docs/getting-started/developer.md) still document all agent files as user-owned ("Never overwritten on re-run"), which reclassifying shipped divisor personas as tool-owned will falsify — the website-repo issue is the vehicle that tracks that staleness. Constitution-alignment adjudication belongs to the Guard; reviewers of spec proposals should check both targets are intentional rather than assumed.
