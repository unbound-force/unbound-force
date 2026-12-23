package main

import (
	"bytes"
	"encoding/json"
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
				return
			}
			if err != nil || got != tc.want {
				t.Errorf("parseIssue = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestGhLookup_BadRepo(t *testing.T) {
	if _, err := ghLookup("no-slash", 1); err == nil {
		t.Error("want error for a repo without owner")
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
