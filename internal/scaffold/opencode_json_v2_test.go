package scaffold

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// stubRuntimeProbeV2 pins the opencode runtime probe to a v2 result for
// the v2 emission scenario tests (SC-FR-025).
func stubRuntimeProbeV2(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
	return runtimeversion.Result{Major: runtimeversion.MajorV2}, nil
}

// newV2TestOptions builds the Options every v2 emission scenario starts
// from: both MCP tools resolvable and the runtime probe pinned to v2.
func newV2TestOptions(dir string) *Options {
	return &Options{
		TargetDir:    dir,
		LookPath:     stubScaffoldLookPath(map[string]string{"dewey": "/usr/local/bin/dewey", "replicator": "/usr/local/bin/replicator"}),
		RuntimeProbe: stubRuntimeProbeV2,
	}
}

// writeManagedPluginSources creates the four managed review plugin source
// files so configureOpencodeJSON detects hasPlugins.
func writeManagedPluginSources(t *testing.T, dir string) {
	t.Helper()
	for _, assetPath := range []string{invokeAgentPluginAsset, reviewDispatchPluginAsset, ufWorkflowPluginAsset, ufFinalePluginAsset} {
		createFile(t, dir, mapAssetPath(assetPath), "// plugin source\n")
	}
}

// getV2Server extracts mcp.servers.<name> from a parsed opencode.json.
func getV2Server(t *testing.T, ocMap map[string]json.RawMessage, name string) map[string]json.RawMessage {
	t.Helper()
	mcpMap := serverEntryMap(t, ocMap, "opencode.json", "mcp")
	serversRaw, ok := mcpMap["servers"]
	if !ok {
		t.Fatalf("mcp.servers not found (mcp keys: %v)", mapKeys(t, mcpMap))
	}
	var servers map[string]json.RawMessage
	if err := json.Unmarshal(serversRaw, &servers); err != nil {
		t.Fatalf("parse mcp.servers: %v", err)
	}
	return serverEntryMap(t, servers, "mcp.servers", name)
}

