package scaffold

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
)

// --- stale agent model pin tests (SC-FR-017) ---
//
// These tests mirror the warnStaleCommandRefs tests: direct calls to
// the warning path with a bytes.Buffer, t.TempDir() isolation, and
// stdlib-only assertions. The embedded asset state the comparison
// depends on (no agent template pins model:) is pinned separately by
// TestTemplateAgentModelPin_NoEmbeddedTemplatePinsModel.
//
// The scan covers only user-owned agent files (SC-FR-017 as
// amended): shipped Divisor personas are tool-owned (SC-FR-020) and
// excluded from the scan — pinned by
// TestWarnStaleAgentModelPins_ShippedPersonaExcluded — so every
// stale-pin fixture below pins model: under a user-owned template
// basename (cobalt-crush-dev.md, constitution-check.md, or
// model-matrix-classifier.md).

// TestWarnStaleAgentModelPins_StalePin pins the primary SC-FR-017
// scenario: a deployed agent file whose frontmatter pins model while
// the embedded template for the same basename sets none. The warning
// must name the file and the pinned model, state the user-owned and
// removal-by-hand wording, and leave the file byte-for-byte
// unmodified.
func TestWarnStaleAgentModelPins_StalePin(t *testing.T) {
	dir := t.TempDir()
	content := "---\n" +
		"description: \"Adaptive implementation engine.\"\n" +
		"mode: subagent\n" +
		"model: google-vertex-anthropic/claude-opus-4-6@default\n" +
		"---\n\n# Role\n"
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md", content)

	// The exported detection helper reports exactly this pin; the
	// doctor advisory (SC-FR-018) consumes the same helper.
	pins := FindStaleAgentModelPins(dir)
	if len(pins) != 1 {
		t.Fatalf("expected exactly 1 stale pin, got %d: %+v", len(pins), pins)
	}
	if pins[0].File != "cobalt-crush-dev.md" {
		t.Errorf("pin file = %q, want %q", pins[0].File, "cobalt-crush-dev.md")
	}
	if pins[0].Model != "google-vertex-anthropic/claude-opus-4-6@default" {
		t.Errorf("pin model = %q, want %q", pins[0].Model, "google-vertex-anthropic/claude-opus-4-6@default")
	}

	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, dir)

	output := buf.String()
	if !strings.Contains(output, "Stale model pins in agent files:") {
		t.Errorf("expected stale model pin warning header, got: %s", output)
	}
	if !strings.Contains(output, "cobalt-crush-dev.md: google-vertex-anthropic/claude-opus-4-6@default") {
		t.Errorf("expected pin line naming file and model, got: %s", output)
	}
	// Scenario wording: the file is user-owned and the pin must be
	// removed by hand or kept on purpose.
	if !strings.Contains(output, "user-owned") {
		t.Errorf("expected user-owned wording in warning, got: %s", output)
	}
	if !strings.Contains(output, "by hand") {
		t.Errorf("expected removal-by-hand wording in warning, got: %s", output)
	}

	// Read-only guarantee: the deployed file is unmodified.
	assertFileContent(t, dir, ".opencode/agents/cobalt-crush-dev.md", content)
}

