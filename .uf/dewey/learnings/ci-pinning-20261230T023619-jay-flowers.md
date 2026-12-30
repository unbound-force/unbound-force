---
tag: ci-pinning
author: jay-flowers
category: pattern
created_at: 2026-12-30T02:36:19Z
identity: ci-pinning-20261230T023619-jay-flowers
tier: draft
as_of: "unbound-force@58dcd93803a1627d207bc12d9201ee4c1879336c"
---

Scorecard's Pinned-Dependencies check reports "npmCommand not pinned by hash" for any bare npm/npx invocation in a workflow `run:` step, even exact-version installs like `npm --prefix ... install "@opencode/cli@2.6.6"`. Adjudication in unbound-force repos: SUBJECTIVE external policy, not a project-rule violation. The CI convention pack requires full 40-char SHA pins only for `uses:` refs (CI-001; Docker refs excluded), and ci-custom.md carries no extension to run-step commands; the Gatekeeping rule governs pin *changes* (no mutable tags), which an exact npm registry version satisfies; npm's built-in verification (dist.integrity sha512 on immutable exact versions) covers the install itself, and the workflow documents a provenance witness (dist.integrity, dist.shasum, upstream release commit) per spec 039 FR-014 plus a post-install smoke check. Established precedent is version-addressed npm (AGENTS.md `npx -y npm@11.6.2` PLUGIN_TEST_NPM; `npm install -g --ignore-scripts "@fission-ai/openspec@<ver>"`). Recommended triage for such bot findings: AUTHOR-DECIDES — the author weighs the documented provenance, Scorecard's ungated informational status in ci_security.yml, and optional hardening (post-install sha512 assertion; --ignore-scripts parity with sibling install steps) that never blocks merge.
