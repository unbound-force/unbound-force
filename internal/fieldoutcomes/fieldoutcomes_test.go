package fieldoutcomes

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// schemasDir is the repository's schemas directory.
const schemasDir = "../../schemas"

func loadSchemas(t *testing.T) *Schemas {
	t.Helper()
	s, err := LoadSchemas(schemasDir)
	if err != nil {
		t.Fatalf("LoadSchemas: %v", err)
	}
	return s
}

// readSample decodes a schema sample into a generic map.
func readSample(t *testing.T, rel string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(schemasDir, rel))
	if err != nil {
		t.Fatalf("read sample: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("decode sample: %v", err)
	}
	return m
}

// envelopeOf wraps a payload in an artifact envelope.
func envelopeOf(t *testing.T, artifactType, version string, ts time.Time, payload any) []byte {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"hero": "the-divisor", "version": "1.0.0", "timestamp": ts.Format(time.RFC3339),
		"artifact_type": artifactType, "schema_version": version, "payload": payload,
	})
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}
	return b
}

// dispatch builds a schema-valid review-dispatch artifact from the
// published sample, changed by mutate.
func dispatch(t *testing.T, ts time.Time, mutate func(p map[string]any)) []byte {
	t.Helper()
	p := readSample(t, "review-dispatch/samples/sample-review-dispatch.json")
	if mutate != nil {
		mutate(p)
	}
	return envelopeOf(t, "review-dispatch", "1.0.0", ts, p)
}

func run0(p map[string]any) map[string]any    { return p["runs"].([]any)[0].(map[string]any) }
func plan0(p map[string]any) map[string]any   { return p["plan"].([]any)[0].(map[string]any) }
func finding(p map[string]any) map[string]any { return p["findings"].([]any)[0].(map[string]any) }

// triage builds a schema-valid v1.1.0 feedback-triage artifact.
func triage(t *testing.T, ts time.Time, prURL string, pr int, items ...map[string]any) []byte {
	t.Helper()
	p := readSample(t, "feedback-triage/samples/v1.1.0/sample-feedback-triage.json")
	base := p["items"].([]any)[0].(map[string]any)
	var out []any
	for _, it := range items {
		m := map[string]any{}
		for k, v := range base {
			m[k] = v
		}
		for k, v := range it {
			m[k] = v
		}
		out = append(out, m)
	}
	p["pr_url"], p["pr_number"], p["items"] = prURL, pr, out
	return envelopeOf(t, "feedback-triage", "1.1.0", ts, p)
}

var t0 = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func TestReadDispatch_AttributesFindingToItsRun(t *testing.T) {
	rows, skips, reason := ReadDispatch("d.json", dispatch(t, t0, nil), "unbound-force/x", "unbound-force", loadSchemas(t))
	if reason != "" {
		t.Fatalf("skipped: %s", reason)
	}
	if len(skips) != 0 {
		t.Errorf("skips = %v, want none", skips)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	r := rows[0]
	if len(r.Reviewers) != 1 || r.Reviewers[0].Agent != "divisor-guard" || r.Reviewers[0].Model != "deepseek-v4-pro" {
		t.Errorf("reviewers = %+v, want divisor-guard on deepseek-v4-pro", r.Reviewers)
	}
	if r.PR != 42 || r.Repo != "unbound-force/x" || r.File != "internal/review/dispatch.go" || r.Line != 42 {
		t.Errorf("row = %+v", r)
	}
	if !strings.HasPrefix(r.Key, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa:") {
		t.Errorf("key = %q, want the correlation id prefix", r.Key)
	}
}

// TestReadDispatch_ToleratesModelFieldDrift covers both sides of the
// model-field drift tolerance: the shapes #1713 made valid (at-sign model
// names, advisor runs on the host model) parse without a skip, while a
// genuinely-invalid model field still counts as SkipModelDrift and keeps
// its row.
func TestReadDispatch_ToleratesModelFieldDrift(t *testing.T) {
	s, serr := LoadSchemas(schemasDir)
	if serr != nil || s == nil {
		t.Fatalf("LoadSchemas: %v", serr)
	}
	cases := map[string]struct {
		mutate    func(p map[string]any)
		wantDrift int
		wantModel string
	}{
		"@ in model names": {
			mutate: func(p map[string]any) {
				r := run0(p)
				r["requested_model"] = "google-vertex-anthropic/claude-opus-4-6@default"
				r["model_id"] = "claude-opus-4-6@default"
				r["reported_model"] = "google-vertex-anthropic/claude-opus-4-6@default"
				plan0(p)["model"] = "google-vertex-anthropic/claude-opus-4-6@default"
			},
			wantDrift: 0,
			wantModel: "claude-opus-4-6@default",
		},
		"advisor run on the host model": {
			mutate: func(p map[string]any) {
				r := run0(p)
				r["source"] = "advisor"
				r["requested_model"], r["provider"], r["model_id"] = nil, nil, nil
				r["variant"] = nil
				r["resolved_parent_model"] = "enmaas/rits/zai-org/glm-5-3"
				r["reported_model"] = "enmaas/rits/zai-org/glm-5-3"
				plan0(p)["source"] = "advisor"
			},
			wantDrift: 0,
			wantModel: "rits/zai-org/glm-5-3",
		},
		"invalid model id": {
			mutate: func(p map[string]any) {
				run0(p)["model_id"] = "not a model id!"
			},
			wantDrift: 1,
			wantModel: "not a model id!",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rows, skips, reason := ReadDispatch("d.json", dispatch(t, t0, tc.mutate), "unbound-force/x", "", s)
			if reason != "" {
				t.Fatalf("skipped: %s", reason)
			}
			if skips[SkipModelDrift] != tc.wantDrift {
				t.Errorf("model-drift count = %d, want %d", skips[SkipModelDrift], tc.wantDrift)
			}
			if len(rows) != 1 || rows[0].Reviewers[0].Model != tc.wantModel {
				t.Errorf("rows = %+v, want model %s", rows, tc.wantModel)
			}
		})
	}
}

func TestReadDispatch_Skips(t *testing.T) {
	s, serr := LoadSchemas(schemasDir)
	if serr != nil || s == nil {
		t.Fatalf("LoadSchemas: %v", serr)
	}
	local := readSample(t, "review-dispatch/samples/valid-local-review-dispatch.json")
	cases := map[string]struct {
		data   []byte
		repo   string
		owner  string
		reason string
	}{
		"not JSON":      {data: []byte("{"), repo: "a/b", reason: SkipBadJSON},
		"no envelope":   {data: []byte(`{"command":"review-council"}`), repo: "a/b", reason: SkipNotEnvelope},
		"wrong version": {data: envelopeOf(t, "review-dispatch", "9.9.9", t0, map[string]any{}), repo: "a/b", reason: SkipVersion},
		"schema error outside model fields": {
			data: dispatch(t, t0, func(p map[string]any) { delete(p, "findings") }), repo: "a/b", reason: SkipSchema,
		},
		"model drift plus another error": {
			data: dispatch(t, t0, func(p map[string]any) {
				run0(p)["model_id"] = "not a model id!"
				finding(p)["severity"] = "SEVERE"
			}), repo: "a/b", reason: SkipSchema,
		},
		"local review":  {data: envelopeOf(t, "review-dispatch", "1.0.0", t0, local), repo: "a/b", reason: SkipNotPRCouncil},
		"repo unknown":  {data: dispatch(t, t0, nil), repo: "", reason: SkipNoRepo},
		"another owner": {data: dispatch(t, t0, nil), repo: "fullsend-ai/agents", owner: "unbound-force", reason: SkipOwner},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rows, skips, reason := ReadDispatch("d.json", tc.data, tc.repo, tc.owner, s)
			if reason != tc.reason {
				t.Errorf("reason = %q, want %q", reason, tc.reason)
			}
			if rows != nil {
				t.Errorf("rows = %v, want none", rows)
			}
			if skips != nil {
				t.Errorf("skips = %v, want none: the reason already counts the artifact", skips)
			}
		})
	}
}

