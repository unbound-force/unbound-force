package schemas

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

// disabledBaseMatrix is the minimal v3-valid review matrix every disabled
// validation case extends. Appending (or omitting) a `disabled` snippet to
// this skeleton isolates each case to the disabled contract, so a failure
// names the disabled shape under test rather than unrelated matrix fields.
const disabledBaseMatrix = `version: 3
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

// disabledValidationFixtures loads the registry v3 review-matrix schema and
// the canonical embedded reviewer-capabilities manifest that
// ValidateReviewMatrix's two passes check a disabled entry against: the
// schema pass enforces shape, pattern, uniqueness, and list size
// (specs/038 FR-002), and the enrollment pass enforces shipped
// review-capable membership (FR-002/FR-010). The registry schema is
// byte-identical to the embedded scaffold mirror (drift-enforced), so the
// tests read the registry copy (specs/038 T009).
func disabledValidationFixtures(t *testing.T) (schemaData, capabilitiesData []byte) {
	t.Helper()
	schemaData, err := os.ReadFile(filepath.Join("..", "..", "schemas", "review-matrix", "v3.schema.json"))
	if err != nil {
		t.Fatalf("read review matrix schema: %v", err)
	}
	capabilitiesData, err = os.ReadFile(filepath.Join(
		"..", "..", "internal", "scaffold", "assets", "uf", "reviewer-capabilities.yaml"))
	if err != nil {
		t.Fatalf("read canonical reviewer capabilities: %v", err)
	}
	return schemaData, capabilitiesData
}

// TestValidateReviewMatrix_DisabledValidShapes verifies that every disabled
// shape the v3 schema admits passes full validation (schema pass plus
// enrollment): the flat list, the per-mode map, and the empty forms — an
// empty flat list, an empty per-mode list, a per-mode map naming no modes,
// and an absent disabled key (specs/038 FR-001, T009).
func TestValidateReviewMatrix_DisabledValidShapes(t *testing.T) {
	schemaData, capabilitiesData := disabledValidationFixtures(t)

	cases := []struct {
		name     string
		disabled string
	}{
		{name: "flat list", disabled: "disabled: [divisor-curator]\n"},
		{name: "flat list with several entries", disabled: "disabled:\n  - divisor-adversary\n  - divisor-sre\n"},
		{name: "per-mode map", disabled: "disabled:\n  code:\n    - divisor-curator\n  triage:\n    - divisor-testing\n"},
		{name: "empty flat list", disabled: "disabled: []\n"},
		{name: "empty per-mode list", disabled: "disabled:\n  code: []\n"},
		// The per-mode branch requires no mode key, so a map naming no
		// modes validates and suppresses nothing.
		{name: "per-mode map without modes", disabled: "disabled: {}\n"},
		{name: "absent disabled key", disabled: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			matrix := []byte(disabledBaseMatrix + tc.disabled)
			if err := ValidateReviewMatrix(schemaData, matrix, capabilitiesData); err != nil {
				t.Errorf("expected valid, got: %v", err)
			}
		})
	}
}

// TestValidateReviewMatrix_DisabledInvalidShapes verifies the schema pass
// rejects every malformed disabled shape the spec forbids (specs/038
// FR-002), with an error that names the offending entry: the JSON pointer
// locates it (`/disabled/<index>` or `/disabled/<mode>`) and the message
// quotes the offending value where one exists. Fixture values mirror
// specs/038-merge-shipped-reviewers-into-matrix/contracts/
// review-matrix-disabled.json and the T007 samples.
func TestValidateReviewMatrix_DisabledInvalidShapes(t *testing.T) {
	schemaData, capabilitiesData := disabledValidationFixtures(t)

	// overlongName is one character past the agentName pattern's 63-char
	// ceiling; overlongList carries one entry past agentArray's maxItems
	// of 32, with distinct pattern-valid names so only the size fails.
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
			name:     "disabled is a scalar",
			disabled: "disabled: not-a-list\n",
			want:     []string{"at '/disabled': got string, want array"},
		},
		{
			name:     "per-mode value is a scalar",
			disabled: "disabled:\n  code: not-a-list\n",
			want:     []string{"at '/disabled/code': got string, want array"},
		},
		{
			name:     "mixed shape: map inside flat list",
			disabled: "disabled:\n  - divisor-curator\n  - code:\n      - divisor-curator\n",
			want:     []string{"at '/disabled/1': got object, want string"},
		},
		{
			name:     "duplicate flat entries",
			disabled: "disabled:\n  - divisor-curator\n  - divisor-curator\n",
			want:     []string{"at '/disabled': items at 0 and 1 are equal"},
		},
		{
			name:     "duplicate per-mode entries",
			disabled: "disabled:\n  code:\n    - divisor-curator\n    - divisor-curator\n",
			want:     []string{"at '/disabled/code': items at 0 and 1 are equal"},
		},
		{
			name:     "empty string entry",
			disabled: "disabled:\n  - ''\n",
			want:     []string{"at '/disabled/0': '' does not match pattern '^divisor-[a-z0-9-]{1,63}$'"},
		},
		{
			name:     "null entry",
			disabled: "disabled:\n  - null\n",
			want:     []string{"at '/disabled/0': got null, want string"},
		},
		{
			name:     "wrong-case name",
			disabled: "disabled:\n  - Divisor-Curator\n",
			want:     []string{"at '/disabled/0': 'Divisor-Curator' does not match pattern '^divisor-[a-z0-9-]{1,63}$'"},
		},
		{
			name:     "overlong name",
			disabled: "disabled:\n  - " + overlongName + "\n",
			want: []string{
				"at '/disabled/0': '" + overlongName + "' does not match pattern",
				"pattern '^divisor-[a-z0-9-]{1,63}$'",
			},
		},
		{
			name:     "list longer than 32 entries",
			disabled: overlongList.String(),
			want:     []string{"at '/disabled': maxItems: got 33, want 32"},
		},
		{
			name:     "unknown mode key",
			disabled: "disabled:\n  codez:\n    - divisor-curator\n",
			want:     []string{"additional properties 'codez' not allowed"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			matrix := []byte(disabledBaseMatrix + tc.disabled)
			err := ValidateReviewMatrix(schemaData, matrix, capabilitiesData)
			if err == nil {
				t.Fatal("expected validation error, got nil")
			}
			for _, want := range tc.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error = %q, want substring %q", err, want)
				}
			}
		})
	}
}

// TestValidateReviewMatrix_DisabledEnrollment verifies the shipped-
// enrollment membership check (specs/038 FR-002/FR-010, T009): after the
// schema pass accepts a disabled shape, every entry MUST name a currently
// shipped review-capable persona. Pattern-valid but unshipped names, and
// shipped content-capable personas that never enroll as reviewers, are
// rejected with one error per offending entry — each naming the entry and
// its matrix locator — and several violations are reported together in
// declaration order, joined with "; ".
func TestValidateReviewMatrix_DisabledEnrollment(t *testing.T) {
	schemaData, capabilitiesData := disabledValidationFixtures(t)

	cases := []struct {
		name     string
		disabled string
		want     string
	}{
		{
			name:     "unknown flat entry",
			disabled: "disabled:\n  - divisor-curator\n  - divisor-performance\n",
			want:     "unknown shipped reviewer: 'divisor-performance' (disabled[1])",
		},
		{
			name:     "unknown per-mode entry",
			disabled: "disabled:\n  triage:\n    - divisor-performance\n",
			want:     "unknown shipped reviewer: 'divisor-performance' (disabled[triage][0])",
		},
		{
			name:     "shipped content-capable persona is not review-capable",
			disabled: "disabled:\n  - divisor-herald\n",
			want:     "unknown shipped reviewer: 'divisor-herald' (disabled[0])",
		},
		{
			name: "several unknown entries named together",
			disabled: "disabled:\n" +
				"  code:\n" +
				"    - divisor-curator\n" +
				"    - divisor-performance\n" +
				"  triage:\n" +
				"    - divisor-retired\n",
			want: "unknown shipped reviewer: 'divisor-performance' (disabled[code][1]); " +
				"unknown shipped reviewer: 'divisor-retired' (disabled[triage][0])",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			matrix := []byte(disabledBaseMatrix + tc.disabled)
			err := ValidateReviewMatrix(schemaData, matrix, capabilitiesData)
			if err == nil {
				t.Fatal("expected unknown disabled entry to be rejected")
			}
			if got := err.Error(); got != tc.want {
				t.Errorf("error = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestValidateReviewMatrix_DisabledFlatEntryInsidePerModeMap pins the
// inverse of the mixed-shape case (specs/038 FR-002, the edge case
// "MUST reject a mix where the same key mixes types at the wrong
// level", task T023): a flat-form agent name used where a per-mode key
// belongs — the per-mode branch's closed mode-key set is the oneOf
// boundary that rejects it, the same mechanism as the unknown-mode
// case, but with an agent identity as the misplaced key. The error
// must name the offending key so the reader sees which entry sits at
// the wrong level.
func TestValidateReviewMatrix_DisabledFlatEntryInsidePerModeMap(t *testing.T) {
	schemaData, capabilitiesData := disabledValidationFixtures(t)

	// divisor-curator is a valid agent identity placed at a mode key's
	// position: the per-mode branch rejects the unknown key, and the
	// flat branch rejects the object shape, so the oneOf fails closed.
	matrix := []byte(disabledBaseMatrix + "disabled:\n  divisor-curator:\n    - divisor-testing\n")
	err := ValidateReviewMatrix(schemaData, matrix, capabilitiesData)
	if err == nil {
		t.Fatal("expected validation error for a flat-form agent name used as a per-mode key, got nil")
	}
	if !strings.Contains(err.Error(), "additional properties 'divisor-curator' not allowed") {
		t.Errorf("error = %q, want it to name the misplaced key 'divisor-curator'", err)
	}
}

// TestReviewModes_ParityAcrossLanguageDefinitions pins T052 (specs/038
// plan "Mode-list single source"): the four-mode enumeration exists in
// three language-local copies — reviewMatrixModeOrder in this package
// (private because internal/schemas cannot import internal/scaffold
// without an import cycle), ReviewModes in internal/scaffold/
// review_matrix_disabled.go, and REVIEW_MODES in
// .opencode/lib/review-matrix-disabled.ts — and is change-controlled
// as one logical source. The three extracted values are compared
// pairwise, so any single divergent copy is named in both of its
// mismatched pairs while a new mode landing in all three copies in
// one change keeps the test green. The sibling files are parsed, not
// regex-guessed: the Go copy through go/parser + go/ast (the actual
// string-literal elements of ReviewModes' return value), the
// TypeScript copy through a strict extraction of the REVIEW_MODES
// array literal. Every extraction failure is fatal — a divergent,
// missing, or reshaped copy MUST fail the test, never skip or
// silently pass.
func TestReviewModes_ParityAcrossLanguageDefinitions(t *testing.T) {
	sites := []struct {
		name  string
		modes func(*testing.T) []string
	}{
		{
			name:  "reviewMatrixModeOrder (internal/schemas/validate.go)",
			modes: func(*testing.T) []string { return reviewMatrixModeOrder },
		},
		{
			name: "ReviewModes (internal/scaffold/review_matrix_disabled.go)",
			modes: func(t *testing.T) []string {
				return reviewModesFromGoSource(t, filepath.Join("..", "..", "internal", "scaffold", "review_matrix_disabled.go"))
			},
		},
		{
			name: "REVIEW_MODES (.opencode/lib/review-matrix-disabled.ts)",
			modes: func(t *testing.T) []string {
				return reviewModesFromTSSource(t, filepath.Join("..", "..", ".opencode", "lib", "review-matrix-disabled.ts"))
			},
		},
	}

	extracted := make([][]string, len(sites))
	for i, site := range sites {
		extracted[i] = site.modes(t)
	}
	for i := range sites {
		for j := i + 1; j < len(sites); j++ {
			if !slices.Equal(extracted[i], extracted[j]) {
				t.Errorf("T052 parity: %s = %v diverges from %s = %v; the review-mode enumeration is one logical source, so a new mode MUST land in all three copies in one change (specs/038 plan Mode-list single source)",
					sites[i].name, extracted[i], sites[j].name, extracted[j])
			}
		}
	}
}

// reviewModesFromGoSource parses the Go sibling that single-sources
// the mode list for internal/scaffold's consumers and extracts the
// string-literal elements of ReviewModes' return value. It uses
// go/parser rather than substring matching so a refactored
// declaration — a package-level variable, a non-literal element, a
// renamed function — fails closed instead of silently passing.
func reviewModesFromGoSource(t *testing.T, path string) []string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("T052 parity: read Go sibling %s: %v", path, err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		t.Fatalf("T052 parity: parse Go sibling %s: %v", path, err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "ReviewModes" || fn.Body == nil {
			continue
		}
		var modes []string
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			ret, ok := n.(*ast.ReturnStmt)
			if !ok {
				return true
			}
			for _, result := range ret.Results {
				lit, ok := result.(*ast.CompositeLit)
				if !ok {
					continue
				}
				array, ok := lit.Type.(*ast.ArrayType)
				if !ok {
					continue
				}
				if elt, ok := array.Elt.(*ast.Ident); !ok || elt.Name != "string" {
					continue
				}
				for _, elem := range lit.Elts {
					basic, ok := elem.(*ast.BasicLit)
					if !ok || basic.Kind != token.STRING {
						t.Fatalf("T052 parity: ReviewModes in %s returns a []string with a non-literal element; update the parity extraction for the new shape", path)
					}
					value, err := strconv.Unquote(basic.Value)
					if err != nil {
						t.Fatalf("T052 parity: unquote ReviewModes element %s in %s: %v", basic.Value, path, err)
					}
					modes = append(modes, value)
				}
			}
			return true
		})
		if len(modes) == 0 {
			t.Fatalf("T052 parity: ReviewModes in %s no longer returns a []string literal; update the parity extraction for the new shape", path)
		}
		return modes
	}
	t.Fatalf("T052 parity: no ReviewModes function found in %s", path)
	return nil
}

// reviewModesFromTSSource extracts the string-literal elements of the
// REVIEW_MODES array declaration in the TypeScript sibling. Go's
// stdlib has no TypeScript parser, so the extraction is bounded and
// strict rather than a regex guess at mode names: it locates the
// exported const declaration, requires the bracket-delimited array
// literal that follows, and accepts only quoted elements. Any
// deviation — a missing declaration, an unbalanced bracket, an
// unquoted or empty element — fails closed naming the file.
func reviewModesFromTSSource(t *testing.T, path string) []string {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("T052 parity: read TypeScript sibling %s: %v", path, err)
	}
	const marker = "export const REVIEW_MODES"
	decl := strings.Index(string(src), marker)
	if decl < 0 {
		t.Fatalf("T052 parity: %s no longer declares %q; update the parity extraction for the new shape", path, marker)
	}
	rest := string(src[decl+len(marker):])
	open := strings.Index(rest, "[")
	closeIdx := strings.Index(rest, "]")
	if open < 0 || closeIdx < open {
		t.Fatalf("T052 parity: REVIEW_MODES in %s no longer initializes from a bracketed array literal", path)
	}
	var modes []string
	for _, raw := range strings.Split(rest[open+1:closeIdx], ",") {
		element := strings.TrimSpace(raw)
		if len(element) < 2 || !strings.HasPrefix(element, `"`) || !strings.HasSuffix(element, `"`) {
			t.Fatalf("T052 parity: REVIEW_MODES in %s has a non-quoted element %q; update the parity extraction for the new shape", path, raw)
		}
		modes = append(modes, element[1:len(element)-1])
	}
	return modes
}
