import { describe, expect, it } from "vitest"

import {
  GRAPHQL_THREAD_ID_RE,
  MAX_REVIEW_PAGES,
  MAX_THREAD_PAGES,
  RESOLVE_THREAD_MUTATION,
  REST_NUMERIC_ID_RE,
  REVIEW_THREADS_QUERY,
  REVIEW_THREADS_WITH_AUTHOR_QUERY,
  approvalAfterReply,
  canResolveThread,
  fetchAuthenticatedLogin,
  fetchPrHeadSha,
  fetchPrReviews,
  fetchReviewThreadsWithAuthor,
  fetchUnresolvedThreadCount,
  findBackstopCandidates,
  headContainsCommit,
  isNoOpResolveError,
  resolveAcceptedThreads,
  resolveReviewThread,
  unresolvedCount,
  validateGraphQLThreadId,
  validateRestId,
  type ReviewRecord,
  type ReviewThreadsDeps,
  type ReviewThreadsGhExec,
} from "../lib/review-threads.js"
import {
  createFetchUnresolvedThreadCountTool,
  createFindBackstopCandidatesTool,
  createResolveAcceptedReviewThreadsTool,
  createResolveReviewThreadTool,
} from "../plugins/uf-workflow/index.js"

// ---------------------------------------------------------------------------
// Fake gh executor (same pattern as feedback-replies.test.ts, without the
// temp-file handling the reply-posting paths need)
// ---------------------------------------------------------------------------

/** A scripted gh response: stdout text, or an error to throw. */
type GhResponse = string | { readonly error: unknown }

/** A route matches one gh invocation and yields its next scripted response. */
interface GhRoute {
  readonly match: (args: string[]) => boolean
  readonly responses: GhResponse[]
}

/**
 * Fake gh executor. Routes are tried in order; each match consumes the
 * route's next response (the last response repeats).
 */
function fakeGh(routes: GhRoute[]): { gh: ReviewThreadsGhExec; calls: string[][] } {
  const calls: string[][] = []
  const gh: ReviewThreadsGhExec = (args, _cwd) => {
    calls.push([...args])
    const route = routes.find((candidate) => candidate.match(args))
    if (route === undefined) throw new Error(`unexpected gh call: ${args.join(" ")}`)
    const response = route.responses.length > 1 ? route.responses.shift() : route.responses[0]
    if (response === undefined) throw new Error("route has no responses")
    if (typeof response === "object") throw response.error
    return response
  }
  return { gh, calls }
}

/** A gh failure shaped like execFileSync's thrown error. */
function ghError(stderr: string): Error {
  return Object.assign(new Error("Command failed: gh"), { stderr, status: 1 })
}

const REPO = "acme/widgets"
const PR = 42
const HEAD_SHA = "1111111111111111111111111111111111111111"
const REVIEW_COMMIT = "2222222222222222222222222222222222222222"

function depsFor(gh: ReviewThreadsGhExec): ReviewThreadsDeps {
  return { gh, cwd: "/tmp/uf-review-threads-test" }
}

/** Route helpers. */
const isUserApi = (args: string[]): boolean => args[0] === "api" && args[1] === "user"
const isPrView = (args: string[]): boolean => args[0] === "api" && args[1] === `repos/${REPO}/pulls/${PR}`
const isThreadsWithAuthorQuery = (args: string[]): boolean =>
  args[0] === "api" && args[1] === "graphql" && args.includes(`query=${REVIEW_THREADS_WITH_AUTHOR_QUERY}`)
const isCountQuery = (args: string[]): boolean =>
  args[0] === "api" && args[1] === "graphql" && args.includes(`query=${REVIEW_THREADS_QUERY}`)
const isResolveMutation = (args: string[]): boolean =>
  args[0] === "api" && args[1] === "graphql" && args.includes(`query=${RESOLVE_THREAD_MUTATION}`)
const isReviewsPage = (page: number) => (args: string[]): boolean =>
  args[0] === "api" && args[1] === `repos/${REPO}/pulls/${PR}/reviews?per_page=100&page=${page}`
const isCompare = (args: string[]): boolean =>
  args[0] === "api" && typeof args[1] === "string" && args[1].startsWith(`repos/${REPO}/compare/`)

/** One reviewThreads-with-author page. */
function threadsWithAuthorPage(
  nodes: Array<{
    id: string
    isResolved?: boolean
    authorLogin?: string | null
    comments: number[]
  }>,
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
              // PullRequestReviewThread exposes no `author` field (issue
              // #1575): the query selects the owner inside the comments
              // connection, so the stub puts it on every comment node.
              comments: {
                nodes: node.comments.map((databaseId) => ({
                  databaseId,
                  author: node.authorLogin === null ? null : { login: node.authorLogin ?? "uf-review-bot" },
                })),
              },
            })),
          },
        },
      },
    },
  })
}

/** One count-only reviewThreads page. */
function countPage(resolved: boolean[], next: string | null = null): string {
  return JSON.stringify({
    data: {
      repository: {
        pullRequest: {
          reviewThreads: {
            pageInfo: { hasNextPage: next !== null, endCursor: next },
            nodes: resolved.map((isResolved) => ({ isResolved })),
          },
        },
      },
    },
  })
}

/** A successful resolveReviewThread mutation response. */
function resolvedThread(id: string): string {
  return JSON.stringify({ data: { resolveReviewThread: { thread: { id, isResolved: true } } } })
}

/** An already-resolved mutation response (isResolved false). */
function alreadyResolvedThread(id: string): string {
  return JSON.stringify({ data: { resolveReviewThread: { thread: { id, isResolved: false } } } })
}

/** One REST review record as the pulls/{n}/reviews endpoint returns it. */
function restReview(overrides: Partial<Record<"state" | "login" | "commit_id" | "html_url", string>> & { submitted_at?: string | null }): Record<string, unknown> {
  return {
    state: overrides.state ?? "APPROVED",
    user: { login: overrides.login ?? "octo" },
    submitted_at: overrides.submitted_at === undefined ? "2026-01-03T00:00:00Z" : overrides.submitted_at,
    commit_id: overrides.commit_id ?? REVIEW_COMMIT,
    html_url: overrides.html_url ?? `https://github.com/${REPO}/pull/${PR}#pullrequestreview-1`,
  }
}

/** A REST reviews page. */
function reviewsPage(reviews: Array<Record<string, unknown>>): string {
  return JSON.stringify(reviews)
}

