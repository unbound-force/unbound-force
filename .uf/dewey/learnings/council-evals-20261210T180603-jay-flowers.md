---
tag: council-evals
author: jay-flowers
category: pattern
created_at: 2026-12-10T18:06:03Z
identity: council-evals-20261210T180603-jay-flowers
tier: draft
as_of: "unbound-force@d70c20f0de375b3f83ae2d27a436b9982288dabc"
---

Council eval variants (unbound-force spec 037, US2) derive the weakened-no-spec-check reviewer profile at run time instead of committing a static override: .eval/lib/make-profiles.py reads each divisor-*.md agent's live prompt, prepends a skip-the-spec-check notice, refuses a committed copy of the generated profile, and writes into a temp dir that .eval/run.sh passes to the pinned driver as --profiles-dir; .eval/lib/check-profiles.py, run under make eval-scenarios, then proves every profile that overrides divisor-* reviewers names exactly the divisor-*.md agents that exist and that every weakened reviewer carries the notice. Pattern: when an artifact is derived from an evolving source of truth, generate it with tested tooling at run time rather than committing the derivation — a committed copy drifts silently as the source changes and silently skips renamed or added entries, while run-time derivation plus an exact-coverage check turns that drift into a loud check failure.
