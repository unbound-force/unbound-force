// Package fieldoutcomes labels the real-world outcome of each review
// council finding from the artifacts the fleet's checkouts keep:
// council dispatch artifacts (schemas/review-dispatch) give the
// findings and the reviewer runs behind them, feedback-triage
// artifacts (schemas/feedback-triage) give the triage decision on
// each posted finding, and an issue lookup gives the fate of any
// issue filed from one (openspec/changes/council-field-outcomes).
package fieldoutcomes

import (
	"errors"
	"time"
)

// Outcome is the label a finding gets. Labels are applied in the
// precedence order of Outcomes (design D3).
type Outcome string

// The outcome labels, in precedence order.
const (
	FixedInPR    Outcome = "fixed-in-pr"
	Declined     Outcome = "declined"
	FixedLater   Outcome = "fixed-later"
	ClosedOther  Outcome = "closed-other"
	Open         Outcome = "open"
	LookupFailed Outcome = "lookup-failed"
	Acknowledged Outcome = "acknowledged"
	Untriaged    Outcome = "untriaged"
	Unmatched    Outcome = "unmatched"
)

// Outcomes lists every label in precedence order.
var Outcomes = []Outcome{
	FixedInPR, Declined, FixedLater, ClosedOther,
	Open, LookupFailed, Acknowledged, Untriaged, Unmatched,
}

// ErrRateLimited marks an IssueLookup error caused by a GitHub rate
// limit. After one, Join makes no further lookups in that run
// (openspec/changes/council-field-outcomes, design D8).
var ErrRateLimited = errors.New("rate limited")

// Reviewer is one council run that raised a finding, or, on a
// triage-only row, the reviewer a triage item names.
type Reviewer struct {
	Agent    string `json:"agent"`
	Model    string `json:"model"`
	Provider string `json:"provider,omitempty"`
	// Role is the triage item's reviewer_role (bot, human), on a
	// triage-only row.
	Role string `json:"role,omitempty"`
}

// SourceTriage marks a triage-only row: a review comment known from a
// feedback-triage item alone, with no council dispatch at or before
// the triage for its PR (design D9). A row with no source is a
// council finding from a dispatch artifact.
const SourceTriage = "triage"

// Issue is the state of an issue filed from a finding, as an
// IssueLookup returns it.
type Issue struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	// State is OPEN or CLOSED.
	State string `json:"state"`
	// Reason is GitHub's state reason: COMPLETED, NOT_PLANNED,
	// DUPLICATE or empty.
	Reason string `json:"reason,omitempty"`
	// Closer is PullRequest, Commit or empty when the issue was
	// closed by hand or is open.
	Closer string `json:"closer,omitempty"`
	// ClosingPR is the number of the closing pull request, when
	// Closer is PullRequest.
	ClosingPR int `json:"closing_pr,omitempty"`
	// ClosingPRMerged reports whether that pull request merged.
	ClosingPRMerged bool `json:"closing_pr_merged,omitempty"`
}

// IssueLookup returns the state of an issue.
type IssueLookup func(repo string, number int) (Issue, error)

// Triage is the triage decision a finding was matched to.
type Triage struct {
	Artifact  string `json:"artifact"`
	ThreadID  string `json:"thread_id"`
	Reviewer  string `json:"reviewer"`
	Decision  string `json:"decision"`
	CommitSHA string `json:"commit_sha,omitempty"`
	// IssueRepo and IssueNumber name the filed issue, if any.
	IssueRepo   string `json:"issue_repo,omitempty"`
	IssueNumber int    `json:"issue_number,omitempty"`
}

// Row is one council finding, or one triage-only review comment
// (Source SourceTriage), with its outcome and the sources the
// outcome came from. A triage-only row has no correlation id, head
// SHA, severity or description; its Dispatched is when it was
// triaged and its Category the triage classification.
type Row struct {
	Source        string    `json:"source,omitempty"`
	Key           string    `json:"key"`
	CorrelationID string    `json:"correlation_id"`
	Repo          string    `json:"repo"`
	PR            int       `json:"pr"`
	HeadSHA       string    `json:"head_sha"`
	Dispatched    time.Time `json:"dispatched"`
	Severity      string    `json:"severity"`
	Category      string    `json:"category"`
	File          string    `json:"file"`
	Line          int       `json:"line"`
	Description   string    `json:"description"`
	// Action and Effort are the finding's verdict (act-now, defer or
	// dont-act; S, M or L), empty when the finding has none. They are
	// not part of Key.
	Action    string     `json:"action,omitempty"`
	Effort    string     `json:"effort,omitempty"`
	Reviewers []Reviewer `json:"reviewers"`
	Dispatch  string     `json:"dispatch_artifact"`
	Outcome   Outcome    `json:"outcome"`
	Triage    *Triage    `json:"triage,omitempty"`
	Issue     *Issue     `json:"issue,omitempty"`
	// LookupError is why the filed issue could not be looked up,
	// when Outcome is LookupFailed.
	LookupError string `json:"lookup_error,omitempty"`
	// Evidence is what GitHub shows about the finding, when collected
	// with evidence (openspec/changes/field-outcomes-evidence).
	Evidence *Evidence `json:"evidence,omitempty"`
}

// LookupStats counts the issue lookups a Join needed.
type LookupStats struct {
	// Issues is the number of distinct issues that needed a lookup.
	Issues int
	// Failed is the number of those that could not be looked up,
	// including those not tried after a rate limit.
	Failed int
	// Calls is the number of lookups made.
	Calls int
	// FirstError is the first lookup error, if any.
	FirstError error
}

// Skips counts the artifacts and items left out, by reason.
type Skips map[string]int

// Add merges other into s.
func (s Skips) Add(other Skips) {
	for k, v := range other {
		s[k] += v
	}
}
