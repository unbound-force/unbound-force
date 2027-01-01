// Issue #1577: /uf.run-pipeline-plan's /uf.finale delegation must outlast
// finale's own CI watch. The budget is split across three places (the
// template's timeout and idle_timeout, uf_finale_ci_poll's default, and the
// idle watcher's tool-deferral cap), so this suite pins the relationship
// between them rather than any one value.
import { describe, it, expect } from "vitest"
import { readFileSync } from "node:fs"
import { dirname, resolve } from "node:path"
import { fileURLToPath } from "node:url"

import { CI_POLL_DEFAULT_TIMEOUT_MINUTES } from "../plugins/uf-finale/index.js"
import { IDLE_DEFERRAL_CAP_MS } from "../lib/delegation-budget.js"

const TEMPLATE = resolve(
  dirname(fileURLToPath(import.meta.url)),
  "../commands/uf.run-pipeline-plan.md",
)

// Time the finale steps around the CI watch (branch gate through PR
// creation, then return to main) keep inside the delegation's wall clock.
const NON_CI_STEPS_MS = 10 * 60 * 1000

/** Reads the finale delegation's timeout and idle_timeout from the template. */
function finaleDelegationBudget(): { timeoutMs: number; idleMs: number } {
  const text = readFileSync(TEMPLATE, "utf8").replace(/\s+/g, " ")
  const start = text.indexOf("**Delegation 2** (`/uf.finale`)")
  expect(start).toBeGreaterThanOrEqual(0)
  const section = text.slice(start)
  // Anchored to Delegation 2's own budget sentence: Delegation 1's line
  // reads "Set `timeout: 14400000` (the 4-hour command-path ceiling) and
  // omit `idle_timeout`", which this pattern cannot match.
  const budget =
    /Set `timeout: (\d+)` \((\d+) minutes\) and `idle_timeout: (\d+)`/.exec(
      section
    )
  expect(budget).not.toBeNull()
  return { timeoutMs: Number(budget![1]), idleMs: Number(budget![3]) }
}

describe("finale delegation budget (#1577)", () => {
  const ciWatchMs = CI_POLL_DEFAULT_TIMEOUT_MINUTES * 60 * 1000

  it("gives the wall clock room for the CI watch plus the steps around it", () => {
    const { timeoutMs } = finaleDelegationBudget()
    expect(timeoutMs).toBeGreaterThanOrEqual(ciWatchMs + NON_CI_STEPS_MS)
  })

  it("keeps the idle watcher deferring for the whole CI watch", () => {
    // uf_finale_ci_poll exposes no deadline, so idle defers while it runs
    // for idle_timeout plus IDLE_DEFERRAL_CAP_MS (DT-FR-014).
    const { idleMs } = finaleDelegationBudget()
    expect(idleMs + IDLE_DEFERRAL_CAP_MS).toBeGreaterThan(ciWatchMs)
  })
})
