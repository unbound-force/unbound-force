package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/unbound-force/unbound-force/internal/fieldoutcomes"
)

// multiFlag is a flag given any number of times.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

// parseWhen reads a window bound: RFC 3339, or a date at midnight in
// loc.
func parseWhen(v string, loc *time.Location) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	t, err := time.ParseInLocation("2006-01-02", v, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("bad time %q: want YYYY-MM-DD or RFC 3339", v)
	}
	return t, nil
}

// backfillConfig is backfill's parsed flags.
type backfillConfig struct {
	root, host, logFile, out string
	stateFiles               []string
	aliases                  map[string]string
	loc                      *time.Location
	from, to                 time.Time
	maxRun, slack            time.Duration
	manual                   bool
	sample                   int
}

func parseBackfillArgs(args []string) (*backfillConfig, error) {
	fs := flag.NewFlagSet("backfill", flag.ContinueOnError)
	c := &backfillConfig{}
	fs.StringVar(&c.root, "root", "", "the folder holding the dispatcher's checkouts")
	fs.StringVar(&c.host, "host", "", "the host name the provenance files give")
	fs.StringVar(&c.logFile, "log", "", "the dispatcher's log (dispatch lines)")
	var stateFiles, aliasFlags multiFlag
	fs.Var(&stateFiles, "state", "a run-records file (JSON array); may repeat")
	fs.Var(&aliasFlags, "workspace", "NAME=DIR: the folder of a workspace not named after its folder; may repeat")
	fromFlag := fs.String("from", "", "window start, inclusive (YYYY-MM-DD or RFC 3339)")
	toFlag := fs.String("to", "", "window end, exclusive (YYYY-MM-DD or RFC 3339)")
	tz := fs.String("tz", "Local", "time zone of the log's times and of date-only bounds")
	fs.StringVar(&c.out, "out", "", "staging folder to write; empty for a dry run")
	fs.DurationVar(&c.maxRun, "max-run", 3*time.Hour, "how long a run with no recorded end is taken to last")
	fs.DurationVar(&c.slack, "slack", 2*time.Minute, "clock slack on both ends of a run")
	fs.BoolVar(&c.manual, "include-manual", false, "keep run records not started by auto dispatch")
	fs.IntVar(&c.sample, "sample", 10, "matched artifacts to list")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	c.stateFiles = stateFiles
	if c.root == "" || c.host == "" || *fromFlag == "" || *toFlag == "" {
		return nil, fmt.Errorf("backfill needs -root, -host, -from and -to")
	}
	if c.logFile == "" && len(c.stateFiles) == 0 {
		return nil, fmt.Errorf("backfill needs -log or -state")
	}
	var err error
	if c.loc, err = time.LoadLocation(*tz); err != nil {
		return nil, fmt.Errorf("bad -tz: %w", err)
	}
	if c.from, err = parseWhen(*fromFlag, c.loc); err != nil {
		return nil, err
	}
	if c.to, err = parseWhen(*toFlag, c.loc); err != nil {
		return nil, err
	}
	if c.aliases, err = parseAliases(aliasFlags); err != nil {
		return nil, err
	}
	return c, nil
}

// parseAliases reads -workspace NAME=DIR flags.
func parseAliases(flags []string) (map[string]string, error) {
	aliases := map[string]string{}
	for _, a := range flags {
		name, dir, ok := strings.Cut(a, "=")
		if !ok || name == "" || dir == "" {
			return nil, fmt.Errorf("bad -workspace %q: want NAME=DIR", a)
		}
		aliases[name] = dir
	}
	return aliases, nil
}

// loadRuns reads the log and run records and returns every run they
// name, merged, reporting what each source held.
func loadRuns(c *backfillConfig, stdout io.Writer) ([]fieldoutcomes.Run, error) {
	var logRuns, stateRuns []fieldoutcomes.Run
	if c.logFile != "" {
		f, err := os.Open(c.logFile)
		if err != nil {
			return nil, fmt.Errorf("open log: %w", err)
		}
		runs, st, err := fieldoutcomes.ParseDispatchLog(f, c.loc)
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		logRuns = runs
		fmt.Fprintf(stdout, "log: %d dispatch events, %d to other machines, %d to this one\n",
			st.Events, st.Remote, len(runs))
	}
	for _, p := range c.stateFiles {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read run records: %w", err)
		}
		runs, st, err := fieldoutcomes.ParseRunRecords(data, c.manual)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		stateRuns = append(stateRuns, runs...)
		fmt.Fprintf(stdout, "%s: %d records, %d on other machines, %d not auto, %d unusable, %d kept\n",
			p, st.Records, st.Remote, st.Manual, st.Bad, len(runs))
	}
	return fieldoutcomes.MergeRuns(logRuns, dedupeRecords(stateRuns)), nil
}

