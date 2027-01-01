// CI load probe for the OpenCode v2 leg (spec 039 FR-016; the
// plugin-dual-entry contract's "CI #800 load probe" acceptance; the
// ci-duall-legs contract pins the step after the v2 suite run).
//
// Mechanism, in order:
//
// 1. Entry enumeration: read the `plugin` array from the repo-root
//    opencode.json. Every entry must be a string naming a directory
//    (or its index.ts) under ./.opencode/plugins/; the plugin
//    directory name is the expected v2 plugin id. Unknown entry
//    shapes fail closed (exit 2). opencode.json is the canonical
//    enumeration source -- the scaffold mirror under
//    internal/scaffold/assets/opencode/plugins/ holds the same four
//    plugins and is asserted by drift tests, not consulted here.
// 2. Source facts per plugin: the v1 `tool:` registry (parseRegistry)
//    is the declared tool list every port must keep;
//    `Plugin.define({ id: "..." })` marks the dual-entry v2 form the
//    plugin-dual-entry contract mandates; `editor.add({ name: "..." })`
//    string literals are the v2 registrations (PR #1702 port style).
//    Comment spans are blanked first: real plugin headers quote the
//    `Plugin.define` shape in prose, and that prose must not match.
// 3. Boot + settle: run `<binary> plugin list` at the repo root with
//    the four XDG exports pointed inside an isolated directory
//    (FR-015). A fresh boot answers "No plugins found" while plugin
//    registration is still running (verified on 2.6.6), so the probe
//    polls on a deadline until every expected plugin directory has a
//    row. v2 auto-discovers .opencode/plugins/ (file-form config
//    entries are skipped with a warning) and reports v1-only plugins
//    with a "-" id, dual-entry plugins with their define id.
// 4. Run-time classification, never hardcoded: a row whose ID column
//    equals the expected id is PORTED; a "-" row is UNPORTED when the
//    source is v1-only, and a BROKEN PORT (job fails) when the source
//    declares a v2 entry -- a landed port may never regress to a
//    failed load and hide as "unported".
// 5. Tool-list assertion for PORTED plugins: the declared registry
//    must parse non-empty, and every declared tool must appear among
//    the source's v2 registration names; a missing tool fails the
//    job. v2-only extras are warnings (the v1 leg owns that
//    direction). When the v2 path registers tools data-driven (no
//    literal add names), the binary load state is the coverage
//    assertion and the table says so -- on the pinned 2.6.6 the
//    binary exposes no external tool registry (no tool.list API
//    operation, no debug subcommand), so the load proves setup() ran
//    (a throwing registration fails the load) while the names prove
//    coverage. Port PRs plug in naturally: keep the v1 registry, add
//    the dual entry, register the same names in setup.
// 6. No model calls: the probe reads `plugin list` output and plugin
//    sources only.
//
// Unported plugins print as `pending: <id> — expected` and never fail
// the job (the dual v1/v2 period ends when support/v1 archives).
//
// Exit codes follow the lib CLI convention: 0 pass (unported named),
// 1 findings (broken port or missing tools), 2 could-not-run (config
// errors, output-shape drift, settle deadline, spawn failure).
import { spawnSync } from "node:child_process"
import { existsSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, rmSync } from "node:fs"
import { tmpdir } from "node:os"
import { join, resolve } from "node:path"
import { escapeControlChars, findRoot, isMainModule, runMain, type CliIO } from "./cli-common.ts"
import { parseRegistry, stripComments } from "./tool-inventory.ts"

/** One plugin registered in the repo-root opencode.json. */
export interface PluginEntry {
  /** Expected v2 plugin id: the plugin directory name. */
  id: string
  /** Absolute plugin directory (what the SOURCE column reports). */
  dir: string
  /** Absolute path of the plugin module. */
  index: string
}

/** One `plugin list` row: reported id and plugin directory. */
export interface PluginListRow {
  /** ID column value: the define id, or "-" for a v1-only load. */
  id: string
  /** SOURCE column value: the absolute plugin directory. */
  source: string
}

/** Classification of one plugin's settled v2 load state. */
export type LoadStatus = "PORTED" | "UNPORTED" | "BROKEN-PORT"

