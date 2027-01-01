package fieldoutcomes

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeSource answers from maps and counts calls.
type fakeSource struct {
	prs      map[string]PRData
	compares map[string]Compare
	prErr    map[string]error
	cmpErr   error
	commits  map[string]Commit
	commErr  error
	calls    int
}

func (f *fakeSource) Commit(repo, sha string) (Commit, error) {
	f.calls++
	if f.commErr != nil {
		return Commit{}, f.commErr
	}
	c, ok := f.commits[repo+"@"+sha]
	if !ok {
		return Commit{}, errors.New("not found")
	}
	return c, nil
}

func (f *fakeSource) PR(repo string, n int) (PRData, error) {
	f.calls++
	k := fmt.Sprintf("%s#%d", repo, n)
	if err := f.prErr[k]; err != nil {
		return PRData{}, err
	}
	pr, ok := f.prs[k]
	if !ok {
		return PRData{}, errors.New("not found")
	}
	return pr, nil
}

func (f *fakeSource) Compare(repo, base, head string) (Compare, error) {
	f.calls++
	if f.cmpErr != nil {
		return Compare{}, f.cmpErr
	}
	return f.compares[base+"..."+head], nil
}

var evT0 = time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

func evRow(corr, file string, line int, sev, desc string) Row {
	return Row{
		Key: corr + file + fmt.Sprint(line), CorrelationID: corr, Repo: "acme/widget", PR: 7,
		HeadSHA: "aaaaaaa1", Dispatched: evT0, Severity: sev, File: file, Line: line,
		Description: desc, Outcome: Untriaged,
	}
}

func basePR() PRData {
	return PRData{
		Info:    PRInfo{State: "closed", Merged: true, Head: "bbbbbbb2"},
		Commits: []string{"aaaaaaa1000", "33440da344f3", "bbbbbbb2000"},
		Messages: map[string]string{
			"aaaaaaa1000":  "feat: first",
			"33440da344f3": "fix: guard the cache\n\nBody.",
			"bbbbbbb2000":  "test: cover the guard",
		},
	}
}

func evSummary(login string, after time.Duration) Review {
	return Review{ID: 900, Login: login, CommitID: "aaaaaaa1", Body: "## Council Review", Submitted: evT0.Add(after)}
}

func TestAddEvidence_PostedStates(t *testing.T) {
	inline := ReviewComment{ID: 11, Login: "council-bot", Path: "a.go", Line: 41,
		Body: "**HIGH (adversary)**: The scrub follows symlinks", Created: evT0.Add(time.Minute)}
	cases := []struct {
		name    string
		logins  []string
		rows    []Row
		pr      func(*PRData)
		want    []string
		comment int64
		review  int64
	}{
		{"inline", []string{"council-bot"}, []Row{evRow("c1", "a.go", 40, "HIGH", "The scrub follows symlinks")},
			func(p *PRData) { p.Comments = []ReviewComment{inline} }, []string{PostedInline}, 11, 0},
		{"inline comment by someone else", []string{"council-bot"}, []Row{evRow("c1", "a.go", 40, "HIGH", "x")},
			func(p *PRData) { c := inline; c.Login = "bob"; p.Comments = []ReviewComment{c} }, []string{PostedNo}, 0, 0},
		{"severity must match", nil, []Row{evRow("c1", "a.go", 40, "LOW", "x")},
			func(p *PRData) { p.Comments = []ReviewComment{inline} }, []string{PostedNo}, 0, 0},
		{"folded into the summary", []string{"council-bot"}, []Row{evRow("c1", "a.go", 40, "HIGH", "x")},
			func(p *PRData) { p.Reviews = []Review{evSummary("council-bot", 4*time.Minute)} }, []string{PostedSummary}, 0, 900},
		{"verdict from the author's listed account", []string{"council-bot", "Alice"}, []Row{evRow("c1", "a.go", 40, "HIGH", "x")},
			func(p *PRData) { p.Reviews = []Review{evSummary("alice", 4*time.Minute)} }, []string{PostedSummary}, 0, 900},
		{"someone else's review of the same head", []string{"council-bot"}, []Row{evRow("c1", "a.go", 40, "HIGH", "x")},
			func(p *PRData) { p.Reviews = []Review{evSummary("bob", 20*time.Minute)} }, []string{PostedNo}, 0, 0},
		{"no accounts set", nil, []Row{evRow("c1", "a.go", 40, "HIGH", "x")},
			func(p *PRData) { p.Reviews = []Review{evSummary("bob", 20*time.Minute)} }, []string{PostedSummary}, 0, 900},
		{"review before the dispatch", nil, []Row{evRow("c1", "a.go", 40, "HIGH", "x")},
			func(p *PRData) { p.Reviews = []Review{evSummary("bob", -time.Minute)} }, []string{PostedNo}, 0, 0},
		{"review after the window", nil, []Row{evRow("c1", "a.go", 40, "HIGH", "x")},
			func(p *PRData) { p.Reviews = []Review{evSummary("bob", 4*time.Hour)} }, []string{PostedNo}, 0, 0},
		{"review of another head or empty", nil, []Row{evRow("c1", "a.go", 40, "HIGH", "x")},
			func(p *PRData) {
				a, b := evSummary("bob", time.Minute), evSummary("bob", time.Minute)
				a.CommitID, b.Body = "ccccccc3", " "
				p.Reviews = []Review{a, b}
			}, []string{PostedNo}, 0, 0},
		{"two findings, one comment", []string{"council-bot"},
			[]Row{evRow("c1", "a.go", 40, "HIGH", "The scrub follows symlinks"), evRow("c1", "a.go", 42, "HIGH", "Another thing entirely")},
			func(p *PRData) {
				p.Comments = []ReviewComment{inline}
				p.Reviews = []Review{evSummary("council-bot", time.Minute)}
			}, []string{PostedInline, PostedSummary}, 11, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pr := basePR()
			tc.pr(&pr)
			src := &fakeSource{prs: map[string]PRData{"acme/widget#7": pr}, compares: map[string]Compare{}}
			st := AddEvidence(tc.rows, EvidenceOptions{Source: src, CouncilLogins: tc.logins})
			for i, w := range tc.want {
				if got := tc.rows[i].Evidence.Posted; got != w {
					t.Errorf("row %d posted = %q, want %q", i, got, w)
				}
			}
			ev := tc.rows[0].Evidence
			if ev.CommentID != tc.comment || ev.ReviewID != tc.review {
				t.Errorf("comment, review = %d, %d; want %d, %d", ev.CommentID, ev.ReviewID, tc.comment, tc.review)
			}
			if tc.rows[0].Outcome != Untriaged {
				t.Errorf("outcome changed to %q", tc.rows[0].Outcome)
			}
			if st.PRs != 1 || st.PRsFailed != 0 {
				t.Errorf("stats = %+v", st)
			}
		})
	}
}

