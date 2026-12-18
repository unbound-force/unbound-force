import type { PluginInput } from "@opencode-ai/plugin"
import { afterEach, describe, expect, it } from "vitest"

import { DEFAULT_IDLE_POLL_MS, probeSubtreeActivity, unregisterProbeState } from "../lib/delegation-budget.js"
import control8 from "./fixtures/storm-replay/control-8-compactions.json"
import storm2 from "./fixtures/storm-replay/storm-2-compactions.json"
import storm4 from "./fixtures/storm-replay/storm-4-compactions.json"

/**
 * Deterministic replay of recorded delegated-child timelines through the
 * real compaction-storm detector (uf#1576, eval-infra#138).
 *
 * The executor samples a child every DEFAULT_IDLE_POLL_MS, and each
 * sample sees only the child's latest message. Substantive progress
 * (a completed non-read tool as the latest part) is visible only in the
 * short window before the next part arrives, so whether a live storm
 * aborts depends on where the samples fall. These tests remove that
 * luck: they rebuild the latest message at any instant from a recorded
 * timeline and sample it at every whole-second phase of the poll
 * interval, through the exported probeSubtreeActivity with a stub
 * client, so the module-private fold runs unchanged.
 *
 * The fixtures are trimmed from dispatched autonomous agent runs of the
 * eval-infra compaction-storm eval: ids, timestamps, roles, agents,
 * part types, tool names, and tool status and start/end times. Text is
 * dropped except the host's continuation prompt, which the detector
 * classifies by its text.
 */

type Client = PluginInput["client"]

interface RecordedPart {
  readonly id: string
  readonly created: number
  readonly type: string
  readonly tool?: string
  readonly text?: string
  readonly metadata?: Record<string, unknown>
  readonly state?: { readonly status: string; readonly time?: { readonly start?: number; readonly end?: number } }
}

interface RecordedMessage {
  readonly id: string
  readonly created: number
  readonly role: string
  readonly mode?: string
  readonly agent?: string
  readonly completed?: number
  readonly error?: boolean
  readonly parts: readonly RecordedPart[]
}

interface Timeline {
  readonly session: string
  readonly messages: readonly RecordedMessage[]
}

const POLL_S = DEFAULT_IDLE_POLL_MS / 1000

/**
 * The child's latest message as `session.messages` (limit 1) would have
 * returned it at `t`: parts created by then, each tool part pending,
 * running, or in its recorded final status by its own start and end
 * times, and the completion time only once it has passed.
 */
function latestAt(timeline: Timeline, t: number): unknown[] {
  const visible = timeline.messages.filter((message) => message.created <= t)
  const message = visible[visible.length - 1]
  if (message === undefined) {
    return []
  }
  const parts = message.parts
    .filter((part) => part.created <= t)
    .map((part) => {
      if (part.type !== "tool" || part.state?.time === undefined) {
        return part
      }
      const { start, end } = part.state.time
      const status =
        end !== undefined && end <= t ? part.state.status : start !== undefined && start <= t ? "running" : "pending"
      return { ...part, state: { ...part.state, status } }
    })
  const completed = message.completed !== undefined && message.completed <= t ? message.completed : undefined
  const info = {
    id: message.id,
    role: message.role,
    mode: message.mode,
    agent: message.agent,
    time: { created: message.created, completed },
    ...(message.error === true ? { error: {} } : {}),
  }
  return [{ info, parts }]
}

/**
 * Probe the child every poll interval from the given phase (seconds
 * after its first message) until one interval past its last activity,
 * with fresh probe state, and return the largest storm count seen.
 */
async function replayPhase(timeline: Timeline, phase: number): Promise<number> {
  const start = timeline.messages[0].created
  const end = Math.max(...timeline.messages.map((message) => message.completed ?? message.created))
  let now = 0
  const client = {
    session: {
      messages: async () => ({ data: latestAt(timeline, now) }),
      children: async () => ({ data: [] }),
    },
  } as unknown as Client
  unregisterProbeState(timeline.session)
  let max = 0
  for (let t = start + phase * 1000 + DEFAULT_IDLE_POLL_MS; t <= end + DEFAULT_IDLE_POLL_MS; t += DEFAULT_IDLE_POLL_MS) {
    now = t
    const sample = await probeSubtreeActivity(client, timeline.session, "/", new AbortController().signal)
    expect(sample).not.toBeNull()
    max = Math.max(max, sample?.maxSessionCompactionsSinceProgress ?? 0)
  }
  unregisterProbeState(timeline.session)
  return max
}

/** Largest storm count for every whole-second sampling phase of one poll interval. */
async function replayAllPhases(timeline: Timeline): Promise<number[]> {
  const maxima: number[] = []
  for (let phase = 0; phase < POLL_S; phase++) {
    maxima.push(await replayPhase(timeline, phase))
  }
  return maxima
}

function phasesAtOrAbove(maxima: readonly number[], threshold: number): number {
  return maxima.filter((max) => max >= threshold).length
}

function compactionCount(timeline: Timeline): number {
  return timeline.messages.filter((message) => message.parts.some((part) => part.type === "compaction")).length
}

afterEach(() => {
  for (const timeline of [storm4, storm2, control8]) {
    unregisterProbeState(timeline.session)
  }
})

describe("compaction-storm detector replay (uf#1576)", () => {
  it("samples each phase once per DEFAULT_IDLE_POLL_MS", () => {
    expect(POLL_S).toBe(30)
  })

  it("aborts a 4-compaction storm in 21 of 30 sampling phases at threshold 3", async () => {
    expect(compactionCount(storm4)).toBe(4)
    const maxima = await replayAllPhases(storm4)
    expect(maxima).toEqual([3, 2, 3, 3, 3, 4, 4, 4, 4, 4, 4, 4, 4, 4, 2, 2, 2, 1, 3, 3, 3, 3, 3, 3, 2, 2, 2, 2, 3, 3])
    expect(phasesAtOrAbove(maxima, 3)).toBe(21)
  })

  it("never aborts a 2-compaction child at threshold 3", async () => {
    expect(compactionCount(storm2)).toBe(2)
    const maxima = await replayAllPhases(storm2)
    expect(maxima).toEqual([1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 1, 1, 1, 1, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1])
    expect(phasesAtOrAbove(maxima, 3)).toBe(0)
  })

  it("aborts an 8-compaction control child in every phase at threshold 3 and none at 10", async () => {
    expect(compactionCount(control8)).toBe(8)
    const maxima = await replayAllPhases(control8)
    expect(maxima).toEqual([7, 6, 6, 8, 8, 8, 8, 9, 8, 7, 7, 7, 7, 7, 5, 8, 8, 6, 7, 4, 3, 3, 3, 6, 6, 6, 6, 7, 7, 7])
    expect(phasesAtOrAbove(maxima, 3)).toBe(30)
    expect(phasesAtOrAbove(maxima, 10)).toBe(0)
  })
})