// TestWarnStaleAgentModelPins_ShippedPersonaExcluded pins the
// SC-FR-017 narrowing: a shipped Divisor persona whose deployed
// frontmatter pins model while its embedded template sets none is
// NOT reported, because the persona is tool-owned (SC-FR-020) and
// rewritten by uf init whenever its content differs — the pin is
// self-healing, so a warning would be noise. The user-owned control
// in the same repo still reports, so the exclusion cannot pass
// vacuously through a wiring bug that skipped every file.
//
// The direct scan and the uf doctor advisory that reuses it are the
// surfaces where the exclusion is observable: uf doctor never runs
// the scaffold walk, so the persona's pin is still on disk at check
// time, and under uf init the walk refreshes personas before this
// advisory runs, so a persona's pin is already gone by scan time
// there.
func TestWarnStaleAgentModelPins_ShippedPersonaExcluded(t *testing.T) {
	dir := t.TempDir()
	// Stale by every pre-narrowing measure: known embedded template
	// basename, deployed model: pin, template that sets none.
	createFile(t, dir, ".opencode/agents/divisor-curator.md",
		"---\nmodel: google-vertex-anthropic/claude-opus-4-6@default\n---\n\n# Role\n")
	// Control: the identical staleness in a user-owned agent.
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
		"---\nmodel: provider/user-owned-model@default\n---\n\n# Role\n")

	pins := FindStaleAgentModelPins(dir)
	if len(pins) != 1 {
		t.Fatalf("expected exactly the user-owned pin, got %d: %+v", len(pins), pins)
	}
	if pins[0].File != "cobalt-crush-dev.md" || pins[0].Model != "provider/user-owned-model@default" {
		t.Errorf("pin = %+v, want {File: cobalt-crush-dev.md, Model: provider/user-owned-model@default}", pins[0])
	}

	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, dir)
	output := buf.String()
	if strings.Contains(output, "divisor-curator.md") {
		t.Errorf("shipped persona must not appear in the stale-pin warning, got: %s", output)
	}
	if !strings.Contains(output, "cobalt-crush-dev.md: provider/user-owned-model@default") {
		t.Errorf("expected the user-owned pin line in the warning, got: %s", output)
	}
}

// TestFindStaleAgentModelPins_MultiplePinsSortedByFile pins the
// collection contract for several stale pins: every pinning file is
// reported exactly once, ordered by file name, and the warning prints
// one line per pin. Both fixtures are user-owned template basenames,
// so sorting — not the shipped-persona exclusion — is what the test
// pins.
func TestFindStaleAgentModelPins_MultiplePinsSortedByFile(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".opencode/agents/model-matrix-classifier.md",
		"---\nmodel: openrouter/gpt-oss-120b@default\n---\n\n# Role\n")
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
		"---\nmodel: google-vertex-anthropic/claude-opus-4-6@default\n---\n\n# Role\n")

	pins := FindStaleAgentModelPins(dir)
	if len(pins) != 2 {
		t.Fatalf("expected 2 stale pins, got %d: %+v", len(pins), pins)
	}
	if pins[0].File != "cobalt-crush-dev.md" || pins[0].Model != "google-vertex-anthropic/claude-opus-4-6@default" {
		t.Errorf("pins[0] = %+v, want {File: cobalt-crush-dev.md, Model: google-vertex-anthropic/claude-opus-4-6@default}", pins[0])
	}
	if pins[1].File != "model-matrix-classifier.md" || pins[1].Model != "openrouter/gpt-oss-120b@default" {
		t.Errorf("pins[1] = %+v, want {File: model-matrix-classifier.md, Model: openrouter/gpt-oss-120b@default}", pins[1])
	}

	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, dir)
	output := buf.String()
	for _, pin := range pins {
		if !strings.Contains(output, pin.File+": "+pin.Model) {
			t.Errorf("expected warning line %q, got: %s", pin.File+": "+pin.Model, output)
		}
	}
}

// TestWarnStaleAgentModelPins_NoPins pins the no-pins half of the
// no-warning scenario: a deployed user-owned agent file whose
// frontmatter sets no model key produces no warning.
func TestWarnStaleAgentModelPins_NoPins(t *testing.T) {
	dir := t.TempDir()
	// constitution-check.md is a user-owned embedded template
	// basename, so the absent model key — not the persona exclusion —
	// is what produces no warning.
	createFile(t, dir, ".opencode/agents/constitution-check.md",
		"---\ndescription: \"Constitution alignment checker.\"\nmode: subagent\n---\n\n# Role\n")

	if pins := FindStaleAgentModelPins(dir); len(pins) != 0 {
		t.Errorf("expected no stale pins, got %+v", pins)
	}

	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, dir)
	if buf.Len() != 0 {
		t.Errorf("expected no warning without model pins, got: %s", buf.String())
	}
}

