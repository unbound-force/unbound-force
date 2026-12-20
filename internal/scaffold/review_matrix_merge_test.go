package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/unbound-force/unbound-force/internal/schemas"
)

// The tests in this file pin the pure merge machinery of specs/038:
// the engine (task T010: MergeReviewMatrix,
// FR-005/FR-006/FR-010/FR-020), the atomic write (task T010:
// writeReviewMatrixAtomically, FR-018), and the Result.Updated entry
// renderer with its applyReviewMatrixMerge caller (task T012:
// FR-007/FR-016/FR-020). They exercise that machinery directly — the
// scaffold.Run wiring is task T011 and its own tests — so every test
// here is green on delivery and stays green through the wiring. The
// shared matrix fixtures live in scaffold_test.go (same package); the
// ones below extend them for disabled and absent-mode shapes this
// file owns.

// matrixWithoutAdvisor is the smallest schema-valid v3 matrix (the
// root's required keys only). The v3 schema does not require advisor,
// so the matrix models a repository whose advisor block never existed.
// Per the T010 correction (data-model transition 2) the engine
// materializes the block when candidates qualify: every mode list is
// vacuously missing every shipped candidate, so the merge MUST create
// the advisor block with the qualifying reviewers rather than leave
// the user stranded (FR-005/FR-008).
const matrixWithoutAdvisor = `version: 3
profiles:
  lightweight: {}
  standard: {}
  heavy: {}
defaults:
  code: standard
  spec: standard
  triage: standard
  feedback: standard
`

// matrixWithoutAdvisorMerged is what a plain uf init must leave on disk
// for the matrixWithoutAdvisor seed (FR-005/FR-008, SC-006): the seed
// plus a materialized advisor block at the END of the top-level
// mapping, carrying all four modes in ReviewModes order (code, spec,
// triage, feedback), each listing the six shipped candidates in the
// engine's sorted order. Nothing else changes — the seed's profiles and
// defaults survive byte-identical ahead of the new block.
const matrixWithoutAdvisorMerged = `version: 3
profiles:
  lightweight: {}
  standard: {}
  heavy: {}
defaults:
  code: standard
  spec: standard
  triage: standard
  feedback: standard
advisor:
  code:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  spec:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  triage:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  feedback:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
`

// matrixMissingFeedbackMode is matrixMissingTesting with the feedback
// advisor block removed. The v3 schema's advisorModes declares the
// four mode properties but requires none of them, so the matrix stays
// schema-valid — and per the T010 correction the absent feedback list
// is materialized: every shipped candidate is vacuously missing from
// it, so the merge creates the key with the qualifying reviewers rather
// than leaving the user stranded (FR-005/FR-008). The three existing
// lists still miss divisor-testing, so this seed exercises in-place
// appends and materialization in one pass.
const matrixMissingFeedbackMode = `version: 3
profiles:
  lightweight: {}
  standard: {}
  heavy: {}
defaults:
  code: standard
  spec: standard
  triage: standard
  feedback: standard
always:
  divisor-adversary: heavy
  divisor-sre: lightweight
advisor:
  code:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
  spec:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
  triage:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
runs: {}
risk_augmentation:
  enabled: true
  agents:
    - divisor-adversary
    - divisor-architect
limits:
  max_personas: 16
  max_runs_per_persona: 3
  max_total_runs: 24
  max_parallel_runs: 4
  per_run_timeout_seconds: 1200
  max_reported_cost_usd: 25
`

// matrixMissingFeedbackModeMerged is what a plain uf init must leave on
// disk for the matrixMissingFeedbackMode seed (FR-005/FR-008, SC-006):
// the three existing lists gain their appended "    - divisor-testing"
// line, and a materialized feedback key — carrying all six qualifying
// candidates in the engine's sorted order — lands at the END of the
// advisor mapping. Nothing else changes.
const matrixMissingFeedbackModeMerged = `version: 3
profiles:
  lightweight: {}
  standard: {}
  heavy: {}
defaults:
  code: standard
  spec: standard
  triage: standard
  feedback: standard
always:
  divisor-adversary: heavy
  divisor-sre: lightweight
advisor:
  code:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  spec:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  triage:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  feedback:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
runs: {}
risk_augmentation:
  enabled: true
  agents:
    - divisor-adversary
    - divisor-architect
limits:
  max_personas: 16
  max_runs_per_persona: 3
  max_total_runs: 24
  max_parallel_runs: 4
  per_run_timeout_seconds: 1200
  max_reported_cost_usd: 25
`

// matrixMissingSpecMode is a valid v3 review matrix whose advisor block
// omits the spec mode key while code, triage, and feedback each list
// all six shipped review-capable personas. The v3 schema's
// advisorModes requires none of the mode keys, so the matrix is
// schema-valid — and per the T010 correction it isolates
// materialization from in-place appends: the only merge work is the
// absent spec list, into which every shipped candidate is vacuously
// missing (FR-005/FR-008).
const matrixMissingSpecMode = `version: 3
profiles:
  lightweight: {}
  standard: {}
  heavy: {}
defaults:
  code: standard
  spec: standard
  triage: standard
  feedback: standard
always:
  divisor-adversary: heavy
  divisor-sre: lightweight
advisor:
  code:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  triage:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  feedback:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
runs: {}
risk_augmentation:
  enabled: true
  agents:
    - divisor-adversary
    - divisor-architect
limits:
  max_personas: 16
  max_runs_per_persona: 3
  max_total_runs: 24
  max_parallel_runs: 4
  per_run_timeout_seconds: 1200
  max_reported_cost_usd: 25
`

// matrixMissingSpecModeMerged is what a plain uf init must leave on
// disk for the matrixMissingSpecMode seed (FR-005/FR-008, SC-006): the
// seed plus a materialized spec key — carrying all six qualifying
// candidates in the engine's sorted order — at the END of the advisor
// mapping, after the three existing (untouched, already-complete)
// lists. Nothing else changes.
const matrixMissingSpecModeMerged = `version: 3
profiles:
  lightweight: {}
  standard: {}
  heavy: {}
defaults:
  code: standard
  spec: standard
  triage: standard
  feedback: standard
always:
  divisor-adversary: heavy
  divisor-sre: lightweight
advisor:
  code:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  triage:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  feedback:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
  spec:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
runs: {}
risk_augmentation:
  enabled: true
  agents:
    - divisor-adversary
    - divisor-architect
limits:
  max_personas: 16
  max_runs_per_persona: 3
  max_total_runs: 24
  max_parallel_runs: 4
  per_run_timeout_seconds: 1200
  max_reported_cost_usd: 25
`

