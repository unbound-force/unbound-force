import { execFileSync } from "node:child_process"
import { existsSync, lstatSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, renameSync, realpathSync, rmSync, statSync, symlinkSync, writeFileSync } from "node:fs"
import { tmpdir } from "node:os"
import { basename, dirname, join } from "node:path"
import { fileURLToPath } from "node:url"

import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { z } from "zod"

import {
  CreateChildIssueInputSchema,
  FeedbackOperationError,
  FeedbackTriagePayloadSchema,
  FileFeedbackIssueInputSchema,
  MAX_THREAD_PAGES,
  PostFeedbackRepliesInputSchema,
  PostIssueCommentInputSchema,
  RESOLVE_THREAD_MUTATION,
  REVIEW_THREADS_QUERY,
  WriteFeedbackTriageArtifactInputSchema,
  classifyGhError,
  createChildIssue,
  defaultFeedbackGhExec,
  feedbackStatePath,
  feedbackTriageArtifactPath,
  fileFeedbackIssue,
  findAnsweredDispatch,
  findingMarker,
  itemKey,
  joinFiledIssues,
  nextRoundNumber,
  parseIssueUrl,
  postFeedbackReplies,
  postIssueComment,
  readFeedbackIssueLabel,
  readFeedbackState,
  renderFeedbackTriageArtifact,
  renderReplyBody,
  replyEndpoint,
  writeFeedbackState,
  writeFeedbackTriageArtifact,
  type CreateChildIssueData,
  type FeedbackGhExec,
  type FeedbackReplyDeps,
  type FileFeedbackIssueData,
  type PostFeedbackRepliesData,
  type PostFeedbackRepliesInput,
  type PostIssueCommentData,
  type WriteFeedbackTriageArtifactData,
  type WriteFeedbackTriageArtifactInput,
} from "../lib/feedback-replies.js"
import {
  createCreateChildIssueTool,
  createFileFeedbackIssueTool,
  createPostFeedbackRepliesTool,
  createPostIssueCommentTool,
  createWriteFeedbackTriageArtifactTool,
} from "../plugins/uf-workflow/index.js"

// ---------------------------------------------------------------------------
// Module-level mock: defaultFeedbackGhExec is the only real-subprocess path.
// ---------------------------------------------------------------------------

vi.mock("node:child_process", async (importOriginal) => {
  const actual = await importOriginal<typeof import("node:child_process")>()
  return { ...actual, execFileSync: vi.fn() }
})

// Module-level mock: renameSync passes through to the real fs while
// recording its (temp, destination) pairs — the artifact-write tests
// read them to observe the temp-file names the writes chose.
vi.mock("node:fs", async (importOriginal) => {
  const actual = await importOriginal<typeof import("node:fs")>()
  return { ...actual, renameSync: vi.fn(actual.renameSync) }
})

// ---------------------------------------------------------------------------
// Fake gh
// ---------------------------------------------------------------------------

/** One recorded gh call, with the temp-file contents gh would have read. */
interface GhCall {
  readonly args: string[]
  readonly cwd: string
  readonly fileContents: string | null
  readonly filePath: string | null
}

/** A scripted gh response: stdout text, or an error to throw. */
type GhResponse = string | { readonly error: unknown }

/** A route matches one gh invocation and yields its next scripted response. */
interface GhRoute {
  readonly match: (args: string[]) => boolean
  readonly responses: GhResponse[]
}

/**
 * Fake gh executor. Routes are tried in order; each match consumes the
 * route's next response (the last response repeats). The temp file named
 * by --input or --body-file is read during the call — after the call the
 * tool has already removed it.
 */
function fakeGh(routes: GhRoute[]): { gh: FeedbackGhExec; calls: GhCall[] } {
  const calls: GhCall[] = []
  const gh: FeedbackGhExec = (args, cwd) => {
    const flagIndex = args.findIndex((arg) => arg === "--input" || arg === "--body-file")
    const filePath = flagIndex >= 0 ? (args[flagIndex + 1] ?? null) : null
    calls.push({
      args: [...args],
      cwd,
      filePath,
      fileContents: filePath !== null ? readFileSync(filePath, "utf-8") : null,
    })
    if (filePath !== null) {
      // Permissions on the private temp file (0o600) and directory (0o700).
      expect(statSync(filePath).mode & 0o777).toBe(0o600)
      expect(statSync(dirname(filePath)).mode & 0o777).toBe(0o700)
    }
    const route = routes.find((candidate) => candidate.match(args))
    if (route === undefined) {
      throw new Error(`unexpected gh call: ${args.join(" ")}`)
    }
    const response = route.responses.length > 1 ? route.responses.shift() : route.responses[0]
    if (response === undefined) throw new Error("route has no responses")
    if (typeof response === "object") throw response.error
    return response
  }
  return { gh, calls }
}

const REPO = "acme/widgets"
const PR = 42

/** Route helpers. */
const isRepoView = (args: string[]): boolean => args[0] === "repo" && args[1] === "view"
const isIssueCreate = (args: string[]): boolean => args[0] === "issue" && args[1] === "create"
const isPost = (endpoint: string) => (args: string[]): boolean =>
  args[0] === "api" && args[1] === "--method" && args[3] === endpoint
const isThreadQuery = (args: string[]): boolean =>
  args[0] === "api" && args[1] === "graphql" && args.includes(`query=${REVIEW_THREADS_QUERY}`)
const isResolve = (threadId: string) => (args: string[]): boolean =>
  args[0] === "api" && args[1] === "graphql" && args.includes(`threadId=${threadId}`)

/** A posted-comment response. */
function postedComment(id: number): string {
  return JSON.stringify({ id, html_url: `https://github.com/${REPO}/pull/${PR}#discussion_r${id}` })
}

/** One reviewThreads page. */
function threadsPage(
  nodes: Array<{ id: string; isResolved?: boolean; comments: number[] }>,
  next: string | null = null,
): string {
  return JSON.stringify({
    data: {
      repository: {
        pullRequest: {
          reviewThreads: {
            pageInfo: { hasNextPage: next !== null, endCursor: next },
            nodes: nodes.map((node) => ({
              id: node.id,
              isResolved: node.isResolved ?? false,
              comments: { nodes: node.comments.map((databaseId) => ({ databaseId })) },
            })),
          },
        },
      },
    },
  })
}

/** A resolveReviewThread mutation response. */
function resolvedThread(id: string): string {
  return JSON.stringify({ data: { resolveReviewThread: { thread: { id, isResolved: true } } } })
}

/** A gh failure shaped like execFileSync's thrown error. */
function ghError(stderr: string, extra: Record<string, unknown> = {}): Error {
  return Object.assign(new Error("Command failed: gh"), { stderr, status: 1, ...extra })
}

// ---------------------------------------------------------------------------
// Scratch project
// ---------------------------------------------------------------------------

let root: string

/**
 * Directories the current test creates outside its per-test root —
 * symlink targets that must escape both allowed roots, and overlay
 * roots under the parent's `.uf`. Per-test scoped like `root`
 * (TC-005): beforeEach assigns a fresh collection and afterEach
 * removes exactly what the surrounding test registered, so tracking
 * never crosses a test boundary. The parent's `.uf` directory itself
 * is deliberately left behind: it is the only state shared with
 * parallel test files, and removing it could race their overlay
 * roots; a checkout's own overlay path is what the refusal rule keys
 * on, and each test's is unique and cleaned here.
 */
let outsideRoots: string[]

beforeEach(() => {
  root = mkdtempSync(join(tmpdir(), "uf-feedback-test-"))
  outsideRoots = []
})

afterEach(() => {
  for (const dir of outsideRoots) rmSync(dir, { recursive: true, force: true })
  rmSync(root, { recursive: true, force: true })
})

/** Deps for a fake gh, a fixed clock, and a recording checkpoint. */
function deps(
  gh: FeedbackGhExec,
  checkpoints: Array<{ step: string; data: Record<string, unknown> }> = [],
): FeedbackReplyDeps {
  return {
    gh,
    cwd: root,
    now: () => new Date("2026-11-08T12:00:00.000Z"),
    recordCheckpoint: (step, data) => {
      checkpoints.push({ step, data })
    },
  }
}

/** Parse post_feedback_replies input through its schema. */
function input(raw: Record<string, unknown>): PostFeedbackRepliesInput {
  return PostFeedbackRepliesInputSchema.parse({ pr_number: PR, repo: REPO, ...raw })
}

/** The persisted cache document. */
function cache(): Record<string, unknown> {
  return JSON.parse(readFileSync(feedbackStatePath(root, PR), "utf-8")) as Record<string, unknown>
}

// ---------------------------------------------------------------------------
// Pure helpers
// ---------------------------------------------------------------------------

describe("pure helpers", () => {
  it("selects the review-thread replies endpoint or the issue-comments endpoint", () => {
    expect(replyEndpoint(REPO, PR, { comment_kind: "review", comment_id: 7 })).toBe(
      "repos/acme/widgets/pulls/42/comments/7/replies",
    )
    expect(replyEndpoint(REPO, PR, { comment_kind: "issue", comment_id: 7 })).toBe(
      "repos/acme/widgets/issues/42/comments",
    )
  })

  it("prefixes FILE replies with the filed issue and leaves others verbatim", () => {
    expect(renderReplyBody({ decision: "file", body: "tracks the retry gap. Not changed in this PR (LOW)." }, 77)).toBe(
      "Filed as #77: tracks the retry gap. Not changed in this PR (LOW).",
    )
    expect(renderReplyBody({ decision: "file", body: "x" }, null)).toBe("x")
    expect(renderReplyBody({ decision: "reject", body: "Per CS-003." }, 77)).toBe("Per CS-003.")
  })

  it("parses the issue URL gh issue create prints", () => {
    expect(parseIssueUrl("https://github.com/acme/widgets/issues/101\n")).toEqual({
      number: 101,
      url: "https://github.com/acme/widgets/issues/101",
    })
    expect(parseIssueUrl("Creating issue in acme/widgets\n\nhttps://ghe.example/acme/widgets/issues/9")).toEqual({
      number: 9,
      url: "https://ghe.example/acme/widgets/issues/9",
    })
    expect(parseIssueUrl("no url here")).toBeNull()
    expect(parseIssueUrl("https://github.com/acme/widgets/issues/0")).toBeNull()
  })

  it("keys items by comment kind and id", () => {
    expect(itemKey("review", 5)).toBe("review:5")
    expect(itemKey("issue", 5)).toBe("issue:5")
  })

  it.each([
    [Object.assign(new Error("spawn gh ENOENT"), { code: "ENOENT" }), "gh_not_found", false],
    [Object.assign(new Error("spawnSync gh ETIMEDOUT"), { code: "ETIMEDOUT" }), "timeout", true],
    [Object.assign(new Error("killed"), { signal: "SIGTERM" }), "timeout", true],
    [ghError("connection timeout"), "timeout", true],
    [ghError("HTTP 403: API rate limit exceeded"), "rate_limited", true],
    // Text keys outrank exit code 4 (FRR-FR-001): a rate limit that
    // gh also reports as exit 4 still classifies rate_limited.
    [ghError("HTTP 429: API rate limit exceeded", { status: 4 }), "rate_limited", true],
    [ghError("To get started with GitHub CLI, please run:  gh auth login"), "gh_auth_failed", false],
    [ghError("", { status: 4 }), "gh_auth_failed", false],
    [ghError("HTTP 422: Validation Failed"), "api_error", false],
    [Object.assign(new Error("x"), { stderr: Buffer.from("HTTP 500 rate limit") }), "rate_limited", true],
    ["plain string", "api_error", false],
  ])("classifies gh failures (%#)", (err, code, retryable) => {
    const classified = classifyGhError(err)
    expect(classified.code).toBe(code)
    expect(classified.retryable).toBe(retryable)
    expect(classified.message.length).toBeGreaterThan(0)
  })
})

// ---------------------------------------------------------------------------
// Input validation
// ---------------------------------------------------------------------------

