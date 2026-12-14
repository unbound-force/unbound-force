---
tag: go-testing
author: jay-flowers
category: pattern
created_at: 2026-12-14T00:05:08Z
identity: go-testing-20261214T000508-jay-flowers
tier: draft
as_of: "unbound-force@b965c41d2d4265057e5cea8b6f4ab88de3ce9874"
evidence:
  - "internal/doctor/doctor_test.go"
  - "internal/doctor/checks.go"
  - "learning/doctor-20261213T224005-jay-flowers"
---

When production code reads an exit status off *exec.ExitError via errors.As across an injected ExecCmd seam, fabricated errors such as fmt.Errorf("exit status 128") never satisfy errors.As and silently take a different branch than a real subprocess failure. Mint genuine ExitErrors by running a one-shot shell (exec.Command("sh", "-c", "exit N").Run(), skipping the test when sh is absent), and cover BOTH sides of every exit-code guard: the code that routes the healthy exit code to its branch and the code that routes genuine non-matching exit codes to the failure branch. Observed in unbound-force internal/doctor doctor_test.go (genuineExitOneError, SC-FR-019): only the exit-1 side was minted, leaving the Warn branch tested solely with fabricated errors that reach it via errors.As==false — dropping the ExitCode()==1 guard from the check would reclassify real git exit-128 failures as Pass while the whole suite stays green.
