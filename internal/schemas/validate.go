package schemas

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	jschema "github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// ValidateArtifact loads a JSON Schema file and validates a JSON
// artifact against it. Returns nil if the artifact conforms to the
// schema, or a descriptive error if validation fails. Uses
// santhosh-tekuri/jsonschema for validation (separate from the
// invopop/jsonschema generator — different concerns per SRP).
func ValidateArtifact(schemaPath, artifactPath string) error {
	schemaData, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("read schema %q: %w", schemaPath, err)
	}

	artifactData, err := os.ReadFile(artifactPath)
	if err != nil {
		return fmt.Errorf("read artifact %q: %w", artifactPath, err)
	}

	return ValidateBytes(schemaData, artifactData)
}

// ValidateBytes validates JSON artifact bytes against JSON Schema
// bytes. This is the lower-level validation function used by
// ValidateArtifact and available for programmatic use.
func ValidateBytes(schemaData, artifactData []byte) error {
	schemaInst, err := jschema.UnmarshalJSON(bytes.NewReader(schemaData))
	if err != nil {
		return fmt.Errorf("parse schema JSON: %w", err)
	}

	c := jschema.NewCompiler()
	if err := c.AddResource("schema.json", schemaInst); err != nil {
		return fmt.Errorf("add schema resource: %w", err)
	}

	sch, err := c.Compile("schema.json")
	if err != nil {
		return fmt.Errorf("compile schema: %w", err)
	}

	artifactInst, err := jschema.UnmarshalJSON(bytes.NewReader(artifactData))
	if err != nil {
		return fmt.Errorf("parse artifact JSON: %w", err)
	}

	if err := sch.Validate(artifactInst); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	return nil
}

// reviewMatrixModeOrder lists the four dispatch modes in the order the
// v3 schema's disabledSpec per-mode form declares them (code, spec,
// triage, feedback). The enrollment walker iterates modes in this order
// so a matrix with unknown entries in several modes reports its
// violations deterministically regardless of Go map iteration order.
// internal/scaffold single-sources the mode list for its own consumers
// (ReviewModes); this package keeps a private copy because the
// validator must stay importable from scaffold's merge path without an
// import cycle.
var reviewMatrixModeOrder = []string{"code", "spec", "triage", "feedback"}

// reviewerCapabilitiesManifest mirrors the fields of the shipped
// reviewer-capabilities manifest (internal/scaffold/assets/uf/
// reviewer-capabilities.yaml) that the disabled-enrollment check
// consumes. The manifest's own JSON Schema validation stays with its
// test suite (reviewer_capabilities_test.go); decoding here is strict
// and the version is pinned to the constant that schema declares, so a
// manifest this validator cannot fully understand fails closed instead
// of producing an empty shipped set that would reject every disabled
// entry.
type reviewerCapabilitiesManifest struct {
	Version   int                       `yaml:"version"`
	Reviewers []reviewerCapabilityEntry `yaml:"reviewers"`
}

// reviewerCapabilityEntry is one persona enrollment in the reviewer
// capabilities manifest: the agent name, its capability class, and its
// review scopes.
type reviewerCapabilityEntry struct {
	Agent      string   `yaml:"agent"`
	Capability string   `yaml:"capability"`
	Scopes     []string `yaml:"scopes"`
}

// ValidateReviewMatrix validates review matrix YAML bytes against the
// v3 review matrix JSON Schema and, after that pass, enforces the
// shipped-enrollment membership check for disabled entries
// (specs/038 FR-002): every flat-list and per-mode disabled entry MUST
// name a currently shipped review-capable persona — an agent whose
// reviewer-capabilities manifest entry carries capability "review". The
// JSON Schema pass owns shape enforcement (agentName pattern,
// uniqueItems, maxItems, and the closed oneOf between the two
// disabledSpec shapes); this function adds membership only, so an
// otherwise well-formed name that the current release does not ship (a
// retired or invented persona) fails closed before any merge or
// dispatch proceeds.
//
// matrixData MAY be YAML or JSON: the matrix is decoded once and the
// decoded value feeds both the schema pass (converted to JSON, the
// mechanism the review-matrix validation path established) and the
// enrollment check, so both examine the same instance.
// capabilitiesData is the reviewer-capabilities manifest to enroll
// against; production callers pass the embedded canonical asset, and
// tests may pass either copy. Validation is read-only — the caller's
// matrix file is never modified, so a validation error leaves it
// byte-identical (FR-002). internal/scaffold's DisabledSet remains the
// normalization consumer; callers must route validation through this
// function before constructing a set from the disabled key.
//
// Returns nil when the matrix satisfies both passes. A schema failure
// surfaces ValidateBytes' error unchanged; an enrollment failure names
// every offending entry in one error, for example:
//
//	unknown shipped reviewer: 'divisor-retired' (disabled[code][0])
func ValidateReviewMatrix(schemaData, matrixData, capabilitiesData []byte) error {
	var matrix map[string]interface{}
	if err := yaml.Unmarshal(matrixData, &matrix); err != nil {
		return fmt.Errorf("parse review matrix YAML: %w", err)
	}

	matrixJSON, err := json.Marshal(matrix)
	if err != nil {
		return fmt.Errorf("convert review matrix to JSON: %w", err)
	}
	if err := ValidateBytes(schemaData, matrixJSON); err != nil {
		return err
	}

	shipped, err := shippedReviewers(capabilitiesData)
	if err != nil {
		return err
	}
	return validateDisabledEnrollment(matrix, shipped)
}

