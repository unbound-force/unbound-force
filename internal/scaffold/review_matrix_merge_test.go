package scaffold

import (
	"bytes"
	"fmt"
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

// matrixQuotedAgents is matrixMissingTesting with one advisor entry per
// mode written in a non-plain scalar style (specs/038 FR-006 audit,
// task T013): the code list opens with a double-quoted entry and closes
// with a single-quoted one, and spec, triage, and feedback each carry
// one quoted entry of the other style. YAML quoting is syntax, not
// value: validation and the merge's membership check decode both forms
// to the same agent name, so the matrix stays schema-valid,
// divisor-testing remains a genuine candidate in all four modes, and
// the audit asks whether a merge that appends plain entries disturbs
// the quoting style of the entries already there.
var matrixQuotedAgents = func() string {
	seed := matrixMissingTesting
	seed = strings.Replace(seed,
		"  code:\n    - divisor-adversary\n",
		"  code:\n    - \"divisor-adversary\"\n", 1)
	seed = strings.Replace(seed,
		"    - divisor-guard\n    - divisor-sre\n  spec:",
		"    - divisor-guard\n    - 'divisor-sre'\n  spec:", 1)
	seed = strings.Replace(seed,
		"  spec:\n    - divisor-adversary\n    - divisor-architect\n",
		"  spec:\n    - divisor-adversary\n    - \"divisor-architect\"\n", 1)
	seed = strings.Replace(seed,
		"  triage:\n    - divisor-adversary\n    - divisor-architect\n    - divisor-curator\n",
		"  triage:\n    - divisor-adversary\n    - divisor-architect\n    - 'divisor-curator'\n", 1)
	seed = strings.Replace(seed,
		"  feedback:\n    - divisor-adversary\n    - divisor-architect\n    - divisor-curator\n    - divisor-guard\n",
		"  feedback:\n    - divisor-adversary\n    - divisor-architect\n    - divisor-curator\n    - \"divisor-guard\"\n", 1)
	return seed
}()

// matrixFlowStyle is a schema-valid v3 review matrix written in YAML
// flow style (specs/038 FR-006 audit, task T013): every mapping and
// every advisor list is flow. Validation decodes flow and block style
// identically, so the matrix passes the gate; the audit asks whether a
// merge that appends keeps the flow style or rewrites the file into
// block style. The advisor lists exercise three flow sub-shapes at
// once: a complete list missing only divisor-testing (code), a
// one-entry list (spec), an EMPTY flow list (triage), and a list that
// already carries divisor-testing ahead of four other missing shipped
// reviewers (feedback), so append order and presence both stay
// observable.
const matrixFlowStyle = `version: 3
profiles: {lightweight: {}, standard: {}, heavy: {}}
defaults: {code: standard, spec: standard, triage: standard, feedback: standard}
advisor: {code: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre], spec: [divisor-adversary], triage: [], feedback: [divisor-adversary, divisor-testing]}
`

// matrixFlowStyleMerged is what a plain uf init must leave on disk for
// the matrixFlowStyle seed (specs/038 FR-006/SC-006, task T013): the
// file stays flow style and the appends land INLINE inside the flow
// sequences — no new lines, no reformat to block style, no reordering
// of existing entries. Even the empty triage list stays flow after
// gaining all six candidates. SC-006's "inserted advisor lines"
// contract becomes "inserted advisor entries" here, and the byte
// comparison pins the exact expected flow rendering.
const matrixFlowStyleMerged = `version: 3
profiles: {lightweight: {}, standard: {}, heavy: {}}
defaults: {code: standard, spec: standard, triage: standard, feedback: standard}
advisor: {code: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing], spec: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing], triage: [divisor-adversary, divisor-architect, divisor-curator, divisor-guard, divisor-sre, divisor-testing], feedback: [divisor-adversary, divisor-testing, divisor-architect, divisor-curator, divisor-guard, divisor-sre]}
`

// matrixCommented is matrixMissingTesting plus the two comment shapes
// beyond inline comments (specs/038 FR-006 audit, task T013): a head
// comment above the mid-file advisor key and a foot comment after the
// final block. yaml.v3 rides both on the surrounding nodes
// (HeadComment/FootComment), so both must survive a merge that appends
// advisor lines around them.
var matrixCommented = func() string {
	seed := strings.Replace(matrixMissingTesting, "advisor:\n", "# reviewer pool for all modes\nadvisor:\n", 1)
	return seed + "# end of file comment\n"
}()

// matrixCRLFLineEndings is matrixMissingTesting with every line ending
// doubled to CRLF (specs/038 FR-006 audit, task T013): a non-canonical
// byte-level variant of the canonical seed. yaml.v3 parses CRLF as a
// line break, so the merge sees the same document; the encoder,
// however, emits LF — the CRLF audit test documents the normalization
// caveat and pins both the appending and the no-op paths.
var matrixCRLFLineEndings = strings.ReplaceAll(matrixMissingTesting, "\n", "\r\n")

// matrixAnchorSharedReviewers is matrixMissingTesting with the four
// advisor lists collapsed onto one anchored sequence (specs/038
// FR-006 audit, task T013): code carries the &reviewers anchor and
// spec/triage/feedback alias it. Validation resolves the aliases, so
// every mode decodes to the same five-entry list and the matrix passes
// the v3 schema; the merge's Node pass, however, sees one real
// sequence plus three AliasNodes. The audit asks three things of this
// shape: the round-trip must not corrupt or expand the shared
// structure, the anchored mode's append must propagate to every alias
// mode through the shared target, and the second-init fixed point must
// hold.
const matrixAnchorSharedReviewers = `version: 3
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
  code: &reviewers
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
  spec: *reviewers
  triage: *reviewers
  feedback: *reviewers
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

// matrixAnchorOutsideAdvisor anchors the shared reviewer list under
// risk_augmentation.agents and aliases every advisor mode to it
// (specs/038 FR-006 audit, task T013): the one schema-valid shape
// where NO advisor mode list is a real sequence node. Validation
// resolves the aliases (every mode decodes to the five-entry agent
// array), so the matrix passes the gate, but the merge's Node pass
// sees only AliasNodes and takes its documented preservation-first
// posture: the file is preserved verbatim and no mode is appended to
// or reported — see the mode-sequence guard in review_matrix_merge.go.
const matrixAnchorOutsideAdvisor = `version: 3
profiles:
  lightweight: {}
  standard: {}
  heavy: {}
defaults:
  code: standard
  spec: standard
  triage: standard
  feedback: standard
risk_augmentation:
  enabled: true
  agents: &agents
    - divisor-adversary
    - divisor-architect
    - divisor-curator
    - divisor-guard
    - divisor-sre
advisor:
  code: *agents
  spec: *agents
  triage: *agents
  feedback: *agents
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

// assertSecondMergeIsNoOp fails the test when merging merged again is
// not the byte-level fixed point merge(merge(x)) == merge(x) (task
// T013's audit item 7): the second pass MUST report Changed false and
// return the bytes untouched. Unlike assertMergeIdempotent it does NOT
// require empty reporting maps: a merged superseding-pair matrix
// legitimately re-reports its SkippedSuperseded skips on every pass
// (FR-020 observability) while staying byte-stable, and the Run path
// surfaces skip reports only on a changed merge anyway
// (applyReviewMatrixMerge), so the universal fixed point is
// byte-level, not report-level.
func assertSecondMergeIsNoOp(t *testing.T, merged []byte) {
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

// TestMergeReviewMatrix_AcceptsModelAtSuffix pins that a profile model
// with an "@" suffix, the form Vertex model ids take, passes validation
// and survives the merge.
func TestMergeReviewMatrix_AcceptsModelAtSuffix(t *testing.T) {
	const model = "google-vertex-anthropic/claude-opus-4-6@default"
	withModel := func(matrix string) string {
		return strings.Replace(matrix, "standard: {}", "standard:\n    model: "+model, 1)
	}

	result, err := MergeReviewMatrix([]byte(withModel(matrixWithoutAdvisor)))
	if err != nil {
		t.Fatalf("MergeReviewMatrix() rejected model %q: %v", model, err)
	}
	if got, want := string(result.Merged), withModel(matrixWithoutAdvisorMerged); got != want {
		t.Errorf("merged matrix = %q, want %q", got, want)
	}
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

// TestMergeReviewMatrix_QuotedEntriesKeepStyleAndCountAsPresent pins the
// quoted-scalar shape of the FR-006 preservation audit (specs/038
// FR-006/SC-006, task T013): YAML quoting on advisor entries is syntax,
// not value, so the merge's membership check must read a quoted
// "divisor-testing" as present (no duplicate append), and a merge that
// appends plain entries must leave every existing entry's quoting style
// byte-identical — double quotes stay double, single quotes stay
// single, and the appended line is plain.
func TestMergeReviewMatrix_QuotedEntriesKeepStyleAndCountAsPresent(t *testing.T) {
	t.Run("quoted entries keep their style; appends land plain", func(t *testing.T) {
		result, err := MergeReviewMatrix([]byte(matrixQuotedAgents))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over a quoted-entry matrix must succeed: %v", err)
		}
		if !result.Changed {
			t.Fatalf("Changed = false, want true (divisor-testing is missing from every mode)")
		}

		// SC-006 byte-level preservation: stripping the four plain
		// appended lines must reproduce the quoted seed byte-for-byte.
		stripped := strings.ReplaceAll(string(result.Merged), "    - divisor-testing\n", "")
		if stripped != matrixQuotedAgents {
			t.Errorf("merged matrix minus the appended advisor lines must equal the quoted seed byte-for-byte:\ngot (stripped):\n%s\nwant:\n%s",
				stripped, matrixQuotedAgents)
		}

		// The five quoted entries survive with their exact quoting
		// styles (TC-009: name each one so a regression points at the
		// disturbed entry).
		for _, quoted := range []string{
			"    - \"divisor-adversary\"\n", // code, double-quoted
			"    - 'divisor-sre'\n",         // code, single-quoted
			"    - \"divisor-architect\"\n", // spec, double-quoted
			"    - 'divisor-curator'\n",     // triage, single-quoted
			"    - \"divisor-guard\"\n",     // feedback, double-quoted
		} {
			if !strings.Contains(string(result.Merged), quoted) {
				t.Errorf("merged matrix lost quoted entry %q:\n%s", quoted, result.Merged)
			}
		}
		if appends := strings.Count(string(result.Merged), "    - divisor-testing\n"); appends != 4 {
			t.Errorf("merged matrix carries %d plain divisor-testing appends, want exactly 4 (one per mode):\n%s",
				appends, result.Merged)
		}

		wantAdded := map[string][]string{
			"divisor-testing": {"code", "spec", "triage", "feedback"},
		}
		if !reflect.DeepEqual(result.Added, wantAdded) {
			t.Errorf("Added = %v, want %v (one entry, modes in ReviewModes order)", result.Added, wantAdded)
		}
		assertMergedMatrixValid(t, result.Merged)
		assertMergeIdempotent(t, result.Merged)
	})

	t.Run("quoted presence suppresses the duplicate append", func(t *testing.T) {
		// Every divisor-testing entry double-quoted: the membership
		// check reads node values, not source bytes, so the reviewer
		// is present in all four modes and the merge is a no-op.
		seed := strings.ReplaceAll(matrixMissingTestingMerged, "    - divisor-testing\n", "    - \"divisor-testing\"\n")
		result, err := MergeReviewMatrix([]byte(seed))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over a quoted-complete matrix must succeed: %v", err)
		}
		if result.Changed {
			t.Errorf("Changed = true, want false (a quoted listing still counts as present)")
		}
		if !bytes.Equal(result.Merged, []byte(seed)) {
			t.Errorf("a no-op merge must return the quoted bytes unchanged:\ngot:\n%s\nwant:\n%s", result.Merged, seed)
		}
		assertEmptyMergeMaps(t, result)
	})
}

// TestMergeReviewMatrix_FlowStylePreservedAppendsStayInline pins the
// flow-style shape of the FR-006 preservation audit (specs/038
// FR-006/SC-006, task T013): a matrix whose mappings and advisor lists
// are written in YAML flow style — schema-valid YAML the validation
// pass decodes identically to block style — must keep its flow style
// through a merge that appends: the inserted entries land INLINE inside
// the flow sequences (no line-count growth, no reformat to block
// style), and even an empty flow list (triage: []) stays flow after
// gaining all six candidates. SC-006's "inserted advisor lines"
// contract becomes "inserted advisor entries" here; the byte comparison
// against matrixFlowStyleMerged pins the exact expected rendering.
func TestMergeReviewMatrix_FlowStylePreservedAppendsStayInline(t *testing.T) {
	result, err := MergeReviewMatrix([]byte(matrixFlowStyle))
	if err != nil {
		t.Fatalf("MergeReviewMatrix over a flow-style matrix must succeed: %v", err)
	}
	if !result.Changed {
		t.Fatalf("Changed = false, want true (candidates are missing from three modes and divisor-testing from three)")
	}
	if !bytes.Equal(result.Merged, []byte(matrixFlowStyleMerged)) {
		t.Errorf("merged matrix must stay flow style and gain its appends inline:\ngot:\n%s\nwant:\n%s",
			result.Merged, matrixFlowStyleMerged)
	}
	if got, want := strings.Count(string(result.Merged), "\n"), strings.Count(matrixFlowStyle, "\n"); got != want {
		t.Errorf("merged matrix has %d lines, want %d (flow-style appends insert entries inline, never new lines):\n%s",
			got, want, result.Merged)
	}
	if !strings.Contains(string(result.Merged), "triage: [") {
		t.Errorf("the empty flow triage list must stay flow after its appends:\n%s", result.Merged)
	}

	wantAdded := map[string][]string{
		"divisor-adversary": {"triage"},
		"divisor-architect": {"spec", "triage", "feedback"},
		"divisor-curator":   {"spec", "triage", "feedback"},
		"divisor-guard":     {"spec", "triage", "feedback"},
		"divisor-sre":       {"spec", "triage", "feedback"},
		"divisor-testing":   {"code", "spec", "triage"},
	}
	if !reflect.DeepEqual(result.Added, wantAdded) {
		t.Errorf("Added = %v, want %v (feedback already lists divisor-testing; every other list gains its missing candidates in sorted order)",
			result.Added, wantAdded)
	}
	assertMergedMatrixValid(t, result.Merged)
	assertMergeIdempotent(t, result.Merged)
}

// TestMergeReviewMatrix_HeadAndFootCommentsSurviveAppends pins the
// comment shapes beyond inline comments (specs/038 FR-006, SC-006,
// task T013): a head comment above the mid-file advisor key and a foot
// comment after the final block both ride yaml.v3 nodes
// (HeadComment/FootComment), so a merge that appends advisor lines
// around them must keep both comments, on their original lines, with
// their original text.
func TestMergeReviewMatrix_HeadAndFootCommentsSurviveAppends(t *testing.T) {
	result, err := MergeReviewMatrix([]byte(matrixCommented))
	if err != nil {
		t.Fatalf("MergeReviewMatrix over a commented matrix must succeed: %v", err)
	}
	if !result.Changed {
		t.Fatalf("Changed = false, want true (divisor-testing is missing from every mode)")
	}

	// SC-006 byte-level preservation: stripping the four appended
	// lines must reproduce the commented seed byte-for-byte.
	stripped := strings.ReplaceAll(string(result.Merged), "    - divisor-testing\n", "")
	if stripped != matrixCommented {
		t.Errorf("merged matrix minus the appended advisor lines must equal the commented seed byte-for-byte:\ngot (stripped):\n%s\nwant:\n%s",
			stripped, matrixCommented)
	}

	// Each comment survives exactly once, and the head comment stays
	// attached to the advisor key — the line directly above it.
	for _, comment := range []string{"# reviewer pool for all modes\n", "# end of file comment\n"} {
		if count := strings.Count(string(result.Merged), comment); count != 1 {
			t.Errorf("merged matrix carries %d occurrences of %q, want exactly 1:\n%s", count, comment, result.Merged)
		}
	}
	if !strings.Contains(string(result.Merged), "# reviewer pool for all modes\nadvisor:\n") {
		t.Errorf("the head comment must stay directly above the advisor key:\n%s", result.Merged)
	}
	assertMergedMatrixValid(t, result.Merged)
	assertMergeIdempotent(t, result.Merged)
}

// TestMergeReviewMatrix_CRLFSeedNormalizesToLFOnAppend pins the CRLF
// shape of the FR-006 preservation audit (specs/038 FR-006/SC-006,
// task T013) and documents its caveat. yaml.v3 parses CRLF as a line
// break — the merge sees the same document as the LF seed — but the
// ENCODER emits LF, so a merge that appends re-encodes the whole file
// with LF endings: byte-changing beyond the appended lines. That is
// the documented non-canonical-file contract (MergeReviewMatrix's doc
// comment): semantic preservation for non-canonical files, byte
// stability beyond the appends only for canonical-style files. The
// canonical expectation matrixMissingTestingMerged is therefore the
// exact merged output. The zero-append path is unaffected: a complete
// CRLF matrix returns its CRLF bytes untouched (no re-encode), so the
// second-init fixed point holds for both line-ending styles.
func TestMergeReviewMatrix_CRLFSeedNormalizesToLFOnAppend(t *testing.T) {
	t.Run("appending merge re-encodes CRLF to LF", func(t *testing.T) {
		result, err := MergeReviewMatrix([]byte(matrixCRLFLineEndings))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over a CRLF matrix must succeed: %v", err)
		}
		if !result.Changed {
			t.Fatalf("Changed = false, want true (divisor-testing is missing from every mode)")
		}
		if bytes.Contains(result.Merged, []byte("\r")) {
			t.Errorf("merged output still carries CR bytes; the encoder must emit LF:\n%q", result.Merged)
		}
		if !bytes.Equal(result.Merged, []byte(matrixMissingTestingMerged)) {
			t.Errorf("merged output must equal the canonical LF expectation (CRLF parses identically; the encoder normalizes):\ngot:\n%s\nwant:\n%s",
				result.Merged, matrixMissingTestingMerged)
		}
		assertMergedMatrixValid(t, result.Merged)
		assertMergeIdempotent(t, result.Merged)
	})

	t.Run("complete CRLF matrix returns its CRLF bytes untouched", func(t *testing.T) {
		seed := strings.ReplaceAll(matrixMissingTestingMerged, "\n", "\r\n")
		result, err := MergeReviewMatrix([]byte(seed))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over a complete CRLF matrix must succeed: %v", err)
		}
		if result.Changed {
			t.Errorf("Changed = true, want false (every shipped reviewer is already listed)")
		}
		if !bytes.Equal(result.Merged, []byte(seed)) {
			t.Errorf("the zero-append path must not re-encode: CRLF bytes must survive untouched:\ngot:\n%q\nwant:\n%q",
				result.Merged, seed)
		}
		assertEmptyMergeMaps(t, result)
	})
}

