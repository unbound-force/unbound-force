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
 * The executor samples a child every DEFAULT_IDLE_POLL_MS. Before the
 * fix each sample saw only the child's latest message, so substantive
 * progress (a completed non-read tool) was visible only in the short
 * window before the next part arrived, and whether a live child
 * aborted depended on where the samples fell. Each sample now reads
 * every message since the previous one. These tests rebuild what
 * `session.messages` returns at any instant from a recorded timeline,
 * honouring the request's limit, and sample it at every whole-second
 * phase of the poll interval, through the exported
 * probeSubtreeActivity with a stub client, so the module-private fold
 * runs unchanged.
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
 * The child's last `limit` messages as `session.messages` would have
 * returned them at `t`, oldest first: messages and parts created by
 * then, each tool part pending, running, or in its recorded final
 * status by its own start and end times, and each completion time only
 * once it has passed.
 */
function messagesAt(timeline: Timeline, t: number, limit: number): unknown[] {
  const visible = timeline.messages.filter((message) => message.created <= t)
  return visible.slice(Math.max(0, visible.length - limit)).map((message) => messageAt(message, t))
}

function messageAt(message: RecordedMessage, t: number): unknown {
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
  return { info, parts }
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
      messages: async (request: { query: { limit: number } }) => ({ data: messagesAt(timeline, now, request.query.limit) }),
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

/**
 * A synthetic real storm: after a minute of read steps the child
 * compacts `compactions` times with no non-read work in between. With
 * `stepBetween` each compaction follows an assistant step that only
 * reads; without it the host compacts again straight after each
 * continuation prompt. Each compaction is the opencode shape seen in
 * the recordings: a user message with a `compaction` part, the
 * compaction agent's summary, and a user continuation prompt flagged
 * `compaction_continue`.
 */
function syntheticStorm(session: string, compactions: number, stepBetween: boolean): Timeline {
  const messages: RecordedMessage[] = []
  let t = 1_800_000_000_000
  let n = 0
  const id = (kind: string) => `${kind}_${String(++n).padStart(4, "0")}`
  const readStep = () => {
    const start = t
    messages.push({
      id: id("msg"),
      created: start,
      role: "assistant",
      mode: "cobalt-crush-dev",
      agent: "cobalt-crush-dev",
      completed: start + 8_000,
      parts: [
        { id: id("prt"), created: start + 1_000, type: "step-start" },
        { id: id("prt"), created: start + 2_000, type: "tool", tool: "read", state: { status: "completed", time: { start: start + 2_500, end: start + 3_000 } } },
        { id: id("prt"), created: start + 4_000, type: "tool", tool: "grep", state: { status: "completed", time: { start: start + 4_500, end: start + 5_000 } } },
        { id: id("prt"), created: start + 7_900, type: "step-finish" },
      ],
    })
    t = start + 8_000
  }
  // Open with a minute of reading so the first compaction falls after
  // the first sample in every phase: the first sample reads only the
  // latest message, as before uf#1576.
  for (let step = 0; step < 8; step++) {
    readStep()
  }
  for (let c = 0; c < compactions; c++) {
    if (stepBetween && c > 0) {
      readStep()
    }
    messages.push({ id: id("msg"), created: t, role: "user", agent: "cobalt-crush-dev", parts: [{ id: id("prt"), created: t, type: "compaction" }] })
    messages.push({
      id: id("msg"),
      created: t + 10,
      role: "assistant",
      mode: "compaction",
      agent: "compaction",
      completed: t + 20_000,
      parts: [
        { id: id("prt"), created: t + 1_000, type: "step-start" },
        { id: id("prt"), created: t + 5_000, type: "text" },
        { id: id("prt"), created: t + 19_900, type: "step-finish" },
      ],
    })
    t += 20_000
    messages.push({
      id: id("msg"),
      created: t,
      role: "user",
      agent: "cobalt-crush-dev",
      parts: [{ id: id("prt"), created: t, type: "text", metadata: { compaction_continue: true } }],
    })
    t += 10
  }
  return { session, messages }
}

const stormReads = syntheticStorm("ses_synthetic_storm_reads", 5, true)
const stormBackToBack = syntheticStorm("ses_synthetic_storm_back_to_back", 5, false)

afterEach(() => {
  for (const timeline of [storm4, storm2, control8, stormReads, stormBackToBack]) {
    unregisterProbeState(timeline.session)
  }
})

/** The same storm count in every sampling phase. */
const everyPhase = (count: number): number[] => Array.from({ length: POLL_S }, () => count)

describe("compaction-storm detector replay (uf#1576)", () => {
  it("samples each phase once per DEFAULT_IDLE_POLL_MS", () => {
    expect(POLL_S).toBe(30)
  })

  // The recorded children all did real work (edits, todo writes, shell
  // commands) between compactions. Before uf#1576 the probe saw that
  // work only when a sample landed just after a non-read tool
  // completed, and counted each compaction's trigger, summary, and
  // continuation prompt as separate markers; the storm child then
  // aborted in 21 of 30 phases at threshold 3 and the control child in
  // all 30. Each probe now reads every message since the previous
  // sample and counts each compaction once, so the count no longer
  // depends on where samples fall.

  it("never aborts the 4-compaction storm child: work separates every compaction", async () => {
    expect(compactionCount(storm4)).toBe(4)
    const maxima = await replayAllPhases(storm4)
    expect(maxima).toEqual(everyPhase(1))
    expect(phasesAtOrAbove(maxima, 3)).toBe(0)
  })

  it("counts the 2-compaction child's two adjacent compactions when samples can see them", async () => {
    // Only a read step separates its two compactions, so both count.
    // The child lives 76 s, two or three samples. From phase 16 the
    // first sample falls after the first compaction (the first sample
    // reads only the latest message), and from then on the bash after
    // the second compaction resets the count within the same window
    // that shows it: a sample reports the count as it stands at that
    // instant, never a peak the child has already worked past.
    expect(compactionCount(storm2)).toBe(2)
    const maxima = await replayAllPhases(storm2)
    expect(maxima).toEqual([...Array(16).fill(2), ...Array(6).fill(0), ...Array(8).fill(1)])
    expect(phasesAtOrAbove(maxima, 3)).toBe(0)
  })

  it("never aborts the 8-compaction control child at threshold 3", async () => {
    // Two of its compactions are separated only by a read step.
    expect(compactionCount(control8)).toBe(8)
    const maxima = await replayAllPhases(control8)
    expect(maxima).toEqual(everyPhase(2))
    expect(phasesAtOrAbove(maxima, 3)).toBe(0)
    expect(phasesAtOrAbove(maxima, 10)).toBe(0)
  })

  it("aborts a synthetic storm that only reads between compactions in every phase", async () => {
    expect(compactionCount(stormReads)).toBe(5)
    const maxima = await replayAllPhases(stormReads)
    expect(maxima).toEqual(everyPhase(5))
    expect(phasesAtOrAbove(maxima, 3)).toBe(30)
  })

  it("aborts a synthetic storm that compacts straight after each continuation in every phase", async () => {
    // No step between compactions: the continuation prompt closes each
    // one, so back-to-back compactions still count once each.
    expect(compactionCount(stormBackToBack)).toBe(5)
    const maxima = await replayAllPhases(stormBackToBack)
    expect(maxima).toEqual(everyPhase(5))
    expect(phasesAtOrAbove(maxima, 3)).toBe(30)
  })
})
