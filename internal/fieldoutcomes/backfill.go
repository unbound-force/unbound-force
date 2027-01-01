package fieldoutcomes

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// A backfill copies to a telemetry store the council artifacts that
// dispatched runs left in a dispatcher's own checkouts, where they
// sit beside artifacts from interactive work. An artifact goes in
// only when its checkout, PR number and time match a dispatched run
// listed in the dispatcher's log or run records
// (openspec/changes/field-outcomes-backfill).

// Run sources.
const (
	SourceLog   = "log"
	SourceState = "state"
	SourceBoth  = "log+state"
)

// Run is one dispatched run on the dispatcher itself.
type Run struct {
	Workspace string
	Repo      string
	Num       int
	Task      string
	Start     time.Time
	// End is when the run finished; zero when only the log names it.
	End time.Time
	// Dir is the run's checkout; empty until ResolveDirs fills it.
	Dir    string
	Source string
}

// dispatchLine matches one dispatch event in a log line: `auto
// <task> <owner/repo#N> → <target>`. A target with a `machine:`
// prefix ran on another machine.
var dispatchLine = regexp.MustCompile(`(?:^ *|· )auto ([a-z][a-z-]*) ([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([0-9]+) → ([^ ]+)`)

// logTime is the timestamp that starts each log line.
const logTime = "2006/01/02 15:04:05"

// LogStats counts the dispatch events a log held.
type LogStats struct {
	// Events is every dispatch event, on any machine.
	Events int
	// Remote is the events whose target names another machine.
	Remote int
}

// ParseDispatchLog returns the runs a dispatcher's log says it
// dispatched to itself. Log times are read in loc.
func ParseDispatchLog(r io.Reader, loc *time.Location) ([]Run, LogStats, error) {
	var runs []Run
	var st LogStats
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for sc.Scan() {
		line := sc.Text()
		if len(line) < len(logTime) {
			continue
		}
		t, err := time.ParseInLocation(logTime, line[:len(logTime)], loc)
		if err != nil {
			continue
		}
		for _, m := range dispatchLine.FindAllStringSubmatch(line[len(logTime):], -1) {
			st.Events++
			target := strings.TrimRight(m[4], ",;")
			if strings.Contains(target, ":") {
				st.Remote++
				continue
			}
			n, _ := strconv.Atoi(m[3])
			runs = append(runs, Run{
				Workspace: target, Repo: m[2], Num: n, Task: m[1],
				Start: t.UTC(), Source: SourceLog,
			})
		}
	}
	if err := sc.Err(); err != nil {
		return nil, st, fmt.Errorf("read log: %w", err)
	}
	return runs, st, nil
}

// StateStats counts the run records a state file held.
type StateStats struct {
	Records int
	// Remote is the records of runs on another machine.
	Remote int
	// Manual is the local records of runs not started by auto
	// dispatch, left out unless asked for.
	Manual int
	// Bad is the local records with no usable start, number or
	// checkout.
	Bad int
}

// ParseRunRecords returns the dispatcher's own runs from its run
// records (a JSON array). A record with a machine field ran
// elsewhere. Runs started by hand are kept only when includeManual
// is set. Fields may be strings, numbers or booleans.
func ParseRunRecords(data []byte, includeManual bool) ([]Run, StateStats, error) {
	var recs []map[string]any
	if err := json.Unmarshal(data, &recs); err != nil {
		return nil, StateStats{}, fmt.Errorf("parse run records: %w", err)
	}
	st := StateStats{Records: len(recs)}
	var runs []Run
	for _, rec := range recs {
		field := func(k string) string {
			switch v := rec[k].(type) {
			case string:
				return v
			case bool:
				return strconv.FormatBool(v)
			case float64:
				return strconv.FormatFloat(v, 'f', -1, 64)
			}
			return ""
		}
		if field("machine") != "" {
			st.Remote++
			continue
		}
		if field("Auto") != "true" && !includeManual {
			st.Manual++
			continue
		}
		start, err := time.Parse(time.RFC3339Nano, field("StartedAt"))
		n, nerr := strconv.Atoi(field("Num"))
		if err != nil || nerr != nil || field("Dir") == "" {
			st.Bad++
			continue
		}
		end, _ := time.Parse(time.RFC3339Nano, field("finished_at"))
		runs = append(runs, Run{
			Workspace: field("Workspace"), Repo: field("Repo"), Num: n,
			Task: field("Task"), Start: start.UTC(), End: end.UTC(),
			Dir: filepath.Clean(field("Dir")), Source: SourceState,
		})
	}
	return runs, st, nil
}

