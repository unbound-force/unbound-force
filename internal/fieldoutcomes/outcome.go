package fieldoutcomes

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// lineWindow is how far apart a finding's line and a triage item's
// line may be and still match (design D2).
const lineWindow = 3

// RowKey is a row's identity across runs and machines: the dispatch
// correlation id plus a hash of severity, file, line and description
// (design D4).
func RowKey(r Row) string {
	h := sha256.Sum256([]byte(strings.Join([]string{
		r.Severity, r.File, strconv.Itoa(r.Line), r.Description,
	}, "\x00")))
	return r.CorrelationID + ":" + hex.EncodeToString(h[:8])
}

type prKey struct {
	repo string
	pr   int
}

// notLookedUp is the lookup error of issues skipped after a rate
// limit.
const notLookedUp = "not looked up: an earlier lookup was rate limited"

// TriageRowKey is the key of a triage-only row: its repo, PR and
// review thread (design D9). Every round's triage of one thread
// gives the same key.
func TriageRowKey(repo string, pr int, threadID string) string {
	h := sha256.Sum256([]byte(threadID))
	return SourceTriage + ":" + repo + "#" + strconv.Itoa(pr) + ":" + hex.EncodeToString(h[:8])
}

// triageRow is the row for a triage item with no council dispatch
// to match against (design D9): the review comment it triaged,
// attributed to the reviewer the item names.
func triageRow(t *triageRecord, it triageItem) Row {
	r := Row{
		Source:     SourceTriage,
		Key:        TriageRowKey(t.Repo, t.PR, it.ThreadID),
		Repo:       t.Repo,
		PR:         t.PR,
		Dispatched: t.Written,
		Category:   it.Classification,
		File:       it.File,
		Line:       it.Line,
		Reviewers:  []Reviewer{{Agent: it.Reviewer, Role: it.ReviewerRole}},
		Triage:     triageOf(t, it),
	}
	return r
}

// triageOf is the Triage a row records for item it of t.
func triageOf(t *triageRecord, it triageItem) *Triage {
	tr := &Triage{
		Artifact:  t.Path,
		ThreadID:  it.ThreadID,
		Reviewer:  it.Reviewer,
		Decision:  strings.ToLower(it.Decision),
		CommitSHA: it.CommitSHA,
	}
	tr.IssueRepo, tr.IssueNumber = it.filedIssue(t.Repo)
	return tr
}

// botSuffix ends the login of a GitHub App account.
const botSuffix = "[bot]"

// mergeBotSpellings gives the triage-only rows at idx one name per
// GitHub App: triage records name an App reviewer both with and
// without its "[bot]" suffix, so a bare name is given the suffix
// when another triage-only row spells it so. A bare name never
// spelled with the suffix is left as it is. Triage.Reviewer keeps
// the spelling the triage record used.
func mergeBotSpellings(rows []Row, idx map[string]int) {
	bots := map[string]bool{}
	for _, i := range idx {
		for _, rv := range rows[i].Reviewers {
			if strings.HasSuffix(rv.Agent, botSuffix) {
				bots[rv.Agent] = true
			}
		}
	}
	for _, i := range idx {
		for j, rv := range rows[i].Reviewers {
			if rv.Agent != "" && bots[rv.Agent+botSuffix] {
				rows[i].Reviewers[j].Agent = rv.Agent + botSuffix
			}
		}
	}
}

// Join matches triage items to findings and labels every row. A
// triage with no council dispatch at or before it for its PR adds a
// triage-only row per item instead (design D9); a later round's
// item replaces an earlier one of the same thread, and a reviewer
// named both with and without "[bot]" gets the "[bot]" name. It looks up each
// filed issue once through lookup. A failed lookup labels that
// issue's rows LookupFailed instead of stopping, and after a
// rate-limit failure no further lookups are made. Rows keep their
// order, with triage-only rows after them; triage records are
// applied oldest first, so a later triage of the same dispatch
// wins. It returns the rows, which share rows' backing array only
// when no triage-only row was added.
func Join(rows []Row, triages []*triageRecord, lookup IssueLookup) ([]Row, LookupStats) {
	byPR := map[prKey][]int{}
	for i, r := range rows {
		k := prKey{r.Repo, r.PR}
		byPR[k] = append(byPR[k], i)
	}
	triaged := map[prKey]bool{}
	triageOnly := map[string]int{}
	sort.SliceStable(triages, func(a, b int) bool { return triages[a].Written.Before(triages[b].Written) })
	for _, t := range triages {
		k := prKey{t.Repo, t.PR}
		triaged[k] = true
		corr := answeredDispatch(rows, byPR[k], t)
		if corr == "" {
			for _, it := range t.Items {
				r := triageRow(t, it)
				if i, ok := triageOnly[r.Key]; ok {
					rows[i] = r
					continue
				}
				triageOnly[r.Key] = len(rows)
				rows = append(rows, r)
			}
			continue
		}
		var cands []int
		for _, i := range byPR[k] {
			if rows[i].CorrelationID == corr {
				cands = append(cands, i)
			}
		}
		for item, row := range matchItems(rows, cands, t.Items) {
			rows[row].Triage = triageOf(t, t.Items[item])
			rows[row].Issue = nil
		}
	}
	mergeBotSpellings(rows, triageOnly)
	type answer struct {
		iss Issue
		err string
	}
	cache := map[string]answer{}
	var stats LookupStats
	limited := false
	for i := range rows {
		r := &rows[i]
		if r.Triage == nil {
			if triaged[prKey{r.Repo, r.PR}] {
				r.Outcome = Unmatched
			} else {
				r.Outcome = Untriaged
			}
			continue
		}
		if r.Triage.IssueNumber > 0 && !settledInPR(r.Triage) {
			id := fmt.Sprintf("%s#%d", r.Triage.IssueRepo, r.Triage.IssueNumber)
			a, ok := cache[id]
			if !ok {
				stats.Issues++
				if limited {
					a.err = notLookedUp
				} else {
					stats.Calls++
					iss, err := lookup(r.Triage.IssueRepo, r.Triage.IssueNumber)
					if err != nil {
						a.err = err.Error()
						limited = errors.Is(err, ErrRateLimited)
						if stats.FirstError == nil {
							stats.FirstError = fmt.Errorf("look up issue %s: %w", id, err)
						}
					}
					a.iss = iss
				}
				if a.err != "" {
					stats.Failed++
				}
				cache[id] = a
			}
			if a.err != "" {
				r.Outcome = LookupFailed
				r.LookupError = a.err
				continue
			}
			iss := a.iss
			r.Issue = &iss
		}
		r.Outcome = Label(r.Triage, r.Issue)
	}
	return rows, stats
}