// TestWarnStaleAgentModelPins_TemplateStillPins pins the
// template-still-sets-model half of the no-warning scenario at the
// parse-pipeline level both sides of the comparison share. No
// embedded agent template pins model: today (pinned by
// TestTemplateAgentModelPin_NoEmbeddedTemplatePinsModel), so the
// tmplPinned=true guard in the scan cannot be reached with real
// assets; its end-to-end coverage lives in
// TestFindStaleAgentModelPinsFS_TemplateStillPins below, through the
// injectable core with a pinning template FS. This test keeps
// pinning the seam templateAgentModelPin consumes: a template's pin
// resolves by running extractFrontmatterYAML then
// parseFrontmatterModelPin over template-shaped content, so
// synthesized template content that pins model MUST resolve to the
// pinned outcome the guard skips on.
//
// The full decision matrix, with each reachable row pinned
// end-to-end elsewhere: unknown template skips (CustomAgentSkipped),
// known template without pin plus deployed pin warns (StalePin),
// known template without pin plus clean deployed file does not warn
// (NoPins), and template still pinning — the FS-variant test below —
// must never mark a deployed pin stale, because staleness requires
// the template to have dropped the pin.
func TestWarnStaleAgentModelPins_TemplateStillPins(t *testing.T) {
	// Synthesized embedded-like template content whose frontmatter
	// still pins model, in the shape of the real embedded assets.
	synthesizedTemplate := "---\n" +
		"description: \"Synthesized template that still pins a model.\"\n" +
		"mode: subagent\n" +
		"model: provider/templated-model@default\n" +
		"---\n\n# Role\n"

	// Template-side resolution: the pipeline templateAgentModelPin
	// runs over the embedded asset after its read.
	tmplYAML, hasFrontmatter := extractFrontmatterYAML([]byte(synthesizedTemplate))
	if !hasFrontmatter {
		t.Fatal("expected frontmatter fences in synthesized template content")
	}
	tmplModel, tmplPinned, err := parseFrontmatterModelPin(tmplYAML)
	if err != nil {
		t.Fatalf("parse synthesized template frontmatter: %v", err)
	}
	if !tmplPinned {
		t.Errorf("template frontmatter pinning model: must resolve as pinned (got model=%q, pinned=false); FindStaleAgentModelPins skips a file whose template still pins, so this pair never warns", tmplModel)
	}
	if tmplModel != "provider/templated-model@default" {
		t.Errorf("template model = %q, want %q", tmplModel, "provider/templated-model@default")
	}

	// Deployed-side resolution of the identical pin through the shared
	// parse path: the deployed file carries the template's pin, so
	// both sides resolve the same value and only tmplPinned=true
	// separates this pair from a stale pin.
	dir := t.TempDir()
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
		"---\nmodel: provider/templated-model@default\n---\n\n# Role\n")
	agentPath := filepath.Join(dir, ".opencode", "agents", "cobalt-crush-dev.md")
	deployedModel, deployedPinned := deployedAgentModelPin(os.ReadFile, agentPath)
	if !deployedPinned || deployedModel != "provider/templated-model@default" {
		t.Errorf("deployed file pinning model: must resolve as pinned (got model=%q, pinned=%v)", deployedModel, deployedPinned)
	}
}

