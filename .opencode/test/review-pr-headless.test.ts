import { mkdtemp, readFile, readdir, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"

import { afterEach, describe, expect, it } from "vitest"

import {
  assessPriorReviewStaleness,
  decideReviewMode,
  extractBodyFindings,
  findingIdFloor,
  renderReviewFindings,
  writeReviewResult,
  type ReviewModeInput,
} from "../plugins/review-dispatch/index.js"
import { setupGhMockedPlugin, type MockSpawnResponses } from "./helpers/gh-spawn-mock.js"

// review-pr-headless: --body-only findings, stable finding ids, and the
// --result writer (RPH-FR-001 to RPH-FR-004).

const HEAD = "b".repeat(40)
const PRIOR = "a".repeat(40)

const finding = (overrides: Record<string, unknown> = {}) => ({
  severity: "HIGH" as const,
  file: "internal/a.go",
  line: 42,
  title: "Missing nil check",
  change: "Return an error when cfg is nil.",
  check: "go test ./internal/... covers a nil cfg.",
  ...overrides,
})

// ── renderReviewFindings ─────────────────────────────────────

describe("renderReviewFindings", () => {
  it("numbers every finding by severity with its location, change, check, and marker", () => {
    const rendered = renderReviewFindings({
      findings: [
        finding({ severity: "LOW", title: "Naming", file: "b.go", line: null }),
        finding(),
        finding({ severity: "MEDIUM", title: "General note", file: null, line: 7 }),
      ],
      prior_ids: [],
      finding_id_floor: 0,
    })
    expect(rendered.findings.map((f) => [f.id, f.severity])).toEqual([
      ["UF-1", "HIGH"],
      ["UF-2", "MEDIUM"],
      ["UF-3", "LOW"],
    ])
    expect(rendered.findings[1]!.line).toBeNull()
    expect(rendered.body).toBe(
      [
        "1. **HIGH** `internal/a.go:42` \u2014 Missing nil check <!-- uf-finding:UF-1 -->",
        "   - **Change:** Return an error when cfg is nil.",
        "   - **Check:** go test ./internal/... covers a nil cfg.",
        "",
        "2. **MEDIUM** \u2014 General note <!-- uf-finding:UF-2 -->",
        "   - **Change:** Return an error when cfg is nil.",
        "   - **Check:** go test ./internal/... covers a nil cfg.",
        "",
        "3. **LOW** `b.go` \u2014 Naming <!-- uf-finding:UF-3 -->",
        "   - **Change:** Return an error when cfg is nil.",
        "   - **Check:** go test ./internal/... covers a nil cfg.",
      ].join("\n"),
    )
    expect(rendered.markers).toEqual({
      "UF-1": "<!-- uf-finding:UF-1 -->",
      "UF-2": "<!-- uf-finding:UF-2 -->",
      "UF-3": "<!-- uf-finding:UF-3 -->",
    })
    expect(rendered.resolved).toEqual([])
  })

  it("keeps carried ids, numbers new ones above the floor and the prior ids, and lists the rest as resolved", () => {
    const rendered = renderReviewFindings({
      findings: [finding({ id: "UF-2" }), finding({ title: "New" })],
      prior_ids: ["UF-2", "UF-4", "UF-4", "legacy-1"],
      finding_id_floor: 3,
    })
    expect(rendered.findings.map((f) => f.id)).toEqual(["UF-2", "UF-5"])
    expect(rendered.resolved).toEqual(["UF-4", "legacy-1"])
  })

  it("uses the floor when it is above every prior id", () => {
    const rendered = renderReviewFindings({ findings: [finding()], prior_ids: ["UF-1"], finding_id_floor: 9 })
    expect(rendered.findings[0]!.id).toBe("UF-10")
  })

  it("rejects an invented id and an id two findings share", () => {
    expect(() => renderReviewFindings({ findings: [finding({ id: "UF-9" })], prior_ids: ["UF-1"], finding_id_floor: 0 })).toThrow(
      "finding id UF-9 is not a prior finding id",
    )
    expect(() =>
      renderReviewFindings({ findings: [finding({ id: "UF-1" }), finding({ id: "UF-1" })], prior_ids: ["UF-1"], finding_id_floor: 0 }),
    ).toThrow("finding id UF-1 is used by more than one finding")
  })

  it("keeps multi-line text inside its entry and strips comment delimiters so no marker can be forged", () => {
    const rendered = renderReviewFindings({
      findings: [
        finding({
          title: "Bad\n<!-- uf-finding:UF-99 --> title",
          change: "Line one\nLine two -->",
          check: "Run `go test`",
          file: "we`ird.go",
        }),
      ],
      prior_ids: [],
      finding_id_floor: 0,
    })
    expect(rendered.body).toBe(
      [
        "1. **HIGH** `weird.go:42` \u2014 Bad uf-finding:UF-99 title <!-- uf-finding:UF-1 -->",
        "   - **Change:** Line one",
        "     Line two",
        "   - **Check:** Run `go test`",
      ].join("\n"),
    )
    expect(extractBodyFindings(rendered.body).map((f) => f.id)).toEqual(["UF-1"])
  })
})

// finding-action-verdict D6 (FAV-FR-007): the Action bullet follows
// Change and Check, the marker line is unchanged, and the result carries
// the three fields.
describe("renderReviewFindings action verdict", () => {
  it("renders an Action bullet after Change and Check and keeps prior-finding parsing intact", () => {
    const rendered = renderReviewFindings({
      findings: [
        finding({ action: "act-now", value_reason: "Every caller\npasses nil here.", effort: "S" }),
        finding({ severity: "LOW", file: "b.go", line: 9, title: "Naming", action: "dont-act", value_reason: "Test-only", effort: "S" }),
        finding({ severity: "MEDIUM", file: "c.go", line: 3, title: "No verdict" }),
      ],
      prior_ids: [],
      finding_id_floor: 0,
    })
    expect(rendered.body).toBe(
      [
        "1. **HIGH** `internal/a.go:42` \u2014 Missing nil check <!-- uf-finding:UF-1 -->",
        "   - **Change:** Return an error when cfg is nil.",
        "   - **Check:** go test ./internal/... covers a nil cfg.",
        "   - **Action:** act-now (S): Every caller passes nil here.",
        "",
        "2. **MEDIUM** `c.go:3` \u2014 No verdict <!-- uf-finding:UF-2 -->",
        "   - **Change:** Return an error when cfg is nil.",
        "   - **Check:** go test ./internal/... covers a nil cfg.",
        "",
        "3. **LOW** `b.go:9` \u2014 Naming <!-- uf-finding:UF-3 -->",
        "   - **Change:** Return an error when cfg is nil.",
        "   - **Check:** go test ./internal/... covers a nil cfg.",
        "   - **Action:** dont-act (S): Test-only",
      ].join("\n"),
    )
    expect(rendered.findings[0]).toMatchObject({ action: "act-now", value_reason: "Every caller passes nil here.", effort: "S" })
    expect(rendered.findings[1]!.action).toBeUndefined()
    expect(extractBodyFindings(rendered.body).map((f) => [f.id, f.severity, f.path, f.line])).toEqual([
      ["UF-1", "HIGH", "internal/a.go", 42],
      ["UF-2", "MEDIUM", "c.go", 3],
      ["UF-3", "LOW", "b.go", 9],
    ])
  })
})

// ── extractBodyFindings (round trip) ─────────────────────────

describe("extractBodyFindings", () => {
  it("reads back every rendered entry with its severity and location", () => {
    const rendered = renderReviewFindings({
      findings: [
        finding({ severity: "CRITICAL", file: "x/y.ts", line: 3, title: "Injection" }),
        finding({ severity: "LOW", file: "c:/odd/path", line: null, title: "Odd path" }),
        finding({ severity: "MEDIUM", file: null, line: null, title: "General" }),
      ],
      prior_ids: [],
      finding_id_floor: 0,
    })
    expect(extractBodyFindings(`Summary\n\n${rendered.body}\n\n_footer_`)).toEqual([
      { id: "UF-1", source: "body", comment_id: null, path: "x/y.ts", line: 3, severity: "CRITICAL", title: "Injection" },
      { id: "UF-2", source: "body", comment_id: null, path: null, line: null, severity: "MEDIUM", title: "General" },
      { id: "UF-3", source: "body", comment_id: null, path: "c:/odd/path", line: null, severity: "LOW", title: "Odd path" },
    ])
  })

  it("keeps a marker outside an entry header as an UNKNOWN finding and ignores repeats", () => {
    const body = "Some prose <!-- uf-finding:UF-7 -->\n1. **HIGH** `a.go:1` \u2014 t <!-- uf-finding:UF-7 -->\n<!--uf-finding:bad id-->"
    expect(extractBodyFindings(body)).toEqual([
      { id: "UF-7", source: "body", comment_id: null, path: null, line: null, severity: "UNKNOWN" },
    ])
  })

  it("returns nothing for a body without markers", () => {
    expect(extractBodyFindings("**HIGH — inline-style text** with no marker")).toEqual([])
  })
})

// ── prior findings from a body-only review ───────────────────

const BODY_ONLY_REVIEW = [
  "**Council verdict: REQUEST CHANGES**",
  "",
  "1. **HIGH** `a.go:3` \u2014 Missing check <!-- uf-finding:UF-1 -->",
  "   - **Change:** add it",
  "   - **Check:** test it",
  "",
  "2. **LOW** `b.go:9` \u2014 Naming <!-- uf-finding:UF-2 -->",
  "   - **Change:** rename",
  "   - **Check:** read it",
].join("\n")

function modeInput(overrides: Partial<ReviewModeInput> = {}): ReviewModeInput {
  return {
    headSha: HEAD,
    viewer: "uf-divisor",
    reviews: [{ id: 1, user: "uf-divisor", state: "CHANGES_REQUESTED", commit_id: PRIOR, submitted_at: "2026-12-01T10:00:00Z", body: BODY_ONLY_REVIEW }],
    comments: [],
    compare: { status: "ahead", files: [{ filename: "a.go", status: "modified", changes: 12 }] },
    checkBuckets: ["pass"],
    ...overrides,
  }
}

const BODY_PRIOR_FINDINGS = [
  { id: "UF-1", source: "body", comment_id: null, path: "a.go", line: 3, severity: "HIGH", title: "Missing check" },
  { id: "UF-2", source: "body", comment_id: null, path: "b.go", line: 9, severity: "LOW", title: "Naming" },
]

describe("decideReviewMode with a body-only prior review", () => {
  it("stays light and lists every marked body finding, advisories included", () => {
    const decision = decideReviewMode(modeInput())
    expect(decision.mode).toBe("light")
    expect(decision.prior_findings).toEqual(BODY_PRIOR_FINDINGS)
    expect(decision.finding_id_floor).toBe(2)
  })

  it("lists the prior findings in full mode too, so ids can carry over", () => {
    const decision = decideReviewMode(modeInput({ checkBuckets: ["fail"] }))
    expect(decision.mode).toBe("full")
    expect(decision.prior_findings).toEqual(BODY_PRIOR_FINDINGS)
  })

  it("decides full when a body entry is CRITICAL", () => {
    const body = BODY_ONLY_REVIEW.replace("**HIGH**", "**CRITICAL**")
    const decision = decideReviewMode(modeInput({ reviews: [{ ...modeInput().reviews[0]!, body }] }))
    expect(decision.reason).toBe("the prior review raised a CRITICAL finding")
  })

  it("reads ids from marked inline comments, keeps marked advisories, and does not repeat a body copy", () => {
    const decision = decideReviewMode(
      modeInput({
        reviews: [{ ...modeInput().reviews[0]!, body: "2. **LOW** `b.go:9` \u2014 Naming <!-- uf-finding:UF-2 -->\n3. **HIGH** \u2014 General <!-- uf-finding:UF-3 -->" }],
        comments: [
          { id: 21, review_id: 1, path: "b.go", line: 9, body: "**LOW — Naming**\n\n<!-- uf-finding:UF-2 -->" },
          { id: 22, review_id: 1, path: "c.go", line: 1, body: "**MEDIUM — unmarked advisory**" },
        ],
      }),
    )
    expect(decision.prior_findings).toEqual([
      { id: "UF-2", source: "inline", comment_id: 21, path: "b.go", line: 9, severity: "LOW" },
      { id: "UF-3", source: "body", comment_id: null, path: null, line: null, severity: "HIGH", title: "General" },
    ])
    expect(decision.finding_id_floor).toBe(3)
  })
})

describe("findingIdFloor", () => {
  it("counts only the viewer's reviews and their comments, across every round", () => {
    const reviews = [
      { id: 1, user: "UF-Divisor", state: "DISMISSED", commit_id: PRIOR, submitted_at: "1", body: "<!-- uf-finding:UF-12 -->" },
      { id: 2, user: "uf-divisor", state: "COMMENTED", commit_id: PRIOR, submitted_at: "2", body: "<!-- uf-finding:UF-3 -->" },
      { id: 3, user: "someone", state: "COMMENTED", commit_id: PRIOR, submitted_at: "3", body: "<!-- uf-finding:UF-500 -->" },
    ]
    const comments = [
      { id: 31, review_id: 2, path: "a.go", line: 1, body: "<!-- uf-finding:UF-14 -->" },
      { id: 32, review_id: 3, path: "a.go", line: 1, body: "<!-- uf-finding:UF-900 -->" },
      { id: 33, review_id: null, path: "a.go", line: 1, body: "<!-- uf-finding:UF-901 -->" },
    ]
    expect(findingIdFloor("uf-divisor", reviews, comments)).toBe(14)
    expect(findingIdFloor("nobody", reviews, comments)).toBe(0)
  })
})

describe("assessPriorReviewStaleness with a body-only prior review", () => {
  it("lists the same-verdict review's body findings", () => {
    const result = assessPriorReviewStaleness({
      headSha: HEAD,
      viewer: "uf-divisor",
      verdict: "REQUEST_CHANGES",
      reviews: modeInput().reviews,
      comments: [],
    })
    expect(result.prior_findings).toEqual(BODY_PRIOR_FINDINGS)
  })
})

// ── writeReviewResult ────────────────────────────────────────

const scratchDirectories: string[] = []

afterEach(async () => {
  for (const directory of scratchDirectories.splice(0)) {
    await rm(directory, { recursive: true, force: true })
  }
})

async function scratch(): Promise<string> {
  const directory = await mkdtemp(join(tmpdir(), "uf-review-result-"))
  scratchDirectories.push(directory)
  return directory
}

const RESULT = {
  verdict: "REQUEST_CHANGES" as const,
  event: "REQUEST_CHANGES" as const,
  posted: true,
  review_id: 123,
  review_url: "https://github.com/acme/repo/pull/7#pullrequestreview-123",
  head_sha: HEAD,
  mode: "light" as const,
  findings: [{ id: "UF-2", severity: "HIGH" as const, file: "a.go", line: 3, title: "t", change: "c", check: "k" }],
  resolved: ["UF-1"],
}

describe("writeReviewResult", () => {
  it("writes the result fields in order, creating parent directories, and leaves no temp file", async () => {
    const root = await scratch()
    const written = await writeReviewResult(root, { path: "out/nested/result.json", ...RESULT })
    expect(written.path).toBe(join(root, "out/nested/result.json"))
    const text = await readFile(written.path, "utf8")
    expect(written.bytes).toBe(Buffer.byteLength(text))
    expect(Object.keys(JSON.parse(text))).toEqual(["verdict", "event", "posted", "review_id", "review_url", "head_sha", "mode", "findings", "resolved"])
    expect(JSON.parse(text)).toEqual(RESULT)
    expect(await readdir(join(root, "out/nested"))).toEqual(["result.json"])
  })

  it("replaces an existing file at an absolute path", async () => {
    const root = await scratch()
    const target = join(root, "r.json")
    await writeReviewResult("/unused", { path: target, ...RESULT })
    await writeReviewResult("/unused", { path: target, ...RESULT, posted: false, review_id: null, review_url: null, event: null, findings: [], resolved: [] })
    expect(JSON.parse(await readFile(target, "utf8")).posted).toBe(false)
  })

  it("cleans up and rethrows when the target cannot be written", async () => {
    const root = await scratch()
    await writeReviewResult(root, { path: "dir/r.json", ...RESULT })
    await expect(writeReviewResult(root, { path: "dir", ...RESULT })).rejects.toThrow()
    expect((await readdir(join(root, "dir"))).sort()).toEqual(["r.json"])
    expect((await readdir(root)).filter((name) => name.endsWith(".tmp"))).toEqual([])
  })
})

// ── tools (registered surface) ───────────────────────────────

async function withTools<T>(fn: (tools: Record<string, { execute: (args: unknown, ctx: never) => Promise<{ output: string }> }>) => Promise<T>): Promise<T> {
  const { hooks, restore } = await setupGhMockedPlugin({ spawnDefaults: {} as MockSpawnResponses, cleanupRegistry: scratchDirectories })
  try {
    return await fn(hooks.tool as never)
  } finally {
    restore()
  }
}

describe("render_review_findings tool", () => {
  it("renders through the tool surface", async () => {
    const output = await withTools(async (tools) =>
      JSON.parse((await tools.render_review_findings!.execute({ findings: [finding()], prior_ids: [], finding_id_floor: 0 }, {} as never)).output),
    )
    expect(output.findings[0].id).toBe("UF-1")
    expect(output.body).toContain("<!-- uf-finding:UF-1 -->")
  })

  it("returns invalid_input for a schema error and for an invented id", async () => {
    const [schema, invented] = await withTools(async (tools) => [
      JSON.parse((await tools.render_review_findings!.execute({ findings: [finding({ severity: "BAD" })], prior_ids: [], finding_id_floor: 0 }, {} as never)).output),
      JSON.parse((await tools.render_review_findings!.execute({ findings: [finding({ id: "UF-3" })], prior_ids: [], finding_id_floor: 0 }, {} as never)).output),
    ])
    expect(schema).toMatchObject({ error: true, code: "invalid_input" })
    expect(invented).toMatchObject({ error: true, code: "invalid_input", message: "finding id UF-3 is not a prior finding id" })
  })
})

describe("write_review_result tool", () => {
  it("writes the file and reports its path", async () => {
    const root = await scratch()
    const target = join(root, "result.json")
    const output = await withTools(async (tools) => JSON.parse((await tools.write_review_result!.execute({ path: target, ...RESULT }, {} as never)).output))
    expect(output).toMatchObject({ written: true, path: target })
    expect(JSON.parse(await readFile(target, "utf8")).review_id).toBe(123)
  })

  it("writes a not-posted result", async () => {
    const root = await scratch()
    const target = join(root, "result.json")
    const notPosted = { ...RESULT, verdict: "INCONCLUSIVE", event: null, posted: false, review_id: null, review_url: null, mode: "full", findings: [], resolved: [] }
    const output = await withTools(async (tools) => JSON.parse((await tools.write_review_result!.execute({ path: target, ...notPosted }, {} as never)).output))
    expect(output.written).toBe(true)
    expect(JSON.parse(await readFile(target, "utf8"))).toEqual(notPosted)
  })

  it.each([
    ["a posted review without its id", { review_id: null }, "a posted review needs its event and review_id"],
    ["a review id when nothing was posted", { posted: false }, "review_id must be null when nothing was posted"],
    ["findings when nothing was posted", { posted: false, review_id: null, resolved: [] }, "findings and resolved must be empty when nothing was posted"],
    ["duplicate finding ids", { findings: [RESULT.findings[0], RESULT.findings[0]] }, "finding ids must be unique"],
    ["a resolved id that is still a finding", { resolved: ["UF-2"] }, "a resolved id cannot also be a current finding"],
    ["a bad head sha", { head_sha: "abc" }, "head_sha"],
  ])("rejects %s", async (_name, overrides, message) => {
    const root = await scratch()
    const output = await withTools(async (tools) =>
      JSON.parse((await tools.write_review_result!.execute({ path: join(root, "r.json"), ...RESULT, ...overrides }, {} as never)).output),
    )
    expect(output).toMatchObject({ error: true, code: "invalid_input" })
    expect(output.message).toContain(message)
    expect(await readdir(root)).toEqual([])
  })

  it("reports a write failure", async () => {
    const root = await scratch()
    const output = await withTools(async (tools) => JSON.parse((await tools.write_review_result!.execute({ path: root, ...RESULT }, {} as never)).output))
    expect(output).toMatchObject({ error: true, code: "write_failed" })
  })
})
