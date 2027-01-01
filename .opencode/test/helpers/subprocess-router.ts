/**
 * Per-test subprocess router for execFileSync-backed git/gh seams.
 *
 * The golden-output-shape.test.ts pattern (its installSubprocessRouter),
 * reshaped as a shared closure-scoped helper (the bun-runtime.ts and
 * gh-spawn-mock.ts shared-extraction precedents; default.md CS-004):
 * the calling suite's own `vi.mock("node:child_process", ...)` installs
 * the vi.fn()s, and this helper replaces the execFileSync implementation
 * for ONE test with its own git/gh responses — no module-global state to
 * reset, so the suite's usual beforeEach-installed router keeps governing
 * every test that does not call this helper (TC-005 independence).
 *
 * Differences from the golden harness, by design:
 * - Responses live in the per-call closure, not module state, so a
 *   forgotten reset can never leak one test's git fixtures into the next.
 * - A response entry may be a string (returned stdout) or
 *   `{ error: string }` (thrown Error), so failure-path tools —
 *   git_merge's conflict detection and resolve_review_thread's 404
 *   no-op classification — are mockable without a shell.
 *
 * Importing suites MUST keep a hoisted `vi.mock("node:child_process")`
 * that replaces execFileSync with a vi.fn(); the helper configures that
 * mock through vi.mocked. Unconfigured invocations throw so any
 * unexpected shell-out surfaces as a loud test failure (fail-closed).
 */

import { execFileSync } from "node:child_process"

import { vi } from "vitest"

// ── Types ────────────────────────────────────────────────────

/** A configured subprocess failure: thrown as an Error carrying `error`. */
export interface SubprocessThrow {
  readonly error: string
}

/** One git response: returned stdout, or a thrown failure. */
export type GitResponse = string | SubprocessThrow

/** One gh response: returned stdout, or a thrown failure. */
export type GhResponse = string | SubprocessThrow

/** Router configuration: git keyed by exact invocation, gh by ordered regex. */
export interface SubprocessRouterOptions {
  /**
   * git responses keyed by the exact `<command> <args joined by spaces>`
   * invocation. Keys absent from the map throw.
   */
  readonly git?: Readonly<Record<string, GitResponse>>
  /**
   * gh responses as ordered regex-to-output pairs matched against the
   * joined argv (gh command strings embed unpredictable temp paths).
   * No pair matching throws.
   */
  readonly gh?: ReadonlyArray<readonly [RegExp, GhResponse]>
}

// ── Router installation ──────────────────────────────────────

/** Serve one configured response: return stdout or throw the pinned error. */
function serve(entry: GitResponse | GhResponse, key: string): string {
  if (typeof entry === "string") return entry
  throw new Error(entry.error === "" ? `configured subprocess failure: ${key}` : entry.error)
}

/**
 * Install the per-test execFileSync router. git invocations look up the
 * exact joined-argv key in `options.git`; gh invocations match ordered
 * regexes from `options.gh`; anything else throws (fail-closed).
 */
export function installSubprocessRouter(options: SubprocessRouterOptions): void {
  const gitResponses = options.git ?? {}
  const ghResponses = options.gh ?? []
  vi.mocked(execFileSync).mockReset()
  vi.mocked(execFileSync).mockImplementation(((command: string, args: readonly string[]) => {
    const key = `${command} ${args.join(" ")}`
    if (command === "git") {
      const entry = gitResponses[key]
      if (entry === undefined) {
        throw new Error(`unexpected git invocation: ${key}`)
      }
      return serve(entry, key)
    }
    if (command === "gh") {
      for (const [pattern, entry] of ghResponses) {
        if (pattern.test(key)) return serve(entry, key)
      }
      throw new Error(`unexpected gh invocation: ${key}`)
    }
    throw new Error(`unexpected subprocess invocation: ${key}`)
  }) as unknown as typeof execFileSync)
}