// answeredDispatch returns the correlation id of the dispatch a
// triage answers: the one it records, when that dispatch was
// collected for the same repo and PR, and otherwise the newest
// dispatch written no later than the triage
// (openspec/changes/triage-dispatch-link, design D3).
func answeredDispatch(rows []Row, idx []int, t *triageRecord) string {
	if t.DispatchID != "" {
		for _, i := range idx {
			if rows[i].CorrelationID == t.DispatchID {
				return t.DispatchID
			}
		}
	}
	return latestDispatch(rows, idx, t)
}

// latestDispatch returns the correlation id of the newest dispatch
// among idx written no later than the triage.
func latestDispatch(rows []Row, idx []int, t *triageRecord) string {
	best := -1
	for _, i := range idx {
		if rows[i].Dispatched.After(t.Written) {
			continue
		}
		if best < 0 || rows[i].Dispatched.After(rows[best].Dispatched) {
			best = i
		}
	}
	if best < 0 {
		return ""
	}
	return rows[best].CorrelationID
}

// matchItems pairs triage items with candidate rows on the same file
// within lineWindow lines, nearest first; each item and each row is
// used once. It returns item index to row index.
func matchItems(rows []Row, cands []int, items []triageItem) map[int]int {
	type pair struct{ item, row, dist int }
	var pairs []pair
	for ii, it := range items {
		if it.File == "" {
			continue
		}
		for _, ri := range cands {
			r := rows[ri]
			if r.File != it.File {
				continue
			}
			d := r.Line - it.Line
			if d < 0 {
				d = -d
			}
			if d <= lineWindow {
				pairs = append(pairs, pair{ii, ri, d})
			}
		}
	}
	sort.SliceStable(pairs, func(a, b int) bool { return pairs[a].dist < pairs[b].dist })
	out := map[int]int{}
	used := map[int]bool{}
	for _, p := range pairs {
		if _, done := out[p.item]; done || used[p.row] {
			continue
		}
		out[p.item] = p.row
		used[p.row] = true
	}
	return out
}

// settledInPR reports whether the triage decision alone settles the
// outcome, so no issue lookup is needed.
func settledInPR(t *Triage) bool {
	return t.Decision == "reject" || ((t.Decision == "accept" || t.Decision == "modify") && t.CommitSHA != "")
}

// Label applies the outcome precedence of design D3 to a triaged
// finding. A triaged finding no earlier rule fits, such as a reply,
// an ask, or an accept with no commit, is Acknowledged.
func Label(t *Triage, iss *Issue) Outcome {
	switch {
	case (t.Decision == "accept" || t.Decision == "modify") && t.CommitSHA != "":
		return FixedInPR
	case t.Decision == "reject":
		return Declined
	case iss == nil:
		return Acknowledged
	case iss.State == "CLOSED" && iss.Reason == "NOT_PLANNED":
		return Declined
	case iss.State == "CLOSED" && iss.Reason == "COMPLETED" &&
		(iss.Closer == "Commit" || (iss.Closer == "PullRequest" && iss.ClosingPRMerged)):
		return FixedLater
	case iss.State == "CLOSED":
		return ClosedOther
	default:
		return Open
	}
}

// Merge returns one row per key from the given datasets, keeping the
// first row seen for each key, in a stable order. A LookupFailed row
// is replaced by a later row of the same key with any other outcome,
// so a run that reached GitHub wins over one that did not; a row
// without evidence is replaced by one with it, unless that would
// bring back a LookupFailed outcome.
func Merge(sets ...[]Row) []Row {
	at := map[string]int{}
	var out []Row
	for _, set := range sets {
		for _, r := range set {
			i, seen := at[r.Key]
			if !seen {
				at[r.Key] = len(out)
				out = append(out, r)
				continue
			}
			if replaces(out[i], r) {
				out[i] = r
			}
		}
	}
	SortRows(out)
	return out
}

// replaces reports whether a later copy r of a row should replace the
// kept one.
func replaces(kept, r Row) bool {
	if kept.Outcome == LookupFailed && r.Outcome != LookupFailed {
		return true
	}
	if r.Outcome == LookupFailed && kept.Outcome != LookupFailed {
		return false
	}
	return kept.Evidence == nil && r.Evidence != nil
}

// SortRows orders rows by repo, PR, dispatch time and key.
func SortRows(rows []Row) {
	sort.SliceStable(rows, func(a, b int) bool {
		x, y := rows[a], rows[b]
		if x.Repo != y.Repo {
			return x.Repo < y.Repo
		}
		if x.PR != y.PR {
			return x.PR < y.PR
		}
		if !x.Dispatched.Equal(y.Dispatched) {
			return x.Dispatched.Before(y.Dispatched)
		}
		return x.Key < y.Key
	})
}
