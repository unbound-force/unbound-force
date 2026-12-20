package schemas

import (
	"reflect"
	"strings"
	"testing"
)

// TestShippedReviewers_CanonicalManifestEnrollment verifies the
// exported enrollment helper returns exactly the shipped
// review-capable personas from the canonical embedded manifest
// (specs/038 FR-010, T048): the six capability "review" entries, with
// content-capability personas excluded.
func TestShippedReviewers_CanonicalManifestEnrollment(t *testing.T) {
	_, capabilitiesData := disabledValidationFixtures(t)

	shipped, err := ShippedReviewers(capabilitiesData)
	if err != nil {
		t.Fatalf("ShippedReviewers(canonical) failed: %v", err)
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
		t.Errorf("ShippedReviewers(canonical) = %v, want %v", shipped, want)
	}
}

// TestShippedReviewers_FailsClosedOnUnusableManifest verifies every
// fail-closed path of the enrollment decode (specs/038 FR-010, T048):
// malformed YAML, an unknown field, an unsupported version, and a
// manifest with no review-capable reviewers each return a nil set and
// an error naming the failure.
func TestShippedReviewers_FailsClosedOnUnusableManifest(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
		wantErr  string
	}{
		{
			name:     "malformed YAML",
			manifest: "version: 1\nreviewers: [\n",
			wantErr:  "parse reviewer capabilities",
		},
		{
			name:     "unknown field",
			manifest: "version: 1\nreviewers: []\nunknown_field: x\n",
			wantErr:  "parse reviewer capabilities",
		},
		{
			name:     "unsupported version",
			manifest: "version: 2\nreviewers: []\n",
			wantErr:  "unsupported reviewer capabilities version: 2",
		},
		{
			name:     "no review-capable reviewers",
			manifest: "version: 1\nreviewers:\n  - agent: divisor-envoy\n    capability: content\n    scopes: []\n",
			wantErr:  "reviewer capabilities manifest declares no review-capable reviewers",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			shipped, err := ShippedReviewers([]byte(tc.manifest))
			if err == nil {
				t.Fatalf("expected a fail-closed error, got nil set %v", shipped)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q must name the failure; want it to contain %q", err.Error(), tc.wantErr)
			}
			if shipped != nil {
				t.Errorf("expected a nil set with the error, got %v", shipped)
			}
		})
	}
}

// TestSecurityClassReviewers_DerivedFromScopes verifies the security
// class is derived from the manifest's scopes field, never hard-coded
// (specs/038 FR-017, T048): the canonical manifest yields exactly
// divisor-adversary and divisor-sre.
func TestSecurityClassReviewers_DerivedFromScopes(t *testing.T) {
	_, capabilitiesData := disabledValidationFixtures(t)

	security, err := SecurityClassReviewers(capabilitiesData)
	if err != nil {
		t.Fatalf("SecurityClassReviewers(canonical) failed: %v", err)
	}

	want := map[string]bool{
		"divisor-adversary": true,
		"divisor-sre":       true,
	}
	if !reflect.DeepEqual(security, want) {
		t.Errorf("SecurityClassReviewers(canonical) = %v, want %v", security, want)
	}
}

// TestSecurityClassReviewers_FailsClosedOnUnusableManifest verifies the
// security-class derivation fails closed the same way the shipped
// enrollment does (specs/038 FR-017/FR-020, T048): undecodable
// manifests surface their decode error, and a manifest declaring no
// security-scoped persona is an error rather than an empty set that
// would silently disable the security-class checks.
func TestSecurityClassReviewers_FailsClosedOnUnusableManifest(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
		wantErr  string
	}{
		{
			name:     "malformed YAML",
			manifest: "version: 1\nreviewers: [\n",
			wantErr:  "parse reviewer capabilities",
		},
		{
			name:     "unsupported version",
			manifest: "version: 2\nreviewers: []\n",
			wantErr:  "unsupported reviewer capabilities version: 2",
		},
		{
			name:     "no security-scoped reviewers",
			manifest: "version: 1\nreviewers:\n  - agent: divisor-testing\n    capability: review\n    scopes:\n      - test-quality\n",
			wantErr:  "reviewer capabilities manifest declares no security-class reviewers",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			security, err := SecurityClassReviewers([]byte(tc.manifest))
			if err == nil {
				t.Fatalf("expected a fail-closed error, got nil set %v", security)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("error %q must name the failure; want it to contain %q", err.Error(), tc.wantErr)
			}
			if security != nil {
				t.Errorf("expected a nil set with the error, got %v", security)
			}
		})
	}
}