/** A compare endpoint response. */
function compareStatus(status: string): string {
  return JSON.stringify({ status, ahead_by: status === "ahead" ? 2 : 0, behind_by: status === "behind" ? 2 : 0 })
}

// ---------------------------------------------------------------------------
// Stateful fake gh (write→read seam tests: the resolve mutation mutates the
// same state the queries read)
// ---------------------------------------------------------------------------

/**
 * Fake gh with mutable thread state. Unlike fakeGh's scripted responses,
 * the isResolveMutation route mutates the shared state, and the
 * isThreadsWithAuthorQuery / isCountQuery routes derive their pages from
 * it — proving the resolve write is visible to the reads that follow.
 */
function statefulGh(threads: Array<{ id: string; isResolved?: boolean; authorLogin?: string | null; comments: number[] }>): {
  gh: ReviewThreadsGhExec
  calls: string[][]
} {
  const state = threads.map((t) => ({ id: t.id, isResolved: t.isResolved ?? false, authorLogin: t.authorLogin ?? null, comments: [...t.comments] }))
  const calls: string[][] = []
  const gh: ReviewThreadsGhExec = (args, _cwd) => {
    calls.push([...args])
    if (isUserApi(args)) return JSON.stringify({ login: "uf-review-bot" })
    if (isThreadsWithAuthorQuery(args)) return threadsWithAuthorPage(state)
    if (isCountQuery(args)) return countPage(state.map((t) => t.isResolved))
    if (isResolveMutation(args)) {
      const arg = args.find((a) => a.startsWith("threadId="))
      if (arg === undefined) throw new Error("resolve mutation missing threadId")
      const id = arg.slice("threadId=".length)
      const thread = state.find((t) => t.id === id)
      if (thread === undefined) throw new Error(`unknown thread in resolve mutation: ${id}`)
      thread.isResolved = true
      return resolvedThread(id)
    }
    throw new Error(`unexpected gh call: ${args.join(" ")}`)
  }
  return { gh, calls }
}

// ---------------------------------------------------------------------------
// ID validation
// ---------------------------------------------------------------------------

describe("GRAPHQL_THREAD_ID_RE / REST_NUMERIC_ID_RE", () => {
  it("accepts well-formed GraphQL thread node IDs", () => {
    expect(GRAPHQL_THREAD_ID_RE.test("PRRT_abc123")).toBe(true)
    expect(GRAPHQL_THREAD_ID_RE.test("PRRT_A-b_C_9")).toBe(true)
  })

  it("rejects malformed GraphQL thread node IDs", () => {
    expect(GRAPHQL_THREAD_ID_RE.test("PRRT_ abc")).toBe(false)
    expect(GRAPHQL_THREAD_ID_RE.test("prrt_abc")).toBe(false)
    expect(GRAPHQL_THREAD_ID_RE.test("")).toBe(false)
  })

  it("accepts well-formed REST numeric IDs", () => {
    expect(REST_NUMERIC_ID_RE.test("123")).toBe(true)
    expect(REST_NUMERIC_ID_RE.test("007")).toBe(true)
  })

  it("rejects malformed REST numeric IDs", () => {
    expect(REST_NUMERIC_ID_RE.test("12a")).toBe(false)
    expect(REST_NUMERIC_ID_RE.test("")).toBe(false)
    expect(REST_NUMERIC_ID_RE.test("-1")).toBe(false)
  })
})

describe("validateGraphQLThreadId", () => {
  it("returns null for a valid ID", () => {
    expect(validateGraphQLThreadId("PRRT_abc123")).toBeNull()
  })

  it("rejects an empty ID", () => {
    expect(validateGraphQLThreadId("")).toBe("thread ID is empty")
  })

  it("rejects an ID outside the allowlist with the pattern in the message", () => {
    const message = validateGraphQLThreadId("not a prrt id")
    expect(message).toMatch(/invalid GraphQL thread ID/)
    expect(message).toContain(GRAPHQL_THREAD_ID_RE.source)
  })
})

describe("validateRestId", () => {
  it("returns null for a valid numeric ID", () => {
    expect(validateRestId("12345")).toBeNull()
  })

  it("rejects an empty ID", () => {
    expect(validateRestId("")).toBe("REST ID is empty")
  })

  it("rejects a non-numeric ID with the pattern in the message", () => {
    const message = validateRestId("12x")
    expect(message).toMatch(/invalid REST ID/)
    expect(message).toContain(REST_NUMERIC_ID_RE.source)
  })
})

// ---------------------------------------------------------------------------
// No-op error classification
// ---------------------------------------------------------------------------

describe("isNoOpResolveError", () => {
  it("treats 404 and 422 status codes as no-ops", () => {
    expect(isNoOpResolveError(404, "anything")).toBe(true)
    expect(isNoOpResolveError(422, "")).toBe(true)
  })

  it("falls back to 404 + not-found text", () => {
    expect(isNoOpResolveError(null, "HTTP 404: Not Found")).toBe(true)
  })

  it("falls back to 422 + already text", () => {
    expect(isNoOpResolveError(null, "HTTP 422: Thread is already resolved")).toBe(true)
  })

  it("falls back to already_resolved text alone", () => {
    expect(isNoOpResolveError(null, "ALREADY_RESOLVED by an earlier run")).toBe(true)
  })

  it("falls back to thread-not-found text alone", () => {
    expect(isNoOpResolveError(null, "thread not found")).toBe(true)
  })

  it("returns false for non-matching failures", () => {
    expect(isNoOpResolveError(500, "server exploded")).toBe(false)
    expect(isNoOpResolveError(null, "404 without the phrase")).toBe(false)
    expect(isNoOpResolveError(null, "connection reset")).toBe(false)
  })
})

// ---------------------------------------------------------------------------
// Ownership
// ---------------------------------------------------------------------------

describe("canResolveThread", () => {
  it("returns null when the user equals both logins case-insensitively", () => {
    expect(canResolveThread("OctoCat", "octocat", "OCTOCAT")).toBeNull()
  })

  it("reports a thread-author mismatch", () => {
    const message = canResolveThread("octocat", "someone-else", "octocat")
    expect(message).toMatch(/does not own thread author/)
  })

  it("reports a prior-review-author mismatch", () => {
    const message = canResolveThread("octocat", "octocat", "someone-else")
    expect(message).toMatch(/does not match prior review author/)
  })

  it("rejects an empty authenticated user", () => {
    expect(canResolveThread("", "octocat", "octocat")).toBe("authenticated user is empty: cannot verify thread ownership")
  })
})

