import { describe, expect, it, vi } from "vitest"

import {
  createMockSpawn,
  mockProcess,
  patchBunSpawn,
  type MockSpawnFn,
  type SpawnImplementation,
} from "./helpers/gh-spawn-mock.js"
import {
  classifyError,
  createGhCliRunner,
  defaultGhCliRunner,
  deriveBaseRepository,
  deriveCheckEligibility,
  ensureGhAvailable,
  GH_AVAILABILITY_PROBE_TIMEOUT_MS,
  GH_CLI_TIMEOUT_MS,
  ghFailureError,
  KNOWN_CHECK_BUCKETS,
  runGhCommand,
  runGhCommandTolerant,
  tryParseJsonArray,
  type GhSpawnOptions,
  type GhSpawnProcess,
} from "../lib/gh-spawn.js"

// This suite covers the shared gh-CLI seam extracted for the
// review-dispatch v1/v2 port (FR-009 step (a), UF-FR-015): the
// throw-on-failure runner, the exit-code-tolerant twin, the
// availability probe, and the pure helpers the gh-backed fetch cores
// share. The Bun.spawn default resolves globalThis at call time, so the
// shared spawn-mock harness (helpers/gh-spawn-mock.ts) patches the
// global exactly as the v1 plugin suites do; the injectable-seam cases
// prove fakes can intercept gh calls without touching the global, which
// is what the dual adapters require.

/** Drain helper: encode text as a single-chunk UTF-8 stream. */
function textStream(text: string): ReadableStream<Uint8Array> {
  const encoder = new TextEncoder()
  return new ReadableStream<Uint8Array>({
    start(controller) {
      controller.enqueue(encoder.encode(text))
      controller.close()
    },
  })
}

/**
 * A spawn whose process never exits on its own — only the abort signal
 * rejects `exited`, mirroring how Bun.kill surfaces AbortSignal timeouts.
 */
function hangingSpawn(): SpawnImplementation {
  return (args: string[], options?: unknown): GhSpawnProcess => {
    const signal = (options as GhSpawnOptions | undefined)?.signal
    return {
      stdout: textStream(""),
      stderr: textStream(""),
      exited: new Promise<number>((_, reject) => {
        signal?.addEventListener("abort", () => {
          reject(new DOMException("The operation was aborted", "AbortError"))
        })
      }),
    }
  }
}

/** Install a spawn on the Bun global and return the restore function. */
function withSpawn(spawn: SpawnImplementation | MockSpawnFn): () => void {
  return patchBunSpawn(spawn as SpawnImplementation)
}

describe("GH_CLI_TIMEOUT_MS and probe constants", () => {
  it("pins the default gh invocation timeout at 30 seconds", () => {
    expect(GH_CLI_TIMEOUT_MS).toBe(30_000)
  })

  it("pins the availability probe timeout at 5 seconds", () => {
    expect(GH_AVAILABILITY_PROBE_TIMEOUT_MS).toBe(5_000)
  })

  it("pins the documented check buckets", () => {
    expect([...KNOWN_CHECK_BUCKETS].sort()).toStrictEqual(["cancel", "fail", "pass", "pending", "skipping"])
  })
})

describe("ghFailureError()", () => {
  const cases: readonly { readonly name: string; readonly stderr: string; readonly exitCode: number; readonly ghCode: string; readonly retryable: boolean; readonly message: string }[] = [
    { name: "timeout text classifies as timeout", stderr: "command timed out\n", exitCode: 1, ghCode: "timeout", retryable: true, message: "gh CLI timed out: command timed out" },
    { name: "rate limit text classifies as rate_limited", stderr: "rate limit exceeded\n", exitCode: 1, ghCode: "rate_limited", retryable: true, message: "GitHub API rate limited: rate limit exceeded" },
    { name: "auth text classifies as gh_auth_failed", stderr: "please run gh auth login\n", exitCode: 1, ghCode: "gh_auth_failed", retryable: false, message: "gh CLI is not authenticated (exit 1): please run gh auth login" },
    { name: "exit 4 falls back to gh_auth_failed", stderr: "nope\n", exitCode: 4, ghCode: "gh_auth_failed", retryable: false, message: "gh CLI is not authenticated (exit 4): nope" },
    { name: "anything else is api_error", stderr: "boom\n", exitCode: 1, ghCode: "api_error", retryable: false, message: "gh CLI failed (exit 1): boom" },
  ]

  for (const testCase of cases) {
    it(`annotates the shared classification: ${testCase.name}`, () => {
      const error = ghFailureError(testCase.stderr, testCase.exitCode)
      expect(error).toBeInstanceOf(Error)
      expect(error.ghCode).toBe(testCase.ghCode)
      expect(error.retryable).toBe(testCase.retryable)
      expect(error.message).toBe(testCase.message)
    })
  }
})