// shippedMergeCandidates lists the six shipped review-capable personas
// of the embedded reviewer-capabilities manifest in the engine's sorted
// candidate order (FR-010). The materialization tests use it to build
// expected Added/SkippedDisabled maps and to pin the sorted order of
// materialized lists. It is never mutated.
var shippedMergeCandidates = []string{
	"divisor-adversary",
	"divisor-architect",
	"divisor-curator",
	"divisor-guard",
	"divisor-sre",
	"divisor-testing",
}

// assertEmptyMergeMaps fails the test when any of the three reporting
// maps carries an entry. The maps are per-outcome, so naming the
// offender in the message beats a bare length check (TC-009).
func assertEmptyMergeMaps(t *testing.T, result *ReviewMatrixMergeResult) {
	t.Helper()
	for name, m := range map[string]map[string][]string{
		"Added":             result.Added,
		"SkippedDisabled":   result.SkippedDisabled,
		"SkippedSuperseded": result.SkippedSuperseded,
	} {
		if len(m) != 0 {
			t.Errorf("%s = %v, want empty (nothing was added or suppressed)", name, m)
		}
	}
}

// wantReportForAllCandidates builds the expected reporting map that
// carries every shipped merge candidate with the given mode list — the
// shape a fully-materialized mode (or a fully-suppressed one) produces.
// Each entry gets a fresh copy of modes so the result never shares
// backing storage with the caller's slice.
func wantReportForAllCandidates(modes ...string) map[string][]string {
	want := make(map[string][]string, len(shippedMergeCandidates))
	for _, candidate := range shippedMergeCandidates {
		want[candidate] = slices.Clone(modes)
	}
	return want
}

// assertMergedMatrixValid fails the test when merged bytes fail the
// same validation gate the merge itself runs (schemas.ValidateReviewMatrix
// over the embedded v3 schema plus shipped-enrollment pass): a
// materialized advisor block that broke the schema would strand the
// next uf init exactly like an invalid hand edit, so round-trip
// validity is part of the materialization contract.
func assertMergedMatrixValid(t *testing.T, merged []byte) {
	t.Helper()
	schemaData, err := assetContent(reviewMatrixSchemaAsset)
	if err != nil {
		t.Fatalf("read embedded review matrix schema: %v", err)
	}
	capabilitiesData, err := assetContent(reviewerCapabilitiesAsset)
	if err != nil {
		t.Fatalf("read embedded reviewer capabilities: %v", err)
	}
	if err := schemas.ValidateReviewMatrix(schemaData, merged, capabilitiesData); err != nil {
		t.Errorf("merged matrix must re-validate against the v3 schema: %v\n%s", err, merged)
	}
}

// assertMergeIdempotent fails the test when merging merged again is not
// a byte-identical no-op. A materialized block must re-parse as a
// normal listing — same placement, same style — so
// merge(merge(x)) == merge(x) is the placement contract's proof.
func assertMergeIdempotent(t *testing.T, merged []byte) {
	t.Helper()
	second, err := MergeReviewMatrix(merged)
	if err != nil {
		t.Fatalf("MergeReviewMatrix over its own output must succeed: %v", err)
	}
	if second.Changed {
		t.Errorf("second merge Changed = true, want false (merge(merge(x)) == merge(x))")
	}
	if !bytes.Equal(second.Merged, merged) {
		t.Errorf("second merge must leave the merged bytes untouched:\ngot:\n%s\nwant:\n%s", second.Merged, merged)
	}
	assertEmptyMergeMaps(t, second)
}

// TestMergeReviewMatrix_CompleteMatricesRoundTripUnchanged pins the
// no-op half of the merge engine (specs/038 FR-005/FR-006, US1
// acceptance scenario 2, task T010): a matrix that already lists every
// shipped reviewer in every mode MUST round-trip with zero change —
// Changed false, Merged byte-identical to the input, and all three
// reporting maps empty. matrixMissingTestingMerged is what the
// adoption test below produces, so this case doubles as the
// idempotence pin: merge(merge(x)) == merge(x). matrixPost1637Shape is
// this repository's own deployed-matrix shape — six shipped reviewers
// plus three project-local enrollments per mode — where a listed
// superseder would suppress divisor-testing besides; it MUST survive a
// merge byte-identical (US1 acceptance scenario 4). The byte-identity
// assertion also carries the yaml.v3 fixed-point verification the
// task's byte-stability requirement demands: the zero-append path
// returns the input bytes untouched, and the appended path that
// relies on the Node round-trip is pinned byte-exactly by the
// adoption and superseding tests below.
func TestMergeReviewMatrix_CompleteMatricesRoundTripUnchanged(t *testing.T) {
	cases := []struct {
		name   string
		matrix string
	}{
		{name: "already-merged matrix", matrix: matrixMissingTestingMerged},
		{name: "post-#1637 shape", matrix: matrixPost1637Shape},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := MergeReviewMatrix([]byte(tc.matrix))
			if err != nil {
				t.Fatalf("MergeReviewMatrix over a complete matrix must succeed: %v", err)
			}
			if result.Changed {
				t.Errorf("Changed = true, want false (every shipped reviewer is already listed)")
			}
			if !bytes.Equal(result.Merged, []byte(tc.matrix)) {
				t.Errorf("a no-op merge must return the input bytes unchanged:\ngot:\n%s\nwant (byte-identical input):\n%s",
					result.Merged, tc.matrix)
			}
			assertEmptyMergeMaps(t, result)
		})
	}
}

