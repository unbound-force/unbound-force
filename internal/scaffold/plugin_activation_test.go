package scaffold

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestRun_InstallsProbesAndAtomicallyActivatesReviewPlugins(t *testing.T) {
	targetDir := t.TempDir()
	opencodeDir := filepath.Join(targetDir, ".opencode")
	configPath := filepath.Join(targetDir, "opencode.json")
	config := []byte("{\n  \"plugin\": [\"user-owned-plugin\"]\n}\n")
	if err := os.WriteFile(configPath, config, 0o644); err != nil {
		t.Fatalf("write opencode.json: %v", err)
	}

	var events []string
	var stageRoot string
	renameCount := 0
	pluginDestinations := []string{
		filepath.Join(opencodeDir, "plugins", "invoke-agent"),
		filepath.Join(opencodeDir, "plugins", "review-dispatch"),
	}
	assertPluginsAbsent := func(phase string) {
		t.Helper()
		for _, destination := range pluginDestinations {
			if _, err := os.Stat(filepath.Join(destination, "index.ts")); !os.IsNotExist(err) {
				t.Fatalf("%s: plugin source became auto-discoverable at %s: %v", phase, destination, err)
			}
		}
	}

	opts := Options{
		TargetDir: targetDir,
		Version:   "1.0.0-test",
		Stdout:    &bytes.Buffer{},
		// Pin the runtime probe to v1 so the opencode.json emission is
		// deterministic (SC-FR-025); the LookPath stub below resolves
		// "opencode" for plugin activation, not for a real probe run.
		RuntimeProbe: stubRuntimeProbeV1,
		LookPath: func(name string) (string, error) {
			events = append(events, "lookpath "+name)
			switch name {
			case "node", "npm", "opencode":
				return filepath.Join("/tools", name), nil
			default:
				return "", fmt.Errorf("executable %q not found", name)
			}
		},
		ExecCmd: func(name string, args ...string) ([]byte, error) {
			t.Fatalf("unexpected cwd-dependent command %s %v", name, args)
			return nil, nil
		},
		ExecCmdInDir: func(dir, name string, args ...string) ([]byte, error) {
			if dir != opencodeDir {
				t.Fatalf("command directory = %q, want %q", dir, opencodeDir)
			}
			assertPluginsAbsent("before " + filepath.Base(name))
			command := filepath.Base(name) + " " + strings.Join(args, " ")
			switch command {
			case "node --version":
				events = append(events, command)
				return []byte("v22.15.0\r\n"), nil
			case "npm --version":
				events = append(events, command)
				return []byte("10.9.2\n"), nil
			case "npm install --ignore-scripts --omit=dev --no-package-lock --no-audit --no-fund":
				events = append(events, command)
				return nil, nil
			case "opencode debug config":
				if stageRoot == "" {
					t.Fatal("probe ran before external staging")
				}
				if strings.HasPrefix(stageRoot, filepath.Join(opencodeDir, "plugins")+string(filepath.Separator)) {
					t.Fatalf("stage %q is inside auto-discovery", stageRoot)
				}
				for _, stagedPath := range []string{
					filepath.Join(stageRoot, "plugins", "invoke-agent", "index.ts"),
					filepath.Join(stageRoot, "plugins", "review-dispatch", "index.ts"),
					filepath.Join(stageRoot, "lib", "review-dispatch-lesson-proposal.ts"),
					filepath.Join(stageRoot, "lib", "review-dispatch-sibling-evidence.ts"),
					filepath.Join(stageRoot, "lib", "reviewer-manifest.ts"),
				} {
					if _, err := os.Stat(stagedPath); err != nil {
						t.Fatalf("probe ran before staged input %s existed: %v", stagedPath, err)
					}
				}
				probe, err := os.ReadFile(filepath.Join(opencodeDir, "plugins", pluginProbeDirectoryName, "index.ts"))
				if err != nil {
					t.Fatalf("read generated probe: %v", err)
				}
				if strings.Contains(string(probe), "plan_review_dispatch") {
					events = append(events, "tool-definition probe")
				} else {
					events = append(events, "import probe")
				}
				return []byte("{}\n"), nil
			default:
				t.Fatalf("unexpected command %q", command)
				return nil, nil
			}
		},
		MkdirTemp: func(dir, pattern string) (string, error) {
			if dir != opencodeDir || pattern != ".uf-review-plugins-" {
				t.Fatalf("MkdirTemp(%q, %q), want target .opencode external stage", dir, pattern)
			}
			var err error
			stageRoot, err = os.MkdirTemp(dir, pattern)
			return stageRoot, err
		},
		WriteFile: func(path string, data []byte, perm os.FileMode) error {
			installedPluginsDir := filepath.Join(opencodeDir, "plugins")
			invokeDest := filepath.Join(installedPluginsDir, "invoke-agent", "index.ts")
			reviewDest := filepath.Join(installedPluginsDir, "review-dispatch", "index.ts")
			switch path {
			case invokeDest:
				if renameCount == 0 {
					assertPluginsAbsent("before atomic activation")
				}
				events = append(events, "activate invoke-agent")
				renameCount++
			case reviewDest:
				if renameCount == 0 {
					assertPluginsAbsent("before atomic activation")
				}
				events = append(events, "activate review-dispatch")
				renameCount++
			}
			return os.WriteFile(path, data, perm)
		},
		Rename: func(source, destination string) error {
			t.Fatalf("unexpected Rename call: %s -> %s", source, destination)
			return nil
		},
	}

	result, err := Run(opts)
	if err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	wantActivationEvents := []string{
		"lookpath node",
		"node --version",
		"lookpath npm",
		"npm --version",
		"npm install --ignore-scripts --omit=dev --no-package-lock --no-audit --no-fund",
		"lookpath opencode",
		"import probe",
		"tool-definition probe",
		"activate invoke-agent",
		"activate review-dispatch",
	}
	if len(events) < len(wantActivationEvents) || !reflect.DeepEqual(events[:len(wantActivationEvents)], wantActivationEvents) {
		t.Errorf("activation operation order =\n%v\nwant prefix\n%v", events, wantActivationEvents)
	}

	for _, assetPath := range []string{invokeAgentPluginAsset, reviewDispatchPluginAsset, ufWorkflowPluginAsset, ufFinalePluginAsset} {
		targetPath := filepath.Join(targetDir, mapAssetPath(assetPath))
		got, err := os.ReadFile(targetPath)
		if err != nil {
			t.Fatalf("read activated plugin %s: %v", assetPath, err)
		}
		want, err := assetContent(assetPath)
		if err != nil {
			t.Fatalf("read embedded plugin %s: %v", assetPath, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("activated plugin %s differs from embedded source", assetPath)
		}
		if !containsPath(result.Created, mapAssetPath(assetPath)) {
			t.Errorf("activated plugin %s missing from result.Created", assetPath)
		}
	}
	gotConfig, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read opencode.json: %v", err)
	}
	var gotOC map[string]json.RawMessage
	if err := json.Unmarshal(gotConfig, &gotOC); err != nil {
		t.Fatalf("parse opencode.json: %v", err)
	}
	gotPlugins := getPlugins(t, gotOC)
	wantPlugins := []string{
		"user-owned-plugin",
		"./" + mapAssetPath(invokeAgentPluginAsset),
		"./" + mapAssetPath(reviewDispatchPluginAsset),
		"./" + mapAssetPath(ufWorkflowPluginAsset),
		"./" + mapAssetPath(ufFinalePluginAsset),
	}
	if len(gotPlugins) != len(wantPlugins) {
		t.Fatalf("plugin array = %v, want %v", gotPlugins, wantPlugins)
	}
	for i := range wantPlugins {
		if gotPlugins[i] != wantPlugins[i] {
			t.Errorf("plugin[%d] = %q, want %q", i, gotPlugins[i], wantPlugins[i])
		}
	}
}

