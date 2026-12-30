package scaffold

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// Emission golden fixtures (SC-FR-027, design D3): the committed
// byte-for-byte golden of the opencode.json the emitter produces under
// the drift matrix's deterministic maximal environment for each
// supported major. The v1 golden is today's emitted v1 shape,
// byte-for-byte. Regenerate mechanically — never hand-edit:
//
//	EMISSION_GOLDENS_UPDATE=1 go test ./internal/scaffold -run TestEmissionGoldenMatrix_BothShapesMatchGoldens
//
// then review and commit the golden diff. The update mode re-runs the
// ask-rule assertion too, so a broken emitter cannot write a golden that
// drops the external_directory rule.

// emissionGoldenName returns the committed golden file name for a
// major's emission shape.
func emissionGoldenName(major runtimeversion.Major) string {
	return "emission-golden-" + major.String() + ".json"
}

// emissionGoldenDiskPath returns the package-relative golden path the
// drift helpers read (tests run with the package directory as CWD).
func emissionGoldenDiskPath(major runtimeversion.Major) string {
	return filepath.Join("testdata", emissionGoldenName(major))
}

// emissionGoldenRepoPath returns the repo-relative golden path for
// failure messages, so a drift failure names the drifted file at the
// path a developer can open (SC-FR-027: every drift failure names the
// drifted file).
func emissionGoldenRepoPath(major runtimeversion.Major) string {
	return filepath.Join("internal", "scaffold", "testdata", emissionGoldenName(major))
}

// askRuleExcerptRepoPath is the repo-relative path of the golden
// ask-rule excerpt (data.md ask_rule_excerpt.storage) the v2 drift
// assertion reads.
const askRuleExcerptRepoPath = "internal/scaffold/testdata/ask-rule-excerpt.json"

// stubRuntimeProbeMajor pins the runtime probe to the given major for
// the emission drift matrix (SC-FR-027: the matrix mocks runtimeVersion
// returning v1 and v2; design D3).
func stubRuntimeProbeMajor(major runtimeversion.Major) func(func(string) (string, error), time.Duration) (runtimeversion.Result, error) {
	return func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
		return runtimeversion.Result{Major: major}, nil
	}
}

// maxEmissionTools is the deterministic maximal environment's LookPath
// resolution set: both managed MCP tools on PATH.
func maxEmissionTools() map[string]string {
	return map[string]string{
		"dewey":      "/usr/local/bin/dewey",
		"replicator": "/usr/local/bin/replicator",
	}
}

// emitOpencodeJSON runs the opencode.json emitter under a controlled
// environment and returns the emitted bytes: the target directory, the
// LookPath stub over found, whether the four managed review plugin
// sources are seeded, and the runtime probe stubbed to major. It fails
// the test unless the emission succeeds, so a rejected output is always
// drift and never a gate failure (SC-FR-025 fail-closed modes are
// covered by TestConfigureOpencodeJSON_GateFailsClosed).
func emitOpencodeJSON(t *testing.T, dir string, found map[string]string, seedPlugins bool, major runtimeversion.Major) []byte {
	t.Helper()
	if seedPlugins {
		writeManagedPluginSources(t, dir)
	}
	opts := &Options{
		TargetDir:    dir,
		LookPath:     stubScaffoldLookPath(found),
		RuntimeProbe: stubRuntimeProbeMajor(major),
	}
	results := configureOpencodeJSON(opts)
	if len(results) != 1 || results[0].action != "created" {
		t.Fatalf("emission must succeed with action 'created', got %v", results)
	}
	emitted, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatalf("read emitted opencode.json: %v", err)
	}
	return emitted
}

// emissionGoldenDrift compares an emitted opencode.json against the
// major's committed golden, byte for byte. It returns "" when the
// emission matches and a violation naming the drifted golden file
// otherwise (SC-FR-027: the drift test fails naming the drifted file).
func emissionGoldenDrift(major runtimeversion.Major, emitted []byte) string {
	golden, err := os.ReadFile(emissionGoldenDiskPath(major))
	if err != nil {
		return fmt.Sprintf("read emission golden %s: %v", emissionGoldenRepoPath(major), err)
	}
	if !bytes.Equal(emitted, golden) {
		return fmt.Sprintf("drift detected: emitted opencode.json differs from the %s golden %s\n"+
			"The emission shape changed (or the golden is stale). Regenerate mechanically — never hand-edit:\n"+
			"  EMISSION_GOLDENS_UPDATE=1 go test ./internal/scaffold -run TestEmissionGoldenMatrix_BothShapesMatchGoldens\n"+
			"then review and commit the golden diff (golden %d bytes, emitted %d bytes)",
			major, emissionGoldenRepoPath(major), len(golden), len(emitted))
	}
	return ""
}