// mapKeys lists a raw map's keys for failure messages.
func mapKeys(t *testing.T, m map[string]json.RawMessage) []string {
	t.Helper()
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// TestConfigureOpencodeJSON_V2EmissionShapes asserts the full v2-native
// emission contract (SC-FR-025, strategic FR-018): mcp.servers nesting
// without enabled, plugins as a directory-entry array, the
// external_directory ask rule, experimental.todo, and no agents entry.
func TestConfigureOpencodeJSON_V2EmissionShapes(t *testing.T) {
	dir := t.TempDir()
	writeManagedPluginSources(t, dir)

	results := configureOpencodeJSON(newV2TestOptions(dir))
	if results[0].action != "created" {
		t.Fatalf("expected action 'created', got %q (%s)", results[0].action, results[0].detail)
	}

	ocMap := parseOpencodeJSON(t, dir)

	// mcp.servers.dewey: v2 shape — type and command, no enabled.
	dewey := getV2Server(t, ocMap, "dewey")
	var deweyType string
	if err := json.Unmarshal(dewey["type"], &deweyType); err != nil || deweyType != "local" {
		t.Errorf("mcp.servers.dewey.type = %q, want 'local'", deweyType)
	}
	var deweyCmd []string
	if err := json.Unmarshal(dewey["command"], &deweyCmd); err != nil {
		t.Fatalf("parse dewey command: %v", err)
	}
	wantDeweyCmd := []string{"dewey", "serve", "--vault", "."}
	assertStringSlicesEqual(t, "mcp.servers.dewey.command", deweyCmd, wantDeweyCmd)
	if _, hasEnabled := dewey["enabled"]; hasEnabled {
		t.Error("mcp.servers.dewey must not carry an enabled field on v2 (the pinned v2 binary drops it)")
	}

	// mcp.servers.replicator exists alongside dewey.
	replicator := getV2Server(t, ocMap, "replicator")
	if _, hasEnabled := replicator["enabled"]; hasEnabled {
		t.Error("mcp.servers.replicator must not carry an enabled field on v2")
	}

	// No v1-shaped mcp.dewey / mcp.replicator.
	mcpMap := serverEntryMap(t, ocMap, "opencode.json", "mcp")
	for _, legacy := range []string{"dewey", "replicator"} {
		if _, ok := mcpMap[legacy]; ok {
			t.Errorf("mcp.%s must not exist on v2 (mcp.servers.%s carries the entry)", legacy, legacy)
		}
	}

	// plugins: v2-native array of directory-form entries, in managed order.
	pluginsRaw, ok := ocMap["plugins"]
	if !ok {
		t.Fatal("plugins key not found")
	}
	var plugins []string
	if err := json.Unmarshal(pluginsRaw, &plugins); err != nil {
		t.Fatalf("parse plugins: %v", err)
	}
	wantPlugins := []string{
		"./.opencode/plugins/invoke-agent",
		"./.opencode/plugins/review-dispatch",
		"./.opencode/plugins/uf-workflow",
		"./.opencode/plugins/uf-finale",
	}
	assertStringSlicesEqual(t, "plugins", plugins, wantPlugins)

	// A fresh v2 emission never creates the v1 plugin key; a pre-existing
	// legacy key is migrated away by v2MigrateLegacyPluginEntries
	// (SC-FR-031, covered by TestSCFR031_FileEntriesMigrateToDirectoryForm).
	if _, ok := ocMap["plugin"]; ok {
		t.Error("plugin key should not exist on a fresh v2 emission")
	}

	// permissions: exactly the golden ask-rule excerpt.
	if !jsonEqual(ocMap["permissions"], json.RawMessage("["+askRuleExcerpt+"]")) {
		t.Errorf("permissions = %s, want [%s]", ocMap["permissions"], askRuleExcerpt)
	}

	// experimental.todo enabled.
	if !jsonEqual(ocMap["experimental"], json.RawMessage(`{"todo":true}`)) {
		t.Errorf("experimental = %s, want {\"todo\":true}", ocMap["experimental"])
	}

	// No agents entry is emitted (probe evidence: v2 loads agent files
	// natively and a config-level system entry would override the
	// runtime-baked build prompt).
	if _, ok := ocMap["agents"]; ok {
		t.Error("agents key should not be written by the v2 emission")
	}
}

// TestConfigureOpencodeJSON_V2PreservesUserAgentsConfig asserts the v2
// emission never touches an existing agents configuration (SC-FR-025
// divergence: no agents.build.system is emitted; probe evidence showed a
// config-level system entry would override the runtime-baked prompt).
func TestConfigureOpencodeJSON_V2PreservesUserAgentsConfig(t *testing.T) {
	dir := t.TempDir()
	existing := `{
  "$schema": "https://opencode.ai/config.json",
  "agents": {
    "build": {"system": "user-owned prompt"}
  }
}`
	if err := os.WriteFile(filepath.Join(dir, "opencode.json"), []byte(existing), 0o644); err != nil {
		t.Fatalf("write opencode.json: %v", err)
	}

	results := configureOpencodeJSON(newV2TestOptions(dir))
	if results[0].action != "configured" {
		t.Fatalf("expected action 'configured', got %q (%s)", results[0].action, results[0].detail)
	}

	ocMap := parseOpencodeJSON(t, dir)
	if !jsonEqual(ocMap["agents"], json.RawMessage(`{"build":{"system":"user-owned prompt"}}`)) {
		t.Errorf("agents config must be preserved verbatim, got %s", ocMap["agents"])
	}
}

// TestConfigureOpencodeJSON_V2MovesLegacyMCPEntries asserts the managed
// move relocates dewey from mcp and replicator from mcpServers into
// mcp.servers, preserves user-owned entries, and drops an emptied
// mcpServers key (SC-FR-025 "managed mcp move").
func TestConfigureOpencodeJSON_V2MovesLegacyMCPEntries(t *testing.T) {
	dir := t.TempDir()
	existing := `{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "dewey": {
      "type": "local",
      "command": ["dewey", "serve", "--vault", "."],
      "enabled": true
    },
    "my-custom-server": {
      "type": "local",
      "command": ["my-server", "start"],
      "enabled": true
    }
  },
  "mcpServers": {
    "replicator": {
      "command": "replicator",
      "args": ["serve"]
    }
  }
}`
	if err := os.WriteFile(filepath.Join(dir, "opencode.json"), []byte(existing), 0o644); err != nil {
		t.Fatalf("write opencode.json: %v", err)
	}

	results := configureOpencodeJSON(newV2TestOptions(dir))
	if results[0].action != "configured" {
		t.Fatalf("expected action 'configured', got %q (%s)", results[0].action, results[0].detail)
	}

	ocMap := parseOpencodeJSON(t, dir)

	// Managed entries now live under mcp.servers.
	getV2Server(t, ocMap, "dewey")
	getV2Server(t, ocMap, "replicator")

	// The moved dewey entry keeps its bytes: the ensure step sees the
	// destination entry and does not rewrite it without --force.
	mcpMap := serverEntryMap(t, ocMap, "opencode.json", "mcp")
	if _, ok := mcpMap["dewey"]; ok {
		t.Error("mcp.dewey should have been moved to mcp.servers.dewey")
	}
	// User-owned entry preserved in place.
	if _, ok := mcpMap["my-custom-server"]; !ok {
		t.Error("mcp.my-custom-server must be preserved")
	}
	// Emptied legacy container removed.
	if _, ok := ocMap["mcpServers"]; ok {
		t.Error("mcpServers should be removed once emptied by the managed move")
	}
}

// TestV2AskRuleMatchesTestdataExcerpt pins the emitted ask-rule entry to
// the golden capture (SC-FR-025, data.md ask_rule_excerpt): the const and
// the testdata file must stay byte-identical after canonical marshaling,
// so neither side can drift alone.
func TestV2AskRuleMatchesTestdataExcerpt(t *testing.T) {
	excerpt, err := os.ReadFile(filepath.Join("testdata", "ask-rule-excerpt.json"))
	if err != nil {
		t.Fatalf("read golden excerpt: %v", err)
	}
	if !jsonEqual(json.RawMessage(askRuleExcerpt), excerpt) {
		t.Errorf("askRuleExcerpt = %s, want testdata capture %s", askRuleExcerpt, excerpt)
	}
}

// TestConfigureOpencodeJSON_GateFailsClosed asserts every gate failure
// mode refuses the emission with an operator-actionable detail and leaves
// no opencode.json behind (SC-FR-025 fail-closed semantics).
func TestConfigureOpencodeJSON_GateFailsClosed(t *testing.T) {
	cases := []struct {
		name        string
		probe       func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error)
		config      string
		wantDetail  string
		wantErrPart string
		probeCalled *bool // non-nil: assert whether the probe ran
	}{
		{
			name: "probe error",
			probe: func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
				return runtimeversion.Result{}, fmt.Errorf("exec: not found")
			},
			wantDetail:  "cannot determine the opencode runtime version; refusing to emit opencode.json",
			wantErrPart: "exec: not found",
		},
		{
			name: "unknown major",
			probe: func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
				return runtimeversion.Result{Major: runtimeversion.Major(3)}, nil
			},
			wantDetail:  "refusing to emit opencode.json; install a supported major, then rerun uf init",
			wantErrPart: "unsupported opencode runtime major v3",
		},
		{
			name: "invalid timeout bound",
			probe: func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
				return runtimeversion.Result{Major: runtimeversion.MajorV1}, nil
			},
			config:      "scaffold:\n  probe_timeout_seconds: \"0\"\n",
			wantDetail:  "refusing to emit opencode.json; fix scaffold.probe_timeout_seconds in .uf/config.yaml, then rerun uf init",
			wantErrPart: "probe timeout",
			probeCalled: new(bool),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.config != "" {
				ufDir := filepath.Join(dir, ".uf")
				if err := os.MkdirAll(ufDir, 0o755); err != nil {
					t.Fatalf("mkdir .uf: %v", err)
				}
				if err := os.WriteFile(filepath.Join(ufDir, "config.yaml"), []byte(c.config), 0o644); err != nil {
					t.Fatalf("write config: %v", err)
				}
			}
			probe := c.probe
			if c.probeCalled != nil {
				probe = func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
					*c.probeCalled = true
					return c.probe(lookPath, timeout)
				}
			}
			opts := &Options{
				TargetDir: dir,
				LookPath:  stubScaffoldLookPath(map[string]string{"dewey": "/usr/local/bin/dewey"}),
				// The probe stub is intentionally set AFTER the
				// counting wrapper so the timeout case can observe it.
				RuntimeProbe: probe,
			}
			results := configureOpencodeJSON(opts)
			if len(results) != 1 {
				t.Fatalf("expected 1 result, got %d: %v", len(results), results)
			}
			if results[0].action != "failed" {
				t.Errorf("expected action 'failed', got %q (%s)", results[0].action, results[0].detail)
			}
			if !strings.Contains(results[0].detail, c.wantDetail) {
				t.Errorf("detail = %q, want it to contain %q", results[0].detail, c.wantDetail)
			}
			if results[0].err == nil || !strings.Contains(results[0].err.Error(), c.wantErrPart) {
				t.Errorf("err = %v, want it to contain %q", results[0].err, c.wantErrPart)
			}
			if _, err := os.Stat(filepath.Join(dir, "opencode.json")); !os.IsNotExist(err) {
				t.Error("opencode.json must not exist after a gate failure")
			}
			if c.probeCalled != nil && *c.probeCalled {
				t.Error("the probe must not run when the configured timeout bound is invalid")
			}
		})
	}
}

