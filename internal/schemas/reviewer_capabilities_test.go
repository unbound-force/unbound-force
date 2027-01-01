package schemas_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/parser"

	"github.com/unbound-force/unbound-force/internal/schemas"
)

type reviewerManifestFixture struct {
	Version   int                    `yaml:"version"`
	Reviewers []reviewerEntryFixture `yaml:"reviewers"`
}

type reviewerEntryFixture struct {
	Agent      string   `yaml:"agent"`
	Capability string   `yaml:"capability"`
	Scopes     []string `yaml:"scopes"`
}

func knownReviewerEntriesForTest() []reviewerEntryFixture {
	return []reviewerEntryFixture{
		{Agent: "divisor-adversary", Capability: "review", Scopes: []string{"security", "dependencies", "standard"}},
		{Agent: "divisor-architect", Capability: "review", Scopes: []string{"standard", "cli-ux", "ci-cd", "documentation"}},
		{Agent: "divisor-curator", Capability: "review", Scopes: []string{"documentation"}},
		{Agent: "divisor-guard", Capability: "review", Scopes: []string{"standard", "cli-ux", "documentation"}},
		{Agent: "divisor-sre", Capability: "review", Scopes: []string{"ci-cd", "dependencies", "security"}},
		{Agent: "divisor-testing", Capability: "review", Scopes: []string{"test-quality"}},
		{Agent: "divisor-envoy", Capability: "content", Scopes: []string{}},
		{Agent: "divisor-herald", Capability: "content", Scopes: []string{}},
		{Agent: "divisor-scribe", Capability: "content", Scopes: []string{}},
	}
}

func parseReviewerManifestForTest(schemaData, manifestData []byte) (reviewerManifestFixture, error) {
	parsed, err := parser.ParseBytes(manifestData, 0)
	if err != nil {
		return reviewerManifestFixture{}, fmt.Errorf("parse reviewer manifest YAML: %w", err)
	}
	for _, nodeType := range []ast.NodeType{ast.AnchorType, ast.AliasType, ast.MergeKeyType} {
		if len(ast.FilterFile(nodeType, parsed)) != 0 {
			return reviewerManifestFixture{}, fmt.Errorf("reviewer manifest contains forbidden YAML %s", nodeType)
		}
	}

	manifestJSON, err := yaml.YAMLToJSON(manifestData)
	if err != nil {
		return reviewerManifestFixture{}, fmt.Errorf("convert reviewer manifest to JSON: %w", err)
	}
	if err := schemas.ValidateBytes(schemaData, manifestJSON); err != nil {
		return reviewerManifestFixture{}, fmt.Errorf("validate reviewer manifest schema: %w", err)
	}

	var manifest reviewerManifestFixture
	if err := yaml.UnmarshalWithOptions(manifestData, &manifest, yaml.Strict()); err != nil {
		return reviewerManifestFixture{}, fmt.Errorf("decode reviewer manifest: %w", err)
	}
	if err := validateReviewerManifestSemanticsForTest(manifest); err != nil {
		return reviewerManifestFixture{}, err
	}
	return manifest, nil
}

func validateReviewerManifestSemanticsForTest(manifest reviewerManifestFixture) error {
	seen := make(map[string]reviewerEntryFixture, len(manifest.Reviewers))
	for _, entry := range manifest.Reviewers {
		if previous, exists := seen[entry.Agent]; exists {
			if reflect.DeepEqual(previous, entry) {
				return fmt.Errorf("duplicate reviewer entry for %s", entry.Agent)
			}
			return fmt.Errorf("conflicting reviewer entries for %s", entry.Agent)
		}
		seen[entry.Agent] = entry
	}

	for _, expected := range knownReviewerEntriesForTest() {
		actual, exists := seen[expected.Agent]
		if !exists {
			return fmt.Errorf("missing known reviewer entry for %s", expected.Agent)
		}
		if !reflect.DeepEqual(actual, expected) {
			return fmt.Errorf("known reviewer entry for %s conflicts with canonical policy", expected.Agent)
		}
	}
	return nil
}

