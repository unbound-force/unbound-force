---
tag: scaffold
author: jay-flowers
category: gotcha
created_at: 2026-12-26T22:19:23Z
identity: scaffold-20261226T221923-jay-flowers
tier: draft
as_of: "unbound-force@f1fd48eb2c3b0bcf81eb2c0c39787b5d9ec58f91"
evidence:
  - "internal/scaffold/customization_refresh.go"
  - "internal/scaffold/customization_test.go"
  - ".ripwire_quality_acks"
---

ripwire's new-clone-of-reused-helper row for writeRepairSidecar|writeTree re-gates every time a fake-runner test adds a writeTree call site, because the quality-ack ledger only suppresses a finding up to its recorded magnitude: the task-4.5 ack covered 25, and the transport/timeout tests grew the group to 26, re-gating it. Each growth needs a fresh "ripwire . --quality-ack=<reason> --ack-only=gating". The standing justification, upheld by a 7-reviewer council returning APPROVE WITH ADVISORIES with no finding on the idiom: writeRepairSidecar is the D3/SC-FR-021-mandated production idiom (filepath.Join then MkdirAll(0o755) then WriteFile(0o644) at .uf/repair.md with D7 wrapped errors) while writeTree is a t *testing.T helper with t.Fatalf semantics — production code cannot import _test.go helpers, so no shared substrate can serve both.
