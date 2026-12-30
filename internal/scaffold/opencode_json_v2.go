package scaffold

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/unbound-force/unbound-force/internal/runtimeversion"
)

// MCP server entry bytes per major (SC-FR-025). The pinned v2 binary
// (@opencode/cli@2.6.6) drops an `enabled` field from mcp entries during
// normalization, so v2 entries carry only type and command; v1 keeps the
// historical shape byte-for-byte.
const (
	v1DeweyMCPEntry = `{
    "type": "local",
    "command": ["dewey", "serve", "--vault", "."],
    "enabled": true
  }`
	v2DeweyMCPEntry = `{
    "type": "local",
    "command": ["dewey", "serve", "--vault", "."]
  }`
	v1ReplicatorMCPEntry = `{
    "type": "local",
    "command": ["replicator", "serve"],
    "enabled": true
  }`
	v2ReplicatorMCPEntry = `{
    "type": "local",
    "command": ["replicator", "serve"]
  }`
)

// askRuleExcerpt is the golden external_directory ask-rule entry captured
// from the verified @opencode/cli@2.6.6 permissions surface (SC-FR-025,
// data.md ask_rule_excerpt). The golden copy the drift tests compare against
// lives at internal/scaffold/testdata/ask-rule-excerpt.json; the emitted
// entry and the stored excerpt MUST stay byte-identical after canonical
// marshaling, and a test enforces the pairing so neither drifts alone.
const askRuleExcerpt = `{"action":"external_directory","resource":"*","effect":"ask"}`

// managedMCPNames are the MCP server names uf init owns. The managed move
// and the container helpers touch only these names; any other key under the
// user's mcp maps is user-owned and preserved untouched.
var managedMCPNames = []string{"dewey", "replicator"}

// mcpDeweyEntry returns the dewey MCP server entry bytes for the major.
func mcpDeweyEntry(major runtimeversion.Major) string {
	if major == runtimeversion.MajorV2 {
		return v2DeweyMCPEntry
	}
	return v1DeweyMCPEntry
}

// mcpReplicatorEntry returns the replicator MCP server entry bytes for the
// major.
func mcpReplicatorEntry(major runtimeversion.Major) string {
	if major == runtimeversion.MajorV2 {
		return v2ReplicatorMCPEntry
	}
	return v1ReplicatorMCPEntry
}

// mcpServerEntry reports the named MCP server entry from the major's
// canonical container: ocMap["mcp"][name] on v1, ocMap["mcp"]["servers"][name]
// on v2 (SC-FR-025, "mcp.servers nesting"). An unparseable or missing
// container reports no entry, matching the v1 emitter's historical behavior.
func mcpServerEntry(ocMap map[string]json.RawMessage, major runtimeversion.Major, name string) (json.RawMessage, bool) {
	mcpRaw, ok := ocMap["mcp"]
	if !ok {
		return nil, false
	}
	var mcpMap map[string]json.RawMessage
	if json.Unmarshal(mcpRaw, &mcpMap) != nil {
		return nil, false
	}
	if major == runtimeversion.MajorV2 {
		serversRaw, has := mcpMap["servers"]
		if !has {
			return nil, false
		}
		var servers map[string]json.RawMessage
		if json.Unmarshal(serversRaw, &servers) != nil {
			return nil, false
		}
		entry, has := servers[name]
		return entry, has
	}
	entry, has := mcpMap[name]
	return entry, has
}

