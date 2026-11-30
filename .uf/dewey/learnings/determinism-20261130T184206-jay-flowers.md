---
tag: determinism
author: jay-flowers
category: pattern
created_at: 2026-11-30T18:42:06Z
identity: determinism-20261130T184206-jay-flowers
tier: draft
as_of: "unbound-force/unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
evidence:
  - "dewey:.uf/artifacts/dispatch/6bb117f4-8e06-43f2-b02c-84b0fa0a3fb3.json"
  - "dewey:internal/scaffold/agent_model_pins.go"
  - "dewey:internal/doctor/checks.go"
---

Cross-surface Go procedures shared by two CLI surfaces stay drift-proof with one injectable core plus a defaults wrapper: export the comparison core with injected inputs (e.g. scaffold.FindStaleAgentModelPinsFS(targetDir, readFile func(string)([]byte,error), templates fs.FS)) and keep the exported convenience wrapper (FindStaleAgentModelPins = os.ReadFile + embedded assets), so a consumer's per-package injection (uf doctor's opts.ReadFile nil-fallback seam) never becomes per-package reimplementation — injection stays seam coexistence, never reimplementation. Prove the seam live with a flip test (real reads produce the warning; stubbed ErrNotExist reads flip to the clean result), and guard no-finding branches against vacuous passes with a control subtest reporting exactly the one expected finding. Observed in the warn-stale-agent-model-pins change (SC-FR-017/SC-FR-018, unbound-force internal/scaffold + internal/doctor), where the divisor review flagged the doctor check's bypass of the ReadFile seam as MEDIUM and accepted this shape as the fix.