func runBackfill(args []string, stdout io.Writer, d deps) error {
	c, err := parseBackfillArgs(args)
	if err != nil {
		return err
	}
	all, err := loadRuns(c, stdout)
	if err != nil {
		return err
	}
	runs := fieldoutcomes.ResolveDirs(fieldoutcomes.InWindow(all, c.from, c.to), c.root, c.aliases)
	fmt.Fprintf(stdout, "runs in [%s, %s): %d of %d (%s)\n",
		c.from.Format(time.RFC3339), c.to.Format(time.RFC3339), len(runs), len(all), runCounts(runs))
	res, err := fieldoutcomes.SelectArtifacts(fieldoutcomes.BackfillOptions{
		Root: c.root, Runs: runs, MaxRun: c.maxRun, Slack: c.slack,
	})
	if err != nil {
		return err
	}
	printSelection(stdout, res, len(runs), c.sample)
	if c.out == "" {
		fmt.Fprintln(stdout, "dry run: nothing written (give -out to stage)")
		return nil
	}
	n, err := fieldoutcomes.Stage(fieldoutcomes.StageOptions{
		Root: c.root, Out: c.out, Host: c.host, CollectedAt: d.now(), RemoteOf: d.remoteOf,
	}, res.Selected)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "staged %d artifacts and %d provenance files in %s\n", len(res.Selected), n, c.out)
	return nil
}

// printSelection writes the match counts, missing checkouts, skips by
// reason and an evenly spread sample of the matches.
func printSelection(stdout io.Writer, res *fieldoutcomes.BackfillResult, runs, sample int) {
	kinds := map[string]int{}
	for _, s := range res.Selected {
		kinds[s.Kind]++
	}
	fmt.Fprintf(stdout, "checkouts: %d, artifacts read: %d, matched: %d (dispatch %d, feedback-triage %d), runs with an artifact: %d of %d\n",
		res.Checkouts, res.Considered, len(res.Selected), kinds["dispatch"], kinds["feedback-triage"], res.Matched, runs)
	if len(res.MissingDirs) > 0 {
		fmt.Fprintf(stdout, "runs whose checkout is missing: %d\n", len(res.MissingDirs))
		for _, r := range res.MissingDirs {
			fmt.Fprintf(stdout, "  %s %s %s#%d %s (%s)\n", r.Start.Format(time.RFC3339), r.Task, r.Repo, r.Num, r.Workspace, r.Dir)
		}
	}
	fmt.Fprintln(stdout, "skipped:")
	reasons := make([]string, 0, len(res.Skips))
	for k := range res.Skips {
		reasons = append(reasons, k)
	}
	sort.Strings(reasons)
	for _, k := range reasons {
		fmt.Fprintf(stdout, "  %5d %s\n", res.Skips[k], k)
	}
	if sample <= 0 || len(res.Selected) == 0 {
		return
	}
	fmt.Fprintln(stdout, "sample:")
	step := max(1, len(res.Selected)/sample)
	for i := 0; i < len(res.Selected) && i/step < sample; i += step {
		s := res.Selected[i]
		fmt.Fprintf(stdout, "  %s %s/%s  PR %d  ← %s %s %s (%s)\n",
			s.Time.Format(time.RFC3339), s.Checkout, s.Rel, s.PR,
			s.Run.Task, s.Run.Start.Format(time.RFC3339), s.Run.Workspace, s.Run.Source)
	}
}

// dedupeRecords drops repeated run records, which a state file and
// its backup share.
func dedupeRecords(runs []fieldoutcomes.Run) []fieldoutcomes.Run {
	seen := map[string]bool{}
	var out []fieldoutcomes.Run
	for _, r := range runs {
		k := fmt.Sprintf("%s|%s|%d|%s|%s", r.Dir, r.Repo, r.Num, r.Task, r.Start.Format(time.RFC3339Nano))
		if !seen[k] {
			seen[k] = true
			out = append(out, r)
		}
	}
	return out
}

// runCounts lists how many runs of each task and source there are.
func runCounts(runs []fieldoutcomes.Run) string {
	c := map[string]int{}
	for _, r := range runs {
		c[r.Task]++
		c["from "+r.Source]++
	}
	keys := make([]string, 0, len(c))
	for k := range c {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s %d", k, c[k])
	}
	return strings.Join(parts, ", ")
}