// TestMergeReviewMatrix_AnchorSharedListAdoptsThroughAnchoredMode pins
// the anchor/alias shape of the FR-006 preservation audit (specs/038
// FR-006/SC-006, task T013): yaml.v3 round-trips anchors and aliases
// without corruption or expansion, so a matrix whose advisor modes
// share one anchored list must keep that shared structure through a
// merge. The merge appends to the ANCHORED sequence, so every alias
// mode semantically gains the reviewer through its shared target,
// while the report names only the anchored mode (alias modes are
// skipped by the mode guard — the documented boundary). The other two
// subtests pin the boundary's far sides: an all-alias matrix (anchor
// outside advisor) is preserved verbatim with no adoption and no
// report, and an alias-valued advisor block (aliased to the disabled
// map) degrades to the advisor guard's no-op. The escape hatches for
// both boundary shapes are unsharing the alias or listing the
// reviewer under disabled — see the guard comments in
// review_matrix_merge.go.
func TestMergeReviewMatrix_AnchorSharedListAdoptsThroughAnchoredMode(t *testing.T) {
	t.Run("advisor-internal anchor propagates the append to every alias mode", func(t *testing.T) {
		result, err := MergeReviewMatrix([]byte(matrixAnchorSharedReviewers))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over an anchored matrix must succeed: %v", err)
		}
		if !result.Changed {
			t.Fatalf("Changed = false, want true (the anchored list lacks divisor-testing)")
		}

		// No corruption, no alias expansion: strip the one appended
		// line and the anchored seed comes back byte-for-byte.
		stripped := strings.ReplaceAll(string(result.Merged), "    - divisor-testing\n", "")
		if stripped != matrixAnchorSharedReviewers {
			t.Errorf("merged matrix minus the appended advisor line must equal the anchored seed byte-for-byte (anchors and aliases preserved):\ngot (stripped):\n%s\nwant:\n%s",
				stripped, matrixAnchorSharedReviewers)
		}
		if anchors := strings.Count(string(result.Merged), "&reviewers"); anchors != 1 {
			t.Errorf("merged matrix carries %d anchor definitions, want exactly 1:\n%s", anchors, result.Merged)
		}
		if aliases := strings.Count(string(result.Merged), "*reviewers"); aliases != 3 {
			t.Errorf("merged matrix carries %d alias references, want exactly 3 (no expansion to inline lists):\n%s",
				aliases, result.Merged)
		}

		// The append landed in the anchored list, so every alias mode
		// resolves to the appended target: the merged matrix
		// semantically lists divisor-testing in all four modes.
		parsed := parsePreservationMatrix(t, result.Merged)
		for _, mode := range ReviewModes() {
			if !slices.Contains(parsed.Advisor[mode], "divisor-testing") {
				t.Errorf("advisor[%s] = %v, want divisor-testing (the alias resolves to the appended target)",
					mode, parsed.Advisor[mode])
			}
		}

		// Only the anchored mode is reported: alias modes are skipped
		// by the mode guard, so their (implicit) adoption rides the
		// anchored mode's report.
		wantAdded := map[string][]string{
			"divisor-testing": {"code"},
		}
		if !reflect.DeepEqual(result.Added, wantAdded) {
			t.Errorf("Added = %v, want %v (only the anchored mode is reported)", result.Added, wantAdded)
		}
		if len(result.SkippedDisabled) != 0 {
			t.Errorf("SkippedDisabled = %v, want empty (the seed carries no disabled key)", result.SkippedDisabled)
		}
		if len(result.SkippedSuperseded) != 0 {
			t.Errorf("SkippedSuperseded = %v, want empty (the shared list carries no superseder)", result.SkippedSuperseded)
		}
		assertMergedMatrixValid(t, result.Merged)
		assertMergeIdempotent(t, result.Merged)
	})

	t.Run("alias-only modes anchored outside advisor stay untouched", func(t *testing.T) {
		// The documented boundary: every advisor mode list is an
		// AliasNode, so the merge preserves the file verbatim and the
		// candidates missing from the shared list are neither adopted
		// nor reported. Preservation (FR-006) stays intact; adoption
		// (FR-005) for alias-only modes is a documented limitation —
		// see the mode-guard comment in review_matrix_merge.go.
		result, err := MergeReviewMatrix([]byte(matrixAnchorOutsideAdvisor))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over an all-alias matrix must succeed: %v", err)
		}
		if result.Changed {
			t.Errorf("Changed = true, want false (no advisor mode list is a real sequence; the merge must not touch the file)")
		}
		if !bytes.Equal(result.Merged, []byte(matrixAnchorOutsideAdvisor)) {
			t.Errorf("an all-alias matrix must come back byte-identical (preserved verbatim, no rewrite):\ngot:\n%s\nwant:\n%s",
				result.Merged, matrixAnchorOutsideAdvisor)
		}
		assertEmptyMergeMaps(t, result)
	})

	t.Run("alias-valued advisor block degrades to a no-op", func(t *testing.T) {
		// advisor itself aliased to the disabled map: both shapes are
		// mode-to-agentArray, so validation resolves and passes, while
		// the Node pass sees an AliasNode at the advisor level and
		// returns the bytes untouched (the advisor guard).
		seed := matrixWithoutAdvisor + `disabled: &suppressed
  code:
    - divisor-curator
  spec:
    - divisor-curator
  triage:
    - divisor-curator
  feedback:
    - divisor-curator
advisor: *suppressed
`
		result, err := MergeReviewMatrix([]byte(seed))
		if err != nil {
			t.Fatalf("MergeReviewMatrix over an alias-valued advisor block must succeed: %v", err)
		}
		if result.Changed {
			t.Errorf("Changed = true, want false (an alias-valued advisor block is never merged into)")
		}
		if !bytes.Equal(result.Merged, []byte(seed)) {
			t.Errorf("an alias-valued advisor block must come back byte-identical (preserved verbatim, no rewrite):\ngot:\n%s\nwant:\n%s",
				result.Merged, seed)
		}
		assertEmptyMergeMaps(t, result)
	})
}