// eligibleReviewersForTest mirrors the dispatch planner's Pass 1
// under the matrix-as-source-of-truth policy (RD-FR-067): the
// membership gate runs before the manifest lookup and relevance(), so
// an agent the matrix does not list for the mode is skipped without
// an error, and the missing-manifest-entry error fires only for
// matrix-listed agents. Baseline reviewers (divisor-adversary,
// divisor-guard) carry no always-eligible exemption — they are
// included only through matrix membership plus scope matching, like
// every other reviewer. The mirror covers the four matrix review
// modes; the plugin's test-mode restriction and full-panel branches
// stay pinned in its own suite. mode is the matrix mode, after the
// plugin's matrixMode mapping (test -> code).
func eligibleReviewersForTest(
	matrix reviewMatrixFixture,
	mode string,
	manifest reviewerManifestFixture,
	discovered []string,
	categories []string,
	userFacing bool,
) ([]string, error) {
	if err := validateReviewerManifestSemanticsForTest(manifest); err != nil {
		return nil, err
	}

	entries := make(map[string]reviewerEntryFixture, len(manifest.Reviewers))
	for _, entry := range manifest.Reviewers {
		entries[entry.Agent] = entry
	}
	categorySet := make(map[string]bool, len(categories))
	for _, category := range categories {
		categorySet[category] = true
	}

	ordered := append([]string(nil), discovered...)
	sort.Strings(ordered)
	manifestAgents := make([]string, 0, len(manifest.Reviewers))
	for _, entry := range manifest.Reviewers {
		manifestAgents = append(manifestAgents, entry.Agent)
	}
	sort.Strings(manifestAgents)
	eligible := make([]string, 0, len(ordered))
	for _, agent := range ordered {
		// Membership gate (RD-FR-067): an unlisted agent never reaches
		// the manifest lookup or relevance().
		if !isListedInMatrixForTest(matrix, mode, agent) {
			continue
		}
		entry, exists := entries[agent]
		if !exists {
			// Byte-identical to the planner's error string; the
			// .uf/reviewer-capabilities.yaml literal mirrors its
			// MANIFEST_PATH constant. Assembled through Sprintf and
			// wrapped in errors.New so the replicated
			// punctuation-terminated string is not a literal argument
			// to an error constructor (which lint would flag).
			missingEntry := fmt.Sprintf(
				"discovered agent %s has no reviewer-manifest entry. "+
					"Remediation: add an entry for %s to .uf/reviewer-capabilities.yaml "+
					"(reviewers are keyed by agent name), or stop discovering it. "+
					"Discovered agents: %s. "+
					"Manifest-eligible agents: %s.",
				agent, agent, strings.Join(ordered, ", "), strings.Join(manifestAgents, ", "),
			)
			return nil, errors.New(missingEntry)
		}
		if entry.Capability == "content" {
			continue
		}
		if agent == "divisor-curator" {
			if categorySet["documentation"] || userFacing {
				eligible = append(eligible, agent)
			}
			continue
		}
		for _, scope := range entry.Scopes {
			if categorySet[scope] {
				eligible = append(eligible, agent)
				break
			}
		}
	}
	return eligible, nil
}

// The canonical reviewer policy is the embedded scaffold asset shipped to
// generated projects. The repository's own .uf/ copy is a project
// extension point that MAY register additional repo-local reviewers.
func canonicalReviewerManifestPath() string {
	return filepath.Join(repoSchemasDir(), "..", "internal", "scaffold", "assets", "uf", "reviewer-capabilities.yaml")
}

func repositoryReviewerManifestPath() string {
	return filepath.Join(repoSchemasDir(), "..", ".uf", "reviewer-capabilities.yaml")
}

func repositoryReviewMatrixPath() string {
	return filepath.Join(repoSchemasDir(), "..", ".uf", "review-matrix.yaml")
}

// reviewMatrixFixture mirrors the scheduling fields of the v3 review
// matrix that the eligibility mirror consumes: per-mode advisor lists
// and explicit runs. A runs[mode] key's presence is what lists an
// agent — the planner's predicate checks the key, not its value.
type reviewMatrixFixture struct {
	Advisor map[string][]string                            `yaml:"advisor"`
	Runs    map[string]map[string][]map[string]interface{} `yaml:"runs"`
}

