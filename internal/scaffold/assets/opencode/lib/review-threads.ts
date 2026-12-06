/**
 * Deterministic review-thread helpers for the review-thread-handoff
 * capability (RTH-FR-001 to RTH-FR-004, issue #1399).
 *
 * This module is the TypeScript counterpart of
 * `internal/reviewthreads/resolve.go` (the single Go path required by
 * tasks.md 3.1). Both implement the same allowlist validation
 * (`^PRRT_[A-Za-z0-9_-]+$` / `^[0-9]+$`), 404/422 no-op handling, human-thread
 * guard, ownership verification, and same-reviewer approval filtering so
 * constitution principle VI (Deterministic Execution) is satisfied.
 *
 * Design decisions:
 *   - All gh calls go through an injectable executor with an argument array
 *     (no shell); thread IDs are validated before any gh call (Security by
 *     Default).
 *   - Thread-state fetch failures are fail-closed: no thread is resolved
 *     silently and a warning is emitted (RTH-FR-001).
 *   - Global unresolved count is fetched from the same `reviewThreads`
 *     pagination the ingest reads (RTH-FR-003); fetch failure is `unknown`.
 */

import { classifyGhFailure } from "./gh-error.js"

// ---------------------------------------------------------------------------
// Contract constants (mirror internal/reviewthreads/resolve.go)
// ---------------------------------------------------------------------------

/** Allowlist for GraphQL thread node IDs (feedback-reply-tools precedent). */
export const GRAPHQL_THREAD_ID_RE = /^PRRT_[A-Za-z0-9_-]+$/

/** Allowlist for REST numeric IDs. */
export const REST_NUMERIC_ID_RE = /^[0-9]+$/

/** Page bound for thread lookups (same as feedback-replies.ts). */
export const MAX_THREAD_PAGES = 50

/** gh executor signature (argument array, no shell). */
export type ReviewThreadsGhExec = (args: string[], cwd: string) => string

/** Dependencies for deterministic thread operations. */
export interface ReviewThreadsDeps {
  readonly gh: ReviewThreadsGhExec
  readonly cwd: string
}

/** A review thread as returned by the GraphQL lookup. */
export interface ReviewThreadWithAuthor {
  readonly id: string
  readonly isResolved: boolean
  readonly authorLogin: string
  readonly authorType: string
  readonly commentIds: readonly number[]
}

/** Review record for same-reviewer check (RTH-FR-002). */
export interface ReviewRecord {
  readonly state: string
  readonly authorLogin: string
  readonly submittedAt: string
  readonly commitId: string
}

/** Backstop candidate surfaced to the author (RTH-FR-002). */
export interface BackstopCandidate {
  readonly threadId: string
  readonly commentId: number
  readonly threadAuthor: string
  readonly reviewAuthor: string
  readonly approvalTimestamp: string
  readonly approvalUrl: string
}

/** GraphQL query mapping threads to author and comment IDs. */
export const REVIEW_THREADS_WITH_AUTHOR_QUERY =
  "query($owner: String!, $name: String!, $number: Int!, $cursor: String) " +
  "{ repository(owner: $owner, name: $name) { pullRequest(number: $number) " +
  "{ reviewThreads(first: 100, after: $cursor) { pageInfo { hasNextPage endCursor } " +
  "nodes { id isResolved author { login __typename } comments(first: 100) { nodes { databaseId } } } } } } }"

/** Simple thread-state query for global count (same shape, author optional). */
export const REVIEW_THREADS_QUERY =
  "query($owner: String!, $name: String!, $number: Int!, $cursor: String) " +
  "{ repository(owner: $owner, name: $name) { pullRequest(number: $number) " +
  "{ reviewThreads(first: 100, after: $cursor) { pageInfo { hasNextPage endCursor } " +
  "nodes { id isResolved comments(first: 100) { nodes { databaseId } } } } } } }"

/** GraphQL mutation resolving one review thread. */
export const RESOLVE_THREAD_MUTATION =
  "mutation($threadId: ID!) { resolveReviewThread(input: { threadId: $threadId }) " + "{ thread { id isResolved } } }"

