// Package reviewthreads implements deterministic thread-resolution helpers for
// the review-thread-handoff capability (RTH-FR-001 to RTH-FR-004).
//
// It is the single shared path (DRY) for fetching thread state, validating
// thread identifiers, counting unresolved threads, and classifying resolve
// errors. Both the light-check and council paths in uf.review-pr delegate
// to the same logic, and the TypeScript plugin reuses the same patterns
// (see .opencode/lib/review-threads.ts) so constitution principle VI
// (Deterministic Execution) is satisfied.
//
// Design decisions:
//   - Validation uses allowlist regexes exactly as spec requires
//     (GraphQL ^PRRT_[A-Za-z0-9_-]+$ and REST ^[0-9]+$) to prevent shell/gh
//     interpolation of untrusted PR data (Security by Default).
//   - HTTP 404/422 are no-ops (already-resolved/deleted threads); all other
//     failures are warnings that must not change the verdict (RTH-FR-001).
//   - Human-thread detection follows the spec: author.type == User vs Bot and
//     login does not match the automation allowlist. Logins ending in "[bot]"
//     are a signal, not the definition.
package reviewthreads

import (
	"fmt"
	"regexp"
	"strings"
)

// GraphQLThreadIDPattern is the allowlist for GraphQL node IDs.
// It matches the pattern feedback-reply-tools already uses.
const GraphQLThreadIDPattern = `^PRRT_[A-Za-z0-9_-]+$`

// RestNumericIDPattern is the allowlist for REST numeric IDs.
const RestNumericIDPattern = `^[0-9]+$`

var (
	graphQLThreadIDRe = regexp.MustCompile(GraphQLThreadIDPattern)
	restNumericIDRe   = regexp.MustCompile(RestNumericIDPattern)
)

// ValidateGraphQLThreadID validates a GraphQL thread node ID against the
// allowlist before any shell or gh call. It returns an error for any value
// that does not match ^PRRT_[A-Za-z0-9_-]+$.
func ValidateGraphQLThreadID(id string) error {
	if id == "" {
		return fmt.Errorf("thread ID is empty")
	}
	if !graphQLThreadIDRe.MatchString(id) {
		return fmt.Errorf("invalid GraphQL thread ID %q: must match %s", id, GraphQLThreadIDPattern)
	}
	return nil
}

// ValidateRestID validates a REST numeric ID against ^[0-9]+$.
func ValidateRestID(id string) error {
	if id == "" {
		return fmt.Errorf("REST ID is empty")
	}
	if !restNumericIDRe.MatchString(id) {
		return fmt.Errorf("invalid REST ID %q: must match %s", id, RestNumericIDPattern)
	}
	return nil
}

// IsNoOpResolveError reports whether a resolve failure is a no-op.
// Already-resolved or deleted threads surface as HTTP 404 or 422 and must
// not change the verdict; only other codes are warnings (RTH-FR-001).
func IsNoOpResolveError(statusCode int, message string) bool {
	if statusCode == 404 || statusCode == 422 {
		return true
	}
	// Fallback text matching when status code is unavailable but gh stderr
	// contains the HTTP code. Treat 404/422 text as no-op as well.
	lower := strings.ToLower(message)
	return strings.Contains(lower, "404") && strings.Contains(lower, "not found") ||
		strings.Contains(lower, "422") && strings.Contains(lower, "already") ||
		strings.Contains(lower, "already_resolved") ||
		strings.Contains(lower, "thread not found")
}

// IsHumanThread reports whether a review was opened by a human reviewer.
// A human reviewer is author.type == User (vs Bot) and login does not match
// the automation allowlist. The allowlist is the single reviewing account
// that posted the prior council finding. Logins ending in "[bot]" are a
// signal, not the definition, but we treat them as a secondary guard.
func IsHumanThread(authorType, authorLogin string, automationAllowlist []string) bool {
	if authorType != "User" {
		// Bot type is not human, even if login lacks [bot].
		if authorType == "Bot" {
			return false
		}
		// Unknown type: fall back to login allowlist check.
	}
	for _, allowed := range automationAllowlist {
		if strings.EqualFold(authorLogin, allowed) {
			return false
		}
	}
	// If author type is User and not in allowlist, it's human.
	// If type is empty/unknown, treat [bot] suffix as non-human signal.
	if strings.HasSuffix(strings.ToLower(authorLogin), "[bot]") {
		return false
	}
	return authorType == "User"
}

// CanResolveThread checks the resolving-actor ownership rule: the authenticated
// gh user must equal both thread.author.login and the prior review author
// before resolving. Returns nil when allowed, error otherwise.
func CanResolveThread(authenticatedUser, threadAuthorLogin, priorReviewAuthorLogin string) error {
	if authenticatedUser == "" {
		return fmt.Errorf("authenticated user is empty: cannot verify thread ownership")
	}
	if !strings.EqualFold(authenticatedUser, threadAuthorLogin) {
		return fmt.Errorf("authenticated user %q does not own thread author %q", authenticatedUser, threadAuthorLogin)
	}
	if !strings.EqualFold(authenticatedUser, priorReviewAuthorLogin) {
		return fmt.Errorf("authenticated user %q does not match prior review author %q", authenticatedUser, priorReviewAuthorLogin)
	}
	return nil
}

// ApprovalAfterReply reports whether a later Approved review from the same
// reviewer exists after the author's reply, per RTH-FR-002. It checks:
//   - review.state == APPROVED (not DISMISSED, not COMMENTED, not CHANGES_REQUESTED)
//   - review is not dismissed after new commits (caller verifies resolve_review_mode
//     descendant check outside this pure function)
//   - review.submitted_at is after reply.created_at
//   - review author equals thread author (same-reviewer condition)
func ApprovalAfterReply(reviewState, reviewAuthor, threadAuthor, reviewSubmittedAt, replyCreatedAt string) bool {
	if reviewState != "APPROVED" {
		return false
	}
	if !strings.EqualFold(reviewAuthor, threadAuthor) {
		return false
	}
	// Lexicographic ISO8601 comparison is valid for fixed-width timestamps.
	if reviewSubmittedAt <= replyCreatedAt {
		return false
	}
	return true
}

// UnresolvedCount counts unresolved threads from a slice of resolved flags.
// The count is fail-closed: callers must report unknown when the fetch fails
// rather than zero (RTH-FR-003).
func UnresolvedCount(isResolved []bool) int {
	count := 0
	for _, resolved := range isResolved {
		if !resolved {
			count++
		}
	}
	return count
}
