package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unbound-force/unbound-force/internal/fieldoutcomes"
)

// sampleDispatch wraps the published review-dispatch sample in an
// artifact envelope.
func sampleDispatch(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("../../schemas/review-dispatch/samples/sample-review-dispatch.json")
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(map[string]any{
		"timestamp": "2026-12-01T12:00:00Z", "artifact_type": "review-dispatch",
		"schema_version": "1.0.0", "payload": json.RawMessage(b),
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func offline() deps {
	return deps{
		lookup: func(string, int) (fieldoutcomes.Issue, error) { return fieldoutcomes.Issue{}, nil },
		repoOf: func(string) string { return "unbound-force/x" },
	}
}

func TestRun_Usage(t *testing.T) {
	for _, args := range [][]string{nil, {"bogus"}} {
		var stderr bytes.Buffer
		if code := run(args, &bytes.Buffer{}, &stderr, offline()); code != 2 || !strings.Contains(stderr.String(), "usage:") {
			t.Errorf("run(%v) = %d, %q; want 2 with usage", args, code, stderr.String())
		}
	}
}

func TestRun_Errors(t *testing.T) {
	dir := t.TempDir()
	for name, args := range map[string][]string{
		"collect without dirs": {"collect", "-schemas", "../../schemas"},
		"collect bad schemas":  {"collect", "-schemas", dir, dir},
		"collect bad flag":     {"collect", "-nope"},
		"collect missing dir":  {"collect", "-schemas", "../../schemas", filepath.Join(dir, "missing")},
		"merge without sets":   {"merge"},
		"merge bad flag":       {"merge", "-nope"},
		"merge missing set":    {"merge", "-out", dir, filepath.Join(dir, "none.jsonl")},
		"report two args":      {"report", "a", "b"},
		"report missing set":   {"report", filepath.Join(dir, "none.jsonl")},
	} {
		t.Run(name, func(t *testing.T) {
			var stderr bytes.Buffer
			if code := run(args, &bytes.Buffer{}, &stderr, offline()); code != 1 {
				t.Errorf("code = %d, want 1 (stderr %q)", code, stderr.String())
			}
		})
	}
}

func TestRun_CollectMergeReport(t *testing.T) {
	root := t.TempDir()
	art := filepath.Join(root, "repo", ".uf", "artifacts", "dispatch")
	if err := os.MkdirAll(art, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(art, "a.json"), sampleDispatch(t), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "field")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"collect", "-schemas", "../../schemas", "-out", out, root}, &stdout, &stderr, offline()); code != 0 {
		t.Fatalf("collect = %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "1 checkouts, 1 dispatch and 0 triage artifacts: 1 findings") {
		t.Errorf("collect output = %q", stdout.String())
	}
	dataset := filepath.Join(out, datasetName)
	report, err := os.ReadFile(filepath.Join(out, reportName))
	if err != nil || !strings.Contains(string(report), "1 findings on 1 PRs") {
		t.Errorf("report = %q, %v", report, err)
	}

	merged := filepath.Join(t.TempDir(), "merged")
	stdout.Reset()
	if code := run([]string{"merge", "-out", merged, dataset, dataset}, &stdout, &stderr, offline()); code != 0 {
		t.Fatalf("merge = %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "1 findings") {
		t.Errorf("merge output = %q, want the duplicate dropped", stdout.String())
	}

	stdout.Reset()
	if code := run([]string{"report", filepath.Join(merged, datasetName)}, &stdout, &stderr, offline()); code != 0 {
		t.Fatalf("report = %d: %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "| divisor-guard | 1 |") {
		t.Errorf("report output = %q", stdout.String())
	}
}

func TestRun_CollectLookupError(t *testing.T) {
	d := offline()
	d.repoOf = func(string) string { return "" }
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".uf", "artifacts"), 0o755); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out-is-a-file")
	if err := os.WriteFile(out, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if code := run([]string{"collect", "-schemas", "../../schemas", "-out", out, root}, &bytes.Buffer{}, &stderr, d); code != 1 {
		t.Errorf("collect into a file path = %d, want 1", code)
	}
}

func TestWrite_ReportPathTaken(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, reportName), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, nil, nil); err == nil || !strings.Contains(err.Error(), "write report") {
		t.Errorf("err = %v, want a report write error", err)
	}
	dir = t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, datasetName), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := write(dir, nil, nil); err == nil || !strings.Contains(err.Error(), "write dataset") {
		t.Errorf("err = %v, want a dataset write error", err)
	}
}