// ---------------------------------------------------------------------------
// Approval-after-reply
// ---------------------------------------------------------------------------

describe("approvalAfterReply", () => {
  it("accepts a later APPROVED review from the same reviewer", () => {
    expect(approvalAfterReply("APPROVED", "octo", "octo", "2026-01-03T00:00:00Z", "2026-01-02T00:00:00Z")).toBe(true)
  })

  it("rejects EQUAL timestamps (strictly after)", () => {
    expect(approvalAfterReply("APPROVED", "octo", "octo", "2026-01-02T00:00:00Z", "2026-01-02T00:00:00Z")).toBe(false)
  })

  it("rejects an earlier review", () => {
    expect(approvalAfterReply("APPROVED", "octo", "octo", "2026-01-01T00:00:00Z", "2026-01-02T00:00:00Z")).toBe(false)
  })

  it("rejects a non-APPROVED review", () => {
    expect(approvalAfterReply("CHANGES_REQUESTED", "octo", "octo", "2026-01-03T00:00:00Z", "2026-01-02T00:00:00Z")).toBe(false)
    expect(approvalAfterReply("DISMISSED", "octo", "octo", "2026-01-03T00:00:00Z", "2026-01-02T00:00:00Z")).toBe(false)
  })

  it("rejects a different reviewer", () => {
    expect(approvalAfterReply("APPROVED", "someone-else", "octo", "2026-01-03T00:00:00Z", "2026-01-02T00:00:00Z")).toBe(false)
  })
})

describe("unresolvedCount", () => {
  it("counts unresolved flags across pages", () => {
    expect(unresolvedCount([false, true, false])).toBe(2)
    expect(unresolvedCount([])).toBe(0)
    expect(unresolvedCount([true, true])).toBe(0)
  })
})

// ---------------------------------------------------------------------------
// Query text (issue #1575: stubbed responses cannot catch a schema-invalid
// query, so the selection sets are pinned against GitHub's schema)
// ---------------------------------------------------------------------------

describe("REVIEW_THREADS_WITH_AUTHOR_QUERY / REVIEW_THREADS_QUERY shape", () => {
  it("selects the thread owner from the first comment's author, never from the thread node (issue #1575)", () => {
    // PullRequestReviewThread exposes no `author` field: selecting one fails
    // the whole query with `Field 'author' doesn't exist on type
    // 'PullRequestReviewThread'`, the thread-state fetch fails closed, and
    // no thread is ever resolved. The stubbed-response tests above cannot
    // catch a schema-invalid query, so the selection set is pinned here.
    expect(REVIEW_THREADS_WITH_AUTHOR_QUERY).toContain(
      "nodes { id isResolved comments(first: 100) { nodes { databaseId author { login } } } }",
    )
  })

  it("keeps the count-only query's thread-node selection schema-valid", () => {
    expect(REVIEW_THREADS_QUERY).toContain("nodes { id isResolved comments(first: 100) { nodes { databaseId } } }")
  })
})

// ---------------------------------------------------------------------------
// fetchReviewThreadsWithAuthor
// ---------------------------------------------------------------------------

describe("fetchReviewThreadsWithAuthor", () => {
  it("pages through reviewThreads and maps every comment ID to its thread", () => {
    const { gh, calls } = fakeGh([
      {
        match: isThreadsWithAuthorQuery,
        responses: [
          threadsWithAuthorPage([{ id: "PRRT_A", authorLogin: "uf-review-bot", comments: [11, 12] }], "cursor-1"),
          threadsWithAuthorPage([{ id: "PRRT_B", authorLogin: "octo", comments: [13] }]),
        ],
      },
    ])
    const threads = fetchReviewThreadsWithAuthor(depsFor(gh), REPO, PR)
    expect(threads.size).toBe(3)
    expect(threads.get(11)?.id).toBe("PRRT_A")
    expect(threads.get(12)?.id).toBe("PRRT_A")
    expect(threads.get(13)?.id).toBe("PRRT_B")
    expect(threads.get(13)?.authorLogin).toBe("octo")
    // The second page carried the first page's end cursor.
    expect(calls[1]).toContain("cursor=cursor-1")
  })

  it("defaults a missing author to an empty login", () => {
    const { gh } = fakeGh([
      { match: isThreadsWithAuthorQuery, responses: [threadsWithAuthorPage([{ id: "PRRT_A", authorLogin: null, comments: [11] }])] },
    ])
    const threads = fetchReviewThreadsWithAuthor(depsFor(gh), REPO, PR)
    expect(threads.get(11)?.authorLogin).toBe("")
  })

  it("takes the thread owner from the FIRST comment's author, not a later reply (issue #1575)", () => {
    // A reply by someone else must not change thread ownership: every
    // comment ID maps to the same thread, whose owner is comments[0]'s
    // author — the field PullRequestReviewThread does not expose directly.
    const page = JSON.stringify({
      data: {
        repository: {
          pullRequest: {
            reviewThreads: {
              pageInfo: { hasNextPage: false, endCursor: null },
              nodes: [
                {
                  id: "PRRT_A",
                  isResolved: false,
                  comments: {
                    nodes: [
                      { databaseId: 11, author: { login: "octo" } },
                      { databaseId: 12, author: { login: "someone-else" } },
                    ],
                  },
                },
              ],
            },
          },
        },
      },
    })
    const { gh } = fakeGh([{ match: isThreadsWithAuthorQuery, responses: [page] }])
    const threads = fetchReviewThreadsWithAuthor(depsFor(gh), REPO, PR)
    expect(threads.get(11)?.authorLogin).toBe("octo")
    expect(threads.get(12)?.authorLogin).toBe("octo")
  })

  it("yields an empty authorLogin and no comment IDs for a thread with no comments", () => {
    // GitHub never returns a thread with an empty comment list (a thread
    // exists around its first comment), but the parser must fail closed —
    // empty login, ownership check fails — rather than throw or mis-attribute.
    const empty = JSON.stringify({
      data: {
        repository: {
          pullRequest: {
            reviewThreads: {
              pageInfo: { hasNextPage: false, endCursor: null },
              nodes: [{ id: "PRRT_A", isResolved: false, comments: { nodes: [] } }],
            },
          },
        },
      },
    })
    const { gh } = fakeGh([{ match: isThreadsWithAuthorQuery, responses: [empty] }])
    const threads = fetchReviewThreadsWithAuthor(depsFor(gh), REPO, PR)
    expect(threads.size).toBe(0)
    const missing = JSON.stringify({
      data: {
        repository: {
          pullRequest: {
            reviewThreads: {
              pageInfo: { hasNextPage: false, endCursor: null },
              nodes: [{ id: "PRRT_B", isResolved: false }],
            },
          },
        },
      },
    })
    const { gh: ghMissing } = fakeGh([{ match: isThreadsWithAuthorQuery, responses: [missing] }])
    expect(fetchReviewThreadsWithAuthor(depsFor(ghMissing), REPO, PR).size).toBe(0)
  })

  it("throws on a malformed payload", () => {
    const { gh } = fakeGh([{ match: isThreadsWithAuthorQuery, responses: ["not json"] }])
    expect(() => fetchReviewThreadsWithAuthor(depsFor(gh), REPO, PR)).toThrow("unexpected payload")
    const { gh: shaped } = fakeGh([{ match: isThreadsWithAuthorQuery, responses: [JSON.stringify({ data: {} })] }])
    expect(() => fetchReviewThreadsWithAuthor(depsFor(shaped), REPO, PR)).toThrow("unexpected payload")
  })

  it("throws when the pagination exceeds MAX_THREAD_PAGES", () => {
    const { gh } = fakeGh([
      { match: isThreadsWithAuthorQuery, responses: [threadsWithAuthorPage([{ id: "PRRT_A", comments: [11] }], "always-more")] },
    ])
    expect(() => fetchReviewThreadsWithAuthor(depsFor(gh), REPO, PR)).toThrow(`exceeded ${MAX_THREAD_PAGES} pages`)
  })
})

