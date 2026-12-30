package schemas_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unbound-force/unbound-force/internal/schemas"
	"gopkg.in/yaml.v3"
)

// repoSchemasDir returns the path to the repo's schemas/ directory
// relative to this test file.
func repoSchemasDir() string {
	return filepath.Join("..", "..", "schemas")
}

// TestSchemaRegistry_AllSchemasValid loads every .schema.json file
// under the repo's schemas/ directory and verifies each is valid
// JSON Schema draft 2020-12 (SC-006).
func TestSchemaRegistry_AllSchemasValid(t *testing.T) {
	schemasDir := repoSchemasDir()

	// Walk all schema files
	var schemaFiles []string
	err := filepath.Walk(schemasDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Ext(path) == ".json" && isSchemaFile(path) {
			schemaFiles = append(schemaFiles, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk schemas directory: %v", err)
	}

	if len(schemaFiles) == 0 {
		t.Fatal("no schema files found in schemas/ directory")
	}

	for _, path := range schemaFiles {
		t.Run(filepath.Base(filepath.Dir(path))+"/"+filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read schema: %v", err)
			}

			var parsed map[string]interface{}
			if err := json.Unmarshal(data, &parsed); err != nil {
				t.Fatalf("schema is not valid JSON: %v", err)
			}

			// Verify it declares draft 2020-12
			schemaField, ok := parsed["$schema"]
			if !ok {
				t.Error("missing $schema field")
				return
			}
			expected := "https://json-schema.org/draft/2020-12/schema"
			if schemaField != expected {
				t.Errorf("$schema=%q, want %q", schemaField, expected)
			}
		})
	}

	t.Logf("validated %d schema files", len(schemaFiles))
}

// TestSchemaRegistry_AllSamplesValidate validates every sample
// artifact against its corresponding schema (SC-006). Expects
// samples at schemas/{type}/samples/sample-{type}.json.
func TestSchemaRegistry_AllSamplesValidate(t *testing.T) {
	schemasDir := repoSchemasDir()

	for _, typeName := range schemas.RegisteredTypeNames() {
		t.Run(typeName, func(t *testing.T) {
			schemaPath := filepath.Join(schemasDir, typeName, "v1.0.0.schema.json")
			samplePath := filepath.Join(schemasDir, typeName, "samples", "sample-"+typeName+".json")

			// Verify both files exist
			if _, err := os.Stat(schemaPath); err != nil {
				t.Fatalf("schema file missing: %v", err)
			}
			if _, err := os.Stat(samplePath); err != nil {
				t.Fatalf("sample file missing: %v", err)
			}

			if err := schemas.ValidateArtifact(schemaPath, samplePath); err != nil {
				t.Errorf("sample validation failed: %v", err)
			}
		})
	}
}

// TestSchemaRegistry_DirectoryStructure verifies the expected
// directory structure exists in the repo's schemas/ directory
// (SC-005). Each registered type must have a directory with a
// schema file, samples subdirectory, and README.
func TestSchemaRegistry_DirectoryStructure(t *testing.T) {
	schemasDir := repoSchemasDir()

	for _, typeName := range schemas.RegisteredTypeNames() {
		t.Run(typeName, func(t *testing.T) {
			typeDir := filepath.Join(schemasDir, typeName)

			// Directory exists
			info, err := os.Stat(typeDir)
			if err != nil {
				t.Fatalf("type directory missing: %v", err)
			}
			if !info.IsDir() {
				t.Fatal("expected directory, got file")
			}

			// Schema file exists
			schemaPath := filepath.Join(typeDir, "v1.0.0.schema.json")
			if _, err := os.Stat(schemaPath); err != nil {
				t.Errorf("schema file missing: %v", err)
			}

			// Samples directory exists
			samplesDir := filepath.Join(typeDir, "samples")
			if _, err := os.Stat(samplesDir); err != nil {
				t.Errorf("samples directory missing: %v", err)
			}

			// README exists
			readmePath := filepath.Join(typeDir, "README.md")
			if _, err := os.Stat(readmePath); err != nil {
				t.Errorf("README.md missing: %v", err)
			}
		})
	}
}