func TestParseIssue(t *testing.T) {
	cases := map[string]struct {
		body string
		want fieldoutcomes.Issue
		err  string
	}{
		"closed by a merged PR": {
			body: `{"data":{"repository":{"issue":{"state":"CLOSED","stateReason":"COMPLETED","timelineItems":{"nodes":[{"closer":{"__typename":"PullRequest","number":9,"merged":true}}]}}}}}`,
			want: fieldoutcomes.Issue{Repo: "o/r", Number: 3, State: "CLOSED", Reason: "COMPLETED", Closer: "PullRequest", ClosingPR: 9, ClosingPRMerged: true},
		},
		"closed by hand": {
			body: `{"data":{"repository":{"issue":{"state":"CLOSED","stateReason":"NOT_PLANNED","timelineItems":{"nodes":[{"closer":null}]}}}}}`,
			want: fieldoutcomes.Issue{Repo: "o/r", Number: 3, State: "CLOSED", Reason: "NOT_PLANNED"},
		},
		"open": {
			body: `{"data":{"repository":{"issue":{"state":"OPEN","stateReason":null,"timelineItems":{"nodes":[]}}}}}`,
			want: fieldoutcomes.Issue{Repo: "o/r", Number: 3, State: "OPEN"},
		},
		"missing":  {body: `{"data":{"repository":{"issue":null}}}`, err: "not found"},
		"not JSON": {body: `<html>`, err: "decode issue"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := parseIssue("o/r", 3, []byte(tc.body))
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Errorf("err = %v, want %q", err, tc.err)
				}
				if got != (fieldoutcomes.Issue{}) {
					t.Errorf("issue = %+v, want none with an error", got)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Errorf("parseIssue = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

// readJSON decodes a schema sample.
func readJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// envelope wraps a payload in an artifact envelope.
func envelope(t *testing.T, artifactType, version, ts string, payload any) []byte {
	t.Helper()
	out, err := json.Marshal(map[string]any{
		"timestamp": ts, "artifact_type": artifactType, "schema_version": version, "payload": payload,
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// filedCheckout writes a checkout whose dispatch has two findings and
// whose triage filed issues 7 and 8 from them, and returns its path.
func filedCheckout(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	d := readJSON(t, "../../schemas/review-dispatch/samples/sample-review-dispatch.json")
	f0 := d["findings"].([]any)[0].(map[string]any)
	f1 := map[string]any{}
	for k, v := range f0 {
		f1[k] = v
	}
	f1["line"], f1["description"] = 60.0, "second finding"
	d["findings"] = []any{f0, f1}
	tr := readJSON(t, "../../schemas/feedback-triage/samples/v1.1.0/sample-feedback-triage.json")
	base := tr["items"].([]any)[0].(map[string]any)
	var items []any
	for i, line := range []float64{42, 60} {
		it := map[string]any{}
		for k, v := range base {
			it[k] = v
		}
		it["file"], it["line"], it["decision"] = f0["file"], line, "file"
		it["filed_issue_number"], it["filed_issue_url"], it["commit_sha"] = 7.0+float64(i), nil, nil
		items = append(items, it)
	}
	tr["pr_url"], tr["pr_number"], tr["items"] = "https://github.com/unbound-force/x/pull/42", 42.0, items
	for dir, data := range map[string][]byte{
		"dispatch":        envelope(t, "review-dispatch", "1.0.0", "2026-12-01T12:00:00Z", d),
		"feedback-triage": envelope(t, "feedback-triage", "1.1.0", "2026-12-01T13:00:00Z", tr),
	} {
		p := filepath.Join(root, ".uf", "artifacts", dir)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "a.json"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestRun_CollectLookupFailures(t *testing.T) {
	cases := map[string]struct {
		fail     func(n int) bool
		code     int
		stdout   string
		stderr   string
		outcomes string
	}{
		"none fail": {fail: func(int) bool { return false }, code: 0, outcomes: "| `open` | 2 |"},
		"one fails": {
			fail: func(n int) bool { return n == 8 }, code: 0,
			stdout: "1 of 2 issue lookups failed (2 calls made)", outcomes: "| `lookup-failed` | 1 |",
		},
		"all fail": {
			fail: func(int) bool { return true }, code: 1,
			stdout: "2 of 2 issue lookups failed", stderr: "every issue lookup failed: look up issue unbound-force/x#",
			outcomes: "| `lookup-failed` | 2 |",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			d := offline()
			d.lookup = func(repo string, n int) (fieldoutcomes.Issue, error) {
				if tc.fail(n) {
					return fieldoutcomes.Issue{}, fmt.Errorf("boom %d", n)
				}
				return fieldoutcomes.Issue{Repo: repo, Number: n, State: "OPEN"}, nil
			}
			out := filepath.Join(t.TempDir(), "field")
			var stdout, stderr bytes.Buffer
			code := run([]string{"collect", "-schemas", "../../schemas", "-out", out, filedCheckout(t)}, &stdout, &stderr, d)
			if code != tc.code {
				t.Errorf("code = %d, want %d (stderr %q)", code, tc.code, stderr.String())
			}
			if tc.stdout == "" && strings.Contains(stdout.String(), "lookups failed") || !strings.Contains(stdout.String(), tc.stdout) {
				t.Errorf("stdout = %q, want %q", stdout.String(), tc.stdout)
			}
			if !strings.Contains(stderr.String(), tc.stderr) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tc.stderr)
			}
			report, err := os.ReadFile(filepath.Join(out, reportName))
			if err != nil || !strings.Contains(string(report), tc.outcomes) {
				t.Errorf("report = %q, %v; want it written with %q", report, err, tc.outcomes)
			}
		})
	}
}

func TestGhError(t *testing.T) {
	exit := errors.New("exit status 1")
	cases := map[string]struct {
		body, stderr string
		want         string
		limited      bool
	}{
		"graphql rate limit": {
			body:    `{"errors":[{"type":"RATE_LIMITED","message":"API rate limit already exceeded for user ID 1."}]}`,
			stderr:  "gh: API rate limit already exceeded for user ID 1.\n",
			want:    "gh api graphql: exit status 1: API rate limit already exceeded for user ID 1.; gh: API rate limit already exceeded for user ID 1.",
			limited: true,
		},
		"secondary limit on stderr only": {
			stderr:  "HTTP 403: You have exceeded a secondary rate limit.\n(https://api.github.com/graphql)\n",
			want:    "exit status 1: HTTP 403: You have exceeded a secondary rate limit. (https://api.github.com/graphql)",
			limited: true,
		},
		"limit in message, other type": {
			body: `{"errors":[{"type":"FORBIDDEN","message":"rate limit hit"}]}`, want: "rate limit hit", limited: true,
		},
		"not found": {
			body:   `{"data":{"repository":{"issue":null}},"errors":[{"type":"NOT_FOUND","message":"Could not resolve to an Issue with the number of 9."}]}`,
			stderr: "gh: Could not resolve to an Issue with the number of 9.",
			want:   "exit status 1: Could not resolve to an Issue with the number of 9.; gh: Could not",
		},
		"nothing said": {body: "<html>", want: "gh api graphql: exit status 1"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := ghError(exit, []byte(tc.body), []byte(tc.stderr))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want it to contain %q", err, tc.want)
			}
			if got := errors.Is(err, fieldoutcomes.ErrRateLimited); got != tc.limited {
				t.Errorf("rate limited = %v, want %v", got, tc.limited)
			}
		})
	}
}

func TestParseIssue_GraphQLErrors(t *testing.T) {
	body := `{"data":{"repository":null},"errors":[{"type":"RATE_LIMITED","message":"API rate limit exceeded"}]}`
	got, err := parseIssue("o/r", 3, []byte(body))
	if err == nil || !strings.Contains(err.Error(), "issue o/r#3: API rate limit exceeded") || !errors.Is(err, fieldoutcomes.ErrRateLimited) {
		t.Errorf("err = %v, want the GraphQL message as a rate limit", err)
	}
	if got != (fieldoutcomes.Issue{}) {
		t.Errorf("issue = %+v, want none with an error", got)
	}
}

func TestGhLookup_BadRepo(t *testing.T) {
	got, err := ghLookup("no-slash", 1)
	if err == nil {
		t.Error("want error for a repo without owner")
	}
	if got != (fieldoutcomes.Issue{}) {
		t.Errorf("issue = %+v, want none with an error", got)
	}
}

func TestGitRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"remote", "add", "origin", "git@github.com:jflowers/fork.git"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	if got := gitRepo(dir); got != "jflowers/fork" {
		t.Errorf("origin only: %q, want jflowers/fork", got)
	}
	if out, err := exec.Command("git", "-C", dir, "remote", "add", "upstream", "https://github.com/unbound-force/real.git").CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v %s", err, out)
	}
	if got := gitRepo(dir); got != "unbound-force/real" {
		t.Errorf("with upstream: %q, want unbound-force/real", got)
	}
	if got := gitRepo(t.TempDir()); got != "" {
		t.Errorf("not a repo: %q, want empty", got)
	}
}

// gitIn runs git in dir and fails the test on error.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
}

// writeProvenance writes a checkout's .uf/provenance.json.
func writeProvenance(t *testing.T, checkout, body string) {
	t.Helper()
	path := filepath.Join(checkout, fieldoutcomes.ProvenanceFile)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGitRepo_FallsBackToProvenance(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	// A store copy sits inside an enclosing repository whose remote
	// must never answer for it.
	parent := t.TempDir()
	gitIn(t, parent, "init", "-q")
	gitIn(t, parent, "remote", "add", "origin", "git@github.com:jflowers/enclosing.git")

	copied := filepath.Join(parent, "views", "mini2", "unbound-force@europa", "unbound-force")
	writeProvenance(t, copied, `{"host":"mini2","owner_repo":"unbound-force/unbound-force"}`)
	if got := gitRepo(copied); got != "unbound-force/unbound-force" {
		t.Errorf("store copy: %q, want unbound-force/unbound-force", got)
	}

	bare := filepath.Join(parent, "views", "lap2", "x@y", "z")
	if err := os.MkdirAll(bare, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := gitRepo(bare); got != "" {
		t.Errorf("store copy with no provenance: %q, want empty, not the enclosing repo", got)
	}

	// A real checkout whose remotes name no GitHub repo falls back too.
	checkout := t.TempDir()
	gitIn(t, checkout, "init", "-q")
	gitIn(t, checkout, "remote", "add", "origin", "https://gitlab.com/o/r.git")
	writeProvenance(t, checkout, `{"remote_url":"git@github.com:unbound-force/gaze.git"}`)
	if got := gitRepo(checkout); got != "unbound-force/gaze" {
		t.Errorf("checkout with no GitHub remote: %q, want unbound-force/gaze", got)
	}
}

func TestRun_CollectReadsAStoreView(t *testing.T) {
	views := t.TempDir()
	checkout := filepath.Join(views, "mini2", "unbound-force@europa", "unbound-force")
	art := filepath.Join(checkout, ".uf", "artifacts", "dispatch")
	if err := os.MkdirAll(art, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(art, "a.json"), sampleDispatch(t), 0o644); err != nil {
		t.Fatal(err)
	}
	writeProvenance(t, checkout, `{"host":"mini2","checkout":"unbound-force@europa/unbound-force","owner_repo":"unbound-force/unbound-force","collected_at":"2026-12-25T00:00:00Z"}`)

	d := offline()
	d.repoOf = gitRepo
	out := filepath.Join(t.TempDir(), "field")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"collect", "-schemas", "../../schemas", "-out", out, filepath.Join(views, "mini2")}, &stdout, &stderr, d); code != 0 {
		t.Fatalf("collect = %d: %s", code, stderr.String())
	}
	rows, err := readDataset(filepath.Join(out, datasetName))
	if err != nil {
		t.Fatalf("readDataset: %v", err)
	}
	if len(rows) != 1 || rows[0].Repo != "unbound-force/unbound-force" {
		t.Errorf("rows = %+v, want one finding in unbound-force/unbound-force", rows)
	}
}

func TestReadDataset_ReturnsEveryRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d.jsonl")
	if err := os.WriteFile(path, []byte(`{"key":"k1","pr":4}`+"\n"+`{"key":"k2","pr":5}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rows, err := readDataset(path)
	if err != nil {
		t.Fatalf("readDataset: %v", err)
	}
	if len(rows) != 2 || rows[0].Key != "k1" || rows[0].PR != 4 || rows[1].Key != "k2" || rows[1].PR != 5 {
		t.Errorf("rows = %+v, want k1 on PR 4 then k2 on PR 5", rows)
	}
}

func TestReadDataset_NamesTheBadFile(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.jsonl")
	if err := os.WriteFile(bad, []byte("{}\n{bad\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{bad, filepath.Join(dir, "missing.jsonl")} {
		rows, err := readDataset(path)
		if err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("err = %v, want it to name %s", err, path)
		}
		if rows != nil {
			t.Errorf("rows = %+v, want none from %s", rows, path)
		}
	}
}

func TestWrite_StoresDatasetAndReport(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "new", "field")
	rows := []fieldoutcomes.Row{{Key: "k", Repo: "o/r", PR: 7, Outcome: fieldoutcomes.Declined}}
	if err := write(dir, rows, fieldoutcomes.Skips{"dispatch: not JSON": 3}); err != nil {
		t.Fatalf("write: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, datasetName))
	if err != nil {
		t.Fatal(err)
	}
	var back fieldoutcomes.Row
	if err := json.Unmarshal(data, &back); err != nil || back.Key != "k" || back.PR != 7 || back.Outcome != fieldoutcomes.Declined {
		t.Errorf("dataset = %s (%v), want the one row", data, err)
	}
	report, err := os.ReadFile(filepath.Join(dir, reportName))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1 findings on 1 PRs", "| dispatch: not JSON | 3 |"} {
		if !strings.Contains(string(report), want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
}