// TestConfigureOpencodeJSON_GateSkipsProbeWhenNothingToConfigure asserts
// the probe runs only when there is something to configure — a machine
// with no managed tools is not gated on the runtime version.
func TestConfigureOpencodeJSON_GateSkipsProbeWhenNothingToConfigure(t *testing.T) {
	dir := t.TempDir()
	probeCalled := false
	opts := &Options{
		TargetDir: dir,
		LookPath:  stubScaffoldLookPath(map[string]string{}),
		RuntimeProbe: func(lookPath func(string) (string, error), timeout time.Duration) (runtimeversion.Result, error) {
			probeCalled = true
			return runtimeversion.Result{Major: runtimeversion.MajorV1}, nil
		},
	}

	results := configureOpencodeJSON(opts)
	if results[0].action != "skipped" {
		t.Errorf("expected action 'skipped', got %q", results[0].action)
	}
	if probeCalled {
		t.Error("the probe must not run when nothing needs configuring")
	}
}

// TestConfigureOpencodeJSON_SymlinkEscapeRefused asserts a hostile
// opencode.json symlink pointing outside the target directory is refused
// by the emission-path guard (SC-FR-025 symlink guards).
func TestConfigureOpencodeJSON_SymlinkEscapeRefused(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(dir, "..", "leaked-opencode.json")
	if err := os.Symlink(outside, filepath.Join(dir, "opencode.json")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	opts := newConfigureTestOptions(dir, map[string]string{"dewey": "/usr/local/bin/dewey"})

	results := configureOpencodeJSON(opts)
	if results[0].action != "failed" {
		t.Errorf("expected action 'failed', got %q (%s)", results[0].action, results[0].detail)
	}
	if !strings.Contains(results[0].detail, "refusing write outside the target directory") {
		t.Errorf("detail = %q, want the escape refusal", results[0].detail)
	}
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Error("the escape target must not have been written")
	}
}