// TestFindStaleAgentModelPinsFS_TemplateStillPins pins the
// template-still-sets-model guard of the scan end to end through the
// injectable core (SC-FR-017): with an injected template FS whose
// template for the deployed basename still pins model, a deployed
// file pinning that model — or any other — is not stale, because
// staleness requires the template to have dropped the pin. No
// embedded agent template pins model: today (pinned by
// TestTemplateAgentModelPin_NoEmbeddedTemplatePinsModel), so the
// guard is unreachable through FindStaleAgentModelPins; the injected
// template FS is what makes the branch constructible, and deleting
// the tmplPinned guard from the scan must fail the first two
// subtests.
func TestFindStaleAgentModelPinsFS_TemplateStillPins(t *testing.T) {
	pinningTemplate := "---\n" +
		"description: \"Adaptive implementation engine.\"\n" +
		"mode: subagent\n" +
		"model: provider/templated-model@default\n" +
		"---\n\n# Role\n"
	templates := fstest.MapFS{
		"cobalt-crush-dev.md": &fstest.MapFile{Data: []byte(pinningTemplate)},
	}

	t.Run("deployed pins the template's model", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
			"---\nmodel: provider/templated-model@default\n---\n\n# Role\n")
		pins := FindStaleAgentModelPinsFS(dir, os.ReadFile, templates)
		if len(pins) != 0 {
			t.Errorf("expected no stale pin when the template still pins the same model, got %+v", pins)
		}
	})

	t.Run("deployed pins a different model", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
			"---\nmodel: provider/other-model@default\n---\n\n# Role\n")
		pins := FindStaleAgentModelPinsFS(dir, os.ReadFile, templates)
		if len(pins) != 0 {
			t.Errorf("expected no stale pin when both template and deployed file pin (different values), got %+v", pins)
		}
	})

	// Control for the two no-finding subtests above: the same
	// deployed pin against a template FS whose template sets no
	// model MUST report exactly the one stale pin. Without it, a
	// wiring mistake that made every injected template unknown would
	// skip the file and pass those subtests vacuously.
	t.Run("control: clean template reports the stale pin", func(t *testing.T) {
		cleanTemplate := "---\n" +
			"description: \"Adaptive implementation engine.\"\n" +
			"mode: subagent\n" +
			"---\n\n# Role\n"
		cleanTemplates := fstest.MapFS{
			"cobalt-crush-dev.md": &fstest.MapFile{Data: []byte(cleanTemplate)},
		}
		dir := t.TempDir()
		createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md",
			"---\nmodel: provider/templated-model@default\n---\n\n# Role\n")
		pins := FindStaleAgentModelPinsFS(dir, os.ReadFile, cleanTemplates)
		if len(pins) != 1 {
			t.Fatalf("expected exactly 1 stale pin against the clean template, got %d: %+v", len(pins), pins)
		}
		if pins[0].File != "cobalt-crush-dev.md" || pins[0].Model != "provider/templated-model@default" {
			t.Errorf("pin = %+v, want {File: cobalt-crush-dev.md, Model: provider/templated-model@default}", pins[0])
		}
	})
}

// TestFindStaleAgentModelPinsFS_TemplateSideBranches pins the
// template-side branches of templateAgentModelPin (SC-FR-017),
// which only the injected template FS makes constructible because
// every real embedded template has well-formed frontmatter: a
// template whose frontmatter is malformed YAML leaves staleness
// indeterminate, so the deployed file is skipped — while a template
// with no frontmatter fences at all confirms the absence of a pin,
// so the same deployed pin IS stale. Skip and report are distinct
// observable behaviors, so each gets its own subtest.
func TestFindStaleAgentModelPinsFS_TemplateSideBranches(t *testing.T) {
	deployedPin := "---\nmodel: provider/pinned-model@default\n---\n\n# Role\n"

	t.Run("malformed template yaml skips", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md", deployedPin)
		templates := fstest.MapFS{
			"cobalt-crush-dev.md": &fstest.MapFile{Data: []byte(
				"---\nmodel: [unterminated\n---\n\n# Role\n")},
		}
		pins := FindStaleAgentModelPinsFS(dir, os.ReadFile, templates)
		if len(pins) != 0 {
			t.Errorf("expected no pins when the template frontmatter is malformed YAML, got %+v", pins)
		}
	})

	t.Run("frontmatter-less template reports the pin", func(t *testing.T) {
		dir := t.TempDir()
		createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md", deployedPin)
		templates := fstest.MapFS{
			"cobalt-crush-dev.md": &fstest.MapFile{Data: []byte("# Role\n")},
		}
		pins := FindStaleAgentModelPinsFS(dir, os.ReadFile, templates)
		if len(pins) != 1 {
			t.Fatalf("expected exactly 1 pin against a frontmatter-less template, got %d: %+v", len(pins), pins)
		}
		if pins[0].File != "cobalt-crush-dev.md" || pins[0].Model != "provider/pinned-model@default" {
			t.Errorf("pin = %+v, want {File: cobalt-crush-dev.md, Model: provider/pinned-model@default}", pins[0])
		}
	})
}

