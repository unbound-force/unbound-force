---
tag: doctor
author: jay-flowers
category: pattern
created_at: 2026-12-13T22:40:05Z
identity: doctor-20261213T224005-jay-flowers
tier: draft
as_of: "unbound-force@b965c41"
evidence:
  - "internal/doctor/checks.go"
  - "internal/doctor/doctor_test.go"
---

Doctor checks that route on a git command's exit status across the ExecCmd seam (the checkOpencodeGitignoreVisibility visible-to-git branch reads errors.As(err, &exitErr) && exitErr.ExitCode() == 1, the same gate/stealth pattern) can only be tested with a genuine *exec.ExitError: a fabricated fmt.Errorf("exit status 1") never reaches the errors.As branch and the test silently falls through to the Warn path. Mint the real error with exec.Command("sh", "-c", "exit 1").Run() (the genuineExitOneError helper in doctor_test.go, guarded by exec.LookPath("sh") with a t.Skip fallback) and pass it through stubExecCmd's errors map keyed by the exact probe string — the visibility probe key is "env LC_ALL=C git -C <dir> check-ignore -q -- .opencode/.gitignore", assembled by the opencodeGitignoreProbeCmd helper so fixture stubs cannot drift from the command the check issues. Run-level fixtures (TestDoctorRun_AllPass, TestDoctorRun_StalePinWarningDoesNotFail) must both create .opencode/.gitignore and stub the probe as exit-1-visible, or the new SC-FR-019 advisory flips the run to Fail (absent file) or adds a stray Warn (unstubbed probe falls to the not-a-repository-signature Warn branch); TestCheckScaffoldedFiles_Missing needs the same empty-dir Pass exemption the stale-pin advisory already has because the nil-ExecCmd guard answers "not checked" before the absence branch.