// TestMergeReviewMatrix_IdempotentFixedPointAcrossAllSeeds pins audit
// item 7 (specs/038 FR-006/SC-006, task T013): for EVERY seed the
// merge suite exercises — the committed fixtures and the audit's edge
// shapes — merging the merged output again must be the fixed point
// merge(merge(x)) == merge(x): Changed false and the bytes returned
// untouched, so a second uf init run is always a no-op (US1 acceptance
// scenario 2). The byte-level helper carries the assertion because a
// merged superseding-pair matrix legitimately re-reports its skip
// entries on every pass while staying byte-stable. Each seed here
// expects at least one append on the first pass; the complete matrices
// are the same fixed point from the other side, pinned byte-identical
// by TestMergeReviewMatrix_CompleteMatricesRoundTripUnchanged.
func TestMergeReviewMatrix_IdempotentFixedPointAcrossAllSeeds(t *testing.T) {
	seeds := []struct {
		name string
		seed string
	}{
		{"adoption seed", matrixMissingTesting},
		{"annotated custom seed", matrixCustomAnnotated},
		{"superseding-pair seed", matrixGazeTestingInCodeSpec},
		{"absent feedback mode", matrixMissingFeedbackMode},
		{"absent spec mode", matrixMissingSpecMode},
		{"absent advisor block", matrixWithoutAdvisor},
		{"quoted entries", matrixQuotedAgents},
		{"flow style", matrixFlowStyle},
		{"head and foot comments", matrixCommented},
		{"CRLF line endings", matrixCRLFLineEndings},
		{"anchored shared list", matrixAnchorSharedReviewers},
	}
	for _, tc := range seeds {
		t.Run(tc.name, func(t *testing.T) {
			result, err := MergeReviewMatrix([]byte(tc.seed))
			if err != nil {
				t.Fatalf("MergeReviewMatrix must succeed: %v", err)
			}
			if !result.Changed {
				t.Fatalf("Changed = false, want true (fixture drift: %s no longer misses a candidate)", tc.name)
			}
			assertMergedMatrixValid(t, result.Merged)
			assertSecondMergeIsNoOp(t, result.Merged)
		})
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
			// Formatter totality over the pure-skip shape the Run path
			// has reported since the FR-016/FR-020 reconciliation (T022,
			// pinned at the caller by
			// TestApplyReviewMatrixMerge_ReportsPureSkipSuppression): a
			// merge that suppressed candidates without appending
			// anything reaches Result.Updated with only its skip
			// clauses, and the renderer never drops a suppression.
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
// to Result.Updated and writes the merged bytes, while an unchanged,
// nothing-suppressed merge never reaches the formatter at all: the
// matrix lands under Result.Skipped with its bytes untouched and no
// Result.Updated entry names it. The pure-skip no-op — unchanged
// bytes with skip reports to carry — is the FR-016/FR-020
// reconciliation case and is pinned separately below
// (TestApplyReviewMatrixMerge_ReportsPureSkipSuppression); either
// way the formatter's empty-result return can never surface as a
// bare or malformed entry.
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

// TestApplyReviewMatrixMerge_ReportsPureSkipSuppression pins the
// pure-skip half of the merge report wiring (specs/038 FR-016/FR-020,
// tasks T022/T025): a merge that suppressed at least one candidate but
// appended nothing — the candidate disabled in every mode it was
// missing from, or superseded in every such mode — reports the matrix
// under Result.Updated with ONLY the skip clauses and writes nothing.
// res.Merged is the input slice, so the on-disk bytes were already
// correct: the entry is the suppression's audit trail, not a
// file-change claim (FR-016: "the 'updated' report for the matrix
// file MUST name that reviewer and the suppressed modes ... so
// suppression by configuration is visible at the point of merge";
// FR-020 mirrors it; the specs/038 edge case: "No suppression is
// silent"). The matrix must not also appear under Result.Skipped —
// one disposition per file, the same rule the changed-merge leg above
// pins — and the nothing-suppressed no-op keeps its Skipped
// disposition (pinned above), which is what keeps the FR-007
// no-spurious-update contract intact: skip suppression is a reported
// observation, a no-op with no skips is not.
func TestApplyReviewMatrixMerge_ReportsPureSkipSuppression(t *testing.T) {
	const rel = ".uf/review-matrix.yaml"

	t.Run("pure-skip disabled reports the skip clause without writing", func(t *testing.T) {
		seed := matrixMissingTesting + "disabled: [divisor-testing]\n"
		dir := t.TempDir()
		outPath := filepath.Join(dir, "review-matrix.yaml")
		if err := os.WriteFile(outPath, []byte(seed), 0o644); err != nil {
			t.Fatalf("seed review matrix: %v", err)
		}
		result := &Result{}
		if err := applyReviewMatrixMerge(outPath, rel, []byte(seed), result); err != nil {
			t.Fatalf("applyReviewMatrixMerge over a fully-disabled matrix must succeed: %v", err)
		}
		want := rel + " (skipped disabled: divisor-testing -> [code spec triage feedback])"
		if !slices.Contains(result.Updated, want) {
			t.Errorf("Result.Updated = %+v, want the pure-skip entry %q", result.Updated, want)
		}
		if slices.Contains(result.Skipped, rel) {
			t.Errorf("a pure-skip merge reports under Updated and must not also appear under Skipped: %+v", result.Skipped)
		}
		got, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read review matrix after merge: %v", err)
		}
		if !bytes.Equal(got, []byte(seed)) {
			t.Errorf("a pure-skip merge must leave the bytes untouched:\ngot:\n%s\nwant:\n%s", got, seed)
		}
	})

	t.Run("pure-skip superseded mirrors the disabled report", func(t *testing.T) {
		// The FR-020 mirror of the flat-disabled pure skip: the
		// superseder is listed in every mode, divisor-testing is
		// missing everywhere, so nothing is adopted and the one
		// observable is the skipped-superseded clause — both skip
		// classes report through the same wiring, so neither can
		// silently diverge from the other.
		seed := matrixGazeTestingInEveryMode
		dir := t.TempDir()
		outPath := filepath.Join(dir, "review-matrix.yaml")
		if err := os.WriteFile(outPath, []byte(seed), 0o644); err != nil {
			t.Fatalf("seed review matrix: %v", err)
		}
		result := &Result{}
		if err := applyReviewMatrixMerge(outPath, rel, []byte(seed), result); err != nil {
			t.Fatalf("applyReviewMatrixMerge over a superseder-only matrix must succeed: %v", err)
		}
		want := rel + " (skipped superseded: divisor-testing -> [code spec triage feedback])"
		if !slices.Contains(result.Updated, want) {
			t.Errorf("Result.Updated = %+v, want the pure-skip entry %q", result.Updated, want)
		}
		if slices.Contains(result.Skipped, rel) {
			t.Errorf("a pure-skip merge reports under Updated and must not also appear under Skipped: %+v", result.Skipped)
		}
		got, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read review matrix after merge: %v", err)
		}
		if !bytes.Equal(got, []byte(seed)) {
			t.Errorf("a pure-skip merge must leave the bytes untouched:\ngot:\n%s\nwant:\n%s", got, seed)
		}
	})
}

