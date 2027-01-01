package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unbound-force/unbound-force/internal/fieldoutcomes"
)

// fakeGH answers gh api calls by path, recording the arguments.
type fakeGH struct {
	answers map[string]string
	fail    map[string]error
	calls   [][]string
}

func (f *fakeGH) run(args ...string) ([]byte, error) {
	f.calls = append(f.calls, args)
	path := args[0]
	if path == "--paginate" {
		path = args[1]
	}
	if err := f.fail[path]; err != nil {
		return nil, err
	}
	a, ok := f.answers[path]
	if !ok {
		return nil, fmt.Errorf("no answer for %s", path)
	}
	return []byte(a), nil
}

const prPath = "repos/acme/widget/pulls/7"

func ghAnswers() map[string]string {
	return map[string]string{
		prPath: `{"state":"closed","merged":true,"head":"bbbbbbb2"}`,
		prPath + "/comments?per_page=100": `{"id":11,"in_reply_to_id":null,"login":"bot","path":"a.go","line":41,"original_line":41,"body":"**HIGH**: x","created_at":"2026-12-20T10:01:00Z"}
{"id":12,"in_reply_to_id":11,"login":"alice","path":"a.go","line":null,"original_line":41,"body":"Addressed in ` + "`33440da`" + `: done","created_at":"2026-12-20T10:05:00Z"}
`,
		prPath + "/reviews?per_page=100":                `{"id":900,"login":"bot","commit_id":"aaaaaaa1","body":"## Council Review","submitted_at":"2026-12-20T10:02:00Z"}` + "\n",
		prPath + "/commits?per_page=100":                `{"sha":"33440da3440000","message":"fix: a"}` + "\n" + `{"sha":"bbbbbbb2000","message":"test: b"}` + "\n",
		"repos/acme/widget/commits/e95ab7e":             `{"sha":"e95ab7e7000","message":"fix: a"}`,
		"repos/acme/widget/compare/aaaaaaa1...bbbbbbb2": `{"files":[{"filename":"a.go","previous_filename":null,"status":"modified","patch":"@@ -38,5 +38,7 @@"}]}`,
	}
}

func TestGHSource(t *testing.T) {
	f := &fakeGH{answers: ghAnswers()}
	g := ghSource{run: f.run}
	pr, err := g.PR("acme/widget", 7)
	if err != nil {
		t.Fatalf("PR: %v", err)
	}
	if pr.Info.Head != "bbbbbbb2" || !pr.Info.Merged || len(pr.Comments) != 2 || pr.Comments[1].ReplyTo != 11 ||
		len(pr.Reviews) != 1 || pr.Reviews[0].CommitID != "aaaaaaa1" || len(pr.Commits) != 2 {
		t.Errorf("PR = %+v", pr)
	}
	if f.calls[1][0] != "--paginate" || f.calls[1][2] != "--jq" {
		t.Errorf("list call = %v", f.calls[1])
	}
	if pr.Messages["33440da3440000"] != "fix: a" {
		t.Errorf("messages = %v", pr.Messages)
	}
	c, err := g.Compare("acme/widget", "aaaaaaa1", "bbbbbbb2")
	if err != nil || len(c.Files) != 1 || c.Files[0].Patch == "" {
		t.Errorf("Compare = %+v, %v", c, err)
	}
	cm, err := g.Commit("acme/widget", "e95ab7e")
	if err != nil || cm.SHA != "e95ab7e7000" || cm.Message != "fix: a" {
		t.Errorf("Commit = %+v, %v", cm, err)
	}
}