// ---------------------------------------------------------------------------
// Pure helpers (mirrored in Go, tested in both)
// ---------------------------------------------------------------------------

/** Validate a GraphQL thread node ID against the allowlist. */
export function validateGraphQLThreadId(id: string): string | null {
  if (id === "") return "thread ID is empty"
  if (!GRAPHQL_THREAD_ID_RE.test(id)) return `invalid GraphQL thread ID ${JSON.stringify(id)}: must match ${GRAPHQL_THREAD_ID_RE.source}`
  return null
}

/** Validate a REST numeric ID against the allowlist. */
export function validateRestId(id: string): string | null {
  if (id === "") return "REST ID is empty"
  if (!REST_NUMERIC_ID_RE.test(id)) return `invalid REST ID ${JSON.stringify(id)}: must match ${REST_NUMERIC_ID_RE.source}`
  return null
}

/** Whether a resolve failure is a no-op (404/422 already-resolved/deleted). */
export function isNoOpResolveError(statusCode: number | null, message: string): boolean {
  if (statusCode === 404 || statusCode === 422) return true
  const lower = message.toLowerCase()
  return (
    (lower.includes("404") && lower.includes("not found")) ||
    (lower.includes("422") && lower.includes("already")) ||
    lower.includes("already_resolved") ||
    lower.includes("thread not found")
  )
}

/**
 * Whether a review thread was opened by a human reviewer.
 * A human reviewer is author.type == User (vs Bot) and login not in the
 * automation allowlist. Logins ending in [bot] are a signal, not the
 * definition, but treated as non-human here.
 */
export function isHumanThread(authorType: string, authorLogin: string, automationAllowlist: readonly string[]): boolean {
  if (authorType === "Bot") return false
  for (const allowed of automationAllowlist) {
    if (authorLogin.toLowerCase() === allowed.toLowerCase()) return false
  }
  if (authorLogin.toLowerCase().endsWith("[bot]")) return false
  return authorType === "User"
}

/**
 * Whether the authenticated gh user may resolve the thread (ownership rule).
 * Must equal both thread.author.login and prior review author.
 */
export function canResolveThread(authenticatedUser: string, threadAuthorLogin: string, priorReviewAuthorLogin: string): string | null {
  if (authenticatedUser === "") return "authenticated user is empty: cannot verify thread ownership"
  if (authenticatedUser.toLowerCase() !== threadAuthorLogin.toLowerCase())
    return `authenticated user ${JSON.stringify(authenticatedUser)} does not own thread author ${JSON.stringify(threadAuthorLogin)}`
  if (authenticatedUser.toLowerCase() !== priorReviewAuthorLogin.toLowerCase())
    return `authenticated user ${JSON.stringify(authenticatedUser)} does not match prior review author ${JSON.stringify(priorReviewAuthorLogin)}`
  return null
}

/**
 * Whether a later Approved review from the same reviewer exists after the
 * author's reply (RTH-FR-002). Checks state == APPROVED, same author, and
 * submitted_at after reply created_at. The resolve_review_mode descendant
 * check is performed by the caller outside this pure function.
 */
export function approvalAfterReply(
  reviewState: string,
  reviewAuthor: string,
  threadAuthor: string,
  reviewSubmittedAt: string,
  replyCreatedAt: string,
): boolean {
  if (reviewState !== "APPROVED") return false
  if (reviewAuthor.toLowerCase() !== threadAuthor.toLowerCase()) return false
  return reviewSubmittedAt > replyCreatedAt
}

/** Count unresolved threads from a resolved-flags array (fail-closed helper). */
export function unresolvedCount(isResolved: readonly boolean[]): number {
  let count = 0
  for (const resolved of isResolved) if (!resolved) count++
  return count
}

// ---------------------------------------------------------------------------
// gh operations
// ---------------------------------------------------------------------------

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}

