package scaffold

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// canonicalCapabilities loads the embedded canonical
// reviewer-capabilities manifest that ValidateSupersedingPairs enrolls
// against (specs/038 FR-020, T048). Production callers pass the same
// asset, so the tests do too.
func canonicalCapabilities(t *testing.T) []byte {
	t.Helper()
	capabilitiesData, err := assetContent("uf/reviewer-capabilities.yaml")
	if err != nil {
		t.Fatalf("read embedded reviewer capabilities: %v", err)
	}
	return capabilitiesData
}

// TestReviewMatrixSupersedingPairs_ExactCanonicalPair pins the content
// of the canonical superseding-pair list (specs/038 FR-020, T048):
// exactly one pair — divisor-testing superseded by divisor-gaze-testing
// (#1637) — so a future edit that silently changes release policy
// fails here instead of slipping into the merge unreviewed.
func TestReviewMatrixSupersedingPairs_ExactCanonicalPair(t *testing.T) {
	want := []SupersedingPair{
		{Superseded: "divisor-testing", Superseding: "divisor-gaze-testing"},
	}
	if got := ReviewMatrixSupersedingPairs(); !slices.Equal(got, want) {
		t.Errorf("ReviewMatrixSupersedingPairs() = %v, want exactly the one #1637 pair %v", got, want)
	}
}

// TestValidateSupersedingPairs_CanonicalListIsValid runs the fail-closed
// FR-020 validation over the canonical list against the embedded
// canonical manifest: the shared definition MUST be well-formed before
// the init merge or the doctor check consult it.
func TestValidateSupersedingPairs_CanonicalListIsValid(t *testing.T) {
	if err := ValidateSupersedingPairs(ReviewMatrixSupersedingPairs(), canonicalCapabilities(t)); err != nil {
		t.Errorf("canonical superseding list must satisfy FR-020 well-formedness, got: %v", err)
	}
}

// TestValidateSupersedingPairs_MalformedPairsFailClosed pins every
// FR-020 well-formedness rule with an error that names the offending
// entry and its violation class, mirroring internal/schemas'
// disabled-enrollment style. Each case constructs exactly the listed
// violations, so the full joined error is asserted, not just a
// substring (TC-009).
func TestValidateSupersedingPairs_MalformedPairsFailClosed(t *testing.T) {
	capabilitiesData := canonicalCapabilities(t)

	// overlongName is one character past the agentName pattern's
	// 63-char ceiling (mirrors internal/schemas' overlongName).
	overlongName := "divisor-" + strings.Repeat("a", 64)

	cases := []struct {
		name    string
		pairs   []SupersedingPair
		wantErr string
	}{
		{
			name:    "uppercase superseded member violates the agentName pattern",
			pairs:   []SupersedingPair{{Superseded: "divisor-Testing", Superseding: "divisor-architect"}},
			wantErr: "malformed agent name: 'divisor-Testing' (pairs[0].superseded)",
		},
		{
			name:    "uppercase superseding member violates the agentName pattern",
			pairs:   []SupersedingPair{{Superseded: "divisor-testing", Superseding: "divisor-Testing"}},
			wantErr: "malformed agent name: 'divisor-Testing' (pairs[0].superseding)",
		},
		{
			name:    "empty tail after the divisor- prefix violates the pattern",
			pairs:   []SupersedingPair{{Superseded: "divisor-", Superseding: "divisor-architect"}},
			wantErr: "malformed agent name: 'divisor-' (pairs[0].superseded)",
		},
		{
			name:    "member past the 63-char ceiling violates the pattern",
			pairs:   []SupersedingPair{{Superseded: overlongName, Superseding: "divisor-architect"}},
			wantErr: "malformed agent name: '" + overlongName + "' (pairs[0].superseded)",
		},
		{
			name:    "repo-locally-enrolled superseder is not a shipped superseded member",
			pairs:   []SupersedingPair{{Superseded: "divisor-gaze-testing", Superseding: "divisor-architect"}},
			wantErr: "unknown shipped reviewer: 'divisor-gaze-testing' (pairs[0].superseded)",
		},
		{
			name:    "invented persona is not a shipped superseded member",
			pairs:   []SupersedingPair{{Superseded: "divisor-retired", Superseding: "divisor-architect"}},
			wantErr: "unknown shipped reviewer: 'divisor-retired' (pairs[0].superseded)",
		},
		{
			name:    "self-pair names the same agent as both members",
			pairs:   []SupersedingPair{{Superseded: "divisor-testing", Superseding: "divisor-testing"}},
			wantErr: "self-pair: 'divisor-testing' (pairs[0])",
		},
		{
			name: "duplicate superseded member across two pairs",
			pairs: []SupersedingPair{
				{Superseded: "divisor-testing", Superseding: "divisor-gaze-testing"},
				{Superseded: "divisor-testing", Superseding: "divisor-architect"},
			},
			wantErr: "duplicate superseded reviewer: 'divisor-testing' (pairs[1].superseded)",
		},
		{
			name:    "security-class reviewer as superseded member",
			pairs:   []SupersedingPair{{Superseded: "divisor-adversary", Superseding: "divisor-architect"}},
			wantErr: "security-class reviewer superseded: 'divisor-adversary' (pairs[0].superseded)",
		},
		{
			name:    "short but pattern-valid superseding member is accepted",
			pairs:   []SupersedingPair{{Superseded: "divisor-testing", Superseding: "divisor-x"}},
			wantErr: "",
		},
		{
			name: "multiple violations join with semicolon-space",
			pairs: []SupersedingPair{
				{Superseded: "divisor-retired", Superseding: "divisor-architect"},
				{Superseded: "divisor-curator", Superseding: "divisor-"},
			},
			wantErr: "unknown shipped reviewer: 'divisor-retired' (pairs[0].superseded); " +
				"malformed agent name: 'divisor-' (pairs[1].superseding)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateSupersedingPairs(tc.pairs, capabilitiesData)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected a well-formed list, got: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error %q, got nil", tc.wantErr)
			}
			if err.Error() != tc.wantErr {
				t.Errorf("ValidateSupersedingPairs error:\ngot:  %q\nwant: %q", err.Error(), tc.wantErr)
			}
		})
	}
}