// setMCPServerEntry writes the named MCP server entry into the major's
// canonical container, creating missing intermediate maps. Other entries in
// the container — including entries the user owns — are preserved. An
// unparseable existing container is reset to an empty map, matching the v1
// emitter's historical get-or-create behavior.
func setMCPServerEntry(ocMap map[string]json.RawMessage, major runtimeversion.Major, name string, entry json.RawMessage) {
	var mcpMap map[string]json.RawMessage
	if mcpRaw, ok := ocMap["mcp"]; ok {
		if json.Unmarshal(mcpRaw, &mcpMap) != nil {
			mcpMap = make(map[string]json.RawMessage)
		}
	} else {
		mcpMap = make(map[string]json.RawMessage)
	}
	if major == runtimeversion.MajorV2 {
		var servers map[string]json.RawMessage
		if serversRaw, has := mcpMap["servers"]; has {
			if json.Unmarshal(serversRaw, &servers) != nil || servers == nil {
				servers = make(map[string]json.RawMessage)
			}
		} else {
			servers = make(map[string]json.RawMessage)
		}
		servers[name] = entry
		serversJSON, _ := json.Marshal(servers)
		mcpMap["servers"] = json.RawMessage(serversJSON)
	} else {
		mcpMap[name] = entry
	}
	mcpJSON, _ := json.Marshal(mcpMap)
	ocMap["mcp"] = json.RawMessage(mcpJSON)
}

// v2MoveLegacyMCPEntries relocates the managed MCP server entries from the
// v1-shaped containers into the v2-native mcp.servers nesting: entries
// directly under "mcp" and entries under the pre-v1 "mcpServers" key. A
// destination that already carries the name wins and the legacy duplicate
// is dropped; a legacy container left empty is removed. Only managedMCPNames
// move — user-owned entries in either container are preserved in place.
func v2MoveLegacyMCPEntries(ocMap map[string]json.RawMessage) bool {
	changed := false
	for _, legacyKey := range []string{"mcp", "mcpServers"} {
		for _, name := range managedMCPNames {
			legacyRaw, ok := ocMap[legacyKey]
			if !ok {
				continue
			}
			var legacyMap map[string]json.RawMessage
			if json.Unmarshal(legacyRaw, &legacyMap) != nil {
				continue
			}
			entry, has := legacyMap[name]
			if !has {
				continue
			}
			if _, exists := mcpServerEntry(ocMap, runtimeversion.MajorV2, name); exists {
				// The v2-native container already registers the server;
				// the legacy entry is dead surface — drop it.
				delete(legacyMap, name)
				changed = true
			} else {
				setMCPServerEntry(ocMap, runtimeversion.MajorV2, name, entry)
				delete(legacyMap, name)
				changed = true
			}
			if len(legacyMap) == 0 {
				delete(ocMap, legacyKey)
			} else if marshaled, err := json.Marshal(legacyMap); err == nil {
				ocMap[legacyKey] = json.RawMessage(marshaled)
			}
		}
	}
	return changed
}

// pluginScriptExtensions are the file extensions a v1 individual-file
// plugin entry can carry. An entry with one of these is an
// individual-file registration — the only path form v1 writes — and
// migrates to its containing directory, the form v2 loads. Entries
// without one (directory entries, package specifiers) are already
// v2-loadable and pass through unchanged.
var pluginScriptExtensions = []string{".ts", ".js", ".mjs", ".cjs", ".mts", ".cts"}

// pluginDirectoryForm converts a plugin registration entry to its v2
// directory-form equivalent (SC-FR-031). An entry carrying a script
// extension is an individual-file registration and maps to its containing
// directory — the form v2 loads — and every managed spelling then
// canonicalizes to exactly the registration a fresh v2 emission writes.
// Everything else (directory entries, package specifiers) is already
// v2-loadable and is returned unchanged.
func pluginDirectoryForm(entry string) string {
	directory := entry
	ext := strings.ToLower(filepath.Ext(entry))
	for _, scriptExt := range pluginScriptExtensions {
		if ext == scriptExt {
			directory = filepath.Dir(entry)
			// filepath.Dir cleans away the "./" prefix the scaffold's
			// v1 entries carry; re-attach it so a migrated entry keeps
			// the spelling the emission writes.
			if directory != "." && strings.HasPrefix(entry, "./") && !strings.HasPrefix(directory, "./") {
				directory = "./" + directory
			}
			break
		}
	}
	clean := filepath.Clean(directory)
	for _, canonical := range managedPluginEntries(runtimeversion.MajorV2) {
		if clean == filepath.Clean(canonical) {
			return canonical
		}
	}
	return directory
}