// TestV2EnsureAskRule_Direct covers the managed ask-rule slot directly:
// creation, append, in-place replacement of a user variant, duplicate
// collapse, exact-match idempotence, and non-array permissions left
// untouched.
func TestV2EnsureAskRule_Direct(t *testing.T) {
	userRule := `{"action":"read","resource":"file","effect":"allow"}`
	allowVariant := `{"action":"external_directory","resource":"*","effect":"allow"}`
	cases := []struct {
		name        string
		permissions string // empty means the key is absent
		want        string
		wantChanged bool
	}{
		{
			name:        "absent key created",
			permissions: "",
			want:        "[" + askRuleExcerpt + "]",
			wantChanged: true,
		},
		{
			name:        "appended after user rule",
			permissions: "[" + userRule + "]",
			want:        "[" + userRule + "," + askRuleExcerpt + "]",
			wantChanged: true,
		},
		{
			name:        "user variant replaced in place",
			permissions: "[" + allowVariant + "]",
			want:        "[" + askRuleExcerpt + "]",
			wantChanged: true,
		},
		{
			name:        "duplicate managed slots collapsed",
			permissions: "[" + askRuleExcerpt + "," + allowVariant + "]",
			want:        "[" + askRuleExcerpt + "]",
			wantChanged: true,
		},
		{
			name:        "already exact match",
			permissions: "[" + askRuleExcerpt + "]",
			want:        "[" + askRuleExcerpt + "]",
			wantChanged: false,
		},
		{
			name:        "non-array permissions untouched",
			permissions: `{"user":"owned"}`,
			want:        `{"user":"owned"}`,
			wantChanged: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ocMap := make(map[string]json.RawMessage)
			if c.permissions != "" {
				ocMap["permissions"] = json.RawMessage(c.permissions)
			}
			changed := v2EnsureAskRule(ocMap)
			if changed != c.wantChanged {
				t.Errorf("changed = %v, want %v", changed, c.wantChanged)
			}
			if !jsonEqual(ocMap["permissions"], json.RawMessage(c.want)) {
				t.Errorf("permissions = %s, want %s", ocMap["permissions"], c.want)
			}
		})
	}
}

