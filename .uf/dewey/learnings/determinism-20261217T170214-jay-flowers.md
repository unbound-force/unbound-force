---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-12-17T17:02:14Z
identity: determinism-20261217T170214-jay-flowers
tier: draft
as_of: "unbound-force@aa153092267d255c5ab4a05fd3c6640f04dbafbf"
---

Spec-review determinism scoping: an OpenSpec increment that fixes an existing tool's internals — same registration surface, same args, same return contract, no prose extracted from command/agent/skill files — is not a prose→tool migration, so DE-007's authoring-time three-layer seam-verification task (registration surface, documented output shape, round-trips) does not trigger. Verify the seams the increment actually touches instead: the documented output shape (golden test) when the mock or derivation changes, unit behavior including any must-fail-without-fix regression, and scaffold byte-identity parity when scaffold twins are edited. fix-finale-fork-detection satisfied this with tasks naming golden-output-shape.test.ts, uf-finale.test.ts, and the cmp + go test ./internal/scaffold/... mirror check, while the untouched generic registration-surface test and the read-only (no write→read) tool contract covered the other two layers with no new seams created.
