---
tag: sandbox
author: jay-flowers
category: context
created_at: 2026-12-30T20:47:19Z
identity: sandbox-20261230T204719-jay-flowers
tier: draft
as_of: "unbound-force@bbdd11c22925ab41a6078a26dfc0ed4a0fab8eeb"
---

Code-council review of opsx/sandbox-opencode-major-matching (correlation 943fa806, 2026-12-30): 7 reviewers ran clean (adversary at heavy; architect, curator, determinism, gaze-testing, guard, linguist at standard), verdict APPROVE WITH ADVISORIES with three LOW, non-blocking findings — (1) runExecWithTimeout in internal/sandbox/version.go spawns a goroutine per call and does not cancel the underlying exec.Command on timeout, so a hung `opencode --version` leaks the goroutine until process exit (action dont-act: 3s timeout, single call per op); (2) isBinaryNotFound matches generic substrings ("not found", "no such file", "not installed") that can misclassify a wrapped pull/inspect error as absent-binary and silently fall back to :latest instead of failing clearly (action dont-act: theoretical); (3) sandbox_test.go reached 10,386 lines and should eventually split by concern into version_test.go / port_test.go (action defer: maintainability only). The Gaze side confirmed nothing new: whole-repo CRAPload 29/30, GazeCRAPload 11/12, avg contract coverage 89.79%, sandbox.Start Q4_Dangerous at CRAP 33.3 is pre-existing with 100% contract coverage. Four reviewers emitted empty-coverage-attestation warnings (missing "Files Reviewed" block) — advisory quality signal only. The whole-repo phase-7 gate (make check, crap-gate, eval-scenarios, council pipeline tests 91/91) had already validated the change; the council added no blocking work.