func TestAddEvidence_EarliestSummaryAndOriginalLine(t *testing.T) {
	rows := []Row{evRow("c1", "a.go", 40, "HIGH", "x"), evRow("c1", "b.go", 9, "LOW", "y")}
	pr := basePR()
	late, early := evSummary("bot", 30*time.Minute), evSummary("bot", 5*time.Minute)
	late.ID, early.ID = 2, 1
	pr.Reviews = []Review{late, early}
	pr.Comments = []ReviewComment{{ID: 5, Login: "bot", Path: "b.go", OriginalLine: 10, Body: "**LOW**: y"}}
	st := AddEvidence(rows, EvidenceOptions{Source: &fakeSource{prs: map[string]PRData{"acme/widget#7": pr}}})
	if rows[0].Evidence.ReviewID != 1 {
		t.Errorf("summary review = %d, want the earliest (1)", rows[0].Evidence.ReviewID)
	}
	if rows[1].Evidence.Posted != PostedInline || rows[1].Evidence.CommentID != 5 {
		t.Errorf("original_line match = %+v", rows[1].Evidence)
	}
	if st.PRs != 1 || st.PRsFailed != 0 {
		t.Errorf("stats = %+v", st)
	}
}

func TestAddEvidence_Replies(t *testing.T) {
	root := ReviewComment{ID: 11, Login: "bot", Path: "a.go", Line: 40, Body: "**HIGH**: x", Created: evT0}
	reply := func(id int64, body string, after time.Duration) ReviewComment {
		return ReviewComment{ID: id, ReplyTo: 11, Login: "alice", Body: body, Created: evT0.Add(after)}
	}
	cases := []struct {
		name    string
		replies []ReviewComment
		known   *Issue
		lookup  IssueLookup
		check   func(t *testing.T, r *Reply)
	}{
		{"no reply", nil, nil, nil, func(t *testing.T, r *Reply) {
			if r != nil {
				t.Errorf("reply = %+v, want none", r)
			}
		}},
		{"first reply wins, commit in PR", []ReviewComment{reply(13, "Noted.", 2*time.Minute), reply(12, "Addressed in `33440da`: fixed", time.Minute)}, nil, nil,
			func(t *testing.T, r *Reply) {
				if r.Form != ReplyAddressed || r.Commit != "33440da" || !r.CommitInPR {
					t.Errorf("reply = %+v", r)
				}
			}},
		{"addressed with a commit outside the PR", []ReviewComment{reply(12, "Addressed in `deadbee`: fixed", time.Minute)}, nil, nil,
			func(t *testing.T, r *Reply) {
				if r.Form != ReplyAddressed || r.CommitInPR {
					t.Errorf("reply = %+v", r)
				}
			}},
		{"filed, issue known from triage", []ReviewComment{reply(12, "Filed as #401: tracks it", time.Minute)},
			&Issue{Repo: "acme/widget", Number: 401, State: "OPEN"}, nil,
			func(t *testing.T, r *Reply) {
				if r.Form != ReplyFiled || r.Issue == nil || r.Issue.State != "OPEN" {
					t.Errorf("reply = %+v", r)
				}
			}},
		{"filed, looked up", []ReviewComment{reply(12, "Tracked in acme/docs#9.", time.Minute)}, nil,
			func(repo string, n int) (Issue, error) { return Issue{Repo: repo, Number: n, State: "CLOSED"}, nil },
			func(t *testing.T, r *Reply) {
				if r.IssueRepo != "acme/docs" || r.IssueNumber != 9 || r.Issue == nil || r.Issue.State != "CLOSED" {
					t.Errorf("reply = %+v", r)
				}
			}},
		{"filed, lookup fails", []ReviewComment{reply(12, "Filed as #5", time.Minute)}, nil,
			func(string, int) (Issue, error) { return Issue{}, errors.New("boom") },
			func(t *testing.T, r *Reply) {
				if r.LookupError != "boom" || r.Issue != nil {
					t.Errorf("reply = %+v", r)
				}
			}},
		{"filed, no lookup", []ReviewComment{reply(12, "Filed as #5", time.Minute)}, nil, nil,
			func(t *testing.T, r *Reply) {
				if r.LookupError == "" {
					t.Errorf("reply = %+v, want a lookup error", r)
				}
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row := evRow("c1", "a.go", 40, "HIGH", "x")
			row.Issue = tc.known
			pr := basePR()
			pr.Comments = append([]ReviewComment{root}, tc.replies...)
			rows := []Row{row}
			st := AddEvidence(rows, EvidenceOptions{Source: &fakeSource{prs: map[string]PRData{"acme/widget#7": pr}}, Lookup: tc.lookup})
			tc.check(t, rows[0].Evidence.Reply)
			if st.PRs != 1 || st.PRsFailed != 0 {
				t.Errorf("stats = %+v", st)
			}
		})
	}
}