// TestSchemaRegistry_NoDrift generates schemas to a temp directory
// and compares them against the committed versions. Any difference
// indicates the Go structs changed without regenerating schemas.
func TestSchemaRegistry_NoDrift(t *testing.T) {
	// Generate schemas to temp dir
	tmpDir := t.TempDir()
	if err := schemas.GenerateAll(tmpDir); err != nil {
		t.Fatalf("GenerateAll: %v", err)
	}

	// Compare each generated schema against committed version
	repoDir := repoSchemasDir()
	for _, typeName := range schemas.RegisteredTypeNames() {
		generated := filepath.Join(tmpDir, typeName, "v1.0.0.schema.json")
		committed := filepath.Join(repoDir, typeName, "v1.0.0.schema.json")

		genBytes, err := os.ReadFile(generated)
		if err != nil {
			t.Fatalf("read generated %s: %v", typeName, err)
		}
		comBytes, err := os.ReadFile(committed)
		if err != nil {
			t.Fatalf("read committed %s: %v", typeName, err)
		}

		if !bytes.Equal(genBytes, comBytes) {
			t.Errorf("schema drift detected for %q: committed schema differs from generated. Run GenerateAll to update.", typeName)
		}
	}
}

// handAuthoredSchema identifies a schema that is maintained independently of
// the Go schema generator.
type handAuthoredSchema struct {
	typeName   string
	schemaFile string
	samplesDir string
}

// handAuthoredSchemas lists schemas that need dedicated fixture validation
// because they are not generated from Go structs.
var handAuthoredSchemas = []handAuthoredSchema{
	{typeName: "feedback-triage", schemaFile: "v1.0.0.schema.json"},
	{typeName: "issue-triage", schemaFile: "v1.0.0.schema.json"},
	{typeName: "lesson-proposal", schemaFile: "v1.0.0.schema.json"},
	{typeName: "review-matrix", schemaFile: "v3.schema.json"},
	{typeName: "reviewer-capabilities", schemaFile: "v1.0.0.schema.json"},
	{typeName: "review-dispatch", schemaFile: "v1.0.0.schema.json"},
	{typeName: "review-dispatch-failure", schemaFile: "v1.0.0.schema.json"},
	{typeName: "sibling-repos", schemaFile: "v1.0.0.schema.json"},
	{
		typeName:   "review-verdict-v2",
		schemaFile: filepath.Join("review-verdict", "v2.0.0.schema.json"),
		samplesDir: filepath.Join("review-verdict", "samples", "v2"),
	},
	{
		typeName:   "feedback-triage-v1.1.0",
		schemaFile: filepath.Join("feedback-triage", "v1.1.0.schema.json"),
		samplesDir: filepath.Join("feedback-triage", "samples", "v1.1.0"),
	},
	{
		typeName:   "review-dispatch-v1.1.0",
		schemaFile: filepath.Join("review-dispatch", "v1.1.0.schema.json"),
		samplesDir: filepath.Join("review-dispatch", "samples", "v1.1.0"),
	},
	{
		typeName:   "review-dispatch-v1.2.0",
		schemaFile: filepath.Join("review-dispatch", "v1.2.0.schema.json"),
		samplesDir: filepath.Join("review-dispatch", "samples", "v1.2.0"),
	},
	{
		typeName:   "feedback-triage-v1.2.0",
		schemaFile: filepath.Join("feedback-triage", "v1.2.0.schema.json"),
		samplesDir: filepath.Join("feedback-triage", "samples", "v1.2.0"),
	},
}

func handAuthoredPaths(schemasDir string, handAuthored handAuthoredSchema) (string, string) {
	typeDir := filepath.Join(schemasDir, handAuthored.typeName)
	schemaPath := filepath.Join(typeDir, handAuthored.schemaFile)
	samplesDir := filepath.Join(typeDir, "samples")
	if handAuthored.samplesDir != "" {
		schemaPath = filepath.Join(schemasDir, handAuthored.schemaFile)
		samplesDir = filepath.Join(schemasDir, handAuthored.samplesDir)
	}
	return schemaPath, samplesDir
}