// TestFindStaleAgentModelPinsFS_GlobErrorFailsOpen pins the
// glob-error fail-open branch of the scan (SC-FR-017): a target
// directory whose name contains "[" is legal on POSIX and Windows,
// but it makes the scan's glob pattern malformed (ErrBadPattern), so
// filepath.Glob returns an error. The scan must degrade to no pins —
// even with a stale-pinned agent file sitting inside the unreachable
// directory — and the warning path must print nothing.
func TestFindStaleAgentModelPinsFS_GlobErrorFailsOpen(t *testing.T) {
	dir := t.TempDir()
	badDir := filepath.Join(dir, "bad[")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatalf("mkdir %q: %v", badDir, err)
	}
	// Stale by every other measure — known-template basename, deployed
	// model:, clean template — so only the glob error can keep the
	// scan from reporting it.
	createFile(t, badDir, ".opencode/agents/cobalt-crush-dev.md",
		"---\nmodel: provider/pinned-model@default\n---\n\n# Role\n")
	cleanTemplate := "---\nmode: subagent\n---\n\n# Role\n"
	templates := fstest.MapFS{
		"cobalt-crush-dev.md": &fstest.MapFile{Data: []byte(cleanTemplate)},
	}

	if pins := FindStaleAgentModelPinsFS(badDir, os.ReadFile, templates); len(pins) != 0 {
		t.Errorf("expected no pins on glob error, got %+v", pins)
	}

	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, badDir)
	if buf.Len() != 0 {
		t.Errorf("expected no warning on glob error, got: %s", buf.String())
	}
}

// TestWarnStaleAgentModelPins_NoAgentsDir pins the no-agent-files
// scenario: a missing .opencode/agents directory and an empty one both
// produce no warning and no error.
func TestWarnStaleAgentModelPins_NoAgentsDir(t *testing.T) {
	t.Run("missing agents dir", func(t *testing.T) {
		dir := t.TempDir()
		var buf bytes.Buffer
		warnStaleAgentModelPins(&buf, dir)
		if buf.Len() != 0 {
			t.Errorf("expected no warning when .opencode/agents is absent, got: %s", buf.String())
		}
	})
	t.Run("empty agents dir", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, ".opencode", "agents"), 0o755); err != nil {
			t.Fatalf("mkdir agents dir: %v", err)
		}
		var buf bytes.Buffer
		warnStaleAgentModelPins(&buf, dir)
		if buf.Len() != 0 {
			t.Errorf("expected no warning when .opencode/agents is empty, got: %s", buf.String())
		}
	})
}

// TestWarnStaleAgentModelPins_CustomAgentSkipped pins the
// no-matching-template skip: staleness is defined only relative to a
// known template, so a user-created agent with no embedded template
// never produces a warning even though it pins model.
func TestWarnStaleAgentModelPins_CustomAgentSkipped(t *testing.T) {
	dir := t.TempDir()
	createFile(t, dir, ".opencode/agents/my-custom-agent.md",
		"---\ndescription: \"User-created agent.\"\nmodel: provider/model-id@default\n---\n\n# Role\n")

	if pins := FindStaleAgentModelPins(dir); len(pins) != 0 {
		t.Errorf("expected no stale pins for a custom agent, got %+v", pins)
	}

	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, dir)
	if buf.Len() != 0 {
		t.Errorf("expected no warning for a custom agent, got: %s", buf.String())
	}
}

// TestWarnStaleAgentModelPins_BodyProseModelMention pins the
// detection constraint that model: in body prose is not a pin: only
// the YAML between the frontmatter fences is parsed.
func TestWarnStaleAgentModelPins_BodyProseModelMention(t *testing.T) {
	dir := t.TempDir()
	// model-matrix-classifier.md stays user-owned (SC-FR-020), so the
	// body-prose mention — not the persona exclusion — is what
	// produces no pin here.
	createFile(t, dir, ".opencode/agents/model-matrix-classifier.md",
		"---\ndescription: \"Model selection classifier.\"\nmode: subagent\n---\n\n"+
			"Set model: in the model matrix, never here.\n"+
			"An agent must not pin model: directly.\n")

	if pins := FindStaleAgentModelPins(dir); len(pins) != 0 {
		t.Errorf("expected no stale pins for a body-prose model mention, got %+v", pins)
	}

	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, dir)
	if buf.Len() != 0 {
		t.Errorf("expected no warning for a body-prose model mention, got: %s", buf.String())
	}
}

