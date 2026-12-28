package fieldoutcomes

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Posted states of a finding (openspec/changes/field-outcomes-evidence,
// design D2).
const (
	PostedInline  = "inline"
	PostedSummary = "summary"
	PostedNo      = "no"
	PostedUnknown = "unknown"
)

// Reply forms (design D3).
const (
	ReplyAddressed    = "addressed"
	ReplyFiled        = "filed"
	ReplyAcknowledged = "acknowledged"
	ReplyDeclined     = "declined"
	ReplyOther        = "other"
)

// Diff signals (design D4).
const (
	DiffTouched     = "touched"
	DiffFileTouched = "file-touched"
	DiffUntouched   = "untouched"
	DiffUnknown     = "unknown"
)

// summaryWindow is how long after a dispatch its summary review may be
// submitted (design D2: the backfill's longest run).
const summaryWindow = 3 * time.Hour

// compareFileCap is the most files GitHub's compare lists; a compare
// that long may have left the finding's file out.
const compareFileCap = 300

// Evidence is what GitHub shows about a finding, recorded beside its
// outcome and never changing it (design D1).
type Evidence struct {
	// Posted is inline, summary, no or unknown.
	Posted string `json:"posted"`
	// Reason says why Posted is unknown.
	Reason    string `json:"reason,omitempty"`
	CommentID int64  `json:"comment_id,omitempty"`
	ReviewID  int64  `json:"review_id,omitempty"`
	Reply     *Reply `json:"reply,omitempty"`
	Diff      *Diff  `json:"diff,omitempty"`
	// CouncilLogins are the accounts counted as the council's; empty
	// means any account counted (design D7).
	CouncilLogins []string `json:"council_logins,omitempty"`
}

// Reply is the first reply to a finding's inline comment (design D3).
type Reply struct {
	Form string `json:"form"`
	// Commit is the commit an addressed reply names. CommitInPR says
	// the PR has it, by its SHA or, after a rebase rewrote it, as the
	// PR commit RewrittenAs with the same message.
	Commit      string `json:"commit,omitempty"`
	CommitInPR  bool   `json:"commit_in_pr,omitempty"`
	RewrittenAs string `json:"rewritten_as,omitempty"`
	IssueRepo   string `json:"issue_repo,omitempty"`
	// IssueNumber names the issue of a filed reply; Issue is its state
	// and LookupError why it could not be looked up.
	IssueNumber int    `json:"issue_number,omitempty"`
	Issue       *Issue `json:"issue,omitempty"`
	LookupError string `json:"lookup_error,omitempty"`
}

// Diff is whether the PR's later commits changed a finding's lines
// (design D4).
type Diff struct {
	Signal    string `json:"signal"`
	Reason    string `json:"reason,omitempty"`
	FinalHead string `json:"final_head,omitempty"`
	Merged    bool   `json:"merged"`
}

// PRInfo is a pull request's state and final head.
type PRInfo struct {
	State  string `json:"state"`
	Merged bool   `json:"merged"`
	Head   string `json:"head"`
}

// ReviewComment is one inline review comment or reply.
type ReviewComment struct {
	ID           int64     `json:"id"`
	ReplyTo      int64     `json:"in_reply_to_id,omitempty"`
	Login        string    `json:"login"`
	Path         string    `json:"path"`
	Line         int       `json:"line,omitempty"`
	OriginalLine int       `json:"original_line,omitempty"`
	Body         string    `json:"body"`
	Created      time.Time `json:"created_at"`
}

// Review is one submitted pull request review.
type Review struct {
	ID        int64     `json:"id"`
	Login     string    `json:"login"`
	CommitID  string    `json:"commit_id"`
	Body      string    `json:"body"`
	Submitted time.Time `json:"submitted_at"`
}

// PRData is everything the evidence needs from one pull request.
type PRData struct {
	Info     PRInfo          `json:"info"`
	Comments []ReviewComment `json:"comments"`
	Reviews  []Review        `json:"reviews"`
	// Commits are the PR's commit SHAs, and Messages their messages
	// by SHA.
	Commits  []string          `json:"commits"`
	Messages map[string]string `json:"messages,omitempty"`
}

// Commit is one commit's SHA and message.
type Commit struct {
	SHA     string `json:"sha"`
	Message string `json:"message"`
}

// CompareFile is one file of a compare between two commits.
type CompareFile struct {
	Filename         string `json:"filename"`
	PreviousFilename string `json:"previous_filename,omitempty"`
	Status           string `json:"status"`
	Patch            string `json:"patch,omitempty"`
}

// Compare is the changed files between two commits.
type Compare struct {
	Files []CompareFile `json:"files"`
}

// EvidenceSource answers the GitHub questions evidence needs. Errors
// caused by a rate limit wrap ErrRateLimited.
type EvidenceSource interface {
	PR(repo string, number int) (PRData, error)
	Compare(repo, base, head string) (Compare, error)
	Commit(repo, sha string) (Commit, error)
}

// EvidenceOptions configures AddEvidence.
type EvidenceOptions struct {
	Source EvidenceSource
	// CouncilLogins are the accounts the council posts from; empty
	// counts any account (design D7).
	CouncilLogins []string
	// Lookup looks up an issue named by a filed reply that the triage
	// join did not already look up.
	Lookup IssueLookup
}

// EvidenceStats counts the lookups AddEvidence needed.
type EvidenceStats struct {
	PRs, PRsFailed           int
	Compares, ComparesFailed int
	// Commits counts lookups of commits an addressed reply names that
	// the PR does not have by SHA.
	Commits, CommitsFailed int
	RateLimited            bool
	FirstError             error
}

// reasonRateLimited marks evidence not looked up after a rate limit.
const reasonRateLimited = "rate limited: an earlier evidence lookup hit a GitHub rate limit"

// evidenceRun holds one AddEvidence pass's state.
type evidenceRun struct {
	opts     EvidenceOptions
	logins   map[string]bool
	stats    EvidenceStats
	compares map[[2]string]compareAnswer
	issues   map[string]issueAnswer
	commits  map[string]commitAnswer
	limited  bool
}

type commitAnswer struct {
	c   Commit
	err string
}

type compareAnswer struct {
	c   Compare
	err error
}

type issueAnswer struct {
	iss Issue
	err string
}

// AddEvidence records evidence on every council finding in rows
// (design D1-D7). Triage-only rows get none: they name no reviewed
// head. It never changes an outcome. After a rate limit it makes no
// further lookups and marks the rest unknown.
func AddEvidence(rows []Row, opts EvidenceOptions) EvidenceStats {
	e := &evidenceRun{
		opts:     opts,
		logins:   map[string]bool{},
		compares: map[[2]string]compareAnswer{},
		issues:   map[string]issueAnswer{},
		commits:  map[string]commitAnswer{},
	}
	for _, l := range opts.CouncilLogins {
		e.logins[strings.ToLower(l)] = true
	}
	known := knownIssues(rows)
	for _, idx := range councilRowsByPR(rows) {
		e.addPR(rows, idx, known)
	}
	return e.stats
}

// councilRowsByPR groups the indexes of council rows by PR, in a
// stable order.
func councilRowsByPR(rows []Row) [][]int {
	at := map[prKey]int{}
	var out [][]int
	for i, r := range rows {
		if r.Source == SourceTriage || r.PR <= 0 {
			continue
		}
		k := prKey{r.Repo, r.PR}
		j, ok := at[k]
		if !ok {
			j = len(out)
			at[k] = j
			out = append(out, nil)
		}
		out[j] = append(out[j], i)
	}
	return out
}

// knownIssues indexes the issues the triage join already looked up.
func knownIssues(rows []Row) map[string]Issue {
	out := map[string]Issue{}
	for _, r := range rows {
		if r.Issue != nil {
			out[issueID(r.Issue.Repo, r.Issue.Number)] = *r.Issue
		}
	}
	return out
}

func issueID(repo string, n int) string { return repo + "#" + strconv.Itoa(n) }

// fail records a lookup error, noting a rate limit.
func (e *evidenceRun) fail(err error) {
	if e.stats.FirstError == nil {
		e.stats.FirstError = err
	}
	if errors.Is(err, ErrRateLimited) {
		e.limited = true
		e.stats.RateLimited = true
	}
}

// addPR fetches one PR and records evidence on its rows.
func (e *evidenceRun) addPR(rows []Row, idx []int, known map[string]Issue) {
	r0 := rows[idx[0]]
	if e.limited {
		e.markUnknown(rows, idx, reasonRateLimited)
		return
	}
	e.stats.PRs++
	pr, err := e.opts.Source.PR(r0.Repo, r0.PR)
	if err != nil {
		e.stats.PRsFailed++
		e.fail(err)
		e.markUnknown(rows, idx, "pull request lookup failed: "+err.Error())
		return
	}
	for _, i := range idx {
		rows[i].Evidence = &Evidence{Posted: PostedNo, CouncilLogins: e.opts.CouncilLogins}
	}
	e.markPosted(rows, idx, pr)
	for _, i := range idx {
		ev := rows[i].Evidence
		if ev.CommentID != 0 {
			ev.Reply = e.reply(rows[i], pr, ev.CommentID, known)
		}
		ev.Diff = e.diff(rows[i], pr)
	}
}

// markUnknown gives rows evidence that could not be looked up.
func (e *evidenceRun) markUnknown(rows []Row, idx []int, reason string) {
	for _, i := range idx {
		rows[i].Evidence = &Evidence{
			Posted: PostedUnknown, Reason: reason, CouncilLogins: e.opts.CouncilLogins,
			Diff: &Diff{Signal: DiffUnknown, Reason: reason},
		}
	}
}

// council reports whether login is one of the council's accounts.
func (e *evidenceRun) council(login string) bool {
	return len(e.logins) == 0 || e.logins[strings.ToLower(login)]
}

// markPosted sets each row's posted state: inline by its comment,
// else summary by its dispatch's review (design D2).
func (e *evidenceRun) markPosted(rows []Row, idx []int, pr PRData) {
	var roots []ReviewComment
	for _, c := range pr.Comments {
		if c.ReplyTo == 0 && e.council(c.Login) {
			roots = append(roots, c)
		}
	}
	byDispatch := map[string][]int{}
	var order []string
	for _, i := range idx {
		c := rows[i].CorrelationID
		if _, ok := byDispatch[c]; !ok {
			order = append(order, c)
		}
		byDispatch[c] = append(byDispatch[c], i)
	}
	for _, c := range order {
		for i, ci := range matchComments(rows, byDispatch[c], roots) {
			rows[i].Evidence.Posted = PostedInline
			rows[i].Evidence.CommentID = roots[ci].ID
		}
	}
	for _, i := range idx {
		ev := rows[i].Evidence
		if ev.Posted != PostedInline {
			if id := e.summaryReview(rows[i], pr.Reviews); id != 0 {
				ev.Posted, ev.ReviewID = PostedSummary, id
			}
		}
	}
}

// matchComments pairs rows of one dispatch with root comments on the
// same path, within lineWindow lines and naming the row's severity;
// a comment that contains the start of the description wins, then
// the nearest line. Each comment and row is used once. It returns row
// index to comment index.
func matchComments(rows []Row, idx []int, roots []ReviewComment) map[int]int {
	type pair struct{ row, c, rank, dist int }
	var pairs []pair
	for _, i := range idx {
		r := rows[i]
		if r.File == "" {
			continue
		}
		head := strings.ToLower(prefix(strings.Join(strings.Fields(r.Description), " "), 30))
		for ci, c := range roots {
			d, ok := commentFits(r, c)
			if !ok {
				continue
			}
			rank := 1
			if head != "" && strings.Contains(strings.ToLower(strings.Join(strings.Fields(c.Body), " ")), head) {
				rank = 0
			}
			pairs = append(pairs, pair{i, ci, rank, d})
		}
	}
	sort.SliceStable(pairs, func(a, b int) bool {
		if pairs[a].rank != pairs[b].rank {
			return pairs[a].rank < pairs[b].rank
		}
		return pairs[a].dist < pairs[b].dist
	})
	out := map[int]int{}
	used := map[int]bool{}
	for _, p := range pairs {
		if _, done := out[p.row]; done || used[p.c] {
			continue
		}
		out[p.row] = p.c
		used[p.c] = true
	}
	return out
}

// commentFits reports whether a root comment can be a row's, and how
// many lines apart they are.
func commentFits(r Row, c ReviewComment) (int, bool) {
	if c.Path != r.File {
		return 0, false
	}
	line := c.Line
	if line == 0 {
		line = c.OriginalLine
	}
	d := line - r.Line
	if d < 0 {
		d = -d
	}
	if d > lineWindow {
		return 0, false
	}
	return d, namesWord(prefix(c.Body, 80), r.Severity)
}

// namesWord reports whether text holds word as a whole word, ignoring
// case; an empty word always matches.
func namesWord(text, word string) bool {
	if word == "" {
		return true
	}
	t, w := strings.ToLower(text), strings.ToLower(word)
	for i := strings.Index(t, w); i >= 0; {
		end := i + len(w)
		if (i == 0 || !isWordByte(t[i-1])) && (end == len(t) || !isWordByte(t[end])) {
			return true
		}
		next := strings.Index(t[i+1:], w)
		if next < 0 {
			break
		}
		i += 1 + next
	}
	return false
}

func isWordByte(c byte) bool {
	return c == '_' || ('0' <= c && c <= '9') || ('a' <= c && c <= 'z')
}

// prefix returns s cut to at most n bytes.
func prefix(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// summaryReview returns the id of the earliest council review of the
// row's reviewed head submitted within summaryWindow after its
// dispatch, or 0.
func (e *evidenceRun) summaryReview(r Row, reviews []Review) int64 {
	var best *Review
	for i := range reviews {
		v := &reviews[i]
		if strings.TrimSpace(v.Body) == "" || v.CommitID == "" || v.CommitID != r.HeadSHA || !e.council(v.Login) {
			continue
		}
		if v.Submitted.Before(r.Dispatched) || v.Submitted.After(r.Dispatched.Add(summaryWindow)) {
			continue
		}
		if best == nil || v.Submitted.Before(best.Submitted) {
			best = v
		}
	}
	if best == nil {
		return 0
	}
	return best.ID
}

// reply classifies the first reply to a row's comment.
func (e *evidenceRun) reply(r Row, pr PRData, root int64, known map[string]Issue) *Reply {
	var first *ReviewComment
	for i := range pr.Comments {
		c := &pr.Comments[i]
		if c.ReplyTo != root {
			continue
		}
		if first == nil || c.Created.Before(first.Created) || (c.Created.Equal(first.Created) && c.ID < first.ID) {
			first = c
		}
	}
	if first == nil {
		return nil
	}
	rp := ClassifyReply(first.Body, r.Repo)
	switch rp.Form {
	case ReplyAddressed:
		rp.CommitInPR = commitIn(rp.Commit, pr.Commits)
		if !rp.CommitInPR {
			e.rewritten(r.Repo, rp, pr)
		}
	case ReplyFiled:
		e.lookupIssue(rp, known)
	}
	return rp
}

var (
	replyAddressed = regexp.MustCompile(`(?i)^(addressed|fixed|done)\b`)
	replyFiled     = regexp.MustCompile(`(?i)^(filed as|tracked in|tracking)\b`)
	replyAck       = regexp.MustCompile(`(?i)^(acknowledged|confirmed|noted)\b`)
	replyDeclined  = regexp.MustCompile(`(?i)^(declined|rejected|won['’]t fix)\b`)
	shaRef         = regexp.MustCompile(`(?:^|[^#0-9A-Za-z])([0-9a-f]{7,40})\b`)
	issueRef       = regexp.MustCompile(`(?:([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+))?#([0-9]+)\b`)
	sentenceEnd    = regexp.MustCompile(`\.\s|\n`)
)

// ClassifyReply reads a reply's form from its opening (design D3).
// repo is the PR's repo, used for a bare #N.
func ClassifyReply(body, repo string) *Reply {
	text := strings.TrimSpace(body)
	first := text
	if loc := sentenceEnd.FindStringIndex(text); loc != nil {
		first = text[:loc[0]]
	}
	switch {
	case replyAddressed.MatchString(text):
		if m := shaRef.FindStringSubmatch(first); m != nil {
			return &Reply{Form: ReplyAddressed, Commit: m[1]}
		}
	case replyFiled.MatchString(text):
		if m := issueRef.FindStringSubmatch(first); m != nil {
			n, _ := strconv.Atoi(m[2]) // the pattern admits digits only
			ir := m[1]
			if ir == "" {
				ir = repo
			}
			return &Reply{Form: ReplyFiled, IssueRepo: ir, IssueNumber: n}
		}
	case replyAck.MatchString(text):
		return &Reply{Form: ReplyAcknowledged}
	case replyDeclined.MatchString(text):
		return &Reply{Form: ReplyDeclined}
	}
	return &Reply{Form: ReplyOther}
}

// commitIn reports whether a short SHA names one of commits.
func commitIn(sha string, commits []string) bool {
	for _, c := range commits {
		if strings.HasPrefix(c, sha) {
			return true
		}
	}
	return false
}

// rewritten looks for an addressed reply's commit among the PR's
// commits by its message, for a PR rebased after the reply rewrote
// its SHA. The first PR commit with the same message counts.
func (e *evidenceRun) rewritten(repo string, rp *Reply, pr PRData) {
	if len(pr.Messages) == 0 {
		return
	}
	id := repo + "@" + rp.Commit
	a, ok := e.commits[id]
	if !ok {
		if e.limited {
			a.err = reasonRateLimited
		} else {
			e.stats.Commits++
			c, err := e.opts.Source.Commit(repo, rp.Commit)
			if err != nil {
				e.stats.CommitsFailed++
				e.fail(err)
				a.err = "commit lookup failed: " + err.Error()
			}
			a.c = c
		}
		e.commits[id] = a
	}
	if a.err != "" {
		rp.LookupError = a.err
		return
	}
	want := strings.TrimSpace(a.c.Message)
	if want == "" {
		return
	}
	for _, sha := range pr.Commits {
		if strings.TrimSpace(pr.Messages[sha]) == want {
			rp.CommitInPR, rp.RewrittenAs = true, sha
			return
		}
	}
}

// lookupIssue fills a filed reply's issue state, reusing the triage
// join's answer and this run's cache.
func (e *evidenceRun) lookupIssue(rp *Reply, known map[string]Issue) {
	id := issueID(rp.IssueRepo, rp.IssueNumber)
	if iss, ok := known[id]; ok {
		rp.Issue = &iss
		return
	}
	a, ok := e.issues[id]
	if !ok {
		switch {
		case e.limited:
			a.err = reasonRateLimited
		case e.opts.Lookup == nil:
			a.err = "no issue lookup"
		default:
			iss, err := e.opts.Lookup(rp.IssueRepo, rp.IssueNumber)
			if err != nil {
				a.err = err.Error()
				e.fail(err)
			}
			a.iss = iss
		}
		e.issues[id] = a
	}
	if a.err != "" {
		rp.LookupError = a.err
		return
	}
	iss := a.iss
	rp.Issue = &iss
}

// diff computes a row's diff signal (design D4).
func (e *evidenceRun) diff(r Row, pr PRData) *Diff {
	d := &Diff{Signal: DiffUnknown, FinalHead: pr.Info.Head, Merged: pr.Info.Merged}
	switch {
	case r.File == "":
		d.Reason = "the finding names no file"
		return d
	case r.HeadSHA == "" || pr.Info.Head == "":
		d.Reason = "no reviewed or final head"
		return d
	case r.HeadSHA == pr.Info.Head && strings.EqualFold(pr.Info.State, "open"):
		d.Reason = "no commits after the reviewed head yet"
		return d
	case r.HeadSHA == pr.Info.Head:
		d.Signal = DiffUntouched
		return d
	}
	c, err := e.compare(r.Repo, r.HeadSHA, pr.Info.Head)
	if err != nil {
		d.Reason = err.Error()
		return d
	}
	d.Signal, d.Reason = DiffSignal(c, r.File, r.Line)
	return d
}

// compare fetches a compare once per pair of heads.
func (e *evidenceRun) compare(repo, base, head string) (Compare, error) {
	k := [2]string{repo + "@" + base, head}
	if a, ok := e.compares[k]; ok {
		return a.c, a.err
	}
	var a compareAnswer
	if e.limited {
		a.err = errors.New(reasonRateLimited)
	} else {
		e.stats.Compares++
		c, err := e.opts.Source.Compare(repo, base, head)
		if err != nil {
			e.stats.ComparesFailed++
			e.fail(err)
			a.err = fmt.Errorf("compare failed: %w", err)
		}
		a.c = c
	}
	e.compares[k] = a
	return a.c, a.err
}

// DiffSignal reads a finding's signal from a compare (design D4). It
// returns the signal and, for unknown, the reason.
func DiffSignal(c Compare, file string, line int) (string, string) {
	f := compareFile(c, file)
	switch {
	case f == nil && len(c.Files) >= compareFileCap:
		return DiffUnknown, fmt.Sprintf("the compare lists %d files and may have cut the finding's", len(c.Files))
	case f == nil:
		return DiffUntouched, ""
	case f.Status == "removed" || (f.PreviousFilename == file && f.Filename != file):
		return DiffTouched, ""
	case line == 0:
		return DiffFileTouched, ""
	case f.Patch == "":
		return DiffUnknown, "the compare omitted the patch for " + file
	case hunksTouch(f.Patch, line):
		return DiffTouched, ""
	default:
		return DiffFileTouched, ""
	}
}

// compareFile returns the compare's entry for file, by its name or
// its name before a rename, or nil.
func compareFile(c Compare, file string) *CompareFile {
	for i := range c.Files {
		if c.Files[i].Filename == file || c.Files[i].PreviousFilename == file {
			return &c.Files[i]
		}
	}
	return nil
}

var hunkHeader = regexp.MustCompile(`(?m)^@@ -([0-9]+)(?:,([0-9]+))? \+[0-9]+(?:,[0-9]+)? @@`)

// hunksTouch reports whether any hunk's old-side lines overlap line
// within lineWindow. A hunk that only adds lines touches the line it
// follows.
func hunksTouch(patch string, line int) bool {
	for _, m := range hunkHeader.FindAllStringSubmatch(patch, -1) {
		start, _ := strconv.Atoi(m[1]) // the pattern admits digits only
		count := 1
		if m[2] != "" {
			count, _ = strconv.Atoi(m[2])
		}
		end := start + count - 1
		if count == 0 {
			end = start
		}
		if start <= line+lineWindow && end >= line-lineWindow {
			return true
		}
	}
	return false
}