/** Per-plugin outcome: classification, tool lists, and diagnostics. */
export interface PluginOutcome {
  entry: PluginEntry
  status: LoadStatus
  /** v1 `tool:` registry names (the declared list a port must keep). */
  declared: string[]
  /** v2 `editor.add` names parsed from source ([] when data-driven). */
  registered: string[]
  /** The v2 registration path exists but its names are not enumerable. */
  notEnumerable: boolean
  failures: string[]
  warnings: string[]
}

/** One `plugin list` probe result. */
export interface ProbeResult {
  stdout: string
  stderr: string
  /** Process exit status, or null when the spawn itself failed. */
  status: number | null
}

/** Binary invocation abstraction so tests can fake the v2 CLI. */
export type PluginListRunner = (binary: string, root: string, xdgDir: string) => ProbeResult

/** Test seam: deps main() consumes beyond argv and io. */
export interface MainDeps {
  /** Binary runner; defaults to the real spawn. */
  runner?: PluginListRunner
  /** Sleep between settle polls; defaults to the sleep(1) binary. */
  sleep?: (ms: number) => void
}

/** Registered entry shapes: ./.opencode/plugins/<name> or its
 * index.ts. The plugin id is the directory name (the contract's
 * `plugin_id`), so anything else under the prefix is a shape change
 * to fail closed on, not a new id to support. */
const ENTRY_PATH = /^\.\/\.opencode\/plugins\/([A-Za-z0-9][A-Za-z0-9._-]*)(?:\/index\.ts)?$/

/** Dual-entry v2 form: `Plugin.define({ id: "<id>", ... })`. The
 * import alias varies (`Plugin`, `V2Plugin`), so the match anchors on
 * `.define({ id:` and the contract's string-literal id. */