// ---------------------------------------------------------------------------
// fetchUnresolvedThreadCount
// ---------------------------------------------------------------------------

describe("fetchUnresolvedThreadCount", () => {
  it("counts unresolved threads across pages", () => {
    const { gh } = fakeGh([
      { match: isCountQuery, responses: [countPage([true, false], "cursor-1"), countPage([false])] },
    ])
    expect(fetchUnresolvedThreadCount(depsFor(gh), REPO, PR)).toBe(2)
  })

  it("returns null on a gh failure (fail-closed)", () => {
    const { gh } = fakeGh([{ match: isCountQuery, responses: [{ error: ghError("HTTP 502 Bad Gateway") }] }])
    expect(fetchUnresolvedThreadCount(depsFor(gh), REPO, PR)).toBeNull()
  })

  it("returns null on a malformed payload", () => {
    const { gh } = fakeGh([{ match: isCountQuery, responses: ["garbage"] }])
    expect(fetchUnresolvedThreadCount(depsFor(gh), REPO, PR)).toBeNull()
  })
})

// ---------------------------------------------------------------------------
// resolveReviewThread
// ---------------------------------------------------------------------------

describe("resolveReviewThread", () => {
  it("rejects an invalid thread ID before any gh call", () => {
    const { gh, calls } = fakeGh([])
    const result = resolveReviewThread(depsFor(gh), "not-a-prrt-id")
    expect(result.ok).toBe(false)
    expect(result.noop).toBe(false)
    expect(result.warning).toMatch(/rejected thread ID/)
    expect(calls.length).toBe(0)
  })

  it("treats a 404 as a no-op success", () => {
    const { gh } = fakeGh([{ match: isResolveMutation, responses: [{ error: ghError("HTTP 404: Not Found") }] }])
    expect(resolveReviewThread(depsFor(gh), "PRRT_missing")).toEqual({ ok: true, noop: true, warning: null })
  })

  it("treats a 422 as a no-op success", () => {
    const { gh } = fakeGh([{ match: isResolveMutation, responses: [{ error: ghError("HTTP 422: Unprocessable") }] }])
    expect(resolveReviewThread(depsFor(gh), "PRRT_gone")).toEqual({ ok: true, noop: true, warning: null })
  })

  it("treats an already_resolved text failure as a no-op success (status-free fallback)", () => {
    const { gh } = fakeGh([{ match: isResolveMutation, responses: [{ error: new Error("thread already_resolved elsewhere") }] }])
    expect(resolveReviewThread(depsFor(gh), "PRRT_done")).toEqual({ ok: true, noop: true, warning: null })
  })

  it("treats an isResolved false mutation response as an idempotent no-op success", () => {
    const { gh } = fakeGh([{ match: isResolveMutation, responses: [alreadyResolvedThread("PRRT_done")] }])
    expect(resolveReviewThread(depsFor(gh), "PRRT_done")).toEqual({ ok: true, noop: true, warning: null })
  })

  it("resolves successfully on a resolved mutation response", () => {
    const { gh } = fakeGh([{ match: isResolveMutation, responses: [resolvedThread("PRRT_ok")] }])
    expect(resolveReviewThread(depsFor(gh), "PRRT_ok")).toEqual({ ok: true, noop: false, warning: null })
  })

  it("retries once on a retryable failure and succeeds on the second attempt", () => {
    const { gh, calls } = fakeGh([
      { match: isResolveMutation, responses: [{ error: ghError("gh command timed out") }, resolvedThread("PRRT_ok")] },
    ])
    expect(resolveReviewThread(depsFor(gh), "PRRT_ok")).toEqual({ ok: true, noop: false, warning: null })
    expect(calls.length).toBe(2)
  })

  it("reports a non-noop failure as a warning without retrying", () => {
    const { gh, calls } = fakeGh([{ match: isResolveMutation, responses: [{ error: ghError("HTTP 500: Server Error") }] }])
    const result = resolveReviewThread(depsFor(gh), "PRRT_bad")
    expect(result.ok).toBe(false)
    expect(result.warning).toMatch(/resolve thread PRRT_bad failed/)
    expect(calls.length).toBe(1)
  })
})

// ---------------------------------------------------------------------------
// resolveAcceptedThreads
// ---------------------------------------------------------------------------