func TestAddEvidence_RewrittenCommit(t *testing.T) {
	root := ReviewComment{ID: 11, Login: "bot", Path: "a.go", Line: 40, Body: "**HIGH**: x", Created: evT0}
	replied := func(sha string) ReviewComment {
		return ReviewComment{ID: 12, ReplyTo: 11, Login: "alice", Body: "Addressed in `" + sha + "`: fixed", Created: evT0.Add(time.Minute)}
	}
	cases := []struct {
		name      string
		sha       string
		commits   map[string]Commit
		commErr   error
		noMsgs    bool
		inPR      bool
		rewritten string
		lookupErr string
		lookups   int
	}{
		{"same message after a rebase", "e95ab7e", map[string]Commit{"acme/widget@e95ab7e": {SHA: "e95ab7e7000", Message: "fix: guard the cache\n\nBody.\n"}},
			nil, false, true, "33440da344f3", "", 1},
		{"no PR commit with its message", "e95ab7e", map[string]Commit{"acme/widget@e95ab7e": {SHA: "e95ab7e7000", Message: "fix: something else"}},
			nil, false, false, "", "", 1},
		{"empty message never matches", "e95ab7e", map[string]Commit{"acme/widget@e95ab7e": {SHA: "e95ab7e7000"}},
			nil, false, false, "", "", 1},
		{"commit lookup fails", "e95ab7e", nil, errors.New("gone"), false, false, "", "commit lookup failed: gone", 1},
		{"in the PR by SHA needs no lookup", "33440da", nil, nil, false, true, "", "", 0},
		{"no messages kept, no lookup", "e95ab7e", nil, nil, true, false, "", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pr := basePR()
			if tc.noMsgs {
				pr.Messages = nil
			}
			pr.Comments = []ReviewComment{root, replied(tc.sha)}
			// two findings on one comment's lines share a lookup.
			rows := []Row{evRow("c1", "a.go", 40, "HIGH", "x"), evRow("c2", "a.go", 40, "HIGH", "x")}
			pr.Comments = append(pr.Comments, ReviewComment{ID: 21, Login: "bot", Path: "a.go", Line: 40, Body: "**HIGH**: x", Created: evT0},
				ReviewComment{ID: 22, ReplyTo: 21, Login: "alice", Body: replied(tc.sha).Body, Created: evT0.Add(time.Minute)})
			src := &fakeSource{prs: map[string]PRData{"acme/widget#7": pr}, commits: tc.commits, commErr: tc.commErr}
			st := AddEvidence(rows, EvidenceOptions{Source: src})
			for _, r := range rows {
				rp := r.Evidence.Reply
				if rp == nil {
					t.Fatalf("no reply: %+v", r.Evidence)
				}
				if rp.CommitInPR != tc.inPR || rp.RewrittenAs != tc.rewritten || rp.LookupError != tc.lookupErr {
					t.Errorf("reply = %+v", rp)
				}
			}
			if st.Commits != tc.lookups {
				t.Errorf("commit lookups = %d, want %d", st.Commits, tc.lookups)
			}
			if tc.commErr != nil && (st.CommitsFailed != 1 || st.FirstError == nil) {
				t.Errorf("stats = %+v", st)
			}
		})
	}
}