const DEFINE_CALL = /Plugin\s*\.\s*define\s*\(\s*\{\s*id\s*:\s*["']([^"']+)["']/

/** v2 tool registration: `editor.add({ name: "<tool>", ... })` string
 * literals in the plugin source (PR #1702 port style). */
const REGISTRATION_CALL = /\.add\s*\(\s*\{\s*name\s*:\s*["']([^"']+)["']/g

/** The v2 registration-path marker `ctx.tool.transform`. */
const TRANSFORM_CALL = /\.tool\s*\.\s*transform\b/

/** Default settle deadline and poll interval. The v2 server boots in
 * seconds locally; CI machines are slower. Every poll is a fresh CLI
 * call against the shared background service. */
const DEFAULT_SETTLE_TIMEOUT_MS = 120_000
const POLL_INTERVAL_MS = 3_000

/** Per-call bound for every real spawn. A hung v2 binary or a stuck
 * sleep(1) must degrade to one more non-settled poll — the settle
 * deadline then fails the job — never block past it up to the
 * runner's default job timeout. A timed-out poll reports ETIMEDOUT
 * through the spawn error detail line. */
const POLL_TIMEOUT_MS = 30_000
const SLEEP_KILL_GRACE_MS = 5_000

/** Usage line printed on argument errors. */
const USAGE =
  "usage: node .opencode/lib/plugin-load-check.ts <v2-binary> [--root <dir>] [--xdg <dir>] [--settle-timeout-ms <n>]"

/** Real path of an existing path, or the input unchanged: v2 reports
 * realpaths in the SOURCE column while roots can arrive through
 * symlinks. */
const realPath = (p: string): string => {
  try {
    return realpathSync(p)
  } catch {
    return p
  }
}

/** Parse the `plugin` array of the repo-root opencode.json into
 * entries. Duplicate directories (file and directory form of one
 * plugin) collapse to the first entry.
 * @param configText Raw opencode.json text.
 * @param root Absolute repo root.
 * @returns Entries in config order.
 * @throws When the JSON is invalid, the array is missing or empty, or
 * an entry is not a ./.opencode/plugins/<name> string. */
export function parsePluginEntries(configText: string, root: string): PluginEntry[] {
  let config: unknown
  try {
    config = JSON.parse(configText)
  } catch (e) {
    throw new Error(`opencode.json is not valid JSON: ${e instanceof Error ? e.message : String(e)}`)
  }
  if (typeof config !== "object" || config === null) {
    throw new Error("opencode.json is not a JSON object")
  }
  const plugin = (config as { plugin?: unknown }).plugin
  if (!Array.isArray(plugin) || plugin.length === 0) {
    throw new Error("opencode.json has no non-empty `plugin` array")
  }
  const out: PluginEntry[] = []
  const seen = new Set<string>()
  for (const raw of plugin) {
    if (typeof raw !== "string") {
      throw new Error(`plugin entry is not a string: ${JSON.stringify(raw)}`)
    }
    const m = ENTRY_PATH.exec(raw)
    if (m === null) {
      throw new Error(`plugin entry is not a ./.opencode/plugins/<name> path: ${raw}`)
    }
    const dir = resolve(root, ".opencode/plugins", m[1])
    if (seen.has(dir)) continue
    seen.add(dir)
    out.push({ id: m[1], dir, index: join(dir, "index.ts") })
  }
  return out
}

/** The v2 definition id of a plugin source, or null for v1-only.
 * @param source Plugin module source text.
 * @returns The `Plugin.define({ id })` literal, or null. */
export function parseDualEntryId(source: string): string | null {
  const m = DEFINE_CALL.exec(stripComments(source))
  return m === null ? null : m[1]
}

/** v2 registration names in a plugin source, de-duplicated.
 * @param source Plugin module source text.
 * @returns Literal `editor.add({ name })` values in order. */
export function extractRegistrationNames(source: string): string[] {
  const names = new Set<string>()
  for (const m of stripComments(source).matchAll(REGISTRATION_CALL)) names.add(m[1])
  return [...names]
}

/** Whether the source carries the v2 registration path.
 * @param source Plugin module source text.
 * @returns True when `ctx.tool.transform` appears outside comments. */
export function hasTransform(source: string): boolean {
  return TRANSFORM_CALL.test(stripComments(source))
}

/** Parse `plugin list` stdout. Verified 2.6.6 shape: a header
 * `ID  VERSION  SOURCE`, then rows whose columns sit two or more
 * spaces apart; v1-only plugins report id "-", dual-entry plugins
 * their define id. "No plugins found" is the fresh-boot race state
 * and parses to zero rows. Any other shape throws: the probe is
 * pin-tied to OPENCODE_V2_VERSION and fails closed on drift.
 * @param stdout Raw `plugin list` stdout.
 * @returns Rows in table order.
 * @throws When the header or a row does not match the pinned shape. */
export function parsePluginList(stdout: string): PluginListRow[] {
  const text = stdout.trim()
  if (text === "No plugins found") return []
  const lines = text.split("\n")
  if (lines.length < 2 || !/^ID\s{2,}VERSION\s{2,}SOURCE/.test(lines[0])) {
    throw new Error(`unrecognized plugin list output: ${JSON.stringify(escapeControlChars(text.slice(0, 200)))}`)
  }
  const rows: PluginListRow[] = []
  for (const line of lines.slice(1)) {
    if (line.trim() === "") continue
    const cols = line.trim().split(/\s{2,}/)
    if (cols.length !== 3) {
      throw new Error(`unrecognized plugin list row: ${JSON.stringify(escapeControlChars(line))}`)
    }
    rows.push({ id: cols[0], source: cols[2] })
  }
  return rows
}

/** Classify one plugin from its source text and its settled `plugin
 * list` row id.
 * @param entry The opencode.json-derived entry.
 * @param source The plugin module source text.
 * @param rowId The ID column value of this plugin's row.
 * @returns The outcome carrying status, tool lists, and diagnostics.
 * @throws When rowId matches neither the expected id nor "-": that is
 * table drift, a could-not-run condition. */
export function classify(entry: PluginEntry, source: string, rowId: string): PluginOutcome {
  if (rowId !== "-" && rowId !== entry.id) {
    throw new Error(`plugin list row for ${entry.dir} reports id "${escapeControlChars(rowId)}"; expected "${entry.id}" or "-"`)
  }
  const outcome: PluginOutcome = {
    entry,
    status: "UNPORTED",
    declared: parseRegistry(source).map((t) => t.name),
    registered: [],
    notEnumerable: false,
    failures: [],
    warnings: [],
  }
  const dualId = parseDualEntryId(source)
  if (rowId === "-") {
    if (dualId !== null) {
      outcome.status = "BROKEN-PORT"
      outcome.failures.push(
        `${entry.id} declares a v2 entry (Plugin.define id "${dualId}") but failed to load under the pinned v2 binary; a landed port must not regress to a failed load`,
      )
    }
    return outcome
  }
  outcome.status = "PORTED"
  if (dualId === null) {
    outcome.failures.push(`${entry.id} loaded with its id but its source carries no Plugin.define({ id: ... }); binary/source shape drift`)
  } else if (dualId !== entry.id) {
    outcome.failures.push(`${entry.id} loaded under id "${entry.id}" but its v2 definition id is "${dualId}"; the define id must match the plugin directory`)
  }
  if (outcome.declared.length === 0) {
    outcome.failures.push(`${entry.id} has no parseable v1 tool registry; a port must keep the declared tool list`)
    return outcome
  }
  outcome.registered = extractRegistrationNames(source)
  if (outcome.registered.length === 0) {
    if (hasTransform(source)) {
      outcome.notEnumerable = true
      outcome.warnings.push(`${entry.id} registers tools data-driven (no literal editor.add names); the binary load state is the coverage assertion`)
      return outcome
    }
    outcome.failures.push(`${entry.id} has no ctx.tool.transform registration; a port must register its declared tools in setup`)
    return outcome
  }
  for (const name of outcome.declared) {
    if (!outcome.registered.includes(name)) {
      outcome.failures.push(`${entry.id}: tool "${name}" is declared in the v1 registry but not registered by the v2 setup`)
    }
  }
  for (const name of outcome.registered) {
    if (!outcome.declared.includes(name)) {
      outcome.warnings.push(`${entry.id}: v2 registers tool "${name}" outside the v1 registry; the v1 leg owns that direction`)
    }
  }
  return outcome
}

/** Real runner: `<binary> plugin list` at the repo root with the four
 * XDG exports pointed inside xdgDir (FR-015 isolation posture). The
 * spawn error, when present, rides stderr so the settle deadline
 * diagnostic carries it. Each call is bounded by POLL_TIMEOUT_MS so a
 * hung CLI degrades to a non-settled poll instead of stalling the
 * probe indefinitely. */
export const realRunner: PluginListRunner = (binary, root, xdgDir) => {
  const result = spawnSync(binary, ["plugin", "list"], {
    cwd: root,
    encoding: "utf8",
    timeout: POLL_TIMEOUT_MS,
    killSignal: "SIGKILL",
    env: {
      ...process.env,
      XDG_CONFIG_HOME: join(xdgDir, "config"),
      XDG_DATA_HOME: join(xdgDir, "data"),
      XDG_CACHE_HOME: join(xdgDir, "cache"),
      XDG_STATE_HOME: join(xdgDir, "state"),
    },
  })
  const detail = result.error === undefined ? "" : `${result.error}\n`
  return {
    stdout: result.stdout ?? "",
    stderr: detail + (result.stderr ?? ""),
    status: result.status,
  }
}

/** Row ids keyed by real plugin directory path. */
const rowByDir = (rows: PluginListRow[]): Map<string, string> =>
  new Map(rows.map((row) => [realPath(row.source), row.id]))

/** Classify every entry against its settled row id.
 * @param entries The enumerated plugins.
 * @param sources Plugin module sources keyed by entry id.
 * @param ids Settled row ids keyed by real plugin directory.
 * @returns Outcomes in enumeration order.
 * @throws When a settled row is missing: a settle/classify mismatch
 * the probe treats as could-not-run. */
export function classifyAll(
  entries: PluginEntry[],
  sources: Map<string, string>,
  ids: Map<string, string>,
): PluginOutcome[] {
  return entries.map((entry) => {
    const rowId = ids.get(realPath(entry.dir))
    if (rowId === undefined) {
      throw new Error(`settled plugin list has no row for ${entry.dir}`)
    }
    return classify(entry, sources.get(entry.id) ?? "", rowId)
  })
}

/** Poll `plugin list` until every expected plugin has a row.
 * @param runner Binary invocation seam.
 * @param binary Absolute v2 binary path.
 * @param root Absolute repo root to run in.
 * @param xdgDir Isolated XDG parent directory.
 * @param entries The enumerated plugins.
 * @param timeoutMs Settle deadline in milliseconds.
 * @param sleep Poll-interval sleeper.
 * @returns Rows once every entry.dir is present.
 * @throws When the output shape is unrecognized (propagated from
 * parsePluginList) or the deadline passes; the deadline error carries
 * the last probe output. */
export function settlePluginList(
  runner: PluginListRunner,
  binary: string,
  root: string,
  xdgDir: string,
  entries: PluginEntry[],
  timeoutMs: number,
  sleep: (ms: number) => void,
): PluginListRow[] {
  const deadline = Date.now() + timeoutMs
  let last: ProbeResult = { stdout: "", stderr: "", status: null }
  for (;;) {
    last = runner(binary, root, xdgDir)
    const rows = parsePluginList(last.stdout)
    const ids = rowByDir(rows)
    if (entries.every((entry) => ids.has(realPath(entry.dir)))) return rows
    if (Date.now() >= deadline) {
      throw new Error(
        `plugin list did not settle within ${timeoutMs} ms; last status=${last.status}\nstdout: ${escapeControlChars(last.stdout.trim())}\nstderr: ${escapeControlChars(last.stderr.trim())}`,
      )
    }
    sleep(POLL_INTERVAL_MS)
  }
}

/** Stop the background service this probe's XDG state owns, when one
 * is recorded. Best effort: the CI job's always() kill step is the
 * backstop; this keeps local runs from leaking a server whose state
 * lives in a throwaway directory.
 * @param xdgDir The isolated XDG parent directory. */
export function stopBackgroundService(xdgDir: string): void {
  const serviceFile = join(xdgDir, "state", "opencode", "service.json")
  if (!existsSync(serviceFile)) return
  try {
    const service = JSON.parse(readFileSync(serviceFile, "utf8")) as { pid?: unknown }
    if (typeof service.pid === "number") process.kill(service.pid, "SIGTERM")
  } catch {
    // The service exited already, or the pid died between read and
    // kill: nothing to stop.
  }
}

/** Render the outcome table, pending lines, warnings, failures, and
 * the summary count.
 * @param outcomes Per-plugin outcomes in enumeration order.
 * @param binary The v2 binary path as invoked.
 * @param root The repo root the probe ran in.
 * @param io Writers the report goes to. */
export function renderReport(outcomes: PluginOutcome[], binary: string, root: string, io: CliIO): void {
  io.out(`OpenCode v2 plugin load check: binary ${binary}, root ${root}`)
  io.out("")
  const idWidth = Math.max("PLUGIN".length, ...outcomes.map((o) => o.entry.id.length))
  const statusWidth = Math.max("STATUS".length, ...outcomes.map((o) => o.status.length))
  io.out(`${"PLUGIN".padEnd(idWidth)}  ${"STATUS".padEnd(statusWidth)}  TOOLS`)
  for (const o of outcomes) {
    const tools =
      o.status === "PORTED"
        ? o.notEnumerable
          ? `${o.declared.length} declared (load-asserted)`
          : `${o.declared.length}/${o.registered.length}`
        : `${o.declared.length} declared`
    io.out(`${o.entry.id.padEnd(idWidth)}  ${o.status.padEnd(statusWidth)}  ${tools}`)
  }
  io.out("")
  for (const o of outcomes) {
    if (o.status === "UNPORTED") {
      io.out(`pending: ${o.entry.id} — expected (v1-only source; the v2 port has not landed)`)
    }
  }
  for (const o of outcomes) {
    for (const warning of o.warnings) io.out(`warning: ${escapeControlChars(warning)}`)
  }
  for (const o of outcomes) {
    for (const failure of o.failures) io.out(`error: ${escapeControlChars(failure)}`)
  }
  const ported = outcomes.filter((o) => o.status === "PORTED").length
  const unported = outcomes.filter((o) => o.status === "UNPORTED").length
  const broken = outcomes.filter((o) => o.status === "BROKEN-PORT").length
  const failures = outcomes.reduce((n, o) => n + o.failures.length, 0)
  io.out("")
  io.out(`${ported} ported, ${unported} unported, ${broken} broken, ${failures} failure(s)`)
}

/** Real sleep: a pause via the sleep(1) binary (CI is Linux; the
 * probe is a synchronous CLI, not a vitest test). Subsecond requests
 * round up to one second, which only the first poll after a fresh
 * boot ever pays. The spawn is bounded too: a stuck sleep(1) is
 * killed SLEEP_KILL_GRACE_MS past its requested duration instead of
 * blocking the poll indefinitely.
 * @param ms Milliseconds to sleep. */
export const realSleep = (ms: number): void => {
  const seconds = Math.max(1, Math.round(ms / 1000))
  spawnSync("sleep", [String(seconds)], {
    timeout: seconds * 1000 + SLEEP_KILL_GRACE_MS,
    killSignal: "SIGKILL",
  })
}

/** Run the load check.
 * @param argv `<v2-binary> [--root <dir>] [--xdg <dir>] [--settle-timeout-ms <n>]`
 * @param io Writers and the working directory.
 * @param deps Test seams for the binary runner and sleeper.
 * @returns Exit code: 0 pass, 1 findings, 2 could-not-run. */
export function main(argv: string[], io: CliIO, deps: MainDeps = {}): number {
  const runner = deps.runner ?? realRunner
  const sleep = deps.sleep ?? realSleep
  let binary: string | undefined
  let rootArg: string | undefined
  let xdgArg: string | undefined
  let timeoutArg: number | undefined
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i]
    if (arg === "--root" || arg === "--xdg") {
      const value = argv[++i]
      if (value === undefined) {
        io.err(USAGE)
        io.err(`${arg} needs a value`)
        return 2
      }
      if (arg === "--root") rootArg = value
      else xdgArg = value
    } else if (arg === "--settle-timeout-ms") {
      const value = argv[++i]
      if (value === undefined || !Number.isFinite(Number(value))) {
        io.err(USAGE)
        io.err("--settle-timeout-ms needs a finite number")
        return 2
      }
      timeoutArg = Number(value)
    } else if (arg.startsWith("--")) {
      io.err(USAGE)
      io.err(`unknown flag: ${arg}`)
      return 2
    } else if (binary === undefined) {
      binary = arg
    } else {
      io.err(USAGE)
      io.err(`unexpected extra argument: ${arg}`)
      return 2
    }
  }
  if (binary === undefined) {
    io.err(USAGE)
    io.err("<v2-binary> is required")
    return 2
  }
  const binPath = resolve(io.cwd, binary)
  if (!existsSync(binPath)) {
    io.err(`error: v2 binary not found: ${binPath}`)
    return 2
  }
  const root = rootArg === undefined ? findRoot(io.cwd) : resolve(io.cwd, rootArg)
  if (root === null) {
    io.err(`error: no .opencode root found from ${io.cwd}`)
    return 2
  }
  const ownTemp = xdgArg === undefined
  const xdgDir = ownTemp ? mkdtempSync(join(tmpdir(), "opencode-load-check-")) : resolve(io.cwd, xdgArg)
  for (const sub of ["config", "data", "cache", "state"]) {
    mkdirSync(join(xdgDir, sub), { recursive: true })
  }
  try {
    const entries = parsePluginEntries(readFileSync(join(root, "opencode.json"), "utf8"), root)
    const sources = new Map<string, string>()
    for (const entry of entries) {
      if (!existsSync(entry.index)) {
        throw new Error(`registered plugin index missing: ${entry.index}`)
      }
      sources.set(entry.id, readFileSync(entry.index, "utf8"))
    }
    const rows = settlePluginList(runner, binPath, root, xdgDir, entries, timeoutArg ?? DEFAULT_SETTLE_TIMEOUT_MS, sleep)
    const outcomes = classifyAll(entries, sources, rowByDir(rows))
    renderReport(outcomes, binPath, root, io)
    stopBackgroundService(xdgDir)
    if (ownTemp) rmSync(xdgDir, { recursive: true, force: true })
    return outcomes.reduce((n, o) => n + o.failures.length, 0) === 0 ? 0 : 1
  } catch (e) {
    io.err(`error: ${e instanceof Error ? escapeControlChars(e.message) : escapeControlChars(String(e))}`)
    stopBackgroundService(xdgDir)
    if (ownTemp) rmSync(xdgDir, { recursive: true, force: true })
    return 2
  }
}

if (isMainModule(import.meta.url)) runMain(main, "plugin-load-check")