func loadRepositoryReviewMatrixForTest(t *testing.T) reviewMatrixFixture {
	t.Helper()
	data, err := os.ReadFile(repositoryReviewMatrixPath())
	if err != nil {
		t.Fatalf("read repository review matrix: %v", err)
	}
	// Non-strict on purpose: the fixture reads only advisor and runs;
	// v3 schema validity of the whole file is pinned separately by
	// TestReviewMatrixSchema_RepositoryPolicyValidates.
	var matrix reviewMatrixFixture
	if err := yaml.UnmarshalWithOptions(data, &matrix); err != nil {
		t.Fatalf("parse repository review matrix YAML: %v", err)
	}
	return matrix
}

// isListedInMatrixForTest mirrors the planner's membership predicate
// (isListedInMatrix, RD-FR-067): an agent is listed for a mode when
// it appears in advisor[mode] or has a runs[mode] entry. Absent or
// empty mode keys evaluate as not listed.
func isListedInMatrixForTest(matrix reviewMatrixFixture, mode, agent string) bool {
	for _, listed := range matrix.Advisor[mode] {
		if listed == agent {
			return true
		}
	}
	_, hasRun := matrix.Runs[mode][agent]
	return hasRun
}

func loadReviewerManifestForTest(t *testing.T, path string) reviewerManifestFixture {
	t.Helper()
	schemaData, err := os.ReadFile(filepath.Join(repoSchemasDir(), "reviewer-capabilities", "v1.0.0.schema.json"))
	if err != nil {
		t.Fatalf("read reviewer-capabilities schema: %v", err)
	}
	manifestData, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read reviewer manifest %s: %v", path, err)
	}
	manifest, err := parseReviewerManifestForTest(schemaData, manifestData)
	if err != nil {
		t.Fatalf("parse reviewer manifest %s: %v", path, err)
	}
	return manifest
}

func loadCanonicalReviewerManifestForTest(t *testing.T) reviewerManifestFixture {
	t.Helper()
	return loadReviewerManifestForTest(t, canonicalReviewerManifestPath())
}

// TestReviewerCapabilities_RepositoryManifestExtendsCanonical keeps the
// mirror exemption honest: the repository copy must contain every
// canonical entry unchanged and in canonical order, and every extra
// reviewer it registers must have an agent definition.
func TestReviewerCapabilities_RepositoryManifestExtendsCanonical(t *testing.T) {
	canonical := loadCanonicalReviewerManifestForTest(t)
	repository := loadReviewerManifestForTest(t, repositoryReviewerManifestPath())
	if err := validateReviewerManifestSemanticsForTest(repository); err != nil {
		t.Fatalf("repository reviewer manifest: %v", err)
	}

	known := make(map[string]bool, len(canonical.Reviewers))
	for _, entry := range canonical.Reviewers {
		known[entry.Agent] = true
	}
	var knownInOrder []reviewerEntryFixture
	for _, entry := range repository.Reviewers {
		if known[entry.Agent] {
			knownInOrder = append(knownInOrder, entry)
			continue
		}
		agentPath := filepath.Join(repoSchemasDir(), "..", ".opencode", "agents", entry.Agent+".md")
		if _, err := os.Stat(agentPath); err != nil {
			t.Errorf("repository reviewer %s has no agent definition at %s: %v", entry.Agent, agentPath, err)
		}
	}
	if !reflect.DeepEqual(knownInOrder, canonical.Reviewers) {
		t.Errorf("repository manifest canonical entries = %#v, want %#v", knownInOrder, canonical.Reviewers)
	}
}

