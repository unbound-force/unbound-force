package schemas

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateArtifact_ValidFile(t *testing.T) {
	// Create a simple schema and artifact in t.TempDir()
	dir := t.TempDir()
	schema := `{"type":"object","required":["name"],"properties":{"name":{"type":"string"}}}`
	artifact := `{"name":"test"}`
	schemaPath := filepath.Join(dir, "schema.json")
	artPath := filepath.Join(dir, "artifact.json")
	_ = os.WriteFile(schemaPath, []byte(schema), 0o644) //nolint:errcheck // test setup
	_ = os.WriteFile(artPath, []byte(artifact), 0o644)  //nolint:errcheck // test setup

	err := ValidateArtifact(schemaPath, artPath)
	if err != nil {
		t.Fatalf("expected valid, got: %v", err)
	}
}

func TestValidateArtifact_MissingRequired(t *testing.T) {
	dir := t.TempDir()
	schema := `{"type":"object","required":["name"],"properties":{"name":{"type":"string"}}}`
	artifact := `{"age":42}`
	schemaPath := filepath.Join(dir, "schema.json")
	artPath := filepath.Join(dir, "artifact.json")
	_ = os.WriteFile(schemaPath, []byte(schema), 0o644) //nolint:errcheck // test setup
	_ = os.WriteFile(artPath, []byte(artifact), 0o644)  //nolint:errcheck // test setup

	err := ValidateArtifact(schemaPath, artPath)
	if err == nil {
		t.Fatal("expected validation error for missing required field")
	}
	if !strings.Contains(err.Error(), "name") {
		t.Errorf("error should mention missing field 'name', got: %v", err)
	}
}

func TestValidateArtifact_MalformedSchema(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{not json"), 0o644) //nolint:errcheck // test setup
	_ = os.WriteFile(filepath.Join(dir, "art.json"), []byte(`{}`), 0o644)        //nolint:errcheck // test setup

	err := ValidateArtifact(filepath.Join(dir, "bad.json"), filepath.Join(dir, "art.json"))
	if err == nil {
		t.Fatal("expected error for malformed schema")
	}
}

func TestValidateArtifact_MalformedArtifact(t *testing.T) {
	dir := t.TempDir()
	schema := `{"type":"object"}`
	_ = os.WriteFile(filepath.Join(dir, "schema.json"), []byte(schema), 0o644)   //nolint:errcheck // test setup
	_ = os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{not json"), 0o644) //nolint:errcheck // test setup

	err := ValidateArtifact(filepath.Join(dir, "schema.json"), filepath.Join(dir, "bad.json"))
	if err == nil {
		t.Fatal("expected error for malformed artifact")
	}
}

func TestValidateArtifact_SchemaNotFound(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "art.json"), []byte(`{}`), 0o644) //nolint:errcheck // test setup

	err := ValidateArtifact(filepath.Join(dir, "nonexistent.json"), filepath.Join(dir, "art.json"))
	if err == nil {
		t.Fatal("expected error for missing schema file")
	}
}

func TestValidateBytes_Valid(t *testing.T) {
	schema := []byte(`{"type":"object","required":["x"],"properties":{"x":{"type":"integer"}}}`)
	artifact := []byte(`{"x":42}`)

	err := ValidateBytes(schema, artifact)
	if err != nil {
		t.Fatalf("expected valid, got: %v", err)
	}
}

func TestValidateBytes_Invalid(t *testing.T) {
	schema := []byte(`{"type":"object","required":["x"],"properties":{"x":{"type":"integer"}}}`)
	artifact := []byte(`{"x":"not a number"}`)

	err := ValidateBytes(schema, artifact)
	if err == nil {
		t.Fatal("expected validation error for wrong type")
	}
}

// TestValidateReviewMatrix_DisabledEnrollment smoke-tests the shipped-
// enrollment membership check (specs/038 FR-002, T006): schema-valid
// disabled entries that name an unshipped persona are rejected with an
// error naming the offending entry, while shipped entries in both
// shapes pass. The full disabled validation test matrix lands with T009.
func TestValidateReviewMatrix_DisabledEnrollment(t *testing.T) {
	schemaData, err := os.ReadFile(filepath.Join("..", "..", "schemas", "review-matrix", "v3.schema.json"))
	if err != nil {
		t.Fatalf("read review matrix schema: %v", err)
	}
	capabilitiesData, err := os.ReadFile(filepath.Join(
		"..", "..", "internal", "scaffold", "assets", "uf", "reviewer-capabilities.yaml"))
	if err != nil {
		t.Fatalf("read canonical reviewer capabilities: %v", err)
	}

	// Minimal v3-valid matrix; each case appends a disabled shape.
	const baseMatrix = `version: 3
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

	validShapes := []struct{ name, disabled string }{
		{name: "flat form", disabled: "disabled: [divisor-curator]\n"},
		{name: "per-mode form", disabled: "disabled:\n  code:\n    - divisor-curator\n"},
	}
	for _, shape := range validShapes {
		t.Run(shape.name, func(t *testing.T) {
			if err := ValidateReviewMatrix(schemaData, []byte(baseMatrix+shape.disabled), capabilitiesData); err != nil {
				t.Fatalf("expected valid, got: %v", err)
			}
		})
	}

	t.Run("unknown per-mode entry rejected with naming error", func(t *testing.T) {
		// divisor-performance matches the agentName pattern but is not
		// currently shipped, so the schema pass accepts it and the
		// membership check must reject it (the same retired persona the
		// reviewer-capabilities suite uses for its unknown-agent case).
		matrix := []byte(baseMatrix + "disabled:\n  code:\n    - divisor-performance\n")
		err := ValidateReviewMatrix(schemaData, matrix, capabilitiesData)
		if err == nil {
			t.Fatal("expected unknown disabled entry to be rejected")
		}
		want := "unknown shipped reviewer: 'divisor-performance' (disabled[code][0])"
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want substring %q", err, want)
		}
	})
}
