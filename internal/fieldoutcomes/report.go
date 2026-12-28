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
// lists what Collect left out; pass nil when unknown. Council
// findings and triage-only rows (design D9) are counted apart; the
// reviewer table holds both, and the severity and model tables
// council findings only.
func WriteReport(w io.Writer, rows []Row, skips Skips) error {
	var b strings.Builder
	council, triageOnly := splitRows(rows)
	all, tri := tallyOutcomes(council), tallyOutcomes(triageOnly)
	fmt.Fprintf(&b, "# Review finding outcomes\n\n")
	fmt.Fprintf(&b, "%d findings on %d PRs. %d reached a triage decision; "+
		"of those, %s were acted on (fixed in the PR or later) and %s declined.\n\n",
		len(council), countPRs(council), all.triaged(), rate(all.actedOn(), all.triaged()), rate(all[Declined], all.triaged()))
	writeTriageOnlySummary(&b, triageOnly, tri)
	b.WriteString("Triage decisions in this data may have been made by an agent: " +
		"the feedback-triage schema does not record who decided. " +
		"An outcome describes what the pipeline did, not a person's judgement, " +
		"and a finding fixed later may have been fixed by an agent working " +
		"through filed issues.\n\n")
	b.WriteString("Rates count triaged findings only: `untriaged` (no triage for the PR), " +
		"`unmatched` (triage exists, no item fits) and `lookup-failed` (the filed issue " +
		"could not be looked up) are shown but not in the denominator.\n\n")

	writeOutcomesTable(&b, all, tri, len(triageOnly) > 0)
	b.WriteString("\n")
	if all[Unmatched] > 0 {
		other := unmatchedOutsideTriagedDispatch(council)
		fmt.Fprintf(&b, "Of the %d `unmatched` findings, %d come from a dispatch no triage "+
			"was matched against (an earlier round or a re-review); the other %d are in a "+
			"triaged dispatch but match no triage item (for example, never posted inline).\n\n",
			all[Unmatched], other, all[Unmatched]-other)
	}

	writeLookupFailures(&b, rows)

	writeGroup(&b, "By reviewer", "Reviewer", rows, reviewerKeys)
	writeGroup(&b, "By severity", "Severity", council, func(r Row) []string { return []string{r.Severity} })
	writeGroup(&b, "By model", "Model", council, modelKeys)
	writeActionCalibration(&b, council)
	writeEvidence(&b, council)

	writeLeftOut(&b, skips)
	_, err := io.WriteString(w, b.String())
	if err != nil {
		return fmt.Errorf("write report: %w", err)
	}
	return nil
}

// splitRows separates council findings from triage-only rows
// (design D9).
func splitRows(rows []Row) (council, triageOnly []Row) {
	for _, r := range rows {
		if r.Source == SourceTriage {
			triageOnly = append(triageOnly, r)
		} else {
			council = append(council, r)
		}
	}
	return council, triageOnly
}

// tallyOutcomes counts the outcomes of rows.
func tallyOutcomes(rows []Row) tally {
	t := tally{}
	for _, r := range rows {
		t[r.Outcome]++
	}
	return t
}

// countPRs counts the distinct PRs rows mention.
func countPRs(rows []Row) int {
	prs := map[prKey]bool{}
	for _, r := range rows {
		prs[prKey{r.Repo, r.PR}] = true
	}
	return len(prs)
}

// writeTriageOnlySummary writes the paragraph that counts
// triage-only rows apart from council findings (design D9), when
// there are any.
func writeTriageOnlySummary(b *strings.Builder, triageOnly []Row, tri tally) {
	if len(triageOnly) == 0 {
		return
	}
	fmt.Fprintf(b, "Triage only: %d more review comments on %d PRs are known from "+
		"feedback triage alone, with no council dispatch here at or before the triage: "+
		"other reviewers (review bots, people) or a council run elsewhere. "+
		"%d reached a triage decision; of those, %s were acted on and %s declined. "+
		"They are counted apart from council findings, and appear in the reviewer "+
		"table marked `(triage only)`.\n\n",
		len(triageOnly), countPRs(triageOnly), tri.triaged(), rate(tri.actedOn(), tri.triaged()), rate(tri[Declined], tri.triaged()))
}