// TestHandAuthoredSchemas_PositiveFixturesValidate validates every positive
// fixture for each hand-authored schema against its schema file.
func TestHandAuthoredSchemas_PositiveFixturesValidate(t *testing.T) {
	schemasDir := repoSchemasDir()

	for _, handAuthored := range handAuthoredSchemas {
		t.Run(handAuthored.typeName, func(t *testing.T) {
			schemaPath, samplesDir := handAuthoredPaths(schemasDir, handAuthored)

			entries, err := os.ReadDir(samplesDir)
			if err != nil {
				t.Fatalf("read samples directory: %v", err)
			}

			var positiveCount int
			for _, entry := range entries {
				if entry.IsDir() || strings.HasPrefix(entry.Name(), "invalid-") || filepath.Ext(entry.Name()) != ".json" {
					continue
				}
				positiveCount++
				fixturePath := filepath.Join(samplesDir, entry.Name())
				if err := schemas.ValidateArtifact(schemaPath, fixturePath); err != nil {
					t.Errorf("positive fixture %s failed validation: %v", entry.Name(), err)
				}
			}

			if positiveCount == 0 {
				t.Error("no positive JSON fixtures found")
			}
		})
	}
}

// TestHandAuthoredSchemas_NegativeFixturesRejected validates that
// invalid sample files are correctly rejected by the schema.
func TestHandAuthoredSchemas_NegativeFixturesRejected(t *testing.T) {
	schemasDir := repoSchemasDir()

	for _, handAuthored := range handAuthoredSchemas {
		schemaPath, samplesDir := handAuthoredPaths(schemasDir, handAuthored)

		if _, err := os.Stat(schemaPath); err != nil {
			t.Fatalf("schema file missing for %s: %v", handAuthored.typeName, err)
		}

		entries, err := os.ReadDir(samplesDir)
		if err != nil {
			t.Fatalf("read samples dir for %s: %v", handAuthored.typeName, err)
		}

		var invalidCount int
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), "invalid-") {
				continue
			}
			invalidCount++

			t.Run(handAuthored.typeName+"/"+entry.Name(), func(t *testing.T) {
				fixturePath := filepath.Join(samplesDir, entry.Name())
				err := schemas.ValidateArtifact(schemaPath, fixturePath)
				if err == nil {
					t.Errorf("expected schema to reject %s, but validation passed", entry.Name())
				}
			})
		}

		if invalidCount == 0 {
			t.Errorf("no invalid-* fixtures found for %s", handAuthored.typeName)
		}
		t.Logf("validated %d negative fixtures for %s", invalidCount, handAuthored.typeName)
	}
}

// TestHandAuthoredSchemas_DirectoryStructure verifies hand-authored
// schemas have the expected directory structure.
func TestHandAuthoredSchemas_DirectoryStructure(t *testing.T) {
	schemasDir := repoSchemasDir()

	for _, handAuthored := range handAuthoredSchemas {
		t.Run(handAuthored.typeName, func(t *testing.T) {
			typeDir := filepath.Join(schemasDir, handAuthored.typeName)
			if handAuthored.samplesDir != "" {
				typeDir = filepath.Join(schemasDir, filepath.Dir(handAuthored.schemaFile))
			}

			info, err := os.Stat(typeDir)
			if err != nil {
				t.Fatalf("type directory missing: %v", err)
			}
			if !info.IsDir() {
				t.Fatal("expected directory, got file")
			}

			schemaPath, samplesDir := handAuthoredPaths(schemasDir, handAuthored)
			if _, err := os.Stat(schemaPath); err != nil {
				t.Errorf("schema file missing: %v", err)
			}

			if _, err := os.Stat(samplesDir); err != nil {
				t.Errorf("samples directory missing: %v", err)
			}

			readmePath := filepath.Join(typeDir, "README.md")
			if _, err := os.Stat(readmePath); err != nil {
				t.Errorf("README.md missing: %v", err)
			}
		})
	}
}