function dig(value: unknown, path: readonly string[]): unknown {
  let current: unknown = value
  for (const key of path) {
    if (!isPlainObject(current)) return undefined
    current = current[key]
  }
  return current
}

function classifyGhError(err: unknown): { code: string; message: string; retryable: boolean; statusCode: number | null } {
  const record = (typeof err === "object" && err !== null ? err : {}) as Record<string, unknown>
  const message = err instanceof Error ? err.message : String(err)
  const stderr = typeof record.stderr === "string" ? record.stderr : ""
  const detail = stderr !== "" ? stderr : message
  const exitCode = typeof record.status === "number" ? record.status : undefined
  const spawnCode = typeof record.code === "string" ? record.code : undefined
  const signal = typeof record.signal === "string" ? record.signal : undefined
  const { code, retryable } = classifyGhFailure({ stderr, message, exitCode, spawnCode, signal })
  // Extract HTTP status from gh stderr when available (e.g. "HTTP 404: Not Found")
  const statusMatch = /HTTP\s+(\d{3})/i.exec(detail)
  const statusCode = statusMatch ? Number(statusMatch[1]) : null
  return { code, message: detail, retryable, statusCode }
}

/** Parse one reviewThreads page with author, failing closed on unexpected shape. */
function parseThreadPageWithAuthor(output: string): {
  nodes: Array<{ id: string; isResolved: boolean; authorLogin: string; authorType: string; commentIds: number[] }>
  hasNextPage: boolean
  endCursor: string | null
} {
  const malformed = (): Error => new Error("review thread lookup returned an unexpected payload")
  let parsed: unknown
  try {
    parsed = JSON.parse(output)
  } catch {
    throw malformed()
  }
  const connection = dig(parsed, ["data", "repository", "pullRequest", "reviewThreads"])
  if (!isPlainObject(connection) || !Array.isArray(connection.nodes) || !isPlainObject(connection.pageInfo)) throw malformed()
  const nodes = connection.nodes.map((node: unknown) => {
    if (!isPlainObject(node) || typeof node.id !== "string" || typeof node.isResolved !== "boolean") throw malformed()
    const author = isPlainObject(node.author) ? node.author : {}
    const authorLogin = typeof author.login === "string" ? author.login : ""
    // GitHub returns __typename for type (User vs Bot) when queried as author { __typename }
    const authorType = typeof author.__typename === "string" ? author.__typename : typeof (author as Record<string, unknown>).type === "string" ? (author as Record<string, unknown>).type as string : ""
    const comments = dig(node, ["comments", "nodes"])
    const commentIds = Array.isArray(comments)
      ? comments.map((c: unknown) => (isPlainObject(c) ? c.databaseId : undefined)).filter((id): id is number => typeof id === "number")
      : []
    return { id: node.id, isResolved: node.isResolved, authorLogin, authorType, commentIds }
  })
  const hasNextPage = connection.pageInfo.hasNextPage === true
  const endCursor = typeof connection.pageInfo.endCursor === "string" ? connection.pageInfo.endCursor : null
  return { nodes, hasNextPage, endCursor }
}

function parseThreadPageCountOnly(output: string): {
  nodes: Array<{ isResolved: boolean }>
  hasNextPage: boolean
  endCursor: string | null
} {
  const malformed = (): Error => new Error("review thread lookup returned an unexpected payload")
  let parsed: unknown
  try {
    parsed = JSON.parse(output)
  } catch {
    throw malformed()
  }
  const connection = dig(parsed, ["data", "repository", "pullRequest", "reviewThreads"])
  if (!isPlainObject(connection) || !Array.isArray(connection.nodes) || !isPlainObject(connection.pageInfo)) throw malformed()
  const nodes = connection.nodes.map((node: unknown) => {
    if (!isPlainObject(node) || typeof node.isResolved !== "boolean") throw malformed()
    return { isResolved: node.isResolved }
  })
  const hasNextPage = connection.pageInfo.hasNextPage === true
  const endCursor = typeof connection.pageInfo.endCursor === "string" ? connection.pageInfo.endCursor : null
  return { nodes, hasNextPage, endCursor }
}