// TestMergeReviewMatrix_AdoptsMissingReviewerInEveryMode pins the
// adoption half of the merge engine (specs/038 FR-005/FR-006/FR-010,
// US1 acceptance scenario 1, task T010): a matrix whose advisor lists
// omit divisor-testing from every mode gains exactly one
// "    - divisor-testing" line per mode — appended at the end of each
// mode's list — and nothing else. The byte comparison against
// matrixMissingTestingMerged is the strongest possible assertion
// (SC-006: a byte-level comparison excluding only the inserted advisor
// lines): every other byte — profiles, defaults, always, runs,
// risk_augmentation, limits — must come from the yaml.v3 Node
// round-trip, so passing this proves the round-trip is a fixed point
// on canonical-style files. Added MUST report the reviewer with all
// four modes in ReviewModes order.
func TestMergeReviewMatrix_AdoptsMissingReviewerInEveryMode(t *testing.T) {
	result, err := MergeReviewMatrix([]byte(matrixMissingTesting))
	if err != nil {
		t.Fatalf("MergeReviewMatrix over a valid matrix must succeed: %v", err)
	}

	if !result.Changed {
		t.Fatalf("Changed = false, want true (divisor-testing is missing from every mode)")
	}
	if !bytes.Equal(result.Merged, []byte(matrixMissingTestingMerged)) {
		t.Errorf("merged matrix must differ from the seed only by the four appended divisor-testing advisor lines:\ngot:\n%s\nwant:\n%s",
			result.Merged, matrixMissingTestingMerged)
	}

	wantAdded := map[string][]string{
		"divisor-testing": {"code", "spec", "triage", "feedback"},
	}
	if !reflect.DeepEqual(result.Added, wantAdded) {
		t.Errorf("Added = %v, want %v (one entry, modes in ReviewModes order)",
			result.Added, wantAdded)
	}
	if len(result.SkippedDisabled) != 0 {
		t.Errorf("SkippedDisabled = %v, want empty (the seed carries no disabled key)", result.SkippedDisabled)
	}
	if len(result.SkippedSuperseded) != 0 {
		t.Errorf("SkippedSuperseded = %v, want empty (the seed lists no superseder)", result.SkippedSuperseded)
	}

	// The superseder itself is repo-locally enrolled, never a shipped
	// merge candidate (FR-010/FR-020): the pair names
	// divisor-gaze-testing, and the merge MUST NOT add it anywhere.
	if added := strings.Count(string(result.Merged), "divisor-gaze-testing"); added != 0 {
		t.Errorf("merged matrix carries %d divisor-gaze-testing entries, want 0 (the superseder is never a merge candidate):\n%s",
			added, result.Merged)
	}
}

// TestMergeReviewMatrix_PreservesCommentsAndCustomValues pins the
// preservation half of the merge engine (specs/038 FR-006, SC-006, US1
// edge case "How does init preserve user intent...", task T010): a
// matrix carrying inline "# keep me" comments, custom profile pins,
// custom always/runs/limits content, and a custom persona MUST keep
// every one of them and change only by the appended advisor lines.
// The primary assertion is byte-level (SC-006): stripping the appended
// advisor lines from the merged output MUST reproduce the seed
// byte-for-byte. The line-level comment checks and the decoded-value
// checks give precise failure messages when that byte assertion
// regresses.
func TestMergeReviewMatrix_PreservesCommentsAndCustomValues(t *testing.T) {
	result, err := MergeReviewMatrix([]byte(matrixCustomAnnotated))
	if err != nil {
		t.Fatalf("MergeReviewMatrix over an annotated matrix must succeed: %v", err)
	}
	if !result.Changed {
		t.Fatalf("Changed = false, want true (divisor-testing is missing from every mode)")
	}

	// SC-006 byte-level preservation: everything except the appended
	// advisor lines survives byte-identical.
	stripped := strings.ReplaceAll(string(result.Merged), "    - divisor-testing\n", "")
	if stripped != matrixCustomAnnotated {
		t.Errorf("merged matrix minus the appended advisor lines must equal the seed byte-for-byte:\ngot (stripped):\n%s\nwant:\n%s",
			stripped, matrixCustomAnnotated)
	}

	t.Run("inline comments survive on their anchored lines", func(t *testing.T) {
		assertMergedLineCarriesComment(t, result.Merged, "- divisor-adversary", "# keep me")
		assertMergedLineCarriesComment(t, result.Merged, "lightweight: {}", "# keep me")
		assertMergedLineCarriesComment(t, result.Merged, "max_personas: 12", "# keep me")
	})

	parsed := parsePreservationMatrix(t, result.Merged)

	t.Run("every seeded value outside advisor survives", func(t *testing.T) {
		if parsed.Version != 3 {
			t.Errorf("version = %d, want 3 (the merge never rewrites the schema version)", parsed.Version)
		}
		wantHeavy := map[string]string{
			"model":   "custom-org/heavy-reasoner",
			"variant": "reasoning",
		}
		if !reflect.DeepEqual(parsed.Profiles["heavy"], wantHeavy) {
			t.Errorf("profiles[heavy] = %v, want %v (the custom model pin must survive)",
				parsed.Profiles["heavy"], wantHeavy)
		}
		wantAlways := map[string]string{
			"divisor-adversary":     "heavy",
			"divisor-guard":         "lightweight",
			"divisor-sre":           "lightweight",
			"divisor-myteam-custom": "standard",
		}
		if !reflect.DeepEqual(parsed.Always, wantAlways) {
			t.Errorf("always = %v, want %v (custom persona pins and non-template shipped pins must survive)",
				parsed.Always, wantAlways)
		}
		wantRuns := map[string]map[string][]map[string]string{
			"code": {
				"divisor-myteam-custom": {{"profile": "heavy"}},
				"divisor-adversary":     {{"model": "custom-org/heavy-reasoner", "variant": "reasoning"}},
			},
		}
		if !reflect.DeepEqual(parsed.Runs, wantRuns) {
			t.Errorf("runs = %v, want %v (explicit code-mode runs in both run shapes must survive)",
				parsed.Runs, wantRuns)
		}
		wantLimits := map[string]int{
			"max_personas":            12,
			"max_runs_per_persona":    2,
			"max_total_runs":          18,
			"max_parallel_runs":       2,
			"per_run_timeout_seconds": 900,
			"max_reported_cost_usd":   10,
		}
		if !reflect.DeepEqual(parsed.Limits, wantLimits) {
			t.Errorf("limits = %v, want %v (custom limit values must survive)", parsed.Limits, wantLimits)
		}
		if parsed.Disabled != nil {
			t.Errorf("merge introduced a disabled key %v; the seed carries none and FR-006 appends only advisor entries",
				parsed.Disabled)
		}
	})

	t.Run("advisor lists gain exactly divisor-testing in every mode", func(t *testing.T) {
		modes := []string{"code", "spec", "triage", "feedback"}
		if len(parsed.Advisor) != len(modes) {
			t.Errorf("advisor has %d modes, want %d (%v): %v",
				len(parsed.Advisor), len(modes), modes, parsed.Advisor)
		}
		for _, mode := range modes {
			if !slices.Contains(parsed.Advisor[mode], "divisor-testing") {
				t.Errorf("advisor[%s] = %v, want divisor-testing appended", mode, parsed.Advisor[mode])
			}
			// The commented first entry of the code list is the anchor
			// the comment check above pins; here the seeded reviewers
			// must all still be present.
			for _, seeded := range []string{
				"divisor-adversary", "divisor-architect", "divisor-curator",
				"divisor-guard", "divisor-sre",
			} {
				if !slices.Contains(parsed.Advisor[mode], seeded) {
					t.Errorf("advisor[%s] lost %q in the merge: %v", mode, seeded, parsed.Advisor[mode])
				}
			}
		}
		if appends := strings.Count(string(result.Merged), "- divisor-testing\n"); appends != len(modes) {
			t.Errorf("merged matrix carries %d divisor-testing advisor lines, want exactly %d (one append per mode, nothing else)",
				appends, len(modes))
		}
	})
}

