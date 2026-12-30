import { spawn } from "node:child_process"
import { existsSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, rmSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { dirname, join } from "node:path"
import { fileURLToPath } from "node:url"
import { afterAll, describe, expect, it } from "vitest"
import type { PluginInput } from "@opencode-ai/plugin"
import { z } from "zod"

import { parseRegistry } from "../lib/tool-inventory.js"
import {
  classify,
  classifyAll,
  extractRegistrationNames,
  hasTransform,
  main,
  parseDualEntryId,
  parsePluginEntries,
  parsePluginList,
  realRunner,
  realSleep,
  renderReport,
  settlePluginList,
  stopBackgroundService,
  type CliIO,
  type MainDeps,
  type PluginEntry,
  type PluginListRunner,
  type PluginOutcome,
} from "../lib/plugin-load-check.js"
import UfWorkflowPlugin from "../plugins/uf-workflow/index.js"
import { withBun } from "./helpers/bun-runtime.js"

const REPO = fileURLToPath(new URL("../..", import.meta.url))
const roots: string[] = []

afterAll(() => {
  for (const root of roots) rmSync(root, { recursive: true, force: true })
})

/** Fixture repo: .opencode/ plus the given files. */
function repo(files: Record<string, string>): string {
  const root = mkdtempSync(join(tmpdir(), "plugin-load-check-"))
  roots.push(root)
  mkdirSync(join(root, ".opencode"), { recursive: true })
  for (const [rel, text] of Object.entries(files)) {
    const abs = join(root, rel)
    mkdirSync(dirname(abs), { recursive: true })
    writeFileSync(abs, text)
  }
  return root
}

/** Capturing io pair for main()/renderReport(). */
function captureIo(cwd: string): { io: CliIO; out: string[]; err: string[] } {
  const out: string[] = []
  const err: string[] = []
  return { io: { cwd, out: (s) => out.push(s), err: (s) => err.push(s) }, out, err }
}

/** Fake binary runner: returns scripted probe results in order. */
function scriptedRunner(results: Array<{ stdout?: string; stderr?: string; status?: number | null }>): {
  runner: PluginListRunner
  calls: Array<{ binary: string; root: string; xdgDir: string }>
} {
  const calls: Array<{ binary: string; root: string; xdgDir: string }> = []
  let i = 0
  return {
    calls,
    runner: (binary, root, xdgDir) => {
      calls.push({ binary, root, xdgDir })
      const r = results[Math.min(i++, results.length - 1)]
      return { stdout: r.stdout ?? "", stderr: r.stderr ?? "", status: r.status ?? 0 }
    },
  }
}

const NO_SLEEP = (): void => {}

const V1_ONLY = `function createOne() { return {} }
export default {
  server: async () => ({
    tool: {
      probe_one: createOne(),
      probe_two: createOne(),
    },
  }),
}
`

// The dual-entry shape the plugin-dual-entry contract mandates and PR
// #1702 landed: Plugin.define wrapped, v1 registry kept, literal
// editor.add registrations in setup.
const DUAL_GOOD = `import { Plugin } from "@opencode/plugin"
function createOne() { return {} }
async function setup(context) {
  const registration = await context.tool.transform((editor) => {
    editor.add({ name: "probe_one", description: "one", input: {}, execute: async () => ({}) })
    editor.add({ name: "probe_two", description: "two", input: {}, execute: async () => ({}) })
  })
  return async () => {
    await registration.dispose()
  }
}
export default {
  ...Plugin.define({ id: "probe-plugin", setup }),
  server: async () => ({
    tool: {
      probe_one: createOne(),
      probe_two: createOne(),
    },
  }),
}
`

const DUAL_MISSING_TOOL = DUAL_GOOD.replace(
  /    editor\.add\(\{ name: "probe_two"[^\n]*\n/,
  "",
)

const DUAL_DATA_DRIVEN = `import { Plugin } from "@opencode/plugin"
const TOOLS = [{ name: "probe_one" }, { name: "probe_two" }]
async function setup(context) {
  const registration = await context.tool.transform((editor) => {
    for (const tool of TOOLS) editor.add({ ...tool, input: {}, execute: async () => ({}) })
  })
  return async () => {
    await registration.dispose()
  }
}
export default {
  ...Plugin.define({ id: "probe-plugin", setup }),
  server: async () => ({
    tool: {
      probe_one: createOne(),
      probe_two: createOne(),
    },
  }),
}
function createOne() { return {} }
`

const DUAL_NO_TRANSFORM = `import { Plugin } from "@opencode/plugin"
export default {
  ...Plugin.define({ id: "probe-plugin", setup: async () => async () => {} }),
  server: async () => ({
    tool: {
      probe_one: createOne(),
      probe_two: createOne(),
    },
  }),
}
function createOne() { return {} }
`

const DUAL_ID_MISMATCH = DUAL_GOOD.replace('id: "probe-plugin"', 'id: "other-id"')

const DUAL_BETA = DUAL_GOOD.replace('id: "probe-plugin"', 'id: "beta"')

// Header prose quoting the contract shape must not read as a define.
const COMMENT_QUOTES_DEFINE = `// dual v1+v2 entry: \`{ ...Plugin.define({ id: "ghost" }), server() }\`
${V1_ONLY}`

function entry(id: string, root: string): PluginEntry {
  const dir = join(root, ".opencode/plugins", id)
  return { id, dir, index: join(dir, "index.ts") }
}

function table(root: string, rows: Array<[string, string]>): string {
  const body = rows.map(([id, dir]) => `${id}  local  ${join(root, ".opencode/plugins", dir)}`).join("\n")
  return `ID  VERSION  SOURCE\n${body}`
}

const CONFIG = (names: string[]): string =>
  `${JSON.stringify({ plugin: names.map((n) => `./.opencode/plugins/${n}/index.ts`) }, null, 2)}\n`

describe("parsePluginEntries", () => {
  it("enumerates the registered plugins with directory-name ids", () => {
    const root = repo({})
    const entries = parsePluginEntries(CONFIG(["alpha", "beta"]), root)
    expect(entries.map((e) => e.id)).toEqual(["alpha", "beta"])
    expect(entries[0].index).toBe(join(entries[0].dir, "index.ts"))
  })

  it("accepts the directory form and collapses duplicates", () => {
    const root = repo({})
    const entries = parsePluginEntries(
      JSON.stringify({ plugin: ["./.opencode/plugins/alpha", "./.opencode/plugins/alpha/index.ts"] }),
      root,
    )
    expect(entries).toHaveLength(1)
  })

  it("fails closed on non-string entries", () => {
    const root = repo({})
    expect(() => parsePluginEntries(JSON.stringify({ plugin: [42] }), root)).toThrow(/not a string/)
  })

  it("fails closed on entries outside ./.opencode/plugins/", () => {
    const root = repo({})
    expect(() => parsePluginEntries(JSON.stringify({ plugin: ["../evil"] }), root)).toThrow(/not a \.\/\.opencode\/plugins/)
    expect(() => parsePluginEntries(JSON.stringify({ plugin: ["/abs/path"] }), root)).toThrow(/not a \.\/\.opencode\/plugins/)
  })

  it("fails closed on a missing or empty plugin array", () => {
    const root = repo({})
    expect(() => parsePluginEntries("{}", root)).toThrow(/non-empty `plugin` array/)
    expect(() => parsePluginEntries(JSON.stringify({ plugin: [] }), root)).toThrow(/non-empty `plugin` array/)
  })

  it("fails closed on a non-object config", () => {
    const root = repo({})
    expect(() => parsePluginEntries("42", root)).toThrow(/not a JSON object/)
    expect(() => parsePluginEntries('"x"', root)).toThrow(/not a JSON object/)
    // Arrays are typeof object: they fall through to the plugin-array
    // branch, which fails closed just the same.
    expect(() => parsePluginEntries("[]", root)).toThrow(/non-empty `plugin` array/)
  })

  it("fails closed on invalid JSON", () => {
    expect(() => parsePluginEntries("{", repo({}))).toThrow(/not valid JSON/)
  })
})

describe("parsePluginList", () => {
  it("parses the pinned 2.6.6 table shape", () => {
    const text = [
      "ID  VERSION  SOURCE",
      `-   local    ${REPO}/.opencode/plugins/invoke-agent`,
      `-   local    ${REPO}/.opencode/plugins/review-dispatch`,
    ].join("\n")
    const rows = parsePluginList(text)
    expect(rows).toHaveLength(2)
    expect(rows[0]).toEqual({ id: "-", source: `${REPO}/.opencode/plugins/invoke-agent` })
  })

  it("treats the fresh-boot race state as zero rows", () => {
    expect(parsePluginList("No plugins found")).toEqual([])
  })

  it("fails closed on header drift", () => {
    expect(() => parsePluginList("ID VERSION SOURCE\n-  local  /x")).toThrow(/unrecognized plugin list output/)
  })

  it("fails closed on a malformed row and on empty output", () => {
    expect(() => parsePluginList("ID  VERSION  SOURCE\nonly-one-column")).toThrow(/unrecognized plugin list row/)
    expect(() => parsePluginList("")).toThrow(/unrecognized plugin list output/)
  })
})

describe("dual-entry source facts", () => {
  it("finds the define id only in real dual-entry sources", () => {
    expect(parseDualEntryId(DUAL_GOOD)).toBe("probe-plugin")
    expect(parseDualEntryId(V1_ONLY)).toBeNull()
    expect(parseDualEntryId(COMMENT_QUOTES_DEFINE)).toBeNull()
  })

  it("extracts literal editor.add registration names", () => {
    expect(extractRegistrationNames(DUAL_GOOD)).toEqual(["probe_one", "probe_two"])
    expect(extractRegistrationNames(DUAL_MISSING_TOOL)).toEqual(["probe_one"])
    expect(extractRegistrationNames(DUAL_DATA_DRIVEN)).toEqual([])
  })

  it("detects the transform registration path", () => {
    expect(hasTransform(DUAL_GOOD)).toBe(true)
    expect(hasTransform(DUAL_NO_TRANSFORM)).toBe(false)
    expect(hasTransform(V1_ONLY)).toBe(false)
  })
})

describe("classify", () => {
  const root = "/repo"

  it("marks a v1-only plugin unported", () => {
    const o = classify(entry("probe-plugin", root), V1_ONLY, "-")
    expect(o.status).toBe("UNPORTED")
    expect(o.declared).toEqual(["probe_one", "probe_two"])
    expect(o.failures).toEqual([])
  })

  it("marks a dual-entry plugin that failed to load as a broken port", () => {
    const o = classify(entry("probe-plugin", root), DUAL_GOOD, "-")
    expect(o.status).toBe("BROKEN-PORT")
    expect(o.failures.join(" ")).toMatch(/failed to load under the pinned v2 binary/)
  })

  it("accepts a ported plugin with full coverage", () => {
    const o = classify(entry("probe-plugin", root), DUAL_GOOD, "probe-plugin")
    expect(o.status).toBe("PORTED")
    expect(o.declared).toEqual(["probe_one", "probe_two"])
    expect(o.registered).toEqual(["probe_one", "probe_two"])
    expect(o.failures).toEqual([])
  })

  it("fails a ported plugin whose declared tool is missing from setup", () => {
    const o = classify(entry("probe-plugin", root), DUAL_MISSING_TOOL, "probe-plugin")
    expect(o.status).toBe("PORTED")
    expect(o.failures.join(" ")).toMatch(/"probe_two" is declared in the v1 registry but not registered/)
  })

  it("warns when the v2 setup registers a tool outside the v1 registry", () => {
    const extra = DUAL_GOOD.replace(
      "editor.add({ name: \"probe_two\"",
      'editor.add({ name: "probe_three", description: "three", input: {}, execute: async () => ({}) })\n    editor.add({ name: "probe_two"',
    )
    const o = classify(entry("probe-plugin", root), extra, "probe-plugin")
    expect(o.failures).toEqual([])
    expect(o.warnings.join(" ")).toMatch(/"probe_three" outside the v1 registry/)
  })

  it("downgrades to load-asserted when registrations are data-driven", () => {
    const o = classify(entry("probe-plugin", root), DUAL_DATA_DRIVEN, "probe-plugin")
    expect(o.status).toBe("PORTED")
    expect(o.notEnumerable).toBe(true)
    expect(o.failures).toEqual([])
    expect(o.warnings.join(" ")).toMatch(/data-driven/)
  })

  it("fails a ported source with no transform registration path", () => {
    const o = classify(entry("probe-plugin", root), DUAL_NO_TRANSFORM, "probe-plugin")
    expect(o.status).toBe("PORTED")
    expect(o.failures.join(" ")).toMatch(/no ctx\.tool\.transform registration/)
  })

  it("fails a define id that does not match the plugin directory", () => {
    const o = classify(entry("probe-plugin", root), DUAL_ID_MISMATCH, "probe-plugin")
    expect(o.status).toBe("PORTED")
    expect(o.failures.join(" ")).toMatch(/v2 definition id is "other-id"/)
  })

  it("fails a binary load without a source define as drift", () => {
    const o = classify(entry("probe-plugin", root), V1_ONLY, "probe-plugin")
    expect(o.status).toBe("PORTED")
    expect(o.failures.join(" ")).toMatch(/no Plugin\.define/)
  })

  it("fails a ported plugin with no parseable v1 registry", () => {
    const noRegistry = DUAL_GOOD.replace(/tool: \{[\s\S]*?\n {4}\},/, "tool: {},")
    const o = classify(entry("probe-plugin", root), noRegistry, "probe-plugin")
    expect(o.failures.join(" ")).toMatch(/no parseable v1 tool registry/)
  })

  it("throws on a row id that is neither the expected id nor -", () => {
    expect(() => classify(entry("probe-plugin", root), DUAL_GOOD, "ghost")).toThrow(/reports id "ghost"/)
  })
})

describe("settlePluginList", () => {
  const entries = [entry("alpha", "/repo"), entry("beta", "/repo")]

  it("retries past the fresh-boot race state", () => {
    const { runner, calls } = scriptedRunner([
      { stdout: "No plugins found" },
      { stdout: table("/repo", [["-", "alpha"], ["-", "beta"]]) },
    ])
    const rows = settlePluginList(runner, "/bin/oc", "/repo", "/xdg", entries, 60_000, NO_SLEEP)
    expect(rows).toHaveLength(2)
    expect(calls).toHaveLength(2)
  })

  it("throws with the last output when the deadline passes", () => {
    const { runner } = scriptedRunner([{ stdout: "No plugins found", stderr: "still booting" }])
    expect(() => settlePluginList(runner, "/bin/oc", "/repo", "/xdg", entries, 0, NO_SLEEP)).toThrow(
      /did not settle within 0 ms[\s\S]*still booting/,
    )
  })

  it("propagates unknown-shape errors immediately", () => {
    const { runner } = scriptedRunner([{ stdout: "garbage" }])
    expect(() => settlePluginList(runner, "/bin/oc", "/repo", "/xdg", entries, 60_000, NO_SLEEP)).toThrow(
      /unrecognized plugin list output/,
    )
  })
})

describe("stopBackgroundService", () => {
  it("is a no-op without a service file or with malformed state", () => {
    const xdg = repo({})
    expect(() => stopBackgroundService(xdg)).not.toThrow()
    mkdirSync(join(xdg, "state/opencode"), { recursive: true })
    writeFileSync(join(xdg, "state/opencode/service.json"), "{")
    expect(() => stopBackgroundService(xdg)).not.toThrow()
  })

  it("terminates the pid the state records", async () => {
    const xdg = repo({})
    mkdirSync(join(xdg, "state/opencode"), { recursive: true })
    const child = spawn("sleep", ["60"])
    writeFileSync(join(xdg, "state/opencode/service.json"), JSON.stringify({ pid: child.pid }))
    stopBackgroundService(xdg)
    const exited = new Promise<void>((resolve) => child.on("exit", () => resolve()))
    await Promise.race([exited, new Promise<void>((r) => setTimeout(r, 2000))])
    expect(exitedSync(child.pid ?? -1)).toBe(false)
    child.kill("SIGKILL")
  }, 10_000)
})

/** True while a pid is alive (kill -0). */
function exitedSync(pid: number): boolean {
  try {
    process.kill(pid, 0)
    return true
  } catch {
    return false
  }
}

describe("renderReport", () => {
  it("prints the table, pending lines, warnings, errors, and counts", () => {
    const root = "/repo"
    const outcomes: PluginOutcome[] = [
      classify(entry("alpha", root), V1_ONLY, "-"),
      classify(entry("beta", root), DUAL_BETA, "beta"),
    ]
    const { io, out } = captureIo(root)
    renderReport(outcomes, "/bin/oc", root, io)
    const text = out.join("\n")
    expect(text).toMatch(/PLUGIN\s+STATUS\s+TOOLS/)
    expect(text).toMatch(/alpha\s+UNPORTED\s+2 declared/)
    expect(text).toMatch(/beta\s+PORTED\s+2\/2/)
    expect(text).toMatch(/pending: alpha — expected/)
    expect(text).toMatch(/1 ported, 1 unported, 0 broken, 0 failure\(s\)/)
  })
})

describe("classifyAll", () => {
  it("throws when a settled row is missing for an entry", () => {
    const root = "/repo"
    expect(() => classifyAll([entry("alpha", root)], new Map(), new Map())).toThrow(
      /settled plugin list has no row/,
    )
  })

  it("treats a missing source as a registry-less classification", () => {
    const root = "/repo"
    const dir = entry("alpha", root).dir
    const ids = new Map([[realpathSyncFallback(dir), "alpha"]])
    const outcomes = classifyAll([entry("alpha", root)], new Map(), ids)
    expect(outcomes[0].declared).toEqual([])
    expect(outcomes[0].failures.join(" ")).toMatch(/no Plugin\.define/)
  })
})

/** Realpath for fixture paths (tmpdir symlinks on some platforms). */
function realpathSyncFallback(p: string): string {
  try {
    return realpathSync(p)
  } catch {
    return p
  }
}

describe("main", () => {
  const binary = (root: string): string => {
    const path = join(root, "fake-opencode")
    writeFileSync(path, "#!/bin/sh\necho 'No plugins found'\n")
    return path
  }

  it("reports unported plugins by name and exits 0", () => {
    const root = repo({
      "opencode.json": CONFIG(["alpha"]),
      ".opencode/plugins/alpha/index.ts": V1_ONLY,
    })
    const bin = binary(root)
    const { runner } = scriptedRunner([{ stdout: table(root, [["-", "alpha"]]) }])
    const { io, out, err } = captureIo(root)
    const code = main([bin], io, { runner, sleep: NO_SLEEP })
    expect(code).toBe(0)
    expect(err).toEqual([])
    expect(out.join("\n")).toMatch(/alpha\s+UNPORTED/)
    expect(out.join("\n")).toMatch(/pending: alpha — expected/)
  })

  it("exits 1 for a ported plugin with a missing tool", () => {
    const root = repo({
      "opencode.json": CONFIG(["beta"]),
      ".opencode/plugins/beta/index.ts": DUAL_MISSING_TOOL,
    })
    const bin = binary(root)
    const { runner } = scriptedRunner([{ stdout: table(root, [["beta", "beta"]]) }])
    const { io, out } = captureIo(root)
    const code = main([bin, "--settle-timeout-ms", "50"], io, { runner, sleep: NO_SLEEP })
    expect(code).toBe(1)
    expect(out.join("\n")).toMatch(/error: beta: tool "probe_two"/)
  })

  it("exits 1 for a dual-entry plugin that failed to load", () => {
    const root = repo({
      "opencode.json": CONFIG(["beta"]),
      ".opencode/plugins/beta/index.ts": DUAL_GOOD,
    })
    const bin = binary(root)
    const { runner } = scriptedRunner([{ stdout: table(root, [["-", "beta"]]) }])
    const { io, out } = captureIo(root)
    const code = main([bin], io, { runner, sleep: NO_SLEEP })
    expect(code).toBe(1)
    expect(out.join("\n")).toMatch(/BROKEN-PORT/)
    expect(out.join("\n")).toMatch(/error: beta declares a v2 entry/)
  })

  it("exits 2 on argument, binary, config, and settle failures", () => {
    const root = repo({ "opencode.json": CONFIG(["alpha"]), ".opencode/plugins/alpha/index.ts": V1_ONLY })
    const bin = binary(root)
    const settled = scriptedRunner([{ stdout: table(root, [["-", "alpha"]]) }]).runner
    const neverSettles = scriptedRunner([{ stdout: "No plugins found" }]).runner
    const deps = (runner: PluginListRunner): MainDeps => ({ runner, sleep: NO_SLEEP })

    expect(main([], captureIo(root).io, deps(settled))).toBe(2)
    expect(main(["--nope"], captureIo(root).io, deps(settled))).toBe(2)
    expect(main([bin, "extra-positional"], captureIo(root).io, deps(settled))).toBe(2)
    expect(main([bin, "--settle-timeout-ms", "abc"], captureIo(root).io, deps(settled))).toBe(2)
    expect(main([bin, "--root"], captureIo(root).io, deps(settled))).toBe(2)
    expect(main([join(root, "missing-bin")], captureIo(root).io, deps(settled))).toBe(2)
    expect(main([bin, "--root", join(root, "nowhere")], captureIo(root).io, deps(settled))).toBe(2)
    expect(main([bin, "--settle-timeout-ms", "0"], captureIo(root).io, deps(neverSettles))).toBe(2)
  })

  it("exits 2 when no .opencode root is found from the cwd", () => {
    const bare = mkdtempSync(join(tmpdir(), "plugin-load-check-bare-"))
    roots.push(bare)
    writeFileSync(join(bare, "fake-bin"), "")
    const { runner } = scriptedRunner([{ stdout: table("/x", [["-", "alpha"]]) }])
    const { io, err } = captureIo(bare)
    const code = main([join(bare, "fake-bin")], io, { runner, sleep: NO_SLEEP })
    expect(code).toBe(2)
    expect(err.join("\n")).toMatch(/no \.opencode root found/)
  })

  it("exits 2 when a registered plugin index is missing", () => {
    const root = repo({ "opencode.json": CONFIG(["alpha"]) })
    const bin = binary(root)
    const { runner } = scriptedRunner([{ stdout: table(root, [["-", "alpha"]]) }])
    const { io, err } = captureIo(root)
    const code = main([bin], io, { runner, sleep: NO_SLEEP })
    expect(code).toBe(2)
    expect(err.join("\n")).toMatch(/registered plugin index missing/)
  })

  it("runs a real spawn against an executable fake binary", () => {
    const root = repo({
      "opencode.json": CONFIG(["alpha"]),
      ".opencode/plugins/alpha/index.ts": V1_ONLY,
    })
    const bin = join(root, "fake-opencode.sh")
    writeFileSync(
      bin,
      `#!/usr/bin/env node\nconsole.log(${JSON.stringify(table(root, [["-", "alpha"]]))})\n`,
      { mode: 0o755 },
    )
    const { io, out } = captureIo(root)
    const code = main([bin, "--xdg", join(root, "xdg")], io, { sleep: NO_SLEEP })
    expect(code).toBe(0)
    expect(out.join("\n")).toMatch(/alpha\s+UNPORTED/)
    expect(existsSync(join(root, "xdg/config"))).toBe(true)
  })

  it("packs spawn errors into stderr through the settle diagnostic", () => {
    const result = realRunner("/definitely/not/a/binary", "/repo", "/xdg")
    expect(result.status).toBeNull()
    expect(result.stderr).toMatch(/ENOENT|spawn/i)
  })

  it("pauses through the sleep binary as the default sleeper", () => {
    const start = Date.now()
    realSleep(1)
    expect(Date.now() - start).toBeGreaterThanOrEqual(900)
  })
})

describe("the four real plugins", () => {
  // Upstream d81bbd94 ported invoke-agent to the dual-entry shape the
  // plugin-dual-entry contract mandates (PR #1702), and uf-finale and
  // uf-workflow followed: Plugin.define wrapped, v1 registry kept,
  // transform registration in setup. uf-workflow registers data-driven
  // from its shared registry (port port-uf-workflow-v1-v2, D5) — no
  // literal editor.add names, so the binary load state is its coverage
  // assertion. review-dispatch remains v1-only until ported the same way.
  for (const id of ["invoke-agent", "uf-finale", "uf-workflow"]) {
    it(`${id} is dual-entry with a non-empty declared registry`, () => {
      const source = readFileSync(join(REPO, ".opencode/plugins", id, "index.ts"), "utf8")
      expect(parseDualEntryId(source)).toBe(id)
      expect(parseRegistry(source).length).toBeGreaterThan(0)
      expect(hasTransform(source)).toBe(true)
    })
  }

  for (const id of ["review-dispatch"]) {
    it(`${id} is v1-only with a non-empty declared registry`, () => {
      const source = readFileSync(join(REPO, ".opencode/plugins", id, "index.ts"), "utf8")
      expect(parseDualEntryId(source)).toBeNull()
      expect(parseRegistry(source).length).toBeGreaterThan(0)
      expect(hasTransform(source)).toBe(false)
    })
  }

  it("uf-workflow registers its 42 declared tools data-driven through one v2 transform", async () => {
    const source = readFileSync(join(REPO, ".opencode/plugins/uf-workflow/index.ts"), "utf8")
    const declared = parseRegistry(source).map((t) => t.name)
    expect(declared).toHaveLength(42)

    // Runtime view of one v1-registered tool from server().
    interface V1Tool {
      readonly description: string
      readonly args?: Record<string, unknown>
      readonly execute: (
        args: Record<string, unknown>,
        context: { sessionID: string },
      ) => Promise<{ output: string }>
    }
    // One tool registration captured by the fake ToolEditor.add.
    interface V2Tool {
      readonly name: string
      readonly description: string
      readonly input: unknown
      readonly execute: (rawInput: unknown, callContext: unknown) => Promise<{ content: string }>
    }

    const registered: V2Tool[] = []
    let transformCalls = 0
    let disposed = false
    const fakeContext = {
      location: { directory: "/v2-host/uf-workflow-workspace" },
      session: {},
      model: undefined,
      tool: {
        transform: async (
          mutate: (editor: { add: (info: V2Tool) => void }) => void,
        ): Promise<{ dispose: () => Promise<void> }> => {
          transformCalls += 1
          mutate({
            add: (info) => {
              registered.push(info)
            },
          })
          return {
            dispose: async () => {
              disposed = true
            },
          }
        },
      },
    }
    const v2Entry = UfWorkflowPlugin as unknown as {
      readonly id: string
      readonly setup: (context: unknown) => Promise<() => Promise<void>>
    }
    expect(v2Entry.id).toBe("uf-workflow")

    let dispose: (() => Promise<void>) | undefined
    let v1Tools: Record<string, V1Tool> = {}
    await withBun(async () => {
      dispose = await v2Entry.setup(fakeContext)
      const hooks = await UfWorkflowPlugin.server({
        directory: "/v2-host/uf-workflow-workspace",
        worktree: "/v2-host/uf-workflow-workspace",
        client: {} as PluginInput["client"],
      } as PluginInput)
      v1Tools = (hooks.tool ?? {}) as unknown as Record<string, V1Tool>
    })

    // One transform call registered exactly the declared tool set.
    expect(transformCalls).toBe(1)
    expect(registered.map((t) => t.name).sort()).toEqual([...declared].sort())

    // Single-sourcing: every v2 description equals its v1 descriptor's,
    // and every v2 JSON Schema input derives from the same zod shape
    // (UF-FR-008: z.toJSONSchema, never hand-authored).
    for (const t of registered) {
      const v1Tool = v1Tools[t.name]
      expect(v1Tool, t.name).toBeDefined()
      expect(t.description, t.name).toBe(v1Tool?.description)
      const rawShape = (v1Tool?.args ?? {}) as Parameters<typeof z.object>[0]
      expect(t.input, t.name).toEqual(z.toJSONSchema(z.object(rawShape)))
    }

    // Wrapper round-trip: the same input through both majors parses to
    // the same envelope; only the wrapper key differs (output vs content).
    const rawInput = { rawModelId: "google-vertex-anthropic/claude-sonnet-4-20250514@default" }
    const callContext = {
      sessionID: "session-v2",
      messageID: "message-v2",
      agent: "general",
      signal: new AbortController().signal,
    }
    const normalizeTool = registered.find((t) => t.name === "normalize_model_name")
    expect(normalizeTool).toBeDefined()
    const v2Result = await normalizeTool!.execute(rawInput, callContext)
    const v1Result = await v1Tools["normalize_model_name"].execute(rawInput, { sessionID: "session-v1" })
    expect(Object.keys(v2Result)).toEqual(["content"])
    expect(v2Result.content).toBe(v1Result.output)

    // The v2 wrapper re-parses raw input through the zod shape, so a call
    // missing required fields fails closed exactly like the v1 host would.
    await expect(normalizeTool!.execute({}, callContext)).rejects.toThrow()

    // Disposal releases the transform registration.
    expect(disposed).toBe(false)
    await dispose!()
    expect(disposed).toBe(true)
  })

  it("enumerates all four from the real opencode.json", () => {
    const entries = parsePluginEntries(readFileSync(join(REPO, "opencode.json"), "utf8"), REPO)
    expect(entries.map((e) => e.id).sort()).toEqual([
      "invoke-agent",
      "review-dispatch",
      "uf-finale",
      "uf-workflow",
    ])
  })
})
