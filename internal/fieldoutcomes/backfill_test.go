package fieldoutcomes

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// est is the fixture log's time zone.
var est = time.FixedZone("EST", -5*3600)

func utc(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestParseDispatchLog(t *testing.T) {
	f, err := os.Open("testdata/backfill/dispatch-log.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	runs, st, err := ParseDispatchLog(f, est)
	if err != nil {
		t.Fatalf("ParseDispatchLog: %v", err)
	}
	if st.Events != 6 || st.Remote != 2 {
		t.Errorf("stats = %+v, want 6 events, 2 remote", st)
	}
	want := []string{
		"review acme/widget#10 acme@one 2026-12-09T14:00:00Z",
		"feedback acme/widget#11 acme@one 2026-12-09T14:05:00Z",
		"ci acme/gadget#5 base 2026-12-10T19:00:00Z",
		"review acme/widget#3 acme@one 2026-12-07T13:00:00Z",
	}
	if len(runs) != len(want) {
		t.Fatalf("got %d runs, want %d: %+v", len(runs), len(want), runs)
	}
	for i, r := range runs {
		got := r.Task + " " + r.Repo + "#" + strconv.Itoa(r.Num) + " " + r.Workspace + " " + r.Start.Format(time.RFC3339)
		if got != want[i] || r.Source != SourceLog || !r.End.IsZero() || r.Dir != "" {
			t.Errorf("run %d = %q %+v, want %q", i, got, r, want[i])
		}
	}
}

func TestParseDispatchLog_LongLine(t *testing.T) {
	line := "2026/12/09 09:00:00 " + strings.Repeat("x", 17<<20) + "\n"
	runs, st, err := ParseDispatchLog(strings.NewReader(line), est)
	if len(runs) != 0 {
		t.Errorf("runs = %d, want none from a damaged log", len(runs))
	}
	if st != (LogStats{}) {
		t.Errorf("stats = %+v, want none from a damaged log", st)
	}
	if err == nil {
		t.Error("a line over the buffer: want an error")
	}
}

func readState(t *testing.T, root string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/backfill/state.json")
	if err != nil {
		t.Fatal(err)
	}
	return []byte(strings.ReplaceAll(string(b), "ROOT", root))
}

func TestParseRunRecords(t *testing.T) {
	runs, st, err := ParseRunRecords(readState(t, "/r"), false)
	if err != nil {
		t.Fatalf("ParseRunRecords: %v", err)
	}
	if st != (StateStats{Records: 6, Remote: 1, Manual: 1, Bad: 1}) {
		t.Errorf("stats = %+v", st)
	}
	if len(runs) != 3 {
		t.Fatalf("got %d runs, want 3: %+v", len(runs), runs)
	}
	r := runs[0]
	if r.Num != 11 || r.Task != "feedback" || r.Dir != "/r/acme@one/widget" || r.Workspace != "acme@one" ||
		!r.Start.Equal(utc("2026-12-09T14:05:30.5Z")) || !r.End.Equal(utc("2026-12-09T14:20:00Z")) || r.Source != SourceState {
		t.Errorf("first run = %+v", r)
	}
	if runs[2].Num != 16 || !runs[2].End.IsZero() {
		t.Errorf("numeric Num, no end: %+v", runs[2])
	}
	all, st, err := ParseRunRecords(readState(t, "/r"), true)
	if err != nil || len(all) != 4 || st.Manual != 0 {
		t.Errorf("includeManual: %d runs, %+v, %v; want 4", len(all), st, err)
	}
	if _, _, err := ParseRunRecords([]byte("{"), false); err == nil {
		t.Error("bad JSON: want an error")
	}
}

func TestMergeRuns(t *testing.T) {
	logRuns := []Run{
		{Workspace: "w", Repo: "o/r", Num: 1, Task: "review", Start: utc("2026-12-09T10:00:00Z"), Source: SourceLog},
		{Workspace: "w", Repo: "o/r", Num: 1, Task: "review", Start: utc("2026-12-09T12:00:00Z"), Source: SourceLog},
		{Workspace: "w", Repo: "o/r", Num: 2, Task: "review", Start: utc("2026-12-09T09:00:00Z"), Source: SourceLog},
	}
	stateRuns := []Run{
		{Workspace: "w", Repo: "o/r", Num: 1, Task: "review", Start: utc("2026-12-09T10:00:30Z"),
			End: utc("2026-12-09T10:30:00Z"), Dir: "/d", Source: SourceState},
		{Workspace: "w", Repo: "o/r", Num: 2, Task: "feedback", Start: utc("2026-12-09T09:01:00Z"), Source: SourceState},
	}
	got := MergeRuns(logRuns, stateRuns)
	want := []string{"2 review log", "2 feedback state", "1 review log+state", "1 review log"}
	if len(got) != len(want) {
		t.Fatalf("got %d runs, want %d: %+v", len(got), len(want), got)
	}
	for i, r := range got {
		if s := strconv.Itoa(r.Num) + " " + r.Task + " " + r.Source; s != want[i] {
			t.Errorf("run %d = %q, want %q", i, s, want[i])
		}
	}
	if got[2].Dir != "/d" || got[2].End.IsZero() {
		t.Errorf("merged run keeps the record's checkout and end: %+v", got[2])
	}
}

func TestInWindow(t *testing.T) {
	runs := []Run{
		{Num: 1, Start: utc("2026-12-08T05:00:00Z")},
		{Num: 2, Start: utc("2026-12-10T00:00:00Z")},
		{Num: 3, Start: utc("2026-12-13T05:00:00Z")},
		{Num: 4, Start: utc("2026-12-01T00:00:00Z")},
	}
	in := InWindow(runs, utc("2026-12-08T05:00:00Z"), utc("2026-12-13T05:00:00Z"))
	if len(in) != 2 || in[0].Num != 1 || in[1].Num != 2 {
		t.Errorf("InWindow = %+v, want runs 1 and 2 (start inclusive, end exclusive)", in)
	}
}

func TestResolveDirs(t *testing.T) {
	runs := []Run{
		{Workspace: "a@one", Repo: "a/x", Dir: "/root/a@one/x"},
		{Workspace: "a@one", Repo: "a/y"},
		{Workspace: "base", Repo: "a/z"},
		{Workspace: "abs", Repo: "a/z"},
		{Workspace: "b@two", Repo: "b/q"},
	}
	got := ResolveDirs(runs, "/root", map[string]string{"base": "a", "abs": "/elsewhere"})
	want := []string{"/root/a@one/x", "/root/a@one/y", "/root/a/z", "/elsewhere/z", "/root/b@two/q"}
	if len(got) != len(want) {
		t.Fatalf("ResolveDirs: %d runs, want %d", len(got), len(want))
	}
	for i, r := range got {
		if r.Dir != want[i] || r.Repo != runs[i].Repo {
			t.Errorf("run %d = %+v, want dir %q", i, r, want[i])
		}
	}
	if runs[1].Dir != "" {
		t.Error("ResolveDirs changed its input")
	}
}

// writeArtifact writes data at rel under checkout and sets its time.
func writeArtifact(t *testing.T, checkout, rel string, data []byte, mtime time.Time) {
	t.Helper()
	p := filepath.Join(checkout, ".uf", "artifacts", rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if !mtime.IsZero() {
		if err := os.Chtimes(p, mtime, mtime); err != nil {
			t.Fatal(err)
		}
	}
}

func councilAt(t *testing.T, ts string, ic map[string]any) []byte {
	t.Helper()
	return envelopeOf(t, "review-dispatch", "1.0.0", utc(ts), map[string]any{
		"command": "review-council", "input_context": ic,
	})
}

func triageAt(t *testing.T, ts string, pr int) []byte {
	t.Helper()
	return envelopeOf(t, "feedback-triage", "1.1.0", utc(ts), map[string]any{"pr_number": pr})
}

// backfillFixture builds a root of checkouts and the runs the fixture
// log and records give for it, in the window 2026-12-08 to 12-13 EST.
func backfillFixture(t *testing.T) (string, []Run) {
	t.Helper()
	root := t.TempDir()
	widget := filepath.Join(root, "acme@one", "widget")
	pr := func(n int) map[string]any { return map[string]any{"kind": "pr", "pr_number": n} }
	writeArtifact(t, widget, "dispatch/a.json", councilAt(t, "2026-12-09T14:20:00Z", pr(10)), time.Time{})
	writeArtifact(t, widget, "dispatch/b.json", councilAt(t, "2026-12-09T18:00:00Z", pr(10)), time.Time{})
	writeArtifact(t, widget, "dispatch/c.json", councilAt(t, "2026-12-09T14:20:00Z",
		map[string]any{"kind": "local", "pr_number": 0}), time.Time{})
	writeArtifact(t, widget, "dispatch/d.failure.json",
		envelopeOf(t, "review-dispatch-failure", "1.0.0", utc("2026-12-09T14:20:00Z"), map[string]any{}), time.Time{})
	writeArtifact(t, widget, "dispatch/e.json", []byte("{"), time.Time{})
	writeArtifact(t, widget, "dispatch/f.json", councilAt(t, "2026-12-09T14:20:00Z", pr(99)), time.Time{})
	writeArtifact(t, widget, "dispatch/g.json", councilAt(t, "2026-12-12T15:10:00Z",
		map[string]any{"kind": "issue", "issue_number": 14}), time.Time{})
	writeArtifact(t, widget, "dispatch/h.json",
		[]byte(`{"artifact_type":"review-dispatch","payload":{"input_context":{"kind":"pr","pr_number":16}}}`),
		utc("2026-12-12T17:30:00Z"))
	writeArtifact(t, widget, "feedback-triage/pr-11-round-1.json", triageAt(t, "2026-12-09T14:19:00Z", 11), time.Time{})
	writeArtifact(t, widget, "feedback-triage/pr-11-round-2.json", triageAt(t, "2026-12-09T14:30:00Z", 11), time.Time{})
	gadget := filepath.Join(root, "acme", "gadget")
	writeArtifact(t, gadget, "feedback-triage/pr-5-round-1.json", triageAt(t, "2026-12-10T19:30:00Z", 5),
		utc("2026-12-10T19:31:00Z"))
	writeArtifact(t, filepath.Join(root, "other@x", "thing"), "dispatch/z.json",
		councilAt(t, "2026-12-09T14:20:00Z", pr(10)), time.Time{})

	f, err := os.Open("testdata/backfill/dispatch-log.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	logRuns, _, err := ParseDispatchLog(f, est)
	if err != nil {
		t.Fatal(err)
	}
	stateRuns, _, err := ParseRunRecords(readState(t, root), false)
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 12, 8, 0, 0, 0, 0, est)
	runs := InWindow(MergeRuns(logRuns, stateRuns), from, from.AddDate(0, 0, 5))
	return root, ResolveDirs(runs, root, map[string]string{"base": "acme"})
}

func TestSelectArtifacts(t *testing.T) {
	root, runs := backfillFixture(t)
	if len(runs) != 5 {
		t.Fatalf("fixture runs: %d, want 5: %+v", len(runs), runs)
	}
	runs = append(runs, Run{Workspace: "gone", Repo: "acme/gone", Num: 1, Dir: filepath.Join(root, "gone", "gone"),
		Start: utc("2026-12-09T00:00:00Z")})
	res, err := SelectArtifacts(BackfillOptions{Root: root, Runs: runs, Slack: 2 * time.Minute})
	if err != nil {
		t.Fatalf("SelectArtifacts: %v", err)
	}
	var got []string
	for _, s := range res.Selected {
		rel, _ := filepath.Rel(root, filepath.Join(s.Checkout, s.Rel))
		got = append(got, filepath.ToSlash(rel)+" "+s.Run.Task)
	}
	want := []string{
		"acme/gadget/.uf/artifacts/feedback-triage/pr-5-round-1.json ci",
		"acme@one/widget/.uf/artifacts/dispatch/a.json review",
		"acme@one/widget/.uf/artifacts/dispatch/g.json review",
		"acme@one/widget/.uf/artifacts/dispatch/h.json review",
		"acme@one/widget/.uf/artifacts/feedback-triage/pr-11-round-1.json feedback",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("selected:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	wantSkips := Skips{
		"dispatch: " + SkipOutsideRun:        1,
		"dispatch: " + SkipNoNumber:          1,
		"dispatch: " + SkipNotCouncil:        1,
		"dispatch: " + SkipBadJSON:           1,
		"dispatch: " + SkipNoRunForPR:        1,
		"dispatch: " + SkipNoRunHere:         1,
		"feedback-triage: " + SkipOutsideRun: 1,
	}
	if len(res.Skips) != len(wantSkips) {
		t.Errorf("skips = %v, want %v", res.Skips, wantSkips)
	}
	for k, v := range wantSkips {
		if res.Skips[k] != v {
			t.Errorf("skips[%q] = %d, want %d (all: %v)", k, res.Skips[k], v, res.Skips)
		}
	}
	if res.Checkouts != 3 || res.Considered != 12 || res.Matched != 5 {
		t.Errorf("checkouts %d, considered %d, matched %d; want 3, 12, 5", res.Checkouts, res.Considered, res.Matched)
	}
	if len(res.MissingDirs) != 1 || res.MissingDirs[0].Workspace != "gone" {
		t.Errorf("missing dirs = %+v", res.MissingDirs)
	}
	if _, err := SelectArtifacts(BackfillOptions{Root: filepath.Join(root, "nope")}); err == nil {
		t.Error("missing root: want an error")
	}
}

func TestMatchRun_LatestStartWins(t *testing.T) {
	opts := BackfillOptions{MaxRun: time.Hour, Runs: []Run{
		{Num: 1, Start: utc("2026-12-09T10:00:00Z")},
		{Num: 1, Start: utc("2026-12-09T10:30:00Z")},
		{Num: 1, Start: utc("2026-12-09T10:10:00Z")},
	}}
	if i, reason := matchRun(opts, []int{0, 1, 2}, 1, utc("2026-12-09T10:40:00Z")); i != 1 || reason != "" {
		t.Errorf("matchRun = %d %q, want 1", i, reason)
	}
}

func TestStage(t *testing.T) {
	root, runs := backfillFixture(t)
	res, err := SelectArtifacts(BackfillOptions{Root: root, Runs: runs, Slack: 2 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if res == nil {
		t.Fatal("SelectArtifacts returned no result")
	}
	sruns, sst, serr := ParseRunRecords(readState(t, root), false)
	if len(sruns) != 3 {
		t.Errorf("ParseRunRecords = %d runs, want 3", len(sruns))
	}
	if sst != (StateStats{Records: 6, Remote: 1, Manual: 1, Bad: 1}) {
		t.Errorf("ParseRunRecords stats = %+v", sst)
	}
	if serr != nil {
		t.Errorf("ParseRunRecords: %v", serr)
	}
	checkouts, cerr := FindCheckouts([]string{root})
	if len(checkouts) == 0 {
		t.Errorf("FindCheckouts found no checkout under the fixture root: %v", cerr)
	}
	if cerr != nil {
		t.Errorf("FindCheckouts: %v", cerr)
	}
	out := filepath.Join(t.TempDir(), "stage")
	opts := StageOptions{
		Root: root, Out: out, Host: "dispatcher", CollectedAt: utc("2026-12-25T12:00:00Z"),
		RemoteOf: func(c string) string {
			if strings.HasSuffix(c, "widget") {
				return "git@github.com:acme/widget.git\n"
			}
			return ""
		},
	}
	n, err := Stage(opts, res.Selected)
	if err != nil {
		t.Fatalf("Stage: %v", err)
	}
	if n != 2 {
		t.Errorf("Stage: %d checkouts, want 2", n)
	}
	a := filepath.Join(out, "acme@one", "widget", ".uf", "artifacts", "dispatch", "a.json")
	fi, err := os.Stat(a)
	if err != nil {
		t.Fatalf("staged artifact: %v", err)
	}
	if fi.Mode().Perm() != 0o644 {
		t.Errorf("staged mode %v, want 0644", fi.Mode().Perm())
	}
	src, _ := os.Stat(filepath.Join(root, "acme@one", "widget", ".uf", "artifacts", "dispatch", "a.json"))
	if !fi.ModTime().Equal(src.ModTime()) {
		t.Errorf("staged mtime %v, want %v", fi.ModTime(), src.ModTime())
	}
	if _, err := os.Stat(filepath.Join(out, "acme@one", "widget", ".uf", "artifacts", "dispatch", "b.json")); err == nil {
		t.Error("an unmatched artifact was staged")
	}
	b, err := os.ReadFile(filepath.Join(out, "acme@one", "widget", ProvenanceFile))
	if err != nil {
		t.Fatal(err)
	}
	wantProv := `{
  "checkout": "` + filepath.Join(root, "acme@one", "widget") + `",
  "collected_at": "2026-12-25T12:00:00Z",
  "host": "dispatcher",
  "owner_repo": "acme/widget",
  "remote_url": "git@github.com:acme/widget.git",
  "ws": "one"
}
`
	if string(b) != wantProv {
		t.Errorf("provenance:\n%s\nwant:\n%s", b, wantProv)
	}
	var p Provenance
	b, _ = os.ReadFile(filepath.Join(out, "acme", "gadget", ProvenanceFile))
	if err := json.Unmarshal(b, &p); err != nil || p.WS != "" || p.OwnerRepo != "" || p.Host != "dispatcher" {
		t.Errorf("base checkout provenance = %+v, %v", p, err)
	}
	if got := RepoFromProvenance(filepath.Join(out, "acme@one", "widget")); got != "acme/widget" {
		t.Errorf("collect reads the staged repo as %q", got)
	}
	if _, err := Stage(opts, res.Selected); err == nil {
		t.Error("staging over an existing stage: want an error")
	}
	bad := []Selected{{Checkout: t.TempDir(), Rel: "x"}}
	if _, err := Stage(opts, bad); err == nil {
		t.Error("checkout outside the root: want an error")
	}
	missing := []Selected{{Checkout: filepath.Join(root, "acme@one", "widget"), Rel: "nope.json"}}
	if _, err := Stage(StageOptions{Root: root, Out: t.TempDir(), RemoteOf: opts.RemoteOf}, missing); err == nil {
		t.Error("missing source: want an error")
	}
}

func TestRemoteOwnerRepo(t *testing.T) {
	for url, want := range map[string]string{
		"git@github.com:acme/widget.git":     "acme/widget",
		"https://github.com/acme/widget":     "acme/widget",
		"ssh://git@example.com/acme/widget/": "acme/widget",
		"":                                   "",
	} {
		if got := remoteOwnerRepo(url); got != want {
			t.Errorf("remoteOwnerRepo(%q) = %q, want %q", url, got, want)
		}
	}
}