// TestSCFR003_ForeignLockSurvivesRun composes the observable behavior
// behind the "Lock written by another tool" scenario: a foreign lock
// written into the target before Run() survives byte-identical, is
// never reported as written, and the activation install runs with
// --no-package-lock so the lock is neither read nor written.
func TestSCFR003_ForeignLockSurvivesRun(t *testing.T) {
	targetDir := t.TempDir()
	opencodeDir := filepath.Join(targetDir, ".opencode")
	if err := os.MkdirAll(opencodeDir, 0o755); err != nil {
		t.Fatalf("create .opencode dir: %v", err)
	}

	// opencode.json with a user-owned plugin so the activation probe
	// has a config to read, matching the other activation tests.
	opencodeJSON := "{\n  \"plugin\": [\"user-owned-plugin\"]\n}\n"
	if err := os.WriteFile(filepath.Join(targetDir, "opencode.json"), []byte(opencodeJSON), 0o644); err != nil {
		t.Fatalf("write opencode.json: %v", err)
	}

	// A realistic foreign lock, diverging from anything the scaffold
	// ships, pre-written before Run().
	foreignLock := []byte(`{
  "name": "foreign-project",
  "version": "1.0.0",
  "lockfileVersion": 3,
  "requires": true,
  "packages": {
    "": {
      "name": "foreign-project",
      "version": "1.0.0",
      "dependencies": {
        "left-pad": "^1.3.0"
      }
    },
    "node_modules/left-pad": {
      "version": "1.3.0",
      "resolved": "https://registry.npmjs.org/left-pad/-/left-pad-1.3.0.tgz",
      "integrity": "sha512-XI5MPZVNTjYzN4Gk+lnMdFuZ2swrEHP7t6v/psU7hWSKVstLgvXWraHbjS4bPT/MGY4wdJhWN7EjJSbO9MBzA==",
      "license": "MIT"
    }
  }
}
`)
	lockPath := filepath.Join(opencodeDir, "package-lock.json")
	if err := os.WriteFile(lockPath, foreignLock, 0o644); err != nil {
		t.Fatalf("pre-write foreign lock: %v", err)
	}

	var stdout bytes.Buffer
	opts := reviewPluginRunOpts(t, targetDir, &stdout, false)
	baseExec := opts.ExecCmdInDir
	var installCommands []string
	opts.ExecCmdInDir = func(dir, name string, args ...string) ([]byte, error) {
		command := filepath.Base(name) + " " + strings.Join(args, " ")
		if strings.HasPrefix(command, "npm install") {
			installCommands = append(installCommands, command)
		}
		return baseExec(dir, name, args...)
	}

	result, err := Run(opts)
	if err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}

	// The foreign lock must survive byte-identical.
	got, readErr := os.ReadFile(lockPath)
	if readErr != nil {
		t.Fatalf("foreign lock removed by Run(): %v", readErr)
	}
	if !bytes.Equal(got, foreignLock) {
		t.Error("foreign lock content was modified by Run()")
	}

	// Run() must not report the foreign lock in any write group.
	lockRel := filepath.ToSlash(filepath.Join(".opencode", "package-lock.json"))
	for name, group := range map[string][]string{
		"Created":     result.Created,
		"Overwritten": result.Overwritten,
		"Updated":     result.Updated,
	} {
		if containsPath(group, lockRel) {
			t.Errorf("foreign lock reported as %s by Run()", name)
		}
	}

	// The activation install must have run without touching the lock.
	if len(installCommands) == 0 {
		t.Fatal("activation install never ran; test cannot verify the lock is not read")
	}
	for _, command := range installCommands {
		if !strings.Contains(command, "--no-package-lock") {
			t.Errorf("install command %q must pin --no-package-lock so the foreign lock is neither read nor written", command)
		}
	}
}

// TestRun_PreservesTargetDevDependenciesWhenUpdatingManifest composes
// the refresh path behind design D2a: a target whose .opencode/package.json
// carries an older shipped pin plus its own devDependencies is refreshed to
// the current shipped pins, and the devDependencies survive the merge.
// Seeding with an older pin forces the merged manifest to differ from the
// existing file, so the write path runs and the manifest is reported as
// Updated rather than Skipped.
func TestRun_PreservesTargetDevDependenciesWhenUpdatingManifest(t *testing.T) {
	targetDir := t.TempDir()
	opencodeDir := filepath.Join(targetDir, ".opencode")
	if err := os.MkdirAll(opencodeDir, 0o755); err != nil {
		t.Fatalf("create .opencode dir: %v", err)
	}

	// opencode.json with a user-owned plugin so the activation probe
	// has a config to read, matching the other activation tests.
	opencodeJSON := "{\n  \"plugin\": [\"user-owned-plugin\"]\n}\n"
	if err := os.WriteFile(filepath.Join(targetDir, "opencode.json"), []byte(opencodeJSON), 0o644); err != nil {
		t.Fatalf("write opencode.json: %v", err)
	}

	// A previously-scaffolded manifest: an older shipped pin plus the
	// target's own devDependencies (the vitest 5 suite a repository
	// running the plugin suite itself declares locally).
	seeded := `{
  "name": "target-project",
  "private": true,
  "dependencies": {
    "@opencode-ai/plugin": "1.4.10"
  },
  "devDependencies": {
    "@vitest/coverage-v8": "5.0.3",
    "vitest": "5.0.3"
  }
}
`
	manifestPath := filepath.Join(opencodeDir, "package.json")
	if err := os.WriteFile(manifestPath, []byte(seeded), 0o644); err != nil {
		t.Fatalf("seed target manifest: %v", err)
	}

	var stdout bytes.Buffer
	result, err := Run(reviewPluginRunOpts(t, targetDir, &stdout, false))
	if err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}

	// The differing manifest must have gone through the write path.
	manifestRel := filepath.ToSlash(filepath.Join(".opencode", "package.json"))
	if !containsPath(result.Updated, manifestRel) {
		t.Errorf("refreshed manifest not reported in Updated (Created=%v Overwritten=%v Updated=%v Skipped=%v)",
			result.Created, result.Overwritten, result.Updated, result.Skipped)
	}

	got, readErr := os.ReadFile(manifestPath)
	if readErr != nil {
		t.Fatalf("read refreshed manifest: %v", readErr)
	}
	var written struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(got, &written); err != nil {
		t.Fatalf("refreshed manifest is not valid JSON: %v", err)
	}

	// The shipped pins must have been refreshed to the current ones.
	if have := written.Dependencies["@opencode-ai/plugin"]; have != "1.19.0" {
		t.Errorf("shipped pin @opencode-ai/plugin = %q, want 1.19.0", have)
	}
	if have := written.Dependencies["zod"]; have != "4.6.6" {
		t.Errorf("shipped pin zod = %q, want 4.6.6", have)
	}

	// The target's devDependencies must survive the refresh.
	for _, dep := range []struct{ name, want string }{
		{"vitest", "5.0.3"},
		{"@vitest/coverage-v8", "5.0.3"},
	} {
		if have, ok := written.DevDependencies[dep.name]; !ok {
			t.Errorf("devDependency %q stripped by Run()", dep.name)
		} else if have != dep.want {
			t.Errorf("devDependency %q = %q, want %q", dep.name, have, dep.want)
		}
	}

	// A second run must be idempotent: the preserve-before-skip wiring
	// merges devDependencies before the byte-equal comparison, so the
	// merged manifest equals what is on disk and the file is reported
	// Skipped rather than Updated. A reorder that compares before the
	// merge would re-report Updated on every run.
	var secondStdout strings.Builder
	result2, err := Run(reviewPluginRunOpts(t, targetDir, &secondStdout, false))
	if err != nil {
		t.Fatalf("second Run(): %v", err)
	}
	if containsPath(result2.Updated, manifestRel) {
		t.Errorf("second run re-reported manifest in Updated (Skipped=%v)", result2.Skipped)
	}
	if !containsPath(result2.Skipped, manifestRel) {
		t.Errorf("second run did not report manifest in Skipped (Updated=%v)", result2.Updated)
	}
	stable, stableErr := os.ReadFile(manifestPath)
	if stableErr != nil {
		t.Fatalf("read manifest after second run: %v", stableErr)
	}
	if !bytes.Equal(got, stable) {
		t.Errorf("manifest changed between identical runs:\nfirst:  %s\nsecond: %s", got, stable)
	}
}

// reviewPluginRunOpts builds an Options whose injected command fakes drive
// the review plugin activation flow. When failInstall is true, `npm install`
// returns an error (soft failure); otherwise the full install → probe →
// atomic activate path succeeds.
func reviewPluginRunOpts(t *testing.T, targetDir string, stdout io.Writer, failInstall bool) Options {
	t.Helper()
	opencodeDir := filepath.Join(targetDir, ".opencode")
	return Options{
		TargetDir: targetDir,
		Version:   "1.0.0-test",
		Stdout:    stdout,
		LookPath: func(name string) (string, error) {
			switch name {
			case "node", "npm", "opencode":
				return filepath.Join("/tools", name), nil
			default:
				return "", fmt.Errorf("executable %q not found", name)
			}
		},
		ExecCmd: func(name string, args ...string) ([]byte, error) {
			t.Fatalf("unexpected cwd-dependent command %s %v", name, args)
			return nil, nil
		},
		ExecCmdInDir: func(dir, name string, args ...string) ([]byte, error) {
			if dir != opencodeDir {
				t.Fatalf("command directory = %q, want %q", dir, opencodeDir)
			}
			command := filepath.Base(name) + " " + strings.Join(args, " ")
			switch command {
			case "node --version":
				return []byte("v22.15.0\r\n"), nil
			case "npm --version":
				return []byte("10.9.2\n"), nil
			case "npm install --ignore-scripts --omit=dev --no-package-lock --no-audit --no-fund":
				if failInstall {
					return []byte("npm ERR! code ENOTCACHED\n"), fmt.Errorf("npm install failed: offline")
				}
				return nil, nil
			case "opencode debug config":
				return []byte("{}\n"), nil
			default:
				t.Fatalf("unexpected command %q", command)
				return nil, nil
			}
		},
		MkdirTemp: func(dir, pattern string) (string, error) {
			return os.MkdirTemp(dir, pattern)
		},
		Rename: func(source, destination string) error {
			return os.Rename(source, destination)
		},
	}
}