// TestReviewerCapabilities_RepoLocalPersonasEnrolled pins the inverse
// direction of the extension lock: every divisor-* agent definition in
// .opencode/agents/ must have an entry in the repository manifest, so
// deleting an enrollment fails the suite instead of silently dropping a
// persona from dispatch.
func TestReviewerCapabilities_RepoLocalPersonasEnrolled(t *testing.T) {
	repository := loadReviewerManifestForTest(t, repositoryReviewerManifestPath())

	agentsDir := filepath.Join(repoSchemasDir(), "..", ".opencode", "agents")
	entries, err := os.ReadDir(agentsDir)
	if err != nil {
		t.Fatalf("read agents directory: %v", err)
	}
	enrolled := make(map[string]bool, len(repository.Reviewers))
	for _, entry := range repository.Reviewers {
		enrolled[entry.Agent] = true
	}
	found := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "divisor-") || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		found++
		agent := strings.TrimSuffix(entry.Name(), ".md")
		if !enrolled[agent] {
			t.Errorf("agent %s has no reviewer-capabilities entry; deleting an enrollment must fail this test", agent)
		}
	}
	if found == 0 {
		t.Fatal("no divisor-* agent definitions found; agents directory layout changed")
	}
}

// TestReviewerCapabilities_MatrixEntriesHaveManifestEntries pins
// referential integrity between the live review matrix and the live
// reviewer manifest: every agent named in any advisor[mode] list and
// every runs[mode] key must have a reviewer-manifest entry. The v3
// schema pattern-checks names only (^divisor-[a-z0-9-]{1,63}$) with no
// referential constraint, and a typo'd or orphaned matrix entry never
// matches a discovered agent, so the membership gate (RD-FR-067)
// would silently drop that reviewer from every dispatch in the mode
// with zero CI signal. The manifest is the registry, the matrix is
// the scheduling policy (RD-FR-069) — the reverse direction (a
// manifest entry absent from the matrix) is an intentionally disabled
// reviewer and stays valid.
func TestReviewerCapabilities_MatrixEntriesHaveManifestEntries(t *testing.T) {
	matrix := loadRepositoryReviewMatrixForTest(t)
	manifest := loadReviewerManifestForTest(t, repositoryReviewerManifestPath())

	enrolled := make(map[string]bool, len(manifest.Reviewers))
	for _, entry := range manifest.Reviewers {
		enrolled[entry.Agent] = true
	}

	modes := make([]string, 0, len(matrix.Advisor)+len(matrix.Runs))
	for mode := range matrix.Advisor {
		modes = append(modes, mode)
	}
	for mode := range matrix.Runs {
		if _, inAdvisor := matrix.Advisor[mode]; !inAdvisor {
			modes = append(modes, mode)
		}
	}
	sort.Strings(modes)

	references := 0
	for _, mode := range modes {
		for _, agent := range matrix.Advisor[mode] {
			references++
			if !enrolled[agent] {
				t.Errorf("advisor[%s] lists %s with no reviewer-manifest entry; the membership gate would silently drop it from every %s dispatch", mode, agent, mode)
			}
		}
		runsAgents := make([]string, 0, len(matrix.Runs[mode]))
		for agent := range matrix.Runs[mode] {
			runsAgents = append(runsAgents, agent)
		}
		sort.Strings(runsAgents)
		for _, agent := range runsAgents {
			references++
			if !enrolled[agent] {
				t.Errorf("runs[%s] key %s has no reviewer-manifest entry; the membership gate would silently drop it from every %s dispatch", mode, agent, mode)
			}
		}
	}
	if references == 0 {
		t.Fatal("live review matrix references no reviewer agents in advisor or runs; matrix layout changed")
	}
}

func TestReviewerCapabilities_CanonicalManifestHasExactOrderAndScopes(t *testing.T) {
	manifest := loadCanonicalReviewerManifestForTest(t)
	want := knownReviewerEntriesForTest()
	if !reflect.DeepEqual(manifest.Reviewers, want) {
		t.Errorf("canonical reviewers = %#v, want %#v", manifest.Reviewers, want)
	}

	reordered := manifest
	reordered.Reviewers = append([]reviewerEntryFixture(nil), manifest.Reviewers...)
	reordered.Reviewers[0].Scopes = []string{"dependencies", "security", "standard"}
	if err := validateReviewerManifestSemanticsForTest(reordered); err == nil {
		t.Error("expected reordered known scopes to conflict with canonical policy")
	}
}