func TestAddEvidence_RewrittenCommitRateLimited(t *testing.T) {
	pr := basePR()
	pr.Comments = []ReviewComment{
		{ID: 11, Login: "bot", Path: "a.go", Line: 40, Body: "**HIGH**: x", Created: evT0},
		{ID: 12, ReplyTo: 11, Login: "alice", Body: "Addressed in `e95ab7e`: fixed", Created: evT0.Add(time.Minute)},
		{ID: 21, Login: "bot", Path: "a.go", Line: 50, Body: "**HIGH**: y", Created: evT0},
		{ID: 22, ReplyTo: 21, Login: "alice", Body: "Addressed in `f00dfee`: fixed", Created: evT0.Add(time.Minute)},
	}
	rows := []Row{evRow("c1", "a.go", 40, "HIGH", "x"), evRow("c1", "a.go", 50, "HIGH", "y")}
	src := &fakeSource{prs: map[string]PRData{"acme/widget#7": pr}, commErr: fmt.Errorf("gh: %w", ErrRateLimited)}
	st := AddEvidence(rows, EvidenceOptions{Source: src})
	if !st.RateLimited || st.Commits != 1 {
		t.Errorf("stats = %+v", st)
	}
	errs := []string{rows[0].Evidence.Reply.LookupError, rows[1].Evidence.Reply.LookupError}
	if !strings.HasPrefix(errs[0], "commit lookup failed") && !strings.HasPrefix(errs[1], "commit lookup failed") {
		t.Errorf("lookup errors = %q", errs)
	}
	if errs[0] != reasonRateLimited && errs[1] != reasonRateLimited {
		t.Errorf("lookup errors = %q, want one skipped after the limit", errs)
	}
}

func TestNamesWord(t *testing.T) {
	for _, tc := range []struct {
		text, word string
		want       bool
	}{
		{"**HIGH (adversary)**: x", "high", true},
		{"The scrub follows symlinks", "LOW", false},
		{"follows, then LOW", "low", true},
		{"LOW_x", "low", false},
		{"anything", "", true},
		{"LOW", "low", true},
	} {
		if got := namesWord(tc.text, tc.word); got != tc.want {
			t.Errorf("namesWord(%q, %q) = %v", tc.text, tc.word, got)
		}
	}
}

func TestClassifyReply(t *testing.T) {
	cases := []struct {
		body, form, commit, repo string
		n                        int
	}{
		{"Addressed in `33440da`: ScrubPerl now lstats", ReplyAddressed, "33440da", "", 0},
		{"Fixed in a861d143.", ReplyAddressed, "a861d143", "", 0},
		{"Done — see 0123abcd", ReplyAddressed, "0123abcd", "", 0},
		{"Addressed by the documentation issue: #1537", ReplyOther, "", "", 0},
		{"Addressed. Later 33440da", ReplyOther, "", "", 0},
		{"Filed as #401: Tracks it", ReplyFiled, "", "acme/widget", 401},
		{"Tracking the gap in other/repo#12", ReplyFiled, "", "other/repo", 12},
		{"Filed as a follow-up", ReplyOther, "", "", 0},
		{"  Acknowledged — the bullet", ReplyAcknowledged, "", "", 0},
		{"Confirmed: not changed", ReplyAcknowledged, "", "", 0},
		{"Won't fix: by design", ReplyDeclined, "", "", 0},
		{"Rejected.", ReplyDeclined, "", "", 0},
		{"Good catch, I'll look tomorrow", ReplyOther, "", "", 0},
	}
	for _, tc := range cases {
		r := ClassifyReply(tc.body, "acme/widget")
		if r.Form != tc.form || r.Commit != tc.commit || r.IssueRepo != tc.repo || r.IssueNumber != tc.n {
			t.Errorf("ClassifyReply(%q) = %+v", tc.body, r)
		}
	}
}