// TestFeedbackTriageSchema_MinorVersionCompatibility verifies the
// feedback-triage 1.1.0 schema is a strict superset of 1.0.0 (issue
// #999): every 1.0.0 artifact still validates under 1.1.0, and the
// 1.1.0 file and reply decisions stay invalid under 1.0.0, so a 1.0.0
// reader keeps rejecting values it cannot interpret instead of
// misreading them.
func TestFeedbackTriageSchema_MinorVersionCompatibility(t *testing.T) {
	schemasDir := repoSchemasDir()
	v100 := filepath.Join(schemasDir, "feedback-triage", "v1.0.0.schema.json")
	v110 := filepath.Join(schemasDir, "feedback-triage", "v1.1.0.schema.json")

	v100Samples := filepath.Join(schemasDir, "feedback-triage", "samples")
	entries, err := os.ReadDir(v100Samples)
	if err != nil {
		t.Fatalf("read 1.0.0 samples: %v", err)
	}
	var checked int
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), "invalid-") || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		checked++
		if err := schemas.ValidateArtifact(v110, filepath.Join(v100Samples, entry.Name())); err != nil {
			t.Errorf("1.0.0 sample %s must validate under 1.1.0: %v", entry.Name(), err)
		}
	}
	if checked == 0 {
		t.Fatal("no 1.0.0 positive samples found")
	}

	v110Sample := filepath.Join(schemasDir, "feedback-triage", "samples", "v1.1.0", "sample-feedback-triage.json")
	if err := schemas.ValidateArtifact(v100, v110Sample); err == nil {
		t.Error("1.0.0 schema must reject the 1.1.0 file and reply decisions")
	}

	data, err := os.ReadFile(v110)
	if err != nil {
		t.Fatalf("read 1.1.0 schema: %v", err)
	}
	var doc struct {
		Properties struct {
			Items struct {
				Items struct {
					Properties map[string]struct {
						Enum []string `json:"enum"`
					} `json:"properties"`
				} `json:"items"`
			} `json:"items"`
			Summary struct {
				Properties map[string]json.RawMessage `json:"properties"`
				Required   []string                   `json:"required"`
			} `json:"summary"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse 1.1.0 schema: %v", err)
	}
	decisions := strings.Join(doc.Properties.Items.Items.Properties["decision"].Enum, ",")
	if decisions != "accept,modify,reject,ask,file,reply" {
		t.Errorf("1.1.0 decision enum = %q, want accept,modify,reject,ask,file,reply", decisions)
	}
	for _, count := range []string{"filed", "replied"} {
		if _, ok := doc.Properties.Summary.Properties[count]; !ok {
			t.Errorf("1.1.0 summary missing %q", count)
		}
		for _, required := range doc.Properties.Summary.Required {
			if required == count {
				t.Errorf("1.1.0 summary %q must stay optional (minor version)", count)
			}
		}
	}
}

// TestFeedbackTriageSchema_V120Compatibility verifies the
// feedback-triage 1.2.0 schema is a strict superset of 1.1.0
// (triage-dispatch-link, FTA-FR-009): every 1.1.0 and 1.0.0 artifact
// still validates under 1.2.0, the dispatch_correlation_id and
// head_sha fields stay optional, and 1.1.0 rejects them.
func TestFeedbackTriageSchema_V120Compatibility(t *testing.T) {
	schemasDir := repoSchemasDir()
	v110 := filepath.Join(schemasDir, "feedback-triage", "v1.1.0.schema.json")
	v120 := filepath.Join(schemasDir, "feedback-triage", "v1.2.0.schema.json")

	var checked int
	for _, dir := range []string{
		filepath.Join(schemasDir, "feedback-triage", "samples"),
		filepath.Join(schemasDir, "feedback-triage", "samples", "v1.1.0"),
	} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read samples %s: %v", dir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || strings.HasPrefix(entry.Name(), "invalid-") || filepath.Ext(entry.Name()) != ".json" {
				continue
			}
			checked++
			if err := schemas.ValidateArtifact(v120, filepath.Join(dir, entry.Name())); err != nil {
				t.Errorf("sample %s must validate under 1.2.0: %v", filepath.Join(dir, entry.Name()), err)
			}
		}
	}
	if checked < 2 {
		t.Fatalf("checked %d earlier positive samples, want at least 2", checked)
	}

	v120Sample := filepath.Join(schemasDir, "feedback-triage", "samples", "v1.2.0", "sample-feedback-triage.json")
	if err := schemas.ValidateArtifact(v110, v120Sample); err == nil {
		t.Error("1.1.0 schema must reject dispatch_correlation_id and head_sha")
	}

	data, err := os.ReadFile(v120)
	if err != nil {
		t.Fatalf("read 1.2.0 schema: %v", err)
	}
	var doc struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Required   []string                   `json:"required"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse 1.2.0 schema: %v", err)
	}
	for _, field := range []string{"dispatch_correlation_id", "head_sha"} {
		if _, ok := doc.Properties[field]; !ok {
			t.Errorf("1.2.0 payload missing %q", field)
		}
		for _, required := range doc.Required {
			if required == field {
				t.Errorf("1.2.0 %q must stay optional (minor version)", field)
			}
		}
	}
}