// TestV2EnsureExperimentalTodo_Direct covers the todo flag merge: absent
// created, sibling keys preserved, false upgraded, true idempotent, and
// non-object values left untouched.
func TestV2EnsureExperimentalTodo_Direct(t *testing.T) {
	cases := []struct {
		name        string
		existing    string // empty means the key is absent
		want        string
		wantChanged bool
	}{
		{name: "absent key created", existing: "", want: `{"todo":true}`, wantChanged: true},
		{name: "sibling key preserved", existing: `{"other":true}`, want: `{"other":true,"todo":true}`, wantChanged: true},
		{name: "false upgraded", existing: `{"todo":false}`, want: `{"todo":true}`, wantChanged: true},
		{name: "already enabled", existing: `{"todo":true}`, want: `{"todo":true}`, wantChanged: false},
		{name: "non-object untouched", existing: `"user-owned"`, want: `"user-owned"`, wantChanged: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ocMap := make(map[string]json.RawMessage)
			if c.existing != "" {
				ocMap["experimental"] = json.RawMessage(c.existing)
			}
			changed := v2EnsureExperimentalTodo(ocMap)
			if changed != c.wantChanged {
				t.Errorf("changed = %v, want %v", changed, c.wantChanged)
			}
			if !jsonEqual(ocMap["experimental"], json.RawMessage(c.want)) {
				t.Errorf("experimental = %s, want %s", ocMap["experimental"], c.want)
			}
		})
	}
}