func TestDiffSignal(t *testing.T) {
	near := Compare{Files: []CompareFile{{Filename: "a.go", Status: "modified", Patch: "@@ -38,5 +38,7 @@ func x\n-a\n+b"}}}
	cases := []struct {
		name         string
		c            Compare
		file         string
		line         int
		want, reason string
	}{
		{"hunk near the line", near, "a.go", 40, DiffTouched, ""},
		{"hunk far away", near, "a.go", 90, DiffFileTouched, ""},
		{"insertion only", Compare{Files: []CompareFile{{Filename: "a.go", Patch: "@@ -12,0 +13,2 @@\n+x"}}}, "a.go", 15, DiffTouched, ""},
		{"single-line hunk", Compare{Files: []CompareFile{{Filename: "a.go", Patch: "@@ -50 +50 @@\n-x\n+y"}}}, "a.go", 40, DiffFileTouched, ""},
		{"file-level finding", near, "a.go", 0, DiffFileTouched, ""},
		{"file untouched", near, "b.go", 40, DiffUntouched, ""},
		{"removed", Compare{Files: []CompareFile{{Filename: "a.go", Status: "removed"}}}, "a.go", 40, DiffTouched, ""},
		{"renamed", Compare{Files: []CompareFile{{Filename: "b.go", PreviousFilename: "a.go", Status: "renamed"}}}, "a.go", 40, DiffTouched, ""},
		{"patch omitted", Compare{Files: []CompareFile{{Filename: "a.go", Status: "modified"}}}, "a.go", 40, DiffUnknown,
			"the compare omitted the patch for a.go"},
		{"compare cut", Compare{Files: make([]CompareFile, compareFileCap)}, "a.go", 40, DiffUnknown,
			"the compare lists 300 files and may have cut the finding's"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, reason := DiffSignal(tc.c, tc.file, tc.line)
			if got != tc.want {
				t.Errorf("signal = %q, want %q", got, tc.want)
			}
			if reason != tc.reason {
				t.Errorf("reason = %q, want %q", reason, tc.reason)
			}
		})
	}
}

func TestAddEvidence_Diff(t *testing.T) {
	cmp := Compare{Files: []CompareFile{{Filename: "a.go", Patch: "@@ -38,5 +38,7 @@"}}}
	cases := []struct {
		name   string
		row    func(*Row)
		info   PRInfo
		cmpErr error
		want   string
		merged bool
	}{
		{"touched", nil, PRInfo{State: "closed", Merged: true, Head: "bbbbbbb2"}, nil, DiffTouched, true},
		{"no file", func(r *Row) { r.File = "" }, PRInfo{State: "closed", Head: "bbbbbbb2"}, nil, DiffUnknown, false},
		{"no head", func(r *Row) { r.HeadSHA = "" }, PRInfo{State: "closed", Head: "bbbbbbb2"}, nil, DiffUnknown, false},
		{"open, nothing after review", nil, PRInfo{State: "open", Head: "aaaaaaa1"}, nil, DiffUnknown, false},
		{"merged, nothing after review", nil, PRInfo{State: "closed", Merged: true, Head: "aaaaaaa1"}, nil, DiffUntouched, true},
		{"compare fails", nil, PRInfo{State: "closed", Head: "bbbbbbb2"}, errors.New("404"), DiffUnknown, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			row := evRow("c1", "a.go", 40, "HIGH", "x")
			if tc.row != nil {
				tc.row(&row)
			}
			pr := basePR()
			pr.Info = tc.info
			src := &fakeSource{prs: map[string]PRData{"acme/widget#7": pr},
				compares: map[string]Compare{"aaaaaaa1...bbbbbbb2": cmp}, cmpErr: tc.cmpErr}
			rows := []Row{row}
			st := AddEvidence(rows, EvidenceOptions{Source: src})
			d := rows[0].Evidence.Diff
			if d.Signal != tc.want || d.Merged != tc.merged || (d.Signal == DiffUnknown) != (d.Reason != "") {
				t.Errorf("diff = %+v, want %s", d, tc.want)
			}
			if tc.cmpErr != nil && (st.ComparesFailed != 1 || st.FirstError == nil) {
				t.Errorf("stats = %+v", st)
			}
		})
	}
}

func TestAddEvidence_ComparesOncePerPair(t *testing.T) {
	rows := []Row{evRow("c1", "a.go", 40, "HIGH", "x"), evRow("c1", "a.go", 90, "LOW", "y")}
	src := &fakeSource{prs: map[string]PRData{"acme/widget#7": basePR()},
		compares: map[string]Compare{"aaaaaaa1...bbbbbbb2": {Files: []CompareFile{{Filename: "a.go", Patch: "@@ -38,5 +38,7 @@"}}}}}
	st := AddEvidence(rows, EvidenceOptions{Source: src})
	if st.PRs != 1 || st.Compares != 1 || src.calls != 2 {
		t.Errorf("stats = %+v, calls = %d", st, src.calls)
	}
	if rows[0].Evidence.Diff.Signal != DiffTouched || rows[1].Evidence.Diff.Signal != DiffFileTouched {
		t.Errorf("signals = %s, %s", rows[0].Evidence.Diff.Signal, rows[1].Evidence.Diff.Signal)
	}
}

