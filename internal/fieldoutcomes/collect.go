package fieldoutcomes

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// maxCheckoutDepth is how far below a given directory Collect looks
// for checkouts (a checkout, a workspace of checkouts, or a folder of
// workspaces).
const maxCheckoutDepth = 2

// CollectOptions configures Collect.
type CollectOptions struct {
	// Dirs are checkouts, or directories that hold checkouts up to
	// two levels down.
	Dirs []string
	// Owner limits rows to repos of this owner; empty admits all.
	Owner   string
	Schemas *Schemas
	// RepoOf returns a checkout's owner/name, or "" when unknown.
	RepoOf func(checkout string) string
	Lookup IssueLookup
	// Evidence, when set, records evidence on every council finding
	// after the join (openspec/changes/field-outcomes-evidence).
	Evidence *EvidenceOptions
}

// Result is what Collect found.
type Result struct {
	Rows      []Row
	Skips     Skips
	Checkouts int
	Dispatch  int
	Triage    int
	// Lookups counts the issue lookups the join needed and how many
	// failed.
	Lookups LookupStats
	// Evidence counts the evidence lookups, when evidence was asked
	// for.
	Evidence *EvidenceStats
}

// Collect reads every dispatch and feedback-triage artifact under the
// checkouts in opts.Dirs, joins and labels the findings, and returns
// the rows sorted. It only reads files.
func Collect(opts CollectOptions) (*Result, error) {
	checkouts, err := FindCheckouts(opts.Dirs)
	if err != nil {
		return nil, err
	}
	res := &Result{Skips: Skips{}, Checkouts: len(checkouts)}
	var triages []*triageRecord
	for _, c := range checkouts {
		repo := opts.RepoOf(c)
		dispatch, err := filepath.Glob(filepath.Join(c, ".uf", "artifacts", "dispatch", "*.json"))
		if err != nil {
			return nil, fmt.Errorf("list dispatch artifacts in %s: %w", c, err)
		}
		for _, f := range dispatch {
			data, err := os.ReadFile(f)
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", f, err)
			}
			res.Dispatch++
			rows, skips, reason := ReadDispatch(f, data, repo, opts.Owner, opts.Schemas)
			if reason != "" {
				res.Skips["dispatch: "+reason]++
				continue
			}
			res.Skips.Add(skips)
			res.Rows = append(res.Rows, rows...)
		}
		triage, err := filepath.Glob(filepath.Join(c, ".uf", "artifacts", "feedback-triage", "*.json"))
		if err != nil {
			return nil, fmt.Errorf("list triage artifacts in %s: %w", c, err)
		}
		for _, f := range triage {
			data, err := os.ReadFile(f)
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", f, err)
			}
			res.Triage++
			t, reason := ReadTriage(f, data, opts.Owner, opts.Schemas)
			if reason != "" {
				res.Skips["triage: "+reason]++
				continue
			}
			triages = append(triages, t)
		}
	}
	// One checkout can be reached through two given directories, and
	// two machines can hold copies of one artifact: keep one row per
	// key before joining.
	res.Rows = Merge(res.Rows)
	res.Rows, res.Lookups = Join(res.Rows, triages, opts.Lookup)
	SortRows(res.Rows)
	if opts.Evidence != nil {
		ev := *opts.Evidence
		if ev.Lookup == nil {
			ev.Lookup = opts.Lookup
		}
		st := AddEvidence(res.Rows, ev)
		res.Evidence = &st
	}
	return res, nil
}

// FindCheckouts returns every directory holding .uf/artifacts at or
// up to maxCheckoutDepth levels below the given directories, sorted
// and without duplicates.
func FindCheckouts(dirs []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		if fi, err := os.Stat(filepath.Join(dir, ".uf", "artifacts")); err == nil && fi.IsDir() {
			abs, err := filepath.Abs(dir)
			if err != nil {
				return fmt.Errorf("resolve %s: %w", dir, err)
			}
			if !seen[abs] {
				seen[abs] = true
				out = append(out, abs)
			}
			return nil
		}
		if depth == maxCheckoutDepth {
			return nil
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("read %s: %w", dir, err)
		}
		for _, e := range entries {
			if e.IsDir() && e.Name()[0] != '.' {
				if err := walk(filepath.Join(dir, e.Name()), depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, d := range dirs {
		if err := walk(d, 0); err != nil {
			return nil, err
		}
	}
	sort.Strings(out)
	return out, nil
}

// WriteJSONL writes rows one JSON object per line.
func WriteJSONL(w io.Writer, rows []Row) error {
	enc := json.NewEncoder(w)
	for _, r := range rows {
		if err := enc.Encode(r); err != nil {
			return fmt.Errorf("encode row %s: %w", r.Key, err)
		}
	}
	return nil
}

// ReadJSONL reads rows written by WriteJSONL.
func ReadJSONL(r io.Reader) ([]Row, error) {
	var rows []Row
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for n := 1; sc.Scan(); n++ {
		if len(sc.Bytes()) == 0 {
			continue
		}
		var row Row
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		rows = append(rows, row)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read dataset: %w", err)
	}
	return rows, nil
}