// TestManagedPluginEntries_MajorForms pins the registration entry form
// per major: v1 file paths, v2 directory entries, in managed order.
func TestManagedPluginEntries_MajorForms(t *testing.T) {
	wantV1 := []string{
		"./" + mapAssetPath(invokeAgentPluginAsset),
		"./" + mapAssetPath(reviewDispatchPluginAsset),
		"./" + mapAssetPath(ufWorkflowPluginAsset),
		"./" + mapAssetPath(ufFinalePluginAsset),
	}
	assertStringSlicesEqual(t, "v1 entries", managedPluginEntries(runtimeversion.MajorV1), wantV1)

	wantV2 := []string{
		"./" + filepath.Dir(mapAssetPath(invokeAgentPluginAsset)),
		"./" + filepath.Dir(mapAssetPath(reviewDispatchPluginAsset)),
		"./" + filepath.Dir(mapAssetPath(ufWorkflowPluginAsset)),
		"./" + filepath.Dir(mapAssetPath(ufFinalePluginAsset)),
	}
	assertStringSlicesEqual(t, "v2 entries", managedPluginEntries(runtimeversion.MajorV2), wantV2)
}

// seedLegacyV1PluginConfig writes a v1-shaped opencode.json registering
// the managed plugins as individual file paths — exactly as the v1 emitter
// writes them — optionally with extra entries appended.
func seedLegacyV1PluginConfig(t *testing.T, dir string, extra ...string) {
	t.Helper()
	entries := append([]string{}, managedPluginEntries(runtimeversion.MajorV1)...)
	entries = append(entries, extra...)
	legacy := map[string]any{
		"$schema": "https://opencode.ai/config.json",
		"plugin":  entries,
	}
	seed, err := json.MarshalIndent(legacy, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy config: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "opencode.json"), append(seed, '\n'), 0o644); err != nil {
		t.Fatalf("write opencode.json: %v", err)
	}
}