// TestMergeReviewMatrix_HonorsSupersedingPairs pins the superseding-pair
// behavior of the merge engine (specs/038 FR-020, US1 acceptance
// scenario 4, task T010/T049): a matrix listing the superseder
// divisor-gaze-testing in code and spec MUST NOT gain divisor-testing
// there, MUST still adopt it in triage and feedback, and MUST report
// both outcomes — Added names the adopting modes, SkippedSuperseded
// names the suppressed ones. The byte comparison against
// matrixGazeTestingInCodeSpecMerged (the committed expectation: the
// seed plus exactly the two triage/feedback appends, per the T050
// fixture self-check) proves the superseder-listed lists stay
// byte-stable.
func TestMergeReviewMatrix_HonorsSupersedingPairs(t *testing.T) {
	result, err := MergeReviewMatrix([]byte(matrixGazeTestingInCodeSpec))
	if err != nil {
		t.Fatalf("MergeReviewMatrix over a superseder-listing matrix must succeed: %v", err)
	}

	if !result.Changed {
		t.Fatalf("Changed = false, want true (divisor-testing is adoptable in triage and feedback)")
	}
	if !bytes.Equal(result.Merged, []byte(matrixGazeTestingInCodeSpecMerged)) {
		t.Errorf("merged matrix must add divisor-testing to triage and feedback only — the superseder-listed code and spec lists must stay byte-stable:\ngot:\n%s\nwant:\n%s",
			result.Merged, matrixGazeTestingInCodeSpecMerged)
	}

	wantAdded := map[string][]string{
		"divisor-testing": {"triage", "feedback"},
	}
	if !reflect.DeepEqual(result.Added, wantAdded) {
		t.Errorf("Added = %v, want %v (adoption only in the modes without the superseder)",
			result.Added, wantAdded)
	}
	wantSkipped := map[string][]string{
		"divisor-testing": {"code", "spec"},
	}
	if !reflect.DeepEqual(result.SkippedSuperseded, wantSkipped) {
		t.Errorf("SkippedSuperseded = %v, want %v (the superseder-listed modes are observable skips)",
			result.SkippedSuperseded, wantSkipped)
	}
	if len(result.SkippedDisabled) != 0 {
		t.Errorf("SkippedDisabled = %v, want empty (the seed carries no disabled key)", result.SkippedDisabled)
	}

	// The superseder is never a merge candidate (FR-010/FR-020): it
	// stays exactly where the user listed it — code and spec — and is
	// never added to triage or feedback.
	if listed := strings.Count(string(result.Merged), "divisor-gaze-testing"); listed != 2 {
		t.Errorf("merged matrix carries %d divisor-gaze-testing entries, want exactly 2 (the user's code and spec listings, untouched):\n%s",
			listed, result.Merged)
	}
}

// TestMergeReviewMatrix_RespectsDisabledEntries pins the disabled
// half of the merge engine's FR-005 condition 2 (specs/038 FR-001,
// US2 acceptance scenarios 1-3 precede the opt-out story, task T010
// builds the engine, T022 wires it): a missing-but-disabled reviewer
// is never re-added and the suppression is observable in
// SkippedDisabled, in both the flat (all modes) and per-mode shapes.
// An already-listed reviewer that also carries a disabled entry is
// not reported at all — the present check short-circuits every
// outcome (FR-005 condition 1).
func TestMergeReviewMatrix_RespectsDisabledEntries(t *testing.T) {
	t.Run("flat disabled suppresses every mode", func(t *testing.T) {
		seed := matrixMissingTesting + "disabled: [divisor-testing]\n"
		result, err := MergeReviewMatrix([]byte(seed))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over a flat-disabled matrix must succeed: %v", err)
		}
		if result.Changed {
			t.Errorf("Changed = true, want false (a disabled reviewer is never re-added)")
		}
		if !bytes.Equal(result.Merged, []byte(seed)) {
			t.Errorf("a fully-disabled merge must return the input bytes unchanged:\ngot:\n%s\nwant:\n%s",
				result.Merged, seed)
		}
		wantSkipped := map[string][]string{
			"divisor-testing": {"code", "spec", "triage", "feedback"},
		}
		if !reflect.DeepEqual(result.SkippedDisabled, wantSkipped) {
			t.Errorf("SkippedDisabled = %v, want %v (the flat form suppresses all four modes)",
				result.SkippedDisabled, wantSkipped)
		}
		if len(result.Added) != 0 {
			t.Errorf("Added = %v, want empty", result.Added)
		}
		if len(result.SkippedSuperseded) != 0 {
			t.Errorf("SkippedSuperseded = %v, want empty (no superseder is listed)", result.SkippedSuperseded)
		}
	})

	t.Run("per-mode disabled suppresses only that mode", func(t *testing.T) {
		seed := matrixMissingTesting + "disabled:\n  code:\n    - divisor-testing\n"
		result, err := MergeReviewMatrix([]byte(seed))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over a per-mode-disabled matrix must succeed: %v", err)
		}
		if !result.Changed {
			t.Fatalf("Changed = false, want true (divisor-testing is adoptable outside code mode)")
		}
		wantAdded := map[string][]string{
			"divisor-testing": {"spec", "triage", "feedback"},
		}
		if !reflect.DeepEqual(result.Added, wantAdded) {
			t.Errorf("Added = %v, want %v (adoption in every mode the opt-out does not cover)",
				result.Added, wantAdded)
		}
		wantSkipped := map[string][]string{
			"divisor-testing": {"code"},
		}
		if !reflect.DeepEqual(result.SkippedDisabled, wantSkipped) {
			t.Errorf("SkippedDisabled = %v, want %v (the per-mode form suppresses only code)",
				result.SkippedDisabled, wantSkipped)
		}
		parsed := parsePreservationMatrix(t, result.Merged)
		if slices.Contains(parsed.Advisor["code"], "divisor-testing") {
			t.Errorf("advisor[code] = %v, want no divisor-testing (disabled for code mode)", parsed.Advisor["code"])
		}
		for _, mode := range []string{"spec", "triage", "feedback"} {
			if !slices.Contains(parsed.Advisor[mode], "divisor-testing") {
				t.Errorf("advisor[%s] = %v, want divisor-testing appended (not disabled there)", mode, parsed.Advisor[mode])
			}
		}
	})

	t.Run("already listed reviewer is not reported as skipped", func(t *testing.T) {
		// matrixMissingTestingMerged lists divisor-testing everywhere;
		// a disabled entry for an already-listed reviewer suppresses
		// dispatch (US2) but has no merge-time effect to report.
		seed := matrixMissingTestingMerged + "disabled: [divisor-testing]\n"
		result, err := MergeReviewMatrix([]byte(seed))
		if err != nil {
			t.Fatalf("MergeReviewMatrix must succeed: %v", err)
		}
		if result.Changed {
			t.Errorf("Changed = true, want false (the reviewer is already listed everywhere)")
		}
		if !bytes.Equal(result.Merged, []byte(seed)) {
			t.Errorf("a no-op merge must return the input bytes unchanged:\ngot:\n%s\nwant:\n%s", result.Merged, seed)
		}
		assertEmptyMergeMaps(t, result)
	})
}

