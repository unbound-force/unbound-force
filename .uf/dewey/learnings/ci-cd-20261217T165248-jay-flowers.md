---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-17T16:52:48Z
identity: ci-cd-20261217T165248-jay-flowers
tier: draft
as_of: "unbound-force@ddccb2d786243b842a699b263c88d9b03669c624"
---

Under `set -o pipefail`, a pipeline feeding `|| rc=$?` exit-code triage returns the RIGHTMOST non-zero exit, so a failing left-side producer (e.g., `git ls-files` exiting 128 on a fatal repository error) is silently conflated with the consumer grep's exit 1 ("no match") whenever the consumer also finds no match — a fail-open path in a guard whose contract says search errors must fail the run. Fail-closed exit-code triage over a pipeline must capture producer and consumer statuses separately: collect the producer output via command substitution and fail on its non-zero status before grepping it, or read ${PIPESTATUS[@]} immediately after the pipeline (any intervening command, including the `|| rc=$?` assignment, resets it). Observed in unbound-force quick/name-guard-hardening (PR #1585): the `git ls-files | grep` leg of the name guard masks ls-files errors as clean while the plain `git grep` leg triages correctly — the same bug class the change was written to eliminate.