describe("classifyError()", () => {
  it("maps AbortSignal timeouts to the retryable timeout code", () => {
    const abort = new DOMException("The operation was aborted", "AbortError")
    expect(classifyError(abort, "fallback_code", "fallback message")).toStrictEqual({
      error: true,
      code: "timeout",
      message: "gh CLI call timed out",
      retryable: true,
    })
  })

  it("carries a gh-annotated error's code and retryability", () => {
    const annotated = Object.assign(new Error("gh CLI failed (exit 1): boom"), { ghCode: "api_error", retryable: false })
    expect(classifyError(annotated, "fallback_code", "fallback message")).toStrictEqual({
      error: true,
      code: "api_error",
      message: "gh CLI failed (exit 1): boom",
      retryable: false,
    })
  })

  it("defaults retryability to false when the annotation omits it", () => {
    const annotated = Object.assign(new Error("limited"), { ghCode: "rate_limited" })
    expect(classifyError(annotated, "fallback_code", "fallback message")).toStrictEqual({
      error: true,
      code: "rate_limited",
      message: "limited",
      retryable: false,
    })
  })

  it("falls back to the caller's code for plain Errors", () => {
    expect(classifyError(new Error("surprise"), "fetch_failed", "fallback message")).toStrictEqual({
      error: true,
      code: "fetch_failed",
      message: "surprise",
      retryable: false,
    })
  })

  it("uses the fallback message for non-Error throwables", () => {
    expect(classifyError("not an error", "fetch_failed", "gh call failed")).toStrictEqual({
      error: true,
      code: "fetch_failed",
      message: "gh call failed",
      retryable: false,
    })
  })
})

describe("runGhCommand() via the patched Bun global", () => {
  it("resolves stdout on exit 0 with the full gh argument array", async () => {
    const mock = createMockSpawn({ "pr view": { stdout: '{"number":7}', stderr: "", exitCode: 0 } })
    const restore = withSpawn(mock)
    try {
      await expect(runGhCommand(["pr", "view", "7", "--json", "number"])).resolves.toBe('{"number":7}')
      expect(mock).toHaveBeenCalledTimes(1)
      expect(mock.mock.calls[0][0]).toStrictEqual(["gh", "pr", "view", "7", "--json", "number"])
    } finally {
      restore()
    }
  })

  it("throws a gh-annotated error on non-zero exit", async () => {
    const mock = createMockSpawn({ "pr view": { stdout: "", stderr: "not found", exitCode: 1 } })
    const restore = withSpawn(mock)
    try {
      const failure = await runGhCommand(["pr", "view", "999"]).then(
        () => null,
        (error: unknown) => error,
      )
      expect(failure).toBeInstanceOf(Error)
      expect((failure as Error & { ghCode?: string }).ghCode).toBe("api_error")
      expect((failure as Error).message).toBe("gh CLI failed (exit 1): not found")
    } finally {
      restore()
    }
  })

  it("propagates AbortSignal timeouts for the caller to classify", async () => {
    const restore = withSpawn(hangingSpawn())
    try {
      const failure = await runGhCommand(["api", "repos/x/y"], 25).then(
        () => null,
        (error: unknown) => error,
      )
      expect(failure).toBeInstanceOf(DOMException)
      expect((failure as DOMException).name).toBe("AbortError")
      expect(classifyError(failure, "fetch_failed", "fallback")).toStrictEqual({
        error: true,
        code: "timeout",
        message: "gh CLI call timed out",
        retryable: true,
      })
    } finally {
      restore()
    }
  })

  it("fails with a clear error when the Bun global has no spawn", async () => {
    const runtime = globalThis as typeof globalThis & { Bun?: { spawn?: unknown } }
    const original = runtime.Bun
    runtime.Bun = {}
    try {
      await expect(runGhCommand(["auth", "status"])).rejects.toThrow("Bun.spawn is unavailable in this runtime")
    } finally {
      runtime.Bun = original
    }
  })
})

describe("runGhCommandTolerant() via the patched Bun global", () => {
  it("resolves the raw streams and exit code without throwing", async () => {
    const mock = createMockSpawn({
      "pr checks": { stdout: '[{"name":"CI","state":"completed","bucket":"fail","link":"l"}]', stderr: "", exitCode: 8 },
    })
    const restore = withSpawn(mock)
    try {
      await expect(runGhCommandTolerant(["pr", "checks", "7", "--json", "name"])).resolves.toStrictEqual({
        stdout: '[{"name":"CI","state":"completed","bucket":"fail","link":"l"}]',
        stderr: "",
        exitCode: 8,
      })
      expect(mock.mock.calls[0][0]).toStrictEqual(["gh", "pr", "checks", "7", "--json", "name"])
    } finally {
      restore()
    }
  })

  // Note: the tolerant twin's AbortSignal timeout (GH_CLI_TIMEOUT_MS,
  // no override) shares drainGhProcess with the throwing twin, whose
  // 25-millisecond hanging-spawn test above covers the shared abort
  // propagation without waiting the full 30-second default.
})

