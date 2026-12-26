package fieldoutcomes

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// tally counts outcomes for one group of findings.
type tally map[Outcome]int

func (t tally) total() int {
	n := 0
	for _, v := range t {
		n += v
	}
	return n
}

// triaged counts findings that reached a triage decision whose
// outcome is known: a lookup-failed finding was triaged, but its
// filed issue's fate is not.
func (t tally) triaged() int { return t.total() - t[Untriaged] - t[Unmatched] - t[LookupFailed] }

func (t tally) actedOn() int { return t[FixedInPR] + t[FixedLater] }

// rate renders n of d with its percentage, or "-" when d is zero.
func rate(n, d int) string {
	if d == 0 {
		return "-"
	}
	return fmt.Sprintf("%d/%d (%.0f%%)", n, d, 100*float64(n)/float64(d))
}

// WriteReport writes the Markdown outcome report for rows. skips
// lists what Collect left out; pass nil when unknown.
func WriteReport(w io.Writer, rows []Row, skips Skips) error {
	var b strings.Builder
	all := tally{}
	for _, r := range rows {
		all[r.Outcome]++
	}
	prs := map[prKey]bool{}
	for _, r := range rows {
		prs[prKey{r.Repo, r.PR}] = true
	}
	fmt.Fprintf(&b, "# Council finding outcomes\n\n")
	fmt.Fprintf(&b, "%d findings on %d PRs. %d reached a triage decision; "+
		"of those, %s were acted on (fixed in the PR or later) and %s declined.\n\n",
		len(rows), len(prs), all.triaged(), rate(all.actedOn(), all.triaged()), rate(all[Declined], all.triaged()))
	b.WriteString("Triage decisions in this data may have been made by an agent: " +
		"the feedback-triage schema does not record who decided. " +
		"An outcome describes what the pipeline did, not a person's judgement, " +
		"and a finding fixed later may have been fixed by an agent working " +
		"through filed issues.\n\n")
	b.WriteString("Rates count triaged findings only: `untriaged` (no triage for the PR), " +
		"`unmatched` (triage exists, no item fits) and `lookup-failed` (the filed issue " +
		"could not be looked up) are shown but not in the denominator.\n\n")

	b.WriteString("## Outcomes\n\n| Outcome | Findings |\n|---|---|\n")
	for _, o := range Outcomes {
		fmt.Fprintf(&b, "| `%s` | %d |\n", o, all[o])
	}
	b.WriteString("\n")
	if all[Unmatched] > 0 {
		other := unmatchedOutsideTriagedDispatch(rows)
		fmt.Fprintf(&b, "Of the %d `unmatched` findings, %d come from a dispatch no triage "+
			"was matched against (an earlier round or a re-review); the other %d are in a "+
			"triaged dispatch but match no triage item (for example, never posted inline).\n\n",
			all[Unmatched], other, all[Unmatched]-other)
	}

	writeLookupFailures(&b, rows)

	writeGroup(&b, "By reviewer", "Reviewer", rows, func(r Row) []string {
		var out []string
		for _, rv := range r.Reviewers {
			out = append(out, rv.Agent)
		}
		return out
	})
	writeGroup(&b, "By severity", "Severity", rows, func(r Row) []string { return []string{r.Severity} })
	writeGroup(&b, "By model", "Model", rows, func(r Row) []string {
		var out []string
		for _, rv := range r.Reviewers {
			out = append(out, rv.Model)
		}
		return out
	})

	if len(skips) > 0 {
		b.WriteString("## Left out\n\n| Reason | Count |\n|---|---|\n")
		keys := make([]string, 0, len(skips))
		for k := range skips {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "| %s | %d |\n", k, skips[k])
		}
		b.WriteString("\n")
	}
	_, err := io.WriteString(w, b.String())
	if err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// writeGroup writes one table of outcome counts and rates, grouping
// rows by the keys keysOf returns. A finding with several keys (for
// example, raised by several reviewers) counts once under each.
func writeGroup(b *strings.Builder, title, col string, rows []Row, keysOf func(Row) []string) {
	groups := map[string]tally{}
	for _, r := range rows {
		seen := map[string]bool{}
		keys := keysOf(r)
		if len(keys) == 0 {
			keys = []string{"(unknown)"}
		}
		for _, k := range keys {
			if k == "" {
				k = "(unknown)"
			}
			if seen[k] {
				continue
			}
			seen[k] = true
			if groups[k] == nil {
				groups[k] = tally{}
			}
			groups[k][r.Outcome]++
		}
	}
	names := make([]string, 0, len(groups))
	for k := range groups {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		ti, tj := groups[names[i]].total(), groups[names[j]].total()
		if ti != tj {
			return ti > tj
		}
		return names[i] < names[j]
	})
	fmt.Fprintf(b, "## %s\n\n| %s | Findings | Triaged | Acted on | Declined |", title, col)
	for _, o := range Outcomes {
		fmt.Fprintf(b, " `%s` |", o)
	}
	b.WriteString("\n|---|---|---|---|---|")
	for range Outcomes {
		b.WriteString("---|")
	}
	b.WriteString("\n")
	for _, n := range names {
		t := groups[n]
		fmt.Fprintf(b, "| %s | %d | %d | %s | %s |", n, t.total(), t.triaged(),
			rate(t.actedOn(), t.triaged()), rate(t[Declined], t.triaged()))
		for _, o := range Outcomes {
			fmt.Fprintf(b, " %d |", t[o])
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
}

// unmatchedOutsideTriagedDispatch counts unmatched rows whose
// dispatch had no row matched to a triage item.
func unmatchedOutsideTriagedDispatch(rows []Row) int {
	triaged := map[string]bool{}
	for _, r := range rows {
		if r.Triage != nil {
			triaged[r.CorrelationID] = true
		}
	}
	n := 0
	for _, r := range rows {
		if r.Outcome == Unmatched && !triaged[r.CorrelationID] {
			n++
		}
	}
	return n
}

// writeLookupFailures writes how many distinct filed issues could not
// be looked up, and why, when any row is LookupFailed.
func writeLookupFailures(b *strings.Builder, rows []Row) {
	issues := map[string]string{}
	for _, r := range rows {
		if r.Outcome != LookupFailed || r.Triage == nil {
			continue
		}
		issues[fmt.Sprintf("%s#%d", r.Triage.IssueRepo, r.Triage.IssueNumber)] = r.LookupError
	}
	if len(issues) == 0 {
		return
	}
	reasons := map[string]int{}
	for _, why := range issues {
		reasons[why]++
	}
	keys := make([]string, 0, len(reasons))
	for k := range reasons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Fprintf(b, "## Issue lookups\n\n%d filed issues could not be looked up; "+
		"their findings are `lookup-failed`. A later run that reaches GitHub, "+
		"merged with this one, replaces them.\n\n| Reason | Issues |\n|---|---|\n", len(issues))
	for _, k := range keys {
		fmt.Fprintf(b, "| %s | %d |\n", strings.ReplaceAll(strings.Join(strings.Fields(k), " "), "|", "\\|"), reasons[k])
	}
	b.WriteString("\n")
}
