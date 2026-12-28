package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/unbound-force/unbound-force/internal/fieldoutcomes"
)

// ghRunner runs `gh api` with args and returns its stdout.
type ghRunner func(args ...string) ([]byte, error)

// ghAPI runs gh api through the GitHub REST API. A failure's error
// carries gh's stderr and wraps fieldoutcomes.ErrRateLimited for a
// rate limit (openspec/changes/field-outcomes-evidence, design D6).
func ghAPI(args ...string) ([]byte, error) {
	cmd := exec.Command("gh", append([]string{"api"}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, restError(err, stderr.Bytes())
	}
	return stdout.Bytes(), nil
}

// restError builds a failed REST call's error from gh's stderr.
func restError(runErr error, stderr []byte) error {
	detail := runErr.Error()
	if text := strings.Join(strings.Fields(string(stderr)), " "); text != "" {
		detail += ": " + text
	}
	if rateLimited(nil, string(stderr)) {
		return fmt.Errorf("gh api: %s: %w", detail, fieldoutcomes.ErrRateLimited)
	}
	return fmt.Errorf("gh api: %s", detail)
}

// ghSource answers evidence questions with gh's REST calls.
type ghSource struct{ run ghRunner }

const (
	prFields      = `{state, merged, head: .head.sha}`
	commentFields = `.[] | {id, in_reply_to_id, login: .user.login, path, line, original_line, body, created_at}`
	reviewFields  = `.[] | {id, login: .user.login, commit_id, body, submitted_at}`
	commitFields  = `.[] | {sha, message: .commit.message}`
	commitOne     = `{sha, message: .commit.message}`
	compareFields = `{files: [.files[]? | {filename, previous_filename, status, patch}]}`
)

// PR implements fieldoutcomes.EvidenceSource with four REST calls.
func (g ghSource) PR(repo string, number int) (fieldoutcomes.PRData, error) {
	base := fmt.Sprintf("repos/%s/pulls/%d", repo, number)
	var pr fieldoutcomes.PRData
	out, err := g.run(base, "--jq", prFields)
	if err != nil {
		return pr, err
	}
	if err := json.Unmarshal(out, &pr.Info); err != nil {
		return pr, fmt.Errorf("decode %s: %w", base, err)
	}
	if err := g.list(base+"/comments?per_page=100", commentFields, &pr.Comments); err != nil {
		return pr, err
	}
	if err := g.list(base+"/reviews?per_page=100", reviewFields, &pr.Reviews); err != nil {
		return pr, err
	}
	var commits []fieldoutcomes.Commit
	if err := g.list(base+"/commits?per_page=100", commitFields, &commits); err != nil {
		return pr, err
	}
	pr.Messages = map[string]string{}
	for _, c := range commits {
		pr.Commits = append(pr.Commits, c.SHA)
		pr.Messages[c.SHA] = c.Message
	}
	return pr, nil
}

// list fetches every page of path, projecting each element with jq to
// one JSON object per line, and decodes them into out (a pointer to a
// slice).
func (g ghSource) list(path, jq string, out any) error {
	data, err := g.run("--paginate", path, "--jq", jq)
	if err != nil {
		return err
	}
	return decodeLines(bytes.NewReader(data), out, path)
}

// decodeLines decodes JSON lines into a slice pointer.
func decodeLines(r io.Reader, out any, what string) error {
	var items []json.RawMessage
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		if line := bytes.TrimSpace(sc.Bytes()); len(line) > 0 {
			items = append(items, append(json.RawMessage(nil), line...))
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("read %s: %w", what, err)
	}
	all, err := json.Marshal(items)
	if err != nil {
		return fmt.Errorf("decode %s: %w", what, err)
	}
	if err := json.Unmarshal(all, out); err != nil {
		return fmt.Errorf("decode %s: %w", what, err)
	}
	return nil
}

// Compare implements fieldoutcomes.EvidenceSource with one REST call.
func (g ghSource) Compare(repo, base, head string) (fieldoutcomes.Compare, error) {
	path := fmt.Sprintf("repos/%s/compare/%s...%s", repo, base, head)
	var c fieldoutcomes.Compare
	out, err := g.run(path, "--jq", compareFields)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(out, &c); err != nil {
		return c, fmt.Errorf("decode %s: %w", path, err)
	}
	return c, nil
}

// Commit implements fieldoutcomes.EvidenceSource with one REST call.
func (g ghSource) Commit(repo, sha string) (fieldoutcomes.Commit, error) {
	path := fmt.Sprintf("repos/%s/commits/%s", repo, sha)
	var c fieldoutcomes.Commit
	out, err := g.run(path, "--jq", commitOne)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(out, &c); err != nil {
		return c, fmt.Errorf("decode %s: %w", path, err)
	}
	return c, nil
}

// evidenceOptions builds collect's evidence options: lookups through
// an on-disk cache, by default beside the output.
func evidenceOptions(out, cacheDir string, logins []string, src fieldoutcomes.EvidenceSource) *fieldoutcomes.EvidenceOptions {
	if cacheDir == "" {
		cacheDir = filepath.Join(out, "evidence-cache")
	}
	return &fieldoutcomes.EvidenceOptions{
		Source:        fieldoutcomes.CachedSource{Dir: cacheDir, Next: src},
		CouncilLogins: logins,
	}
}

// printEvidence reports the evidence lookups, when evidence was asked
// for.
func printEvidence(w io.Writer, st *fieldoutcomes.EvidenceStats) {
	if st == nil {
		return
	}
	fmt.Fprintf(w, "evidence: %d PRs (%d failed), %d compares (%d failed)\n",
		st.PRs, st.PRsFailed, st.Compares, st.ComparesFailed)
	if st.Commits > 0 {
		fmt.Fprintf(w, "evidence: %d commits looked up for rebased PRs (%d failed)\n",
			st.Commits, st.CommitsFailed)
	}
	if st.RateLimited {
		fmt.Fprintln(w, "evidence: stopped after a GitHub rate limit; the rest is unknown")
	} else if st.FirstError != nil {
		fmt.Fprintf(w, "evidence: first error: %v\n", st.FirstError)
	}
}