// TestReviewMatrixSchema_RepositoryPolicyValidates verifies the repository's
// own .uf/review-matrix.yaml — a project extension point that MAY diverge
// from the embedded canonical policy — still satisfies the v3 schema.
func TestReviewMatrixSchema_RepositoryPolicyValidates(t *testing.T) {
	schemasDir := repoSchemasDir()
	schemaData, err := os.ReadFile(filepath.Join(schemasDir, "review-matrix", "v3.schema.json"))
	if err != nil {
		t.Fatalf("read review matrix schema: %v", err)
	}
	matrixData, err := os.ReadFile(filepath.Join(schemasDir, "..", ".uf", "review-matrix.yaml"))
	if err != nil {
		t.Fatalf("read repository review matrix: %v", err)
	}
	var matrix map[string]interface{}
	if err := yaml.Unmarshal(matrixData, &matrix); err != nil {
		t.Fatalf("parse repository review matrix YAML: %v", err)
	}
	matrixJSON, err := json.Marshal(matrix)
	if err != nil {
		t.Fatalf("convert repository review matrix to JSON: %v", err)
	}
	if err := schemas.ValidateBytes(schemaData, matrixJSON); err != nil {
		t.Fatalf("repository review matrix validation failed: %v", err)
	}
}

// TestReviewMatrixSchema_CanonicalPolicyValidates verifies the checked-in YAML
// policy with the same schema used for JSON fixtures.
func TestReviewMatrixSchema_CanonicalPolicyValidates(t *testing.T) {
	schemasDir := repoSchemasDir()
	schemaPath := filepath.Join(schemasDir, "review-matrix", "v3.schema.json")
	// The canonical policy is the embedded scaffold asset; the repository's
	// .uf/ copy is a project extension point validated separately below.
	matrixPath := filepath.Join(schemasDir, "..", "internal", "scaffold", "assets", "uf", "review-matrix.yaml")

	schemaData, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read review matrix schema: %v", err)
	}
	matrixData, err := os.ReadFile(matrixPath)
	if err != nil {
		t.Fatalf("read canonical review matrix: %v", err)
	}

	var matrix map[string]interface{}
	if err := yaml.Unmarshal(matrixData, &matrix); err != nil {
		t.Fatalf("parse canonical review matrix YAML: %v", err)
	}
	matrixJSON, err := json.Marshal(matrix)
	if err != nil {
		t.Fatalf("convert canonical review matrix to JSON: %v", err)
	}
	if err := schemas.ValidateBytes(schemaData, matrixJSON); err != nil {
		t.Fatalf("canonical review matrix validation failed: %v", err)
	}

	profiles, ok := matrix["profiles"].(map[string]interface{})
	if !ok {
		t.Fatal("canonical profiles are not an object")
	}
	wantProfiles := []string{"lightweight", "standard", "heavy"}
	for _, profileName := range wantProfiles {
		profile, ok := profiles[profileName].(map[string]interface{})
		if !ok {
			t.Errorf("profile %q is not an object", profileName)
			continue
		}
		gotModel := profile["model"]
		switch gotModel.(type) {
		case string:
		case map[string]interface{}:
		case nil:
		default:
			t.Errorf("profile %q model = %T (%v), want string, map, or nil", profileName, gotModel, gotModel)
		}
	}
}

