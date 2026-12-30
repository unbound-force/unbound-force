// Direct contract tests for the executor watchdog's timeout envelope
// (design D4), the inherited-budget clamp, and the first-cause-wins
// abort-cause precedence. The executor suites cover the watchdog
// through integration paths; these tests pin the observable contract
// of the state machine itself.
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import {
  registerDeadline,
  unregisterDeadline,
  type ProbeClient,
} from "../lib/delegation-budget.js";
import {
  createExecutorWatchdog,
  type ExecutorWatchdog,
} from "../lib/executor-watchdog.js";

const DIRECTORY = "/watchdog-test";
const PARENT_ID = "watchdog-parent";
const CHILD_ID = "watchdog-child";

type ScriptMessage = {
  info: { id: string; time?: { completed?: number | undefined } };
  parts: unknown[];
};

// A compaction-marker message; distinct ids are distinct counted markers.
function compaction(id: string): ScriptMessage {
  return {
    info: { id, time: { completed: undefined } },
    parts: [{ type: "compaction", auto: true }],
  };
}

// A v1-shaped probe client whose message script advances one entry per
// messages() call (the last entry repeats), mirroring the scriptClient
// harness the storm-detector suite uses.
function scriptProbeClient(script: readonly ScriptMessage[]): ProbeClient {
  const indices = new Map<string, number>();
  return {
    session: {
      get: async () => ({ data: { parentID: undefined } }),
      messages: async (request: { path: { id: string } }) => {
        if (script.length === 0) {
          return { data: [] };
        }
        const next = Math.min(
          (indices.get(request.path.id) ?? -1) + 1,
          script.length - 1,
        );
        indices.set(request.path.id, next);
        return { data: [script[next]] };
      },
      children: async () => ({ data: [] }),
    },
  };
}

interface Harness {
  watchdog: ExecutorWatchdog;
  interrupts: Array<{ id: string; signal: AbortSignal }>;
}

async function createHarness(options: {
  script?: readonly ScriptMessage[];
  controller?: AbortController;
  timeoutMilliseconds?: number;
  idleTimeoutMilliseconds?: number;
  idlePollMilliseconds?: number;
  stormThreshold?: number;
}): Promise<Harness> {
  const interrupts: Array<{ id: string; signal: AbortSignal }> = [];
  const watchdog = await createExecutorWatchdog({
    probeClient: scriptProbeClient(options.script ?? []),
    sessionID: PARENT_ID,
    directory: DIRECTORY,
    parentAbort: (options.controller ?? new AbortController()).signal,
    timeoutMilliseconds: options.timeoutMilliseconds ?? 60_000,
    ...(options.idleTimeoutMilliseconds === undefined
      ? {}
      : { idleTimeoutMilliseconds: options.idleTimeoutMilliseconds }),
    ...(options.idlePollMilliseconds === undefined
      ? {}
      : { idlePollMilliseconds: options.idlePollMilliseconds }),
    ...(options.stormThreshold === undefined
      ? {}
      : { stormThreshold: options.stormThreshold }),
    interruptChild: async (sessionID: string, signal: AbortSignal) => {
      interrupts.push({ id: sessionID, signal });
    },
  });
  watchdog.childID = CHILD_ID;
  return { watchdog, interrupts };
}