// askRuleViolation reports whether a v2 emission's permissions value
// carries an entry byte-matching the golden excerpt captured from the
// verified @opencode/cli@2.6.6 surface (SC-FR-025 "Ask rule
// byte-matches the golden excerpt"; data.md ask_rule_excerpt). It
// returns "" when the entry is present and byte-identical after
// canonical marshaling, and a violation naming the excerpt file on any
// omission or divergence.
func askRuleViolation(permissions json.RawMessage) string {
	excerpt, err := os.ReadFile(filepath.Join("testdata", "ask-rule-excerpt.json"))
	if err != nil {
		return fmt.Sprintf("read golden ask-rule excerpt %s: %v", askRuleExcerptRepoPath, err)
	}
	if permissions == nil {
		return fmt.Sprintf("drift detected: emitted opencode.json omits the permissions array; the %s entry is absent", askRuleExcerptRepoPath)
	}
	var entries []json.RawMessage
	if json.Unmarshal(permissions, &entries) != nil {
		return fmt.Sprintf("drift detected: emitted opencode.json permissions value %s is not an array; the %s entry is absent", permissions, askRuleExcerptRepoPath)
	}
	for _, entry := range entries {
		if jsonEqual(entry, excerpt) {
			return ""
		}
	}
	return fmt.Sprintf("drift detected: emitted opencode.json permissions array %s carries no entry byte-matching the golden excerpt %s", permissions, askRuleExcerptRepoPath)
}

// writeEmissionGolden refreshes the major's committed golden with the
// emitted bytes (EMISSION_GOLDENS_UPDATE=1 only). The write is the
// golden's mechanical regeneration path: the bytes come straight from
// the emitter, never from hand editing.
func writeEmissionGolden(t *testing.T, major runtimeversion.Major, emitted []byte) {
	t.Helper()
	if err := os.WriteFile(emissionGoldenDiskPath(major), emitted, 0o644); err != nil {
		t.Fatalf("write emission golden %s: %v", emissionGoldenRepoPath(major), err)
	}
	t.Logf("updated emission golden %s (%d bytes)", emissionGoldenRepoPath(major), len(emitted))
}

// TestEmissionGoldenMatrix_BothShapesMatchGoldens is the two-shape
// drift matrix (SC-FR-027; design D3): it runs the opencode.json
// emitter with the runtime probe mocked to each supported major under
// the deterministic maximal environment — both managed MCP tools
// resolvable and all four managed review plugin sources present — and
// compares the emitted bytes against the committed golden for that
// shape. The v2 leg also asserts the external_directory ask rule
// byte-matches the golden excerpt (SC-FR-025), which fails any v2
// emission that omits it.
func TestEmissionGoldenMatrix_BothShapesMatchGoldens(t *testing.T) {
	update := os.Getenv("EMISSION_GOLDENS_UPDATE") == "1"
	for _, major := range []runtimeversion.Major{runtimeversion.MajorV1, runtimeversion.MajorV2} {
		t.Run(major.String(), func(t *testing.T) {
			emitted := emitOpencodeJSON(t, t.TempDir(), maxEmissionTools(), true, major)
			if msg := emissionGoldenDrift(major, emitted); msg != "" {
				if update {
					writeEmissionGolden(t, major, emitted)
				} else {
					t.Error(msg)
				}
			}
			if major == runtimeversion.MajorV2 {
				var ocMap map[string]json.RawMessage
				if err := json.Unmarshal(emitted, &ocMap); err != nil {
					t.Fatalf("parse emitted opencode.json: %v", err)
				}
				if msg := askRuleViolation(ocMap["permissions"]); msg != "" {
					t.Error(msg)
				}
			}
		})
	}
}

// TestEmissionGoldenDrift_FailsNamingDriftedFile proves both SC-FR-027
// drift scenarios: when the emitter's output differs from the major's
// golden, the drift check fails naming the drifted file. Each leg
// emits a genuinely different — but successful — emission through the
// real emitter by changing the environment (v1: the replicator tool is
// absent, so its MCP entry is dropped; v2: the managed plugin sources
// are absent, so the plugins array is dropped), then asserts the drift
// helper rejects it and names both the golden file and the emitted
// opencode.json.
func TestEmissionGoldenDrift_FailsNamingDriftedFile(t *testing.T) {
	cases := []struct {
		name        string
		major       runtimeversion.Major
		found       map[string]string
		seedPlugins bool
	}{
		{
			name:        "v1 shape drift fails",
			major:       runtimeversion.MajorV1,
			found:       map[string]string{"dewey": "/usr/local/bin/dewey"}, // replicator absent
			seedPlugins: true,
		},
		{
			name:        "v2 shape drift fails",
			major:       runtimeversion.MajorV2,
			found:       maxEmissionTools(),
			seedPlugins: false, // plugins array dropped
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			emitted := emitOpencodeJSON(t, t.TempDir(), c.found, c.seedPlugins, c.major)
			msg := emissionGoldenDrift(c.major, emitted)
			if msg == "" {
				t.Fatalf("the drift check must reject an emission that differs from the %s golden", c.major)
			}
			if !strings.Contains(msg, emissionGoldenName(c.major)) {
				t.Errorf("drift failure must name the drifted golden file; got %q", msg)
			}
			if !strings.Contains(msg, "opencode.json") {
				t.Errorf("drift failure must name the emitted file; got %q", msg)
			}
		})
	}
}