describe("input validation", () => {
  const item = { comment_kind: "review", comment_id: 1, decision: "accept", body: "Addressed in `abc1234`." }

  it.each([
    ["missing resolve_threads", { pr_number: 1, items: [item] }],
    ["zero pr_number", { pr_number: 0, resolve_threads: true, items: [item] }],
    ["bad repo", { pr_number: 1, repo: "acme", resolve_threads: true, items: [item] }],
    ["repo injection", { pr_number: 1, repo: "acme/w; rm -rf /", resolve_threads: true, items: [item] }],
    ["empty items", { pr_number: 1, resolve_threads: true, items: [] }],
    ["blank body", { pr_number: 1, resolve_threads: true, items: [{ ...item, body: "   " }] }],
    ["file without issue", { pr_number: 1, resolve_threads: true, items: [{ ...item, decision: "file" }] }],
    [
      "issue on a non-file item",
      { pr_number: 1, resolve_threads: true, items: [{ ...item, issue: { title: "t", body: "b" } }] },
    ],
    ["duplicate items", { pr_number: 1, resolve_threads: true, items: [item, item] }],
    ["unknown decision", { pr_number: 1, resolve_threads: true, items: [{ ...item, decision: "skip" }] }],
    ["extra top-level field", { pr_number: 1, resolve_threads: true, items: [item], extra: 1 }],
    ["extra item field", { pr_number: 1, resolve_threads: true, items: [{ ...item, thread_id: "T" }] }],
  ])("rejects %s", (_name, raw) => {
    expect(PostFeedbackRepliesInputSchema.safeParse(raw).success).toBe(false)
  })

  it("accepts the same comment id under different kinds", () => {
    const parsed = PostFeedbackRepliesInputSchema.safeParse({
      pr_number: 1,
      resolve_threads: false,
      items: [item, { ...item, comment_kind: "issue" }],
    })
    expect(parsed.success).toBe(true)
  })

  it("rejects malformed file_feedback_issue input", () => {
    const valid = { pr_number: 1, comment_kind: "review", comment_id: 3, title: "t", body: "b" }
    expect(FileFeedbackIssueInputSchema.safeParse(valid).success).toBe(true)
    expect(FileFeedbackIssueInputSchema.safeParse({ ...valid, title: "" }).success).toBe(false)
    expect(FileFeedbackIssueInputSchema.safeParse({ ...valid, title: "x".repeat(257) }).success).toBe(false)
    expect(FileFeedbackIssueInputSchema.safeParse({ ...valid, comment_id: -1 }).success).toBe(false)
    expect(FileFeedbackIssueInputSchema.safeParse({ ...valid, extra: true }).success).toBe(false)
  })

  it("rejects malformed post_issue_comment and create_child_issue input", () => {
    const comment = { repo: REPO, issue_number: 42, body: "b" }
    expect(PostIssueCommentInputSchema.safeParse(comment).success).toBe(true)
    expect(PostIssueCommentInputSchema.safeParse({ ...comment, issue_number: 0 }).success).toBe(false)
    expect(PostIssueCommentInputSchema.safeParse({ ...comment, body: "   " }).success).toBe(false)
    expect(PostIssueCommentInputSchema.safeParse({ ...comment, repo: "acme/w; rm -rf /" }).success).toBe(false)
    expect(PostIssueCommentInputSchema.safeParse({ ...comment, extra: true }).success).toBe(false)

    const child = { repo: REPO, title: "t", body: "b" }
    expect(CreateChildIssueInputSchema.safeParse(child).success).toBe(true)
    expect(CreateChildIssueInputSchema.safeParse({ ...child, title: "" }).success).toBe(false)
    expect(CreateChildIssueInputSchema.safeParse({ ...child, title: "x".repeat(257) }).success).toBe(false)
    expect(CreateChildIssueInputSchema.safeParse({ ...child, extra: true }).success).toBe(false)
  })
})

// ---------------------------------------------------------------------------
// post_feedback_replies — happy path
// ---------------------------------------------------------------------------

describe("postFeedbackReplies", () => {
  it("files, posts, and resolves in one call, then records the checkpoint", () => {
    const { gh, calls } = fakeGh([
      { match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/301\n"] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/11/replies"), responses: [postedComment(1011)] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/12/replies"), responses: [postedComment(1012)] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/13/replies"), responses: [postedComment(1013)] },
      { match: isPost("repos/acme/widgets/issues/42/comments"), responses: [postedComment(1014)] },
      {
        match: isThreadQuery,
        responses: [threadsPage([{ id: "T11", comments: [11, 2011] }, { id: "T12", comments: [12] }, { id: "T13", comments: [13] }])],
      },
      { match: isResolve("T11"), responses: [resolvedThread("T11")] },
      { match: isResolve("T12"), responses: [resolvedThread("T12")] },
    ])
    const checkpoints: Array<{ step: string; data: Record<string, unknown> }> = []

    const data = postFeedbackReplies(
      input({
        resolve_threads: true,
        items: [
          { comment_kind: "review", comment_id: 11, decision: "accept", body: "Addressed in `abc1234`: named the timeout." },
          {
            comment_kind: "review",
            comment_id: 12,
            decision: "file",
            body: "tracks the retry gap. Not changed in this PR (LOW).",
            issue: { title: "Retry gap in proxy", body: "Finding from PR #42 `$(rm -rf /)` \"quoted\"" },
          },
          { comment_kind: "review", comment_id: 13, decision: "reject", body: "Per CS-003, the name stays." },
          { comment_kind: "issue", comment_id: 14, decision: "reply", body: "Acknowledged; out of scope here (MEDIUM)." },
        ],
      }),
      deps(gh, checkpoints),
    )

    expect(data.complete).toBe(true)
    expect(data.counts).toEqual({
      total: 4,
      posted: 4,
      pending: 0,
      failed: 0,
      issues_filed: 1,
      threads_resolved: 2,
      threads_resolvable: 2,
    })
    expect(data.items.map((item) => [item.key, item.reply, item.issue, item.thread])).toEqual([
      ["review:11", "posted", null, "resolved"],
      ["review:12", "posted", "filed", "resolved"],
      ["review:13", "posted", null, "not_applicable"],
      ["issue:14", "posted", null, "not_applicable"],
    ])
    expect(data.items[1]?.issue_number).toBe(301)
    expect(data.items[0]?.thread_id).toBe("T11")
    expect(data.summary).toBe("Posted 4 of 4 reply comments. Resolved 2 of 2 addressed threads.")
    expect(data.checkpoint_recorded).toBe(true)
    expect(checkpoints).toEqual([
      { step: "reply-comments", data: { posted: 4, total: 4, threads_resolved: 2, threads_resolvable: 2 } },
    ])

    // Ordering: the FILE item's issue exists before its reply is posted.
    const order = calls.map((call) => call.args.slice(0, 4).join(" "))
    expect(order.indexOf("issue create --repo acme/widgets")).toBeLessThan(
      order.indexOf("api --method POST repos/acme/widgets/pulls/42/comments/12/replies"),
    )

    // Injection safety: untrusted text never reaches an argument as shell
    // text — bodies travel as temp-file JSON and the title as one argv
    // element.
    const issueCall = calls.find((call) => isIssueCreate(call.args))
    expect(issueCall?.args).toEqual([
      "issue",
      "create",
      "--repo",
      REPO,
      "--title",
      "Retry gap in proxy",
      "--body-file",
      issueCall?.filePath,
    ])
    expect(issueCall?.fileContents).toBe("Finding from PR #42 `$(rm -rf /)` \"quoted\"")
    const fileReply = calls.find((call) => isPost("repos/acme/widgets/pulls/42/comments/12/replies")(call.args))
    expect(JSON.parse(fileReply?.fileContents ?? "{}")).toEqual({
      body: "Filed as #301: tracks the retry gap. Not changed in this PR (LOW).",
    })
    for (const call of calls) {
      expect(call.cwd).toBe(root)
      if (call.filePath !== null) expect(existsSync(dirname(call.filePath))).toBe(false)
    }
  })

  it("resolves the repository through gh repo view when repo is omitted", () => {
    const { gh, calls } = fakeGh([
      { match: isRepoView, responses: ["acme/widgets\n"] },
      { match: isPost("repos/acme/widgets/issues/42/comments"), responses: [postedComment(5)] },
    ])
    const data = postFeedbackReplies(
      PostFeedbackRepliesInputSchema.parse({
        pr_number: PR,
        resolve_threads: true,
        items: [{ comment_kind: "issue", comment_id: 5, decision: "ask", body: "Could you clarify?" }],
      }),
      deps(gh),
    )
    expect(data.repo).toBe(REPO)
    expect(calls[0]?.args).toEqual(["repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner"])
    expect(data.complete).toBe(true)
  })

  it("fails the whole call when the repository cannot be resolved", () => {
    const { gh } = fakeGh([{ match: isRepoView, responses: ["not a repo"] }])
    expect(() =>
      postFeedbackReplies(
        PostFeedbackRepliesInputSchema.parse({
          pr_number: PR,
          resolve_threads: false,
          items: [{ comment_kind: "issue", comment_id: 5, decision: "ask", body: "?" }],
        }),
        deps(gh),
      ),
    ).toThrow(/could not resolve the repository/)

    const { gh: missing } = fakeGh([
      { match: isRepoView, responses: [{ error: Object.assign(new Error("ENOENT"), { code: "ENOENT" }) }] },
    ])
    expect(() =>
      postFeedbackReplies(
        PostFeedbackRepliesInputSchema.parse({
          pr_number: PR,
          resolve_threads: false,
          items: [{ comment_kind: "issue", comment_id: 5, decision: "ask", body: "?" }],
        }),
        deps(missing),
      ),
    ).toThrow(/gh CLI is not installed/)
  })

  it("leaves threads open and still checkpoints when the author declines resolution", () => {
    const { gh, calls } = fakeGh([
      { match: isPost("repos/acme/widgets/pulls/42/comments/11/replies"), responses: [postedComment(1)] },
    ])
    const checkpoints: Array<{ step: string; data: Record<string, unknown> }> = []
    const data = postFeedbackReplies(
      input({ resolve_threads: false, items: [{ comment_kind: "review", comment_id: 11, decision: "accept", body: "Done." }] }),
      deps(gh, checkpoints),
    )
    expect(data.items[0]?.thread).toBe("not_requested")
    expect(data.complete).toBe(true)
    expect(data.summary).toBe("Posted 1 of 1 reply comments. Threads left open.")
    expect(calls.some((call) => isThreadQuery(call.args))).toBe(false)
    expect(checkpoints).toHaveLength(1)
  })

  it("follows reviewThreads pagination and skips already-resolved threads", () => {
    const { gh, calls } = fakeGh([
      { match: isPost("repos/acme/widgets/pulls/42/comments/21/replies"), responses: [postedComment(1)] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/22/replies"), responses: [postedComment(2)] },
      {
        match: isThreadQuery,
        responses: [
          threadsPage([{ id: "T21", comments: [21] }], "CURSOR1"),
          threadsPage([{ id: "T22", isResolved: true, comments: [22] }]),
        ],
      },
      { match: isResolve("T21"), responses: [resolvedThread("T21")] },
    ])
    const data = postFeedbackReplies(
      input({
        resolve_threads: true,
        items: [
          { comment_kind: "review", comment_id: 21, decision: "modify", body: "Addressed in `abc`." },
          { comment_kind: "review", comment_id: 22, decision: "reply", body: "Noted (LOW)." },
        ],
      }),
      deps(gh),
    )
    expect(data.items.map((item) => item.thread)).toEqual(["resolved", "already_resolved"])
    const queries = calls.filter((call) => isThreadQuery(call.args))
    expect(queries).toHaveLength(2)
    expect(queries[0]?.args).toEqual([
      "api",
      "graphql",
      "-f",
      `query=${REVIEW_THREADS_QUERY}`,
      "-f",
      "owner=acme",
      "-f",
      "name=widgets",
      "-F",
      "number=42",
    ])
    expect(queries[1]?.args.slice(-2)).toEqual(["-f", "cursor=CURSOR1"])
    const resolve = calls.find((call) => isResolve("T21")(call.args))
    expect(resolve?.args).toEqual(["api", "graphql", "-f", `query=${RESOLVE_THREAD_MUTATION}`, "-f", "threadId=T21"])
    expect(calls.some((call) => isResolve("T22")(call.args))).toBe(false)
  })
})

// ---------------------------------------------------------------------------
// post_feedback_replies — failures, ordering, and crash recovery
// ---------------------------------------------------------------------------