// writeOutcomesTable writes the outcomes table, with a triage-only
// column beside council findings when there are triage-only rows.
func writeOutcomesTable(b *strings.Builder, all, tri tally, hasTriageOnly bool) {
	if hasTriageOnly {
		b.WriteString("## Outcomes\n\n| Outcome | Findings | Triage only |\n|---|---|---|\n")
		for _, o := range Outcomes {
			fmt.Fprintf(b, "| `%s` | %d | %d |\n", o, all[o], tri[o])
		}
	} else {
		b.WriteString("## Outcomes\n\n| Outcome | Findings |\n|---|---|\n")
		for _, o := range Outcomes {
			fmt.Fprintf(b, "| `%s` | %d |\n", o, all[o])
		}
	}
}

// reviewerKeys is a row's group keys in the reviewer table: each
// reviewer's agent, with triage-only rows marked `(triage only)`
// (design D9) and an empty name shown as unknown.
func reviewerKeys(r Row) []string {
	var out []string
	for _, rv := range r.Reviewers {
		if r.Source == SourceTriage {
			name := rv.Agent
			if name == "" {
				name = "(unknown)"
			}
			out = append(out, name+" (triage only)")
			continue
		}
		out = append(out, rv.Agent)
	}
	return out
}

// modelKeys is a row's group keys in the model table: each
// reviewer's model.
func modelKeys(r Row) []string {
	var out []string
	for _, rv := range r.Reviewers {
		out = append(out, rv.Model)
	}
	return out
}

// writeLeftOut writes the table of what Collect left out, when
// anything was.
func writeLeftOut(b *strings.Builder, skips Skips) {
	if len(skips) == 0 {
		return
	}
	b.WriteString("## Left out\n\n| Reason | Count |\n|---|---|\n")
	keys := make([]string, 0, len(skips))
	for k := range skips {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(b, "| %s | %d |\n", k, skips[k])
	}
	b.WriteString("\n")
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

// noVerdict is the "By action" key of findings without an action
// verdict (review-dispatch 1.0.0, or a reviewer that gave none).
const noVerdict = "(no verdict)"

// actions are the action verdicts, most urgent first.
var actions = []string{"act-now", "defer", "dont-act"}

// actionKeys is a row's group key in the "By action" table.
func actionKeys(r Row) []string {
	if r.Action == "" {
		return []string{noVerdict}
	}
	return []string{r.Action}
}

// writeActionCalibration writes the "By action" table, the count of
// dont-act findings later fixed, and the per-reviewer table of
// acted-on rates by action (finding-action-verdict D9, CFO-FR-002).
// A reviewer's verdicts are useful when its act-now rate is clearly
// above its dont-act rate.
func writeActionCalibration(b *strings.Builder, council []Row) {
	writeGroup(b, "By action", "Action", council, actionKeys)
	fixed := 0
	for _, r := range council {
		if r.Action == "dont-act" && (r.Outcome == FixedInPR || r.Outcome == FixedLater) {
			fixed++
		}
	}
	fmt.Fprintf(b, "`dont-act` findings fixed anyway (in the PR or later): %d.\n\n", fixed)
	writeReviewerCalibration(b, council)
}

// writeReviewerCalibration writes, per reviewer with any verdict, the
// acted-on rate of its triaged findings for each action.
func writeReviewerCalibration(b *strings.Builder, council []Row) {
	byReviewer := map[string]map[string]tally{}
	for _, r := range council {
		if r.Action == "" {
			continue
		}
		for _, name := range uniqueAgents(r) {
			if byReviewer[name] == nil {
				byReviewer[name] = map[string]tally{}
			}
			if byReviewer[name][r.Action] == nil {
				byReviewer[name][r.Action] = tally{}
			}
			byReviewer[name][r.Action][r.Outcome]++
		}
	}
	b.WriteString("## Action calibration by reviewer\n\n")
	if len(byReviewer) == 0 {
		b.WriteString("No findings carry an action verdict yet.\n\n")
		return
	}
	b.WriteString("Acted on, of triaged findings, by the reviewer's action.\n\n" +
		"| Reviewer | `act-now` | `defer` | `dont-act` |\n|---|---|---|---|\n")
	names := make([]string, 0, len(byReviewer))
	for n := range byReviewer {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(b, "| %s |", n)
		for _, a := range actions {
			t := byReviewer[n][a]
			fmt.Fprintf(b, " %s |", rate(t.actedOn(), t.triaged()))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
}

// uniqueAgents is a row's distinct reviewer agents, an empty name
// shown as unknown.
func uniqueAgents(r Row) []string {
	seen := map[string]bool{}
	var out []string
	for _, rv := range r.Reviewers {
		name := rv.Agent
		if name == "" {
			name = "(unknown)"
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}