// TestWarnStaleAgentModelPins_NonPinModelValues pins the detection
// constraint that only a top-level, non-empty scalar string model
// value counts as a pin: empty, null, commented, and non-string values
// produce no warning.
func TestWarnStaleAgentModelPins_NonPinModelValues(t *testing.T) {
	cases := []struct {
		name        string
		frontmatter string
	}{
		{"empty value", "model:\n"},
		{"explicit null", "model: null\n"},
		{"tilde null", "model: ~\n"},
		{"empty string", "model: \"\"\n"},
		{"commented out", "# model: provider/model-id@default\n"},
		{"integer scalar", "model: 42\n"},
		{"boolean scalar", "model: true\n"},
		{"list value", "model:\n  - provider/model-a\n  - provider/model-b\n"},
		{"nested under another mapping", "tools:\n  model: provider/nested@default\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			content := "---\ndescription: \"Agent.\"\n" + tc.frontmatter + "---\n\n# Role\n"
			// constitution-check.md stays user-owned (SC-FR-020), so
			// each case's non-pin value — not the persona exclusion —
			// is what produces no warning.
			createFile(t, dir, ".opencode/agents/constitution-check.md", content)

			if pins := FindStaleAgentModelPins(dir); len(pins) != 0 {
				t.Errorf("expected no stale pin, got %+v", pins)
			}
			var buf bytes.Buffer
			warnStaleAgentModelPins(&buf, dir)
			if buf.Len() != 0 {
				t.Errorf("expected no warning, got: %s", buf.String())
			}
		})
	}
}

// TestWarnStaleAgentModelPins_FailOpenOnMalformedFiles pins the
// fail-open contract for malformed deployed files: malformed YAML
// frontmatter, a missing closing fence, and a first line that is not
// an opening fence all skip the file silently — no warning, no panic,
// no error — rather than failing the check.
func TestWarnStaleAgentModelPins_FailOpenOnMalformedFiles(t *testing.T) {
	cases := []struct {
		name    string
		content string
	}{
		// yaml.Unmarshal rejects the unterminated flow sequence.
		{"malformed yaml frontmatter", "---\nmodel: [unterminated\n---\n\n# Role\n"},
		// No closing fence: no frontmatter, no pin detection.
		{"missing closing fence", "---\nmodel: provider/model-id@default\n\n# Role, no closing fence.\n"},
		// First line not an opening fence: no frontmatter.
		{"first line not a fence", "model: provider/model-id@default\n---\n\n# Role\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			// model-matrix-classifier.md stays user-owned
			// (SC-FR-020), so the malformed content — not the
			// persona exclusion — is what fails the file open.
			createFile(t, dir, ".opencode/agents/model-matrix-classifier.md", tc.content)

			if pins := FindStaleAgentModelPins(dir); len(pins) != 0 {
				t.Errorf("expected no stale pins, got %+v", pins)
			}
			var buf bytes.Buffer
			warnStaleAgentModelPins(&buf, dir) // must not panic
			if buf.Len() != 0 {
				t.Errorf("expected no warning, got: %s", buf.String())
			}
		})
	}
}

// TestWarnStaleAgentModelPins_UnreadableFileFailsOpen pins the
// fail-open contract for an unreadable deployed file: the read error
// degrades to no warning rather than failing the check.
func TestWarnStaleAgentModelPins_UnreadableFileFailsOpen(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod-based unreadability is not enforced on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("running as root; permission bits do not apply")
	}
	dir := t.TempDir()
	// The file pins model under a user-owned template basename
	// (constitution-check.md stays user-owned per SC-FR-020), so it
	// would warn if it were readable: the absent warning proves the
	// read failure was skipped silently, not skipped by the persona
	// exclusion.
	createFile(t, dir, ".opencode/agents/constitution-check.md",
		"---\nmodel: provider/model-id@default\n---\n\n# Role\n")
	agentPath := filepath.Join(dir, ".opencode", "agents", "constitution-check.md")
	if err := os.Chmod(agentPath, 0); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	if pins := FindStaleAgentModelPins(dir); len(pins) != 0 {
		t.Errorf("expected no stale pins, got %+v", pins)
	}
	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, dir)
	if buf.Len() != 0 {
		t.Errorf("expected no warning for an unreadable file, got: %s", buf.String())
	}
}