func TestReadDispatch_UnknownRunID(t *testing.T) {
	data := dispatch(t, t0, func(p map[string]any) {
		finding(p)["run_ids"] = []any{"11111111-1111-4111-8111-111111111111", "99999999-9999-4999-8999-999999999999"}
	})
	s, serr := LoadSchemas(schemasDir)
	if serr != nil || s == nil {
		t.Fatalf("LoadSchemas: %v", serr)
	}
	rows, skips, reason := ReadDispatch("d.json", data, "a/b", "", s)
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1: %v %v", len(rows), skips, reason)
	}
	if reason != "" {
		t.Fatalf("skipped: %s", reason)
	}
	if skips[SkipUnknownRunIDs] != 1 || len(rows[0].Reviewers) != 1 {
		t.Errorf("skips = %v reviewers = %v, want one unknown run and one reviewer", skips, rows[0].Reviewers)
	}
}

func TestReadTriage(t *testing.T) {
	s, serr := LoadSchemas(schemasDir)
	if serr != nil || s == nil {
		t.Fatalf("LoadSchemas: %v", serr)
	}
	ok := triage(t, t0, "https://github.com/unbound-force/x/pull/42", 42, map[string]any{"file": "a.go", "line": 3})
	tr, reason := ReadTriage("t.json", ok, "unbound-force", s)
	if reason != "" || tr.Repo != "unbound-force/x" || tr.PR != 42 || len(tr.Items) != 1 {
		t.Fatalf("ReadTriage = %+v, %q", tr, reason)
	}
	cases := map[string]struct {
		data   []byte
		reason string
	}{
		"another owner": {data: triage(t, t0, "https://github.com/fullsend-ai/agents/pull/1", 1, map[string]any{"file": "a.go", "line": 1}), reason: SkipOwner},
		"bad PR URL":    {data: triage(t, t0, "not a url", 1, map[string]any{"file": "a.go", "line": 1}), reason: SkipNoRepo},
		"schema error":  {data: triage(t, t0, "https://github.com/unbound-force/x/pull/1", 1, map[string]any{"decision": "maybe"}), reason: SkipSchema},
		"wrong type":    {data: envelopeOf(t, "review-dispatch", "1.1.0", t0, map[string]any{}), reason: SkipNotEnvelope},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			tr, reason := ReadTriage("t.json", tc.data, "unbound-force", s)
			if reason != tc.reason {
				t.Errorf("reason = %q, want %q", reason, tc.reason)
			}
			if tr != nil {
				t.Errorf("record = %+v, want none for a skipped artifact", tr)
			}
		})
	}
}

// row builds a dataset row for join tests.
func row(pr int, corr, file string, line int, at time.Time) Row {
	r := Row{CorrelationID: corr, Repo: "o/r", PR: pr, File: file, Line: line, Dispatched: at, Severity: "LOW", Description: file}
	r.Key = RowKey(r)
	return r
}

func TestJoin_LabelsEveryOutcome(t *testing.T) {
	issues := map[int]Issue{
		1: {State: "CLOSED", Reason: "NOT_PLANNED"},
		2: {State: "CLOSED", Reason: "COMPLETED", Closer: "PullRequest", ClosingPR: 9, ClosingPRMerged: true},
		3: {State: "CLOSED", Reason: "COMPLETED", Closer: "Commit"},
		4: {State: "CLOSED", Reason: "COMPLETED"},
		5: {State: "OPEN"},
		6: {State: "CLOSED", Reason: "COMPLETED", Closer: "PullRequest", ClosingPR: 8},
	}
	lookups := 0
	lookup := func(repo string, n int) (Issue, error) {
		lookups++
		iss := issues[n]
		iss.Repo, iss.Number = repo, n
		return iss, nil
	}
	files := []string{"fix", "rej", "np", "later-pr", "later-commit", "manual", "open", "reply", "accept-no-sha", "unmerged-pr", "far"}
	var rows []Row
	for _, f := range files {
		rows = append(rows, row(1, "c1", f, 10, t0))
	}
	rows = append(rows, row(2, "c2", "x", 1, t0))
	tr := &triageRecord{Path: "t.json", Repo: "o/r", PR: 1, Written: t0.Add(time.Hour), Items: []triageItem{
		{File: "fix", Line: 10, Decision: "accept", CommitSHA: "abc1234"},
		{File: "rej", Line: 11, Decision: "reject"},
		{File: "np", Line: 9, Decision: "file", FiledIssueNumber: 1},
		{File: "later-pr", Line: 10, Decision: "file", FiledIssueURL: "https://github.com/o/other/issues/2"},
		{File: "later-commit", Line: 13, Decision: "file", FiledIssueNumber: 3},
		{File: "manual", Line: 10, Decision: "file", FiledIssueNumber: 4},
		{File: "open", Line: 10, Decision: "file", FiledIssueNumber: 5},
		{File: "reply", Line: 10, Decision: "reply"},
		{File: "accept-no-sha", Line: 10, Decision: "ACCEPT"},
		{File: "unmerged-pr", Line: 10, Decision: "file", FiledIssueNumber: 6},
		{File: "far", Line: 14, Decision: "accept", CommitSHA: "abc1234"},
	}}
	rows, stats := Join(rows, []*triageRecord{tr}, lookup)
	if stats.Failed != 0 {
		t.Fatalf("Join: %d lookups failed: %v", stats.Failed, stats.FirstError)
	}
	if len(rows) != len(files)+1 {
		t.Errorf("Join returned %d rows, want %d: no triage-only rows when a dispatch matches", len(rows), len(files)+1)
	}
	want := map[string]Outcome{
		"fix": FixedInPR, "rej": Declined, "np": Declined, "later-pr": FixedLater,
		"later-commit": FixedLater, "manual": ClosedOther, "open": Open, "reply": Acknowledged,
		"accept-no-sha": Acknowledged, "unmerged-pr": ClosedOther, "far": Unmatched, "x": Untriaged,
	}
	for _, r := range rows {
		if r.Outcome != want[r.File] {
			t.Errorf("%s: outcome = %s, want %s", r.File, r.Outcome, want[r.File])
		}
	}
	if got := rows[3].Issue; got == nil || got.Repo != "o/other" || got.Number != 2 {
		t.Errorf("later-pr issue = %+v, want o/other#2", got)
	}
	if rows[0].Triage == nil || rows[0].Triage.Artifact != "t.json" || rows[0].Issue != nil {
		t.Errorf("fix row sources = %+v / %+v", rows[0].Triage, rows[0].Issue)
	}
	if lookups != 6 {
		t.Errorf("lookups = %d, want 6 (none for settled or unfiled findings)", lookups)
	}
	if TriageRowKey("o/r", 1, "T") == TriageRowKey("o/r", 2, "T") {
		t.Error("TriageRowKey ignores the PR")
	}
}