describe("postFeedbackReplies failure handling", () => {
  const threeReplies = [
    { comment_kind: "review", comment_id: 31, decision: "accept", body: "One." },
    { comment_kind: "review", comment_id: 32, decision: "accept", body: "Two." },
    { comment_kind: "review", comment_id: 33, decision: "accept", body: "Three." },
  ]

  it("post_feedback_replies round-trip: stops posting at the first failed post and resumes from the cache on the re-run", () => {
    const first = fakeGh([
      { match: isPost("repos/acme/widgets/pulls/42/comments/31/replies"), responses: [postedComment(1)] },
      {
        match: isPost("repos/acme/widgets/pulls/42/comments/32/replies"),
        responses: [{ error: ghError("HTTP 403: API rate limit exceeded") }],
      },
      { match: isThreadQuery, responses: [threadsPage([{ id: "T31", comments: [31] }])] },
      { match: isResolve("T31"), responses: [resolvedThread("T31")] },
    ])
    const checkpoints: Array<{ step: string; data: Record<string, unknown> }> = []
    const partial = postFeedbackReplies(input({ resolve_threads: true, items: threeReplies }), deps(first.gh, checkpoints))

    expect(partial.complete).toBe(false)
    expect(partial.items.map((item) => [item.reply, item.thread])).toEqual([
      ["posted", "resolved"],
      ["post_failed", "reply_not_posted"],
      ["pending", "reply_not_posted"],
    ])
    expect(partial.items[1]?.error).toMatchObject({ code: "rate_limited", retryable: true })
    expect(partial.counts).toMatchObject({ posted: 1, pending: 1, failed: 1, threads_resolved: 1, threads_resolvable: 3 })
    expect(partial.summary).toBe(
      "Posted 1 of 3 reply comments. Items 2, 3 not posted. Resolved 1 of 3 addressed threads. Re-run `/uf.address-feedback 42` to retry.",
    )
    expect(partial.checkpoint_recorded).toBe(false)
    expect(checkpoints).toEqual([])
    // Item 3 was never attempted (failure-stop).
    expect(first.calls.some((call) => isPost("repos/acme/widgets/pulls/42/comments/33/replies")(call.args))).toBe(false)

    // Write→read round-trip: the re-run reads the cache, skips item 1,
    // and posts and resolves the rest.
    const second = fakeGh([
      { match: isPost("repos/acme/widgets/pulls/42/comments/32/replies"), responses: [postedComment(2)] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/33/replies"), responses: [postedComment(3)] },
      {
        match: isThreadQuery,
        responses: [threadsPage([{ id: "T31", isResolved: true, comments: [31] }, { id: "T32", comments: [32] }, { id: "T33", comments: [33] }])],
      },
      { match: isResolve("T32"), responses: [resolvedThread("T32")] },
      { match: isResolve("T33"), responses: [resolvedThread("T33")] },
    ])
    const resumed = postFeedbackReplies(input({ resolve_threads: true, items: threeReplies }), deps(second.gh, checkpoints))
    expect(resumed.items.map((item) => [item.reply, item.thread])).toEqual([
      ["already_posted", "already_resolved"],
      ["posted", "resolved"],
      ["posted", "resolved"],
    ])
    expect(resumed.complete).toBe(true)
    expect(second.calls.some((call) => isPost("repos/acme/widgets/pulls/42/comments/31/replies")(call.args))).toBe(false)
    expect(checkpoints).toHaveLength(1)
  })

  it("resolves threads on a re-run whose replies were all posted earlier (the old 4.5/4.6 gap)", () => {
    const first = fakeGh([{ match: isPost("repos/acme/widgets/pulls/42/comments/31/replies"), responses: [postedComment(1)] }])
    postFeedbackReplies(input({ resolve_threads: false, items: [threeReplies[0]] }), deps(first.gh))

    const second = fakeGh([
      { match: isThreadQuery, responses: [threadsPage([{ id: "T31", comments: [31] }])] },
      { match: isResolve("T31"), responses: [resolvedThread("T31")] },
    ])
    const data = postFeedbackReplies(input({ resolve_threads: true, items: [threeReplies[0]] }), deps(second.gh))
    expect(data.items[0]).toMatchObject({ reply: "already_posted", thread: "resolved", thread_id: "T31" })
    expect(second.calls.filter((call) => call.args[1] === "--method")).toHaveLength(0)
  })

  it("skips a FILE item whose issue fails twice and keeps posting the others", () => {
    const { gh, calls } = fakeGh([
      { match: isIssueCreate, responses: [{ error: ghError("HTTP 502") }, { error: ghError("HTTP 502") }] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/42/replies"), responses: [postedComment(2)] },
      { match: isThreadQuery, responses: [threadsPage([{ id: "T41", comments: [41] }, { id: "T42", comments: [42] }])] },
      { match: isResolve("T42"), responses: [resolvedThread("T42")] },
    ])
    const data = postFeedbackReplies(
      input({
        resolve_threads: true,
        items: [
          { comment_kind: "review", comment_id: 41, decision: "file", body: "tracks x.", issue: { title: "x", body: "y" } },
          { comment_kind: "review", comment_id: 42, decision: "reply", body: "Noted." },
        ],
      }),
      deps(gh),
    )
    expect(calls.filter((call) => isIssueCreate(call.args))).toHaveLength(2)
    expect(data.items[0]).toMatchObject({ reply: "issue_failed", issue: "failed", thread: "reply_not_posted" })
    expect(data.items[0]?.error?.message).toMatch(/failed twice/)
    expect(data.items[1]).toMatchObject({ reply: "posted", thread: "resolved" })
    expect(calls.some((call) => isPost("repos/acme/widgets/pulls/42/comments/41/replies")(call.args))).toBe(false)
    expect(data.complete).toBe(false)
  })

  it("files on the retry when the first gh issue create fails", () => {
    const { gh } = fakeGh([
      { match: isIssueCreate, responses: [{ error: ghError("HTTP 502") }, "https://github.com/acme/widgets/issues/9\n"] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/41/replies"), responses: [postedComment(2)] },
    ])
    const data = postFeedbackReplies(
      input({
        resolve_threads: false,
        items: [{ comment_kind: "review", comment_id: 41, decision: "file", body: "tracks x.", issue: { title: "x", body: "y" } }],
      }),
      deps(gh),
    )
    expect(data.items[0]).toMatchObject({ reply: "posted", issue: "filed", issue_number: 9 })
  })

  it("does not retry gh issue create when it printed no URL", () => {
    const { gh, calls } = fakeGh([{ match: isIssueCreate, responses: ["something odd"] }])
    const data = postFeedbackReplies(
      input({
        resolve_threads: false,
        items: [{ comment_kind: "review", comment_id: 41, decision: "file", body: "b", issue: { title: "x", body: "y" } }],
      }),
      deps(gh),
    )
    expect(calls.filter((call) => isIssueCreate(call.args))).toHaveLength(1)
    expect(data.items[0]?.error?.message).toMatch(/printed no issue URL/)
  })

  it("does not retry gh issue create on a timeout: the issue may exist (FRR-FR-002)", () => {
    const { gh, calls } = fakeGh([{ match: isIssueCreate, responses: [{ error: ghError("gh command timed out") }] }])
    const data = postFeedbackReplies(
      input({
        resolve_threads: false,
        items: [{ comment_kind: "review", comment_id: 41, decision: "file", body: "b", issue: { title: "x", body: "y" } }],
      }),
      deps(gh),
    )
    expect(calls.filter((call) => isIssueCreate(call.args))).toHaveLength(1)
    expect(data.items[0]).toMatchObject({ reply: "issue_failed", issue: "failed" })
    expect(data.items[0]?.error?.code).toBe("timeout")
    expect(data.items[0]?.error?.retryable).toBe(false)
    expect(data.items[0]?.error?.message).toMatch(/timed out; the issue may exist — check acme\/widgets for it before re-running/)
  })

  it("never files twice: a crash after filing reuses the cached issue", () => {
    const fileItem = {
      comment_kind: "review",
      comment_id: 51,
      decision: "file",
      body: "tracks y.",
      issue: { title: "t", body: "b" },
    }
    const first = fakeGh([
      { match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/77\n"] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/51/replies"), responses: [{ error: ghError("HTTP 500") }] },
    ])
    const partial = postFeedbackReplies(input({ resolve_threads: false, items: [fileItem] }), deps(first.gh))
    expect(partial.items[0]).toMatchObject({ issue: "filed", reply: "post_failed" })

    const second = fakeGh([{ match: isPost("repos/acme/widgets/pulls/42/comments/51/replies"), responses: [postedComment(5)] }])
    const resumed = postFeedbackReplies(input({ resolve_threads: false, items: [fileItem] }), deps(second.gh))
    expect(resumed.items[0]).toMatchObject({ issue: "deduplicated", issue_number: 77, reply: "posted" })
    expect(second.calls.some((call) => isIssueCreate(call.args))).toBe(false)
    expect(JSON.parse(second.calls[0]?.fileContents ?? "{}")).toEqual({ body: "Filed as #77: tracks y." })
  })

  it("reports a missing thread and a lookup failure per item without stopping", () => {
    const missing = fakeGh([
      { match: isPost("repos/acme/widgets/pulls/42/comments/61/replies"), responses: [postedComment(1)] },
      { match: isThreadQuery, responses: [threadsPage([])] },
    ])
    const notFound = postFeedbackReplies(
      input({ resolve_threads: true, items: [{ comment_kind: "review", comment_id: 61, decision: "accept", body: "x" }] }),
      deps(missing.gh),
    )
    expect(notFound.items[0]).toMatchObject({ reply: "posted", thread: "thread_not_found" })
    expect(notFound.items[0]?.error?.code).toBe("thread_not_found")
    expect(notFound.complete).toBe(false)

    const lookup = fakeGh([{ match: isThreadQuery, responses: [{ error: ghError("HTTP 502 Bad Gateway") }] }])
    const failed = postFeedbackReplies(
      input({ resolve_threads: true, items: [{ comment_kind: "review", comment_id: 61, decision: "accept", body: "x" }] }),
      deps(lookup.gh),
    )
    expect(failed.items[0]).toMatchObject({ reply: "already_posted", thread: "failed" })
    expect(failed.items[0]?.error?.message).toMatch(/review thread lookup failed/)
  })

  it("fails closed on a malformed reviewThreads payload", () => {
    for (const payload of ["not json", JSON.stringify({ data: {} }), JSON.stringify({ data: { repository: { pullRequest: { reviewThreads: { nodes: [{ id: 1 }], pageInfo: {} } } } } })]) {
      rmSync(join(root, ".uf"), { recursive: true, force: true })
      const { gh } = fakeGh([
        { match: isPost("repos/acme/widgets/pulls/42/comments/61/replies"), responses: [postedComment(1)] },
        { match: isThreadQuery, responses: [payload] },
      ])
      const data = postFeedbackReplies(
        input({ resolve_threads: true, items: [{ comment_kind: "review", comment_id: 61, decision: "accept", body: "x" }] }),
        deps(gh),
      )
      expect(data.items[0]?.thread).toBe("failed")
      expect(data.items[0]?.error?.message).toMatch(/unexpected payload/)
    }
  })

  it("stops paging at the page bound", () => {
    const { gh, calls } = fakeGh([
      { match: isPost("repos/acme/widgets/pulls/42/comments/61/replies"), responses: [postedComment(1)] },
      { match: isThreadQuery, responses: [threadsPage([{ id: "T", comments: [1] }], "NEXT")] },
    ])
    const data = postFeedbackReplies(
      input({ resolve_threads: true, items: [{ comment_kind: "review", comment_id: 61, decision: "accept", body: "x" }] }),
      deps(gh),
    )
    expect(calls.filter((call) => isThreadQuery(call.args))).toHaveLength(MAX_THREAD_PAGES)
    expect(data.items[0]?.error?.message).toMatch(/exceeded/)
  })

  it("retries a retryable resolve failure once and reports a non-retryable one", () => {
    const retry = fakeGh([
      { match: isPost("repos/acme/widgets/pulls/42/comments/71/replies"), responses: [postedComment(1)] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/72/replies"), responses: [postedComment(2)] },
      { match: isThreadQuery, responses: [threadsPage([{ id: "T71", comments: [71] }, { id: "T72", comments: [72] }])] },
      { match: isResolve("T71"), responses: [{ error: ghError("timed out") }, resolvedThread("T71")] },
      { match: isResolve("T72"), responses: [{ error: ghError("HTTP 403 Resource not accessible") }] },
    ])
    const data = postFeedbackReplies(
      input({
        resolve_threads: true,
        items: [
          { comment_kind: "review", comment_id: 71, decision: "accept", body: "x" },
          { comment_kind: "review", comment_id: 72, decision: "accept", body: "y" },
        ],
      }),
      deps(retry.gh),
    )
    expect(data.items.map((item) => item.thread)).toEqual(["resolved", "failed"])
    expect(retry.calls.filter((call) => isResolve("T71")(call.args))).toHaveLength(2)
    expect(retry.calls.filter((call) => isResolve("T72")(call.args))).toHaveLength(1)
    expect(data.items[1]?.error?.code).toBe("api_error")
  })

  it("treats a mutation that does not report the thread resolved as a failure", () => {
    const { gh } = fakeGh([
      { match: isPost("repos/acme/widgets/pulls/42/comments/71/replies"), responses: [postedComment(1)] },
      { match: isThreadQuery, responses: [threadsPage([{ id: "T71", comments: [71] }])] },
      { match: isResolve("T71"), responses: ["{}"] },
    ])
    const data = postFeedbackReplies(
      input({ resolve_threads: true, items: [{ comment_kind: "review", comment_id: 71, decision: "accept", body: "x" }] }),
      deps(gh),
    )
    expect(data.items[0]?.thread).toBe("failed")
    expect(data.items[0]?.error?.message).toMatch(/did not report the thread resolved/)
  })

  it("keeps a posted reply whose response body is not JSON", () => {
    const { gh } = fakeGh([{ match: isPost("repos/acme/widgets/issues/42/comments"), responses: ["ok"] }])
    const data = postFeedbackReplies(
      input({ resolve_threads: false, items: [{ comment_kind: "issue", comment_id: 1, decision: "ask", body: "?" }] }),
      deps(gh),
    )
    expect(data.items[0]).toMatchObject({ reply: "posted", reply_id: null, reply_url: null })
  })

  it("reports a checkpoint failure as a warning, not a failed call", () => {
    const { gh } = fakeGh([{ match: isPost("repos/acme/widgets/issues/42/comments"), responses: [postedComment(1)] }])
    const data = postFeedbackReplies(
      input({ resolve_threads: false, items: [{ comment_kind: "issue", comment_id: 1, decision: "ask", body: "?" }] }),
      {
        gh,
        cwd: root,
        recordCheckpoint: () => {
          throw new Error("Detached HEAD state")
        },
      },
    )
    expect(data.complete).toBe(true)
    expect(data.checkpoint_recorded).toBe(false)
    expect(data.warnings).toEqual(["could not record the reply-comments checkpoint: Detached HEAD state"])
  })
})

// ---------------------------------------------------------------------------
// Feedback cache
// ---------------------------------------------------------------------------

describe("feedback cache", () => {
  it("preserves the command's assessment keys and writes 0o600 under 0o700", () => {
    const path = feedbackStatePath(root, PR)
    mkdirSync(dirname(path), { recursive: true, mode: 0o700 })
    writeFileSync(path, JSON.stringify({ last_fetched: "2026-11-01T00:00:00Z", threads: { a: 1 } }), { mode: 0o600 })
    const { gh } = fakeGh([{ match: isPost("repos/acme/widgets/issues/42/comments"), responses: [postedComment(9)] }])
    postFeedbackReplies(
      input({ resolve_threads: false, items: [{ comment_kind: "issue", comment_id: 1, decision: "ask", body: "?" }] }),
      deps(gh),
    )
    const document = cache()
    expect(document.last_fetched).toBe("2026-11-01T00:00:00Z")
    expect(document.threads).toEqual({ a: 1 })
    expect(document.replies).toEqual({
      "issue:1": {
        comment_kind: "issue",
        comment_id: 1,
        decision: "ask",
        issue_number: null,
        issue_url: null,
        comment_posted: true,
        reply_id: 9,
        reply_url: "https://github.com/acme/widgets/pull/42#discussion_r9",
        thread_id: null,
        thread_resolved: false,
        updated_at: "2026-11-08T12:00:00.000Z",
      },
    })
    expect(statSync(path).mode & 0o777).toBe(0o600)
  })

  it("creates the cache directory 0o700 and round-trips state", () => {
    writeFeedbackState(root, 7, { document: { keep: true }, replies: {} })
    const path = feedbackStatePath(root, 7)
    expect(statSync(dirname(path)).mode & 0o777).toBe(0o700)
    expect(readFeedbackState(root, 7)).toEqual({ document: { keep: true, replies: {} }, replies: {} })
  })

  it.each([
    ["invalid JSON", "{not json", /not valid JSON/],
    ["a non-object", "[1]", /not a JSON object/],
    ["a non-object replies entry", JSON.stringify({ replies: [] }), /entry is not an object/],
  ])("fails closed on %s", (_name, contents, message) => {
    const path = feedbackStatePath(root, PR)
    mkdirSync(dirname(path), { recursive: true })
    writeFileSync(path, contents)
    expect(() => readFeedbackState(root, PR)).toThrow(message)
  })

  it("refuses symlinked cache files and directories", () => {
    const path = feedbackStatePath(root, PR)
    mkdirSync(dirname(path), { recursive: true })
    const target = join(root, "elsewhere.json")
    writeFileSync(target, "{}")
    symlinkSync(target, path)
    expect(lstatSync(path).isSymbolicLink()).toBe(true)
    expect(() => readFeedbackState(root, PR)).toThrow(/symlinked feedback cache/)
    expect(() => writeFeedbackState(root, PR, { document: {}, replies: {} })).toThrow(/symlinked feedback cache/)

    const realDir = join(root, "real-dir")
    mkdirSync(realDir)
    mkdirSync(join(root, ".uf", "feedback"), { recursive: true })
    symlinkSync(realDir, join(root, ".uf", "feedback", "pr-8"))
    expect(() => writeFeedbackState(root, 8, { document: {}, replies: {} })).toThrow(/symlinked feedback cache directory/)
  })

  it("surfaces unreadable caches as state_error", () => {
    const path = feedbackStatePath(root, PR)
    mkdirSync(path, { recursive: true }) // a directory where the file should be
    expect(() => readFeedbackState(root, PR)).toThrow(/could not read the feedback cache/)
    expect(() => writeFeedbackState(root, PR, { document: {}, replies: {} })).toThrow(/could not write the feedback cache/)
  })
})

// ---------------------------------------------------------------------------
// file_feedback_issue
// ---------------------------------------------------------------------------

describe("fileFeedbackIssue", () => {
  const issueInput = FileFeedbackIssueInputSchema.parse({
    pr_number: PR,
    repo: REPO,
    comment_kind: "review",
    comment_id: 81,
    title: "Name the timeout",
    body: "LOW finding from PR #42",
  })

  it("files once, records the issue, and deduplicates the next call", () => {
    const first = fakeGh([{ match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/500\n"] }])
    const filed = fileFeedbackIssue(issueInput, deps(first.gh))
    expect(filed).toEqual({
      pr_number: PR,
      repo: REPO,
      key: "review:81",
      issue_number: 500,
      issue_url: "https://github.com/acme/widgets/issues/500",
      deduplicated: false,
      attempts: 1,
    })
    expect(first.calls[0]?.fileContents).toBe("LOW finding from PR #42")

    const second = fakeGh([])
    const again = fileFeedbackIssue(issueInput, deps(second.gh))
    expect(again).toMatchObject({ issue_number: 500, deduplicated: true, attempts: 0 })
    expect(second.calls).toHaveLength(0)
  })

  it("file_feedback_issue round-trip: post_feedback_replies reads the filed issue back from the cache", () => {
    const filing = fakeGh([{ match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/501\n"] }])
    fileFeedbackIssue(issueInput, deps(filing.gh))
    const posting = fakeGh([{ match: isPost("repos/acme/widgets/pulls/42/comments/81/replies"), responses: [postedComment(1)] }])
    const data = postFeedbackReplies(
      input({
        resolve_threads: false,
        items: [{ comment_kind: "review", comment_id: 81, decision: "file", body: "tracks it.", issue: { title: "t", body: "b" } }],
      }),
      deps(posting.gh),
    )
    expect(data.items[0]).toMatchObject({ issue: "deduplicated", issue_number: 501, reply: "posted" })
    expect(posting.calls.some((call) => isIssueCreate(call.args))).toBe(false)
  })

  it("retries once and reports the second failure", () => {
    const { gh, calls } = fakeGh([{ match: isIssueCreate, responses: [{ error: ghError("HTTP 403: API rate limit exceeded") }] }])
    expect(() => fileFeedbackIssue(issueInput, deps(gh))).toThrow(/failed twice/)
    expect(calls).toHaveLength(2)
    expect(existsSync(feedbackStatePath(root, PR))).toBe(false)
  })
})

// ---------------------------------------------------------------------------
// Filed-issue finding marker and label (finding-action-verdict D8, FAV-FR-009)
// ---------------------------------------------------------------------------

describe("filed-issue finding marker and label", () => {
  const finding = { severity: "MEDIUM", reviewer: "divisor-guard", file: "a/b.go", action: "defer", effort: "S" } as const

  it("builds the marker with the PR and the given fields in a fixed order", () => {
    expect(findingMarker(PR, finding)).toBe(
      '<!-- uf-finding: {"pr":42,"severity":"MEDIUM","reviewer":"divisor-guard","file":"a/b.go","action":"defer","effort":"S"} -->',
    )
    expect(findingMarker(PR, { severity: "LOW" })).toBe('<!-- uf-finding: {"pr":42,"severity":"LOW"} -->')
  })

  it("escapes characters that could close the comment", () => {
    const marker = findingMarker(PR, { file: "x-->y<z&.go" })
    expect(marker).toBe('<!-- uf-finding: {"pr":42,"file":"x--\\u003ey\\u003cz\\u0026.go"} -->')
    expect(marker.indexOf("-->")).toBe(marker.length - 3)
    expect(JSON.parse(marker.slice("<!-- uf-finding: ".length, -" -->".length))).toEqual({ pr: 42, file: "x-->y<z&.go" })
  })

  it("ends the filed body with the marker and adds no label when none is configured", () => {
    const { gh, calls } = fakeGh([{ match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/510\n"] }])
    fileFeedbackIssue(
      FileFeedbackIssueInputSchema.parse({
        pr_number: PR, repo: REPO, comment_kind: "review", comment_id: 91, title: "t", body: "Deferred finding.\n", finding,
      }),
      deps(gh),
    )
    expect(calls[0]?.fileContents).toBe(`Deferred finding.\n\n${findingMarker(PR, finding)}`)
    expect(calls[0]?.args).not.toContain("--label")
  })

  it("adds the configured label to issues post_feedback_replies files", () => {
    const { gh, calls } = fakeGh([
      { match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/511\n"] },
      { match: isPost("repos/acme/widgets/pulls/42/comments/92/replies"), responses: [postedComment(2)] },
    ])
    postFeedbackReplies(
      input({
        resolve_threads: false,
        items: [{ comment_kind: "review", comment_id: 92, decision: "file", body: "tracks it.", issue: { title: "t", body: "b", finding } }],
      }),
      { ...deps(gh), issueLabel: () => "council-batch" },
    )
    const create = calls.find((call) => isIssueCreate(call.args))!
    expect(create.args.slice(-2)).toEqual(["--label", "council-batch"])
    expect(create.fileContents).toBe(`b\n\n${findingMarker(PR, finding)}`)
  })

  it("files the body unchanged when no finding is given", () => {
    const { gh, calls } = fakeGh([{ match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/512\n"] }])
    fileFeedbackIssue(
      FileFeedbackIssueInputSchema.parse({ pr_number: PR, repo: REPO, comment_kind: "review", comment_id: 93, title: "t", body: "plain" }),
      deps(gh),
    )
    expect(calls[0]?.fileContents).toBe("plain")
  })

  it("reads feedback.issue_label and ignores a missing, unparseable or unusable value", () => {
    const yaml = (text: string): unknown => JSON.parse(text)
    expect(readFeedbackIssueLabel(root, yaml)).toBeNull()
    mkdirSync(join(root, ".uf"), { recursive: true })
    const config = join(root, ".uf", "config.yaml")
    writeFileSync(config, JSON.stringify({ feedback: { issue_label: " council-batch " } }))
    expect(readFeedbackIssueLabel(root, yaml)).toBe("council-batch")
    expect(readFeedbackIssueLabel(root, null)).toBeNull()
    writeFileSync(config, JSON.stringify({ feedback: { issue_label: "a,b" } }))
    expect(readFeedbackIssueLabel(root, yaml)).toBeNull()
    writeFileSync(config, JSON.stringify({ feedback: {} }))
    expect(readFeedbackIssueLabel(root, yaml)).toBeNull()
    writeFileSync(config, "not json")
    expect(readFeedbackIssueLabel(root, yaml)).toBeNull()
  })

  it("rejects an unknown action in the marker input", () => {
    expect(() =>
      FileFeedbackIssueInputSchema.parse({
        pr_number: PR, repo: REPO, comment_kind: "review", comment_id: 94, title: "t", body: "b", finding: { action: "maybe" },
      }),
    ).toThrow()
  })
})

// ---------------------------------------------------------------------------
// postIssueComment and createChildIssue (uf.triage-issue 4.3/4.4)
// ---------------------------------------------------------------------------

describe("postIssueComment and createChildIssue (uf.triage-issue 4.3/4.4)", () => {
  it("postIssueComment posts the confirmed body as a JSON temp file", () => {
    const { gh, calls } = fakeGh([
      {
        match: isPost(`repos/${REPO}/issues/42/comments`),
        responses: [JSON.stringify({ id: 5501, html_url: "https://github.com/acme/widgets/issues/42#issuecomment-5501" })],
      },
    ])
    const data = postIssueComment(PostIssueCommentInputSchema.parse({ repo: REPO, issue_number: 42, body: "Confirmed comment body" }), deps(gh))
    expect(data).toEqual({
      repo: REPO,
      issue_number: 42,
      comment_id: 5501,
      comment_url: "https://github.com/acme/widgets/issues/42#issuecomment-5501",
    })
    // DE-007 write→read round-trip: the body reached gh as a JSON-serialized
    // temp file, never as shell text.
    expect(calls[0]?.fileContents).toBe(JSON.stringify({ body: "Confirmed comment body" }))
  })

  it("createChildIssue creates the issue with a --body-file temp file", () => {
    const { gh, calls } = fakeGh([{ match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/301\n"] }])
    const data = createChildIssue(
      CreateChildIssueInputSchema.parse({ repo: REPO, title: "Triage follow-up: extract the posting choreography", body: "CRITICAL finding from PR #1024 review (DE-005)." }),
      deps(gh),
    )
    expect(data).toEqual({
      repo: REPO,
      issue_number: 301,
      issue_url: "https://github.com/acme/widgets/issues/301",
      attempts: 1,
    })
    expect(calls[0]?.fileContents).toBe("CRITICAL finding from PR #1024 review (DE-005).")
  })

  it("resolves the repository through gh repo view when repo is omitted", () => {
    const { gh, calls } = fakeGh([
      { match: isRepoView, responses: ["acme/widgets\n"] },
      { match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/302\n"] },
    ])
    const data = createChildIssue(CreateChildIssueInputSchema.parse({ title: "t", body: "b" }), deps(gh))
    expect(data).toMatchObject({ repo: REPO, issue_number: 302 })
    expect(calls.some((call) => isRepoView(call.args))).toBe(true)
  })

  it("tool envelope success shapes for the issue-mutation tools", async () => {
    const posting = fakeGh([
      {
        match: isPost(`repos/${REPO}/issues/42/comments`),
        responses: [JSON.stringify({ id: 5501, html_url: "https://github.com/acme/widgets/issues/42#issuecomment-5501" })],
      },
    ])
    const posted = (await run(createPostIssueCommentTool(deps(posting.gh)), { repo: REPO, issue_number: 42, body: "b" })) as {
      status: string
      data: PostIssueCommentData
    }
    expect(posted.status).toBe("ok")
    expect(Object.keys(posted.data).sort()).toEqual(["comment_id", "comment_url", "issue_number", "repo"])

    const creating = fakeGh([{ match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/303\n"] }])
    const created = (await run(createCreateChildIssueTool(deps(creating.gh)), { repo: REPO, title: "t", body: "b" })) as {
      status: string
      data: CreateChildIssueData
    }
    expect(created.status).toBe("ok")
    expect(Object.keys(created.data).sort()).toEqual(["attempts", "issue_number", "issue_url", "repo"])
  })
})

// ---------------------------------------------------------------------------
// write_feedback_triage_artifact (issue #1022) — shared fixtures
// ---------------------------------------------------------------------------

/** Pull request URL of the artifact-test PR. */
const PR_URL = `https://github.com/${REPO}/pull/${PR}`

/** One triage item for the artifact input, with overrides applied last. */
function triageItem(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    comment_kind: "review",
    comment_id: 11,
    thread_id: "T11",
    reviewer: "alice",
    reviewer_role: "maintainer",
    file: null,
    line: null,
    classification: "data-driven",
    tier: 1,
    evidence: ["the timeout constant is unnamed"],
    recommendation: "accept",
    decision: "accept",
    decision_reasoning: "named the constant in abc1234",
    commit_sha: null,
    divisor_agents_used: ["divisor-guard"],
    tier2_unavailable: false,
    conflict_flag: false,
    ...overrides,
  }
}

/** One projected post_feedback_replies outcome, with overrides applied last. */
function replyOutcome(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    key: "review:11",
    comment_kind: "review",
    comment_id: 11,
    decision: "accept",
    reply: "posted",
    reply_id: 1011,
    reply_url: `https://github.com/${REPO}/pull/${PR}#discussion_r1011`,
    issue: null,
    issue_number: null,
    issue_url: null,
    thread: "resolved",
    thread_id: "T11",
    error: null,
    ...overrides,
  }
}

/** A raw write_feedback_triage_artifact input: one accepted review item. */
function rawArtifactInput(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    pr_number: PR,
    pr_url: PR_URL,
    branch: "feature/name-the-timeout",
    commit: "abc1234",
    backlog_item_id: "1022",
    items: [triageItem()],
    ...overrides,
  }
}

/** The same input parsed through the schema, so defaults are applied. */
function artifactInput(overrides: Record<string, unknown> = {}): WriteFeedbackTriageArtifactInput {
  return WriteFeedbackTriageArtifactInputSchema.parse(rawArtifactInput(overrides))
}

/** Deps for the artifact write: no gh call happens, the clock is fixed, and the clear hook is optional. */
function artifactDeps(clearProgress?: () => void): FeedbackReplyDeps {
  return {
    gh: fakeGh([]).gh,
    cwd: root,
    now: () => new Date("2026-11-08T12:00:00.000Z"),
    ...(clearProgress !== undefined ? { clearProgress } : {}),
  }
}

/** Run fn and return the FeedbackOperationError it threw. */
function operationError(fn: () => unknown): FeedbackOperationError {
  try {
    fn()
  } catch (err) {
    expect(err).toBeInstanceOf(FeedbackOperationError)
    return err as FeedbackOperationError
  }
  throw new Error("expected the call to throw a FeedbackOperationError")
}

/** The artifact directory under the test root. */
function artifactDir(): string {
  return dirname(feedbackTriageArtifactPath(root, PR, 1))
}

/**
 * The checkout's own overlay root, derived the way production derives
 * it (FTA-FR-004, design D1): the realpath-resolved checkout's parent
 * joined with its own name under that parent's `.uf` directory — from
 * the checkout layout alone, never from a symlink's own target or
 * caller input. Created as a real directory and tracked for afterEach
 * cleanup.
 */
function createOverlayRoot(): string {
  const realCheckout = realpathSync(root)
  const overlay = join(dirname(realCheckout), ".uf", basename(realCheckout))
  mkdirSync(overlay, { recursive: true })
  outsideRoots.push(overlay)
  return overlay
}

/**
 * A fresh directory outside both allowed roots of the current checkout
 * — the repo root and the checkout's overlay root — for symlink
 * targets that must stay refused: a mkdtemp sibling of the
 * realpath-resolved root. Tracked for afterEach cleanup.
 */
function outsideRootsDir(prefix: string): string {
  const dir = mkdtempSync(join(dirname(realpathSync(root)), `uf-feedback-${prefix}-`))
  outsideRoots.push(dir)
  return dir
}

// ---------------------------------------------------------------------------
// write_feedback_triage_artifact — round scan
// ---------------------------------------------------------------------------

describe("nextRoundNumber", () => {
  it("returns round 1 for a missing or empty artifact directory", () => {
    expect(nextRoundNumber(root, PR)).toBe(1) // a missing directory is round 1, not an error
    mkdirSync(artifactDir(), { recursive: true })
    expect(nextRoundNumber(root, PR)).toBe(1)
  })

  it("derives the highest round plus one, tolerating gaps from deleted rounds", () => {
    mkdirSync(artifactDir(), { recursive: true })
    writeFileSync(feedbackTriageArtifactPath(root, PR, 1), "{}\n")
    writeFileSync(feedbackTriageArtifactPath(root, PR, 3), "{}\n")
    // Round 2 was deleted; a file count would answer 3, the rule answers 4.
    expect(nextRoundNumber(root, PR)).toBe(4)
  })

  it("ignores unparsable names, other PRs' artifacts, and stranded temp files", () => {
    mkdirSync(artifactDir(), { recursive: true })
    writeFileSync(join(artifactDir(), "pr-42-round-1.json"), "{}\n")
    writeFileSync(join(artifactDir(), "pr-42-round-2.json.12345.6789.tmp"), "{}\n") // an interrupted write
    writeFileSync(
      join(artifactDir(), "pr-42-round-3.json.12345.6789.3f2504e0-4f89-11d3-9a0c-0305e82c3301.tmp"),
      "{}\n",
    ) // the entropy-hardened temp format
    writeFileSync(join(artifactDir(), "pr-7-round-9.json"), "{}\n")
    writeFileSync(join(artifactDir(), "pr-42-round-x.json"), "{}\n")
    writeFileSync(join(artifactDir(), "notes.txt"), "not a round\n")
    expect(nextRoundNumber(root, PR)).toBe(2)
  })

  it("fails closed when the artifact directory cannot be read", () => {
    mkdirSync(dirname(artifactDir()), { recursive: true })
    writeFileSync(artifactDir(), "a file where the directory should be") // readdir gets ENOTDIR
    const err = operationError(() => nextRoundNumber(root, PR))
    expect(err.code).toBe("artifact_error")
    expect(err.message).toMatch(/could not scan/)
    expect(err.retryable).toBe(false)
  })
})

// ---------------------------------------------------------------------------
// write_feedback_triage_artifact — join, render, and summary counting
// ---------------------------------------------------------------------------

describe("joinFiledIssues", () => {
  it("maps FILE items to their outcomes by comment identity, ignoring the rest", () => {
    const input = artifactInput({
      items: [
        triageItem({ comment_id: 11 }),
        triageItem({ comment_id: 12, thread_id: "T12", decision: "file", recommendation: "author-decides" }),
      ],
      replies_result: {
        items: [
          replyOutcome({ key: "review:11" }),
          replyOutcome({
            key: "review:12",
            comment_id: 12,
            decision: "file",
            issue_number: 301,
            issue_url: `https://github.com/${REPO}/issues/301`,
          }),
          // An outcome with no matching item — the result may cover more
          // comments than this artifact records — never reaches the map.
          replyOutcome({ key: "review:99", comment_id: 99, decision: "reply" }),
        ],
      },
    })
    const joined = joinFiledIssues(input)
    expect([...joined.keys()]).toEqual(["review:12"])
    expect(joined.get("review:12")).toEqual({ number: 301, url: `https://github.com/${REPO}/issues/301` })

    // Without a replies result the FILE items still join — to nulls.
    const withoutResult = artifactInput({
      items: [triageItem({ comment_id: 12, thread_id: "T12", decision: "file", recommendation: "author-decides" })],
    })
    expect([...joinFiledIssues(withoutResult).entries()]).toEqual([["review:12", { number: null, url: null }]])
  })
})

describe("renderFeedbackTriageArtifact", () => {
  it("routes FILE items to their joined issues and strips the comment identity", () => {
    const input = artifactInput({
      items: [
        triageItem({
          comment_id: 11,
          file: "internal/proxy.go",
          line: 42,
          commit_sha: "abc1234",
          divisor_agents_used: ["divisor-guard", "divisor-architect"],
        }),
        triageItem({
          comment_id: 12,
          thread_id: "T12",
          reviewer: "bob",
          reviewer_role: "external",
          decision: "file",
          recommendation: "author-decides",
          evidence: ["the retry gap predates this PR"],
          decision_reasoning: "tracked in a follow-up issue",
          divisor_agents_used: ["divisor-adversary"],
          tier2_unavailable: true,
        }),
        triageItem({
          comment_id: 13,
          thread_id: "T13",
          reviewer: "dave",
          reviewer_role: "external",
          decision: "file",
          recommendation: "author-decides",
          tier: 2,
          evidence: ["the swallowed error is LOW"],
          decision_reasoning: "tracked for the next milestone",
          divisor_agents_used: [],
        }),
        triageItem({
          comment_kind: "issue",
          comment_id: 14,
          thread_id: "issue-14",
          reviewer: "carol",
          reviewer_role: "contributor",
          classification: "subjective",
          tier: 2,
          evidence: ["the naming preference"],
          recommendation: "author-decides",
          decision: "reply",
          decision_reasoning: null,
          divisor_agents_used: ["divisor-scribe", "divisor-guard"],
          conflict_flag: true,
        }),
      ],
      replies_result: {
        items: [
          replyOutcome({ key: "review:11" }),
          replyOutcome({
            key: "review:12",
            comment_id: 12,
            decision: "file",
            issue_number: 301,
            issue_url: `https://github.com/${REPO}/issues/301`,
          }),
          // Item 13's issue failed to file: the outcome records nulls, and
          // the artifact records that reality rather than failing.
          replyOutcome({ key: "review:13", comment_id: 13, decision: "file", issue_number: null, issue_url: null }),
          replyOutcome({
            key: "issue:14",
            comment_kind: "issue",
            comment_id: 14,
            decision: "reply",
            thread: "not_applicable",
            thread_id: null,
          }),
        ],
      },
    })

    // The full-envelope toEqual pins completeness: every 1.1.0 item field
    // renders (nullable fields as null, never absent), the
    // comment_kind/comment_id identity is stripped (1.1.0 is
    // additionalProperties: false), and items keep their input order.
    expect(renderFeedbackTriageArtifact(input, 2, "2026-11-08T12:00:00.000Z")).toEqual({
      hero: "cobalt-crush",
      version: "1.0.0",
      timestamp: "2026-11-08T12:00:00.000Z",
      artifact_type: "feedback-triage",
      schema_version: "1.2.0",
      context: { branch: "feature/name-the-timeout", commit: "abc1234", backlog_item_id: "1022" },
      payload: {
        pr_number: PR,
        pr_url: PR_URL,
        branch: "feature/name-the-timeout",
        round: 2,
        items: [
          {
            thread_id: "T11",
            reviewer: "alice",
            reviewer_role: "maintainer",
            file: "internal/proxy.go",
            line: 42,
            classification: "data-driven",
            tier: 1,
            evidence: ["the timeout constant is unnamed"],
            recommendation: "accept",
            decision: "accept",
            decision_reasoning: "named the constant in abc1234",
            commit_sha: "abc1234",
            filed_issue_number: null, // a non-file item never carries an issue
            filed_issue_url: null,
            divisor_agents_used: ["divisor-guard", "divisor-architect"],
            tier2_unavailable: false,
            conflict_flag: false,
          },
          {
            thread_id: "T12",
            reviewer: "bob",
            reviewer_role: "external",
            file: null,
            line: null,
            classification: "data-driven",
            tier: 1,
            evidence: ["the retry gap predates this PR"],
            recommendation: "author-decides",
            decision: "file",
            decision_reasoning: "tracked in a follow-up issue",
            commit_sha: null,
            filed_issue_number: 301, // joined from the replies result by comment identity
            filed_issue_url: `https://github.com/${REPO}/issues/301`,
            divisor_agents_used: ["divisor-adversary"],
            tier2_unavailable: true,
            conflict_flag: false,
          },
          {
            thread_id: "T13",
            reviewer: "dave",
            reviewer_role: "external",
            file: null,
            line: null,
            classification: "data-driven",
            tier: 2,
            evidence: ["the swallowed error is LOW"],
            recommendation: "author-decides",
            decision: "file",
            decision_reasoning: "tracked for the next milestone",
            commit_sha: null,
            filed_issue_number: null, // its issue failed: the nulls pass through
            filed_issue_url: null,
            divisor_agents_used: [],
            tier2_unavailable: false,
            conflict_flag: false,
          },
          {
            thread_id: "issue-14",
            reviewer: "carol",
            reviewer_role: "contributor",
            file: null,
            line: null,
            classification: "subjective",
            tier: 2,
            evidence: ["the naming preference"],
            recommendation: "author-decides",
            decision: "reply",
            decision_reasoning: null,
            commit_sha: null,
            filed_issue_number: null,
            filed_issue_url: null,
            divisor_agents_used: ["divisor-scribe", "divisor-guard"],
            tier2_unavailable: false,
            conflict_flag: true,
          },
        ],
        summary: {
          total_items: 4,
          accepted: 1,
          modified: 0,
          rejected: 0,
          asked: 0,
          filed: 2,
          replied: 1,
          tier1_count: 2,
          tier2_count: 2,
          divisor_agents_invoked: ["divisor-adversary", "divisor-architect", "divisor-guard", "divisor-scribe"],
        },
      },
    })
  })

  it("derives the summary counts from the items: every decision, both tiers, the sorted agent union", () => {
    const input = artifactInput({
      items: [
        triageItem({ comment_id: 21, thread_id: "T21", decision: "accept", divisor_agents_used: ["divisor-guard", "divisor-architect"] }),
        triageItem({ comment_id: 22, thread_id: "T22", decision: "modify", tier: 2, divisor_agents_used: ["divisor-testing", "divisor-guard"] }),
        triageItem({ comment_id: 23, thread_id: "T23", decision: "reject", divisor_agents_used: ["divisor-adversary"] }),
        triageItem({ comment_id: 24, thread_id: "T24", decision: "ask", tier: 2, divisor_agents_used: [] }),
        triageItem({ comment_id: 25, thread_id: "T25", decision: "file", recommendation: "author-decides", divisor_agents_used: ["divisor-architect", "divisor-adversary"] }),
        triageItem({ comment_id: 26, thread_id: "T26", decision: "reply", tier: 2, divisor_agents_used: ["divisor-scribe"] }),
      ],
    })
    expect(renderFeedbackTriageArtifact(input, 1, "2026-11-08T12:00:00.000Z").payload.summary).toEqual({
      total_items: 6,
      accepted: 1,
      modified: 1,
      rejected: 1,
      asked: 1,
      filed: 1,
      replied: 1,
      tier1_count: 3,
      tier2_count: 3,
      // The deduplicated union of every item's divisor_agents_used, sorted.
      divisor_agents_invoked: ["divisor-adversary", "divisor-architect", "divisor-guard", "divisor-scribe", "divisor-testing"],
    })
  })

  it("fails the input closed when an item's decision disagrees with its reply outcome", () => {
    const raw = rawArtifactInput({
      replies_result: { items: [replyOutcome({ decision: "reject" })] }, // the run recorded reject; the item says accept
    })
    const parsed = WriteFeedbackTriageArtifactInputSchema.safeParse(raw)
    expect(parsed.success).toBe(false)
    if (!parsed.success) {
      expect(parsed.error.issues.map((issue) => issue.message).join("; ")).toMatch(/decision mismatch for review:11/)
    }
  })
})

// ---------------------------------------------------------------------------
// write_feedback_triage_artifact — the write
// ---------------------------------------------------------------------------

/** Head SHA the dispatch-link tests freeze for PR 42. */
const HEAD_A = "a".repeat(40)
const HEAD_B = "b".repeat(40)

/** Write one dispatch artifact envelope into the scratch project's dispatch store. */
function writeDispatch(
  name: string,
  opts: { id: string; pr?: number; head?: string; command?: string; kind?: string; timestamp?: string },
): void {
  const dir = join(root, ".uf", "artifacts", "dispatch")
  mkdirSync(dir, { recursive: true })
  writeFileSync(
    join(dir, name),
    JSON.stringify({
      artifact_type: "review-dispatch",
      timestamp: opts.timestamp ?? "2026-11-08T10:00:00Z",
      context: { branch: "feature/name-the-timeout" },
      payload: {
        command: opts.command ?? "review-council",
        correlation_id: opts.id,
        input_context: { kind: opts.kind ?? "pr", pr_number: opts.pr ?? PR, head_sha: opts.head ?? HEAD_A },
      },
    }),
  )
}

const DISPATCH_1 = "11111111-1111-4111-8111-111111111111"
const DISPATCH_2 = "22222222-2222-4222-8222-222222222222"
const DISPATCH_3 = "33333333-3333-4333-8333-333333333333"

describe("findAnsweredDispatch", () => {
  it("returns undefined when there is no dispatch store", () => {
    expect(findAnsweredDispatch(root, PR, HEAD_A)).toBeUndefined()
  })

  it("picks the newest review-council PR dispatch for the PR at the head", () => {
    writeDispatch("old.json", { id: DISPATCH_1, timestamp: "2026-11-08T09:00:00Z" })
    writeDispatch("new.json", { id: DISPATCH_2, timestamp: "2026-11-08T10:00:00Z" })
    // Newer, but each differs in one way that disqualifies it.
    writeDispatch("other-head.json", { id: DISPATCH_3, head: HEAD_B, timestamp: "2026-11-08T11:00:00Z" })
    writeDispatch("other-pr.json", { id: DISPATCH_3, pr: 43, timestamp: "2026-11-08T11:00:00Z" })
    writeDispatch("tier2.json", { id: DISPATCH_3, command: "address-feedback", timestamp: "2026-11-08T11:00:00Z" })
    writeDispatch("x.failure.json", { id: DISPATCH_3, timestamp: "2026-11-08T11:00:00Z" })
    writeFileSync(join(root, ".uf", "artifacts", "dispatch", "broken.json"), "{")
    writeFileSync(join(root, ".uf", "artifacts", "dispatch", "notes.txt"), "not an artifact")
    expect(findAnsweredDispatch(root, PR, HEAD_A)).toBe(DISPATCH_2)
    expect(findAnsweredDispatch(root, PR, HEAD_B)).toBe(DISPATCH_3)
    expect(findAnsweredDispatch(root, 44, HEAD_A)).toBeUndefined()
  })

  it("breaks a timestamp tie by file name", () => {
    writeDispatch("a.json", { id: DISPATCH_1 })
    writeDispatch("b.json", { id: DISPATCH_2 })
    expect(findAnsweredDispatch(root, PR, HEAD_A)).toBe(DISPATCH_2)
  })

  it("skips an artifact it cannot read", () => {
    writeDispatch("good.json", { id: DISPATCH_1 })
    mkdirSync(join(root, ".uf", "artifacts", "dispatch", "dir.json"))
    expect(findAnsweredDispatch(root, PR, HEAD_A)).toBe(DISPATCH_1)
  })
})

describe("writeFeedbackTriageArtifact dispatch link", () => {
  function payloadOf(path: string): Record<string, unknown> {
    return (JSON.parse(readFileSync(path, "utf-8")) as { payload: Record<string, unknown> }).payload
  }

  it("records the head and the dispatch the store holds for it", () => {
    writeDispatch("d.json", { id: DISPATCH_1 })
    const data = writeFeedbackTriageArtifact(artifactInput({ head_sha: HEAD_A }), artifactDeps())
    const payload = payloadOf(data.path)
    expect(payload).toMatchObject({ dispatch_correlation_id: DISPATCH_1, head_sha: HEAD_A })
    expect(Object.keys(payload).slice(0, 6)).toEqual([
      "pr_number",
      "pr_url",
      "branch",
      "round",
      "dispatch_correlation_id",
      "head_sha",
    ])
  })

  it("records the head alone when no dispatch matches it", () => {
    writeDispatch("d.json", { id: DISPATCH_1, head: HEAD_B })
    const payload = payloadOf(writeFeedbackTriageArtifact(artifactInput({ head_sha: HEAD_A }), artifactDeps()).path)
    expect(payload.head_sha).toBe(HEAD_A)
    expect(payload).not.toHaveProperty("dispatch_correlation_id")
  })

  it("prefers the caller's dispatch id over the store", () => {
    writeDispatch("d.json", { id: DISPATCH_1 })
    const payload = payloadOf(
      writeFeedbackTriageArtifact(
        artifactInput({ head_sha: HEAD_A, dispatch_correlation_id: DISPATCH_2 }),
        artifactDeps(),
      ).path,
    )
    expect(payload.dispatch_correlation_id).toBe(DISPATCH_2)
  })

  it("leaves both fields out without a head or an id", () => {
    writeDispatch("d.json", { id: DISPATCH_1 })
    const payload = payloadOf(writeFeedbackTriageArtifact(artifactInput(), artifactDeps()).path)
    expect(payload).not.toHaveProperty("dispatch_correlation_id")
    expect(payload).not.toHaveProperty("head_sha")
  })

  it("rejects a short head and a non-uuid dispatch id", () => {
    expect(WriteFeedbackTriageArtifactInputSchema.safeParse(rawArtifactInput({ head_sha: "abc1234" })).success).toBe(false)
    expect(
      WriteFeedbackTriageArtifactInputSchema.safeParse(rawArtifactInput({ dispatch_correlation_id: "not-a-uuid" })).success,
    ).toBe(false)
  })
})

describe("writeFeedbackTriageArtifact", () => {
  it("writes the round-1 artifact 0o600 under a 0o700 directory with no temp residue", () => {
    const data = writeFeedbackTriageArtifact(artifactInput(), artifactDeps())

    expect(data).toMatchObject({ pr_number: PR, round: 1, progress_cleared: false, warnings: [] })
    expect(data.path).toBe(feedbackTriageArtifactPath(root, PR, 1))
    expect(data.bytes).toBe(statSync(data.path).size)
    expect(statSync(data.path).mode & 0o777).toBe(0o600)
    expect(statSync(dirname(data.path)).mode & 0o777).toBe(0o700)
    // The rename completed: the directory holds exactly the artifact, no temp file.
    expect(readdirSync(dirname(data.path))).toEqual(["pr-42-round-1.json"])

    const document = JSON.parse(readFileSync(data.path, "utf-8")) as { timestamp: string; payload: { summary: unknown } }
    expect(document.timestamp).toBe("2026-11-08T12:00:00.000Z") // the injectable clock, not the wall clock
    expect(data.counts).toEqual(document.payload.summary) // the returned counts are the rendered ones
    expect(data.summary).toBe(
      `Wrote feedback-triage round 1 for PR 42: 1 items (1 accepted, 0 modified, 0 rejected, 0 asked, 0 filed, 0 replied) to ${data.path}.`,
    )
  })

  it("stamps the envelope from the injected clock, not the wall clock", () => {
    const data = writeFeedbackTriageArtifact(artifactInput(), {
      gh: fakeGh([]).gh,
      cwd: root,
      now: () => new Date("2027-03-04T05:06:07.000Z"),
    })
    const document = JSON.parse(readFileSync(data.path, "utf-8")) as { timestamp: string }
    expect(document.timestamp).toBe("2027-03-04T05:06:07.000Z")
  })

  it("writes a valid artifact without a replies result (the Section 4.5 'No — skip posting' path)", () => {
    const data = writeFeedbackTriageArtifact(
      artifactInput({
        items: [triageItem({ comment_id: 12, thread_id: "T12", decision: "file", recommendation: "author-decides" })],
      }),
      artifactDeps(),
    )
    expect(data.round).toBe(1)
    const document = JSON.parse(readFileSync(data.path, "utf-8")) as { payload: { items: Array<Record<string, unknown>> } }
    expect(document.payload.items[0]).toMatchObject({ decision: "file", filed_issue_number: null, filed_issue_url: null })
  })

  it("writes nothing when the rendered payload fails the 1.2.0 mirror", () => {
    const parsed = artifactInput()
    // The input schema and the payload mirror are maintained separately
    // (the mirror is pinned to the JSON Schema through the checked-in
    // samples), so drift between them is the failure this gate exists for.
    // Simulate the drifted field the way drift would deliver it: a value
    // past the compile-time type, cast to keep the test compiling.
    const drifted = {
      ...parsed,
      items: [{ ...parsed.items[0], reviewer_role: "superuser" }],
    } as unknown as WriteFeedbackTriageArtifactInput
    const err = operationError(() => writeFeedbackTriageArtifact(drifted, artifactDeps()))
    expect(err.code).toBe("invalid_input")
    expect(err.message).toMatch(/failed 1\.2\.0 validation/)
    expect(existsSync(join(root, ".uf"))).toBe(false) // failed before any directory or file was created
  })

  it("writes through an overlay-style .uf symlink into the checkout's own overlay root", () => {
    // FTA-FR-004: overlay checkouts link `.uf` at the checkout's own
    // overlay root (<parent-of-checkout>/.uf/<checkout-name>), derived
    // from the checkout layout — never from the link's own target. The
    // write must succeed and the artifact must land at its resolved
    // location under that allowed root.
    const overlay = createOverlayRoot()
    symlinkSync(overlay, join(root, ".uf"))
    const data = writeFeedbackTriageArtifact(artifactInput(), artifactDeps())
    expect(data.round).toBe(1)
    expect(data.path).toBe(feedbackTriageArtifactPath(root, PR, 1)) // the lexical path, through the link
    const resolved = join(overlay, "artifacts", "feedback-triage", "pr-42-round-1.json")
    expect(realpathSync(data.path)).toBe(resolved) // durable at its resolved location under the allowed root
    expect(readdirSync(dirname(resolved))).toEqual(["pr-42-round-1.json"]) // no temp residue under the overlay root
    const document = JSON.parse(readFileSync(data.path, "utf-8")) as { payload: { round: number } }
    expect(document.payload.round).toBe(1)
  })

  it("writes through a .uf symlink whose realpath stays inside the repository root", () => {
    // The other half of FTA-FR-004's acceptance rule: a symlinked
    // component contained by the repository root itself is accepted.
    // This is the in-repo shape (join(root, "outside")) the old blanket
    // refusal rejected — the reason the refusal tests below now target
    // directories outside both allowed roots.
    const target = join(root, "linked-uf")
    mkdirSync(target)
    symlinkSync(target, join(root, ".uf"))
    const data = writeFeedbackTriageArtifact(artifactInput(), artifactDeps())
    expect(data.round).toBe(1)
    const resolved = join(realpathSync(target), "artifacts", "feedback-triage", "pr-42-round-1.json")
    expect(realpathSync(data.path)).toBe(resolved) // the artifact is at its resolved location under the repo root
    expect(readdirSync(dirname(resolved))).toEqual(["pr-42-round-1.json"])
  })

  it("refuses a symlinked artifact directory pointing outside both roots, writing nothing", () => {
    // The walk covers the artifact root directory itself (FTA-FR-004,
    // design D2), so a symlinked `.uf/artifacts/feedback-triage` whose
    // realpath escapes both the repo root and the checkout's overlay
    // root is refused by the parent walk before mkdir can follow it.
    mkdirSync(dirname(artifactDir()), { recursive: true })
    const outside = outsideRootsDir("elsewhere")
    symlinkSync(outside, artifactDir())
    const err = operationError(() => writeFeedbackTriageArtifact(artifactInput(), artifactDeps()))
    expect(err.code).toBe("artifact_error")
    expect(err.message).toMatch(
      /refusing to write through the symlinked parent .*\/\.uf\/artifacts\/feedback-triage of \.uf\/artifacts\/feedback-triage/,
    )
    expect(readdirSync(outside)).toEqual([]) // nothing was written through the link
  })

  it("refuses a symlinked .uf parent pointing outside both roots when the linked path lacks the artifact directory, writing nothing", () => {
    // The pre-fix gap: lstat on the resolved artifact root returned
    // ENOENT through the link, the leaf check swallowed it, and the
    // recursive mkdir followed `.uf` out of the repository. The target
    // must now live outside both allowed roots — the repo root and the
    // checkout's overlay root — because FTA-FR-004 accepts a symlink
    // whose realpath stays inside either one.
    const outside = outsideRootsDir("outside")
    symlinkSync(outside, join(root, ".uf"))
    const err = operationError(() => writeFeedbackTriageArtifact(artifactInput(), artifactDeps()))
    expect(err.code).toBe("artifact_error")
    expect(err.message).toMatch(/refusing to write through the symlinked parent .*\/\.uf of \.uf\/artifacts\/feedback-triage/)
    expect(readdirSync(outside)).toEqual([]) // mkdir never followed the link
  })

  it("refuses a symlinked .uf parent pointing outside both roots that already holds the artifact directory, writing nothing", () => {
    // The stealth variant of the same gap: lstat on the resolved
    // artifact root follows the `.uf` link and stats the leaf, so a
    // target that already contains artifacts/feedback-triage passed
    // the leaf-only checks and the write escaped the repository.
    const outside = outsideRootsDir("outside")
    mkdirSync(join(outside, "artifacts", "feedback-triage"), { recursive: true })
    symlinkSync(outside, join(root, ".uf"))
    const err = operationError(() => writeFeedbackTriageArtifact(artifactInput(), artifactDeps()))
    expect(err.code).toBe("artifact_error")
    expect(err.message).toMatch(/refusing to write through the symlinked parent .*\/\.uf of \.uf\/artifacts\/feedback-triage/)
    expect(readdirSync(join(outside, "artifacts", "feedback-triage"))).toEqual([]) // nothing written through the link
  })

  it("refuses a symlinked .uf/artifacts parent pointing outside both roots, writing nothing", () => {
    mkdirSync(join(root, ".uf"))
    const outside = outsideRootsDir("outside")
    symlinkSync(outside, join(root, ".uf", "artifacts"))
    const err = operationError(() => writeFeedbackTriageArtifact(artifactInput(), artifactDeps()))
    expect(err.code).toBe("artifact_error")
    expect(err.message).toMatch(
      /refusing to write through the symlinked parent .*\/\.uf\/artifacts of \.uf\/artifacts\/feedback-triage/,
    )
    expect(readdirSync(outside)).toEqual([]) // the feedback-triage directory was never created through the link
  })

  it("refuses a .uf symlink to an overlay sibling of the checkout's own overlay root, writing nothing", () => {
    // Boundary-aware containment (FTA-FR-004, design D1): the sibling
    // `<parent>/.uf/<checkout-name>-evil` shares the overlay area but
    // is not the checkout's own overlay root. A plain prefix match
    // would accept it, so the boundary check — equality, or the root
    // followed by a path separator — must refuse it even while the
    // checkout's real overlay root exists and is allowed.
    const overlay = createOverlayRoot()
    const evil = `${overlay}-evil`
    mkdirSync(evil)
    outsideRoots.push(evil)
    symlinkSync(evil, join(root, ".uf"))
    const err = operationError(() => writeFeedbackTriageArtifact(artifactInput(), artifactDeps()))
    expect(err.code).toBe("artifact_error")
    expect(err.message).toMatch(/refusing to write through the symlinked parent .*\/\.uf of \.uf\/artifacts\/feedback-triage/)
    expect(readdirSync(evil)).toEqual([]) // nothing was written through the link
  })

  it("fails closed on a dangling .uf symlink, writing nothing", () => {
    // FTA-FR-004: a symlinked component whose realpath cannot be
    // resolved cannot prove containment, so the write fails closed
    // with artifact_error instead of following the link.
    symlinkSync(join(root, "gone"), join(root, ".uf")) // the target never exists
    const err = operationError(() => writeFeedbackTriageArtifact(artifactInput(), artifactDeps()))
    expect(err.code).toBe("artifact_error")
    expect(err.message).toMatch(/refusing to write through the symlinked parent .*\/\.uf of \.uf\/artifacts\/feedback-triage/)
    expect(existsSync(join(root, "gone"))).toBe(false) // no target was created behind the dangling link
  })

  it("separates same-millisecond temp files with a high-entropy suffix, not pid and the clock alone", () => {
    // Two writes for the same round in one process at the same
    // frozen millisecond share the final path, the pid, and
    // Date.now() — pid plus the timestamp alone collide on one temp
    // path (a same-millisecond retry would clobber the first
    // write's temp before its rename). Deleting the artifact
    // between the writes forces the retry onto the same round and
    // final path; the passthrough renameSync spy observes the temp
    // path each write chose.
    const nowSpy = vi.spyOn(Date, "now").mockReturnValue(1_700_000_000_000)
    const renameSpy = vi.mocked(renameSync)
    renameSpy.mockClear()
    try {
      const first = writeFeedbackTriageArtifact(artifactInput(), artifactDeps())
      expect(first.round).toBe(1)
      rmSync(first.path) // the retry targets the same round again
      const retry = writeFeedbackTriageArtifact(artifactInput(), artifactDeps())
      expect(retry.round).toBe(1)
      expect(retry.path).toBe(first.path)
      const temps = renameSpy.mock.calls
        .filter((call) => String(call[1]) === first.path)
        .map((call) => String(call[0]))
      expect(temps).toHaveLength(2)
      expect(temps[0]).not.toBe(temps[1])
      expect(temps[0]).toMatch(/\.tmp$/)
    } finally {
      nowSpy.mockRestore()
      renameSpy.mockClear()
    }
  })

  it("fails closed when the next round exceeds the safe-integer range, writing nothing", () => {
    // The scan's \d+ is unbounded, but the 1.1.0 mirror caps rounds at
    // MAX_SAFE_INTEGER (zod's .int() range), so a directory seeded with a
    // maximal round file makes every later write fail as invalid_input
    // instead of rendering a float-corrupted round. This boundary is also
    // why the write path is always a fresh plain-digit name the scan
    // already counted past: an entry planted at that name would have
    // raised the scan's max, so the artifact-path symlink guard inside the
    // write is defense-in-depth against a post-scan race, not a reachable
    // state — the directory refusal above is the behavioral pin for the
    // lstat gate.
    mkdirSync(artifactDir(), { recursive: true })
    writeFileSync(join(artifactDir(), "pr-42-round-9007199254740991.json"), "{}\n")
    const err = operationError(() => writeFeedbackTriageArtifact(artifactInput(), artifactDeps()))
    expect(err.code).toBe("invalid_input")
    expect(err.message).toMatch(/failed 1\.2\.0 validation/)
    expect(err.message).toMatch(/round/)
    expect(readdirSync(artifactDir())).toEqual(["pr-42-round-9007199254740991.json"]) // nothing written, not even a temp file
  })

  it("clears the progress state after the artifact is durable", () => {
    const observed: boolean[] = []
    const data = writeFeedbackTriageArtifact(
      artifactInput(),
      artifactDeps(() => {
        observed.push(existsSync(feedbackTriageArtifactPath(root, PR, 1)))
      }),
    )
    expect(observed).toEqual([true]) // the clear ran once, after the write
    expect(data.progress_cleared).toBe(true)
    expect(data.warnings).toEqual([])
  })

  it("reports a failed progress clear as a warning on a durable artifact", () => {
    const data = writeFeedbackTriageArtifact(
      artifactInput(),
      artifactDeps(() => {
        throw new Error("branch key unavailable")
      }),
    )
    expect(data.progress_cleared).toBe(false)
    expect(data.warnings).toEqual(["could not clear the uf.address-feedback progress state: branch key unavailable"])
    expect(existsSync(feedbackTriageArtifactPath(root, PR, 1))).toBe(true) // the artifact is already durable
  })
})

// ---------------------------------------------------------------------------
// FeedbackTriagePayloadSchema — the 1.1.0 mirror pinned to the schema samples
// ---------------------------------------------------------------------------

/** Repository-root feedback-triage sample registry (test files live two levels deeper). */
const TRIAGE_SAMPLES_ROOT = fileURLToPath(new URL("../../schemas/feedback-triage/samples/", import.meta.url))

/**
 * Every checked-in sample, sorted for deterministic runs: the 1.0.0-era root
 * fixtures plus the v1.1.0 directory, with the directory kept in the name so
 * a failure names the exact file. The `v1.1.0` directory entry itself is not
 * `.json`, so the root scan drops it.
 */
const TRIAGE_SAMPLES: readonly string[] = [
  ...readdirSync(TRIAGE_SAMPLES_ROOT).filter((name) => name.endsWith(".json")),
  ...["v1.1.0", "v1.2.0"].flatMap((dir) =>
    readdirSync(join(TRIAGE_SAMPLES_ROOT, dir))
      .filter((name) => name.endsWith(".json"))
      .map((name) => `${dir}/${name}`),
  ),
].sort()

/**
 * Whether the mirror must reject a sample, from the registry's naming
 * convention — the same one the Go fixtures test in internal/schemas
 * enforces: `invalid-*` documents a rejection, every other `.json` fixture
 * documents a pass. The check reads the base name because v1.1.0 samples
 * carry their directory prefix in the discovered name.
 */
function mustReject(name: string): boolean {
  return basename(name).startsWith("invalid-")
}

/** Parse one checked-in sample as JSON. */
function readTriageSample(name: string): unknown {
  return JSON.parse(readFileSync(join(TRIAGE_SAMPLES_ROOT, name), "utf-8")) as unknown
}

/** The mirror's verdict on one sample, with the issue list for failure messages. */
function mirrorVerdict(name: string): { valid: boolean; error: string | null } {
  const result = FeedbackTriagePayloadSchema.safeParse(readTriageSample(name))
  return {
    valid: result.success,
    error: result.success
      ? null
      : result.error.issues.map((issue) => `${issue.path.join(".")}: ${issue.message}`).join("; "),
  }
}

describe("FeedbackTriagePayloadSchema (the 1.2.0 mirror, pinned to the checked-in samples)", () => {
  it("discovers the checked-in samples: both directories, both families", () => {
    // The pin cannot go vacuous: the two fixtures design D4 names are
    // present, and each directory carries invalid-* fixtures to reject.
    expect(TRIAGE_SAMPLES).toContain("sample-feedback-triage.json") // the 1.0.0 sample
    expect(TRIAGE_SAMPLES).toContain("v1.1.0/sample-feedback-triage.json")
    expect(TRIAGE_SAMPLES).toContain("v1.2.0/sample-feedback-triage.json")
    expect(TRIAGE_SAMPLES.filter((name) => mustReject(name) && name.startsWith("v1.2.0/")).length).toBeGreaterThan(0)
    const rootInvalid = TRIAGE_SAMPLES.filter((name) => mustReject(name) && !name.includes("/"))
    const v110Invalid = TRIAGE_SAMPLES.filter((name) => mustReject(name) && name.includes("/"))
    expect(rootInvalid.length, "samples/ carries invalid-* fixtures").toBeGreaterThan(0)
    expect(v110Invalid.length, "samples/v1.1.0/ carries invalid-* fixtures").toBeGreaterThan(0)
  })

  it("accepts the valid samples: the 1.2.0, 1.1.0 and 1.0.0 samples", () => {
    // 1.1.0 is a strict superset of 1.0.0, so the 1.0.0 sample — which omits
    // filed_issue_number/filed_issue_url and the filed/replied counts — must
    // pass the 1.1.0 mirror: the same minor-version compatibility the Go CI
    // test pins on the JSON Schema side.
    for (const name of TRIAGE_SAMPLES.filter((name) => !mustReject(name))) {
      const verdict = mirrorVerdict(name)
      expect(verdict.valid, `${name}: ${verdict.error}`).toBe(true)
    }
  })

  it("rejects the invalid-* samples under samples/ and samples/v1.1.0/", () => {
    for (const name of TRIAGE_SAMPLES.filter(mustReject)) {
      const verdict = mirrorVerdict(name)
      expect(verdict.valid, `${name}: expected the 1.2.0 mirror to reject it`).toBe(false)
    }
  })
})

// ---------------------------------------------------------------------------
// Tool boundary (envelopes)
// ---------------------------------------------------------------------------

/** Execute a registered tool and parse its output. */
async function run(toolDef: unknown, args: Record<string, unknown>): Promise<Record<string, unknown>> {
  const result = await (
    toolDef as { execute: (args: Record<string, unknown>, ctx: unknown) => Promise<{ output: string }> }
  ).execute(args, {})
  return JSON.parse(result.output) as Record<string, unknown>
}

describe("tool envelopes", () => {
  it("exposes the validation schema shapes as the tool args (input-schema parity)", () => {
    const post = createPostFeedbackRepliesTool(deps(fakeGh([]).gh)) as unknown as { args: z.ZodRawShape }
    const file = createFileFeedbackIssueTool(deps(fakeGh([]).gh)) as unknown as { args: z.ZodRawShape }
    const issueComment = createPostIssueCommentTool(deps(fakeGh([]).gh)) as unknown as { args: z.ZodRawShape }
    const childIssue = createCreateChildIssueTool(deps(fakeGh([]).gh)) as unknown as { args: z.ZodRawShape }
    // DE-007 registration-surface layer: the write tool's args are pinned to
    // its input schema so the model-facing parameter surface cannot drift
    // from the shape the execute path validates.
    const artifact = createWriteFeedbackTriageArtifactTool(artifactDeps()) as unknown as { args: z.ZodRawShape }
    expect(Object.keys(post.args).sort()).toEqual(Object.keys(PostFeedbackRepliesInputSchema.shape).sort())
    expect(Object.keys(post.args).sort()).toEqual(["items", "pr_number", "repo", "resolve_threads"])
    expect(Object.keys(file.args).sort()).toEqual(["body", "comment_id", "comment_kind", "finding", "pr_number", "repo", "title"])
    expect(Object.keys(issueComment.args).sort()).toEqual(Object.keys(PostIssueCommentInputSchema.shape).sort())
    expect(Object.keys(issueComment.args).sort()).toEqual(["body", "issue_number", "repo"])
    expect(Object.keys(childIssue.args).sort()).toEqual(Object.keys(CreateChildIssueInputSchema.shape).sort())
    expect(Object.keys(childIssue.args).sort()).toEqual(["body", "repo", "title"])
    expect(Object.keys(artifact.args).sort()).toEqual(Object.keys(WriteFeedbackTriageArtifactInputSchema.shape).sort())
    expect(Object.keys(artifact.args).sort()).toEqual([
      "backlog_item_id",
      "branch",
      "commit",
      "dispatch_correlation_id",
      "head_sha",
      "items",
      "pr_number",
      "pr_url",
      "replies_result",
    ])
    expect(post.args.resolve_threads?.safeParse(undefined).success).toBe(false)
    expect(post.args.repo?.safeParse(undefined).success).toBe(true)
    expect(artifact.args.replies_result?.safeParse(undefined).success).toBe(true) // optional: the 4.5 skip path
  })

  it("returns invalid_input with the fetch-tool error contract", async () => {
    const result = await run(createPostFeedbackRepliesTool(deps(fakeGh([]).gh)), { pr_number: 1, items: [] })
    expect(result).toMatchObject({ status: "error", error: true, code: "invalid_input", retryable: false })
    expect(String(result.message)).toMatch(/resolve_threads/)
    const fileResult = await run(createFileFeedbackIssueTool(deps(fakeGh([]).gh)), { pr_number: 1 })
    expect(fileResult).toMatchObject({ status: "error", error: true, code: "invalid_input" })
  })

  it("returns the operation error code and retryability", async () => {
    const { gh } = fakeGh([{ match: isIssueCreate, responses: [{ error: ghError("API rate limit exceeded") }] }])
    const result = await run(createFileFeedbackIssueTool(deps(gh)), {
      pr_number: PR,
      repo: REPO,
      comment_kind: "issue",
      comment_id: 1,
      title: "t",
      body: "b",
    })
    expect(result).toMatchObject({ status: "error", error: true, code: "rate_limited", retryable: true })

    const path = feedbackStatePath(root, PR)
    mkdirSync(dirname(path), { recursive: true })
    writeFileSync(path, "{bad")
    const stateResult = await run(createPostFeedbackRepliesTool(deps(fakeGh([]).gh)), {
      pr_number: PR,
      repo: REPO,
      resolve_threads: false,
      items: [{ comment_kind: "issue", comment_id: 1, decision: "ask", body: "?" }],
    })
    expect(stateResult).toMatchObject({ status: "error", error: true, code: "state_error" })
  })

  it("maps unexpected throws to internal_error", async () => {
    const result = await run(
      createPostFeedbackRepliesTool({
        gh: fakeGh([]).gh,
        get cwd(): string {
          throw new Error("boom")
        },
      } as FeedbackReplyDeps),
      { pr_number: PR, repo: REPO, resolve_threads: false, items: [{ comment_kind: "issue", comment_id: 1, decision: "ask", body: "?" }] },
    )
    expect(result).toMatchObject({ status: "error", error: true, code: "internal_error", message: "boom" })
  })

  it("returns the documented success shapes", async () => {
    const { gh } = fakeGh([
      { match: isIssueCreate, responses: ["https://github.com/acme/widgets/issues/600\n"] },
      { match: isPost("repos/acme/widgets/issues/42/comments"), responses: [postedComment(3)] },
    ])
    const filed = (await run(createFileFeedbackIssueTool(deps(gh)), {
      pr_number: PR,
      repo: REPO,
      comment_kind: "issue",
      comment_id: 2,
      title: "t",
      body: "b",
    })) as { status: string; data: FileFeedbackIssueData }
    expect(filed.status).toBe("ok")
    expect(Object.keys(filed.data).sort()).toEqual([
      "attempts",
      "deduplicated",
      "issue_number",
      "issue_url",
      "key",
      "pr_number",
      "repo",
    ])
    const posted = (await run(createPostFeedbackRepliesTool(deps(gh)), {
      pr_number: PR,
      repo: REPO,
      resolve_threads: false,
      items: [{ comment_kind: "issue", comment_id: 3, decision: "reply", body: "Noted." }],
    })) as { status: string; data: PostFeedbackRepliesData }
    expect(posted.status).toBe("ok")
    expect(Object.keys(posted.data).sort()).toEqual([
      "checkpoint_recorded",
      "complete",
      "counts",
      "items",
      "pr_number",
      "repo",
      "summary",
      "warnings",
    ])
  })

  it("returns the write_feedback_triage_artifact success, invalid_input, and artifact_error envelopes", async () => {
    // Schema failures and the decision cross-check both fail closed before
    // anything is written.
    const invalid = await run(createWriteFeedbackTriageArtifactTool(artifactDeps()), rawArtifactInput({ commit: "not-a-sha" }))
    expect(invalid).toMatchObject({ status: "error", error: true, code: "invalid_input", retryable: false })
    expect(String(invalid.message)).toMatch(/commit/)

    const duplicate = await run(
      createWriteFeedbackTriageArtifactTool(artifactDeps()),
      rawArtifactInput({ items: [triageItem(), triageItem()] }),
    )
    expect(duplicate).toMatchObject({ status: "error", error: true, code: "invalid_input" })

    const mismatch = await run(
      createWriteFeedbackTriageArtifactTool(artifactDeps()),
      rawArtifactInput({ replies_result: { items: [replyOutcome({ decision: "reject" })] } }),
    )
    expect(mismatch).toMatchObject({ status: "error", error: true, code: "invalid_input" })
    expect(String(mismatch.message)).toMatch(/decision mismatch for review:11/)
    expect(existsSync(join(root, ".uf"))).toBe(false)

    const ok = (await run(createWriteFeedbackTriageArtifactTool(artifactDeps()), rawArtifactInput())) as {
      status: string
      data: WriteFeedbackTriageArtifactData
    }
    expect(ok.status).toBe("ok")
    expect(Object.keys(ok.data).sort()).toEqual([
      "bytes",
      "counts",
      "path",
      "pr_number",
      "progress_cleared",
      "round",
      "summary",
      "warnings",
    ])
    expect(ok.data.progress_cleared).toBe(false) // no clearProgress hook is wired

    // A round-scan read failure surfaces as artifact_error.
    rmSync(join(root, ".uf"), { recursive: true, force: true })
    mkdirSync(join(root, ".uf", "artifacts"), { recursive: true })
    writeFileSync(join(root, ".uf", "artifacts", "feedback-triage"), "a file where the directory should be")
    const scan = await run(createWriteFeedbackTriageArtifactTool(artifactDeps()), rawArtifactInput())
    expect(scan).toMatchObject({ status: "error", error: true, code: "artifact_error", retryable: false })
  })

  // DE-007 round-trip layer: the artifact the tool writes reads back from
  // disk, validates under the same 1.2.0 zod mirror and JSON Schema sample
  // set the checked-in fixtures pin, and a second call derives the next
  // round from the on-disk scan.
  it("write_feedback_triage_artifact round-trip: the written artifact validates under the 1.2.0 mirror and the sample set, reads back from disk, and the next call derives round 2", async () => {
    const cleared: string[] = []
    const write = createWriteFeedbackTriageArtifactTool(artifactDeps(() => cleared.push("cleared")))
    const input = rawArtifactInput({
      head_sha: HEAD_A,
      dispatch_correlation_id: DISPATCH_1,
      items: [
        triageItem(),
        triageItem({
          comment_id: 12,
          thread_id: "T12",
          reviewer: "bob",
          reviewer_role: "contributor",
          file: "lib/timeout.ts",
          line: 7,
          classification: "subjective",
          tier: 2,
          evidence: ["the retry gap predates this PR"],
          recommendation: "author-decides",
          decision: "file",
          decision_reasoning: "filed as a follow-up issue",
          divisor_agents_used: ["divisor-adversary", "divisor-guard"],
        }),
      ],
      replies_result: {
        items: [
          replyOutcome(),
          replyOutcome({
            key: "review:12",
            comment_id: 12,
            decision: "file",
            issue: "filed",
            issue_number: 301,
            issue_url: `https://github.com/${REPO}/issues/301`,
          }),
        ],
      },
    })

    const first = (await run(write, input)) as { status: string; data: WriteFeedbackTriageArtifactData }
    expect(first.status).toBe("ok")
    expect(first.data.round).toBe(1)
    expect(first.data.path).toBe(feedbackTriageArtifactPath(root, PR, 1))
    expect(first.data.counts).toMatchObject({ total_items: 2, accepted: 1, filed: 1, tier2_count: 1 })
    expect(cleared).toEqual(["cleared"])

    // Write→read: the artifact reads back from disk as the rendered envelope.
    const written = JSON.parse(readFileSync(first.data.path, "utf8")) as {
      hero: string
      artifact_type: string
      schema_version: string
      payload: Record<string, unknown>
    }
    expect(written.hero).toBe("cobalt-crush")
    expect(written.artifact_type).toBe("feedback-triage")
    expect(written.schema_version).toBe("1.2.0")

    // The payload validates under the zod mirror (the same safeParse the
    // write gate runs), and its key structure — payload, item, and summary —
    // equals the valid v1.2.0 sample's, the fixture set the Go CI test pins
    // to schemas/feedback-triage/v1.2.0.schema.json.
    expect(FeedbackTriagePayloadSchema.safeParse(written.payload).success).toBe(true)
    const sample = readTriageSample("v1.2.0/sample-feedback-triage.json") as {
      items: Array<Record<string, unknown>>
      summary: Record<string, unknown>
    }
    expect(Object.keys(written.payload).sort()).toEqual([
      "branch",
      "dispatch_correlation_id",
      "head_sha",
      "items",
      "pr_number",
      "pr_url",
      "round",
      "summary",
    ])
    expect(Object.keys(written.payload).sort()).toEqual(Object.keys(sample).sort())
    const writtenItems = written.payload.items as Array<Record<string, unknown>>
    expect(Object.keys(writtenItems[0]).sort()).toEqual(Object.keys(sample.items[0]).sort())
    expect(Object.keys(written.payload.summary as Record<string, unknown>).sort()).toEqual(
      Object.keys(sample.summary).sort(),
    )
    // The FILE item carries its joined issue; the identity fields are stripped.
    expect(writtenItems[1]).toMatchObject({ filed_issue_number: 301, decision: "file" })
    expect(writtenItems[0]).not.toHaveProperty("comment_kind")
    expect(writtenItems[0]).not.toHaveProperty("comment_id")

    // A second call derives the next round from the on-disk artifact, and
    // both rounds stay readable side by side (gaps and history preserved).
    const second = (await run(write, input)) as { status: string; data: WriteFeedbackTriageArtifactData }
    expect(second.status).toBe("ok")
    expect(second.data.round).toBe(2)
    expect(second.data.path).toBe(feedbackTriageArtifactPath(root, PR, 2))
    expect(second.data.counts).toEqual(first.data.counts)
    expect(cleared).toEqual(["cleared", "cleared"])
    expect(existsSync(feedbackTriageArtifactPath(root, PR, 1))).toBe(true)
    expect(existsSync(feedbackTriageArtifactPath(root, PR, 2))).toBe(true)
  })
})

// ---------------------------------------------------------------------------
// Default executor
// ---------------------------------------------------------------------------

describe("defaultFeedbackGhExec", () => {
  it("runs gh with an argument array, the repository cwd, and a timeout", () => {
    vi.mocked(execFileSync).mockReturnValue("out" as never)
    expect(defaultFeedbackGhExec(["api", "x"], "/repo")).toBe("out")
    expect(vi.mocked(execFileSync)).toHaveBeenCalledWith("gh", ["api", "x"], {
      cwd: "/repo",
      encoding: "utf-8",
      stdio: ["pipe", "pipe", "pipe"],
      timeout: 30_000,
    })
  })
})