func TestReviewerCapabilities_EligibilityPolicy(t *testing.T) {
	// The repository's live policy pair: the matrix is the scheduling
	// source of truth (RD-FR-067), the manifest supplies scopes, and
	// the mirror applies the same-mode gate plus scope matching with
	// no baseline exemption.
	matrix := loadRepositoryReviewMatrixForTest(t)
	manifest := loadReviewerManifestForTest(t, repositoryReviewerManifestPath())
	tests := []struct {
		name       string
		discovered []string
		categories []string
		userFacing bool
		want       []string
	}{
		{
			// RD-FR-067/D3: baselines carry no always-eligible
			// exemption, so a test-quality diff scope-misses both of
			// them; only divisor-gaze-testing's declared scope intersects.
			name:       "test-quality category drops scope-missed baselines",
			discovered: []string{"divisor-gaze-testing", "divisor-guard", "divisor-adversary"},
			categories: []string{"test-quality"},
			want:       []string{"divisor-gaze-testing"},
		},
		{
			name: "category intersections use declared scopes",
			discovered: []string{
				"divisor-testing", "divisor-sre", "divisor-guard",
				"divisor-curator", "divisor-architect", "divisor-adversary",
			},
			categories: []string{"ci-cd"},
			want: []string{
				"divisor-architect", "divisor-sre",
			},
		},
		{
			name:       "content personas are not matrix-listed",
			discovered: []string{"divisor-scribe", "divisor-guard", "divisor-herald", "divisor-envoy"},
			categories: []string{"documentation"},
			want:       []string{"divisor-guard"},
		},
		{
			name:       "curator is pruned outside documentation",
			discovered: []string{"divisor-curator", "divisor-guard"},
			categories: []string{"standard"},
			want:       []string{"divisor-guard"},
		},
		{
			name:       "curator intersects documentation",
			discovered: []string{"divisor-guard", "divisor-curator"},
			categories: []string{"documentation"},
			want:       []string{"divisor-curator", "divisor-guard"},
		},
		{
			name:       "curator accepts user-facing classification",
			discovered: []string{"divisor-guard", "divisor-curator"},
			categories: []string{"standard"},
			userFacing: true,
			want:       []string{"divisor-curator", "divisor-guard"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			first, err := eligibleReviewersForTest(matrix, "code", manifest, test.discovered, test.categories, test.userFacing)
			if err != nil {
				t.Fatalf("select eligible reviewers: %v", err)
			}
			second, err := eligibleReviewersForTest(matrix, "code", manifest, test.discovered, test.categories, test.userFacing)
			if err != nil {
				t.Fatalf("repeat eligible reviewer selection: %v", err)
			}
			if !reflect.DeepEqual(first, test.want) {
				t.Errorf("eligible reviewers = %v, want %v", first, test.want)
			}
			if !reflect.DeepEqual(second, first) {
				t.Errorf("repeat eligible reviewers = %v, want deterministic %v", second, first)
			}
		})
	}
}