func TestJoin_UsesLatestEarlierDispatchAndNearestLine(t *testing.T) {
	rows := []Row{
		row(1, "old", "a.go", 10, t0),
		row(1, "new", "a.go", 10, t0.Add(time.Hour)),
		row(1, "new", "a.go", 12, t0.Add(time.Hour)),
		row(1, "after", "a.go", 10, t0.Add(3*time.Hour)),
	}
	rows[2].Description = "second"
	rows[2].Key = RowKey(rows[2])
	if RowKey(rows[2]) != rows[2].Key {
		t.Errorf("RowKey drift: %q vs %q", RowKey(rows[2]), rows[2].Key)
	}
	if TriageRowKey("o/r", 1, "T") == TriageRowKey("o/r", 2, "T") {
		t.Error("TriageRowKey ignores the PR")
	}
	tr := &triageRecord{Repo: "o/r", PR: 1, Written: t0.Add(2 * time.Hour), Items: []triageItem{
		{File: "a.go", Line: 12, Decision: "reject"},
		{File: "a.go", Line: 11, Decision: "accept", CommitSHA: "abc"},
	}}
	rows, stats := Join(rows, []*triageRecord{tr}, nil)
	if stats.Failed != 0 {
		t.Fatalf("Join: %d lookups failed: %v", stats.Failed, stats.FirstError)
	}
	if len(rows) != 4 {
		t.Errorf("Join returned %d rows, want 4: the triage has an earlier dispatch", len(rows))
	}
	want := []Outcome{Unmatched, FixedInPR, Declined, Unmatched}
	for i, r := range rows {
		if r.Outcome != want[i] {
			t.Errorf("row %d (%s line %d): outcome = %s, want %s", i, r.CorrelationID, r.Line, r.Outcome, want[i])
		}
	}
}

func TestJoin_LaterTriageWinsAndEmptyOrphanAddsNoRow(t *testing.T) {
	rows := []Row{row(1, "c", "a.go", 5, t0)}
	first := &triageRecord{Repo: "o/r", PR: 1, Written: t0.Add(time.Hour), Items: []triageItem{{File: "a.go", Line: 5, Decision: "reply"}}}
	second := &triageRecord{Repo: "o/r", PR: 1, Written: t0.Add(2 * time.Hour), Items: []triageItem{{File: "a.go", Line: 5, Decision: "reject"}}}
	orphan := &triageRecord{Repo: "o/r", PR: 1, Written: t0.Add(-time.Hour)}
	rows, stats := Join(rows, []*triageRecord{second, orphan, first}, nil)
	if stats.Failed != 0 {
		t.Fatalf("Join: %d lookups failed: %v", stats.Failed, stats.FirstError)
	}
	if rows[0].Outcome != Declined {
		t.Errorf("outcome = %s, want declined from the later triage", rows[0].Outcome)
	}
	if len(rows) != 1 {
		t.Errorf("rows = %+v, want no triage-only row from an orphan triage with no items", rows)
	}
	if TriageRowKey("o/r", 1, "T") == TriageRowKey("o/r", 2, "T") {
		t.Error("TriageRowKey ignores the PR")
	}
}

// filedRows builds n findings on PR 1 and a triage that filed issue
// i+1 for finding i, with finding 0 and 1 both filing issue 1.
func filedRows(n int) ([]Row, []*triageRecord) {
	var rows []Row
	tr := &triageRecord{Repo: "o/r", PR: 1, Written: t0.Add(time.Hour)}
	for i := 0; i < n; i++ {
		f := string(rune('a' + i))
		rows = append(rows, row(1, "c", f, 5, t0))
		num := i
		if num == 0 {
			num = 1
		}
		tr.Items = append(tr.Items, triageItem{File: f, Line: 5, Decision: "file", FiledIssueNumber: num})
	}
	return rows, []*triageRecord{tr}
}

func TestJoin_RateLimitStopsLookups(t *testing.T) {
	rows, triages := filedRows(4) // issues 1, 1, 2, 3
	if RowKey(rows[0]) != rows[0].Key {
		t.Errorf("RowKey drift: %q vs %q", RowKey(rows[0]), rows[0].Key)
	}
	if TriageRowKey("o/r", 1, "T") == TriageRowKey("o/r", 2, "T") {
		t.Error("TriageRowKey ignores the PR")
	}
	orphan := &triageRecord{Repo: "o/r", PR: 1, Written: t0.Add(-time.Hour)}
	var calls []int
	lookup := func(repo string, n int) (Issue, error) {
		calls = append(calls, n)
		if n == 2 {
			return Issue{}, fmt.Errorf("API rate limit exceeded: %w", ErrRateLimited)
		}
		return Issue{Repo: repo, Number: n, State: "OPEN"}, nil
	}
	rows, stats := Join(rows, append(triages, orphan), lookup)
	if !slices.Equal(calls, []int{1, 2}) {
		t.Errorf("calls = %v, want [1 2]: one per issue, none after the rate limit", calls)
	}
	if stats.Issues != 3 || stats.Failed != 2 || stats.Calls != 2 {
		t.Errorf("stats = %+v, want 3 issues, 2 failed, 2 calls", stats)
	}
	if stats.FirstError == nil || !errors.Is(stats.FirstError, ErrRateLimited) || !strings.Contains(stats.FirstError.Error(), "o/r#2") {
		t.Errorf("first error = %v, want the rate limit naming o/r#2", stats.FirstError)
	}
	want := []Outcome{Open, Open, LookupFailed, LookupFailed}
	for i, r := range rows {
		if r.Outcome != want[i] {
			t.Errorf("row %d outcome = %s, want %s", i, r.Outcome, want[i])
		}
	}
	if !strings.Contains(rows[2].LookupError, "rate limit exceeded") || rows[3].LookupError != notLookedUp || rows[2].Issue != nil {
		t.Errorf("lookup errors = %q, %q (issue %+v)", rows[2].LookupError, rows[3].LookupError, rows[2].Issue)
	}
	if len(rows) != 4 {
		t.Errorf("Join returned %d rows, want 4: the orphan triage has no items", len(rows))
	}
}

func TestJoin_OtherErrorKeepsLookingUp(t *testing.T) {
	rows, triages := filedRows(4) // issues 1, 1, 2, 3
	if RowKey(rows[0]) != rows[0].Key {
		t.Errorf("RowKey drift: %q vs %q", RowKey(rows[0]), rows[0].Key)
	}
	if TriageRowKey("o/r", 1, "T") == TriageRowKey("o/r", 2, "T") {
		t.Error("TriageRowKey ignores the PR")
	}
	calls := 0
	lookup := func(repo string, n int) (Issue, error) {
		calls++
		if n == 1 {
			return Issue{}, errors.New("issue not found")
		}
		return Issue{Repo: repo, Number: n, State: "OPEN"}, nil
	}
	rows, stats := Join(rows, triages, lookup)
	if calls != 3 || stats.Issues != 3 || stats.Failed != 1 {
		t.Errorf("calls = %d, stats = %+v; want 3 calls, 1 of 3 failed, the failure cached", calls, stats)
	}
	want := []Outcome{LookupFailed, LookupFailed, Open, Open}
	for i, r := range rows {
		if r.Outcome != want[i] {
			t.Errorf("row %d outcome = %s, want %s", i, r.Outcome, want[i])
		}
	}
	if rows[1].LookupError != "issue not found" {
		t.Errorf("cached failure error = %q", rows[1].LookupError)
	}
}