// TestWarnStaleAgentModelPins_CRLFFrontmatter pins the fence
// contract's CRLF normalization: a deployed file with Windows line
// endings still has its frontmatter detected, so a pin is not
// silently missed.
func TestWarnStaleAgentModelPins_CRLFFrontmatter(t *testing.T) {
	dir := t.TempDir()
	content := "---\r\n" +
		"description: \"Adaptive implementation engine.\"\r\n" +
		"model: provider/model-id@default\r\n" +
		"---\r\n" +
		"\r\n# Role\r\n"
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md", content)

	pins := FindStaleAgentModelPins(dir)
	if len(pins) != 1 {
		t.Fatalf("expected 1 stale pin through CRLF frontmatter, got %d: %+v", len(pins), pins)
	}
	if pins[0].Model != "provider/model-id@default" {
		t.Errorf("pin model = %q, want %q", pins[0].Model, "provider/model-id@default")
	}
}

// TestTemplateAgentModelPin_NoEmbeddedTemplatePinsModel is a
// drift-detection test pinning the embedded asset state the stale-pin
// comparison depends on: every embedded agent template resolves as a
// known template that does not pin model, and an unknown basename (a
// user-created custom agent) resolves as unknown. If a template ever
// gains a model pin, this fails so the owner consciously re-evaluates
// the SC-FR-017 semantics — the template-still-pins branch of
// FindStaleAgentModelPins would go live.
func TestTemplateAgentModelPin_NoEmbeddedTemplatePinsModel(t *testing.T) {
	templatePaths, err := fs.Glob(assets, path.Join(agentTemplateAssetDir, "*.md"))
	if err != nil {
		t.Fatalf("glob embedded agent templates: %v", err)
	}
	if len(templatePaths) == 0 {
		t.Fatal("no embedded agent templates found; the asset layout or glob pattern drifted")
	}
	for _, templatePath := range templatePaths {
		base := filepath.Base(templatePath)
		pinned, known := templateAgentModelPin(AgentTemplates(), base)
		if !known {
			t.Errorf("%s: expected a known template", base)
		}
		if pinned {
			t.Errorf("%s: embedded template pins model, which this suite does not expect; re-evaluate the SC-FR-017 template-still-pins coverage", base)
		}
	}

	// A basename with no embedded template is unknown, never a pin.
	if pinned, known := templateAgentModelPin(AgentTemplates(), "my-custom-agent.md"); known || pinned {
		t.Errorf("expected unknown template for my-custom-agent.md, got known=%v pinned=%v", known, pinned)
	}
}

// TestSanitizePinnedModel_CollapsesControlCharacters pins the
// one-line guarantee: C0 controls (newlines, tabs), DEL, and C1
// controls collapse to spaces so a hostile pin value cannot smuggle
// line breaks or terminal escape sequences into uf init output, while
// printable non-ASCII characters survive.
func TestSanitizePinnedModel_CollapsesControlCharacters(t *testing.T) {
	got := SanitizePinnedModel("pro\nvider\tmodel\x1b[31m\x7fcaf\u00e9\u0085!")
	want := "pro vider model [31m café !"
	if got != want {
		t.Errorf("SanitizePinnedModel() = %q, want %q", got, want)
	}
	if strings.ContainsAny(got, "\n\r\t\x1b\x7f") {
		t.Errorf("sanitized value still contains control characters: %q", got)
	}
}

// TestSanitizePinnedModel_TruncatesAtMaxRunes pins the rune cap: a
// value at the cap passes through unchanged; a longer value keeps
// maxPinnedModelRunes-1 content runes plus the ellipsis and never
// exceeds the cap.
func TestSanitizePinnedModel_TruncatesAtMaxRunes(t *testing.T) {
	atCap := strings.Repeat("a", maxPinnedModelRunes)
	if got := SanitizePinnedModel(atCap); got != atCap {
		t.Errorf("value of exactly %d runes must pass through unchanged, got %d runes", maxPinnedModelRunes, len([]rune(got)))
	}

	overCap := strings.Repeat("b", maxPinnedModelRunes+1)
	got := SanitizePinnedModel(overCap)
	want := strings.Repeat("b", maxPinnedModelRunes-1) + "…"
	if got != want {
		t.Errorf("truncated value = %q, want %d b's plus an ellipsis", got, maxPinnedModelRunes-1)
	}
	if n := len([]rune(got)); n != maxPinnedModelRunes {
		t.Errorf("truncated value is %d runes, want exactly %d", n, maxPinnedModelRunes)
	}
}