describe("resolveAcceptedThreads", () => {
  it("resolves a self-owned human-authored thread on the operator's own acceptance (consent derives from ownership, RTH-FR-004)", () => {
    const { gh, calls } = fakeGh([
      {
        match: isThreadsWithAuthorQuery,
        responses: [threadsWithAuthorPage([{ id: "PRRT_H", authorLogin: "octo", comments: [11] }])],
      },
      { match: isResolveMutation, responses: [resolvedThread("PRRT_H")] },
    ])
    const result = resolveAcceptedThreads(depsFor(gh), REPO, PR, "octo", "octo", [11])
    expect(result.resolved).toBe(1)
    expect(result.noop).toBe(0)
    expect(result.warnings).toEqual([])
    expect(calls.filter(isResolveMutation).length).toBe(1)
  })

  it("skips a thread on an ownership mismatch", () => {
    const { gh } = fakeGh([
      {
        match: isThreadsWithAuthorQuery,
        responses: [threadsWithAuthorPage([{ id: "PRRT_B", authorLogin: "uf-review-bot", comments: [11] }])],
      },
    ])
    const result = resolveAcceptedThreads(depsFor(gh), REPO, PR, "someone-else", "uf-review-bot", [11])
    expect(result.resolved).toBe(0)
    expect(result.warnings.some((w) => w.includes("does not own thread author"))).toBe(true)
  })

  it("resolves an accepted comment on a thread the operator authored", () => {
    const { gh } = fakeGh([
      { match: isThreadsWithAuthorQuery, responses: [threadsWithAuthorPage([{ id: "PRRT_B", authorLogin: "uf-review-bot", comments: [11] }])] },
      { match: isResolveMutation, responses: [resolvedThread("PRRT_B")] },
    ])
    const result = resolveAcceptedThreads(depsFor(gh), REPO, PR, "uf-review-bot", "uf-review-bot", [11])
    expect(result.resolved).toBe(1)
    expect(result.noop).toBe(0)
    expect(result.warnings).toEqual([])
    expect(result.unknownCount).toBe(false)
  })

  it("counts an already-resolved thread as a no-op without mutating", () => {
    const { gh, calls } = fakeGh([
      { match: isThreadsWithAuthorQuery, responses: [threadsWithAuthorPage([{ id: "PRRT_B", isResolved: true, authorLogin: "uf-review-bot", comments: [11] }])] },
    ])
    const result = resolveAcceptedThreads(depsFor(gh), REPO, PR, "uf-review-bot", "uf-review-bot", [11])
    expect(result.resolved).toBe(0)
    expect(result.noop).toBe(1)
    expect(calls.filter(isResolveMutation).length).toBe(0)
  })

  it("warns when no thread contains an accepted comment", () => {
    const { gh } = fakeGh([{ match: isThreadsWithAuthorQuery, responses: [threadsWithAuthorPage([])] }])
    const result = resolveAcceptedThreads(depsFor(gh), REPO, PR, "uf-review-bot", "uf-review-bot", [99])
    expect(result.warnings.some((w) => w.includes("no review thread contains comment 99"))).toBe(true)
  })

  it("fails closed with unknownCount when the thread-state fetch fails", () => {
    const { gh } = fakeGh([{ match: isThreadsWithAuthorQuery, responses: [{ error: ghError("HTTP 502 Bad Gateway") }] }])
    const result = resolveAcceptedThreads(depsFor(gh), REPO, PR, "uf-review-bot", "uf-review-bot", [11])
    expect(result.resolved).toBe(0)
    expect(result.unknownCount).toBe(true)
    expect(result.warnings.some((w) => w.includes("thread-state fetch failed"))).toBe(true)
  })
})

// ---------------------------------------------------------------------------
// findBackstopCandidates (pure)
// ---------------------------------------------------------------------------

describe("findBackstopCandidates", () => {
  const APPROVED_REVIEW: ReviewRecord = {
    state: "APPROVED",
    authorLogin: "octo",
    submittedAt: "2026-01-03T00:00:00Z",
    commitId: REVIEW_COMMIT,
    htmlUrl: `https://github.com/${REPO}/pull/${PR}#pullrequestreview-7`,
  }

  it("surfaces a same-reviewer APPROVED-after-reply candidate carrying the real html_url", () => {
    const candidates = findBackstopCandidates(
      [{ commentId: 11, threadId: "PRRT_A", reviewAuthor: "octo", replyCreatedAt: "2026-01-02T00:00:00Z", decision: "reject" }],
      [APPROVED_REVIEW],
      new Map([[11, "octo"]]),
    )
    expect(candidates.length).toBe(1)
    expect(candidates[0]?.threadId).toBe("PRRT_A")
    expect(candidates[0]?.commentId).toBe(11)
    expect(candidates[0]?.reviewAuthor).toBe("octo")
    expect(candidates[0]?.approvalTimestamp).toBe("2026-01-03T00:00:00Z")
    // The real review URL, not the fabricated github.com/review/<commit>.
    expect(candidates[0]?.approvalUrl).toBe(`https://github.com/${REPO}/pull/${PR}#pullrequestreview-7`)
  })

  it("surfaces no candidate when the approval is not strictly after the reply", () => {
    expect(
      findBackstopCandidates(
        [{ commentId: 11, threadId: "PRRT_A", reviewAuthor: "octo", replyCreatedAt: "2026-01-03T00:00:00Z", decision: "reject" }],
        [{ ...APPROVED_REVIEW, submittedAt: "2026-01-03T00:00:00Z" }],
        new Map([[11, "octo"]]),
      ).length,
    ).toBe(0)
    expect(
      findBackstopCandidates(
        [{ commentId: 11, threadId: "PRRT_A", reviewAuthor: "octo", replyCreatedAt: "2026-01-05T00:00:00Z", decision: "reject" }],
        [APPROVED_REVIEW],
        new Map([[11, "octo"]]),
      ).length,
    ).toBe(0)
  })

  it("surfaces no candidate for a different reviewer or a non-approved review", () => {
    expect(
      findBackstopCandidates(
        [{ commentId: 11, threadId: "PRRT_A", reviewAuthor: "octo", replyCreatedAt: "2026-01-02T00:00:00Z", decision: "reject" }],
        [{ ...APPROVED_REVIEW, authorLogin: "someone-else" }],
        new Map([[11, "octo"]]),
      ).length,
    ).toBe(0)
    expect(
      findBackstopCandidates(
        [{ commentId: 11, threadId: "PRRT_A", reviewAuthor: "octo", replyCreatedAt: "2026-01-02T00:00:00Z", decision: "reject" }],
        [{ ...APPROVED_REVIEW, state: "CHANGES_REQUESTED" }],
        new Map([[11, "octo"]]),
      ).length,
    ).toBe(0)
  })

  it("ignores threads whose decision is neither reject nor ask", () => {
    expect(
      findBackstopCandidates(
        [{ commentId: 11, threadId: "PRRT_A", reviewAuthor: "octo", replyCreatedAt: "2026-01-02T00:00:00Z", decision: "accept" }],
        [APPROVED_REVIEW],
        new Map([[11, "octo"]]),
      ).length,
    ).toBe(0)
  })
})