// TestReviewMatrixSchema_ExplicitRunsAndHostAbsence verifies that positive
// fixtures retain the contract scenarios they are intended to exercise.
func TestReviewMatrixSchema_ExplicitRunsAndHostAbsence(t *testing.T) {
	samplesDir := filepath.Join(repoSchemasDir(), "review-matrix", "samples")
	explicitPath := filepath.Join(samplesDir, "sample-review-matrix.json")
	explicitData, err := os.ReadFile(explicitPath)
	if err != nil {
		t.Fatalf("read explicit-runs fixture: %v", err)
	}

	var explicit struct {
		Profiles map[string]struct {
			Variant string `json:"variant"`
		} `json:"profiles"`
		Runs map[string]map[string][]struct {
			Profile string `json:"profile"`
			Model   string `json:"model"`
			Variant string `json:"variant"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(explicitData, &explicit); err != nil {
		t.Fatalf("parse explicit-runs fixture: %v", err)
	}

	runs := explicit.Runs["code"]["divisor-adversary"]
	if len(runs) != 2 {
		t.Fatalf("ordered explicit runs count = %d, want 2", len(runs))
	}
	if runs[0].Profile != "standard" || runs[0].Variant != "low" {
		t.Errorf("first run = profile %q variant %q, want standard/low", runs[0].Profile, runs[0].Variant)
	}
	if runs[1].Model != "opencode-go/grok-4.7" || runs[1].Variant != "high" {
		t.Errorf("second run = model %q variant %q, want opencode-go/grok-4.7/high", runs[1].Model, runs[1].Variant)
	}
	if got := explicit.Profiles["standard"].Variant; got != "high" || got == runs[0].Variant {
		t.Errorf("profile variant = %q and run variant = %q, want high overridden by low", got, runs[0].Variant)
	}

	hostPath := filepath.Join(samplesDir, "valid-host-fallback-absence.json")
	hostData, err := os.ReadFile(hostPath)
	if err != nil {
		t.Fatalf("read host-fallback fixture: %v", err)
	}
	var host struct {
		Advisor map[string][]string         `json:"advisor"`
		Runs    map[string]map[string][]any `json:"runs"`
	}
	if err := json.Unmarshal(hostData, &host); err != nil {
		t.Fatalf("parse host-fallback fixture: %v", err)
	}
	for mode, agents := range host.Advisor {
		for _, agent := range agents {
			if agent == "divisor-testing" {
				t.Errorf("host-fallback fixture unexpectedly configures divisor-testing in advisor mode %q", mode)
			}
		}
	}
	for mode, agentRuns := range host.Runs {
		if _, configured := agentRuns["divisor-testing"]; configured {
			t.Errorf("host-fallback fixture unexpectedly configures divisor-testing runs in mode %q", mode)
		}
	}
}

// TestReviewMatrixSchema_ModelPatternMatchesModelMatrix verifies that the
// review-matrix schemas accept the same model ids as the model matrix, so
// a model valid in one policy file is valid in the other.
func TestReviewMatrixSchema_ModelPatternMatchesModelMatrix(t *testing.T) {
	defPattern := func(schema, file, def string) string {
		path := filepath.Join(repoSchemasDir(), schema, file)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read schema: %v", err)
		}
		var doc struct {
			Defs map[string]struct {
				Pattern string `json:"pattern"`
			} `json:"$defs"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		pattern := doc.Defs[def].Pattern
		if pattern == "" {
			t.Fatalf("%s has no $defs.%s pattern", path, def)
		}
		return pattern
	}

	want := defPattern("model-matrix", "v1.schema.json", "profileModel")
	for _, version := range []string{"v2", "v3"} {
		if got := defPattern("review-matrix", version+".schema.json", "model"); got != want {
			t.Errorf("review-matrix %s model pattern = %q, want the model-matrix pattern %q", version, got, want)
		}
	}
}

// isSchemaFile returns true if the path ends with .schema.json.
func isSchemaFile(path string) bool {
	return strings.HasSuffix(path, ".schema.json")
}

// TestReviewDispatchSchema_V110Compatibility verifies the
// review-dispatch 1.1.0 schema is a strict superset of 1.0.0
// (finding-action-verdict, FAV-FR-004): every 1.0.0 artifact still
// validates under 1.1.0, the action, value_reason and effort fields
// stay optional, and 1.0.0 rejects them.
func TestReviewDispatchSchema_V110Compatibility(t *testing.T) {
	schemasDir := repoSchemasDir()
	v100 := filepath.Join(schemasDir, "review-dispatch", "v1.0.0.schema.json")
	v110 := filepath.Join(schemasDir, "review-dispatch", "v1.1.0.schema.json")

	dir := filepath.Join(schemasDir, "review-dispatch", "samples")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read 1.0.0 samples: %v", err)
	}
	var checked int
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), "invalid-") || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		checked++
		if err := schemas.ValidateArtifact(v110, filepath.Join(dir, entry.Name())); err != nil {
			t.Errorf("1.0.0 sample %s must validate under 1.1.0: %v", entry.Name(), err)
		}
	}
	if checked == 0 {
		t.Fatal("no 1.0.0 positive samples found")
	}

	v110Sample := filepath.Join(dir, "v1.1.0", "sample-review-dispatch.json")
	if err := schemas.ValidateArtifact(v100, v110Sample); err == nil {
		t.Error("1.0.0 schema must reject the 1.1.0 verdict fields")
	}

	data, err := os.ReadFile(v110)
	if err != nil {
		t.Fatalf("read 1.1.0 schema: %v", err)
	}
	var doc struct {
		Defs map[string]struct {
			Required   []string                   `json:"required"`
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse 1.1.0 schema: %v", err)
	}
	for _, def := range []string{"runFinding", "consolidatedFinding"} {
		for _, field := range []string{"action", "value_reason", "effort"} {
			if _, ok := doc.Defs[def].Properties[field]; !ok {
				t.Errorf("1.1.0 %s missing %q", def, field)
			}
			for _, required := range doc.Defs[def].Required {
				if required == field {
					t.Errorf("1.1.0 %s %q must stay optional (minor version)", def, field)
				}
			}
		}
	}
}

