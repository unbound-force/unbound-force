---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-30T03:19:48Z
identity: ci-cd-20261230T031948-jay-flowers
tier: draft
as_of: "unbound-force@0aeb3b727e7ea74baa886841245a13c0f0ad6a0a"
evidence:
  - "session: opsx/scaffold-v2-dual-emission task 2.2 quality loop"
  - "Makefile crap-gate target"
  - "scripts/crap-gate.sh"
---

Before running the local CRAP gate (`make crap-gate`) on a long-lived checkout, `git fetch origin main` first: the gate measures the working tree against the local `origin/main` ref (CRAP_GATE_BASE), and a weeks-stale ref makes main code that landed after the last fetch — review-matrix helpers, runInit changes, whole dewey/distill commits — show up as "new function over threshold" and "made worse" phantom rows. On the opsx/scaffold-v2-dual-emission checkout the stale base produced 5 phantom rows that vanished after fetching; only the 8 genuine regressions (guards and the version gate adding branches) remained to fix. Genuine regressions must be fixed by extracting complexity into helpers — the thresholds are governance gates and must never be raised.