func TestRun_PartialResultOnPluginActivationFailure(t *testing.T) {
	targetDir := t.TempDir()
	opencodeDir := filepath.Join(targetDir, ".opencode")
	var stdout bytes.Buffer

	result, err := Run(reviewPluginRunOpts(t, targetDir, &stdout, true))
	if err != nil {
		t.Fatalf("Run() error = %v, want nil (soft failure exits zero)", err)
	}
	if result.Status != resultStatusPartial {
		t.Errorf("Run() Status = %q, want %q", result.Status, resultStatusPartial)
	}
	if result.FailedSubTools != 1 {
		t.Errorf("Run() FailedSubTools = %d, want 1", result.FailedSubTools)
	}
	if len(result.Created) == 0 {
		t.Error("Run() Created is empty, want repairable scaffold assets retained")
	}

	// Plugin sources must not be left in auto-discovery on failure.
	for _, destination := range []string{
		filepath.Join(opencodeDir, "plugins", "invoke-agent", "index.ts"),
		filepath.Join(opencodeDir, "plugins", "review-dispatch", "index.ts"),
	} {
		if _, statErr := os.Stat(destination); !os.IsNotExist(statErr) {
			t.Errorf("plugin source became auto-discoverable at %s: %v", destination, statErr)
		}
	}

	// The failed and inactive sub-tool plus remediation must be surfaced.
	out := stdout.String()
	for _, want := range []string{"review-plugins", "failed", "activation: inactive", "npm install --ignore-scripts --omit=dev --no-package-lock"} {
		if !strings.Contains(out, want) {
			t.Errorf("Run() output does not surface %q:\n%s", want, out)
		}
	}
}

// TestSCFR004_OfflineInstallFailure composes the SC-FR-004 "Offline
// install failure" scenario through Run(): when npm cannot reach its
// dependencies, no plugin source becomes auto-discoverable, and the
// remediation names both the lockless install command and the pinned
// npm 11 escape hatch (the Makefile PLUGIN_TEST_NPM twin) for targets
// whose npm 10 crashes resolving devDependencies.
func TestSCFR004_OfflineInstallFailure(t *testing.T) {
	root := findProjectRoot(t)
	if root == "" {
		t.Fatal("project root not found")
	}
	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatalf("read Makefile: %v", err)
	}
	match := regexp.MustCompile(`(?m)^PLUGIN_TEST_NPM \?= (npx -y npm@(\d+)\.\S+)$`).FindStringSubmatch(string(makefile))
	if match == nil {
		t.Fatal("Makefile does not declare PLUGIN_TEST_NPM as an npx -y npm@ pin")
	}
	escapeHatch, major := match[1], match[2]
	if major != "11" {
		t.Fatalf("PLUGIN_TEST_NPM pins npm major %s, want 11 (the runner class the scenario names)", major)
	}

	targetDir := t.TempDir()
	var stdout bytes.Buffer
	result, err := Run(reviewPluginRunOpts(t, targetDir, &stdout, true))
	if err != nil {
		t.Fatalf("Run() error = %v, want nil (soft failure exits zero)", err)
	}
	if result.FailedSubTools != 1 {
		t.Errorf("Run() FailedSubTools = %d, want 1 (the failed install)", result.FailedSubTools)
	}

	// THEN no plugin source remains in .opencode/plugins/.
	pluginsDir := filepath.Join(targetDir, ".opencode", "plugins")
	if entries, readErr := os.ReadDir(pluginsDir); readErr == nil {
		for _, entry := range entries {
			t.Errorf("plugin source left in auto-discovery after offline failure: %s", entry.Name())
		}
	} else if !os.IsNotExist(readErr) {
		t.Fatalf("read %s: %v", pluginsDir, readErr)
	}

	// AND remediation names the lockless install and the escape hatch.
	out := stdout.String()
	for _, want := range []string{
		"npm install --ignore-scripts --omit=dev --no-package-lock",
		escapeHatch,
		"npm 10 crashes resolving devDependencies",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("offline failure output does not name %q:\n%s", want, out)
		}
	}
}

func TestRun_IndependentSubtoolsContinueOnPluginFailure(t *testing.T) {
	targetDir := t.TempDir()
	var stdout bytes.Buffer

	result, err := Run(reviewPluginRunOpts(t, targetDir, &stdout, true))
	if err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}

	// The .gitignore sub-tool runs independently of plugin activation.
	gitignorePath := filepath.Join(targetDir, ".gitignore")
	data, readErr := os.ReadFile(gitignorePath)
	if readErr != nil {
		t.Fatalf("read .gitignore: %v", readErr)
	}
	if !strings.Contains(string(data), gitignoreMarker) {
		t.Error(".gitignore missing UF ignore block; independent sub-tool did not run")
	}

	// Other scaffold assets (non-plugin) were still deployed.
	if !containsPath(result.Created, ".opencode/agents/cobalt-crush-dev.md") {
		t.Error("independent scaffold assets missing from result.Created despite plugin failure")
	}
}

func TestRun_IdempotentRetryAfterPluginFailure(t *testing.T) {
	targetDir := t.TempDir()

	// First run: npm install fails → soft partial result, no plugin source.
	firstOut := &bytes.Buffer{}
	first, err := Run(reviewPluginRunOpts(t, targetDir, firstOut, true))
	if err != nil {
		t.Fatalf("first Run() error = %v, want nil", err)
	}
	if first.Status != resultStatusPartial || first.FailedSubTools != 1 {
		t.Fatalf("first Run() = Status %q / FailedSubTools %d, want partial/1", first.Status, first.FailedSubTools)
	}

	// Second run: npm install succeeds → plugins activate, result fully populated.
	secondOut := &bytes.Buffer{}
	second, err := Run(reviewPluginRunOpts(t, targetDir, secondOut, false))
	if err != nil {
		t.Fatalf("second Run() error = %v, want nil (idempotent retry)", err)
	}
	if second.Status != "" {
		t.Errorf("second Run() Status = %q, want empty (success)", second.Status)
	}
	if second.FailedSubTools != 0 {
		t.Errorf("second Run() FailedSubTools = %d, want 0", second.FailedSubTools)
	}
	for _, assetPath := range []string{invokeAgentPluginAsset, reviewDispatchPluginAsset, ufWorkflowPluginAsset, ufFinalePluginAsset} {
		targetPath := filepath.Join(targetDir, mapAssetPath(assetPath))
		if _, statErr := os.Stat(targetPath); statErr != nil {
			t.Errorf("retry did not activate plugin source %s: %v", assetPath, statErr)
		}
		if !containsPath(second.Created, mapAssetPath(assetPath)) {
			t.Errorf("retry did not record activated plugin %s in result.Created", assetPath)
		}
	}
}

func TestStageReviewPluginSources_CoversImportedLibModules(t *testing.T) {
	stageRoot := t.TempDir()
	opts := &Options{
		MkdirAll:  os.MkdirAll,
		WriteFile: os.WriteFile,
	}
	if err := stageReviewPluginSources(opts, stageRoot); err != nil {
		t.Fatalf("stageReviewPluginSources() error: %v", err)
	}

	// The lib layout is flat: every module lives at opencode/lib/<name>.ts and
	// imports siblings as "./<name>.js". Specifiers that escape the flat
	// grammars below — parent-relative "../x.js" imports or nested "./x/y.js"
	// paths — would silently skip the closure walk, so they fail the test
	// loudly through the non-flat scans instead.
	pluginLibSpecifier := regexp.MustCompile(`["']\.\./\.\./lib/([A-Za-z0-9._-]+)\.js["']`)
	libLocalSpecifier := regexp.MustCompile(`["']\./([A-Za-z0-9._-]+)\.js["']`)
	nonFlatPluginLibSpecifier := regexp.MustCompile(`["']\.\./\.\./lib/[A-Za-z0-9._-]*/[^"']*\.js["']`)
	nonFlatLibSpecifier := regexp.MustCompile(`["']\.\./[^"']*\.js["']|["']\./[A-Za-z0-9._-]*/[^"']*\.js["']`)

	stagedPluginAssets := []string{
		invokeAgentPluginAsset,
		reviewDispatchPluginAsset,
		ufWorkflowPluginAsset,
		ufFinalePluginAsset,
	}

	// requiredModules is the transitive closure of lib modules referenced by
	// the staged plugin sources and their staged lib imports.
	requiredModules := make(map[string]bool)
	var requireModule func(name string)
	requireModule = func(name string) {
		if requiredModules[name] {
			return
		}
		requiredModules[name] = true
		content, err := assetContent("opencode/lib/" + name + ".ts")
		if err != nil {
			// assetContent failures are reported by the assertion loop
			// below; the walk cannot traverse a module with no
			// embedded asset.
			return
		}
		for _, match := range libLocalSpecifier.FindAllStringSubmatch(string(content), -1) {
			requireModule(match[1])
		}
		for _, match := range nonFlatLibSpecifier.FindAllString(string(content), -1) {
			t.Errorf("lib module %s contains a non-flat local import %s; the closure walk covers only the flat opencode/lib layout", name, match)
		}
	}

	for _, assetPath := range stagedPluginAssets {
		content, err := assetContent(assetPath)
		if err != nil {
			t.Fatalf("read embedded plugin %s: %v", assetPath, err)
		}
		for _, match := range pluginLibSpecifier.FindAllStringSubmatch(string(content), -1) {
			requireModule(match[1])
		}
		for _, match := range nonFlatPluginLibSpecifier.FindAllString(string(content), -1) {
			t.Errorf("plugin %s contains a non-flat lib import %s; the closure walk covers only the flat opencode/lib layout", assetPath, match)
		}
	}

	if len(requiredModules) == 0 {
		t.Fatal("no lib modules derived from staged plugin sources; closure extraction found no specifiers")
	}

	for module := range requiredModules {
		assetPath := "opencode/lib/" + module + ".ts"
		embedded, err := assetContent(assetPath)
		if err != nil {
			t.Errorf("lib module %s referenced by staged sources has no embedded asset %s: %v", module, assetPath, err)
			continue
		}
		stagedPath := filepath.Join(stageRoot, "lib", module+".ts")
		staged, err := os.ReadFile(stagedPath)
		if err != nil {
			t.Errorf("lib module %s referenced by staged sources is missing from the staging list (%s): %v", module, stagedPath, err)
			continue
		}
		// Content lockstep: staged sources must stay byte-identical to the
		// embedded assets the closure walk derives from. A divergence would
		// deploy review plugins whose staged copy silently drifts from the
		// embedded registry.
		if !bytes.Equal(staged, embedded) {
			t.Errorf("staged lib module %s (%s) differs from embedded asset %s", module, stagedPath, assetPath)
		}
		// Ownership lockstep: every module the staged plugins import must be
		// tool-owned so uf init overwrites it in generated projects, and a
		// Divisor asset so DivisorOnly deployments stage it. A module missing
		// from either registry would stage once and then drift.
		if !isToolOwned(assetPath) {
			t.Errorf("lib module %s is imported by staged plugin sources but isToolOwned(%s) is false; uf init would never update it", module, assetPath)
		}
		if !isDivisorAsset(assetPath) {
			t.Errorf("lib module %s is imported by staged plugin sources but isDivisorAsset(%s) is false; DivisorOnly deployments would not stage it", module, assetPath)
		}
	}
}