func TestJoin_TriageOnlyRows(t *testing.T) {
	// PR 1 has a council dispatch; PR 2 has none, only two rounds of
	// triage of other reviewers' comments, one round copied from a
	// second machine.
	rows := []Row{row(1, "c", "a.go", 5, t0)}
	round1 := &triageRecord{Path: "r1.json", Repo: "o/r", PR: 2, Written: t0.Add(time.Hour), Items: []triageItem{
		{ThreadID: "T1", Reviewer: "review[bot]", ReviewerRole: "bot", Classification: "data-driven", File: "x.go", Line: 3, Decision: "reply"},
		{ThreadID: "T2", Reviewer: "alice", ReviewerRole: "human", File: "y.go", Line: 9, Decision: "file", FiledIssueNumber: 4},
	}}
	round2 := &triageRecord{Path: "r2.json", Repo: "o/r", PR: 2, Written: t0.Add(2 * time.Hour), Items: []triageItem{
		{ThreadID: "T1", Reviewer: "review[bot]", ReviewerRole: "bot", File: "x.go", Line: 3, Decision: "accept", CommitSHA: "abc"},
	}}
	copyOf1 := *round1
	copyOf1.Path = "elsewhere/r1.json"
	lookups := 0
	lookup := func(repo string, n int) (Issue, error) {
		lookups++
		return Issue{Repo: repo, Number: n, State: "CLOSED", Reason: "NOT_PLANNED"}, nil
	}
	rows, stats := Join(rows, []*triageRecord{round2, round1, &copyOf1}, lookup)
	if stats.Failed != 0 || lookups != 1 {
		t.Fatalf("lookups = %d, stats = %+v; want one lookup for issue 4", lookups, stats)
	}
	if len(rows) != 3 {
		t.Fatalf("rows = %+v, want the council row and one triage-only row per thread", rows)
	}
	if rows[0].Source != "" || rows[0].Outcome != Untriaged {
		t.Errorf("council row = %+v, want untriaged, no source", rows[0])
	}
	byThread := map[string]Row{}
	for _, r := range rows[1:] {
		if r.Source != SourceTriage || r.Triage == nil || r.CorrelationID != "" || r.Repo != "o/r" || r.PR != 2 {
			t.Errorf("triage-only row = %+v", r)
			continue
		}
		if r.Key != TriageRowKey("o/r", 2, r.Triage.ThreadID) {
			t.Errorf("key = %q, want TriageRowKey of its thread", r.Key)
		}
		byThread[r.Triage.ThreadID] = r
	}
	t1, t2 := byThread["T1"], byThread["T2"]
	if t1.Outcome != FixedInPR || t1.Triage.Artifact != "r2.json" || !t1.Dispatched.Equal(round2.Written) {
		t.Errorf("T1 = %+v, want fixed-in-pr from the later round", t1)
	}
	if len(t1.Reviewers) != 1 || t1.Reviewers[0] != (Reviewer{Agent: "review[bot]", Role: "bot"}) || t1.File != "x.go" || t1.Line != 3 {
		t.Errorf("T1 attribution = %+v %s:%d", t1.Reviewers, t1.File, t1.Line)
	}
	if t2.Outcome != Declined || t2.Issue == nil || t2.Issue.Number != 4 || t2.Reviewers[0].Agent != "alice" {
		t.Errorf("T2 = %+v, want declined through its filed issue, by alice", t2)
	}
	if TriageRowKey("o/r", 2, "T1") == TriageRowKey("o/r", 3, "T1") || TriageRowKey("o/r", 2, "T1") == TriageRowKey("o/s", 2, "T1") {
		t.Error("TriageRowKey ignores repo or PR")
	}
}

func TestJoin_MergesBotSpellings(t *testing.T) {
	// One App named with and without "[bot]" across PRs; a bare name
	// never spelled with the suffix keeps its spelling.
	tr := func(pr int, reviewer string) *triageRecord {
		return &triageRecord{Path: "t.json", Repo: "o/r", PR: pr, Written: t0, Items: []triageItem{
			{ThreadID: "T", Reviewer: reviewer, Decision: "reply"},
		}}
	}
	rows, _ := Join(nil, []*triageRecord{tr(1, "review[bot]"), tr(2, "review"), tr(3, "alice"), tr(4, "")}, nil)
	want := map[int]string{1: "review[bot]", 2: "review[bot]", 3: "alice", 4: ""}
	for _, r := range rows {
		if got := r.Reviewers[0].Agent; got != want[r.PR] {
			t.Errorf("PR %d reviewer = %q, want %q", r.PR, got, want[r.PR])
		}
		if r.PR == 2 && r.Triage.Reviewer != "review" {
			t.Errorf("Triage.Reviewer = %q, want the spelling the record used", r.Triage.Reviewer)
		}
	}
}

