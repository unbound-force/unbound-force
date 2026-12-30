---
tag: ci-reliability
author: jay-flowers
category: gotcha
created_at: 2026-12-30T03:49:10Z
identity: ci-reliability-20261230T034910-jay-flowers
tier: draft
as_of: "unbound-force@42b4af1a99fbe96e4fcef6f6af2f85038d81f4b1"
---

A CI probe's settle deadline only bounds runtime if each polled call is bounded too. Two traps seen together in a poll-loop probe (OpenCode v2 plugin load check, .opencode/lib/plugin-load-check.ts): (1) spawnSync without a `timeout` option can hang past the loop's own deadline and stall a required CI check until the platform's default job timeout — worse when no job in the workflow sets timeout-minutes, since the aggregate gate (if: always()) just waits; bound the polled call (spawnSync `timeout`/`killSignal`), not only the loop. (2) When a shape-validation throw precedes the deadline check, the deadline diagnostic that carries the child's last stderr is dead code for exactly the spawn-failure case its docstring was written for — an empty-stdout crash (status non-null, stack on captured stderr) surfaces as a misleading "unrecognized output" error while the only copy of the crash detail is dropped, because the probe captured stderr internally and never echoes it. Route immediate shape errors through the same stderr-carrying diagnostic, or append the captured stderr to every rethrow.