func TestAtomicallyActivateReviewPlugins_Branches(t *testing.T) {
	// Test the three branches of the idempotency guard by actually calling atomicallyActivateReviewPlugins
	// rather than testing the logic directly

	tempDir := t.TempDir()
	pluginsDir := filepath.Join(tempDir, ".opencode", "plugins")

	// Test case 1: Force refresh
	t.Run("Force refresh", func(t *testing.T) {
		// Create staged plugin directories and files
		stagedBase := filepath.Join(tempDir, "stage1")
		stagedInvokeAgentDir := filepath.Join(stagedBase, "plugins", "invoke-agent")
		stagedReviewDispatchDir := filepath.Join(stagedBase, "plugins", "review-dispatch")

		if err := os.MkdirAll(stagedInvokeAgentDir, 0o755); err != nil {
			t.Fatalf("mkdir staged invoke-agent plugin dir: %v", err)
		}
		if err := os.MkdirAll(stagedReviewDispatchDir, 0o755); err != nil {
			t.Fatalf("mkdir staged review-dispatch plugin dir: %v", err)
		}

		if err := os.WriteFile(filepath.Join(stagedInvokeAgentDir, "index.ts"), []byte("// invoke-agent content"), 0o644); err != nil {
			t.Fatalf("write staged invoke-agent index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedReviewDispatchDir, "index.ts"), []byte("// review-dispatch content"), 0o644); err != nil {
			t.Fatalf("write staged review-dispatch index.ts: %v", err)
		}
		stagedUfWorkflowDir := filepath.Join(stagedBase, "plugins", "uf-workflow")
		if err := os.MkdirAll(stagedUfWorkflowDir, 0o755); err != nil {
			t.Fatalf("mkdir staged uf-workflow plugin dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedUfWorkflowDir, "index.ts"), []byte("// uf-workflow content"), 0o644); err != nil {
			t.Fatalf("write staged uf-workflow index.ts: %v", err)
		}
		stagedUfFinaleDir := filepath.Join(stagedBase, "plugins", "uf-finale")
		if err := os.MkdirAll(stagedUfFinaleDir, 0o755); err != nil {
			t.Fatalf("mkdir staged uf-finale plugin dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedUfFinaleDir, "index.ts"), []byte("// uf-finale content"), 0o644); err != nil {
			t.Fatalf("write staged uf-finale index.ts: %v", err)
		}

		// Debug: Check if the source directories exist
		if _, err := os.Stat(stagedInvokeAgentDir); err != nil {
			t.Fatalf("staged invoke-agent directory does not exist: %v", err)
		}
		if _, err := os.Stat(stagedReviewDispatchDir); err != nil {
			t.Fatalf("staged review-dispatch directory does not exist: %v", err)
		}
		if _, err := os.Stat(filepath.Join(stagedInvokeAgentDir, "index.ts")); err != nil {
			t.Fatalf("staged invoke-agent index.ts does not exist: %v", err)
		}
		if _, err := os.Stat(filepath.Join(stagedReviewDispatchDir, "index.ts")); err != nil {
			t.Fatalf("staged review-dispatch index.ts does not exist: %v", err)
		}

		// Print the actual paths for debugging
		t.Logf("stageRoot: %s", stagedBase)
		t.Logf("stagedInvokeAgentDir: %s", stagedInvokeAgentDir)
		t.Logf("stagedReviewDispatchDir: %s", stagedReviewDispatchDir)

		// Create installed plugin directories and files with different content
		installedInvokeAgentDir := filepath.Join(pluginsDir, "invoke-agent")
		installedReviewDispatchDir := filepath.Join(pluginsDir, "review-dispatch")

		if err := os.MkdirAll(installedInvokeAgentDir, 0o755); err != nil {
			t.Fatalf("mkdir installed invoke-agent plugin dir: %v", err)
		}
		if err := os.MkdirAll(installedReviewDispatchDir, 0o755); err != nil {
			t.Fatalf("mkdir installed review-dispatch plugin dir: %v", err)
		}

		if err := os.WriteFile(filepath.Join(installedInvokeAgentDir, "index.ts"), []byte("// old invoke-agent content"), 0o644); err != nil {
			t.Fatalf("write installed invoke-agent index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedReviewDispatchDir, "index.ts"), []byte("// old review-dispatch content"), 0o644); err != nil {
			t.Fatalf("write installed review-dispatch index.ts: %v", err)
		}
		installedUfWorkflowDir := filepath.Join(pluginsDir, "uf-workflow")
		if err := os.MkdirAll(installedUfWorkflowDir, 0o755); err != nil {
			t.Fatalf("mkdir installed uf-workflow plugin dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedUfWorkflowDir, "index.ts"), []byte("// old uf-workflow content"), 0o644); err != nil {
			t.Fatalf("write installed uf-workflow index.ts: %v", err)
		}
		installedUfFinaleDir := filepath.Join(pluginsDir, "uf-finale")
		if err := os.MkdirAll(installedUfFinaleDir, 0o755); err != nil {
			t.Fatalf("mkdir installed uf-finale plugin dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedUfFinaleDir, "index.ts"), []byte("// old uf-finale content"), 0o644); err != nil {
			t.Fatalf("write installed uf-finale index.ts: %v", err)
		}

		// Create options with Force=true
		opts := &Options{
			TargetDir: tempDir,
			Force:     true,
			Stat:      os.Stat,
			Lstat:     os.Lstat,
			ReadFile:  os.ReadFile,
			WriteFile: os.WriteFile,
			RemoveAll: os.RemoveAll,
			Rename:    os.Rename,
			MkdirAll:  os.MkdirAll,
		}

		// Ensure the plugins directory exists before calling the function
		if err := os.MkdirAll(pluginsDir, 0o755); err != nil {
			t.Fatalf("mkdir plugins directory: %v", err)
		}

		// Call the actual function
		activated, err := atomicallyActivateReviewPlugins(opts, stagedBase)
		if err != nil {
			t.Fatalf("atomicallyActivateReviewPlugins failed: %v", err)
		}

		// Verify that plugins were activated
		if len(activated) != 4 {
			t.Errorf("expected 4 activated plugins, got %d", len(activated))
		}

		// Verify that staged directories were removed
		if _, err := os.Stat(stagedInvokeAgentDir); !os.IsNotExist(err) {
			t.Error("staged invoke-agent directory should have been removed")
		}
		if _, err := os.Stat(stagedReviewDispatchDir); !os.IsNotExist(err) {
			t.Error("staged review-dispatch directory should have been removed")
		}

		// Verify that installed files now have the new content
		invokeContent, err := os.ReadFile(filepath.Join(installedInvokeAgentDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed invoke-agent content: %v", err)
		}
		if string(invokeContent) != "// invoke-agent content" {
			t.Error("installed invoke-agent content was not updated")
		}

		reviewContent, err := os.ReadFile(filepath.Join(installedReviewDispatchDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed review-dispatch content: %v", err)
		}
		if string(reviewContent) != "// review-dispatch content" {
			t.Error("installed review-dispatch content was not updated")
		}
		ufWorkflowContent, err := os.ReadFile(filepath.Join(installedUfWorkflowDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed uf-workflow content: %v", err)
		}
		if string(ufWorkflowContent) != "// uf-workflow content" {
			t.Error("installed uf-workflow content was not updated")
		}
		ufFinaleContent, err := os.ReadFile(filepath.Join(installedUfFinaleDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed uf-finale content: %v", err)
		}
		if string(ufFinaleContent) != "// uf-finale content" {
			t.Error("installed uf-finale content was not updated")
		}
	})

	// Test case 2: Content diff refresh
	t.Run("Content diff refresh", func(t *testing.T) {
		// Recreate staged plugin directories and files
		stagedBase := filepath.Join(tempDir, "stage2")
		stagedInvokeAgentDir := filepath.Join(stagedBase, "plugins", "invoke-agent")
		stagedReviewDispatchDir := filepath.Join(stagedBase, "plugins", "review-dispatch")

		if err := os.MkdirAll(stagedInvokeAgentDir, 0o755); err != nil {
			t.Fatalf("mkdir staged invoke-agent plugin dir: %v", err)
		}
		if err := os.MkdirAll(stagedReviewDispatchDir, 0o755); err != nil {
			t.Fatalf("mkdir staged review-dispatch plugin dir: %v", err)
		}

		if err := os.WriteFile(filepath.Join(stagedInvokeAgentDir, "index.ts"), []byte("// new invoke-agent content"), 0o644); err != nil {
			t.Fatalf("write staged invoke-agent index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedReviewDispatchDir, "index.ts"), []byte("// new review-dispatch content"), 0o644); err != nil {
			t.Fatalf("write staged review-dispatch index.ts: %v", err)
		}
		stagedUfWorkflowDir := filepath.Join(stagedBase, "plugins", "uf-workflow")
		if err := os.MkdirAll(stagedUfWorkflowDir, 0o755); err != nil {
			t.Fatalf("mkdir staged uf-workflow plugin dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedUfWorkflowDir, "index.ts"), []byte("// new uf-workflow content"), 0o644); err != nil {
			t.Fatalf("write staged uf-workflow index.ts: %v", err)
		}
		stagedUfFinaleDir := filepath.Join(stagedBase, "plugins", "uf-finale")
		if err := os.MkdirAll(stagedUfFinaleDir, 0o755); err != nil {
			t.Fatalf("mkdir staged uf-finale plugin dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedUfFinaleDir, "index.ts"), []byte("// new uf-finale content"), 0o644); err != nil {
			t.Fatalf("write staged uf-finale index.ts: %v", err)
		}

		// Create installed plugin directories and files with different content
		installedInvokeAgentDir := filepath.Join(pluginsDir, "invoke-agent")
		installedReviewDispatchDir := filepath.Join(pluginsDir, "review-dispatch")
		installedUfWorkflowDir := filepath.Join(pluginsDir, "uf-workflow")
		installedUfFinaleDir := filepath.Join(pluginsDir, "uf-finale")

		if err := os.MkdirAll(installedInvokeAgentDir, 0o755); err != nil {
			t.Fatalf("mkdir installed invoke-agent plugin dir: %v", err)
		}
		if err := os.MkdirAll(installedReviewDispatchDir, 0o755); err != nil {
			t.Fatalf("mkdir installed review-dispatch plugin dir: %v", err)
		}
		if err := os.MkdirAll(installedUfWorkflowDir, 0o755); err != nil {
			t.Fatalf("mkdir installed uf-workflow plugin dir: %v", err)
		}
		if err := os.MkdirAll(installedUfFinaleDir, 0o755); err != nil {
			t.Fatalf("mkdir installed uf-finale plugin dir: %v", err)
		}

		if err := os.WriteFile(filepath.Join(installedInvokeAgentDir, "index.ts"), []byte("// old invoke-agent content"), 0o644); err != nil {
			t.Fatalf("write installed invoke-agent index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedReviewDispatchDir, "index.ts"), []byte("// old review-dispatch content"), 0o644); err != nil {
			t.Fatalf("write installed review-dispatch index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedUfWorkflowDir, "index.ts"), []byte("// old uf-workflow content"), 0o644); err != nil {
			t.Fatalf("write installed uf-workflow index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedUfFinaleDir, "index.ts"), []byte("// old uf-finale content"), 0o644); err != nil {
			t.Fatalf("write installed uf-finale index.ts: %v", err)
		}

		// Create options with Force=false
		opts := &Options{
			TargetDir: tempDir,
			Force:     false,
			Stat:      os.Stat,
			Lstat:     os.Lstat,
			ReadFile:  os.ReadFile,
			WriteFile: os.WriteFile,
			RemoveAll: os.RemoveAll,
			Rename:    os.Rename,
			MkdirAll:  os.MkdirAll,
		}

		// Call the actual function
		activated, err := atomicallyActivateReviewPlugins(opts, stagedBase)
		if err != nil {
			t.Fatalf("atomicallyActivateReviewPlugins failed: %v", err)
		}

		// Verify that plugins were activated
		if len(activated) != 4 {
			t.Errorf("expected 4 activated plugins, got %d", len(activated))
		}

		// Verify that staged directories were removed
		if _, err := os.Stat(stagedInvokeAgentDir); !os.IsNotExist(err) {
			t.Error("staged invoke-agent directory should have been removed")
		}
		if _, err := os.Stat(stagedReviewDispatchDir); !os.IsNotExist(err) {
			t.Error("staged review-dispatch directory should have been removed")
		}

		// Verify that installed files now have the new content
		invokeContent, err := os.ReadFile(filepath.Join(installedInvokeAgentDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed invoke-agent content: %v", err)
		}
		if string(invokeContent) != "// new invoke-agent content" {
			t.Error("installed invoke-agent content was not updated")
		}

		reviewContent, err := os.ReadFile(filepath.Join(installedReviewDispatchDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed review-dispatch content: %v", err)
		}
		if string(reviewContent) != "// new review-dispatch content" {
			t.Error("installed review-dispatch content was not updated")
		}
		ufWorkflowContent, err := os.ReadFile(filepath.Join(installedUfWorkflowDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed uf-workflow content: %v", err)
		}
		if string(ufWorkflowContent) != "// new uf-workflow content" {
			t.Error("installed uf-workflow content was not updated")
		}
		ufFinaleContent, err := os.ReadFile(filepath.Join(installedUfFinaleDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed uf-finale content: %v", err)
		}
		if string(ufFinaleContent) != "// new uf-finale content" {
			t.Error("installed uf-finale content was not updated")
		}
	})

	// Test case 3: Identical skip
	t.Run("Identical skip", func(t *testing.T) {
		// Recreate staged plugin directories and files
		stagedBase := filepath.Join(tempDir, "stage3")
		stagedInvokeAgentDir := filepath.Join(stagedBase, "plugins", "invoke-agent")
		stagedReviewDispatchDir := filepath.Join(stagedBase, "plugins", "review-dispatch")

		if err := os.MkdirAll(stagedInvokeAgentDir, 0o755); err != nil {
			t.Fatalf("mkdir staged invoke-agent plugin dir: %v", err)
		}
		if err := os.MkdirAll(stagedReviewDispatchDir, 0o755); err != nil {
			t.Fatalf("mkdir staged review-dispatch plugin dir: %v", err)
		}

		if err := os.WriteFile(filepath.Join(stagedInvokeAgentDir, "index.ts"), []byte("// identical content"), 0o644); err != nil {
			t.Fatalf("write staged invoke-agent index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedReviewDispatchDir, "index.ts"), []byte("// identical content"), 0o644); err != nil {
			t.Fatalf("write staged review-dispatch index.ts: %v", err)
		}
		stagedUfWorkflowDir := filepath.Join(stagedBase, "plugins", "uf-workflow")
		if err := os.MkdirAll(stagedUfWorkflowDir, 0o755); err != nil {
			t.Fatalf("mkdir staged uf-workflow plugin dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedUfWorkflowDir, "index.ts"), []byte("// identical content"), 0o644); err != nil {
			t.Fatalf("write staged uf-workflow index.ts: %v", err)
		}
		stagedUfFinaleDir := filepath.Join(stagedBase, "plugins", "uf-finale")
		if err := os.MkdirAll(stagedUfFinaleDir, 0o755); err != nil {
			t.Fatalf("mkdir staged uf-finale plugin dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(stagedUfFinaleDir, "index.ts"), []byte("// identical content"), 0o644); err != nil {
			t.Fatalf("write staged uf-finale index.ts: %v", err)
		}

		// Create installed plugin directories and files with identical content
		installedInvokeAgentDir := filepath.Join(pluginsDir, "invoke-agent")
		installedReviewDispatchDir := filepath.Join(pluginsDir, "review-dispatch")
		installedUfWorkflowDir := filepath.Join(pluginsDir, "uf-workflow")
		installedUfFinaleDir := filepath.Join(pluginsDir, "uf-finale")

		if err := os.MkdirAll(installedInvokeAgentDir, 0o755); err != nil {
			t.Fatalf("mkdir installed invoke-agent plugin dir: %v", err)
		}
		if err := os.MkdirAll(installedReviewDispatchDir, 0o755); err != nil {
			t.Fatalf("mkdir installed review-dispatch plugin dir: %v", err)
		}
		if err := os.MkdirAll(installedUfWorkflowDir, 0o755); err != nil {
			t.Fatalf("mkdir installed uf-workflow plugin dir: %v", err)
		}
		if err := os.MkdirAll(installedUfFinaleDir, 0o755); err != nil {
			t.Fatalf("mkdir installed uf-finale plugin dir: %v", err)
		}

		if err := os.WriteFile(filepath.Join(installedInvokeAgentDir, "index.ts"), []byte("// identical content"), 0o644); err != nil {
			t.Fatalf("write installed invoke-agent index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedReviewDispatchDir, "index.ts"), []byte("// identical content"), 0o644); err != nil {
			t.Fatalf("write installed review-dispatch index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedUfWorkflowDir, "index.ts"), []byte("// identical content"), 0o644); err != nil {
			t.Fatalf("write installed uf-workflow index.ts: %v", err)
		}
		if err := os.WriteFile(filepath.Join(installedUfFinaleDir, "index.ts"), []byte("// identical content"), 0o644); err != nil {
			t.Fatalf("write installed uf-finale index.ts: %v", err)
		}

		// Create options with Force=false
		opts := &Options{
			TargetDir: tempDir,
			Force:     false,
			Stat:      os.Stat,
			Lstat:     os.Lstat,
			ReadFile:  os.ReadFile,
			RemoveAll: os.RemoveAll,
			Rename:    os.Rename,
			MkdirAll:  os.MkdirAll,
		}

		// Call the actual function
		activated, err := atomicallyActivateReviewPlugins(opts, stagedBase)
		if err != nil {
			t.Fatalf("atomicallyActivateReviewPlugins failed: %v", err)
		}

		// Verify that plugins were activated
		if len(activated) != 4 {
			t.Errorf("expected 4 activated plugins, got %d", len(activated))
		}

		// Verify that staged directories were removed
		if _, err := os.Stat(stagedInvokeAgentDir); !os.IsNotExist(err) {
			t.Error("staged invoke-agent directory should have been removed")
		}
		if _, err := os.Stat(stagedReviewDispatchDir); !os.IsNotExist(err) {
			t.Error("staged review-dispatch directory should have been removed")
		}

		// Verify that installed files now have the new content
		invokeContent, err := os.ReadFile(filepath.Join(installedInvokeAgentDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed invoke-agent content: %v", err)
		}
		if string(invokeContent) != "// identical content" {
			t.Error("installed invoke-agent content should not have changed")
		}

		reviewContent, err := os.ReadFile(filepath.Join(installedReviewDispatchDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed review-dispatch content: %v", err)
		}
		if string(reviewContent) != "// identical content" {
			t.Error("installed review-dispatch content should not have changed")
		}
		ufWorkflowContent, err := os.ReadFile(filepath.Join(installedUfWorkflowDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed uf-workflow content: %v", err)
		}
		if string(ufWorkflowContent) != "// identical content" {
			t.Error("installed uf-workflow content should not have changed")
		}
		ufFinaleContent, err := os.ReadFile(filepath.Join(installedUfFinaleDir, "index.ts"))
		if err != nil {
			t.Fatalf("read installed uf-finale content: %v", err)
		}
		if string(ufFinaleContent) != "// identical content" {
			t.Error("installed uf-finale content should not have changed")
		}
	})
}

// TestSCFR003_RunPreservesTargetDevDependencies exercises the composed
// wiring: Run() must merge a target's devDependencies before the tool-owned
// compare and write, so refreshing the manifest never strips them.
func TestSCFR003_RunPreservesTargetDevDependencies(t *testing.T) {
	const devBlock = "  \"devDependencies\": {\n    \"vitest\": \"5.0.3\"\n  },\n"
	const manifestRel = ".opencode/package.json"

	shipped, err := assetContent(pluginManifestAsset)
	if err != nil {
		t.Fatalf("read shipped manifest: %v", err)
	}
	current := strings.Replace(string(shipped), "  \"overrides\": {\n", devBlock+"  \"overrides\": {\n", 1)
	if current == string(shipped) {
		t.Fatal("shipped manifest has no overrides anchor")
	}
	stale := strings.Replace(current, "\"overrides\": {\n", "\"overrides\": {\n    \"stale-override\": \"1.0.0\",\n", 1)

	tests := []struct {
		name     string
		existing string
		force    bool
		bucket   func(*Result) []string
	}{
		{name: "current manifest is skipped", existing: current, bucket: func(r *Result) []string { return r.Skipped }},
		{name: "stale manifest is updated", existing: stale, bucket: func(r *Result) []string { return r.Updated }},
		{name: "force overwrites", existing: stale, force: true, bucket: func(r *Result) []string { return r.Overwritten }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			manifestPath := filepath.Join(dir, ".opencode", "package.json")
			if err := os.MkdirAll(filepath.Dir(manifestPath), 0o755); err != nil {
				t.Fatalf("create .opencode: %v", err)
			}
			if err := os.WriteFile(manifestPath, []byte(tt.existing), 0o644); err != nil {
				t.Fatalf("write manifest: %v", err)
			}
			var buf bytes.Buffer
			result, err := runScaffoldWithoutExternalTools(t, Options{
				TargetDir: dir,
				Version:   "1.0.0",
				Force:     tt.force,
				Stdout:    &buf,
			})
			if err != nil {
				t.Fatalf("Run() error: %v", err)
			}
			got, err := os.ReadFile(manifestPath)
			if err != nil {
				t.Fatalf("read manifest: %v", err)
			}
			if string(got) != current {
				t.Errorf("manifest after Run() differs from shipped plus devDependencies:\n%s", got)
			}
			if !containsPath(tt.bucket(result), manifestRel) {
				t.Errorf("%s not reported in the expected result bucket: %+v", manifestRel, result)
			}
		})
	}
}

func TestPreservePluginDevDependencies_RestoresRepositoryManifest(t *testing.T) {
	assertRepositoryManifestFixedPoint(t, preservePluginDevDependencies)
}

func TestPreservePluginDevDependencies_Cases(t *testing.T) {
	shipped, err := assetContent(pluginManifestAsset)
	if err != nil {
		t.Fatalf("read shipped manifest: %v", err)
	}
	for _, existing := range []string{`{"dependencies": {"zod": "4.6.6"}}`, `not json`, `{"devDependencies": {}}`} {
		if got := preservePluginDevDependencies(shipped, []byte(existing)); !bytes.Equal(got, shipped) {
			t.Errorf("existing %q: got %s, want the shipped manifest unchanged", existing, got)
		}
	}
	got := preservePluginDevDependencies(shipped, []byte(`{"devDependencies": {"z-tool": ">=1.0.0", "a-tool": "2.0.0"}}`))
	var merged struct {
		DevDependencies map[string]string `json:"devDependencies"`
		Overrides       map[string]string `json:"overrides"`
	}
	if err := json.Unmarshal(got, &merged); err != nil {
		t.Fatalf("merged manifest is not valid JSON: %v\n%s", err, got)
	}
	if merged.DevDependencies["z-tool"] != ">=1.0.0" || merged.DevDependencies["a-tool"] != "2.0.0" || len(merged.Overrides) == 0 {
		t.Errorf("merged = %+v", merged)
	}
	if !bytes.Contains(got, []byte(`"z-tool": ">=1.0.0"`)) || bytes.Index(got, []byte("a-tool")) > bytes.Index(got, []byte("z-tool")) {
		t.Errorf("devDependencies must be sorted and unescaped:\n%s", got)
	}
	if got := preservePluginDevDependencies([]byte("{}\n"), []byte(`{"devDependencies": {"a": "1"}}`)); string(got) != "{}\n" {
		t.Errorf("manifest without an overrides anchor must be returned unchanged, got %s", got)
	}
}

func TestNormalizePluginActivationOptions(t *testing.T) {
	missing := func(o *Options) []string {
		var names []string
		for name, isNil := range map[string]bool{
			"LookPath": o.LookPath == nil, "ExecCmdInDir": o.ExecCmdInDir == nil,
			"ReadFile": o.ReadFile == nil, "Stat": o.Stat == nil, "Lstat": o.Lstat == nil,
			"WriteFile": o.WriteFile == nil, "MkdirTemp": o.MkdirTemp == nil,
			"MkdirAll": o.MkdirAll == nil, "Rename": o.Rename == nil, "RemoveAll": o.RemoveAll == nil,
		} {
			if isNil {
				names = append(names, name)
			}
		}
		return names
	}

	var empty Options
	normalizePluginActivationOptions(&empty)
	if got := missing(&empty); len(got) != 0 {
		t.Errorf("still unset: %v", got)
	}

	injected := errors.New("injected")
	custom := Options{ReadFile: func(string) ([]byte, error) { return nil, injected }}
	normalizePluginActivationOptions(&custom)
	if _, err := custom.ReadFile("x"); !errors.Is(err, injected) {
		t.Errorf("ReadFile error = %v, want the caller's function kept", err)
	}
	if got := missing(&custom); len(got) != 0 {
		t.Errorf("still unset next to a custom ReadFile: %v", got)
	}
}

// probeModuleVars names the probe source's imported module bindings in
// evaluation order.
var probeModuleVars = []string{"invokeAgentPlugin", "reviewDispatchPlugin", "ufWorkflowPlugin", "ufFinalePlugin"}

// probeStagedPluginNames names the staged dual-entry review plugins the
// probe imports through directory-form file URLs.
var probeStagedPluginNames = []string{"invoke-agent", "review-dispatch", "uf-workflow", "uf-finale"}

// TestSCFR029_ProbeResolvesToolDefinitionsUnderV2 exercises both probe
// phases under a v2-pinned runtime per SC-FR-029: runReviewPluginProbe
// writes its probe module under the isolated pluginProbeDirectoryName,
// imports the staged dual-entry plugins through directory-form file
// URLs, and — for the tool-definition phase — resolves each plugin's
// tool map through the PluginModule `server` entry so the probe works
// unchanged on a v2 binary. The probe itself is runtime-agnostic
// (SC-FR-025: a single version decision point, no second detector), so
// the v2 stub pins the scenario's runtime rather than probe branching.
func TestSCFR029_ProbeResolvesToolDefinitionsUnderV2(t *testing.T) {
	tests := []struct {
		name            string
		toolDefinitions bool
	}{
		{name: "import phase", toolDefinitions: false},
		{name: "tool-definition phase", toolDefinitions: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			targetDir := t.TempDir()
			opencodeDir := filepath.Join(targetDir, ".opencode")
			if err := os.MkdirAll(opencodeDir, 0o755); err != nil {
				t.Fatalf("create .opencode dir: %v", err)
			}
			stageRoot := filepath.Join(opencodeDir, ".uf-review-plugins-stage")
			probeDirectory := filepath.Join(opencodeDir, "plugins", pluginProbeDirectoryName)

			debugConfigCalls := 0
			opts := &Options{
				TargetDir:    targetDir,
				RuntimeProbe: stubRuntimeProbeV2,
				MkdirAll:     os.MkdirAll,
				WriteFile:    os.WriteFile,
				ExecCmdInDir: func(dir, name string, args ...string) ([]byte, error) {
					if dir != opencodeDir {
						t.Errorf("command directory = %q, want the .opencode dir %q", dir, opencodeDir)
					}
					if command := filepath.Base(name) + " " + strings.Join(args, " "); command != "opencode debug config" {
						t.Errorf("command = %q, want %q", command, "opencode debug config")
					}
					debugConfigCalls++
					return []byte("{}\n"), nil
				},
			}

			// Stage the real embedded dual-entry plugin sources so the
			// probe's file:// imports point at the modules uf init stages.
			if err := stageReviewPluginSources(opts, stageRoot); err != nil {
				t.Fatalf("stageReviewPluginSources() error: %v", err)
			}

			if err := runReviewPluginProbe(opts, opencodeDir, filepath.Join("/tools", "opencode"), probeDirectory, stageRoot, tt.toolDefinitions); err != nil {
				t.Fatalf("runReviewPluginProbe() error: %v, want nil (SC-FR-029 probe resolves on v2)", err)
			}
			if debugConfigCalls != 1 {
				t.Errorf("opencode debug config ran %d times, want 1", debugConfigCalls)
			}

			// Isolation (SC-FR-029): the probe lives only under
			// pluginProbeDirectoryName inside .opencode/plugins/, beside
			// no managed plugin (those activate only after both probes).
			entries, err := os.ReadDir(filepath.Join(opencodeDir, "plugins"))
			if err != nil {
				t.Fatalf("read plugins dir: %v", err)
			}
			if len(entries) != 1 || entries[0].Name() != pluginProbeDirectoryName {
				t.Fatalf("plugins dir entries = %v, want exactly [%s]", entries, pluginProbeDirectoryName)
			}
			probeBytes, err := os.ReadFile(filepath.Join(probeDirectory, "index.ts"))
			if err != nil {
				t.Fatalf("read generated probe: %v", err)
			}
			probe := string(probeBytes)

			// Directory-form plugin paths: each import is a file URL
			// naming a staged plugin directory's index.ts, and the
			// staged file must exist at that path.
			for _, name := range probeStagedPluginNames {
				stagedPath := filepath.Join(stageRoot, "plugins", name, "index.ts")
				if _, statErr := os.Stat(stagedPath); statErr != nil {
					t.Errorf("staged plugin %s missing: %v", name, statErr)
				}
				if wantImport := fmt.Sprintf("import %s from %q", probeModuleVarFor(name), pluginFileURL(filepath.ToSlash(stagedPath))); !strings.Contains(probe, wantImport) {
					t.Errorf("probe does not import staged %s via its directory-form file URL %q", name, pluginFileURL(filepath.ToSlash(stagedPath)))
				}
			}

			// Call-shape contract: the dual-entry default export is a
			// PluginModule object whose `server` entry is the callable —
			// calling the module itself throws before any tool check
			// runs, on either major.
			for _, module := range probeModuleVars {
				if strings.Contains(probe, fmt.Sprintf("await %s(input)", module)) {
					t.Errorf("probe calls %s directly; the dual-entry default export is a PluginModule object, not a callable", module)
				}
				serverCall := fmt.Sprintf("await %s.server(input)", module)
				if tt.toolDefinitions && !strings.Contains(probe, serverCall) {
					t.Errorf("tool-definition probe does not resolve %s through its server entry", module)
				}
				if !tt.toolDefinitions && strings.Contains(probe, serverCall) {
					t.Errorf("import-phase probe must not invoke %s.server; it only imports the staged modules", module)
				}
			}

			if tt.toolDefinitions {
				// The missing-tool failure paths must name the missing
				// tool (SC-FR-029 "Probe fails when tool missing on v2").
				for _, want := range []string{
					`invoke-agent did not define invoke_agent`,
					`review-dispatch did not define `,
					`uf-workflow did not define resolve_base_ref`,
					`uf-finale did not define uf_finale_startup`,
					`"plan_review_dispatch"`,
					`"finalize_review_dispatch"`,
					`"acquire_sibling_evidence"`,
					`"prepare_lesson_learning"`,
				} {
					if !strings.Contains(probe, want) {
						t.Errorf("tool-definition probe does not name tool check %q", want)
					}
				}
			} else if !strings.Contains(probe, "export default async () => ({})") {
				t.Error("import-phase probe must export a provider-free no-op default")
			}
		})
	}
}

// probeModuleVarFor maps a staged plugin directory name to the probe
// source's module binding for it.
func probeModuleVarFor(name string) string {
	switch name {
	case "invoke-agent":
		return "invokeAgentPlugin"
	case "review-dispatch":
		return "reviewDispatchPlugin"
	case "uf-workflow":
		return "ufWorkflowPlugin"
	case "uf-finale":
		return "ufFinalePlugin"
	}
	return ""
}

// TestSCFR029_ProbeMissingToolErrorNamesToolUnderV2 composes SC-FR-029's
// failure scenario at the Go boundary: a v2 binary whose plugin fails to
// define invoke_agent makes the executed probe throw, and `opencode
// debug config` fails with that error in its output. The staged
// invoke-agent source below genuinely omits the tool, matching what the
// probe asserts; the run must surface an error naming the missing tool.
func TestSCFR029_ProbeMissingToolErrorNamesToolUnderV2(t *testing.T) {
	targetDir := t.TempDir()
	opencodeDir := filepath.Join(targetDir, ".opencode")
	if err := os.MkdirAll(opencodeDir, 0o755); err != nil {
		t.Fatalf("create .opencode dir: %v", err)
	}
	stageRoot := filepath.Join(opencodeDir, ".uf-review-plugins-stage")
	probeDirectory := filepath.Join(opencodeDir, "plugins", pluginProbeDirectoryName)

	opts := &Options{
		TargetDir:    targetDir,
		RuntimeProbe: stubRuntimeProbeV2,
		MkdirAll:     os.MkdirAll,
		WriteFile:    os.WriteFile,
		ExecCmdInDir: func(dir, name string, args ...string) ([]byte, error) {
			// The v2 binary executed the tool-definition probe and the
			// probe threw naming the missing tool; the command exits
			// non-zero carrying that error in its output.
			return []byte("error: invoke-agent did not define invoke_agent\n"), fmt.Errorf("exit status 1")
		},
	}
	if err := stageReviewPluginSources(opts, stageRoot); err != nil {
		t.Fatalf("stageReviewPluginSources() error: %v", err)
	}
	// A staged plugin whose server entry defines no tools — the "plugin
	// fails to define invoke_agent" the scenario names.
	noTools := "export const InvokeAgentPlugin = {\n  id: \"invoke-agent\",\n  server: async () => ({ tool: {} }),\n}\nexport default InvokeAgentPlugin\n"
	if err := os.WriteFile(filepath.Join(stageRoot, "plugins", "invoke-agent", "index.ts"), []byte(noTools), 0o644); err != nil {
		t.Fatalf("stage no-tool invoke-agent: %v", err)
	}

	err := runReviewPluginProbe(opts, opencodeDir, filepath.Join("/tools", "opencode"), probeDirectory, stageRoot, true)
	if err == nil {
		t.Fatal("runReviewPluginProbe() = nil, want an error naming the missing tool")
	}
	for _, want := range []string{"opencode debug config", "invoke-agent did not define invoke_agent"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("runReviewPluginProbe() error %q does not name %q", err, want)
		}
	}
}

// TestSCFR029_RunProbesBothPhasesUnderV2Emission drives the full Run()
// flow with the runtime probe pinned to v2 (SC-FR-029's "GIVEN a v2
// binary on PATH"): the opencode.json emission is v2-native with
// directory-form plugins entries, both probe phases run before atomic
// activation while the probe stays isolated under
// pluginProbeDirectoryName, and the run completes without error.
func TestSCFR029_RunProbesBothPhasesUnderV2Emission(t *testing.T) {
	targetDir := t.TempDir()
	opencodeDir := filepath.Join(targetDir, ".opencode")
	configPath := filepath.Join(targetDir, "opencode.json")
	// A pre-existing v2-shaped user config: the user's own plugin entry
	// must survive alongside the managed directory-form entries.
	config := []byte("{\n  \"plugins\": [\"user-owned-plugin\"]\n}\n")
	if err := os.WriteFile(configPath, config, 0o644); err != nil {
		t.Fatalf("write opencode.json: %v", err)
	}

	var events []string
	managedDestinations := map[string]string{
		"invoke-agent":    filepath.Join(opencodeDir, "plugins", "invoke-agent", "index.ts"),
		"review-dispatch": filepath.Join(opencodeDir, "plugins", "review-dispatch", "index.ts"),
		"uf-workflow":     filepath.Join(opencodeDir, "plugins", "uf-workflow", "index.ts"),
		"uf-finale":       filepath.Join(opencodeDir, "plugins", "uf-finale", "index.ts"),
	}
	probeDir := filepath.Join(opencodeDir, "plugins", pluginProbeDirectoryName)

	// reviewPluginRunOpts supplies the activation-flow plumbing
	// (LookPath, ExecCmd, MkdirTemp, Rename); the v2 specifics — the
	// stubbed runtime probe, the probe-aware command mock, and the
	// activation recorder — are layered on top.
	opts := reviewPluginRunOpts(t, targetDir, io.Discard, false)
	opts.RuntimeProbe = stubRuntimeProbeV2
	opts.ExecCmdInDir = func(dir, name string, args ...string) ([]byte, error) {
		if dir != opencodeDir {
			t.Fatalf("command directory = %q, want %q", dir, opencodeDir)
		}
		command := filepath.Base(name) + " " + strings.Join(args, " ")
		switch command {
		case "node --version":
			return []byte("v22.15.0\r\n"), nil
		case "npm --version":
			return []byte("10.9.2\n"), nil
		case "npm install --ignore-scripts --omit=dev --no-package-lock --no-audit --no-fund":
			return nil, nil
		case "opencode debug config":
			// Isolation: while the probes run, the only UF entry
			// under .opencode/plugins/ is the probe directory; the
			// managed plugins must not be auto-discoverable yet.
			pluginsEntries, readErr := os.ReadDir(filepath.Join(opencodeDir, "plugins"))
			if readErr != nil {
				t.Fatalf("read plugins dir during probe: %v", readErr)
			}
			for _, entry := range pluginsEntries {
				if entry.Name() != pluginProbeDirectoryName {
					t.Fatalf("probe isolation broken: %s became auto-discoverable before activation", entry.Name())
				}
			}
			if _, statErr := os.Stat(filepath.Join(probeDir, "index.ts")); statErr != nil {
				t.Fatalf("probe source missing from %s: %v", probeDir, statErr)
			}
			probe, readErr := os.ReadFile(filepath.Join(probeDir, "index.ts"))
			if readErr != nil {
				t.Fatalf("read generated probe: %v", readErr)
			}
			if strings.Contains(string(probe), "plan_review_dispatch") {
				events = append(events, "tool-definition probe")
			} else {
				events = append(events, "import probe")
			}
			return []byte("{}\n"), nil
		default:
			t.Fatalf("unexpected command %q", command)
			return nil, nil
		}
	}
	// The external staging directory must sit inside the target's
	// .opencode with the fixed activation prefix, never in the
	// auto-discovered plugins directory.
	opts.MkdirTemp = func(dir, pattern string) (string, error) {
		if dir != opencodeDir || pattern != ".uf-review-plugins-" {
			t.Fatalf("MkdirTemp(%q, %q), want target .opencode external stage", dir, pattern)
		}
		return os.MkdirTemp(dir, pattern)
	}
	opts.WriteFile = func(path string, data []byte, perm os.FileMode) error {
		for pluginName, destination := range managedDestinations {
			if path == destination {
				events = append(events, "activate "+pluginName)
			}
		}
		return os.WriteFile(path, data, perm)
	}

	result, err := Run(opts)
	if err != nil {
		t.Fatalf("Run() error: %v, want nil (both probe phases succeed on v2)", err)
	}

	// Both probe phases ran, in order, before any managed plugin was
	// activated.
	importAt, toolDefAt, activateAt := -1, -1, -1
	for i, event := range events {
		switch {
		case event == "import probe" && importAt == -1:
			importAt = i
		case event == "tool-definition probe" && toolDefAt == -1:
			toolDefAt = i
		case strings.HasPrefix(event, "activate ") && activateAt == -1:
			activateAt = i
		}
	}
	if importAt == -1 || toolDefAt == -1 || activateAt == -1 {
		t.Fatalf("probe phases missing from activation order: %v", events)
	}
	if !(importAt < toolDefAt && toolDefAt < activateAt) {
		t.Errorf("activation order = %v, want import probe < tool-definition probe < activation", events)
	}

	// The emitted opencode.json is v2-native: managed plugins are
	// registered as directory-form entries under "plugins" (never the
	// v1 "plugin" key), preserving the user-owned entry.
	gotConfig, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read opencode.json: %v", err)
	}
	var gotOC map[string]json.RawMessage
	if err := json.Unmarshal(gotConfig, &gotOC); err != nil {
		t.Fatalf("parse opencode.json: %v", err)
	}
	if _, hasLegacy := gotOC["plugin"]; hasLegacy {
		t.Error("opencode.json carries the v1 plugin key on a v2 runtime; want v2-native plugins key only")
	}
	pluginsRaw, hasPlugins := gotOC["plugins"]
	if !hasPlugins {
		t.Fatal("opencode.json has no plugins key; want v2-native directory-form entries")
	}
	var gotPlugins []string
	if err := json.Unmarshal(pluginsRaw, &gotPlugins); err != nil {
		t.Fatalf("parse plugins: %v", err)
	}
	wantPlugins := []string{
		"user-owned-plugin",
		"./.opencode/plugins/invoke-agent",
		"./.opencode/plugins/review-dispatch",
		"./.opencode/plugins/uf-workflow",
		"./.opencode/plugins/uf-finale",
	}
	assertStringSlicesEqual(t, "plugins", gotPlugins, wantPlugins)
	for _, entry := range gotPlugins[1:] {
		if strings.HasSuffix(entry, "index.ts") {
			t.Errorf("plugins entry %q is file form; v2 registers directory-form entries", entry)
		}
	}

	// The probe directory is cleaned up and the managed plugins are
	// active with their embedded bytes.
	pluginsEntries, err := os.ReadDir(filepath.Join(opencodeDir, "plugins"))
	if err != nil {
		t.Fatalf("read plugins dir after Run(): %v", err)
	}
	gotNames := make([]string, 0, len(pluginsEntries))
	for _, entry := range pluginsEntries {
		gotNames = append(gotNames, entry.Name())
	}
	sort.Strings(gotNames)
	assertStringSlicesEqual(t, "post-activation plugins dir", gotNames, []string{"invoke-agent", "review-dispatch", "uf-finale", "uf-workflow"})
	for _, assetPath := range []string{invokeAgentPluginAsset, reviewDispatchPluginAsset, ufWorkflowPluginAsset, ufFinalePluginAsset} {
		got, readErr := os.ReadFile(filepath.Join(targetDir, mapAssetPath(assetPath)))
		if readErr != nil {
			t.Fatalf("read activated plugin %s: %v", assetPath, readErr)
		}
		want, assetErr := assetContent(assetPath)
		if assetErr != nil {
			t.Fatalf("read embedded plugin %s: %v", assetPath, assetErr)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("activated plugin %s differs from embedded source", assetPath)
		}
		if !containsPath(result.Created, mapAssetPath(assetPath)) {
			t.Errorf("activated plugin %s missing from result.Created", assetPath)
		}
	}
}
