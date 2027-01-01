package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// backfillRoot builds one checkout with a dispatch artifact for PR 7
// at 15:10Z and one for PR 8, plus a log and run records naming a
// review of PR 7 at 10:00 EST (15:00Z). It returns the root and the
// log and state paths.
func backfillRoot(t *testing.T) (root, logFile, state string) {
	t.Helper()
	root = t.TempDir()
	dir := filepath.Join(root, "acme@one", "widget", ".uf", "artifacts", "dispatch")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, pr := range map[string]int{"a.json": 7, "b.json": 8} {
		body := envelope(t, "review-dispatch", "1.0.0", "2026-12-09T15:10:00Z",
			map[string]any{"command": "review-council", "input_context": map[string]any{"kind": "pr", "pr_number": pr}})
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files := t.TempDir()
	logFile = filepath.Join(files, "dispatch.log")
	state = filepath.Join(files, "state.json")
	logBody := "2026/12/09 10:00:00 auto review acme/widget#7 → acme@one · auto review acme/widget#8 → w1:acme@two\n"
	stateBody := `[{"Task":"review","Repo":"acme/widget","Num":"7","Dir":"` + filepath.Join(root, "acme@one", "widget") +
		`","Workspace":"acme@one","StartedAt":"2026-12-09T15:00:20Z","finished_at":"2026-12-09T15:30:00Z","Auto":"true"},
	 {"Task":"review","Repo":"acme/gone","Num":"3","Dir":"` + filepath.Join(root, "acme@one", "gone") +
		`","Workspace":"acme@one","StartedAt":"2026-12-09T16:00:00Z","Auto":"true"}]`
	if err := os.WriteFile(logFile, []byte(logBody), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(state, []byte(stateBody), 0o600); err != nil {
		t.Fatal(err)
	}
	return root, logFile, state
}

func backfillDeps() deps {
	d := offline()
	d.remoteOf = func(string) string { return "https://github.com/acme/widget.git" }
	d.now = func() time.Time { return time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC) }
	return d
}

func TestRun_BackfillDryRunAndStage(t *testing.T) {
	root, logFile, state := backfillRoot(t)
	args := []string{"backfill", "-root", root, "-host", "dispatcher", "-tz", "America/New_York",
		"-from", "2026-12-08", "-to", "2026-12-23T00:00:00-05:00", "-log", logFile, "-state", state, "-state", state,
		"-workspace", "base=acme"}
	var stdout, stderr bytes.Buffer
	if code := run(args, &stdout, &stderr, backfillDeps()); code != 0 {
		t.Fatalf("dry run: exit %d, stderr %s", code, stderr.String())
	}
	for _, want := range []string{
		"log: 2 dispatch events, 1 to other machines, 1 to this one",
		"runs in [2026-12-08T00:00:00-05:00, 2026-12-23T00:00:00-05:00): 2 of 2 (from log+state 1, from state 1, review 2)",
		"matched: 1 (dispatch 1, feedback-triage 0), runs with an artifact: 1 of 2",
		"runs whose checkout is missing: 1",
		"1 dispatch: " + "no dispatched run for this number in this checkout",
		"PR 7  ← review 2026-12-09T15:00:20Z acme@one (log+state)",
		"dry run: nothing written",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("dry run output lacks %q:\n%s", want, stdout.String())
		}
	}
	out := filepath.Join(t.TempDir(), "stage")
	stdout.Reset()
	if code := run(append(args, "-out", out), &stdout, &stderr, backfillDeps()); code != 0 {
		t.Fatalf("stage: exit %d, stderr %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "staged 1 artifacts and 1 provenance files") {
		t.Errorf("stage output:\n%s", stdout.String())
	}
	if got := gitRepo(filepath.Join(out, "acme@one", "widget")); got != "acme/widget" {
		t.Errorf("staged checkout's repo = %q, want acme/widget", got)
	}
	if code := run(append(args, "-out", out), &stdout, &stderr, backfillDeps()); code != 1 {
		t.Errorf("restaging over a stage: exit %d, want 1", code)
	}
}

func TestRun_BackfillErrors(t *testing.T) {
	root, logFile, state := backfillRoot(t)
	base := []string{"backfill", "-root", root, "-host", "h", "-from", "2026-12-08", "-to", "2026-12-23"}
	for name, args := range map[string][]string{
		"missing flags": {"backfill", "-root", root},
		"no sources":    base,
		"bad flag":      append(append([]string{}, base...), "-bogus"),
		"bad tz":        append(append([]string{}, base...), "-log", logFile, "-tz", "Nowhere/Never"),
		"bad from":      {"backfill", "-root", root, "-host", "h", "-from", "soon", "-to", "2026-12-23", "-log", logFile},
		"bad to":        {"backfill", "-root", root, "-host", "h", "-from", "2026-12-08", "-to", "later", "-log", logFile},
		"bad alias":     append(append([]string{}, base...), "-log", logFile, "-workspace", "x"),
		"missing log":   append(append([]string{}, base...), "-log", filepath.Join(root, "nope")),
		"missing state": append(append([]string{}, base...), "-state", filepath.Join(root, "nope")),
		"bad state":     append(append([]string{}, base...), "-state", logFile),
		"missing root": {"backfill", "-root", filepath.Join(root, "nope"), "-host", "h", "-from", "2026-12-08",
			"-to", "2026-12-23", "-state", state},
	} {
		var stderr bytes.Buffer
		if code := run(args, &bytes.Buffer{}, &stderr, backfillDeps()); code == 0 {
			t.Errorf("%s: exit 0, want an error", name)
		}
	}
}

func TestGitRemote(t *testing.T) {
	dir := t.TempDir()
	if got := gitRemote(dir); got != "" {
		t.Errorf("not a repo: %q", got)
	}
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "remote", "add", "origin", "git@github.com:me/fork.git")
	if got := gitRemote(dir); got != "git@github.com:me/fork.git" {
		t.Errorf("origin: %q", got)
	}
	gitIn(t, dir, "remote", "add", "upstream", "ssh://git@example.invalid/acme/widget.git")
	if got := gitRemote(dir); got != "ssh://git@example.invalid/acme/widget.git" {
		t.Errorf("upstream: %q", got)
	}
}