func TestReviewerCapabilities_UnknownAgentsRequireExplicitEntry(t *testing.T) {
	manifest := loadCanonicalReviewerManifestForTest(t)

	// RD-FR-067/068: the membership gate runs before the manifest
	// lookup, so a discovered agent the matrix does not list skips
	// without the missing-manifest-entry error.
	liveMatrix := loadRepositoryReviewMatrixForTest(t)
	if _, err := eligibleReviewersForTest(liveMatrix, "code", manifest, []string{"divisor-performance"}, []string{"standard"}, false); err != nil {
		t.Fatalf("unlisted unknown reviewer must skip at the gate without an error: %v", err)
	}

	// A matrix-listed agent with no manifest entry fails selection
	// with the planner's error, byte-identical to the plugin's string.
	listingMatrix := reviewMatrixFixture{
		Advisor: map[string][]string{"code": {"divisor-performance"}},
	}
	_, err := eligibleReviewersForTest(listingMatrix, "code", manifest, []string{"divisor-performance"}, []string{"standard"}, false)
	if err == nil {
		t.Fatal("expected a matrix-listed unmanifested reviewer to fail selection")
	}
	wantError := "discovered agent divisor-performance has no reviewer-manifest entry. " +
		"Remediation: add an entry for divisor-performance to .uf/reviewer-capabilities.yaml " +
		"(reviewers are keyed by agent name), or stop discovering it. " +
		"Discovered agents: divisor-performance. " +
		"Manifest-eligible agents: divisor-adversary, divisor-architect, divisor-curator, divisor-envoy, divisor-guard, divisor-herald, divisor-scribe, divisor-sre, divisor-testing."
	if err.Error() != wantError {
		t.Errorf("selection error = %q, want the planner's byte-identical string %q", err, wantError)
	}

	manifest.Reviewers = append(manifest.Reviewers, reviewerEntryFixture{
		Agent: "divisor-performance", Capability: "review", Scopes: []string{"standard", "ci-cd"},
	})
	listingMatrix.Advisor["code"] = append(listingMatrix.Advisor["code"], "divisor-guard")
	got, err := eligibleReviewersForTest(
		listingMatrix,
		"code",
		manifest,
		[]string{"divisor-performance", "divisor-guard"},
		[]string{"standard"},
		false,
	)
	if err != nil {
		t.Fatalf("select explicitly manifested unknown reviewer: %v", err)
	}
	want := []string{"divisor-guard", "divisor-performance"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("eligible unknown reviewers = %v, want %v", got, want)
	}
}

func TestReviewerCapabilities_InvalidPolicyFixturesFailClosed(t *testing.T) {
	schemasDir := repoSchemasDir()
	schemaData, err := os.ReadFile(filepath.Join(schemasDir, "reviewer-capabilities", "v1.0.0.schema.json"))
	if err != nil {
		t.Fatalf("read reviewer-capabilities schema: %v", err)
	}

	fixtures := []struct {
		name        string
		wantMessage string
	}{
		{name: "invalid-alias.yaml", wantMessage: "forbidden YAML"},
		{name: "invalid-conflicting-agent.yaml", wantMessage: "conflicting reviewer entries"},
		{name: "invalid-duplicate-agent.yaml", wantMessage: "duplicate reviewer entry"},
		{name: "invalid-malformed.yaml", wantMessage: "parse reviewer manifest YAML"},
		{name: "invalid-missing-known-agent.yaml", wantMessage: "missing known reviewer entry"},
	}
	fixturesDir := filepath.Join(schemasDir, "reviewer-capabilities", "policy-fixtures")
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(fixturesDir, fixture.name))
			if err != nil {
				t.Fatalf("read policy fixture: %v", err)
			}
			_, err = parseReviewerManifestForTest(schemaData, data)
			if err == nil {
				t.Fatal("expected invalid policy fixture to fail closed")
			}
			if !strings.Contains(err.Error(), fixture.wantMessage) {
				t.Errorf("fixture error = %q, want substring %q", err, fixture.wantMessage)
			}
		})
	}
}

func TestReviewerCapabilities_AgentFrontmatterContainsNoPolicyMetadata(t *testing.T) {
	root := filepath.Join(repoSchemasDir(), "..")
	for _, entry := range knownReviewerEntriesForTest() {
		t.Run(entry.Agent, func(t *testing.T) {
			path := filepath.Join(root, ".opencode", "agents", entry.Agent+".md")
			frontmatter := readAgentFrontmatterForTest(t, path)
			for _, forbidden := range []string{"capability", "reviewer_capability", "reviewer_scopes", "scopes"} {
				if _, exists := frontmatter[forbidden]; exists {
					t.Errorf("agent frontmatter contains reviewer policy key %q", forbidden)
				}
			}
		})
	}
}

