// Command field-outcomes labels the real-world outcome of review
// council findings from the dispatch and feedback-triage artifacts in
// fleet checkouts, and reports outcome rates by reviewer, severity and
// model (openspec/changes/council-field-outcomes).
//
//	field-outcomes collect [-owner O] [-schemas DIR] [-out DIR]
//	    [-evidence [-evidence-cache DIR] [-council-login L]...] DIR...
//	field-outcomes merge [-out DIR] DATASET.jsonl...
//	field-outcomes report DATASET.jsonl
//	field-outcomes backfill -root DIR -host NAME -from T -to T
//	    [-log FILE] [-state FILE]... [-out DIR] [flags]
//
// collect reads artifacts and looks up filed issues with gh; with
// -evidence it also reads each PR's review comments, reviews, commits
// and compares through gh's REST calls
// (openspec/changes/field-outcomes-evidence). merge and
// report work offline. backfill picks out the artifacts of a
// dispatcher's own dispatched runs for a telemetry store
// (openspec/changes/field-outcomes-backfill). They write only under
// -out.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/unbound-force/unbound-force/internal/fieldoutcomes"
)

const (
	defaultOut     = ".uf/field"
	defaultOwner   = "unbound-force"
	defaultSchemas = "schemas"
	datasetName    = "dataset.jsonl"
	reportName     = "report.md"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, deps{
		lookup: ghLookup, repoOf: gitRepo, remoteOf: gitRemote, now: time.Now,
		evidence: ghSource{run: ghAPI},
	}))
}

// deps holds the parts of collect that reach outside the process.
type deps struct {
	lookup fieldoutcomes.IssueLookup
	repoOf func(checkout string) string
	// remoteOf and now serve backfill's provenance files.
	remoteOf func(checkout string) string
	now      func() time.Time
	// evidence answers collect -evidence's GitHub questions.
	evidence fieldoutcomes.EvidenceSource
}

const usage = `usage:
  field-outcomes collect [-owner O] [-schemas DIR] [-out DIR] [-evidence [-evidence-cache DIR] [-council-login L]...] DIR...
  field-outcomes merge [-out DIR] DATASET.jsonl...
  field-outcomes report DATASET.jsonl
  field-outcomes backfill -root DIR -host NAME -from T -to T [-log FILE] [-state FILE]... [-out DIR] [flags]`

// run dispatches a subcommand; stdout, stderr and deps are injected
// for testing.
func run(args []string, stdout, stderr io.Writer, d deps) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	var err error
	switch args[0] {
	case "collect":
		err = runCollect(args[1:], stdout, d)
	case "merge":
		err = runMerge(args[1:], stdout)
	case "report":
		err = runReport(args[1:], stdout)
	case "backfill":
		err = runBackfill(args[1:], stdout, d)
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "field-outcomes: %v\n", err)
		return 1
	}
	return 0
}

func runCollect(args []string, stdout io.Writer, d deps) error {
	fs := flag.NewFlagSet("collect", flag.ContinueOnError)
	owner := fs.String("owner", defaultOwner, "only repos of this owner (empty: all)")
	schemaDir := fs.String("schemas", defaultSchemas, "the repository's schemas directory")
	out := fs.String("out", defaultOut, "output directory")
	evidence := fs.Bool("evidence", false, "also record posted, reply and diff evidence from GitHub")
	cacheDir := fs.String("evidence-cache", "", "evidence cache directory (default: OUT/evidence-cache)")
	var logins multiFlag
	fs.Var(&logins, "council-login", "an account the council posts from; may repeat (default: any account)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("collect needs at least one checkout directory")
	}
	s, err := fieldoutcomes.LoadSchemas(*schemaDir)
	if err != nil {
		return err
	}
	opts := fieldoutcomes.CollectOptions{
		Dirs: fs.Args(), Owner: *owner, Schemas: s, RepoOf: d.repoOf, Lookup: d.lookup,
	}
	if *evidence {
		opts.Evidence = evidenceOptions(*out, *cacheDir, logins, d.evidence)
	}
	res, err := fieldoutcomes.Collect(opts)
	if err != nil {
		return err
	}
	if err := write(*out, res.Rows, res.Skips); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%d checkouts, %d dispatch and %d triage artifacts: %d findings in %s\n",
		res.Checkouts, res.Dispatch, res.Triage, len(res.Rows), filepath.Join(*out, datasetName))
	printEvidence(stdout, res.Evidence)
	l := res.Lookups
	if l.Failed == 0 {
		return nil
	}
	fmt.Fprintf(stdout, "%d of %d issue lookups failed (%d calls made); their findings are %s\n",
		l.Failed, l.Issues, l.Calls, fieldoutcomes.LookupFailed)
	if l.Failed == l.Issues {
		return fmt.Errorf("every issue lookup failed: %w", l.FirstError)
	}
	return nil
}

