package scaffold

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/unbound-force/unbound-force/internal/schemas"
)

// SupersedingPair is one named (superseded, superseding) reviewer pair
// from the canonical superseding-pair list (specs/038 FR-020,
// data-model "Superseding Pair"). A pair is release policy, not user
// configuration: when the superseding reviewer is listed in a mode's
// advisor list, the superseded reviewer is neither added to that mode
// by uf init nor flagged as missing there by uf doctor, while modes
// without the superseder keep the superseded reviewer as a normal
// merge candidate and doctor subject. Dispatch is unaffected —
// scheduling stays membership-driven, so a matrix that explicitly
// lists both reviewers of a pair runs both.
type SupersedingPair struct {
	// Superseded is the reviewer the pair suppresses in modes that
	// list its superseder. It must be a shipped review-capable
	// persona (FR-010) and must never be security-class (FR-017).
	Superseded string
	// Superseding is the reviewer whose presence in a mode's advisor
	// list suppresses the superseded reviewer there. The canonical
	// superseder is repo-locally enrolled and not part of the shipped
	// merge-candidate set, so a pair only ever suppresses — init
	// never adds the superseder.
	Superseding string
}

// agentNamePattern single-sources the reviewer agent-name pattern from
// the review matrix v3 schema's $defs.agentName.pattern
// (internal/scaffold/assets/uf/schemas/review-matrix/v3.schema.json,
// the embedded canonical asset). That schema path is the authority;
// TestAgentNamePattern_MatchesEmbeddedSchema fails closed when the Go
// copy and the embedded schema drift apart (specs/038 FR-002,
// FR-020).
const agentNamePattern = `^divisor-[a-z0-9-]{1,63}$`

// agentNameRe is the compiled form of agentNamePattern. It is
// unexported so every agent-name well-formedness check in this
// package consults the same pattern the schema declares.
var agentNameRe = regexp.MustCompile(agentNamePattern)

// reviewMatrixSupersedingPairs is the canonical named superseding-pair
// list (specs/038 FR-020): currently exactly one pair — divisor-testing
// superseded by divisor-gaze-testing, which cover the same test-quality
// ground and duplicate findings when both run (#1637). The list is
// data, never a per-reviewer conditional, and is defined once here as
// the single shared definition both the uf init merge and the uf
// doctor missing-reviewer check consult. It is never mutated after
// package init: the exported accessor hands out defensive copies, and
// TestValidateSupersedingPairs_CanonicalListIsValid fails closed on
// any ill-formed entry before merge or doctor consult the list.
var reviewMatrixSupersedingPairs = []SupersedingPair{
	{Superseded: "divisor-testing", Superseding: "divisor-gaze-testing"},
}

// ReviewMatrixSupersedingPairs returns the canonical named list of
// superseding pairs (specs/038 FR-020): currently exactly one pair —
// divisor-testing superseded by divisor-gaze-testing (#1637), which
// cover the same test-quality ground and duplicate findings when both
// run. The list is the single shared definition consulted by both the
// uf init reviewer merge and the uf doctor missing-reviewer check —
// never a per-reviewer conditional, never duplicated between the two
// consumers. The returned slice is freshly allocated: callers may
// mutate or retain it without affecting the canonical list or later
// calls (CS-007, no shared mutable state).
func ReviewMatrixSupersedingPairs() []SupersedingPair {
	pairs := make([]SupersedingPair, len(reviewMatrixSupersedingPairs))
	copy(pairs, reviewMatrixSupersedingPairs)
	return pairs
}

// SupersedersOf returns the superseding reviewers registered for
// agent — the lookup shape both consumers of the canonical list use:
// the uf init merge skips a merge candidate when any superseder is
// already listed in the mode's advisor list, and uf doctor suppresses
// the missing-reviewer advisory for a superseded reviewer the same way
// (specs/038 FR-005, FR-011, FR-020). The result is a freshly
// allocated empty slice when agent is not a superseded member, and
// mutating it never affects later calls (CS-007).
func SupersedersOf(agent string) []string {
	superseding := make([]string, 0, len(reviewMatrixSupersedingPairs))
	for _, pair := range reviewMatrixSupersedingPairs {
		if pair.Superseded == agent {
			superseding = append(superseding, pair.Superseding)
		}
	}
	return superseding
}

