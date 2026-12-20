package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/unbound-force/unbound-force/internal/schemas"
)

// This file pins the merge-candidate chain end to end (specs/038
// FR-010, task T014). MergeReviewMatrix derives its candidates from
// the EMBEDDED reviewer-capabilities manifest via
// schemas.ShippedReviewers; internal/schemas pins the same derivation
// against the canonical asset read from disk (reviewers_test.go,
// validate_test.go). The tests here pin the legs only this package can
// reach: that the embed serves exactly the canonical asset bytes, and
// that enrolling against those embedded bytes yields exactly the six
// shipped review-capable personas and the two-persona security class.
// With both legs pinned, a manifest edit, embed-mechanism change, or
// derivation change that altered the merge surface fails a named test
// instead of silently changing what uf init adopts.

// canonicalReviewerCapabilitiesAssetPath returns the repository path
// of the canonical reviewer-capabilities manifest — the file
// //go:embed assets captures and the drift pin below compares the
// embedded bytes against. findProjectRoot (scaffold_test.go) supplies
// the repo root; the path names the file explicitly so a future move
// of the asset fails the drift pin rather than silently passing.
func canonicalReviewerCapabilitiesAssetPath(t *testing.T) string {
	t.Helper()
	root := findProjectRoot(t)
	if root == "" {
		t.Fatal("project root not found")
	}
	return filepath.Join(root, "internal", "scaffold", "assets", reviewerCapabilitiesAsset)
}

// TestEmbeddedReviewerCapabilities_MatchCanonicalAsset is the drift
// pin between the embedded manifest the merge enrolls against and the
// canonical asset file (TC-007). //go:embed assets captures the file
// at build time and assetContent reads it without transformation, so
// in a normal build the two are equal by construction; the pin
// matters when the embed surface changes — a repointed
// reviewerCapabilitiesAsset const, a rewrite inside assetContent, or a
// manifest relocated out of assets/ — any of which would silently
// enroll the merge against different bytes than the canonical policy.
// The scaffold drift suite (TestEmbeddedAssets_MatchSource,
// TestSCFR001_CanonicalAssetSurfaceMatchesMirrors) skips this asset
// because the repository's .uf/ copy is a legitimate project-owned
// extension point (projectOwnedPolicyMirrors), so this test is the
// only embedded-to-canonical pin for it.
func TestEmbeddedReviewerCapabilities_MatchCanonicalAsset(t *testing.T) {
	embedded, err := assetContent(reviewerCapabilitiesAsset)
	if err != nil {
		t.Fatalf("read embedded reviewer capabilities: %v", err)
	}
	canonical, err := os.ReadFile(canonicalReviewerCapabilitiesAssetPath(t))
	if err != nil {
		t.Fatalf("read canonical reviewer capabilities asset: %v", err)
	}
	if !bytes.Equal(embedded, canonical) {
		t.Errorf("embedded %s drifted from internal/scaffold/assets/%s; the merge MUST enroll against the canonical manifest bytes",
			reviewerCapabilitiesAsset, reviewerCapabilitiesAsset)
	}
}

// TestShippedReviewers_EmbeddedManifestYieldsExactlySixCandidates
// asserts the merge surface itself (specs/038 FR-010, T014): running
// the candidate derivation over the embedded manifest — the exact
// bytes MergeReviewMatrix passes to schemas.ShippedReviewers — yields
// EXACTLY the six shipped review-capable personas, independently
// hardcoded here. A persona flip (review → content), a rename, or a
// new enrollment changes the merge surface silently unless a test
// fails: this one does, naming the six it expected.
func TestShippedReviewers_EmbeddedManifestYieldsExactlySixCandidates(t *testing.T) {
	embedded, err := assetContent(reviewerCapabilitiesAsset)
	if err != nil {
		t.Fatalf("read embedded reviewer capabilities: %v", err)
	}
	shipped, err := schemas.ShippedReviewers(embedded)
	if err != nil {
		t.Fatalf("ShippedReviewers(embedded) failed: %v", err)
	}
	want := map[string]bool{
		"divisor-adversary": true,
		"divisor-architect": true,
		"divisor-curator":   true,
		"divisor-guard":     true,
		"divisor-sre":       true,
		"divisor-testing":   true,
	}
	if !reflect.DeepEqual(shipped, want) {
		t.Errorf("ShippedReviewers(embedded) = %v, want exactly the six shipped review-capable personas %v", shipped, want)
	}
	// FR-010's exclusion classes, named for the failure message: the
	// content-capability personas, the repo-locally enrolled reviewers
	// (divisor-gaze-testing, divisor-linguist live only in .uf/), and a
	// retired or invented persona are never merge candidates.
	for _, never := range []string{
		"divisor-envoy", "divisor-herald", "divisor-scribe",
		"divisor-gaze-testing", "divisor-linguist", "divisor-retired",
	} {
		if shipped[never] {
			t.Errorf("shipped[%q] = true; content-capability, repo-local, and retired personas must never be merge candidates", never)
		}
	}
}

// TestSecurityClassReviewers_EmbeddedManifestYieldsAdversaryAndSre
// pins the security class against the same embedded bytes
// (specs/038 FR-017, T014): exactly divisor-adversary and
// divisor-sre, the set the superseding-pair well-formedness check
// (internal/scaffold, FR-020) and the future uf doctor warning
// consume. internal/schemas pins the derivation rule on synthetic
// manifests and the canonical outcome against the disk copy; this
// test closes the embedded leg so the class the merge's own asset
// yields cannot drift from either pin.
func TestSecurityClassReviewers_EmbeddedManifestYieldsAdversaryAndSre(t *testing.T) {
	embedded, err := assetContent(reviewerCapabilitiesAsset)
	if err != nil {
		t.Fatalf("read embedded reviewer capabilities: %v", err)
	}
	security, err := schemas.SecurityClassReviewers(embedded)
	if err != nil {
		t.Fatalf("SecurityClassReviewers(embedded) failed: %v", err)
	}
	want := map[string]bool{
		"divisor-adversary": true,
		"divisor-sre":       true,
	}
	if !reflect.DeepEqual(security, want) {
		t.Errorf("SecurityClassReviewers(embedded) = %v, want exactly %v", security, want)
	}
}