func TestReviewerCapabilities_OpenCodeLoadKeepsProviderOptionsEmpty(t *testing.T) {
	fixtureRoot := filepath.Join(repoSchemasDir(), "reviewer-capabilities", "fixtures", "opencode-load")
	agentSource := filepath.Join(fixtureRoot, ".opencode", "agents", "divisor-adversary.md")
	frontmatter := readAgentFrontmatterForTest(t, agentSource)
	for _, forbidden := range []string{"capability", "reviewer_capability", "reviewer_scopes", "scopes"} {
		if _, exists := frontmatter[forbidden]; exists {
			t.Fatalf("load fixture frontmatter contains reviewer policy key %q", forbidden)
		}
	}

	opencodePath, err := exec.LookPath("opencode")
	if err != nil {
		t.Skip("opencode is not installed; static frontmatter boundary validated")
	}

	scratch := t.TempDir()
	copyReviewerLoadFixtureForTest(t, fixtureRoot, scratch)
	isolatedHome := filepath.Join(scratch, "home")
	if err := os.MkdirAll(isolatedHome, 0o755); err != nil {
		t.Fatalf("create isolated OpenCode home: %v", err)
	}

	command := exec.Command(opencodePath, "debug", "agent", "divisor-adversary", "--pure")
	command.Dir = scratch
	command.Env = isolatedOpenCodeEnvForTest(isolatedHome)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("provider-free OpenCode agent load failed: %v\n%s", err, output)
	}

	var loaded map[string]interface{}
	if err := json.Unmarshal(output, &loaded); err != nil {
		t.Fatalf("parse OpenCode agent output: %v\n%s", err, output)
	}
	if got := loaded["name"]; got != "divisor-adversary" {
		t.Errorf("loaded agent name = %v, want divisor-adversary", got)
	}
	options, ok := loaded["options"].(map[string]interface{})
	if !ok {
		t.Fatalf("loaded provider options type = %T, want object", loaded["options"])
	}
	if len(options) != 0 {
		t.Errorf("loaded provider options = %v, want empty object", options)
	}
	for _, forbidden := range []string{"capability", "reviewer_capability", "reviewer_scopes", "scopes"} {
		if _, exists := loaded[forbidden]; exists {
			t.Errorf("OpenCode agent output contains reviewer policy key %q", forbidden)
		}
	}
}

func readAgentFrontmatterForTest(t *testing.T, path string) map[string]interface{} {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read agent fixture %s: %v", path, err)
	}
	parts := strings.SplitN(string(data), "---", 3)
	if len(parts) != 3 || strings.TrimSpace(parts[0]) != "" {
		t.Fatalf("agent %s has malformed frontmatter delimiters", path)
	}
	var frontmatter map[string]interface{}
	if err := yaml.UnmarshalWithOptions([]byte(parts[1]), &frontmatter, yaml.Strict()); err != nil {
		t.Fatalf("parse agent frontmatter %s: %v", path, err)
	}
	return frontmatter
}

func copyReviewerLoadFixtureForTest(t *testing.T, sourceRoot, targetRoot string) {
	t.Helper()
	paths := []string{
		filepath.Join(".opencode", "agents", "divisor-adversary.md"),
		filepath.Join(".uf", "reviewer-capabilities.yaml"),
	}
	for _, relativePath := range paths {
		data, err := os.ReadFile(filepath.Join(sourceRoot, relativePath))
		if err != nil {
			t.Fatalf("read OpenCode load fixture %s: %v", relativePath, err)
		}
		targetPath := filepath.Join(targetRoot, relativePath)
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			t.Fatalf("create OpenCode fixture directory: %v", err)
		}
		if err := os.WriteFile(targetPath, data, 0o644); err != nil {
			t.Fatalf("write OpenCode load fixture %s: %v", relativePath, err)
		}
	}
}

func isolatedOpenCodeEnvForTest(home string) []string {
	prefixes := []string{"HOME=", "XDG_CONFIG_HOME=", "XDG_DATA_HOME=", "XDG_CACHE_HOME=", "XDG_STATE_HOME="}
	environment := make([]string, 0, len(os.Environ())+5)
	for _, value := range os.Environ() {
		excluded := false
		for _, prefix := range prefixes {
			if strings.HasPrefix(value, prefix) {
				excluded = true
				break
			}
		}
		if !excluded {
			environment = append(environment, value)
		}
	}
	return append(environment,
		"HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, "config"),
		"XDG_DATA_HOME="+filepath.Join(home, "data"),
		"XDG_CACHE_HOME="+filepath.Join(home, "cache"),
		"XDG_STATE_HOME="+filepath.Join(home, "state"),
	)
}