// TestV2MigrateLegacyPluginEntries_Direct covers the migration's unit
// contract (SC-FR-031): file entries become directory entries, managed
// entries land on their canonical registration, duplicates collapse, the
// legacy key is removed, and user-owned non-array shapes are untouched.
func TestV2MigrateLegacyPluginEntries_Direct(t *testing.T) {
	managedV1 := managedPluginEntries(runtimeversion.MajorV1)
	managedV2 := managedPluginEntries(runtimeversion.MajorV2)
	jsonArray := func(entries ...string) string {
		t.Helper()
		b, err := json.Marshal(entries)
		if err != nil {
			t.Fatalf("marshal entries: %v", err)
		}
		return string(b)
	}
	cases := []struct {
		name        string
		legacy      string // "plugin" value; "" = key absent
		existingV2  string // "plugins" value; "" = key absent
		wantPlugins string // expected "plugins" value; "" = key absent
		wantChanged bool
	}{
		{
			name:        "no legacy key is a no-op",
			legacy:      "",
			existingV2:  jsonArray(managedV2[0]),
			wantPlugins: jsonArray(managedV2[0]),
			wantChanged: false,
		},
		{
			name:        "managed file entries become directory entries",
			legacy:      jsonArray(managedV1...),
			existingV2:  "",
			wantPlugins: jsonArray(managedV2...),
			wantChanged: true,
		},
		{
			name:        "user script entry migrates to its directory",
			legacy:      jsonArray("./.opencode/plugins/my-helper/index.ts"),
			wantPlugins: jsonArray("./.opencode/plugins/my-helper"),
			wantChanged: true,
		},
		{
			name:        "script extension variants migrate",
			legacy:      jsonArray("./x/index.mjs", "./y/plugin.JS"),
			wantPlugins: jsonArray("./x", "./y"),
			wantChanged: true,
		},
		{
			name:        "package specifiers pass through",
			legacy:      jsonArray("some-npm-plugin", "node:other-plugin"),
			wantPlugins: jsonArray("some-npm-plugin", "node:other-plugin"),
			wantChanged: true,
		},
		{
			name:        "directory entry with a dot in its name passes through",
			legacy:      jsonArray("./plugins/v2.0"),
			wantPlugins: jsonArray("./plugins/v2.0"),
			wantChanged: true,
		},
		{
			name:        "swarm plugin dropped",
			legacy:      jsonArray("opencode-swarm-plugin", "./x/index.ts"),
			wantPlugins: jsonArray("./x"),
			wantChanged: true,
		},
		{
			name:        "duplicate across keys collapses",
			legacy:      jsonArray(managedV1[0]),
			existingV2:  jsonArray(managedV2[0]),
			wantPlugins: jsonArray(managedV2[0]),
			wantChanged: true,
		},
		{
			name:        "spelling variant of a managed entry canonicalizes",
			legacy:      jsonArray(".opencode/plugins/invoke-agent/index.ts"),
			existingV2:  jsonArray("./.opencode/plugins/invoke-agent"),
			wantPlugins: jsonArray(managedV2[0]),
			wantChanged: true,
		},
		{
			name:        "file-form entry inside the v2 key normalizes",
			legacy:      jsonArray(managedV1[0]),
			existingV2:  jsonArray("./.opencode/plugins/invoke-agent/index.ts", "./user-plugin"),
			wantPlugins: jsonArray(managedV2[0], "./user-plugin"),
			wantChanged: true,
		},
		{
			name:        "empty legacy array removes both keys",
			legacy:      "[]",
			wantPlugins: "",
			wantChanged: true,
		},
		{
			name:        "non-array legacy value untouched",
			legacy:      `[["name",{"options":true}]]`,
			wantPlugins: "",
			wantChanged: false,
		},
		{
			name:        "non-array plugins value blocks migration",
			legacy:      jsonArray(managedV1...),
			existingV2:  `{"user":"owned"}`,
			wantPlugins: `{"user":"owned"}`,
			wantChanged: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ocMap := make(map[string]json.RawMessage)
			if c.legacy != "" {
				ocMap["plugin"] = json.RawMessage(c.legacy)
			}
			if c.existingV2 != "" {
				ocMap["plugins"] = json.RawMessage(c.existingV2)
			}

			changed := v2MigrateLegacyPluginEntries(ocMap)
			if changed != c.wantChanged {
				t.Errorf("changed = %v, want %v", changed, c.wantChanged)
			}
			if c.wantChanged {
				if _, ok := ocMap["plugin"]; ok {
					t.Error(`the legacy "plugin" key must be removed once its entries migrated`)
				}
			} else if c.legacy != "" {
				if _, ok := ocMap["plugin"]; !ok {
					t.Error("an untouched user-owned legacy value must keep the plugin key")
				}
			}
			raw, hasPlugins := ocMap["plugins"]
			if c.wantPlugins == "" {
				if hasPlugins {
					t.Errorf("plugins = %s, want the key absent", raw)
				}
				return
			}
			if !hasPlugins {
				t.Fatalf("plugins key not found, want %s", c.wantPlugins)
			}
			if !jsonEqual(raw, json.RawMessage(c.wantPlugins)) {
				t.Errorf("plugins = %s, want %s", raw, c.wantPlugins)
			}
		})
	}
}

// TestSCFR031_FileEntriesMigrateToDirectoryForm proves the spec scenario:
// a target whose opencode.json registers the managed plugins as individual
// files (v1 form) is upgraded in place when v2 is detected — each entry
// replaced by its directory-form entry, registered exactly once, with no
// legacy "plugin" key left behind.
func TestSCFR031_FileEntriesMigrateToDirectoryForm(t *testing.T) {
	dir := t.TempDir()
	writeManagedPluginSources(t, dir)
	seedLegacyV1PluginConfig(t, dir, "./.opencode/plugins/my-helper/index.ts")

	results := configureOpencodeJSON(newV2TestOptions(dir))
	if results[0].action != "configured" {
		t.Fatalf("expected action 'configured', got %q (%s)", results[0].action, results[0].detail)
	}

	emitted, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatalf("read emitted opencode.json: %v", err)
	}
	var ocMap map[string]json.RawMessage
	if err := json.Unmarshal(emitted, &ocMap); err != nil {
		t.Fatalf("parse emitted opencode.json: %v", err)
	}
	if _, ok := ocMap["plugin"]; ok {
		t.Error(`the v1 "plugin" key must be removed once its entries migrated (leaving it duplicates every registration)`)
	}
	pluginsRaw, ok := ocMap["plugins"]
	if !ok {
		t.Fatal(`the v2 "plugins" key must carry the migrated registrations`)
	}
	var plugins []string
	if err := json.Unmarshal(pluginsRaw, &plugins); err != nil {
		t.Fatalf("parse plugins: %v", err)
	}
	// The user entry migrates alongside the managed ones, each exactly
	// once, in the registration order the v1 config carried.
	want := append(managedPluginEntries(runtimeversion.MajorV2), "./.opencode/plugins/my-helper")
	assertStringSlicesEqual(t, "plugins", plugins, want)
}