// ---------------------------------------------------------------------------
// New gh operations (authenticated user, PR head, PR reviews, descendant check)
// ---------------------------------------------------------------------------

describe("fetchAuthenticatedLogin", () => {
  it("derives the login from gh api user", () => {
    const { gh, calls } = fakeGh([{ match: isUserApi, responses: [JSON.stringify({ login: "octocat" })] }])
    expect(fetchAuthenticatedLogin(depsFor(gh))).toBe("octocat")
    expect(calls[0]).toEqual(["api", "user"])
  })

  it("returns null on a gh failure", () => {
    const { gh } = fakeGh([{ match: isUserApi, responses: [{ error: ghError("gh auth login required") }] }])
    expect(fetchAuthenticatedLogin(depsFor(gh))).toBeNull()
  })

  it("returns null on a malformed payload or a missing login", () => {
    const { gh } = fakeGh([{ match: isUserApi, responses: ["not json"] }])
    expect(fetchAuthenticatedLogin(depsFor(gh))).toBeNull()
    const { gh: noLogin } = fakeGh([{ match: isUserApi, responses: [JSON.stringify({ id: 1 })] }])
    expect(fetchAuthenticatedLogin(depsFor(noLogin))).toBeNull()
  })
})

describe("fetchPrHeadSha", () => {
  it("reads the head SHA from the PR view", () => {
    const { gh, calls } = fakeGh([{ match: isPrView, responses: [JSON.stringify({ head: { sha: HEAD_SHA } })] }])
    expect(fetchPrHeadSha(depsFor(gh), REPO, PR)).toBe(HEAD_SHA)
    expect(calls[0]).toEqual(["api", `repos/${REPO}/pulls/${PR}`])
  })

  it("returns null on a gh failure or malformed shape", () => {
    const { gh } = fakeGh([{ match: isPrView, responses: [{ error: ghError("HTTP 502 Bad Gateway") }] }])
    expect(fetchPrHeadSha(depsFor(gh), REPO, PR)).toBeNull()
    const { gh: shaped } = fakeGh([{ match: isPrView, responses: [JSON.stringify({ head: {} })] }])
    expect(fetchPrHeadSha(depsFor(shaped), REPO, PR)).toBeNull()
  })

  it("returns null on a non-hex head SHA (interpolation guard)", () => {
    const { gh } = fakeGh([{ match: isPrView, responses: [JSON.stringify({ head: { sha: "../../etc/passwd" } })] }])
    expect(fetchPrHeadSha(depsFor(gh), REPO, PR)).toBeNull()
  })
})

describe("fetchPrReviews", () => {
  it("maps one page of REST reviews to ReviewRecords", () => {
    const { gh, calls } = fakeGh([
      {
        match: isReviewsPage(1),
        responses: [
          reviewsPage([restReview({}), restReview({ state: "PENDING", submitted_at: null })]),
        ],
      },
    ])
    const reviews = fetchPrReviews(depsFor(gh), REPO, PR)
    expect(reviews.length).toBe(2)
    expect(reviews[0]).toEqual({
      state: "APPROVED",
      authorLogin: "octo",
      submittedAt: "2026-01-03T00:00:00Z",
      commitId: REVIEW_COMMIT,
      htmlUrl: `https://github.com/${REPO}/pull/${PR}#pullrequestreview-1`,
    })
    // A PENDING review carries a null submitted_at; the field defaults to "".
    expect(reviews[1]?.state).toBe("PENDING")
    expect(reviews[1]?.submittedAt).toBe("")
    expect(calls.length).toBe(1)
  })

  it("pages until a short page arrives", () => {
    const fullPage = reviewsPage(Array.from({ length: 100 }, (_unused, index) => restReview({ login: `reviewer-${index}` })))
    const { gh, calls } = fakeGh([
      { match: isReviewsPage(1), responses: [fullPage] },
      { match: isReviewsPage(2), responses: [reviewsPage([restReview({ login: "last" })])] },
    ])
    const reviews = fetchPrReviews(depsFor(gh), REPO, PR)
    expect(reviews.length).toBe(101)
    expect(calls.length).toBe(2)
    expect(calls[1]?.[1]).toBe(`repos/${REPO}/pulls/${PR}/reviews?per_page=100&page=2`)
  })

  it("throws on a malformed payload or entry", () => {
    const { gh } = fakeGh([{ match: isReviewsPage(1), responses: ["not json"] }])
    expect(() => fetchPrReviews(depsFor(gh), REPO, PR)).toThrow("unexpected payload")
    const { gh: nonArray } = fakeGh([{ match: isReviewsPage(1), responses: ["{}"] }])
    expect(() => fetchPrReviews(depsFor(nonArray), REPO, PR)).toThrow("unexpected payload")
    const { gh: badEntry } = fakeGh([{ match: isReviewsPage(1), responses: [reviewsPage([{ state: "APPROVED" }])] }])
    expect(() => fetchPrReviews(depsFor(badEntry), REPO, PR)).toThrow("unexpected payload")
  })

  it("throws when the pagination exceeds MAX_REVIEW_PAGES", () => {
    const fullPage = reviewsPage(Array.from({ length: 100 }, () => restReview({})))
    const { gh } = fakeGh([{ match: (args) => args[0] === "api" && typeof args[1] === "string" && args[1].includes("/reviews?"), responses: [fullPage] }])
    expect(() => fetchPrReviews(depsFor(gh), REPO, PR)).toThrow(`exceeded ${MAX_REVIEW_PAGES} pages`)
  })
})