// TestValidateSupersedingPairs_FailsClosedOnUnusableManifest pins the
// fail-closed consult (specs/038 FR-020, T048): a manifest that cannot
// be strictly decoded, or that declares no security-class reviewers,
// surfaces its error unchanged instead of validating the pairs against
// a silently-empty enrollment.
func TestValidateSupersedingPairs_FailsClosedOnUnusableManifest(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
		wantErr  string
	}{
		{
			name:     "undecodable manifest surfaces its decode error",
			manifest: "version: 2\nreviewers: []\n",
			wantErr:  "unsupported reviewer capabilities version: 2",
		},
		{
			name:     "manifest without security-class reviewers fails closed",
			manifest: "version: 1\nreviewers:\n  - agent: divisor-testing\n    capability: review\n    scopes:\n      - test-quality\n",
			wantErr:  "reviewer capabilities manifest declares no security-class reviewers",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateSupersedingPairs(ReviewMatrixSupersedingPairs(), []byte(tc.manifest))
			if err == nil {
				t.Fatalf("expected the manifest failure to surface, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q must name the manifest failure; want it to contain %q", err.Error(), tc.wantErr)
			}
		})
	}
}

// TestAgentNamePattern_MatchesEmbeddedSchema is the drift guard for the
// pattern single-sourcing (specs/038 FR-002/FR-020, T048): the Go copy
// in agentNamePattern must equal the embedded canonical schema's
// $defs.agentName.pattern byte-for-byte, so schema and Go cannot drift
// apart silently (TC-007).
func TestAgentNamePattern_MatchesEmbeddedSchema(t *testing.T) {
	schemaData, err := assetContent("uf/schemas/review-matrix/v3.schema.json")
	if err != nil {
		t.Fatalf("read embedded review matrix schema: %v", err)
	}

	// Decode only the $defs the assertion needs; the schema's own
	// validation stays with internal/schemas.
	var schema struct {
		Defs map[string]struct {
			Pattern string `json:"pattern"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(schemaData, &schema); err != nil {
		t.Fatalf("parse embedded review matrix schema: %v", err)
	}
	agentName, ok := schema.Defs["agentName"]
	if !ok {
		t.Fatalf("embedded schema carries no $defs.agentName")
	}
	if agentName.Pattern != agentNamePattern {
		t.Errorf("agentNamePattern = %q, want the embedded schema's $defs.agentName.pattern %q — the Go copy and the schema MUST NOT drift apart",
			agentNamePattern, agentName.Pattern)
	}
}

// TestSupersedersOf_LookupShape pins the lookup both consumers use
// (specs/038 FR-005/FR-011/FR-020, T048): the canonical pair yields
// its superseder, every other agent yields a non-nil empty slice, and
// mutating a returned slice never leaks into a later call.
func TestSupersedersOf_LookupShape(t *testing.T) {
	got := SupersedersOf("divisor-testing")
	if want := []string{"divisor-gaze-testing"}; !slices.Equal(got, want) {
		t.Fatalf("SupersedersOf(divisor-testing) = %v, want %v", got, want)
	}

	got[0] = "divisor-mutated"
	if again := SupersedersOf("divisor-testing"); again[0] != "divisor-gaze-testing" {
		t.Errorf("mutating a returned slice leaked into a later call: %v", again)
	}

	for _, agent := range []string{"divisor-architect", "divisor-gaze-testing", "divisor-retired", ""} {
		if superseding := SupersedersOf(agent); superseding == nil || len(superseding) != 0 {
			t.Errorf("SupersedersOf(%q) = %v, want a non-nil empty slice", agent, superseding)
		}
	}
}

// TestReviewMatrixSupersedingPairs_AccessorReturnsDefensiveCopy proves
// the canonical list is consumed via the accessor (specs/038 FR-020,
// T048): mutating a returned slice and calling again must yield the
// intact canonical pair, so callers can never reach the canonical list
// to mutate it.
func TestReviewMatrixSupersedingPairs_AccessorReturnsDefensiveCopy(t *testing.T) {
	pairs := ReviewMatrixSupersedingPairs()
	if len(pairs) == 0 {
		t.Fatalf("ReviewMatrixSupersedingPairs() is empty; the canonical list must carry the #1637 pair")
	}
	pairs[0] = SupersedingPair{Superseded: "divisor-mutated", Superseding: "divisor-mutated"}

	want := []SupersedingPair{{Superseded: "divisor-testing", Superseding: "divisor-gaze-testing"}}
	if fresh := ReviewMatrixSupersedingPairs(); !slices.Equal(fresh, want) {
		t.Errorf("mutating the returned slice changed the canonical list: %v", fresh)
	}
}