// TestMergeReviewMatrix_RejectsInvalidDisabledShapesFailClosed extends
// the engine's fail-closed validation gate (specs/038 FR-002, SC-004,
// US2 acceptance scenario 4, task T023) across every remaining
// malformed disabled shape: each matrix MUST be rejected before any
// merge work — nil result, non-nil error carrying the
// "validate review matrix" wrap and naming the offending entry or its
// JSON-Schema locus — so no malformed opt-out can influence which
// reviewers init adopts. MergeReviewMatrix is pure, so "leaves the
// matrix unmodified" reduces to the nil result: no merged bytes are
// ever produced. The unknown-name and wrong-type shapes are pinned by
// TestMergeReviewMatrix_RejectsInvalidMatrixFailClosed above; the
// validator's own message-level coverage lives in internal/schemas
// (T009) and the samples under schemas/review-matrix/samples/ (T007);
// this table pins the engine-path leg for the rest.
func TestMergeReviewMatrix_RejectsInvalidDisabledShapesFailClosed(t *testing.T) {
	// overlongName is one character past the agentName pattern's
	// 63-char ceiling; overlongList carries one entry past
	// agentArray's maxItems of 32, with distinct pattern-valid names
	// so only the size fails (mirroring the internal/schemas suite).
	overlongName := "divisor-" + strings.Repeat("a", 64)
	var overlongList strings.Builder
	overlongList.WriteString("disabled:\n")
	for i := 0; i < 33; i++ {
		fmt.Fprintf(&overlongList, "  - divisor-loadtest-%02d\n", i)
	}

	cases := []struct {
		name     string
		disabled string
		want     []string
	}{
		{
			name:     "mixed shape: per-mode map inside flat list",
			disabled: "disabled:\n  - divisor-curator\n  - code:\n      - divisor-curator\n",
			want:     []string{"at '/disabled/1'"},
		},
		{
			name:     "duplicate flat entries",
			disabled: "disabled:\n  - divisor-curator\n  - divisor-curator\n",
			want:     []string{"at '/disabled'", "items at 0 and 1 are equal"},
		},
		{
			name:     "empty string entry",
			disabled: "disabled:\n  - ''\n",
			want:     []string{"at '/disabled/0'"},
		},
		{
			name:     "null entry",
			disabled: "disabled:\n  - null\n",
			want:     []string{"at '/disabled/0'"},
		},
		{
			name:     "wrong-case entry",
			disabled: "disabled:\n  - divisor-Curator\n",
			want:     []string{"divisor-Curator", "does not match pattern"},
		},
		{
			name:     "overlong name",
			disabled: "disabled:\n  - " + overlongName + "\n",
			want:     []string{overlongName},
		},
		{
			name:     "list longer than 32 entries",
			disabled: overlongList.String(),
			want:     []string{"at '/disabled'", "maxItems"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			seed := matrixMissingTesting + tc.disabled
			result, err := MergeReviewMatrix([]byte(seed))
			if err == nil {
				t.Fatalf("want a validation error, got result %+v", result)
			}
			if result != nil {
				t.Errorf("result = %+v, want nil (validation failure produces no merged bytes)", result)
			}
			for _, want := range append([]string{"validate review matrix"}, tc.want...) {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q must name %q", err, want)
				}
			}
		})
	}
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