// TestMergeReviewMatrix_RejectsInvalidMatrixFailClosed pins the
// fail-closed validation gate of the merge engine (specs/038 FR-002,
// SC-004, US2 acceptance scenario 4, task T010): a matrix whose
// disabled entries fail schema or enrollment validation MUST be
// rejected before any merge work, with an error naming the offending
// entry, a nil result (no merged bytes, no partial output), and no
// panic. The engine's own gate is what the Run wiring (T011) will
// lean on; internal/schemas' suite pins the validator itself.
func TestMergeReviewMatrix_RejectsInvalidMatrixFailClosed(t *testing.T) {
	t.Run("unknown disabled agent names the entry", func(t *testing.T) {
		seed := matrixMissingTesting + "disabled: [divisor-retired]\n"
		result, err := MergeReviewMatrix([]byte(seed))
		if err == nil {
			t.Fatalf("want a validation error for an unknown disabled agent, got result %+v", result)
		}
		if result != nil {
			t.Errorf("result = %+v, want nil (validation failure produces no merged bytes)", result)
		}
		for _, want := range []string{"validate review matrix", "divisor-retired"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q must name %q", err, want)
			}
		}
	})

	t.Run("wrong-typed disabled value fails closed", func(t *testing.T) {
		// code's disabled value must be an agent list; a bare string
		// violates the schema's closed oneOf before any merge work.
		seed := matrixMissingTesting + "disabled:\n  code: divisor-testing\n"
		result, err := MergeReviewMatrix([]byte(seed))
		if err == nil {
			t.Fatalf("want a validation error for a wrong-typed disabled value, got result %+v", result)
		}
		if result != nil {
			t.Errorf("result = %+v, want nil (validation failure produces no merged bytes)", result)
		}
	})
}

// TestMergeReviewMatrix_MaterializesAbsentSpecMode pins the absent-mode
// materialization half of the merge engine (specs/038 FR-005/FR-008,
// data-model transition 2, task T010 correction): a schema-valid matrix
// whose advisor block carries code, triage, and feedback — each
// complete with all six shipped reviewers — but no spec key MUST gain a
// materialized spec list at the END of the advisor mapping carrying
// exactly the qualifying reviewers, in the engine's sorted candidate
// order, while every other byte stays stable (SC-006). The byte
// comparison against matrixMissingSpecModeMerged is the strongest
// assertion; re-validating the merged bytes proves the materialized
// block is a schema-valid state, and the idempotence check proves it
// re-parses as a normal listing.
func TestMergeReviewMatrix_MaterializesAbsentSpecMode(t *testing.T) {
	result, err := MergeReviewMatrix([]byte(matrixMissingSpecMode))
	if err != nil {
		t.Fatalf("MergeReviewMatrix over a spec-less matrix must succeed: %v", err)
	}

	if !result.Changed {
		t.Fatalf("Changed = false, want true (every candidate is vacuously missing from the absent spec list)")
	}
	if !bytes.Equal(result.Merged, []byte(matrixMissingSpecModeMerged)) {
		t.Errorf("merged matrix must differ from the seed only by the materialized spec block at the end of the advisor mapping:\ngot:\n%s\nwant:\n%s",
			result.Merged, matrixMissingSpecModeMerged)
	}

	// Added names every qualifying candidate with exactly [spec]; the
	// three existing modes were complete, so no candidate is reported
	// for them.
	wantAdded := wantReportForAllCandidates("spec")
	if !reflect.DeepEqual(result.Added, wantAdded) {
		t.Errorf("Added = %v, want %v (six candidates, spec only)", result.Added, wantAdded)
	}
	if len(result.SkippedDisabled) != 0 {
		t.Errorf("SkippedDisabled = %v, want empty (the seed carries no disabled key)", result.SkippedDisabled)
	}
	if len(result.SkippedSuperseded) != 0 {
		t.Errorf("SkippedSuperseded = %v, want empty (an absent list cannot carry a superseder)", result.SkippedSuperseded)
	}

	// The materialized list carries the qualifying reviewers in the
	// engine's deterministic sorted order.
	parsed := parsePreservationMatrix(t, result.Merged)
	if !slices.Equal(parsed.Advisor["spec"], shippedMergeCandidates) {
		t.Errorf("advisor[spec] = %v, want %v (sorted candidate order)", parsed.Advisor["spec"], shippedMergeCandidates)
	}

	assertMergedMatrixValid(t, result.Merged)
	assertMergeIdempotent(t, result.Merged)
}