// TestEmissionDrift_V2AskRuleOmissionFails proves the failing case
// SC-FR-025 requires: a v2 emission omitting the ask-rule entry MUST
// fail the drift test. Each case constructs the omission from the
// committed v2 golden itself — decoding it, replacing the permissions
// value, and re-encoding with the emitter's own marshal layout — then
// asserts both drift checks reject it: the ask-rule byte-match
// (naming the golden excerpt) and the whole-file golden comparison
// (naming the drifted golden).
func TestEmissionDrift_V2AskRuleOmissionFails(t *testing.T) {
	golden, err := os.ReadFile(emissionGoldenDiskPath(runtimeversion.MajorV2))
	if err != nil {
		t.Fatalf("read v2 emission golden: %v", err)
	}

	userRule := `{"action":"read","resource":"file","effect":"allow"}`
	cases := []struct {
		name        string
		permissions string // the permissions value the mutated emission carries
	}{
		{name: "permissions key omitted", permissions: ""},
		{name: "entry omitted, user rules only", permissions: "[" + userRule + "]"},
		{name: "entry diverged, managed slot with allow effect", permissions: `[{"action":"external_directory","resource":"*","effect":"allow"}]`},
		{name: "permissions not an array", permissions: `{"user":"owned"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			omitted := mutateEmissionPermissions(t, golden, c.permissions)
			var ocMap map[string]json.RawMessage
			if err := json.Unmarshal(omitted, &ocMap); err != nil {
				t.Fatalf("parse mutated emission: %v", err)
			}
			if msg := askRuleViolation(ocMap["permissions"]); msg == "" {
				t.Error("the ask-rule drift check must reject a v2 emission that omits the golden entry")
			} else if !strings.Contains(msg, "ask-rule-excerpt.json") {
				t.Errorf("ask-rule drift failure must name the golden excerpt file; got %q", msg)
			}
			if msg := emissionGoldenDrift(runtimeversion.MajorV2, omitted); msg == "" {
				t.Error("the golden drift check must reject a v2 emission that omits the golden entry")
			}
		})
	}
}

// mutateEmissionPermissions returns goldenBytes with the permissions
// value replaced (empty removes the key), re-encoded with the emitter's
// marshal layout: 2-space indent plus trailing newline.
func mutateEmissionPermissions(t *testing.T, goldenBytes []byte, permissions string) []byte {
	t.Helper()
	var ocMap map[string]json.RawMessage
	if err := json.Unmarshal(goldenBytes, &ocMap); err != nil {
		t.Fatalf("parse v2 golden: %v", err)
	}
	if permissions == "" {
		delete(ocMap, "permissions")
	} else {
		ocMap["permissions"] = json.RawMessage(permissions)
	}
	out, err := json.MarshalIndent(ocMap, "", "  ")
	if err != nil {
		t.Fatalf("marshal mutated emission: %v", err)
	}
	return append(out, '\n')
}

// TestEmissionDrift_CustomPackInTargetStaysExempt proves the SC-FR-027
// "Custom packs remain exempt" scenario: a diverged *-custom.md pack
// present in the emission target is ignored by the drift gate — the
// emission succeeds and matches the golden for both shapes — and its
// user bytes survive untouched. The exemption's production mechanism
// is the existing isToolOwned convention (custom packs classify
// user-owned, so no tool-owned refresh ever overwrites them; the
// opencode.json emitter never writes pack files at all), pinned here
// at the assertion site.
func TestEmissionDrift_CustomPackInTargetStaysExempt(t *testing.T) {
	const packRel = ".opencode/uf/packs/go-custom.md"
	userPack := []byte("# user-owned custom pack\n\nCR-U001 [MUST] Keep user rules.\n")

	if isToolOwned("opencode/uf/packs/go-custom.md") {
		t.Error(`isToolOwned("opencode/uf/packs/go-custom.md") = true, want false (custom packs are user-owned)`)
	}

	for _, major := range []runtimeversion.Major{runtimeversion.MajorV1, runtimeversion.MajorV2} {
		t.Run(major.String(), func(t *testing.T) {
			dir := t.TempDir()
			createFile(t, dir, packRel, string(userPack))

			emitted := emitOpencodeJSON(t, dir, maxEmissionTools(), true, major)
			if msg := emissionGoldenDrift(major, emitted); msg != "" {
				t.Errorf("a custom pack in the target must not fail the drift gate: %s", msg)
			}

			after, err := os.ReadFile(filepath.Join(dir, packRel))
			if err != nil {
				t.Fatalf("read custom pack: %v", err)
			}
			if !bytes.Equal(after, userPack) {
				t.Errorf("custom pack must be ignored and preserved byte-for-byte; got %q, want %q", after, userPack)
			}
		})
	}
}