func TestAddEvidence_RateLimitMidRun(t *testing.T) {
	a, b, c := evRow("c1", "a.go", 1, "LOW", "x"), evRow("c2", "a.go", 1, "LOW", "x"), evRow("c3", "a.go", 1, "LOW", "x")
	a.PR, b.PR, c.PR = 1, 2, 3
	tri := Row{Source: SourceTriage, Repo: "acme/widget", PR: 4, Outcome: Acknowledged}
	src := &fakeSource{
		prs:   map[string]PRData{"acme/widget#1": basePR()},
		prErr: map[string]error{"acme/widget#2": fmt.Errorf("gh api: 403: %w", ErrRateLimited)},
	}
	rows := []Row{a, b, c, tri}
	st := AddEvidence(rows, EvidenceOptions{Source: src})
	if !st.RateLimited || st.PRs != 2 || st.PRsFailed != 1 {
		t.Errorf("stats = %+v", st)
	}
	if rows[0].Evidence.Posted == PostedUnknown {
		t.Errorf("first PR should have evidence: %+v", rows[0].Evidence)
	}
	for _, r := range rows[1:3] {
		if r.Evidence.Posted != PostedUnknown || r.Evidence.Diff.Signal != DiffUnknown || r.Evidence.Reason == "" {
			t.Errorf("PR %d evidence = %+v", r.PR, r.Evidence)
		}
	}
	if !strings.Contains(rows[2].Evidence.Reason, "rate limited") {
		t.Errorf("reason = %q", rows[2].Evidence.Reason)
	}
	if rows[3].Evidence != nil {
		t.Errorf("triage-only row got evidence: %+v", rows[3].Evidence)
	}
	// After the limit, a filed reply's issue is not looked up either.
	e := &evidenceRun{limited: true, issues: map[string]issueAnswer{}, compares: map[[2]string]compareAnswer{}}
	rp := &Reply{Form: ReplyFiled, IssueRepo: "acme/widget", IssueNumber: 3}
	e.lookupIssue(rp, map[string]Issue{})
	if !strings.Contains(rp.LookupError, "rate limited") {
		t.Errorf("lookup after limit = %+v", rp)
	}
	if _, err := e.compare("acme/widget", "a", "b"); err == nil {
		t.Error("compare after limit: want error")
	}
}

func TestCachedSource(t *testing.T) {
	dir := t.TempDir()
	closed, open := basePR(), basePR()
	open.Info.State = "open"
	next := &fakeSource{
		prs:      map[string]PRData{"acme/widget#7": closed, "acme/widget#8": open},
		compares: map[string]Compare{"aaaaaaa1...bbbbbbb2": {Files: []CompareFile{{Filename: "a.go", Patch: "@@ -38,5 +38,7 @@"}}}},
	}
	c := CachedSource{Dir: dir, Next: next}
	for range 2 {
		if pr, err := c.PR("acme/widget", 7); err != nil || pr.Info.Head != "bbbbbbb2" {
			t.Fatalf("PR = %+v, %v", pr, err)
		}
		if _, err := c.PR("acme/widget", 8); err != nil {
			t.Fatalf("open PR: %v", err)
		}
		if cmp, err := c.Compare("acme/widget", "aaaaaaa1", "bbbbbbb2"); err != nil || len(cmp.Files) != 1 {
			t.Fatalf("Compare = %+v, %v", cmp, err)
		}
	}
	// closed PR and compare once each; open PR twice.
	if next.calls != 4 {
		t.Errorf("calls = %d, want 4", next.calls)
	}
	// a closed PR cached before messages were kept is asked again.
	old := basePR()
	old.Messages = nil
	if err := writeCache(filepath.Join(dir, "pr", "acme", "widget", "9.json"), old); err != nil {
		t.Fatal(err)
	}
	next.prs["acme/widget#9"] = basePR()
	if pr, err := c.PR("acme/widget", 9); err != nil || pr.Messages == nil {
		t.Errorf("stale PR = %+v, %v", pr, err)
	}
	if pr, err := c.PR("acme/widget", 9); err != nil || pr.Messages == nil || next.calls != 5 {
		t.Errorf("refreshed PR = %+v, %v, calls %d", pr, err, next.calls)
	}
	next.commits = map[string]Commit{"acme/widget@e95ab7e": {SHA: "e95ab7e7000", Message: "fix"}}
	for range 2 {
		if cm, err := c.Commit("acme/widget", "e95ab7e"); err != nil || cm.Message != "fix" {
			t.Errorf("Commit = %+v, %v", cm, err)
		}
	}
	if next.calls != 6 {
		t.Errorf("calls = %d, want 6", next.calls)
	}
	warm := &fakeSource{}
	rows := []Row{evRow("c1", "a.go", 40, "HIGH", "x")}
	st := AddEvidence(rows, EvidenceOptions{Source: CachedSource{Dir: dir, Next: warm}})
	if warm.calls != 0 || rows[0].Evidence.Diff.Signal != DiffTouched {
		t.Errorf("warm cache: calls = %d, evidence = %+v", warm.calls, rows[0].Evidence.Diff)
	}
	if st.PRs != 1 || st.PRsFailed != 0 {
		t.Errorf("stats = %+v", st)
	}
}

