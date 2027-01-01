package fieldoutcomes

import (
	"fmt"
	"strings"
)

// evidenceCount counts one group of findings by posted state, diff
// signal and reply form.
type evidenceCount struct {
	total   int
	posted  map[string]int
	diff    map[string]int
	replies map[string]int
}

func newEvidenceCount() *evidenceCount {
	return &evidenceCount{posted: map[string]int{}, diff: map[string]int{}, replies: map[string]int{}}
}

func (c *evidenceCount) add(ev *Evidence) {
	c.total++
	c.posted[ev.Posted]++
	sig := DiffUnknown
	if ev.Diff != nil {
		sig = ev.Diff.Signal
	}
	c.diff[sig]++
	if ev.Reply != nil {
		c.replies[ev.Reply.Form]++
	}
}

// knownDiff counts findings whose diff signal is not unknown.
func (c *evidenceCount) knownDiff() int { return c.total - c.diff[DiffUnknown] }

var (
	diffSignals   = []string{DiffTouched, DiffFileTouched, DiffUntouched, DiffUnknown}
	postedStates  = []string{PostedInline, PostedSummary, PostedNo, PostedUnknown}
	decidedOrder  = []Outcome{FixedInPR, FixedLater, Declined, ClosedOther, Open, Acknowledged, LookupFailed}
	unsettledRate = []Outcome{Open, Acknowledged, Declined}
)

// writeEvidence writes the evidence section for council findings
// (openspec/changes/field-outcomes-evidence, design D5). Evidence
// never enters the rates above it.
func writeEvidence(b *strings.Builder, council []Row) {
	b.WriteString("## Evidence\n\n")
	byOutcome := map[string]*evidenceCount{}
	byPosted := map[string]*evidenceCount{}
	var logins []string
	with := 0
	for _, r := range council {
		ev := r.Evidence
		if ev == nil {
			continue
		}
		if with == 0 {
			logins = ev.CouncilLogins
		}
		with++
		if r.Outcome == Untriaged || r.Outcome == Unmatched {
			countInto(byPosted, ev.Posted, ev)
		} else {
			countInto(byOutcome, string(r.Outcome), ev)
		}
	}
	if with == 0 {
		b.WriteString("Evidence was not collected: run `collect -evidence` to record " +
			"whether findings were posted, how their threads were answered and " +
			"whether their lines changed.\n\n")
		return
	}
	writeEvidenceHeader(b, logins, with, len(council))
	writeEvidenceValidation(b, byOutcome)
	writeEvidenceInferred(b, byPosted)
}

func countInto(m map[string]*evidenceCount, key string, ev *Evidence) {
	if m[key] == nil {
		m[key] = newEvidenceCount()
	}
	m[key].add(ev)
}

// writeEvidenceHeader names the council accounts used and how many
// findings carry evidence.
func writeEvidenceHeader(b *strings.Builder, logins []string, with, total int) {
	if len(logins) == 0 {
		b.WriteString("Council accounts: not set, any account counted, so `inline` and " +
			"`summary` may include other people's comments and reviews.\n\n")
	} else {
		fmt.Fprintf(b, "Council accounts: `%s`.\n\n", strings.Join(logins, "`, `"))
	}
	if with < total {
		fmt.Fprintf(b, "%d of %d findings carry evidence; the rest were collected "+
			"without `-evidence`.\n\n", with, total)
	}
	b.WriteString("Evidence is what GitHub shows, not a decision: `inline` and `summary` " +
		"mean the finding reached its PR, `touched` that a later commit in the PR " +
		"changed lines within 3 of it. None of it changes an outcome or a rate above.\n\n")
}

// writeEvidenceValidation writes how each signal lines up with
// recorded triage outcomes.
func writeEvidenceValidation(b *strings.Builder, byOutcome map[string]*evidenceCount) {
	b.WriteString("### Against triage decisions\n\n")
	b.WriteString("| Outcome | Findings | `inline` | `summary` | not posted |")
	for _, s := range diffSignals {
		fmt.Fprintf(b, " `%s` |", s)
	}
	b.WriteString(" `addressed` reply |\n|---|---|---|---|---|---|---|---|---|---|\n")
	for _, o := range decidedOrder {
		c := byOutcome[string(o)]
		if c == nil {
			continue
		}
		fmt.Fprintf(b, "| `%s` | %d | %d | %d | %d |", o, c.total,
			c.posted[PostedInline], c.posted[PostedSummary], c.posted[PostedNo])
		for _, s := range diffSignals {
			fmt.Fprintf(b, " %d |", c.diff[s])
		}
		fmt.Fprintf(b, " %d |\n", c.replies[ReplyAddressed])
	}
	b.WriteString("\n")
	fixed := byOutcome[string(FixedInPR)]
	if fixed == nil {
		fixed = newEvidenceCount()
	}
	unsettled := newEvidenceCount()
	for _, o := range unsettledRate {
		if c := byOutcome[string(o)]; c != nil {
			unsettled.total += c.total
			for k, v := range c.diff {
				unsettled.diff[k] += v
			}
		}
	}
	fmt.Fprintf(b, "Recall: of `fixed-in-pr` findings with a known diff signal, %s are "+
		"`touched`. False positives: of `open`, `acknowledged` and `declined` findings "+
		"with a known diff signal, %s are `touched` anyway.\n\n",
		rate(fixed.diff[DiffTouched], fixed.knownDiff()),
		rate(unsettled.diff[DiffTouched], unsettled.knownDiff()))
}

// writeEvidenceInferred writes untriaged and unmatched findings by
// posted state and diff signal.
func writeEvidenceInferred(b *strings.Builder, byPosted map[string]*evidenceCount) {
	b.WriteString("### Untriaged and unmatched (inferred, not decided)\n\n")
	b.WriteString("| Posted | Findings |")
	for _, s := range diffSignals {
		fmt.Fprintf(b, " `%s` |", s)
	}
	b.WriteString(" `addressed` reply | `filed` reply | other replies |\n|---|---|---|---|---|---|---|---|---|\n")
	for _, p := range postedStates {
		c := byPosted[p]
		if c == nil {
			continue
		}
		label := "`" + p + "`"
		if p == PostedNo {
			label = "not posted"
		}
		fmt.Fprintf(b, "| %s | %d |", label, c.total)
		for _, s := range diffSignals {
			fmt.Fprintf(b, " %d |", c.diff[s])
		}
		other := 0
		for f, n := range c.replies {
			if f != ReplyAddressed && f != ReplyFiled {
				other += n
			}
		}
		fmt.Fprintf(b, " %d | %d | %d |\n", c.replies[ReplyAddressed], c.replies[ReplyFiled], other)
	}
	b.WriteString("\nA finding `not posted` never reached its PR, so nobody could triage it.\n\n")
}