describe("createExecutorWatchdog", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("reports the full wall-clock envelope when the wall clock expires unprobed", async () => {
    const { watchdog, interrupts } = await createHarness({
      timeoutMilliseconds: 10_000,
    });
    expect(watchdog.budget).toEqual({
      effectiveMs: 10_000,
      clamped: false,
      exhausted: false,
    });
    expect(watchdog.effectiveMilliseconds).toBe(10_000);
    watchdog.arm();
    await vi.advanceTimersByTimeAsync(10_000);
    expect(watchdog.abortCause).toBe("timeout");
    expect(watchdog.linkedAbort.signal.aborted).toBe(true);
    expect(watchdog.linkedAbort.signal.reason).toBeInstanceOf(Error);
    expect((watchdog.linkedAbort.signal.reason as Error).message).toContain(
      "invoke_agent run timed out",
    );
    expect(interrupts).toHaveLength(1);
    expect(interrupts[0]?.id).toBe(CHILD_ID);
    const details = watchdog.timeoutDetails("wall_clock");
    expect(details).toMatchObject({
      kind: "wall_clock",
      effective_ms: 10_000,
      requested_ms: 10_000,
      budget_clamped: false,
      idle_timeout_ms: null,
      child_active: null,
      last_progress_ms_ago: null,
      pending_question: false,
      running_tool: null,
      storm_session_id: null,
    });
    expect(details.elapsed_ms).toBeGreaterThanOrEqual(10_000);
    await watchdog.dispose();
  });

  it("reports the idle envelope with probe-derived fields once the idle window lapses", async () => {
    const { watchdog } = await createHarness({
      timeoutMilliseconds: 60_000,
      idleTimeoutMilliseconds: 200,
      idlePollMilliseconds: 50,
    });
    watchdog.arm();
    await vi.advanceTimersByTimeAsync(300);
    expect(watchdog.abortCause).toBe("idle");
    const details = watchdog.timeoutDetails("idle");
    expect(details).toMatchObject({
      kind: "idle",
      effective_ms: 60_000,
      requested_ms: 60_000,
      budget_clamped: false,
      idle_timeout_ms: 200,
      child_active: false,
      pending_question: false,
      running_tool: null,
      storm_session_id: null,
    });
    expect(details.last_progress_ms_ago).not.toBeNull();
    expect(details.elapsed_ms).toBeGreaterThanOrEqual(250);
    await watchdog.dispose();
  });

  it("reports the storm envelope naming the storming session", async () => {
    const script = [
      compaction("storm-c1"),
      compaction("storm-c2"),
      compaction("storm-c3"),
    ];
    const { watchdog } = await createHarness({
      script,
      timeoutMilliseconds: 60_000,
      idlePollMilliseconds: 25,
      stormThreshold: 2,
    });
    watchdog.arm();
    await vi.advanceTimersByTimeAsync(200);
    expect(watchdog.abortCause).toBe("storm");
    expect(watchdog.stormSessionID).toBe(CHILD_ID);
    expect(watchdog.stormCompactions).toBeGreaterThanOrEqual(2);
    const details = watchdog.timeoutDetails("storm", watchdog.stormSessionID);
    expect(details).toMatchObject({
      kind: "storm",
      storm_session_id: CHILD_ID,
      budget_clamped: false,
      pending_question: false,
      running_tool: null,
    });
    expect(details.child_active).toBe(true);
    await watchdog.dispose();
  });

  it("clamps the wall clock to the inherited budget without exhausting it", async () => {
    registerDeadline(PARENT_ID, Date.now() + 110_000, undefined);
    try {
      const { watchdog } = await createHarness({
        timeoutMilliseconds: 60_000,
      });
      expect(watchdog.budget).toEqual({
        effectiveMs: 50_000,
        clamped: true,
        exhausted: false,
      });
      expect(watchdog.effectiveMilliseconds).toBe(50_000);
      watchdog.arm();
      await vi.advanceTimersByTimeAsync(45_000);
      expect(watchdog.abortCause).toBeNull();
      await vi.advanceTimersByTimeAsync(10_000);
      expect(watchdog.abortCause).toBe("timeout");
      const details = watchdog.timeoutDetails("wall_clock");
      expect(details).toMatchObject({
        kind: "wall_clock",
        effective_ms: 50_000,
        requested_ms: 60_000,
        budget_clamped: true,
        idle_timeout_ms: null,
      });
      await watchdog.dispose();
    } finally {
      unregisterDeadline(PARENT_ID);
    }
  });

  it("marks an exhausted inherited budget as clamped with the leftover window", async () => {
    registerDeadline(PARENT_ID, Date.now() + 70_000, undefined);
    try {
      const { watchdog } = await createHarness({
        timeoutMilliseconds: 60_000,
      });
      expect(watchdog.budget).toEqual({
        effectiveMs: 10_000,
        clamped: true,
        exhausted: true,
      });
      const details = watchdog.timeoutDetails("budget");
      expect(details).toMatchObject({
        kind: "budget",
        effective_ms: 10_000,
        requested_ms: 60_000,
        budget_clamped: true,
      });
      await watchdog.dispose();
    } finally {
      unregisterDeadline(PARENT_ID);
    }
  });

  it("keeps the timeout cause when the parent aborts after the wall clock fired", async () => {
    const controller = new AbortController();
    const { watchdog, interrupts } = await createHarness({
      controller,
      timeoutMilliseconds: 10_000,
    });
    watchdog.arm();
    vi.advanceTimersByTime(10_000);
    expect(watchdog.abortCause).toBe("timeout");
    const reason = watchdog.linkedAbort.signal.reason;
    controller.abort(new Error("parent stop"));
    expect(watchdog.abortCause).toBe("timeout");
    expect(watchdog.linkedAbort.signal.reason).toBe(reason);
    await vi.advanceTimersByTimeAsync(0);
    expect(watchdog.abortCause).toBe("timeout");
    expect(interrupts).toHaveLength(1);
    expect(interrupts.every((entry) => entry.id === CHILD_ID)).toBe(true);
    await watchdog.dispose();
  });

  it("keeps the cancelled cause when the wall clock fires after the parent aborted", async () => {
    const controller = new AbortController();
    const { watchdog } = await createHarness({
      controller,
      timeoutMilliseconds: 10_000,
    });
    watchdog.arm();
    controller.abort(new Error("parent stop"));
    expect(watchdog.abortCause).toBe("cancelled");
    expect(watchdog.linkedAbort.signal.aborted).toBe(true);
    await vi.advanceTimersByTimeAsync(15_000);
    expect(watchdog.abortCause).toBe("cancelled");
    expect((watchdog.linkedAbort.signal.reason as Error).message).toBe(
      "parent stop",
    );
    await watchdog.dispose();
  });
});