// shippedReviewers decodes a reviewer-capabilities manifest and returns
// the set of currently shipped review-capable persona names: the agents
// whose entries carry capability "review". Content-capability personas
// and absent agents never enter the set, so they never count as valid
// disabled entries (specs/038 FR-010).
func shippedReviewers(capabilitiesData []byte) (map[string]bool, error) {
	var manifest reviewerCapabilitiesManifest
	decoder := yaml.NewDecoder(bytes.NewReader(capabilitiesData))
	decoder.KnownFields(true)
	if err := decoder.Decode(&manifest); err != nil {
		return nil, fmt.Errorf("parse reviewer capabilities: %w", err)
	}
	if manifest.Version != 1 {
		return nil, fmt.Errorf("unsupported reviewer capabilities version: %d", manifest.Version)
	}

	shipped := make(map[string]bool, len(manifest.Reviewers))
	for _, entry := range manifest.Reviewers {
		if entry.Capability == "review" {
			shipped[entry.Agent] = true
		}
	}
	if len(shipped) == 0 {
		return nil, errors.New("reviewer capabilities manifest declares no review-capable reviewers")
	}
	return shipped, nil
}

// validateDisabledEnrollment checks that every disabled entry in the
// schema-validated matrix names a shipped review-capable persona. It
// walks both disabledSpec shapes — the flat list, whose entries apply
// to all modes, and the per-mode map — in declaration order, collecting
// one violation per unknown entry. Shape, pattern, uniqueness, and
// list-size errors belong to the JSON Schema pass and are deliberately
// not re-checked here (FR-002 assigns this check membership only), so
// non-string entries and mode keys outside the four dispatch modes are
// skipped, never reported: the schema pass has already rejected them by
// the time this runs. All violations are reported in one error joined
// with "; " so a matrix with several unknown entries names each one; a
// single violation reads exactly like the canonical form:
//
//	unknown shipped reviewer: 'divisor-retired' (disabled[code][0])
func validateDisabledEnrollment(matrix map[string]interface{}, shipped map[string]bool) error {
	var violations []string

	switch disabled := matrix["disabled"].(type) {
	case []interface{}: // Flat form: the entry applies to every mode.
		for index, entry := range disabled {
			if agent, ok := entry.(string); ok && !shipped[agent] {
				violations = append(violations,
					unknownShippedReviewer(agent, fmt.Sprintf("disabled[%d]", index)))
			}
		}
	case map[string]interface{}: // Per-mode form: entry scoped to one mode.
		for _, mode := range reviewMatrixModeOrder {
			agents, ok := disabled[mode].([]interface{})
			if !ok {
				continue
			}
			for index, entry := range agents {
				if agent, ok := entry.(string); ok && !shipped[agent] {
					violations = append(violations,
						unknownShippedReviewer(agent, fmt.Sprintf("disabled[%s][%d]", mode, index)))
				}
			}
		}
	}

	if len(violations) == 0 {
		return nil
	}
	return errors.New(strings.Join(violations, "; "))
}

// unknownShippedReviewer renders the membership-violation message for
// one disabled entry, naming the entry and its matrix location. The
// locator mirrors the matrix layout — disabled[<mode>][<index>] for the
// per-mode shape, disabled[<index>] for the flat shape — so a reader
// can find the offending line without translating a JSON pointer.
func unknownShippedReviewer(agent, locator string) string {
	return fmt.Sprintf("unknown shipped reviewer: '%s' (%s)", agent, locator)
}
