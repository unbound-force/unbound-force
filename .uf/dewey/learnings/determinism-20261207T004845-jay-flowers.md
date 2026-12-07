---
tag: determinism
author: jay-flowers
category: gotcha
created_at: 2026-12-07T00:48:45Z
identity: determinism-20261207T004845-jay-flowers
tier: draft
as_of: "unbound-force@c40241e8d71713b888075e047b2da1592aee6431"
---

A prose→tool migration that stops at pure functions in .opencode/lib/ is a half-migration that still violates DE-005: when no registered plugin tool exposes the functions, command prose keeps hand-deriving the same fetch/filter/match logic and the two implementations drift independently. Observed on PR 1402: uf.address-feedback §4.6b item 1 re-derived backstop matching in prose while lib findBackstopCandidates sat at zero call sites, and the copies had already diverged — the lib's BackstopCandidate.approvalUrl fabricated a URL from commitId while the prose carried the review's html_url. Review signal: a change that adds both lib functions and command prose implementing the same procedure — grep the exported function name for call sites; zero means the extraction is incomplete. Completion point: a tool factory registered in the plugin server() map plus the command rewrite that calls it, with the three DE-007 seam layers (registration surface, golden output shape, write→read round-trip) tested in the same increment. An unregistered factory also vanishes from tool-inventory --seams, so a seam report of [] while tool code changed is itself a registration-gap signal.
