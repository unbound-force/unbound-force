---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-11-30T18:42:23Z
identity: test-quality-20261130T184223-jay-flowers
tier: draft
as_of: "unbound-force/unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
evidence:
  - "dewey:internal/doctor/doctor_test.go"
  - "dewey:.uf/artifacts/dispatch/6bb117f4-8e06-43f2-b02c-84b0fa0a3fb3.json"
---

To prove an injected dependency seam is actually consulted (rather than bypassed by a reimplemented code path), assert an observable result flip between real and stubbed inputs over the same fixture: first run the check with real reads and assert the populated outcome (Warn over the stale-pinned fixture — so the stubbed run cannot pass vacuously), then re-run with a stubbed reader returning os.ErrNotExist and assert the flipped outcome (Pass, "no stale pins"). A check that bypassed the seam would keep reading the fixture from disk and stay Warn, so the flip is the proof of seam liveness — no coverage tool needed. Mirrors the tool-severity os.ErrNotExist simulation pattern already used in unbound-force's doctor suite. Precedent: TestCheckStaleAgentModelPins_FailOpenThroughReadFileSeam in internal/doctor/doctor_test.go (warn-stale-agent-model-pins review iteration 2).
