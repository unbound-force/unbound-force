---
tag: release-pipeline
author: jay-flowers
category: pattern
created_at: 2026-12-26T18:20:14Z
identity: release-pipeline-20261226T182014-jay-flowers
tier: draft
as_of: "unbound-force@f1fd48eb2c3b0bcf81eb2c0c39787b5d9ec58f91"
evidence:
  - "unbound-force#1753"
  - ".uf/artifacts/dispatch/a6e3e18e-997f-4fba-90d6-731d400376f0.json"
---

Ship-then-check gate pattern for model-generated artifacts: `make ship-spec-files` regenerates customized assets with a model (slow, manual, reviewable diff), while `make check-shipped` re-derives the stock baseline from the pinned upstream tool versions without any model and byte-compares it against the committed, sha256-anchored assets in a required CI job. This turns non-deterministic model output into a deterministic, verifiable release artifact: the gate never needs a model or API key, a tampered or drifted tool can only pass by reproducing the committed files exactly, and the manifest is the single place a version upgrade touches. Applicable wherever a model run produces files that later ship inside a binary.