describe("createGhCliRunner() with an injected spawn seam", () => {
  it("routes both runner styles through the injected seam without the global", async () => {
    const spawn = vi.fn(
      (args: readonly string[], _options: GhSpawnOptions): GhSpawnProcess =>
        mockProcess({
          stdout: args.includes("checks") ? "[]" : "ok",
          stderr: "",
          exitCode: args.includes("checks") ? 8 : 0,
        }),
    )
    const runner = createGhCliRunner(spawn as unknown as (args: readonly string[], options: GhSpawnOptions) => GhSpawnProcess)

    await expect(runner.runGhCommand(["auth", "status"])).resolves.toBe("ok")
    await expect(runner.runGhCommandTolerant(["pr", "checks", "7"])).resolves.toStrictEqual({
      stdout: "[]",
      stderr: "",
      exitCode: 8,
    })
    expect(spawn).toHaveBeenCalledTimes(2)
    expect(spawn.mock.calls[0][0]).toStrictEqual(["gh", "auth", "status"])
    expect(spawn.mock.calls[1][0]).toStrictEqual(["gh", "pr", "checks", "7"])
  })

  it("honors the caller's timeout override on the throwing style", async () => {
    const spawn = vi.fn(hangingSpawn())
    const runner = createGhCliRunner(spawn as unknown as (args: readonly string[], options: GhSpawnOptions) => GhSpawnProcess)
    await expect(runner.runGhCommand(["run", "view", "1", "--log-failed"], 20)).rejects.toThrow(
      "The operation was aborted",
    )
    const signal = (spawn.mock.calls[0][1] as GhSpawnOptions).signal
    expect(signal.aborted).toBe(true)
  })

  it("exposes a default runner that resolves the Bun global at call time", async () => {
    expect(defaultGhCliRunner.runGhCommand).toBeTypeOf("function")
    expect(defaultGhCliRunner.runGhCommandTolerant).toBeTypeOf("function")
    const mock = createMockSpawn({ "auth status": { stdout: "Logged in", stderr: "", exitCode: 0 } })
    const restore = withSpawn(mock)
    try {
      // Patched AFTER module load: the default runner must still see it.
      await expect(defaultGhCliRunner.runGhCommand(["auth", "status"])).resolves.toBe("Logged in")
    } finally {
      restore()
    }
  })
})

describe("ensureGhAvailable()", () => {
  it("returns null when gh is present and authenticated", async () => {
    const spawn = vi.fn((_args: readonly string[], _options: GhSpawnOptions): GhSpawnProcess =>
      mockProcess({ stdout: "", stderr: "", exitCode: 0 }),
    )
    const runGhCommand = vi.fn(async (_args: readonly string[], _timeoutMs?: number): Promise<string> => "")
    const result = await ensureGhAvailable({
      spawn: spawn as unknown as (args: readonly string[], options: GhSpawnOptions) => GhSpawnProcess,
      runGhCommand,
    })
    expect(result).toBeNull()
    expect(spawn.mock.calls[0][0]).toStrictEqual(["which", "gh"])
    expect(runGhCommand.mock.calls[0][0]).toStrictEqual(["auth", "status"])
  })

  it("reports gh_not_found when the which probe exits non-zero", async () => {
    const spawn = vi.fn((_args: readonly string[], _options: GhSpawnOptions): GhSpawnProcess =>
      mockProcess({ stdout: "", stderr: "not found", exitCode: 1 }),
    )
    const runGhCommand = vi.fn(async (): Promise<string> => "")
    await expect(
      ensureGhAvailable({
        spawn: spawn as unknown as (args: readonly string[], options: GhSpawnOptions) => GhSpawnProcess,
        runGhCommand,
      }),
    ).resolves.toStrictEqual({
      error: true,
      code: "gh_not_found",
      message: "gh CLI not found in PATH. Install from https://cli.github.com/",
      retryable: false,
    })
    expect(runGhCommand).not.toHaveBeenCalled()
  })

  it("reports gh_not_found when the which probe throws", async () => {
    const spawn = vi.fn((): GhSpawnProcess => {
      throw new Error("spawn exploded")
    })
    await expect(
      ensureGhAvailable({ spawn: spawn as unknown as (args: readonly string[], options: GhSpawnOptions) => GhSpawnProcess }),
    ).resolves.toStrictEqual({
      error: true,
      code: "gh_not_found",
      message: "gh CLI not found in PATH. Install from https://cli.github.com/",
      retryable: false,
    })
  })

  it("reports gh_auth_failed with the underlying message when auth status throws an Error", async () => {
    const spawn = vi.fn((_args: readonly string[], _options: GhSpawnOptions): GhSpawnProcess =>
      mockProcess({ stdout: "", stderr: "", exitCode: 0 }),
    )
    const runGhCommand = vi.fn(async (): Promise<string> => {
      throw new Error("gh CLI is not authenticated (exit 4): token expired")
    })
    await expect(
      ensureGhAvailable({
        spawn: spawn as unknown as (args: readonly string[], options: GhSpawnOptions) => GhSpawnProcess,
        runGhCommand,
      }),
    ).resolves.toStrictEqual({
      error: true,
      code: "gh_auth_failed",
      message: "gh CLI is not authenticated (exit 4): token expired",
      retryable: false,
    })
  })

  it("uses the fallback message when auth status rejects with a non-Error", async () => {
    const spawn = vi.fn((_args: readonly string[], _options: GhSpawnOptions): GhSpawnProcess =>
      mockProcess({ stdout: "", stderr: "", exitCode: 0 }),
    )
    const runGhCommand = vi.fn(async (): Promise<string> => {
      throw "raw string failure"
    })
    await expect(
      ensureGhAvailable({
        spawn: spawn as unknown as (args: readonly string[], options: GhSpawnOptions) => GhSpawnProcess,
        runGhCommand,
      }),
    ).resolves.toStrictEqual({
      error: true,
      code: "gh_auth_failed",
      message: "gh auth status failed",
      retryable: false,
    })
  })

  it("runs the prologue through the patched Bun global by default", async () => {
    const mock = createMockSpawn()
    const restore = withSpawn(mock)
    try {
      await expect(ensureGhAvailable()).resolves.toBeNull()
      expect(mock.mock.calls[0][0]).toStrictEqual(["which", "gh"])
      expect(mock.mock.calls[1][0]).toStrictEqual(["gh", "auth", "status"])
    } finally {
      restore()
    }
  })
})