// TestMergeReviewMatrix_MaterializesMissingAdvisorBlock pins the
// whole-block materialization half of the merge engine (specs/038
// FR-005/FR-008, data-model transition 2, task T010 correction): the
// smallest schema-valid v3 matrix — no advisor block at all, a state
// the v3 schema permits — MUST gain a materialized advisor block at the
// END of the top-level mapping carrying all four modes in ReviewModes
// order, each with the qualifying reviewers in sorted candidate order.
// The converse subtest pins the zero-append no-op contract for the same
// shape: with no qualifying candidate anywhere, no block is created and
// the input bytes come back untouched.
func TestMergeReviewMatrix_MaterializesMissingAdvisorBlock(t *testing.T) {
	t.Run("advisor materialized with all four modes", func(t *testing.T) {
		result, err := MergeReviewMatrix([]byte(matrixWithoutAdvisor))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over an advisor-less matrix must succeed: %v", err)
		}
		if !result.Changed {
			t.Fatalf("Changed = false, want true (every mode list is vacuously missing every candidate)")
		}
		if !bytes.Equal(result.Merged, []byte(matrixWithoutAdvisorMerged)) {
			t.Errorf("merged matrix must be the seed plus a materialized advisor block at the end of the top-level mapping:\ngot:\n%s\nwant:\n%s",
				result.Merged, matrixWithoutAdvisorMerged)
		}

		// All 24 qualifying (candidate, mode) pairs are reported, each
		// mode list in ReviewModes order.
		wantAdded := wantReportForAllCandidates("code", "spec", "triage", "feedback")
		if !reflect.DeepEqual(result.Added, wantAdded) {
			t.Errorf("Added = %v, want %v (every candidate in every mode)", result.Added, wantAdded)
		}
		if len(result.SkippedDisabled) != 0 {
			t.Errorf("SkippedDisabled = %v, want empty (the seed carries no disabled key)", result.SkippedDisabled)
		}
		if len(result.SkippedSuperseded) != 0 {
			t.Errorf("SkippedSuperseded = %v, want empty (an absent list cannot carry a superseder)", result.SkippedSuperseded)
		}

		// All four modes materialize, in ReviewModes order, each with
		// the sorted candidate list.
		parsed := parsePreservationMatrix(t, result.Merged)
		if len(parsed.Advisor) != 4 {
			t.Errorf("advisor has %d modes, want 4 (one key per ReviewModes entry): %v", len(parsed.Advisor), parsed.Advisor)
		}
		for _, mode := range ReviewModes() {
			if !slices.Equal(parsed.Advisor[mode], shippedMergeCandidates) {
				t.Errorf("advisor[%s] = %v, want %v (sorted candidate order)", mode, parsed.Advisor[mode], shippedMergeCandidates)
			}
		}

		assertMergedMatrixValid(t, result.Merged)
		assertMergeIdempotent(t, result.Merged)
	})

	t.Run("no qualifying candidate keeps the matrix byte-identical", func(t *testing.T) {
		// Every shipped candidate disabled for every mode (flat form):
		// no mode qualifies, so no advisor block is materialized and
		// the zero-append no-op contract returns the input untouched
		// while the suppressions stay observable.
		seed := matrixWithoutAdvisor + `disabled:
  - divisor-adversary
  - divisor-architect
  - divisor-curator
  - divisor-guard
  - divisor-sre
  - divisor-testing
`
		result, err := MergeReviewMatrix([]byte(seed))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over an advisor-less all-disabled matrix must succeed: %v", err)
		}
		if result.Changed {
			t.Errorf("Changed = true, want false (every candidate is disabled for every mode)")
		}
		if !bytes.Equal(result.Merged, []byte(seed)) {
			t.Errorf("a zero-append merge must return the input bytes unchanged — no advisor block materialized:\ngot:\n%s\nwant:\n%s",
				result.Merged, seed)
		}
		if len(result.Added) != 0 {
			t.Errorf("Added = %v, want empty (no candidate qualified anywhere)", result.Added)
		}
		wantSkipped := wantReportForAllCandidates("code", "spec", "triage", "feedback")
		if !reflect.DeepEqual(result.SkippedDisabled, wantSkipped) {
			t.Errorf("SkippedDisabled = %v, want %v (the flat form suppresses every candidate in every mode)",
				result.SkippedDisabled, wantSkipped)
		}
		if len(result.SkippedSuperseded) != 0 {
			t.Errorf("SkippedSuperseded = %v, want empty (an absent list cannot carry a superseder)", result.SkippedSuperseded)
		}
	})
}

// TestMergeReviewMatrix_AppendsAndMaterializesInOnePass pins the
// mixed-shape merge (specs/038 FR-005/FR-008, task T010 correction): a
// matrix whose advisor lists three modes — each missing divisor-testing
// — and carries no feedback key MUST append divisor-testing to the
// three existing lists AND materialize feedback with all six qualifying
// candidates in one pass. The byte comparison against
// matrixMissingFeedbackModeMerged pins both halves at once: the three
// appended lines land at each list's end and the new key at the advisor
// mapping's end, exactly where the engine's placement rules put them.
func TestMergeReviewMatrix_AppendsAndMaterializesInOnePass(t *testing.T) {
	result, err := MergeReviewMatrix([]byte(matrixMissingFeedbackMode))
	if err != nil {
		t.Fatalf("MergeReviewMatrix over a three-mode matrix must succeed: %v", err)
	}
	if !result.Changed {
		t.Fatalf("Changed = false, want true (divisor-testing is missing from three modes and every candidate from the fourth)")
	}
	if !bytes.Equal(result.Merged, []byte(matrixMissingFeedbackModeMerged)) {
		t.Errorf("merged matrix must differ from the seed only by the three appended divisor-testing lines and the materialized feedback block:\ngot:\n%s\nwant:\n%s",
			result.Merged, matrixMissingFeedbackModeMerged)
	}

	wantAdded := map[string][]string{
		"divisor-adversary": {"feedback"},
		"divisor-architect": {"feedback"},
		"divisor-curator":   {"feedback"},
		"divisor-guard":     {"feedback"},
		"divisor-sre":       {"feedback"},
		"divisor-testing":   {"code", "spec", "triage", "feedback"},
	}
	if !reflect.DeepEqual(result.Added, wantAdded) {
		t.Errorf("Added = %v, want %v (divisor-testing everywhere; the other five only where the list was absent)",
			result.Added, wantAdded)
	}
	if len(result.SkippedDisabled) != 0 {
		t.Errorf("SkippedDisabled = %v, want empty (the seed carries no disabled key)", result.SkippedDisabled)
	}
	if len(result.SkippedSuperseded) != 0 {
		t.Errorf("SkippedSuperseded = %v, want empty", result.SkippedSuperseded)
	}

	assertMergedMatrixValid(t, result.Merged)
	assertMergeIdempotent(t, result.Merged)
}