func TestCachedSource_Errors(t *testing.T) {
	dir := t.TempDir()
	c := CachedSource{Dir: dir, Next: &fakeSource{cmpErr: errors.New("boom")}}
	if _, err := c.PR("../etc", 1); err == nil {
		t.Error("bad repo: want error")
	}
	if _, err := c.PR("acme/..", 1); err == nil {
		t.Error("dot-dot repo: want error")
	}
	if _, err := c.Compare("acme/widget", "../x", "bbbbbbb2"); err == nil {
		t.Error("bad sha: want error")
	}
	if _, err := c.Compare("bad repo", "aaaaaaa1", "bbbbbbb2"); err == nil {
		t.Error("bad compare repo: want error")
	}
	if _, err := c.Compare("acme/widget", "aaaaaaa1", "bbbbbbb2"); err == nil {
		t.Error("next fails: want error")
	}
	if _, err := c.PR("acme/widget", 9); err == nil {
		t.Error("next PR fails: want error")
	}
	if _, err := c.Commit("bad repo", "e95ab7e"); err == nil {
		t.Error("bad commit repo: want error")
	}
	if _, err := c.Commit("acme/widget", "../x"); err == nil {
		t.Error("bad commit sha: want error")
	}
	if _, err := c.Commit("acme/widget", "e95ab7e"); err == nil {
		t.Error("next commit fails: want error")
	}
	bad := filepath.Join(dir, "pr", "acme", "widget", "7.json")
	if err := os.MkdirAll(filepath.Dir(bad), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PR("acme/widget", 7); err == nil {
		t.Error("corrupt cache: want error")
	}
	if err := os.Mkdir(filepath.Join(dir, "pr", "acme", "widget", "8.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PR("acme/widget", 8); err == nil {
		t.Error("unreadable cache: want error")
	}
	blocked := CachedSource{Dir: filepath.Join(dir, "pr", "acme", "widget", "7.json"),
		Next: &fakeSource{prs: map[string]PRData{"acme/widget#1": basePR()}}}
	if _, err := blocked.PR("acme/widget", 1); err == nil {
		t.Error("unwritable cache: want error")
	}
	if err := writeCache(filepath.Join(dir, "x.json"), func() {}); err == nil {
		t.Error("unencodable value: want error")
	}
	if err := os.Mkdir(filepath.Join(dir, "y.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "y.json.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeCache(filepath.Join(dir, "y.json"), 1); err == nil {
		t.Error("tmp is a directory: want error")
	}
	if err := os.Remove(filepath.Join(dir, "y.json.tmp")); err != nil {
		t.Fatal(err)
	}
	if err := writeCache(filepath.Join(dir, "y.json"), 1); err == nil {
		t.Error("target is a directory: want error")
	}
}

func TestMerge_PrefersEvidence(t *testing.T) {
	plain := Row{Key: "k", Outcome: Untriaged}
	with := Row{Key: "k", Outcome: Untriaged, Evidence: &Evidence{Posted: PostedNo}}
	if got := Merge([]Row{plain}, []Row{with}); got[0].Evidence == nil {
		t.Error("row with evidence should replace one without")
	}
	if got := Merge([]Row{with}, []Row{plain}); got[0].Evidence == nil {
		t.Error("row without evidence should not replace one with")
	}
	failed := Row{Key: "k", Outcome: LookupFailed, Evidence: &Evidence{Posted: PostedNo}}
	looked := Row{Key: "k", Outcome: Open}
	if got := Merge([]Row{looked}, []Row{failed}); got[0].Outcome != Open {
		t.Error("evidence should not bring back lookup-failed")
	}
}

func TestWriteReport_Evidence(t *testing.T) {
	ev := func(posted, diff, reply string) *Evidence {
		e := &Evidence{Posted: posted, Diff: &Diff{Signal: diff}, CouncilLogins: []string{"council-bot", "alice"}}
		if reply != "" {
			e.Reply = &Reply{Form: reply}
		}
		return e
	}
	rows := []Row{
		{Outcome: FixedInPR, CorrelationID: "c1", Triage: &Triage{}, Evidence: ev(PostedInline, DiffTouched, ReplyAddressed)},
		{Outcome: Open, CorrelationID: "c1", Triage: &Triage{}, Evidence: ev(PostedInline, DiffFileTouched, ReplyFiled)},
		{Outcome: Untriaged, CorrelationID: "c2", Evidence: ev(PostedNo, DiffUntouched, "")},
		{Outcome: Untriaged, CorrelationID: "c2", Evidence: ev(PostedSummary, DiffTouched, "")},
		{Outcome: Unmatched, CorrelationID: "c1", Evidence: ev(PostedInline, DiffUnknown, ReplyOther)},
		{Outcome: Untriaged, CorrelationID: "c3"},
	}
	var b strings.Builder
	if err := WriteReport(&b, rows, nil); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{
		"1/2 (50%) were acted on",
		"Council accounts: `council-bot`, `alice`.",
		"5 of 6 findings carry evidence",
		"| `fixed-in-pr` | 1 | 1 | 0 | 0 | 1 | 0 | 0 | 0 | 1 |",
		"Recall: of `fixed-in-pr` findings with a known diff signal, 1/1 (100%) are `touched`",
		"0/1 (0%) are `touched` anyway",
		"### Untriaged and unmatched (inferred, not decided)",
		"| not posted | 1 | 0 | 0 | 1 | 0 | 0 | 0 | 0 |",
		"| `inline` | 1 | 0 | 0 | 0 | 1 | 0 | 0 | 1 |",
		"| `summary` | 1 | 1 | 0 | 0 | 0 | 0 | 0 | 0 |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	b.Reset()
	anyAcct := []Row{{Outcome: Untriaged, Evidence: &Evidence{Posted: PostedNo}}}
	if err := WriteReport(&b, anyAcct, nil); err != nil || !strings.Contains(b.String(), "not set, any account counted") {
		t.Errorf("no accounts: %v\n%s", err, b.String())
	}
	b.Reset()
	if err := WriteReport(&b, []Row{{Outcome: Untriaged}}, nil); err != nil || !strings.Contains(b.String(), "Evidence was not collected") {
		t.Errorf("old dataset: %v\n%s", err, b.String())
	}
}

func TestCollect_WithEvidence(t *testing.T) {
	opts := &EvidenceOptions{Source: &fakeSource{}}
	r, err := Collect(CollectOptions{Dirs: []string{t.TempDir()}, RepoOf: func(string) string { return "" }, Evidence: opts})
	if err != nil || r.Evidence == nil || r.Evidence.PRs != 0 {
		t.Fatalf("Collect = %+v, %v", r, err)
	}
	if r == nil || r.Checkouts != 0 {
		t.Fatalf("Collect result = %+v", r)
	}
	if r, err := Collect(CollectOptions{Dirs: []string{t.TempDir()}, RepoOf: func(string) string { return "" }}); err != nil || r.Evidence != nil {
		t.Errorf("without evidence: %+v, %v", r, err)
	}
	// Direct return-value checks for the helpers Collect composes.
	co := t.TempDir()
	if err := os.MkdirAll(filepath.Join(co, ".uf", "artifacts"), 0o755); err != nil {
		t.Fatal(err)
	}
	checkouts, ferr := FindCheckouts([]string{co})
	if len(checkouts) != 1 || checkouts[0] != co {
		t.Errorf("FindCheckouts = %v, %v", checkouts, ferr)
	}
	if ferr != nil {
		t.Errorf("FindCheckouts: %v", ferr)
	}
	joined, lookups := Join([]Row{evRow("c1", "a.go", 40, "HIGH", "x")}, nil, nil)
	if len(joined) != 1 || lookups != (LookupStats{}) {
		t.Errorf("Join = %d rows, %+v", len(joined), lookups)
	}
	if got := Label(&Triage{Decision: "reject"}, nil); got != Declined {
		t.Errorf("Label = %q, want %q", got, Declined)
	}
	base := evRow("c1", "a.go", 40, "HIGH", "x")
	moved := base
	moved.Line = 41
	if k := RowKey(base); k == RowKey(moved) {
		t.Errorf("RowKey ignores the finding's line: %q", k)
	}
	s, serr := LoadSchemas(schemasDir)
	if serr != nil || s == nil {
		t.Fatalf("LoadSchemas: %v", serr)
	}
	drows, dskips, dreason := ReadDispatch("d.json", []byte("{}"), "a/b", "a", s)
	if len(drows) != 0 {
		t.Errorf("ReadDispatch = %d rows, reason %q", len(drows), dreason)
	}
	if len(dskips) != 0 {
		t.Errorf("ReadDispatch skips = %v, want none", dskips)
	}
	if dreason != SkipNotEnvelope {
		t.Errorf("ReadDispatch reason = %q, want %q", dreason, SkipNotEnvelope)
	}
	tr, treason := ReadTriage("t.json", []byte("{}"), "a", s)
	if tr != nil {
		t.Errorf("ReadTriage = %v, want none", tr)
	}
	if treason != SkipNotEnvelope {
		t.Errorf("ReadTriage reason = %q, want %q", treason, SkipNotEnvelope)
	}
}