func runMerge(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("merge", flag.ContinueOnError)
	out := fs.String("out", defaultOut, "output directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("merge needs at least one dataset")
	}
	var sets [][]fieldoutcomes.Row
	for _, p := range fs.Args() {
		rows, err := readDataset(p)
		if err != nil {
			return err
		}
		sets = append(sets, rows)
	}
	rows := fieldoutcomes.Merge(sets...)
	if err := write(*out, rows, nil); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "%d findings in %s\n", len(rows), filepath.Join(*out, datasetName))
	return nil
}

func runReport(args []string, stdout io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("report needs one dataset")
	}
	rows, err := readDataset(args[0])
	if err != nil {
		return err
	}
	return fieldoutcomes.WriteReport(stdout, rows, nil)
}

func readDataset(path string) ([]fieldoutcomes.Row, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open dataset: %w", err)
	}
	defer func() { _ = f.Close() }()
	rows, err := fieldoutcomes.ReadJSONL(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rows, nil
}

// write stores the dataset and its report under dir.
func write(dir string, rows []fieldoutcomes.Row, skips fieldoutcomes.Skips) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	var data, report bytes.Buffer
	if err := fieldoutcomes.WriteJSONL(&data, rows); err != nil {
		return err
	}
	if err := fieldoutcomes.WriteReport(&report, rows, skips); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, datasetName), data.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write dataset: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, reportName), report.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// gitRemote returns a checkout's upstream remote URL, else its
// origin's, else "".
func gitRemote(checkout string) string {
	for _, remote := range []string{"upstream", "origin"} {
		out, err := exec.Command("git", "-C", checkout, "remote", "get-url", remote).Output()
		if err == nil && strings.TrimSpace(string(out)) != "" {
			return strings.TrimSpace(string(out))
		}
	}
	return ""
}

// gitRepo returns a checkout's owner/name from its upstream remote,
// falling back to origin (design D6), then to the checkout's
// .uf/provenance.json. A folder with no .git of its own, such as a
// telemetry store's copy, is read from provenance only, so git never
// answers for an enclosing repository.
func gitRepo(checkout string) string {
	if _, err := os.Stat(filepath.Join(checkout, ".git")); err != nil {
		return fieldoutcomes.RepoFromProvenance(checkout)
	}
	for _, remote := range []string{"upstream", "origin"} {
		out, err := exec.Command("git", "-C", checkout, "remote", "get-url", remote).Output()
		if err == nil {
			if repo := fieldoutcomes.RepoFromRemote(string(out)); repo != "" {
				return repo
			}
		}
	}
	return fieldoutcomes.RepoFromProvenance(checkout)
}

const issueQuery = `query($owner:String!,$name:String!,$number:Int!){
  repository(owner:$owner,name:$name){issue(number:$number){
    state stateReason
    timelineItems(itemTypes:[CLOSED_EVENT],last:1){nodes{... on ClosedEvent{
      closer{__typename ... on PullRequest{number merged}}}}}}}}`