// sameRunGap is how far apart a log event and a run record can start
// and still be one run: the record starts once the agent launched.
const sameRunGap = 10 * time.Minute

// MergeRuns returns log runs and record runs as one list, sorted by
// start, with a run named by both kept once (the record's times and
// checkout, source SourceBoth).
func MergeRuns(logRuns, stateRuns []Run) []Run {
	out := append([]Run(nil), stateRuns...)
	used := make([]bool, len(out))
	for _, l := range logRuns {
		merged := false
		for i := range out {
			s := &out[i]
			if used[i] || s.Workspace != l.Workspace || s.Repo != l.Repo ||
				s.Num != l.Num || s.Task != l.Task {
				continue
			}
			if d := s.Start.Sub(l.Start); d >= -time.Minute && d <= sameRunGap {
				used[i], merged = true, true
				s.Source = SourceBoth
				break
			}
		}
		if !merged {
			out = append(out, l)
			used = append(used, false)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}

// InWindow returns the runs that started in [from, to).
func InWindow(runs []Run, from, to time.Time) []Run {
	var out []Run
	for _, r := range runs {
		if !r.Start.Before(from) && r.Start.Before(to) {
			out = append(out, r)
		}
	}
	return out
}

// ResolveDirs returns the runs with the checkout of each that had
// none filled in: <workspace folder>/<repo name>. A workspace's
// folder is, in order, the one aliases gives, the one a run record of
// that workspace used, or <root>/<workspace>.
func ResolveDirs(runs []Run, root string, aliases map[string]string) []Run {
	known := map[string]string{}
	for _, r := range runs {
		if r.Dir != "" && r.Workspace != "" {
			known[r.Workspace] = filepath.Dir(r.Dir)
		}
	}
	out := make([]Run, len(runs))
	for i, r := range runs {
		if r.Dir == "" {
			r.Dir = filepath.Join(workspaceDir(r.Workspace, root, aliases, known), path.Base(r.Repo))
		}
		out[i] = r
	}
	return out
}

// workspaceDir is the folder of workspace ws (see ResolveDirs).
func workspaceDir(ws, root string, aliases, known map[string]string) string {
	if dir, ok := aliases[ws]; ok {
		if filepath.IsAbs(dir) {
			return dir
		}
		return filepath.Join(root, dir)
	}
	if dir := known[ws]; dir != "" {
		return dir
	}
	return filepath.Join(root, ws)
}

// Backfill skip reasons, as counted in BackfillResult.Skips.
const (
	SkipNotCouncil   = "not a dispatch or feedback-triage artifact"
	SkipNoNumber     = "names no PR or issue (a local review)"
	SkipNoRunHere    = "no dispatched run in this checkout"
	SkipNoRunForPR   = "no dispatched run for this number in this checkout"
	SkipOutsideRun   = "outside the time of every run for this number"
	SkipUnreadable   = "unreadable"
	defaultRunLength = 3 * time.Hour
)

// BackfillOptions configures SelectArtifacts.
type BackfillOptions struct {
	// Root holds the dispatcher's checkouts (found as FindCheckouts
	// finds them).
	Root string
	Runs []Run
	// MaxRun bounds a run whose end is unknown; default 3h.
	MaxRun time.Duration
	// Slack widens every run's time on both sides, for clock skew.
	Slack time.Duration
}

// Selected is one artifact a backfill copies.
type Selected struct {
	// Checkout is the artifact's checkout; Rel its path there.
	Checkout string
	Rel      string
	Kind     string
	// PR is the PR or issue number the artifact is about.
	PR   int
	Time time.Time
	Run  Run
}

// BackfillResult is what SelectArtifacts found.
type BackfillResult struct {
	Checkouts  int
	Considered int
	Selected   []Selected
	Skips      Skips
	// Matched is the number of runs with at least one artifact.
	Matched int
	// MissingDirs is the runs whose checkout does not exist.
	MissingDirs []Run
}

// SelectArtifacts reads every dispatch and feedback-triage artifact
// under opts.Root and keeps those whose checkout, PR number and time
// match a run. It only reads files.
func SelectArtifacts(opts BackfillOptions) (*BackfillResult, error) {
	if opts.MaxRun <= 0 {
		opts.MaxRun = defaultRunLength
	}
	checkouts, err := FindCheckouts([]string{opts.Root})
	if err != nil {
		return nil, err
	}
	byDir := map[string][]int{}
	res := &BackfillResult{Checkouts: len(checkouts), Skips: Skips{}}
	for i, r := range opts.Runs {
		dir, err := filepath.Abs(r.Dir)
		if err != nil {
			return nil, fmt.Errorf("resolve %s: %w", r.Dir, err)
		}
		byDir[dir] = append(byDir[dir], i)
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			res.MissingDirs = append(res.MissingDirs, r)
		}
	}
	matched := map[int]bool{}
	for _, c := range checkouts {
		for _, kind := range []string{"dispatch", "feedback-triage"} {
			files, err := filepath.Glob(filepath.Join(c, ".uf", "artifacts", kind, "*.json"))
			if err != nil {
				return nil, fmt.Errorf("list %s artifacts in %s: %w", kind, c, err)
			}
			for _, f := range files {
				res.Considered++
				pr, t, reason := artifactKey(f, kind)
				if reason == "" {
					var i int
					i, reason = matchRun(opts, byDir[c], pr, t)
					if reason == "" {
						matched[i] = true
						rel, _ := filepath.Rel(c, f)
						res.Selected = append(res.Selected, Selected{
							Checkout: c, Rel: rel, Kind: kind, PR: pr, Time: t, Run: opts.Runs[i],
						})
						continue
					}
				}
				res.Skips[kind+": "+reason]++
			}
		}
	}
	res.Matched = len(matched)
	return res, nil
}

// matchRun returns the run among candidates (indexes into opts.Runs)
// for number pr whose time holds t, the latest-starting if several do.
func matchRun(opts BackfillOptions, candidates []int, pr int, t time.Time) (int, string) {
	if len(candidates) == 0 {
		return -1, SkipNoRunHere
	}
	best, reason := -1, SkipNoRunForPR
	for _, i := range candidates {
		r := opts.Runs[i]
		if r.Num != pr {
			continue
		}
		reason = SkipOutsideRun
		end := r.End
		if end.IsZero() {
			end = r.Start.Add(opts.MaxRun)
		}
		if t.Before(r.Start.Add(-opts.Slack)) || t.After(end.Add(opts.Slack)) {
			continue
		}
		if best < 0 || r.Start.After(opts.Runs[best].Start) {
			best = i
		}
	}
	if best < 0 {
		return -1, reason
	}
	return best, ""
}

// artifactKey returns the PR (or, for an issue triage, the issue)
// number an artifact is about, and its time: the
// envelope's timestamp, else the file's modification time.
func artifactKey(file, kind string) (int, time.Time, string) {
	data, err := os.ReadFile(file)
	if err != nil {
		return 0, time.Time{}, SkipUnreadable
	}
	var e struct {
		Timestamp    time.Time `json:"timestamp"`
		ArtifactType string    `json:"artifact_type"`
		Payload      struct {
			PRNumber     int `json:"pr_number"`
			InputContext struct {
				Kind        string `json:"kind"`
				PRNumber    int    `json:"pr_number"`
				IssueNumber int    `json:"issue_number"`
			} `json:"input_context"`
		} `json:"payload"`
	}
	if json.Unmarshal(data, &e) != nil {
		return 0, time.Time{}, SkipBadJSON
	}
	want, pr := "review-dispatch", e.Payload.InputContext.PRNumber
	if e.Payload.InputContext.Kind == "issue" {
		pr = e.Payload.InputContext.IssueNumber
	}
	if kind == "feedback-triage" {
		want, pr = "feedback-triage", e.Payload.PRNumber
	}
	if e.ArtifactType != want {
		return 0, time.Time{}, SkipNotCouncil
	}
	if pr <= 0 {
		return 0, time.Time{}, SkipNoNumber
	}
	t := e.Timestamp
	if t.IsZero() {
		fi, err := os.Stat(file)
		if err != nil {
			return 0, time.Time{}, SkipUnreadable
		}
		t = fi.ModTime()
	}
	return pr, t.UTC(), ""
}

// Provenance is a checkout's .uf/provenance.json in a telemetry
// store, in the shape the workers' push writes (keys sorted).
type Provenance struct {
	Checkout    string `json:"checkout"`
	CollectedAt string `json:"collected_at"`
	Host        string `json:"host"`
	OwnerRepo   string `json:"owner_repo"`
	RemoteURL   string `json:"remote_url"`
	WS          string `json:"ws"`
}

// StageOptions configures Stage.
type StageOptions struct {
	// Root is BackfillOptions.Root; the stage keeps paths relative
	// to it.
	Root string
	Out  string
	Host string
	// CollectedAt is written to every provenance file.
	CollectedAt time.Time
	// RemoteOf returns a checkout's remote URL, or "".
	RemoteOf func(checkout string) string
}

// Stage copies the selected artifacts under opts.Out at their paths
// relative to opts.Root, keeping modification times, and writes a
// provenance file per checkout. It refuses to replace a file, so a
// stage is only ever added to. It returns the number of checkouts.
func Stage(opts StageOptions, sel []Selected) (int, error) {
	seen := map[string]bool{}
	for _, s := range sel {
		co, err := filepath.Rel(opts.Root, s.Checkout)
		if err != nil || co == "." || strings.HasPrefix(co, "..") {
			return 0, fmt.Errorf("checkout %s is not under %s", s.Checkout, opts.Root)
		}
		if err := copyKeepTime(filepath.Join(s.Checkout, s.Rel), filepath.Join(opts.Out, co, s.Rel)); err != nil {
			return 0, err
		}
		if seen[co] {
			continue
		}
		seen[co] = true
		url := strings.TrimSpace(opts.RemoteOf(s.Checkout))
		ws := ""
		if _, after, ok := strings.Cut(strings.SplitN(filepath.ToSlash(co), "/", 2)[0], "@"); ok {
			ws = after
		}
		p := Provenance{
			CollectedAt: opts.CollectedAt.UTC().Format(time.RFC3339),
			Checkout:    s.Checkout,
			Host:        opts.Host,
			OwnerRepo:   remoteOwnerRepo(url),
			RemoteURL:   url,
			WS:          ws,
		}
		data, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			return 0, fmt.Errorf("encode provenance: %w", err)
		}
		if err := writeNew(filepath.Join(opts.Out, co, ProvenanceFile), append(data, '\n')); err != nil {
			return 0, err
		}
	}
	return len(seen), nil
}

// anyRemote matches the owner/repo at the end of any git remote URL,
// as the workers' push reads it.
var anyRemote = regexp.MustCompile(`[:/]([^/:]+)/([^/]+?)(?:\.git)?/?$`)

func remoteOwnerRepo(url string) string {
	m := anyRemote.FindStringSubmatch(url)
	if m == nil {
		return ""
	}
	return m[1] + "/" + m[2]
}

func copyKeepTime(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	fi, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat %s: %w", src, err)
	}
	if err := writeNew(dst, data); err != nil {
		return err
	}
	if err := os.Chtimes(dst, fi.ModTime(), fi.ModTime()); err != nil {
		return fmt.Errorf("set time of %s: %w", dst, err)
	}
	return nil
}

// writeNew writes a world-readable file that must not exist yet.
func writeNew(dst string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(dst), err)
	}
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("write %s: %w", dst, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	return os.Chmod(dst, 0o644) // past the umask
}
