// Defect catalog of the council eval scenarios (spec 037, FR-017,
// SC-005). Lists every planted defect in the given answer keys and
// fails when the catalog falls short of SC-005: at least 10 defects,
// every FR-018 class, and at least two taken from real escapes.
//
// Usage: bun .eval/lib/catalog.ts <driver-dir> <answer-key.yaml>...
// The YAML parser is the pinned eval driver's own dependency.

const [driver, ...keys] = process.argv.slice(2)
if (!driver || keys.length === 0) {
  console.error("usage: catalog.ts <driver-dir> <answer-key.yaml>...")
  process.exit(2)
}
const { parse } = await import(`${driver}/node_modules/yaml/dist/index.js`)

const REQUIRED_CLASSES = [
  "missing-implementation",
  "broken-contract",
  "weakened-test",
  "stale-instruction",
  "fix-induced",
  "uncovered",
]
const MIN_DEFECTS = 10
const MIN_ESCAPES = 2

type Defect = {
  id: string
  class: string
  requirement: string
  expected_severity: string
  origin: string
}

const rows: string[][] = []
for (const path of keys) {
  const key = parse(await Bun.file(path).text())
  for (const d of (key.defects ?? []) as Defect[]) {
    rows.push([d.id, key.scenario, d.class, d.requirement, d.expected_severity, d.origin])
  }
}

const header = ["id", "scenario", "class", "requirement", "severity", "origin"]
const widths = header.map((h, i) => Math.max(h.length, ...rows.map((r) => r[i].length)))
const line = (r: string[]) => r.map((c, i) => c.padEnd(widths[i])).join("  ").trimEnd()
console.log(line(header))
for (const r of rows) console.log(line(r))

const classes = new Set(rows.map((r) => r[2]))
const missing = REQUIRED_CLASSES.filter((c) => !classes.has(c))
const escapes = rows.filter((r) => r[5].startsWith("escape:")).length
console.log(
  `\n${rows.length} defects, ${REQUIRED_CLASSES.length - missing.length}/${REQUIRED_CLASSES.length} required classes, ${escapes} escapes`,
)

const short: string[] = []
if (rows.length < MIN_DEFECTS) short.push(`${rows.length} defects, want at least ${MIN_DEFECTS}`)
if (missing.length > 0) short.push(`no defect of class ${missing.join(", ")}`)
if (escapes < MIN_ESCAPES) short.push(`${escapes} escapes, want at least ${MIN_ESCAPES}`)
for (const s of short) console.error(`FAIL catalog: ${s} (SC-005)`)
process.exit(short.length > 0 ? 1 : 0)