// ghLookup reads an issue's state and closer with gh.
func ghLookup(repo string, number int) (fieldoutcomes.Issue, error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok {
		return fieldoutcomes.Issue{}, fmt.Errorf("bad repo %q", repo)
	}
	cmd := exec.Command("gh", "api", "graphql",
		"-f", "query="+issueQuery, "-F", "owner="+owner, "-F", "name="+name,
		"-F", "number="+strconv.Itoa(number))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return fieldoutcomes.Issue{}, ghError(err, stdout.Bytes(), stderr.Bytes())
	}
	return parseIssue(repo, number, stdout.Bytes())
}

// graphQLErrors are the errors[] of a GraphQL response.
type graphQLErrors []struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// rateLimited reports whether GitHub's errors or gh's stderr say a
// primary or secondary rate limit was hit.
func rateLimited(errs graphQLErrors, stderr string) bool {
	for _, e := range errs {
		if e.Type == "RATE_LIMITED" || strings.Contains(strings.ToLower(e.Message), "rate limit") {
			return true
		}
	}
	return strings.Contains(strings.ToLower(stderr), "rate limit")
}

// ghError builds a failed gh call's error from the GraphQL
// errors[].message in its body and its stderr, wrapping
// fieldoutcomes.ErrRateLimited for a rate limit.
func ghError(runErr error, body, stderr []byte) error {
	var resp struct {
		Errors graphQLErrors `json:"errors"`
	}
	_ = json.Unmarshal(body, &resp) // the body may be empty or not JSON
	var msgs []string
	for _, e := range resp.Errors {
		if e.Message != "" {
			msgs = append(msgs, e.Message)
		}
	}
	errText := strings.Join(strings.Fields(string(stderr)), " ")
	if errText != "" {
		msgs = append(msgs, errText)
	}
	detail := runErr.Error()
	if len(msgs) > 0 {
		detail += ": " + strings.Join(msgs, "; ")
	}
	if rateLimited(resp.Errors, errText) {
		return fmt.Errorf("gh api graphql: %s: %w", detail, fieldoutcomes.ErrRateLimited)
	}
	return fmt.Errorf("gh api graphql: %s", detail)
}

// parseIssue decodes the GraphQL answer to issueQuery.
func parseIssue(repo string, number int, data []byte) (fieldoutcomes.Issue, error) {
	var resp struct {
		Data struct {
			Repository struct {
				Issue *struct {
					State         string `json:"state"`
					StateReason   string `json:"stateReason"`
					TimelineItems struct {
						Nodes []struct {
							Closer *struct {
								Typename string `json:"__typename"`
								Number   int    `json:"number"`
								Merged   bool   `json:"merged"`
							} `json:"closer"`
						} `json:"nodes"`
					} `json:"timelineItems"`
				} `json:"issue"`
			} `json:"repository"`
		} `json:"data"`
		Errors graphQLErrors `json:"errors"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return fieldoutcomes.Issue{}, fmt.Errorf("decode issue %s#%d: %w", repo, number, err)
	}
	is := resp.Data.Repository.Issue
	if is == nil && len(resp.Errors) > 0 {
		return fieldoutcomes.Issue{}, ghError(fmt.Errorf("issue %s#%d", repo, number), data, nil)
	}
	if is == nil {
		return fieldoutcomes.Issue{}, fmt.Errorf("issue %s#%d not found", repo, number)
	}
	iss := fieldoutcomes.Issue{Repo: repo, Number: number, State: is.State, Reason: is.StateReason}
	if n := is.TimelineItems.Nodes; len(n) > 0 && n[0].Closer != nil {
		iss.Closer = n[0].Closer.Typename
		iss.ClosingPR = n[0].Closer.Number
		iss.ClosingPRMerged = n[0].Closer.Merged
	}
	return iss, nil
}