// TestWarnStaleAgentModelPins_SanitizesPinnedModelValue pins the
// warning-path sanitization end to end: a pin value carrying real
// newlines and a terminal escape (smuggled through YAML double-quoted
// escapes so the file stays well-formed YAML) prints as one line with
// control characters collapsed and the value truncated at
// maxPinnedModelRunes runes.
func TestWarnStaleAgentModelPins_SanitizesPinnedModelValue(t *testing.T) {
	dir := t.TempDir()
	content := "---\n" +
		"model: \"evil\\nmodel\\u001b[2J" + strings.Repeat("x", 220) + "\"\n" +
		"---\n\n# Role\n"
	// model-matrix-classifier.md stays user-owned (SC-FR-020), so the
	// hostile pin reaches the warning path the persona exclusion
	// would otherwise block.
	createFile(t, dir, ".opencode/agents/model-matrix-classifier.md", content)

	var buf bytes.Buffer
	warnStaleAgentModelPins(&buf, dir)

	// Expected value: "evil\nmodel\x1b[2J" + 220 x runes collapses to
	// "evil model [2J" + 220 x runes (234 runes), then truncation keeps
	// the first maxPinnedModelRunes-1 content runes and appends the
	// ellipsis.
	collapsed := "evil model [2J"
	want := "    model-matrix-classifier.md: " + collapsed +
		strings.Repeat("x", maxPinnedModelRunes-len([]rune(collapsed))-1) + "…"

	var valueLine string
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.HasPrefix(line, "    model-matrix-classifier.md: ") {
			valueLine = line
			break
		}
	}
	if valueLine == "" {
		t.Fatalf("expected a sanitized value line for model-matrix-classifier.md, got:\n%s", buf.String())
	}
	if valueLine != want {
		t.Errorf("sanitized value line = %q, want %q", valueLine, want)
	}
}

// TestRun_WarnsOnStaleAgentModelPins verifies the SC-FR-017 wiring
// through Run(), the integration surface users see: a repo whose
// deployed agent file pins model while the embedded template does not
// gets the stale-pin warning in uf init output, Run returns no error,
// and the user-owned file survives the run byte-for-byte.
func TestRun_WarnsOnStaleAgentModelPins(t *testing.T) {
	dir := t.TempDir()
	pinned := "---\n" +
		"description: \"Adaptive implementation engine.\"\n" +
		"mode: subagent\n" +
		"model: google-vertex-anthropic/claude-opus-4-6@default\n" +
		"---\n\n# Role\n"
	createFile(t, dir, ".opencode/agents/cobalt-crush-dev.md", pinned)

	var buf bytes.Buffer
	if _, err := runScaffoldWithoutExternalTools(t, Options{
		TargetDir: dir,
		Version:   "1.0.0-test",
		Stdout:    &buf,
	}); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "Stale model pins in agent files:") {
		t.Errorf("expected stale model pin warning in Run() output, got:\n%s", output)
	}
	if !strings.Contains(output, "cobalt-crush-dev.md: google-vertex-anthropic/claude-opus-4-6@default") {
		t.Errorf("expected pin line naming file and model in Run() output, got:\n%s", output)
	}

	// Read-only guarantee through the full init path: the user-owned
	// file survives the run byte-for-byte.
	assertFileContent(t, dir, ".opencode/agents/cobalt-crush-dev.md", pinned)
}

// TestRun_NoStaleModelPinWarningWithoutPins verifies the negative half
// through Run(): a fresh scaffold deploys the embedded agent templates
// (none of which pins model) and produces no stale-pin warning.
func TestRun_NoStaleModelPinWarningWithoutPins(t *testing.T) {
	dir := t.TempDir()

	var buf bytes.Buffer
	if _, err := runScaffoldWithoutExternalTools(t, Options{
		TargetDir: dir,
		Version:   "1.0.0-test",
		Stdout:    &buf,
	}); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	if strings.Contains(buf.String(), "Stale model pins") {
		t.Errorf("expected no stale model pin warning on a fresh scaffold, got:\n%s", buf.String())
	}
}