/**
 * Fetch every review thread with author, paging through `reviewThreads`.
 * This is the deterministic fetch the commands delegate to (DE-005).
 * Fail-closed: throws on any unexpected shape or gh failure; caller must
 * warn and skip resolution (RTH-FR-001).
 */
export function fetchReviewThreadsWithAuthor(deps: ReviewThreadsDeps, repo: string, prNumber: number): Map<number, ReviewThreadWithAuthor> {
  const [owner, name] = repo.split("/") as [string, string]
  const threads = new Map<number, ReviewThreadWithAuthor>()
  let cursor: string | null = null
  for (let page = 0; page < MAX_THREAD_PAGES; page++) {
    const args = ["api", "graphql", "-f", `query=${REVIEW_THREADS_WITH_AUTHOR_QUERY}`, "-f", `owner=${owner}`, "-f", `name=${name}`, "-F", `number=${prNumber}`]
    if (cursor !== null) args.push("-f", `cursor=${cursor}`)
    const output = deps.gh(args, deps.cwd)
    const pageData = parseThreadPageWithAuthor(output)
    for (const node of pageData.nodes) {
      for (const commentId of node.commentIds) {
        threads.set(commentId, { id: node.id, isResolved: node.isResolved, authorLogin: node.authorLogin, authorType: node.authorType, commentIds: node.commentIds })
      }
    }
    if (!pageData.hasNextPage || pageData.endCursor === null) return threads
    cursor = pageData.endCursor
  }
  throw new Error(`review thread lookup exceeded ${MAX_THREAD_PAGES} pages`)
}

/**
 * Count every unresolved thread on the PR from the same pagination source
 * (RTH-FR-003). Returns `null` when the fetch fails (fail-closed: caller
 * must report `unknown`).
 */
export function fetchUnresolvedThreadCount(deps: ReviewThreadsDeps, repo: string, prNumber: number): number | null {
  const [owner, name] = repo.split("/") as [string, string]
  let total = 0
  let cursor: string | null = null
  for (let page = 0; page < MAX_THREAD_PAGES; page++) {
    const args = ["api", "graphql", "-f", `query=${REVIEW_THREADS_QUERY}`, "-f", `owner=${owner}`, "-f", `name=${name}`, "-F", `number=${prNumber}`]
    if (cursor !== null) args.push("-f", `cursor=${cursor}`)
    let output: string
    try {
      output = deps.gh(args, deps.cwd)
    } catch {
      return null
    }
    let pageData: ReturnType<typeof parseThreadPageCountOnly>
    try {
      pageData = parseThreadPageCountOnly(output)
    } catch {
      return null
    }
    for (const node of pageData.nodes) if (!node.isResolved) total++
    if (!pageData.hasNextPage || pageData.endCursor === null) return total
    cursor = pageData.endCursor
  }
  return null
}

/**
 * Resolve one thread by its GraphQL node ID, with allowlist validation and
 * 404/422 no-op handling. Returns `{resolved, alreadyResolved, noop, warning}`.
 * `noop` covers 404/422 (already-resolved/deleted); `warning` covers other
 * failures (must not change verdict).
 */
export function resolveReviewThread(
  deps: ReviewThreadsDeps,
  threadId: string,
): { ok: boolean; noop: boolean; warning: string | null } {
  const validation = validateGraphQLThreadId(threadId)
  if (validation !== null) return { ok: false, noop: false, warning: `rejected thread ID ${JSON.stringify(threadId)}: ${validation}` }
  for (let attempt = 1; attempt <= 2; attempt++) {
    try {
      const output = deps.gh(["api", "graphql", "-f", `query=${RESOLVE_THREAD_MUTATION}`, "-f", `threadId=${threadId}`], deps.cwd)
      const resolved = dig(safeJson(output), ["data", "resolveReviewThread", "thread", "isResolved"])
      if (resolved === true) return { ok: true, noop: false, warning: null }
      // Already resolved returns false/null — treat as idempotent success.
      if (resolved === false || resolved === null) return { ok: true, noop: true, warning: null }
      return { ok: false, noop: false, warning: `resolveReviewThread did not report the thread resolved for ${threadId}` }
    } catch (err: unknown) {
      const { message, retryable, statusCode } = classifyGhError(err)
      if (isNoOpResolveError(statusCode, message)) return { ok: true, noop: true, warning: null }
      if (retryable && attempt === 1) continue
      return { ok: false, noop: false, warning: `resolve thread ${threadId} failed: ${message}` }
    }
  }
  return { ok: false, noop: false, warning: `resolve thread ${threadId} failed after retry` }
}