// ValidateSupersedingPairs checks a superseding-pair list against the
// FR-020 well-formedness rules, consulted fail-closed before the uf
// init merge or the uf doctor check consult the list:
//
//   - both members of every pair match the review matrix schema's
//     agentName pattern (FR-002);
//   - every superseded member is a shipped review-capable persona —
//     an agent whose reviewer-capabilities manifest entry carries
//     capability "review" (FR-010). The superseding member is
//     deliberately exempt: the canonical superseder is repo-locally
//     enrolled and not part of the shipped merge-candidate set, so a
//     pair only ever suppresses;
//   - no pair names the same agent as both members;
//   - no superseded member appears in two pairs;
//   - no pair names a security-class reviewer — any shipped persona
//     whose scopes include "security" (FR-017) — as its superseded
//     member, so a future pair can never silently disable the
//     security review layer.
//
// capabilitiesData is the reviewer-capabilities manifest to enroll
// against; production callers pass the embedded canonical asset. A
// manifest that cannot be strictly decoded, or that declares no
// review-capable or no security-class reviewers, surfaces its error
// unchanged — the validation fails closed rather than vacating its
// membership checks behind an empty set.
//
// Violations name the offending entry and its violation class, one
// error per class, joined with "; " when several occur — mirroring
// internal/schemas' disabled-enrollment error style:
//
//	unknown shipped reviewer: 'divisor-retired' (pairs[0].superseded)
//
// Returns nil when every pair is well-formed.
func ValidateSupersedingPairs(pairs []SupersedingPair, capabilitiesData []byte) error {
	shipped, err := schemas.ShippedReviewers(capabilitiesData)
	if err != nil {
		return err
	}
	securityClass, err := schemas.SecurityClassReviewers(capabilitiesData)
	if err != nil {
		return err
	}

	var violations []string
	seenSuperseded := make(map[string]bool, len(pairs))
	for index, pair := range pairs {
		supersededAt := fmt.Sprintf("pairs[%d].superseded", index)
		supersedingAt := fmt.Sprintf("pairs[%d].superseding", index)

		// Pattern gate (FR-002): both members must match the schema's
		// agentName pattern. The membership checks below skip a member
		// that fails it — a malformed name can never be enrolled, so
		// reporting it as unknown or security-class would only be
		// noise; the pattern violation already names it.
		supersededWellFormed := agentNameRe.MatchString(pair.Superseded)
		if !supersededWellFormed {
			violations = append(violations,
				fmt.Sprintf("malformed agent name: '%s' (%s)", pair.Superseded, supersededAt))
		}
		if !agentNameRe.MatchString(pair.Superseding) {
			violations = append(violations,
				fmt.Sprintf("malformed agent name: '%s' (%s)", pair.Superseding, supersedingAt))
		}

		// Self-pair: naming the same agent as both members is
		// incoherent policy — the superseder would suppress itself.
		if pair.Superseded == pair.Superseding {
			violations = append(violations,
				fmt.Sprintf("self-pair: '%s' (pairs[%d])", pair.Superseded, index))
		}

		// Membership (FR-010): the superseded member must be a shipped
		// review-capable persona — the same enrollment the disabled
		// check consults.
		if supersededWellFormed && !shipped[pair.Superseded] {
			violations = append(violations,
				fmt.Sprintf("unknown shipped reviewer: '%s' (%s)", pair.Superseded, supersededAt))
		}

		// Security guard (FR-017/FR-020): a security-class reviewer
		// must never be a superseded member.
		if supersededWellFormed && securityClass[pair.Superseded] {
			violations = append(violations,
				fmt.Sprintf("security-class reviewer superseded: '%s' (%s)", pair.Superseded, supersededAt))
		}

		// Duplicate superseded entry (FR-020): the repeat occurrence is
		// the offending entry; the first was legitimate.
		if seenSuperseded[pair.Superseded] {
			violations = append(violations,
				fmt.Sprintf("duplicate superseded reviewer: '%s' (%s)", pair.Superseded, supersededAt))
		}
		seenSuperseded[pair.Superseded] = true
	}

	if len(violations) == 0 {
		return nil
	}
	return errors.New(strings.Join(violations, "; "))
}