describe("deriveBaseRepository()", () => {
  it("derives owner/repo from a base-repository PR url", () => {
    expect(deriveBaseRepository("https://github.com/unbound-force/unbound-force/pull/1852")).toBe(
      "unbound-force/unbound-force",
    )
  })

  it("rejects urls that are not base-repository PR urls", () => {
    expect(deriveBaseRepository("https://github.com/unbound-force/unbound-force")).toBeNull()
    expect(deriveBaseRepository("https://gitlab.com/a/b/pull/1")).toBeNull()
    expect(deriveBaseRepository("https://github.com/a/b/pull/not-a-number")).toBeNull()
    expect(deriveBaseRepository("")).toBeNull()
  })
})

describe("tryParseJsonArray()", () => {
  it("parses a JSON array", () => {
    expect(tryParseJsonArray('[{"name":"CI"}]')).toStrictEqual([{ name: "CI" }])
  })

  it("parses an empty array", () => {
    expect(tryParseJsonArray("[]")).toStrictEqual([])
  })

  it("rejects parseable non-arrays", () => {
    expect(tryParseJsonArray('{"name":"CI"}')).toBeNull()
    expect(tryParseJsonArray("null")).toBeNull()
  })

  it("rejects unparseable text", () => {
    expect(tryParseJsonArray("no checks reported")).toBeNull()
    expect(tryParseJsonArray("")).toBeNull()
  })
})

describe("deriveCheckEligibility()", () => {
  it("classifies passing when no check fails or is pending", () => {
    expect(deriveCheckEligibility(["pass", "pass"])).toStrictEqual({ eligibility: "passing", warnings: [] })
  })

  it("classifies passing with zero checks", () => {
    expect(deriveCheckEligibility([])).toStrictEqual({ eligibility: "passing", warnings: [] })
  })

  it("classifies failing when any check fails", () => {
    expect(deriveCheckEligibility(["pass", "fail", "pending"])).toStrictEqual({
      eligibility: "failing",
      warnings: [],
    })
  })

  it("classifies pending for pending and cancel buckets without warnings", () => {
    expect(deriveCheckEligibility(["pass", "pending", "cancel"])).toStrictEqual({
      eligibility: "pending",
      warnings: [],
    })
  })

  it("classifies unknown buckets fail-closed as pending with one warning each", () => {
    expect(deriveCheckEligibility(["pass", "weird", "weird", "other"])).toStrictEqual({
      eligibility: "pending",
      warnings: [
        'unknown check bucket "weird" classified as pending (fail-closed)',
        'unknown check bucket "other" classified as pending (fail-closed)',
      ],
    })
  })

  it("keeps skipping as a known passing bucket", () => {
    expect(deriveCheckEligibility(["skipping"])).toStrictEqual({ eligibility: "passing", warnings: [] })
  })
})