// TestMergeReviewMatrix_AbsentModeAllDisabledStaysNoOp pins the
// zero-append half of absent-mode materialization (specs/038 FR-005
// condition 2, task T010 correction): a matrix missing the spec mode
// key whose per-mode disabled opt-out covers every shipped candidate
// for spec gains no spec list — materialization happens only when a
// candidate qualifies — and with the other modes complete the merge
// appends nothing anywhere: Changed stays false, the input bytes come
// back untouched, and the suppression stays observable in
// SkippedDisabled. This is the loop-free counterpart of the doctor
// advice: a user who opts a whole mode out keeps the mode absent.
func TestMergeReviewMatrix_AbsentModeAllDisabledStaysNoOp(t *testing.T) {
	seed := matrixMissingSpecMode + `disabled:
  spec:
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
    - divisor-testing
`
	result, err := MergeReviewMatrix([]byte(seed))
	if err != nil {
		t.Fatalf("MergeReviewMatrix over a per-mode-disabled matrix must succeed: %v", err)
	}
	if result.Changed {
		t.Errorf("Changed = true, want false (every candidate is disabled for the absent mode; the other modes are complete)")
	}
	if !bytes.Equal(result.Merged, []byte(seed)) {
		t.Errorf("a zero-append merge must return the input bytes unchanged — no spec key materialized:\ngot:\n%s\nwant:\n%s",
			result.Merged, seed)
	}
	if len(result.Added) != 0 {
		t.Errorf("Added = %v, want empty (no candidate qualified for any mode)", result.Added)
	}
	wantSkipped := wantReportForAllCandidates("spec")
	if !reflect.DeepEqual(result.SkippedDisabled, wantSkipped) {
		t.Errorf("SkippedDisabled = %v, want %v (every candidate reports the spec pair even though nothing materialized)",
			result.SkippedDisabled, wantSkipped)
	}
	if len(result.SkippedSuperseded) != 0 {
		t.Errorf("SkippedSuperseded = %v, want empty (an absent list cannot carry a superseder)", result.SkippedSuperseded)
	}
}

// TestFormatReviewMatrixMergeEntry_RendersDeterministicClauseOrder
// pins the Result.Updated entry renderer (specs/038
// FR-007/FR-016/FR-020, task T012): the deployed path plus one
// parenthesized clause group — added clauses first (agents sorted,
// Unicode →), then skipped-superseded clauses, then skipped-disabled
// clauses (each skip group sorted, ASCII ->), "; "-joined, empty
// groups omitted. The pure-addition and addition-plus-superseded
// cases assert the exact strings the FR-005 and FR-020 integration
// tests pin; the disabled-skip and multi-agent cases pin the forms
// FR-016's Phase 4 reporting tests (T044) will build on, including
// the superseded-before-disabled group order.
func TestFormatReviewMatrixMergeEntry_RendersDeterministicClauseOrder(t *testing.T) {
	const rel = ".uf/review-matrix.yaml"
	cases := []struct {
		name string
		res  *ReviewMatrixMergeResult
		want string
	}{
		{
			name: "pure addition matches the FR-005 pinned entry",
			res: &ReviewMatrixMergeResult{
				Added: map[string][]string{
					"divisor-testing": {"code", "spec", "triage", "feedback"},
				},
			},
			want: rel + " (added divisor-testing → [code spec triage feedback])",
		},
		{
			name: "addition plus superseded skip matches the FR-020 pinned entry",
			res: &ReviewMatrixMergeResult{
				Added: map[string][]string{
					"divisor-testing": {"triage", "feedback"},
				},
				SkippedSuperseded: map[string][]string{
					"divisor-testing": {"code", "spec"},
				},
			},
			want: rel + " (added divisor-testing → [triage feedback]; skipped superseded: divisor-testing -> [code spec])",
		},
		{
			name: "addition plus disabled skip mirrors the FR-016 example form",
			res: &ReviewMatrixMergeResult{
				Added: map[string][]string{
					"divisor-testing": {"spec", "triage", "feedback"},
				},
				SkippedDisabled: map[string][]string{
					"divisor-testing": {"code"},
				},
			},
			want: rel + " (added divisor-testing → [spec triage feedback]; skipped disabled: divisor-testing -> [code])",
		},
		{
			name: "multi-agent entry orders added, superseded, then disabled clauses",
			res: &ReviewMatrixMergeResult{
				Added: map[string][]string{
					"divisor-testing": {"code", "spec", "triage", "feedback"},
					"divisor-sre":     {"code", "spec"},
				},
				SkippedSuperseded: map[string][]string{
					"divisor-testing": {"triage"},
				},
				SkippedDisabled: map[string][]string{
					"divisor-curator":   {"spec"},
					"divisor-adversary": {"code"},
				},
			},
			want: rel + " (added divisor-sre → [code spec]; added divisor-testing → [code spec triage feedback]" +
				"; skipped superseded: divisor-testing -> [triage]" +
				"; skipped disabled: divisor-adversary -> [code]; skipped disabled: divisor-curator -> [spec])",
		},
		{
			name: "reviewer suppressed everywhere it was a candidate reports only its skip clause",
			// Reachable Run shape: another reviewer's adoption makes the
			// merge changed, while this reviewer — suppressed in every
			// mode it was a candidate in — contributes no added clause,
			// only the observable skip (FR-020's pure-skip contract).
			res: &ReviewMatrixMergeResult{
				Added: map[string][]string{
					"divisor-sre": {"code"},
				},
				SkippedSuperseded: map[string][]string{
					"divisor-testing": {"code", "spec", "triage", "feedback"},
				},
			},
			want: rel + " (added divisor-sre → [code]; skipped superseded: divisor-testing -> [code spec triage feedback])",
		},
		{
			name: "skip-only result still renders its clause",
			// Formatter totality: the Run path always pairs a skip with
			// someone's added clause (a changed merge always appends at
			// least one reviewer), so this exact shape never reaches
			// Result.Updated — but the renderer stays total over its
			// input and never drops a suppression.
			res: &ReviewMatrixMergeResult{
				SkippedSuperseded: map[string][]string{
					"divisor-testing": {"code", "spec"},
				},
			},
			want: rel + " (skipped superseded: divisor-testing -> [code spec])",
		},
		{
			name: "empty result renders the empty string",
			res:  &ReviewMatrixMergeResult{},
			want: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatReviewMatrixMergeEntry(rel, tc.res); got != tc.want {
				t.Errorf("formatReviewMatrixMergeEntry(%q, %+v) = %q, want %q",
					rel, tc.res, got, tc.want)
			}
		})
	}
}