func TestGHSource_Errors(t *testing.T) {
	boom := errors.New("boom")
	for _, path := range []string{prPath, prPath + "/comments?per_page=100", prPath + "/reviews?per_page=100", prPath + "/commits?per_page=100"} {
		f := &fakeGH{answers: ghAnswers(), fail: map[string]error{path: boom}}
		if _, err := (ghSource{run: f.run}).PR("acme/widget", 7); !errors.Is(err, boom) {
			t.Errorf("%s fails: err = %v", path, err)
		}
	}
	bad := ghAnswers()
	bad[prPath] = "{"
	if _, err := (ghSource{run: (&fakeGH{answers: bad}).run}).PR("acme/widget", 7); err == nil {
		t.Error("bad PR JSON: want error")
	}
	bad = ghAnswers()
	bad[prPath+"/reviews?per_page=100"] = "{nope}\n"
	if _, err := (ghSource{run: (&fakeGH{answers: bad}).run}).PR("acme/widget", 7); err == nil {
		t.Error("bad review line: want error")
	}
	bad = ghAnswers()
	bad["repos/acme/widget/compare/a...b"] = "["
	g := ghSource{run: (&fakeGH{answers: bad}).run}
	if _, err := g.Compare("acme/widget", "a", "b"); err == nil {
		t.Error("bad compare JSON: want error")
	}
	if _, err := g.Compare("acme/widget", "c", "d"); err == nil {
		t.Error("compare fails: want error")
	}
	bad["repos/acme/widget/commits/e95ab7e"] = "{"
	if _, err := g.Commit("acme/widget", "e95ab7e"); err == nil {
		t.Error("bad commit JSON: want error")
	}
	if _, err := g.Commit("acme/widget", "f00dfee"); err == nil {
		t.Error("commit fails: want error")
	}
	var out []int
	if err := decodeLines(strings.NewReader(`"x"`+"\n"), &out, "x"); err == nil {
		t.Error("wrong element type: want error")
	}
	if err := decodeLines(errReader{}, &out, "x"); err == nil {
		t.Error("read error: want error")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("broken pipe") }

func TestRestError(t *testing.T) {
	err := restError(errors.New("exit status 1"), []byte("gh: API rate limit exceeded for user (HTTP 403)\n"))
	if !errors.Is(err, fieldoutcomes.ErrRateLimited) || !strings.Contains(err.Error(), "HTTP 403") {
		t.Errorf("rate limit error = %v", err)
	}
	err = restError(errors.New("exit status 1"), []byte("gh: Not Found (HTTP 404)"))
	if errors.Is(err, fieldoutcomes.ErrRateLimited) || !strings.Contains(err.Error(), "Not Found") {
		t.Errorf("not found error = %v", err)
	}
	if err := restError(errors.New("exit status 1"), nil); err.Error() != "gh api: exit status 1" {
		t.Errorf("bare error = %v", err)
	}
}

func TestRun_CollectEvidence(t *testing.T) {
	root := t.TempDir()
	art := filepath.Join(root, "repo", ".uf", "artifacts", "dispatch")
	if err := os.MkdirAll(art, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(art, "a.json"), sampleDispatch(t), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "field")
	d := offline()
	f := &fakeGH{answers: map[string]string{}}
	d.evidence = ghSource{run: f.run}
	var stdout, stderr bytes.Buffer
	args := []string{"collect", "-schemas", "../../schemas", "-out", out, "-evidence", "-council-login", "bot", "-council-login", "alice", root}
	if code := run(args, &stdout, &stderr, d); code != 0 {
		t.Fatalf("collect = %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "evidence: 1 PRs (1 failed), 0 compares (0 failed)") ||
		!strings.Contains(stdout.String(), "evidence: first error:") {
		t.Errorf("stdout = %q", stdout.String())
	}
	report, err := os.ReadFile(filepath.Join(out, reportName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(report), "Council accounts: `bot`, `alice`.") {
		t.Errorf("report lacks the accounts:\n%s", report)
	}
	if _, err := os.Stat(filepath.Join(out, "evidence-cache")); !os.IsNotExist(err) {
		t.Errorf("a failed lookup should cache nothing: %v", err)
	}
	if o := evidenceOptions(out, "", nil, nil); o == nil {
		t.Error("evidenceOptions returned nil options")
	} else if c, ok := o.Source.(fieldoutcomes.CachedSource); !ok || c.Dir != filepath.Join(out, "evidence-cache") {
		t.Errorf("options = %+v", o.Source)
	}
	runs, lerr := loadRuns(&backfillConfig{}, &stdout)
	if len(runs) != 0 {
		t.Errorf("loadRuns = %d runs, %v", len(runs), lerr)
	}
	if lerr != nil {
		t.Errorf("loadRuns: %v", lerr)
	}
	rows, rerr := readDataset(filepath.Join(out, datasetName))
	if len(rows) == 0 {
		t.Errorf("readDataset = %d rows, %v", len(rows), rerr)
	}
	if rerr != nil {
		t.Errorf("readDataset: %v", rerr)
	}
	if werr := write(filepath.Join(t.TempDir(), "w"), rows, fieldoutcomes.Skips{}); werr != nil {
		t.Errorf("write = %v", werr)
	}
}

func TestEvidenceOptionsAndPrint(t *testing.T) {
	o := evidenceOptions("out", "", nil, nil)
	if c, ok := o.Source.(fieldoutcomes.CachedSource); !ok || c.Dir != filepath.Join("out", "evidence-cache") {
		t.Errorf("default cache = %+v", o.Source)
	}
	if c := evidenceOptions("out", "/x", []string{"a"}, nil).Source.(fieldoutcomes.CachedSource); c.Dir != "/x" {
		t.Errorf("cache = %q", c.Dir)
	}
	var b bytes.Buffer
	printEvidence(&b, nil)
	printEvidence(&b, &fieldoutcomes.EvidenceStats{PRs: 3, RateLimited: true})
	if b.String() != "evidence: 3 PRs (0 failed), 0 compares (0 failed)\nevidence: stopped after a GitHub rate limit; the rest is unknown\n" {
		t.Errorf("print = %q", b.String())
	}
	b.Reset()
	printEvidence(&b, &fieldoutcomes.EvidenceStats{PRs: 3, Commits: 2, CommitsFailed: 1})
	// the first line keeps its shape: the nightly collect parses it.
	if b.String() != "evidence: 3 PRs (0 failed), 0 compares (0 failed)\nevidence: 2 commits looked up for rebased PRs (1 failed)\n" {
		t.Errorf("print = %q", b.String())
	}
}

func TestGHAPI_FakeGH(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nif [ \"$2\" = fail ]; then echo 'gh: API rate limit exceeded' >&2; exit 1; fi\necho \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	out, err := ghAPI("repos/acme/widget/pulls/7", "--jq", ".x")
	if err != nil || strings.TrimSpace(string(out)) != "api repos/acme/widget/pulls/7 --jq .x" {
		t.Errorf("ghAPI = %q, %v", out, err)
	}
	if _, err := ghAPI("fail"); !errors.Is(err, fieldoutcomes.ErrRateLimited) {
		t.Errorf("ghAPI fail = %v", err)
	}
}