func TestWriteReport_TriageOnly(t *testing.T) {
	rows := []Row{
		{Outcome: FixedInPR, Severity: "HIGH", Reviewers: []Reviewer{{Agent: "divisor-guard", Model: "m1"}}, CorrelationID: "c1", Repo: "o/r", PR: 1, Triage: &Triage{}},
		{Source: SourceTriage, Outcome: FixedInPR, Reviewers: []Reviewer{{Agent: "review[bot]", Role: "bot"}}, Repo: "o/r", PR: 2, Triage: &Triage{}},
		{Source: SourceTriage, Outcome: Declined, Reviewers: []Reviewer{{Agent: "review[bot]", Role: "bot"}}, Repo: "o/r", PR: 2, Triage: &Triage{}},
		{Source: SourceTriage, Outcome: Acknowledged, Reviewers: []Reviewer{{}}, Repo: "o/r", PR: 3, Triage: &Triage{}},
	}
	var b bytes.Buffer
	if err := WriteReport(&b, rows, nil); err != nil {
		t.Fatalf("WriteReport: %v", err)
	}
	out := b.String()
	for _, want := range []string{
		"1 findings on 1 PRs. 1 reached a triage decision; of those, 1/1 (100%) were acted on",
		"Triage only: 3 more review comments on 2 PRs", "3 reached a triage decision; of those, 1/3 (33%) were acted on and 1/3 (33%) declined",
		"| Outcome | Findings | Triage only |", "| `fixed-in-pr` | 1 | 1 |", "| `declined` | 0 | 1 |",
		"| review[bot] (triage only) | 2 | 2 | 1/2 (50%) | 1/2 (50%) |", "| (unknown) (triage only) | 1 |",
		"| divisor-guard | 1 | 1 | 1/1 (100%) |", "| HIGH | 1 |", "| m1 | 1 |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	sev := out[strings.Index(out, "## By severity"):]
	if strings.Contains(sev, "(unknown)") {
		t.Errorf("severity and model tables should hold council findings only:\n%s", sev)
	}
}

func TestMerge_LookedUpRowReplacesLookupFailed(t *testing.T) {
	failed, open, later := row(1, "c", "a.go", 1, t0), row(1, "c", "a.go", 1, t0), row(1, "c", "a.go", 1, t0)
	if RowKey(failed) != failed.Key {
		t.Errorf("RowKey drift: %q vs %q", RowKey(failed), failed.Key)
	}
	failed.Outcome, failed.LookupError = LookupFailed, "rate limited"
	open.Outcome, later.Outcome = Open, Declined
	got := Merge([]Row{failed}, []Row{failed}, []Row{open}, []Row{later})
	if len(got) != 1 || got[0].Outcome != Open || got[0].LookupError != "" {
		t.Errorf("Merge = %+v, want the first looked-up copy", got)
	}
}

func TestWriteReport_LookupFailures(t *testing.T) {
	failed := func(n int, why string) Row {
		return Row{Outcome: LookupFailed, Severity: "LOW", CorrelationID: "c", LookupError: why,
			Triage: &Triage{IssueRepo: "o/r", IssueNumber: n}}
	}
	rows := []Row{
		{Outcome: Open, Severity: "LOW", CorrelationID: "c", Triage: &Triage{}},
		failed(1, "gh api graphql: exit status 1: API rate limit | exceeded\nretry"),
		failed(1, "gh api graphql: exit status 1: API rate limit | exceeded\nretry"),
		failed(2, notLookedUp),
		failed(3, notLookedUp),
	}
	var b bytes.Buffer
	if err := WriteReport(&b, rows, nil); err != nil {
		t.Fatalf("WriteReport: %v", err)
	}
	out := b.String()
	for _, want := range []string{
		"## Issue lookups", "3 filed issues could not be looked up",
		"| gh api graphql: exit status 1: API rate limit \\| exceeded retry | 1 |",
		"| " + notLookedUp + " | 2 |", "1 reached a triage decision", "| `lookup-failed` | 4 |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	b.Reset()
	if err := WriteReport(&b, rows[:1], nil); err != nil || strings.Contains(b.String(), "## Issue lookups") {
		t.Errorf("report with no failed lookups = %q, %v", b.String(), err)
	}
}

func TestMerge_OneRowPerKey(t *testing.T) {
	a := []Row{row(2, "c", "b.go", 1, t0), row(1, "c", "a.go", 1, t0)}
	if RowKey(a[0]) != a[0].Key {
		t.Errorf("RowKey drift: %q vs %q", RowKey(a[0]), a[0].Key)
	}
	b := []Row{row(1, "c", "a.go", 1, t0)}
	got := Merge(a, b)
	if len(got) != 2 {
		t.Fatalf("merged %d rows, want 2", len(got))
	}
	if got[0].PR != 1 {
		t.Errorf("first row PR = %d, want rows sorted by PR", got[0].PR)
	}
}

func TestSortRows_TieBreaks(t *testing.T) {
	rows := []Row{row(1, "b", "a", 1, t0.Add(time.Hour)), row(1, "a", "a", 1, t0), row(1, "c", "z", 1, t0)}
	rows[0].Repo = "o/s"
	SortRows(rows)
	if rows[0].CorrelationID == "b" || rows[2].Repo != "o/s" {
		t.Errorf("order = %s %s %s", rows[0].CorrelationID, rows[1].CorrelationID, rows[2].CorrelationID)
	}
	if rows[0].Key > rows[1].Key {
		t.Errorf("same-time rows not ordered by key")
	}
}

func TestWriteReport(t *testing.T) {
	rows := []Row{
		{Outcome: FixedInPR, Severity: "HIGH", Reviewers: []Reviewer{{Agent: "divisor-guard", Model: "m1"}, {Agent: "divisor-guard", Model: "m1"}}, CorrelationID: "c1", Triage: &Triage{}},
		{Outcome: Declined, Severity: "LOW", Reviewers: []Reviewer{{Agent: "divisor-sre"}}, CorrelationID: "c1", Triage: &Triage{}},
		{Outcome: Unmatched, Severity: "LOW", CorrelationID: "c1"},
		{Outcome: Unmatched, Severity: "LOW", CorrelationID: "c2"},
		{Outcome: Untriaged, Severity: "LOW", CorrelationID: "c3"},
	}
	var b bytes.Buffer
	if err := WriteReport(&b, rows, Skips{"dispatch: fails its schema": 2}); err != nil {
		t.Fatalf("WriteReport: %v", err)
	}
	out := b.String()
	for _, want := range []string{
		"5 findings", "1/2 (50%) were acted on", "may have been made by an agent",
		"| divisor-guard | 1 | 1 | 1/1 (100%) |", "| (unknown) |", "| HIGH | 1 |",
		"Of the 2 `unmatched` findings, 1 come from a dispatch", "| dispatch: fails its schema | 2 |",
		"| divisor-sre | 1 | 1 | 0/1 (0%) | 1/1 (100%) |", "| LOW | 4 | 1 | 0/1 (0%) |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	b.Reset()
	if err := WriteReport(&b, nil, nil); err != nil || !strings.Contains(b.String(), "0 findings") || strings.Contains(b.String(), "Left out") {
		t.Errorf("empty report = %q, %v", b.String(), err)
	}
	if !strings.Contains(b.String(), "were acted on") || !strings.Contains(b.String(), " - were acted on") {
		t.Errorf("empty report rates should read -: %q", b.String())
	}
	if err := WriteReport(failWriter{}, rows, nil); err == nil {
		t.Error("WriteReport to a failing writer: want error")
	}
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestCollect_EndToEnd(t *testing.T) {
	root := t.TempDir()
	write := func(rel string, data []byte) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Two workspaces under root; the same artifact copied into both
	// counts once.
	d := dispatch(t, t0, nil)
	write("ws1/repo/.uf/artifacts/dispatch/a.json", d)
	write("ws2/repo/.uf/artifacts/dispatch/a.json", d)
	write("ws1/repo/.uf/artifacts/dispatch/bad.json", []byte("{"))
	write("ws1/repo/.uf/artifacts/feedback-triage/t.json",
		triage(t, t0.Add(time.Hour), "https://github.com/unbound-force/x/pull/42", 42,
			map[string]any{"file": "internal/review/dispatch.go", "line": 41, "decision": "file", "filed_issue_number": 7, "filed_issue_url": nil}))
	write("ws1/repo/.uf/artifacts/feedback-triage/other.json",
		triage(t, t0.Add(time.Hour), "https://github.com/fullsend-ai/agents/pull/1", 1, map[string]any{"file": "a.go", "line": 1}))
	write("ws3/deep/er/repo/.uf/artifacts/dispatch/a.json", d)
	write("ws1/repo/.uf/artifacts/feedback-triage/no-dispatch.json",
		triage(t, t0.Add(time.Hour), "https://github.com/unbound-force/x/pull/43", 43,
			map[string]any{"thread_id": "T43", "file": "b.go", "line": 2, "decision": "reply", "filed_issue_number": nil, "filed_issue_url": nil}))

	s, serr := LoadSchemas(schemasDir)
	if serr != nil || s == nil {
		t.Fatalf("LoadSchemas: %v", serr)
	}
	res, err := Collect(CollectOptions{
		Dirs: []string{root, filepath.Join(root, "ws1")}, Owner: "unbound-force", Schemas: s,
		RepoOf: func(string) string { return "unbound-force/x" },
		Lookup: func(repo string, n int) (Issue, error) {
			return Issue{Repo: repo, Number: n, State: "CLOSED", Reason: "COMPLETED", Closer: "Commit"}, nil
		},
	})
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if res.Checkouts != 2 || res.Dispatch != 3 || res.Triage != 3 {
		t.Errorf("counts = %d checkouts, %d dispatch, %d triage; want 2, 3, 3", res.Checkouts, res.Dispatch, res.Triage)
	}
	if len(res.Rows) != 2 || res.Rows[0].Outcome != FixedLater || res.Rows[0].Source != "" {
		t.Fatalf("rows = %+v, want a fixed-later council finding, then a triage-only row", res.Rows)
	}
	if tr := res.Rows[1]; tr.Source != SourceTriage || tr.PR != 43 || tr.Outcome != Acknowledged || tr.File != "b.go" {
		t.Errorf("triage-only row = %+v, want PR 43's reply, acknowledged", tr)
	}
	if res.Skips["dispatch: "+SkipBadJSON] != 1 || res.Skips["triage: "+SkipOwner] != 1 {
		t.Errorf("skips = %v", res.Skips)
	}
	if k := RowKey(res.Rows[0]); k != res.Rows[0].Key {
		t.Errorf("RowKey = %q, want the row's key %q", k, res.Rows[0].Key)
	}
	if got := Label(&Triage{Decision: "reject"}, nil); got != Declined {
		t.Errorf("Label = %q, want %q", got, Declined)
	}

	var buf bytes.Buffer
	if err := WriteJSONL(&buf, res.Rows); err != nil {
		t.Fatal(err)
	}
	back, err := ReadJSONL(&buf)
	if len(back) != 2 {
		t.Fatalf("round trip: %d rows, %v", len(back), err)
	}
	if err != nil {
		t.Fatalf("ReadJSONL: %v", err)
	}
	if back[0].Key != res.Rows[0].Key || back[0].Issue.Number != 7 || back[1].Source != SourceTriage {
		t.Errorf("round trip = %+v, %v", back, err)
	}
}

func TestCollect_Errors(t *testing.T) {
	res, err := Collect(CollectOptions{Dirs: []string{filepath.Join(t.TempDir(), "missing")}})
	if err == nil {
		t.Error("missing directory: want error")
	}
	if res != nil {
		t.Errorf("missing directory: result = %+v, want none", res)
	}
	root := t.TempDir()
	p := filepath.Join(root, "repo", ".uf", "artifacts", "feedback-triage")
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	data := triage(t, t0, "https://github.com/o/r/pull/1", 1, map[string]any{"file": "a", "line": 1, "decision": "file", "filed_issue_number": 3, "filed_issue_url": nil})
	if err := os.WriteFile(filepath.Join(p, "t.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	d := filepath.Join(root, "repo", ".uf", "artifacts", "dispatch")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	disp := dispatch(t, t0, func(p map[string]any) {
		finding(p)["file"], finding(p)["line"] = "a", 1.0
		p["input_context"].(map[string]any)["pr_number"] = 1.0
	})
	if err := os.WriteFile(filepath.Join(d, "a.json"), disp, 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = Collect(CollectOptions{
		Dirs: []string{root}, Schemas: loadSchemas(t), RepoOf: func(string) string { return "o/r" },
		Lookup: func(string, int) (Issue, error) { return Issue{}, errors.New("offline") },
	})
	if err != nil {
		t.Fatalf("Collect with a failing lookup: %v, want the rows kept", err)
	}
	if len(res.Rows) != 1 || res.Rows[0].Outcome != LookupFailed || res.Lookups.Failed != 1 || res.Lookups.Issues != 1 {
		t.Errorf("result = %+v, want one lookup-failed row and 1 of 1 lookups failed", res)
	}
	if k := RowKey(res.Rows[0]); k != res.Rows[0].Key {
		t.Errorf("RowKey = %q, want the row's key %q", k, res.Rows[0].Key)
	}
	if got := Label(&Triage{Decision: "reject"}, nil); got != Declined {
		t.Errorf("Label = %q, want %q", got, Declined)
	}
}

func TestReadJSONL_BadLine(t *testing.T) {
	rows, err := ReadJSONL(strings.NewReader("{}\n\n{bad\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("err = %v, want line 3", err)
	}
	if rows != nil {
		t.Errorf("rows = %+v, want none from a damaged dataset", rows)
	}
	if err := WriteJSONL(failWriter{}, []Row{{}}); err == nil {
		t.Error("WriteJSONL to a failing writer: want error")
	}
}

func TestRepoFromRemote(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:unbound-force/unbound-force.git\n": "unbound-force/unbound-force",
		"https://github.com/example/fleet-runner":          "example/fleet-runner",
		"https://github.com/o/r.git/":                      "o/r",
		"https://gitlab.com/o/r.git":                       "",
	} {
		if got := RepoFromRemote(in); got != want {
			t.Errorf("RepoFromRemote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRepoFromProvenance(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		want string
	}{
		"owner_repo":                   {`{"owner_repo":"unbound-force/gaze","remote_url":"git@github.com:o/r.git"}`, "unbound-force/gaze"},
		"remote_url only":              {`{"remote_url":"https://github.com/unbound-force/dewey.git"}`, "unbound-force/dewey"},
		"bad owner_repo, good remote":  {`{"owner_repo":"not a repo","remote_url":"git@github.com:o/r.git"}`, "o/r"},
		"neither names a GitHub repo":  {`{"owner_repo":"","remote_url":"https://gitlab.com/o/r.git"}`, ""},
		"not JSON":                     {`{`, ""},
		"owner_repo with extra slash":  {`{"owner_repo":"a/b/c"}`, ""},
		"owner_repo padded with space": {`{"owner_repo":" o/r\n"}`, "o/r"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, ProvenanceFile)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := RepoFromProvenance(dir); got != tc.want {
				t.Errorf("RepoFromProvenance = %q, want %q", got, tc.want)
			}
		})
	}
	if got := RepoFromProvenance(t.TempDir()); got != "" {
		t.Errorf("no provenance file: %q, want empty", got)
	}
}

// TestReadTriage_V120DispatchLink reads the 1.2.0 sample and keeps
// the dispatch it names (triage-dispatch-link, CFO-FR-003).
func TestReadTriage_V120DispatchLink(t *testing.T) {
	s, serr := LoadSchemas(schemasDir)
	if serr != nil || s == nil {
		t.Fatalf("LoadSchemas: %v", serr)
	}
	p := readSample(t, "feedback-triage/samples/v1.2.0/sample-feedback-triage.json")
	tr, reason := ReadTriage("t.json", envelopeOf(t, "feedback-triage", "1.2.0", t0, p), "unbound-force", s)
	if reason != "" {
		t.Fatalf("ReadTriage skipped the 1.2.0 sample: %q", reason)
	}
	if tr.DispatchID != p["dispatch_correlation_id"] || tr.DispatchID == "" {
		t.Errorf("DispatchID = %q, want the sample's %v", tr.DispatchID, p["dispatch_correlation_id"])
	}

	p["dispatch_correlation_id"] = "not-a-uuid"
	if _, reason := ReadTriage("t.json", envelopeOf(t, "feedback-triage", "1.2.0", t0, p), "unbound-force", s); reason != SkipSchema {
		t.Errorf("reason = %q, want %q for a malformed dispatch id", reason, SkipSchema)
	}

	old := triage(t, t0, "https://github.com/unbound-force/x/pull/42", 42, map[string]any{"file": "a.go", "line": 3})
	if tr, _ := ReadTriage("t.json", old, "unbound-force", s); tr == nil || tr.DispatchID != "" {
		t.Errorf("1.1.0 record = %+v, want one with no dispatch id", tr)
	}
}

// TestJoin_PrefersRecordedDispatch joins a triage to the dispatch it
// names even when a newer earlier dispatch exists, and falls back to
// the time rule when the named dispatch was not collected
// (triage-dispatch-link, CFO-FR-004).
func TestJoin_PrefersRecordedDispatch(t *testing.T) {
	cases := map[string]struct {
		dispatchID string
		want       []Outcome
	}{
		"recorded dispatch": {dispatchID: "old", want: []Outcome{FixedInPR, Unmatched, Unmatched}},
		"not collected":     {dispatchID: "elsewhere", want: []Outcome{Unmatched, FixedInPR, Unmatched}},
		"no record":         {dispatchID: "", want: []Outcome{Unmatched, FixedInPR, Unmatched}},
		"later dispatch":    {dispatchID: "after", want: []Outcome{Unmatched, Unmatched, FixedInPR}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rows := []Row{
				row(1, "old", "a.go", 10, t0),
				row(1, "new", "a.go", 10, t0.Add(time.Hour)),
				row(1, "after", "a.go", 10, t0.Add(3*time.Hour)),
			}
			tr := &triageRecord{Repo: "o/r", PR: 1, Written: t0.Add(2 * time.Hour), DispatchID: tc.dispatchID, Items: []triageItem{
				{File: "a.go", Line: 10, Decision: "accept", CommitSHA: "abc"},
			}}
			rows, jstats := Join(rows, []*triageRecord{tr}, nil)
			if len(rows) != 3 {
				t.Errorf("Join returned %d rows, want 3: no triage-only row when a dispatch matches", len(rows))
			}
			if jstats != (LookupStats{}) {
				t.Errorf("Join stats = %+v, want none with no lookup", jstats)
			}
			if TriageRowKey("o/r", 1, "T") == TriageRowKey("o/r", 2, "T") {
				t.Error("TriageRowKey ignores the PR")
			}
			for i, r := range rows {
				if r.Outcome != tc.want[i] {
					t.Errorf("row %d (%s): outcome = %s, want %s", i, r.CorrelationID, r.Outcome, tc.want[i])
				}
			}
		})
	}
}

// TestJoin_RecordedDispatchOtherPR ignores a named dispatch that
// belongs to another PR: the triage joins only within its own PR.
func TestJoin_RecordedDispatchOtherPR(t *testing.T) {
	rows := []Row{
		row(1, "mine", "a.go", 10, t0),
		row(2, "theirs", "a.go", 10, t0),
	}
	tr := &triageRecord{Repo: "o/r", PR: 1, Written: t0.Add(time.Hour), DispatchID: "theirs", Items: []triageItem{
		{File: "a.go", Line: 10, Decision: "reject"},
	}}
	joined, jstats := Join(rows, []*triageRecord{tr}, nil)
	if len(joined) != 2 {
		t.Errorf("Join returned %d rows, want 2", len(joined))
	}
	if jstats != (LookupStats{}) {
		t.Errorf("Join stats = %+v, want none with no lookup", jstats)
	}
	if rows[0].Outcome != Declined || rows[1].Outcome != Untriaged {
		t.Errorf("outcomes = %s, %s; want %s, %s", rows[0].Outcome, rows[1].Outcome, Declined, Untriaged)
	}
	if got := Label(&Triage{Decision: "reject"}, nil); got != Declined {
		t.Errorf("Label = %q, want %q", got, Declined)
	}
	if TriageRowKey("o/r", 1, "T") == TriageRowKey("o/r", 2, "T") {
		t.Error("TriageRowKey ignores the PR")
	}
}

func TestLoadSchemas_Missing(t *testing.T) {
	s, err := LoadSchemas(t.TempDir())
	if err == nil {
		t.Error("want error for a directory with no schemas")
	}
	if s != nil {
		t.Errorf("schemas = %+v, want none", s)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "review-dispatch"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"1.0.0", "1.1.0", "1.2.0"} {
		name := "v" + v + ".schema.json"
		b, _ := os.ReadFile(filepath.Join(schemasDir, "review-dispatch", name))
		if err := os.WriteFile(filepath.Join(dir, "review-dispatch", name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err = LoadSchemas(dir)
	if err == nil || !strings.Contains(err.Error(), "feedback-triage") {
		t.Errorf("err = %v, want a missing feedback-triage schema", err)
	}
	if s != nil {
		t.Errorf("schemas = %+v, want none when only some load", s)
	}
}

func TestStripProvider(t *testing.T) {
	for in, want := range map[string]string{
		"enmaas/rits/zai-org/glm-5-3": "rits/zai-org/glm-5-3",
		"opencode-go/deepseek-v4-pro": "deepseek-v4-pro",
		"plain":                       "plain",
	} {
		if got := stripProvider(in); got != want {
			t.Errorf("stripProvider(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoadSchemas_EveryVersion(t *testing.T) {
	s, err := LoadSchemas(schemasDir)
	if err != nil {
		t.Fatalf("LoadSchemas: %v", err)
	}
	if len(s.Dispatch) != 3 || !json.Valid(s.Dispatch["1.0.0"]) || !json.Valid(s.Dispatch["1.1.0"]) || !json.Valid(s.Dispatch["1.2.0"]) {
		t.Errorf("dispatch schemas = %d, want JSON 1.0.0, 1.1.0 and 1.2.0", len(s.Dispatch))
	}
	if len(s.Triage) != 3 || !json.Valid(s.Triage["1.0.0"]) || !json.Valid(s.Triage["1.1.0"]) || !json.Valid(s.Triage["1.2.0"]) {
		t.Errorf("triage schemas = %d, want JSON 1.0.0, 1.1.0 and 1.2.0", len(s.Triage))
	}
}

func TestRowKey_IdentityFields(t *testing.T) {
	base := Row{CorrelationID: "c", Severity: "LOW", File: "a.go", Line: 1, Description: "d"}
	key := RowKey(base)
	if !strings.HasPrefix(key, "c:") || len(key) != len("c:")+16 {
		t.Fatalf("key = %q, want the correlation id and 16 hex digits", key)
	}
	// These name the finding, so changing one names another finding.
	for name, mutate := range map[string]func(*Row){
		"correlation id": func(r *Row) { r.CorrelationID = "other" },
		"severity":       func(r *Row) { r.Severity = "HIGH" },
		"file":           func(r *Row) { r.File = "b.go" },
		"line":           func(r *Row) { r.Line = 2 },
		"description":    func(r *Row) { r.Description = "e" },
	} {
		r := base
		mutate(&r)
		if got := RowKey(r); got == key {
			t.Errorf("changing the %s kept key %q", name, got)
		}
	}
	// These differ between machines and runs of the tool, so they
	// must not split one finding into two.
	r := base
	r.Dispatch, r.Outcome, r.Triage, r.Dispatched = "/elsewhere/a.json", Declined, &Triage{}, t0
	if got := RowKey(r); got != key {
		t.Errorf("key = %q, want %q whatever the path, time and outcome", got, key)
	}
}

func TestLabel_Precedence(t *testing.T) {
	fixed := &Issue{State: "CLOSED", Reason: "COMPLETED", Closer: "Commit"}
	cases := map[string]struct {
		triage Triage
		issue  *Issue
		want   Outcome
	}{
		"accepted with a commit beats its issue": {Triage{Decision: "accept", CommitSHA: "abc"}, &Issue{State: "OPEN"}, FixedInPR},
		"modified with a commit":                 {Triage{Decision: "modify", CommitSHA: "abc"}, nil, FixedInPR},
		"rejected beats a fixed issue":           {Triage{Decision: "reject"}, fixed, Declined},
		"rejected with a commit":                 {Triage{Decision: "reject", CommitSHA: "abc"}, nil, Declined},
		"accepted without a commit":              {Triage{Decision: "accept"}, nil, Acknowledged},
		"accepted without a commit, issue fixed": {Triage{Decision: "accept"}, fixed, FixedLater},
		"issue closed as a duplicate":            {Triage{Decision: "file"}, &Issue{State: "CLOSED", Reason: "DUPLICATE"}, ClosedOther},
		"issue not planned, closed by a commit":  {Triage{Decision: "file"}, &Issue{State: "CLOSED", Reason: "NOT_PLANNED", Closer: "Commit"}, Declined},
		"issue open":                             {Triage{Decision: "file"}, &Issue{State: "OPEN"}, Open},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := Label(&tc.triage, tc.issue); got != tc.want {
				t.Errorf("Label = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestMerge_KeepsFirstCopy(t *testing.T) {
	first, second := row(1, "c", "a.go", 1, t0), row(1, "c", "a.go", 1, t0)
	if RowKey(first) != first.Key {
		t.Errorf("RowKey drift: %q vs %q", RowKey(first), first.Key)
	}
	first.Outcome, second.Outcome = Declined, Open
	got := Merge([]Row{first}, []Row{second})
	if len(got) != 1 || got[0].Outcome != Declined {
		t.Errorf("Merge = %+v, want only the first set's copy", got)
	}
}

func TestFindCheckouts_DepthOrderAndDuplicates(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{
		"b/repo",       // two levels down: found
		"a",            // one level down: found
		"a/nested",     // inside a checkout: not searched
		"c/d/too-deep", // three levels down: not found
		".hidden/repo", // under a dot directory: not searched
	} {
		if err := os.MkdirAll(filepath.Join(root, dir, ".uf", "artifacts"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	got, err := FindCheckouts([]string{filepath.Join(root, "b"), root})
	if err != nil {
		t.Fatalf("FindCheckouts: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("checkouts = %v, want the two below", got)
	}
	want := []string{filepath.Join(root, "a"), filepath.Join(root, "b", "repo")}
	if !slices.Equal(got, want) {
		t.Errorf("checkouts = %v, want %v", got, want)
	}
}

func TestFindCheckouts_MissingDir(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	got, err := FindCheckouts([]string{missing})
	if err == nil || !strings.Contains(err.Error(), missing) {
		t.Errorf("err = %v, want it to name %s", err, missing)
	}
	if got != nil {
		t.Errorf("checkouts = %v, want none", got)
	}
}

// TestReadDispatch_V110Verdict covers CFO-FR-001: a 1.1.0 artifact's
// finding carries its action and effort into the row, and the row key
// is the one it would have without them.
func TestReadDispatch_V110Verdict(t *testing.T) {
	p := readSample(t, "review-dispatch/samples/v1.1.0/sample-review-dispatch.json")
	f := finding(p)
	f["action"], f["effort"] = "defer", "S"
	run0(p)["findings"].([]any)[0].(map[string]any)["action"] = "defer"
	data := envelopeOf(t, "review-dispatch", "1.1.0", t0, p)
	rows, _, reason := ReadDispatch("d.json", data, "unbound-force/x", "unbound-force", loadSchemas(t))
	if reason != "" {
		t.Fatalf("skipped: %s", reason)
	}
	if len(rows) != 1 || rows[0].Action != "defer" || rows[0].Effort != "S" {
		t.Fatalf("rows = %+v, want one defer/S row", rows)
	}
	old, _, reason := ReadDispatch("d.json", dispatch(t, t0, nil), "unbound-force/x", "unbound-force", loadSchemas(t))
	if reason != "" {
		t.Fatalf("1.0.0 skipped: %s", reason)
	}
	if old[0].Action != "" || old[0].Effort != "" {
		t.Errorf("1.0.0 row = %+v, want no action or effort", old[0])
	}
	if rows[0].Key != old[0].Key {
		t.Errorf("key = %q, want the verdict-free key %q", rows[0].Key, old[0].Key)
	}
}

// TestReadDispatch_V110FloorBroken pins that a 1.1.0 artifact breaking
// a severity floor fails its schema.
func TestReadDispatch_V110FloorBroken(t *testing.T) {
	p := readSample(t, "review-dispatch/samples/v1.1.0/sample-review-dispatch.json")
	finding(p)["action"] = "dont-act"
	_, _, reason := ReadDispatch("d.json", envelopeOf(t, "review-dispatch", "1.1.0", t0, p), "unbound-force/x", "unbound-force", loadSchemas(t))
	if reason != SkipSchema {
		t.Errorf("reason = %q, want %q", reason, SkipSchema)
	}
}

// TestReadDispatch_V120Version covers the 1.2.0 artifact (port-review-
// dispatch-v1-v2 UF-FR-017): the optional opencode_version field parses
// without changing any row, a 1.2.0 envelope without the field parses
// too (optional on read), and a version breaking the field's pattern
// fails its schema.
func TestReadDispatch_V120Version(t *testing.T) {
	s := loadSchemas(t)
	p := readSample(t, "review-dispatch/samples/v1.2.0/sample-review-dispatch.json")
	base := readSample(t, "review-dispatch/samples/v1.1.0/sample-review-dispatch.json")
	baseRows, _, baseReason := ReadDispatch(
		"d.json", envelopeOf(t, "review-dispatch", "1.1.0", t0, base), "unbound-force/x", "unbound-force", s)
	if baseReason != "" {
		t.Fatalf("1.1.0 skipped: %s", baseReason)
	}

	rows, _, reason := ReadDispatch("d.json", envelopeOf(t, "review-dispatch", "1.2.0", t0, p), "unbound-force/x", "unbound-force", s)
	if reason != "" {
		t.Fatalf("skipped: %s", reason)
	}
	if len(rows) == 0 || len(rows) != len(baseRows) || rows[0].Key != baseRows[0].Key {
		t.Errorf("rows = %+v, want the 1.1.0 rows unchanged by opencode_version", rows)
	}

	// Optional on read: a 1.2.0 artifact without the field (the host did
	// not resolve a version) reads the same.
	delete(p, "opencode_version")
	rows, _, reason = ReadDispatch("d.json", envelopeOf(t, "review-dispatch", "1.2.0", t0, p), "unbound-force/x", "unbound-force", s)
	if reason != "" {
		t.Fatalf("fieldless 1.2.0 skipped: %s", reason)
	}
	if len(rows) == 0 || len(rows) != len(baseRows) || rows[0].Key != baseRows[0].Key {
		t.Errorf("fieldless rows = %+v, want the 1.1.0 rows", rows)
	}
}

// TestWriteReport_ActionCalibration covers CFO-FR-002: the By action
// group with a no-verdict line, the per-reviewer table and the count
// of dont-act findings fixed anyway.
func TestWriteReport_ActionCalibration(t *testing.T) {
	guard := []Reviewer{{Agent: "divisor-guard"}}
	mk := func(action string, o Outcome) Row {
		return Row{Outcome: o, Severity: "LOW", Action: action, Reviewers: guard, CorrelationID: "c1", Triage: &Triage{}}
	}
	rows := []Row{
		mk("act-now", FixedInPR), mk("act-now", FixedLater), mk("act-now", FixedInPR), mk("act-now", Declined),
		mk("dont-act", FixedLater), mk("dont-act", Acknowledged), mk("dont-act", Acknowledged), mk("dont-act", Declined),
		mk("", FixedInPR),
		{Outcome: Untriaged, Severity: "LOW", Action: "defer", Reviewers: guard, CorrelationID: "c2"},
	}
	var b bytes.Buffer
	if err := WriteReport(&b, rows, nil); err != nil {
		t.Fatalf("WriteReport: %v", err)
	}
	out := b.String()
	for _, want := range []string{
		"## By action", "| act-now | 4 | 4 | 3/4 (75%) |", "| dont-act | 4 | 4 | 1/4 (25%) |",
		"| (no verdict) | 1 | 1 | 1/1 (100%) |", "| defer | 1 | 0 | - |",
		"`dont-act` findings fixed anyway (in the PR or later): 1.",
		"## Action calibration by reviewer", "| divisor-guard | 3/4 (75%) | - | 1/4 (25%) |",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
	b.Reset()
	if err := WriteReport(&b, []Row{mk("", FixedInPR)}, nil); err != nil {
		t.Fatalf("WriteReport: %v", err)
	}
	if !strings.Contains(b.String(), "No findings carry an action verdict yet.") {
		t.Errorf("verdict-free report lacks the no-verdict note:\n%s", b.String())
	}
}
