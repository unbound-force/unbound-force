package scaffold

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// This file tests the normalization semantics of the disabled helper
// (specs/038 T005): how NewDisabledSet turns the two disabled shapes
// into (agent, mode) pairs and how IsDisabled answers membership.
// Rejection of malformed disabled values is the schema's and the
// internal/schemas validator's job, covered by the T009 tests; the
// garbage-input cases here assert only the helper's documented
// tolerance — garbage never suppresses.

// disabledQuery is one IsDisabled expectation in the table tests.
type disabledQuery struct {
	agent string
	mode  string
	want  bool
}

// checkDisabled asserts every query against set.
func checkDisabled(t *testing.T, set DisabledSet, queries []disabledQuery) {
	t.Helper()
	for _, q := range queries {
		if got := set.IsDisabled(q.agent, q.mode); got != q.want {
			t.Errorf("IsDisabled(%q, %q) = %v, want %v", q.agent, q.mode, got, q.want)
		}
	}
}

// TestReviewModes_FixedOrder pins the four dispatch mode names and
// their schema order, and verifies the returned slice is a defensive
// copy rather than shared package state (CS-007).
func TestReviewModes_FixedOrder(t *testing.T) {
	got := ReviewModes()
	want := []string{"code", "spec", "triage", "feedback"}
	if len(got) != len(want) {
		t.Fatalf("ReviewModes() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("ReviewModes()[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	// Mutating the result must not leak into later calls.
	got[0] = "mutated"
	if again := ReviewModes(); again[0] != "code" {
		t.Errorf("ReviewModes() shares a backing array: mutating the result changed a later call to %q", again[0])
	}
}

// TestNewDisabledSet_FlatFormAppliesToAllModes covers the flat
// shape: every listed agent is suppressed in each of the four
// dispatch modes, and unlisted agents are not suppressed anywhere.
func TestNewDisabledSet_FlatFormAppliesToAllModes(t *testing.T) {
	tests := []struct {
		name   string
		spec   any
		agents []string
	}{
		{
			name:   "any-decoded list",
			spec:   []any{"divisor-curator", "divisor-adversary"},
			agents: []string{"divisor-curator", "divisor-adversary"},
		},
		{
			name:   "typed string list",
			spec:   []string{"divisor-curator", "divisor-adversary"},
			agents: []string{"divisor-curator", "divisor-adversary"},
		},
		{
			name:   "single-entry list",
			spec:   []any{"divisor-testing"},
			agents: []string{"divisor-testing"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := NewDisabledSet(tt.spec)
			for _, agent := range tt.agents {
				for _, mode := range ReviewModes() {
					if !set.IsDisabled(agent, mode) {
						t.Errorf("IsDisabled(%q, %q) = false, want true: the flat form applies to all modes", agent, mode)
					}
				}
			}
			if set.IsDisabled("divisor-guard", "code") {
				t.Error("IsDisabled(divisor-guard, code) = true for an agent the flat form does not list")
			}
		})
	}
}

// TestNewDisabledSet_PerModeFormScopesSuppression covers the
// per-mode shape: each listed agent is suppressed only in the modes
// that list it, across the decoded and typed forms the constructor
// accepts.
func TestNewDisabledSet_PerModeFormScopesSuppression(t *testing.T) {
	tests := []struct {
		name    string
		spec    any
		queries []disabledQuery
	}{
		{
			name: "any-decoded map",
			spec: map[string]any{
				"code":   []any{"divisor-curator"},
				"triage": []any{"divisor-scribe"},
			},
			queries: []disabledQuery{
				{"divisor-curator", "code", true},
				{"divisor-scribe", "triage", true},
				{"divisor-curator", "spec", false},
				{"divisor-curator", "triage", false},
				{"divisor-curator", "feedback", false},
				{"divisor-scribe", "code", false},
			},
		},
		{
			name: "typed map",
			spec: map[string][]string{
				"feedback": {"divisor-herald"},
			},
			queries: []disabledQuery{
				{"divisor-herald", "feedback", true},
				{"divisor-herald", "code", false},
				{"divisor-herald", "spec", false},
				{"divisor-herald", "triage", false},
			},
		},
		{
			name: "mixed value types",
			spec: map[string]any{
				"code": []string{"divisor-curator"},
				"spec": []any{"divisor-scribe"},
			},
			queries: []disabledQuery{
				{"divisor-curator", "code", true},
				{"divisor-scribe", "spec", true},
				{"divisor-curator", "spec", false},
				{"divisor-scribe", "code", false},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := NewDisabledSet(tt.spec)
			checkDisabled(t, set, tt.queries)
		})
	}
}

// TestNewDisabledSet_EmptyFormsSuppressNothing covers the empty
// forms: an empty list, an empty per-mode map, a mode with an empty
// list, and an absent key all mean no suppression (specs/038 FR-001
// edge case).
func TestNewDisabledSet_EmptyFormsSuppressNothing(t *testing.T) {
	tests := []struct {
		name string
		spec any
	}{
		{name: "empty flat list", spec: []any{}},
		{name: "empty typed flat list", spec: []string{}},
		{name: "empty per-mode map", spec: map[string]any{}},
		{name: "one mode with an empty list", spec: map[string]any{"code": []any{}}},
		{
			name: "every mode with an empty list",
			spec: map[string]any{"code": []any{}, "spec": []any{}, "triage": []any{}, "feedback": []any{}},
		},
		{name: "absent key", spec: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := NewDisabledSet(tt.spec)
			for _, mode := range ReviewModes() {
				if set.IsDisabled("divisor-curator", mode) {
					t.Errorf("IsDisabled(divisor-curator, %q) = true, want false: an empty form suppresses nothing", mode)
				}
				if set.IsDisabled("divisor-testing", mode) {
					t.Errorf("IsDisabled(divisor-testing, %q) = true, want false: an empty form suppresses nothing", mode)
				}
			}
		})
	}

	// The zero value behaves like an absent key.
	var zero DisabledSet
	for _, mode := range ReviewModes() {
		if zero.IsDisabled("divisor-curator", mode) {
			t.Errorf("zero-value DisabledSet suppresses divisor-curator in mode %q; the zero value must be empty", mode)
		}
	}
}

// TestNewDisabledSet_DisabledInOneModeNotAnother asserts the US2
// acceptance-scenario-2 core: an agent disabled for one mode still
// runs in every other mode.
func TestNewDisabledSet_DisabledInOneModeNotAnother(t *testing.T) {
	set := NewDisabledSet(map[string]any{"code": []any{"divisor-curator"}})
	if !set.IsDisabled("divisor-curator", "code") {
		t.Error("IsDisabled(divisor-curator, code) = false, want true: code lists the agent")
	}
	for _, mode := range []string{"spec", "triage", "feedback"} {
		if set.IsDisabled("divisor-curator", mode) {
			t.Errorf("IsDisabled(divisor-curator, %q) = true, want false: only code lists the agent", mode)
		}
	}
}

// TestNewDisabledSet_CaseSensitiveMatching asserts matching is exact
// on both arguments: wrong-case agents and modes never match, since
// case enforcement belongs to the schema and validator (FR-002), not
// the helper.
func TestNewDisabledSet_CaseSensitiveMatching(t *testing.T) {
	set := NewDisabledSet([]any{"divisor-curator"})
	checkDisabled(t, set, []disabledQuery{
		{"divisor-curator", "code", true},
		{"Divisor-Curator", "code", false},   // wrong-case agent
		{"DIVISOR-CURATOR", "triage", false}, // wrong-case agent
		{"divisor-curator", "CODE", false},   // wrong-case mode is not a dispatch mode
		{"divisor-curator", "Code", false},   // wrong-case mode is not a dispatch mode
		{"", "code", false},                  // empty agent matches nothing
	})
}

// TestNewDisabledSet_GarbageInputNeverSuppresses asserts the
// documented garbage-in stance: the helper consumes an
// already-schema-validated value and does not re-validate shape
// (FR-002 belongs to the schema and the internal/schemas
// validator). Every value the schema would reject contributes no
// pairs here, and unknown modes are never suppressed.
func TestNewDisabledSet_GarbageInputNeverSuppresses(t *testing.T) {
	tests := []struct {
		name string
		spec any
	}{
		{name: "wrong top-level type: string", spec: "divisor-curator"},
		{name: "wrong top-level type: int", spec: 3},
		{name: "non-string flat entries", spec: []any{42, true}},
		{name: "null flat entry", spec: []any{nil}},
		{name: "mixed shape: map nested in flat list", spec: []any{map[string]any{"code": []any{"divisor-curator"}}}},
		{name: "unknown mode key", spec: map[string]any{"codez": []any{"divisor-curator"}}},
		{name: "per-mode value not a list", spec: map[string]any{"code": "divisor-curator"}},
		{name: "per-mode value null", spec: map[string]any{"code": nil}},
		{name: "flat list of nulls", spec: []any{nil, nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := NewDisabledSet(tt.spec)
			for _, mode := range ReviewModes() {
				if set.IsDisabled("divisor-curator", mode) {
					t.Errorf("IsDisabled(divisor-curator, %q) = true, want false: garbage input must never suppress", mode)
				}
			}
		})
	}

	// Unknown modes are never suppressed, even for an agent the
	// flat form disables everywhere.
	flat := NewDisabledSet([]any{"divisor-curator"})
	for _, mode := range []string{"", "CODE", "codez", "review", "full"} {
		if flat.IsDisabled("divisor-curator", mode) {
			t.Errorf("IsDisabled(divisor-curator, %q) = true, want false: unknown modes are never suppressed", mode)
		}
	}
}

// TestNewDisabledSet_YamlDecodedShapes proves the helper consumes
// the exact values gopkg.in/yaml.v3 produces when the matrix is
// decoded into any — the calling convention the init merge
// (FR-005) and the doctor advisory (FR-011) will use. A mismatch
// would silently no-op (garbage never suppresses), so the contract
// is pinned by a real decode rather than hand-built shapes alone.
func TestNewDisabledSet_YamlDecodedShapes(t *testing.T) {
	tests := []struct {
		name    string
		yamlDoc string
		queries []disabledQuery
	}{
		{
			name:    "flat list",
			yamlDoc: "disabled:\n  - divisor-curator\n  - divisor-adversary\n",
			queries: []disabledQuery{
				{"divisor-curator", "code", true},
				{"divisor-adversary", "feedback", true},
				{"divisor-scribe", "code", false},
			},
		},
		{
			name:    "per-mode map",
			yamlDoc: "disabled:\n  code:\n    - divisor-curator\n  triage:\n    - divisor-scribe\n",
			queries: []disabledQuery{
				{"divisor-curator", "code", true},
				{"divisor-scribe", "triage", true},
				{"divisor-curator", "spec", false},
				{"divisor-scribe", "code", false},
			},
		},
		{
			name:    "empty flat list",
			yamlDoc: "disabled: []\n",
			queries: []disabledQuery{
				{"divisor-curator", "code", false},
				{"divisor-curator", "feedback", false},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var doc map[string]any
			if err := yaml.Unmarshal([]byte(tt.yamlDoc), &doc); err != nil {
				t.Fatalf("decode matrix yaml: %v", err)
			}
			set := NewDisabledSet(doc["disabled"])
			checkDisabled(t, set, tt.queries)
		})
	}
}
