---
tag: opsx-fix-init-gitignore-gaps
author: jay-flowers
category: context
created_at: 2026-12-14T00:06:03Z
identity: opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers
tier: draft
as_of: "unbound-force@b965c41d2d4265057e5cea8b6f4ab88de3ce9874"
evidence:
  - "openspec/changes/fix-init-gitignore-gaps/specs/scaffold/spec.md"
  - "internal/scaffold/scaffold.go"
  - "internal/doctor/checks.go"
  - "unbound-force#1465"
---

Retrospective for openspec change fix-init-gitignore-gaps (issue #1465, branch opsx/fix-init-gitignore-gaps, 2026-12-13/14): the root-cause insight is that a managed-file reconciler which merges by appending missing canonical lines is blind to lines that neutralize the deployment itself — opencode writes .opencode/.gitignore containing a `.gitignore` line, the file ignores itself, and append-only reconciliation preserved that, so the file uf meant to deploy never reached the scaffold commit. The fix pattern: treat deployment-neutralizing lines as a closed exact-equality removal set (`.gitignore`, `/.gitignore` — no prefix or substring matching) applied before appending missing canonical lines; unknown user lines survive, re-runs stay idempotent, and a read-only doctor probe (checkOpencodeGitignoreVisibility via git check-ignore with discrete canonicalized argv) flags the failure mode in already-scaffolded repos. Managed gitignoreBlock runtime entries (.uf/gateway.pid, .uf/replicator/replicator.log, .opencode/undefined/) reach existing repos through the managed-region upgrade, retiring repo-local workaround tails. Review insights recorded as advisories — spec gate (APPROVE WITH ADVISORIES, 2 LOW): SC-FR-019 TargetDir discrete-argv requirement is design-inherited but not prose-explicit; SC-FR-015 atomic-write semantics not prose-explicit; code gate (APPROVE WITH ADVISORIES, 1 MEDIUM + 2 LOW): the repo-.gitignore unmanaged-tail acceptance scenario lacks its automated assertion, two legacy 0755 octal literals in doctor_test.go (:1472, :1758), and the genuine exit-128 Warn-branch subtest is missing. Process insight: durable checkpoint state (phases array, spec-review iterations, recorded human_decision_ref) fully survived a mid-run context storm — get_progress re-anchoring plus detect_resume reconciliation recovered every green step without re-execution; the recurring plugin-test lock race (a concurrent opencode host writing a gitignored package-lock.json) was signature-verified environmental at all six gates and never misclassified as branch-caused.