// v2MigrateLegacyPluginEntries migrates the v1 individual-file plugin
// registrations (the "plugin" array) into the v2-native "plugins" array in
// directory form (SC-FR-031). Every file entry becomes its directory form,
// managed entries land on their canonical registration, duplicates collapse
// by cleaned path so each plugin ends up registered exactly once, and the
// legacy "plugin" key is removed — leaving it behind would register every
// migrated plugin a second time on v2. Entries already in the "plugins"
// array pass through the same conversion, so a stray file-form entry or a
// hand-edited managed spelling cannot survive as a second registration. The
// migration is idempotent: with no legacy key present it changes nothing.
//
// User-owned shapes are preserved, never clobbered: a legacy "plugin" value
// that is not a string array, or an existing "plugins" value that is not a
// string array, is left untouched and the migration reports no change.
func v2MigrateLegacyPluginEntries(ocMap map[string]json.RawMessage) bool {
	legacyRaw, hasLegacy := ocMap["plugin"]
	if !hasLegacy {
		return false
	}
	var legacy []string
	if json.Unmarshal(legacyRaw, &legacy) != nil {
		// User-owned non-array shape: leave untouched.
		return false
	}
	var existing []string
	if pluginsRaw, hasPluginsKey := ocMap["plugins"]; hasPluginsKey {
		if json.Unmarshal(pluginsRaw, &existing) != nil {
			// Merging into a user-owned non-array plugins value would
			// clobber it; the legacy entries stay in place.
			return false
		}
	}
	joined := make([]string, 0, len(existing)+len(legacy))
	joined = append(joined, existing...)
	joined = append(joined, legacy...)
	seen := make(map[string]bool, len(joined))
	next := make([]string, 0, len(joined))
	for _, entry := range joined {
		// Dropped long ago by the v1 emitter; never resurrect it.
		if entry == "opencode-swarm-plugin" {
			continue
		}
		migrated := pluginDirectoryForm(entry)
		key := filepath.Clean(migrated)
		if seen[key] {
			continue
		}
		seen[key] = true
		next = append(next, migrated)
	}
	if len(next) == 0 {
		delete(ocMap, "plugins")
	} else {
		marshaled, err := json.Marshal(next)
		if err != nil {
			return false
		}
		ocMap["plugins"] = json.RawMessage(marshaled)
	}
	delete(ocMap, "plugin")
	return true
}

// v2EnsureAskRule guarantees the external_directory ask rule is present in
// the emitted permissions array (SC-FR-025): v2 defaults to allow-by-default
// and OPENCODE_PERMISSION is inert, so the rule — which asks before any
// access to paths outside the project directory — must travel in
// opencode.json itself. The managed slot is the first permissions entry
// whose action is "external_directory" and whose resource is "*": it is
// replaced in place with the golden excerpt, later duplicates are dropped,
// and a config with no slot gains one appended. A user-owned non-array
// permissions value is left untouched. Returns true when the map changed.
func v2EnsureAskRule(ocMap map[string]json.RawMessage) bool {
	askRule := json.RawMessage(askRuleExcerpt)
	raw, ok := ocMap["permissions"]
	if !ok {
		ocMap["permissions"] = json.RawMessage("[" + askRuleExcerpt + "]")
		return true
	}
	var entries []json.RawMessage
	if json.Unmarshal(raw, &entries) != nil {
		// User-owned non-array shape: leave untouched rather than clobber.
		return false
	}
	changed := false
	next := make([]json.RawMessage, 0, len(entries)+1)
	placed := false
	for _, entry := range entries {
		if isManagedAskSlot(entry) {
			if !placed {
				if !jsonEqual(entry, askRule) {
					changed = true
				}
				next = append(next, askRule)
				placed = true
			} else {
				// Duplicate managed slot: keep exactly one.
				changed = true
			}
			continue
		}
		next = append(next, entry)
	}
	if !placed {
		next = append(next, askRule)
		changed = true
	}
	if changed {
		marshaled, err := json.Marshal(next)
		if err != nil {
			return false
		}
		ocMap["permissions"] = json.RawMessage(marshaled)
	}
	return changed
}