function safeJson(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch {
    return undefined
  }
}

/**
 * Resolve all prior threads the re-review now judges resolved (RTH-FR-001).
 * Pure orchestration over the deterministic primitives above: validate,
 * ownership-check, human-guard, then resolve. Never throws; collects warnings.
 */
export function resolveAcceptedThreads(
  deps: ReviewThreadsDeps,
  repo: string,
  prNumber: number,
  authenticatedUser: string,
  priorReviewAuthor: string,
  acceptedCommentIds: readonly number[],
  automationAllowlist: readonly string[],
): { resolved: number; noop: number; warnings: string[]; unknownCount: boolean } {
  const warnings: string[] = []
  let resolved = 0
  let noop = 0
  let threadMap: Map<number, ReviewThreadWithAuthor> | null = null
  try {
    threadMap = fetchReviewThreadsWithAuthor(deps, repo, prNumber)
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : String(err)
    warnings.push(`thread-state fetch failed: ${msg} — no thread resolved`)
    return { resolved: 0, noop: 0, warnings, unknownCount: true }
  }
  for (const commentId of acceptedCommentIds) {
    const thread = threadMap.get(commentId)
    if (thread === undefined) {
      warnings.push(`no review thread contains comment ${commentId}`)
      continue
    }
    if (thread.isResolved) {
      noop++
      continue
    }
    if (isHumanThread(thread.authorType, thread.authorLogin, automationAllowlist)) {
      warnings.push(`thread ${thread.id} opened by human reviewer ${thread.authorLogin} — leaving open (requires author consent)`)
      continue
    }
    const ownership = canResolveThread(authenticatedUser, thread.authorLogin, priorReviewAuthor)
    if (ownership !== null) {
      warnings.push(ownership)
      continue
    }
    const result = resolveReviewThread(deps, thread.id)
    if (result.ok) {
      if (result.noop) noop++
      else resolved++
    } else if (result.warning) {
      warnings.push(result.warning)
    }
  }
  return { resolved, noop, warnings, unknownCount: false }
}

/**
 * Find Reject/Ask backstop candidates (RTH-FR-002): a thread with author's
 * reply posted, followed by a later Approved review from the same reviewer.
 * Pure function over already-fetched data (no gh calls).
 */
export function findBackstopCandidates(
  threads: Array<{ commentId: number; threadId: string; reviewAuthor: string; replyCreatedAt: string; decision: string }>,
  reviews: readonly ReviewRecord[],
  threadAuthorByCommentId: Map<number, string>,
): BackstopCandidate[] {
  const candidates: BackstopCandidate[] = []
  for (const thread of threads) {
    if (thread.decision !== "reject" && thread.decision !== "ask") continue
    const threadAuthor = threadAuthorByCommentId.get(thread.commentId) ?? thread.reviewAuthor
    for (const review of reviews) {
      if (!approvalAfterReply(review.state, review.authorLogin, threadAuthor, review.submittedAt, thread.replyCreatedAt)) continue
      candidates.push({
        threadId: thread.threadId,
        commentId: thread.commentId,
        threadAuthor,
        reviewAuthor: review.authorLogin,
        approvalTimestamp: review.submittedAt,
        approvalUrl: `https://github.com/review/${review.commitId}`,
      })
      break
    }
  }
  return candidates
}