describe("headContainsCommit", () => {
  it("reports containment for behind and identical statuses", () => {
    const { gh } = fakeGh([{ match: isCompare, responses: [compareStatus("behind")] }])
    expect(headContainsCommit(depsFor(gh), REPO, HEAD_SHA, REVIEW_COMMIT)).toBe(true)
    const { gh: same } = fakeGh([{ match: isCompare, responses: [compareStatus("identical")] }])
    expect(headContainsCommit(depsFor(same), REPO, HEAD_SHA, REVIEW_COMMIT)).toBe(true)
  })

  it("reports non-containment for ahead and diverged statuses", () => {
    const { gh } = fakeGh([{ match: isCompare, responses: [compareStatus("ahead")] }])
    expect(headContainsCommit(depsFor(gh), REPO, HEAD_SHA, REVIEW_COMMIT)).toBe(false)
    const { gh: diverged } = fakeGh([{ match: isCompare, responses: [compareStatus("diverged")] }])
    expect(headContainsCommit(depsFor(diverged), REPO, HEAD_SHA, REVIEW_COMMIT)).toBe(false)
  })

  it("returns null on a gh failure or an unexpected status (fail-closed)", () => {
    const { gh } = fakeGh([{ match: isCompare, responses: [{ error: ghError("HTTP 502 Bad Gateway") }] }])
    expect(headContainsCommit(depsFor(gh), REPO, HEAD_SHA, REVIEW_COMMIT)).toBeNull()
    const { gh: weird } = fakeGh([{ match: isCompare, responses: [compareStatus("quantum")] }])
    expect(headContainsCommit(depsFor(weird.gh), REPO, HEAD_SHA, REVIEW_COMMIT)).toBeNull()
  })

  it("returns null without a gh call when a SHA fails the hex guard", () => {
    const { gh, calls } = fakeGh([])
    expect(headContainsCommit(depsFor(gh), REPO, HEAD_SHA, "not-a-sha")).toBeNull()
    expect(headContainsCommit(depsFor(gh), REPO, "../../etc/passwd", REVIEW_COMMIT)).toBeNull()
    expect(calls.length).toBe(0)
  })
})

// ---------------------------------------------------------------------------
// Tool handlers (integration with injected fake gh executors)
// ---------------------------------------------------------------------------

/** Execute one plugin tool with a fake context and parse the output envelope. */
async function executeTool(
  toolDef: unknown,
  args: Record<string, unknown>,
): Promise<Record<string, unknown>> {
  const executed = await (
    toolDef as { execute: (input: Record<string, unknown>, ctx: unknown) => Promise<{ output: string }> }
  ).execute(args, {})
  return JSON.parse(executed.output) as Record<string, unknown>
}

describe("createResolveAcceptedReviewThreadsTool (handler)", () => {
  it("derives the authenticated user itself, resolves, and returns the global unresolved count", async () => {
    const { gh, calls } = fakeGh([
      { match: isUserApi, responses: [JSON.stringify({ login: "uf-review-bot" })] },
      { match: isThreadsWithAuthorQuery, responses: [threadsWithAuthorPage([{ id: "PRRT_B", authorLogin: "uf-review-bot", comments: [11] }])] },
      { match: isResolveMutation, responses: [resolvedThread("PRRT_B")] },
      { match: isCountQuery, responses: [countPage([false, true])] },
    ])
    const result = await executeTool(createResolveAcceptedReviewThreadsTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      prior_review_author: "uf-review-bot",
      accepted_comment_ids: [11],
    })
    expect(result.status).toBe("ok")
    const data = result.data as { resolved: number; noop: number; warnings: string[]; unresolved_threads: number }
    expect(data.resolved).toBe(1)
    expect(data.warnings).toEqual([])
    // One call completes the whole step: the count rides on the result.
    expect(data.unresolved_threads).toBe(1)
    expect(calls.some(isUserApi)).toBe(true)
    expect(calls.some(isCountQuery)).toBe(true)
  })

  it("returns null unresolved_threads when the count fetch fails", async () => {
    const { gh } = fakeGh([
      { match: isUserApi, responses: [JSON.stringify({ login: "uf-review-bot" })] },
      { match: isThreadsWithAuthorQuery, responses: [threadsWithAuthorPage([])] },
      { match: isCountQuery, responses: [{ error: ghError("HTTP 502 Bad Gateway") }] },
    ])
    const result = await executeTool(createResolveAcceptedReviewThreadsTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      prior_review_author: "uf-review-bot",
      accepted_comment_ids: [],
    })
    expect(result.status).toBe("ok")
    const data = result.data as { unresolved_threads: number | null }
    expect(data.unresolved_threads).toBeNull()
  })

  it("fails closed with a structured error when the authenticated-user lookup fails", async () => {
    const { gh, calls } = fakeGh([
      { match: isUserApi, responses: [{ error: ghError("gh auth login required") }] },
    ])
    const result = await executeTool(createResolveAcceptedReviewThreadsTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      prior_review_author: "uf-review-bot",
      accepted_comment_ids: [11],
    })
    expect(result.status).toBe("error")
    expect(result.code).toBe("AUTH_USER_LOOKUP_FAILED")
    // Nothing was resolved: no thread fetch, no mutation.
    expect(calls.filter(isResolveMutation).length).toBe(0)
  })

  it("rejects an invalid input with the invalid_input envelope", async () => {
    const { gh } = fakeGh([])
    const result = await executeTool(createResolveAcceptedReviewThreadsTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: "",
      pr_number: PR,
      prior_review_author: "uf-review-bot",
      accepted_comment_ids: [11],
    })
    expect(result.status).toBe("error")
    expect(result.code).toBe("invalid_input")
  })

  it("round-trips a write→read seam: the resolve mutation updates the state the count query reads", async () => {
    const { gh } = statefulGh([
      { id: "PRRT_B", authorLogin: "uf-review-bot", comments: [11] },
      { id: "PRRT_C", authorLogin: "octo", comments: [12] },
    ])
    const result = await executeTool(createResolveAcceptedReviewThreadsTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      prior_review_author: "uf-review-bot",
      accepted_comment_ids: [11],
    })
    expect(result.status).toBe("ok")
    const data = result.data as { resolved: number; unresolved_threads: number }
    expect(data.resolved).toBe(1)
    // Two threads were unresolved before the mutation; the count query
    // reads the SAME state the mutation wrote, so it reports one left.
    expect(data.unresolved_threads).toBe(1)
  })
})

