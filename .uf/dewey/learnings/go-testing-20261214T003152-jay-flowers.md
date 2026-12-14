---
tag: go-testing
author: jay-flowers
category: gotcha
created_at: 2026-12-14T00:31:52Z
identity: go-testing-20261214T003152-jay-flowers
tier: draft
as_of: "unbound-force@b965c41d2d4265057e5cea8b6f4ab88de3ce9874"
---

When production code reads an exit status off *exec.ExitError via errors.As across an injected ExecCmd seam, a fabricated error such as fmt.Errorf("exit status 1") never reaches that branch — os.ProcessState cannot be constructed with a real exit code through the public API, so a stub returning a string error silently skips the exit-code-specific path. Tests must mint a genuine ExitError with a one-shot subprocess (exec.Command("sh", "-c", "exit 1").Run()), guarded by an exec.LookPath skip when sh is unavailable. Precedent: genuineExitOneError in internal/doctor/doctor_test.go (PR #1467, SC-FR-019 visibility advisory).