// TestApplyReviewMatrixMerge_ReportsFormattedEntryAndSkipsUnchanged
// pins the caller half of the T012 report contract (specs/038
// FR-007): a changed merge appends formatReviewMatrixMergeEntry's
// rendered entry — deployed path plus parenthesized merge detail —
// to Result.Updated and writes the merged bytes, while an unchanged
// merge never reaches the formatter at all: the matrix lands under
// Result.Skipped with its bytes untouched and no Result.Updated
// entry names it, so the formatter's empty-result return can never
// surface as a bare or malformed entry.
func TestApplyReviewMatrixMerge_ReportsFormattedEntryAndSkipsUnchanged(t *testing.T) {
	const rel = ".uf/review-matrix.yaml"

	t.Run("changed merge reports the formatted entry", func(t *testing.T) {
		dir := t.TempDir()
		outPath := filepath.Join(dir, "review-matrix.yaml")
		if err := os.WriteFile(outPath, []byte(matrixMissingTesting), 0o644); err != nil {
			t.Fatalf("seed review matrix: %v", err)
		}
		result := &Result{}
		if err := applyReviewMatrixMerge(outPath, rel, []byte(matrixMissingTesting), result); err != nil {
			t.Fatalf("applyReviewMatrixMerge over a missing-reviewer matrix must succeed: %v", err)
		}
		want := rel + " (added divisor-testing → [code spec triage feedback])"
		if !slices.Contains(result.Updated, want) {
			t.Errorf("Result.Updated = %+v, want the formatted entry %q", result.Updated, want)
		}
		if slices.Contains(result.Skipped, rel) {
			t.Errorf("a changed merge must not also report the matrix as skipped: %+v", result.Skipped)
		}
		got, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read review matrix after merge: %v", err)
		}
		if !bytes.Equal(got, []byte(matrixMissingTestingMerged)) {
			t.Errorf("merged bytes must adopt divisor-testing in every mode:\ngot:\n%s\nwant:\n%s",
				got, matrixMissingTestingMerged)
		}
	})

	t.Run("unchanged merge never calls the formatter", func(t *testing.T) {
		dir := t.TempDir()
		outPath := filepath.Join(dir, "review-matrix.yaml")
		if err := os.WriteFile(outPath, []byte(matrixMissingTestingMerged), 0o644); err != nil {
			t.Fatalf("seed review matrix: %v", err)
		}
		result := &Result{}
		if err := applyReviewMatrixMerge(outPath, rel, []byte(matrixMissingTestingMerged), result); err != nil {
			t.Fatalf("applyReviewMatrixMerge over a complete matrix must succeed: %v", err)
		}
		if len(result.Updated) != 0 {
			t.Errorf("an unchanged merge must leave Result.Updated empty, got %+v", result.Updated)
		}
		if !slices.Contains(result.Skipped, rel) {
			t.Errorf("an unchanged merge must report the matrix under Result.Skipped, got %+v", result.Skipped)
		}
		got, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read review matrix after merge: %v", err)
		}
		if !bytes.Equal(got, []byte(matrixMissingTestingMerged)) {
			t.Errorf("an unchanged merge must leave the bytes untouched:\ngot:\n%s\nwant:\n%s",
				got, matrixMissingTestingMerged)
		}
	})
}

// TestWriteReviewMatrixAtomically_ReplacesTargetAtomically pins the
// happy path of the atomic write helper (specs/038 FR-018, task T010):
// the target's content is fully replaced by the written bytes, the
// file carries 0o644 (SC-005), and no temp file is left behind in the
// target's directory.
func TestWriteReviewMatrixAtomically_ReplacesTargetAtomically(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "review-matrix.yaml")
	if err := os.WriteFile(target, []byte("stale-bytes"), 0o644); err != nil {
		t.Fatalf("seed target file: %v", err)
	}

	if err := writeReviewMatrixAtomically(target, []byte(matrixMissingTestingMerged)); err != nil {
		t.Fatalf("writeReviewMatrixAtomically must succeed over a writable target: %v", err)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target after write: %v", err)
	}
	if !bytes.Equal(got, []byte(matrixMissingTestingMerged)) {
		t.Errorf("target content = %q, want the written bytes", string(got))
	}

	info, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat target after write: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o644 {
		t.Errorf("target mode = %v, want 0o644 (SC-005)", perm)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read target directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "review-matrix.yaml" {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("target directory holds %v, want exactly [review-matrix.yaml] (no temp file left behind)", names)
	}
}

// TestWriteReviewMatrixAtomically_FailedWriteLeavesTargetByteIdentical
// pins the failure path of the atomic write helper (specs/038 FR-018,
// US1 acceptance scenario 3, task T010): when the temp file cannot be
// created — a read-only target directory — the helper returns an
// error naming the target path and the existing target stays
// byte-identical to its pre-write state. Permission-bit injection is
// skipped on Windows and under root, where the write this test must
// make fail would succeed (the T042 precedent).
func TestWriteReviewMatrixAtomically_FailedWriteLeavesTargetByteIdentical(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission-based failure injection is not reliable on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("permission-based failure injection does not work as root")
	}

	dir := t.TempDir()
	target := filepath.Join(dir, "review-matrix.yaml")
	seed := []byte(matrixPost1637Shape)
	if err := os.WriteFile(target, seed, 0o644); err != nil {
		t.Fatalf("seed target file: %v", err)
	}

	// 0o500 keeps the directory readable but not writable, so
	// CreateTemp inside it fails before anything can touch the
	// target. Restore write permission for t.TempDir's cleanup.
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod target directory read-only: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(dir, 0o755)
	})

	err := writeReviewMatrixAtomically(target, []byte("must-not-land"))
	if err == nil {
		t.Fatal("want an error when the temp file cannot be created, got nil")
	}
	if !strings.Contains(err.Error(), target) {
		t.Errorf("error %q must name the target path %q (FR-018)", err, target)
	}

	got, readErr := os.ReadFile(target)
	if readErr != nil {
		t.Fatalf("read target after failed write: %v", readErr)
	}
	if !bytes.Equal(got, seed) {
		t.Errorf("failed write must leave the target byte-identical:\ngot:\n%s\nwant (seeded bytes):\n%s",
			got, seed)
	}
}