// TestSCFR031_RerunIsIdempotent proves the spec's idempotence scenario:
// re-running uf init on an already-migrated target rewrites nothing and
// each plugin still appears exactly once.
func TestSCFR031_RerunIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	writeManagedPluginSources(t, dir)
	seedLegacyV1PluginConfig(t, dir)

	if results := configureOpencodeJSON(newV2TestOptions(dir)); results[0].action != "configured" {
		t.Fatalf("first run: expected action 'configured', got %q (%s)", results[0].action, results[0].detail)
	}
	before, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatalf("read migrated opencode.json: %v", err)
	}

	results := configureOpencodeJSON(newV2TestOptions(dir))
	if results[0].action != "already configured" {
		t.Fatalf("second run: expected action 'already configured', got %q (%s)", results[0].action, results[0].detail)
	}
	after, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatalf("reread opencode.json: %v", err)
	}
	if string(before) != string(after) {
		t.Error("re-running uf init on a migrated target must rewrite nothing (idempotent)")
	}

	var ocMap map[string]json.RawMessage
	if err := json.Unmarshal(after, &ocMap); err != nil {
		t.Fatalf("parse migrated opencode.json: %v", err)
	}
	if _, ok := ocMap["plugin"]; ok {
		t.Error(`the v1 "plugin" key must stay absent on re-run`)
	}
	var plugins []string
	if err := json.Unmarshal(ocMap["plugins"], &plugins); err != nil {
		t.Fatalf("parse plugins: %v", err)
	}
	counts := make(map[string]int)
	for _, p := range plugins {
		counts[p]++
	}
	for _, managed := range managedPluginEntries(runtimeversion.MajorV2) {
		if counts[managed] != 1 {
			t.Errorf("plugin %s registered %d times after re-run, want exactly once", managed, counts[managed])
		}
	}
}

// TestSCFR031_V1RuntimeDoesNotMigrateFileEntries pins the major gate: a
// v1 runtime keeps the v1 individual-file entries under the "plugin" key
// and never creates the v2 "plugins" key (SC-FR-025 "v2 project not
// produced on v1" applied to the migration).
func TestSCFR031_V1RuntimeDoesNotMigrateFileEntries(t *testing.T) {
	dir := t.TempDir()
	writeManagedPluginSources(t, dir)
	seedLegacyV1PluginConfig(t, dir)

	results := configureOpencodeJSON(newConfigureTestOptions(dir, map[string]string{"dewey": "/usr/local/bin/dewey"}))
	if results[0].action != "configured" {
		t.Fatalf("expected action 'configured', got %q (%s)", results[0].action, results[0].detail)
	}

	emitted, err := os.ReadFile(filepath.Join(dir, "opencode.json"))
	if err != nil {
		t.Fatalf("read emitted opencode.json: %v", err)
	}
	var ocMap map[string]json.RawMessage
	if err := json.Unmarshal(emitted, &ocMap); err != nil {
		t.Fatalf("parse emitted opencode.json: %v", err)
	}
	if _, ok := ocMap["plugins"]; ok {
		t.Error(`a v1 runtime must not create the v2 "plugins" key`)
	}
	var plugins []string
	if err := json.Unmarshal(ocMap["plugin"], &plugins); err != nil {
		t.Fatalf("parse plugin: %v", err)
	}
	assertStringSlicesEqual(t, "plugin", plugins, managedPluginEntries(runtimeversion.MajorV1))
}