describe("createFetchUnresolvedThreadCountTool (handler)", () => {
  it("returns the global unresolved count", async () => {
    const { gh } = fakeGh([{ match: isCountQuery, responses: [countPage([false, true, false])] }])
    const result = await executeTool(createFetchUnresolvedThreadCountTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
    })
    expect(result.status).toBe("ok")
    const data = result.data as { count: number }
    expect(data.count).toBe(2)
  })

  it("returns count unknown with a warning when the fetch fails (fail-closed)", async () => {
    const { gh } = fakeGh([{ match: isCountQuery, responses: [{ error: ghError("HTTP 502 Bad Gateway") }] }])
    const result = await executeTool(createFetchUnresolvedThreadCountTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
    })
    expect(result.status).toBe("ok")
    const data = result.data as { count: string; warning: string }
    expect(data.count).toBe("unknown")
    expect(data.warning).toBe("thread count fetch failed")
  })

  it("rejects an invalid input with the invalid_input envelope", async () => {
    const { gh, calls } = fakeGh([])
    const result = await executeTool(createFetchUnresolvedThreadCountTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: "",
      pr_number: PR,
    })
    expect(result.status).toBe("error")
    expect(result.code).toBe("invalid_input")
    expect(calls.length).toBe(0)
  })
})

describe("createResolveReviewThreadTool (handler)", () => {
  it("rejects an invalid thread ID with the invalid_input envelope", async () => {
    const { gh, calls } = fakeGh([])
    const result = await executeTool(createResolveReviewThreadTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      thread_id: "not-a-prrt-id",
    })
    expect(result.status).toBe("error")
    expect(result.code).toBe("invalid_input")
    expect(calls.length).toBe(0)
  })

  it("treats a 404 as a no-op success", async () => {
    const { gh } = fakeGh([{ match: isResolveMutation, responses: [{ error: ghError("HTTP 404: Not Found") }] }])
    const result = await executeTool(createResolveReviewThreadTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      thread_id: "PRRT_missing",
    })
    expect(result.status).toBe("ok")
    const data = result.data as { ok: boolean; noop: boolean; warning: string | null }
    expect(data).toEqual({ ok: true, noop: true, warning: null })
  })

  it("resolves a thread and reports the deterministic result", async () => {
    const { gh, calls } = fakeGh([{ match: isResolveMutation, responses: [resolvedThread("PRRT_ok")] }])
    const result = await executeTool(createResolveReviewThreadTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      thread_id: "PRRT_ok",
    })
    expect(result.status).toBe("ok")
    const data = result.data as { ok: boolean; noop: boolean; warning: string | null }
    expect(data).toEqual({ ok: true, noop: false, warning: null })
    expect(calls.filter(isResolveMutation).length).toBe(1)
  })
})

describe("createFindBackstopCandidatesTool (handler)", () => {
  const CANDIDATES = [
    { comment_id: 11, thread_id: "PRRT_A", reviewer_login: "octo", reply_created_at: "2026-01-02T00:00:00Z" },
  ]

  it("returns a same-reviewer candidate with the real approval URL", async () => {
    const { gh, calls } = fakeGh([
      { match: isPrView, responses: [JSON.stringify({ head: { sha: HEAD_SHA } })] },
      { match: isReviewsPage(1), responses: [reviewsPage([restReview({})])] },
      { match: isCompare, responses: [compareStatus("behind")] },
    ])
    const result = await executeTool(createFindBackstopCandidatesTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      thread_candidates: CANDIDATES,
    })
    expect(result.status).toBe("ok")
    const data = result.data as {
      candidates: Array<{ threadId: string; commentId: number; approvalUrl: string }>
      warnings: string[]
    }
    expect(data.warnings).toEqual([])
    expect(data.candidates.length).toBe(1)
    expect(data.candidates[0]?.threadId).toBe("PRRT_A")
    expect(data.candidates[0]?.approvalUrl).toBe(`https://github.com/${REPO}/pull/${PR}#pullrequestreview-1`)
    expect(calls.some(isCompare)).toBe(true)
  })

  it("surfaces no candidate for a review on a commit the head moved past", async () => {
    const { gh } = fakeGh([
      { match: isPrView, responses: [JSON.stringify({ head: { sha: HEAD_SHA } })] },
      { match: isReviewsPage(1), responses: [reviewsPage([restReview({})])] },
      { match: isCompare, responses: [compareStatus("ahead")] },
    ])
    const result = await executeTool(createFindBackstopCandidatesTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      thread_candidates: CANDIDATES,
    })
    expect(result.status).toBe("ok")
    const data = result.data as { candidates: unknown[]; warnings: string[] }
    expect(data.candidates.length).toBe(0)
  })

  it("fails closed (warning, no candidate) when the descendant check is unverifiable", async () => {
    const { gh } = fakeGh([
      { match: isPrView, responses: [JSON.stringify({ head: { sha: HEAD_SHA } })] },
      { match: isReviewsPage(1), responses: [reviewsPage([restReview({})])] },
      { match: isCompare, responses: [{ error: ghError("HTTP 502 Bad Gateway") }] },
    ])
    const result = await executeTool(createFindBackstopCandidatesTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      thread_candidates: CANDIDATES,
    })
    expect(result.status).toBe("ok")
    const data = result.data as { candidates: unknown[]; warnings: string[] }
    expect(data.candidates.length).toBe(0)
    expect(data.warnings.some((w) => w.includes("could not verify PR head contains review commit"))).toBe(true)
  })

  it("fails closed with a structured error when the PR head lookup fails", async () => {
    const { gh } = fakeGh([{ match: isPrView, responses: [{ error: ghError("HTTP 404: Not Found") }] }])
    const result = await executeTool(createFindBackstopCandidatesTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      thread_candidates: CANDIDATES,
    })
    expect(result.status).toBe("error")
    expect(result.code).toBe("PR_HEAD_LOOKUP_FAILED")
  })

  it("rejects a malformed thread_candidate ID at the input schema", async () => {
    const { gh } = fakeGh([])
    const result = await executeTool(createFindBackstopCandidatesTool({ gh, cwd: "/tmp/uf-review-threads-test" }), {
      repo: REPO,
      pr_number: PR,
      thread_candidates: [{ comment_id: 11, thread_id: "not-a-prrt-id", reviewer_login: "octo", reply_created_at: "2026-01-02T00:00:00Z" }],
    })
    expect(result.status).toBe("error")
    expect(result.code).toBe("invalid_input")
  })
})