// isManagedAskSlot reports whether a permissions entry is the managed
// external_directory ask-rule slot: an object with action
// "external_directory" and resource "*" (any effect — a user's allow or deny
// variant still owns the slot, keeping the rule exactly once).
func isManagedAskSlot(entry json.RawMessage) bool {
	var obj map[string]json.RawMessage
	if json.Unmarshal(entry, &obj) != nil {
		return false
	}
	var action, resource string
	if !unmarshalStringField(obj, "action", &action) || !unmarshalStringField(obj, "resource", &resource) {
		return false
	}
	return action == "external_directory" && resource == "*"
}

// unmarshalStringField extracts a string field from a raw JSON object.
func unmarshalStringField(obj map[string]json.RawMessage, field string, out *string) bool {
	raw, ok := obj[field]
	if !ok {
		return false
	}
	return json.Unmarshal(raw, out) == nil
}

// jsonEqual reports whether two raw JSON values are equal after canonical
// marshaling, ignoring formatting and key order. The ask-rule byte-match
// (SC-FR-025, data.md ask_rule_excerpt) is asserted this way: the emitted
// entry and the stored golden excerpt must carry identical JSON bytes.
func jsonEqual(a, b json.RawMessage) bool {
	var av, bv any
	if json.Unmarshal(a, &av) != nil || json.Unmarshal(b, &bv) != nil {
		return false
	}
	am, aerr := json.Marshal(av)
	bm, berr := json.Marshal(bv)
	return aerr == nil && berr == nil && bytes.Equal(am, bm)
}

// v2EnsureExperimentalTodo enables experimental.todo on v2 (spike R6: v1
// silently drops the key, so it stays v2-only), merging into an existing
// experimental object without disturbing sibling keys. A user-owned
// non-object experimental value is left untouched. Returns true when the
// map changed.
func v2EnsureExperimentalTodo(ocMap map[string]json.RawMessage) bool {
	raw, ok := ocMap["experimental"]
	if !ok {
		ocMap["experimental"] = json.RawMessage(`{"todo": true}`)
		return true
	}
	var expMap map[string]json.RawMessage
	if json.Unmarshal(raw, &expMap) != nil {
		// User-owned non-object shape: leave untouched.
		return false
	}
	if todoRaw, has := expMap["todo"]; has {
		var todo bool
		if json.Unmarshal(todoRaw, &todo) == nil && todo {
			return false
		}
	}
	expMap["todo"] = json.RawMessage("true")
	marshaled, err := json.Marshal(expMap)
	if err != nil {
		return false
	}
	ocMap["experimental"] = json.RawMessage(marshaled)
	return true
}

// applyV2NativeShapes guarantees the v2-only managed shapes in the emitted
// opencode.json (SC-FR-025) and reports whether the map changed. It bundles
// the external_directory ask rule — which preserves v1's deny-by-default
// posture under v2's allow-by-default permissions model and MUST travel in
// the emitted opencode.json itself (OPENCODE_PERMISSION is inert on v2) —
// with experimental.todo, which restores the todo tool on v2 and is
// silently dropped by v1 (spike R6).
//
// Deliberately NOT emitted on v2: `agents.build.system`. The change spec's
// prose lists "agents and system entries" among the v2 shapes, but the
// strategic parent FR-018, the emission contract, and SC-FR-025's own
// testable scenario all omit it. Probe evidence from the pinned
// @opencode/cli@2.6.6 shows v2 loads .opencode/agents/*.md files natively
// and the build agent's prompt is baked into the runtime — a config-level
// system entry would override that prompt for every v2 target. Existing
// user `agents` config is preserved untouched on both majors. Divergence
// flagged for the change author in the task report.
func applyV2NativeShapes(ocMap map[string]json.RawMessage) bool {
	changed := v2EnsureAskRule(ocMap)
	if v2EnsureExperimentalTodo(ocMap) {
		changed = true
	}
	return changed
}