// TestReviewDispatchSchema_V120Compatibility verifies the
// review-dispatch 1.2.0 schema is a strict superset of 1.1.0
// (opencode_version, port-review-dispatch-v1-v2 UF-FR-017): every
// 1.1.0 and 1.0.0 artifact still validates under 1.2.0, the field
// stays optional with a leading-digit pattern, and 1.1.0 rejects it.
func TestReviewDispatchSchema_V120Compatibility(t *testing.T) {
	schemasDir := repoSchemasDir()
	v100 := filepath.Join(schemasDir, "review-dispatch", "v1.0.0.schema.json")
	v110 := filepath.Join(schemasDir, "review-dispatch", "v1.1.0.schema.json")
	v120 := filepath.Join(schemasDir, "review-dispatch", "v1.2.0.schema.json")

	dir := filepath.Join(schemasDir, "review-dispatch", "samples")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read 1.0.0 samples: %v", err)
	}
	var checked int
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), "invalid-") || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		checked++
		if err := schemas.ValidateArtifact(v120, filepath.Join(dir, entry.Name())); err != nil {
			t.Errorf("1.0.0 sample %s must validate under 1.2.0: %v", entry.Name(), err)
		}
	}
	if checked == 0 {
		t.Fatal("no 1.0.0 positive samples found")
	}

	v110Dir := filepath.Join(dir, "v1.1.0")
	v110Entries, err := os.ReadDir(v110Dir)
	if err != nil {
		t.Fatalf("read 1.1.0 samples: %v", err)
	}
	for _, entry := range v110Entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), "invalid-") || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		if err := schemas.ValidateArtifact(v120, filepath.Join(v110Dir, entry.Name())); err != nil {
			t.Errorf("1.1.0 sample %s must validate under 1.2.0: %v", entry.Name(), err)
		}
	}

	v120Sample := filepath.Join(dir, "v1.2.0", "sample-review-dispatch.json")
	if err := schemas.ValidateArtifact(v110, v120Sample); err == nil {
		t.Error("1.1.0 schema must reject the 1.2.0 opencode_version field")
	}
	if err := schemas.ValidateArtifact(v100, v120Sample); err == nil {
		t.Error("1.0.0 schema must reject the 1.2.0 opencode_version field")
	}

	data, err := os.ReadFile(v120)
	if err != nil {
		t.Fatalf("read 1.2.0 schema: %v", err)
	}
	var doc struct {
		Required   []string                   `json:"required"`
		Properties map[string]json.RawMessage `json:"properties"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse 1.2.0 schema: %v", err)
	}
	field, ok := doc.Properties["opencode_version"]
	if !ok {
		t.Fatal("1.2.0 payload missing opencode_version")
	}
	var spec struct {
		Pattern string `json:"pattern"`
	}
	if err := json.Unmarshal(field, &spec); err != nil {
		t.Fatalf("parse opencode_version property: %v", err)
	}
	if spec.Pattern != "^[0-9]" {
		t.Errorf("opencode_version pattern = %q, want ^[0-9]", spec.Pattern)
	}
	for _, required := range doc.Required {
		if required == "opencode_version" {
			t.Error("opencode_version must stay optional (minor version)")
		}
	}
}
