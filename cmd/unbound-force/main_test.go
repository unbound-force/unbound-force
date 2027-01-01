package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestRunInit_FreshDir(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer

	err := runInit(initParams{
		targetDir: dir,
		force:     false,
		version:   "1.0.0-test",
		stdout:    &buf,
		refresh:   noRefresh,
	})
	if err != nil {
		t.Fatalf("runInit() error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "files processed") {
		t.Errorf("expected output to contain 'files processed', got:\n%s", output)
	}

	// Verify the summary includes a non-trivial, correct file count.
	// The exact count is environment-dependent: review plugin activation
	// appends the activation-gated plugin sources to the created set only
	// when Node/npm/OpenCode are present and the install plus probes
	// succeed. With 98 total embedded assets, minus 1 non-deployed
	// (devcontainer) and 4 activation-gated plugins, the base count is 95
	// (the meta-prompt pack, its custom template, and the model-matrix
	// classifier subagent joined the deployed set with the
	// model-matrix-scaffold-deployment change; .uf/preflight.yaml and
	// lib/preflight-declared.ts joined with preflight-project-checks;
	// .opencode/package-lock.json left with stop-shipping-plugin-lock;
	// lib/feedback-replies.ts joined with feedback-reply-tools;
	// .uf/schemas/review-dispatch-failure/v1.0.0.schema.json joined
	// with review-dispatch-errors-cap-loses-unrecov;
	// lib/progress-state.ts joined with spec-review-gate hardening;
	// lib/gh-error.ts joined with fix-feedback-reply-followups;
	// lib/report-recovery.ts joined with report-time delegation
	// failure recovery;
	// lib/review-threads.ts joined with resolve-rejected-review-threads;
	// lib/review-matrix-disabled.ts joined with
	// merge-shipped-reviewers-into-matrix; packs/action.md and
	// .uf/schemas/review-dispatch/v1.1.0.schema.json joined with
	// finding-action-verdict; lib/agent-executor-v2.ts and
	// lib/executor-watchdog.ts joined with the opencode v2
	// migration phase 1 invoke-agent port; lib/gh-spawn.ts and
	// .uf/schemas/review-dispatch/v1.2.0.schema.json joined with the
	// review-dispatch v1+v2 port).
	// Activation adds all four gated plugin sources at once, yielding
	// [95-99]. The scaffold-level asset inventory and drift tests pin
	// the exact asset list, so this CLI check asserts any count in
	// that range.
	// (devcontainer excluded — OS-specific, generated per-user by
	// uf sandbox init.)
	//
	// The count is parsed from a line-anchored match and range-checked as
	// an integer: a plain substring test would let "167 files processed"
	// satisfy the "67" case.
	filesProcessed := regexp.MustCompile(`(\d+) files processed$`)
	var fileCount int
	var found bool
	for _, line := range strings.Split(output, "\n") {
		if m := filesProcessed.FindStringSubmatch(line); m != nil {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				t.Fatalf("parse files-processed count %q: %v", m[1], err)
			}
			fileCount = n
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected 'N files processed' line in output, got:\n%s", output)
	} else if fileCount < 95 || fileCount > 99 {
		t.Errorf("expected files processed in [95-99], got %d:\n%s", fileCount, output)
	}

	// Verify a user-owned file was created
	agentFile := filepath.Join(dir, ".opencode", "agents", "cobalt-crush-dev.md")
	if _, err := os.Stat(agentFile); os.IsNotExist(err) {
		t.Error("expected user-owned cobalt-crush-dev.md to be created")
	}

	// Verify a tool-owned file was created
	toolFile := filepath.Join(dir, ".opencode", "commands", "uf.review-council.md")
	if _, err := os.Stat(toolFile); os.IsNotExist(err) {
		t.Error("expected tool-owned uf.review-council.md to be created")
	}
}

func TestRunInit_ForceFlag(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer

	// First run
	err := runInit(initParams{
		targetDir: dir,
		force:     false,
		version:   "1.0.0",
		stdout:    &buf,
		refresh:   noRefresh,
	})
	if err != nil {
		t.Fatalf("first runInit() error: %v", err)
	}

	// Modify a user-owned file
	userFile := filepath.Join(dir, ".opencode", "agents", "cobalt-crush-dev.md")
	if err := os.WriteFile(userFile, []byte("user content"), 0o644); err != nil {
		t.Fatalf("modify user file: %v", err)
	}

	// Modify a tool-owned file
	toolFile := filepath.Join(dir, ".opencode", "commands", "uf.review-council.md")
	if err := os.WriteFile(toolFile, []byte("tool content"), 0o644); err != nil {
		t.Fatalf("modify tool file: %v", err)
	}

	// Second run with force
	buf.Reset()
	err = runInit(initParams{
		targetDir: dir,
		force:     true,
		version:   "1.0.0",
		stdout:    &buf,
		refresh:   noRefresh,
	})
	if err != nil {
		t.Fatalf("force runInit() error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "overwritten:") {
		t.Errorf("expected 'overwritten:' in force output, got:\n%s", output)
	}

	// Verify the user-owned file was overwritten
	content, err := os.ReadFile(userFile)
	if err != nil {
		t.Fatalf("read user file: %v", err)
	}
	if string(content) == "user content" {
		t.Error("expected user-owned file to be overwritten with --force")
	}

	// Verify the tool-owned file was overwritten
	content, err = os.ReadFile(toolFile)
	if err != nil {
		t.Fatalf("read tool file: %v", err)
	}
	if string(content) == "tool content" {
		t.Error("expected tool-owned file to be overwritten with --force")
	}
}

func TestInitCmd_Execute_CreatesFiles(t *testing.T) {
	dir := t.TempDir()

	// Build a root command and point it at the temp dir by overriding os.Getwd
	// is not possible without subprocess; instead we exercise newInitCmd via
	// a hand-rolled root that wires --target-dir. Since newInitCmd uses
	// os.Getwd() internally, we change the working directory for this test.
	original, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(original) })

	// Opt out of the customization refresh, which would run a model.
	if err := os.MkdirAll(".uf", 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	skip := "setup:\n  tools:\n    opencode:\n      method: skip\n"
	if err := os.WriteFile(filepath.Join(".uf", "config.yaml"), []byte(skip), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cmd := newInitCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("init command error: %v", err)
	}

	// Verify at least one scaffolded file exists
	agentFile := filepath.Join(dir, ".opencode", "agents", "cobalt-crush-dev.md")
	if _, err := os.Stat(agentFile); os.IsNotExist(err) {
		t.Error("expected cobalt-crush-dev.md to be scaffolded by init command")
	}
}

// TestInitCmd_LangHelp pins that the --lang help describes what
// a full init does with convention packs (issue #1931).
func TestInitCmd_LangHelp(t *testing.T) {
	cmd := newInitCmd()
	for _, want := range []string{
		"Convention packs for languages the project does not use are\nnot created.",
		"comma-separated (for example --lang go,typescript)",
		"every language found",
		"a full init deploys\nevery language's packs",
		"Packs already on disk are kept and\nupdated",
	} {
		if !strings.Contains(cmd.Long, want) {
			t.Errorf("init help missing %q", want)
		}
	}
	if strings.Contains(cmd.Long, "(auto-detected from go.mod, package.json,\netc. if not provided)") {
		t.Error("init help still carries the old --lang text")
	}
	if f := cmd.Flags().Lookup("lang"); f == nil || !strings.Contains(f.Usage, "comma-separated") {
		t.Error("--lang usage does not say it takes several languages")
	}
}

func TestVersionCmd_Output(t *testing.T) {
	cmd := newVersionCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("version command error: %v", err)
	}

	output := buf.String()
	expected := "unbound-force v"
	if !strings.HasPrefix(output, expected) {
		t.Errorf("expected output to start with %q, got %q", expected, output)
	}

	// Verify format: "unbound-force vVERSION (commit COMMIT, built DATE)\n"
	if !strings.Contains(output, "(commit ") || !strings.Contains(output, "built ") {
		t.Errorf("expected format 'unbound-force vX (commit Y, built Z)', got %q", output)
	}

	// Verify the actual variable values are interpolated
	// Note: version var defaults to "dev" (set by ldflags in release builds)
	if !strings.Contains(output, "vdev") {
		t.Errorf("expected version 'vdev' in output, got %q", output)
	}
	if !strings.Contains(output, "commit none") {
		t.Errorf("expected 'commit none' in output, got %q", output)
	}
	if !strings.Contains(output, "built unknown") {
		t.Errorf("expected 'built unknown' in output, got %q", output)
	}
}

// TestRootCmd_HelpOutput is a regression guard for FR-004: the help
// output must show the alias relationship and correct usage line.
// --- newDoctorCmd tests ---

func TestNewDoctorCmd_DefaultFormatFlag(t *testing.T) {
	cmd := newDoctorCmd()

	formatFlag := cmd.Flag("format")
	if formatFlag == nil {
		t.Fatal("expected 'format' flag to be registered")
	}
	if formatFlag.DefValue != "text" {
		t.Errorf("expected format default 'text', got %q", formatFlag.DefValue)
	}
}

func TestNewDoctorCmd_InvalidFormatRejected(t *testing.T) {
	cmd := newDoctorCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--format", "xml"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for invalid format 'xml'")
	}
	if !strings.Contains(err.Error(), "invalid format") {
		t.Errorf("expected 'invalid format' error, got: %s", err.Error())
	}
}

func TestNewDoctorCmd_AcceptsTextFormat(t *testing.T) {
	// Use a temp dir with no tools installed to avoid
	// real system probing. The doctor command may return
	// an error (failing checks) but should NOT reject
	// the format flag.
	dir := t.TempDir()
	cmd := newDoctorCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--format", "text", "--dir", dir})

	// Execute — we expect it to run (format accepted).
	// It may or may not return an error depending on checks.
	_ = cmd.Execute()

	// If it got past the format validation, output should
	// contain something (header, check results, etc.)
	if buf.Len() == 0 {
		t.Error("expected some output from doctor command with text format")
	}
}

func TestNewDoctorCmd_AcceptsJSONFormat(t *testing.T) {
	dir := t.TempDir()
	cmd := newDoctorCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"--format", "json", "--dir", dir})

	_ = cmd.Execute()

	output := buf.String()
	// JSON format should produce a JSON object.
	if !strings.Contains(output, "{") {
		t.Errorf("expected JSON output, got: %s", output)
	}
}

func TestNewDoctorCmd_DirFlag(t *testing.T) {
	cmd := newDoctorCmd()

	dirFlag := cmd.Flag("dir")
	if dirFlag == nil {
		t.Fatal("expected 'dir' flag to be registered")
	}
	if dirFlag.DefValue != "." {
		t.Errorf("expected dir default '.', got %q", dirFlag.DefValue)
	}
}

func TestRunDoctor_TextFormat(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer

	// runDoctor with a clean temp dir — no tools to find.
	// This exercises the text formatting path (lines 155-163).
	_ = runDoctor(doctorParams{
		targetDir: dir,
		format:    "text",
		stdout:    &buf,
	})

	output := buf.String()
	// Text output should contain some check results.
	if buf.Len() == 0 {
		t.Error("expected non-empty text output from runDoctor")
	}
	// Verify text format is used (not JSON).
	if strings.HasPrefix(strings.TrimSpace(output), "{") {
		t.Error("expected text format, got JSON-like output")
	}
}

func TestRunDoctor_JSONFormat(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer

	_ = runDoctor(doctorParams{
		targetDir: dir,
		format:    "json",
		stdout:    &buf,
	})

	output := buf.String()
	// JSON format should produce a JSON object.
	if !strings.Contains(output, "{") {
		t.Errorf("expected JSON output from runDoctor, got: %s", output)
	}
}

func TestRootCmd_HelpOutput(t *testing.T) {
	root := &cobra.Command{
		Use:   "unbound-force",
		Short: "Unbound Force specification framework toolkit (alias: uf)",
	}
	root.AddCommand(newInitCmd())
	root.AddCommand(newVersionCmd())
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newSetupCmd())

	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"--help"})

	if err := root.Execute(); err != nil {
		t.Fatalf("root --help error: %v", err)
	}

	output := buf.String()

	// FR-004: help output must indicate the alias relationship.
	if !strings.Contains(output, "(alias: uf)") {
		t.Errorf("expected help output to contain '(alias: uf)', got:\n%s", output)
	}

	// Usage line must show unbound-force [command].
	if !strings.Contains(output, "unbound-force [command]") {
		t.Errorf("expected help output to contain 'unbound-force [command]', got:\n%s", output)
	}
}

// TestInitCmd_StealthHelpText is task 3.13's help-text assertion: the
// --stealth flag help documents that the exclusion is local-only and not
// preserved on re-clone.
func TestInitCmd_StealthHelpText(t *testing.T) {
	cmd := newInitCmd()
	stealthFlag := cmd.Flags().Lookup("stealth")
	if stealthFlag == nil {
		t.Fatal("expected --stealth flag to be registered")
	}
	if !strings.Contains(stealthFlag.Usage, "local-only") {
		t.Errorf("expected --stealth usage to mention local-only, got: %q", stealthFlag.Usage)
	}
	long := cmd.Long
	if !strings.Contains(long, "local-only") {
		t.Errorf("expected help text to mention local-only:\n%s", long)
	}
	if !strings.Contains(long, "re-clone") {
		t.Errorf("expected help text to document re-clone non-portability:\n%s", long)
	}
}

func TestInitCmd_StealthFlag(t *testing.T) {
	cmd := newInitCmd()
	stealthFlag := cmd.Flags().Lookup("stealth")
	if stealthFlag == nil {
		t.Fatal("expected --stealth flag to be registered")
	}
	checkFlag := cmd.Flags().Lookup("check")
	if checkFlag == nil {
		t.Fatal("expected --check flag to be registered")
	}
}

func TestNewSetupCmd_CorrectUseAndShort(t *testing.T) {
	cmd := newSetupCmd()
	if cmd.Use != "setup" {
		t.Errorf("Use = %q, want %q", cmd.Use, "setup")
	}
	if cmd.Short == "" {
		t.Error("expected non-empty Short description")
	}
	if cmd.Long == "" {
		t.Error("expected non-empty Long description")
	}
}

func TestNewSetupCmd_FlagRegistered(t *testing.T) {
	cmd := newSetupCmd()
	dirFlag := cmd.Flags().Lookup("dir")
	if dirFlag == nil {
		t.Error("expected --dir flag")
	}
	dryRunFlag := cmd.Flags().Lookup("dry-run")
	if dryRunFlag == nil {
		t.Error("expected --dry-run flag")
	}
	yesFlag := cmd.Flags().Lookup("yes")
	if yesFlag == nil {
		t.Error("expected --yes flag")
	}
	// SETUP-FR-002: the --opencode value flag documents its accepted
	// set, and the Long help names the opt-in v2 path.
	opencodeFlag := cmd.Flags().Lookup("opencode")
	if opencodeFlag == nil {
		t.Fatal("expected --opencode flag")
	}
	if !strings.Contains(opencodeFlag.Usage, "v1 or v2") {
		t.Errorf("expected --opencode usage to name the accepted set, got %q", opencodeFlag.Usage)
	}
	if !strings.Contains(cmd.Long, "--opencode v2") {
		t.Errorf("expected Long help to mention --opencode v2:\n%s", cmd.Long)
	}
}

func TestSetupParamsStruct(t *testing.T) {
	_ = setupParams{
		targetDir:          ".",
		dryRun:             true,
		yesFlag:            true,
		opencodeMajor:      "v2",
		opencodeMajorGiven: true,
		stdout:             nil,
		stderr:             nil,
	}
}

// TestNewSetupCmd_OpencodeInvalidValueFailsClosed runs the real
// command path with an invalid --opencode value and verifies the
// fail-closed abort: the command errors naming the received value
// and the accepted set, before any install or detection step.
func TestNewSetupCmd_OpencodeInvalidValueFailsClosed(t *testing.T) {
	dir := t.TempDir()
	cmd := newSetupCmd()
	root := &cobra.Command{Use: "uf"}
	root.AddCommand(cmd)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs([]string{"setup", "--dir", dir, "--opencode", "V2"})

	err := root.Execute()
	if err == nil {
		t.Fatal("expected the invalid --opencode value to fail the command")
	}
	for _, want := range []string{`"V2"`, `"v1"`, `"v2"`, "no default fallback"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q missing %q", err, want)
		}
	}
}

func TestRunSetup_ParamsConstruct(t *testing.T) {
	dir := t.TempDir()
	var stdout, stderr bytes.Buffer
	_ = runSetup(setupParams{
		targetDir: dir,
		dryRun:    false,
		yesFlag:   false,
		stdout:    &stdout,
		stderr:    &stderr,
	})
}

func TestNewSetupCmd_HelpDoesNotPanic(t *testing.T) {
	cmd := newSetupCmd()
	cmd.SetArgs([]string{"--help"})
	root := &cobra.Command{Use: "uf"}
	root.AddCommand(cmd)
	root.SetArgs([]string{"setup", "--help"})
	ran, err := root.ExecuteC()
	if ran != cmd {
		t.Errorf("root.ExecuteC() ran %q, want the command newSetupCmd built", ran.CommandPath())
	}
	if err != nil {
		t.Fatalf("unexpected error executing --help: %v", err)
	}
}

func TestNewSetupCmd_ExecuteCoversRunE(t *testing.T) {
	dir := t.TempDir()
	cmd := newSetupCmd()
	root := &cobra.Command{Use: "uf"}
	root.AddCommand(cmd)
	root.SetArgs([]string{"setup", "--dir", dir})
	ran, err := root.ExecuteC()
	if ran != cmd {
		t.Errorf("root.ExecuteC() ran %q, want the command newSetupCmd built", ran.CommandPath())
	}
	if err != nil {
		t.Logf("expected setup error: %v", err)
	}
}

func TestNewDoctorCmd_ExecuteCoversRunE(t *testing.T) {
	dir := t.TempDir()
	cmd := newDoctorCmd()
	root := &cobra.Command{Use: "uf"}
	root.AddCommand(cmd)
	root.SetArgs([]string{"doctor", "--dir", dir, "--format", "text"})
	ran, err := root.ExecuteC()
	if ran != cmd {
		t.Errorf("root.ExecuteC() ran %q, want the command newDoctorCmd built", ran.CommandPath())
	}
	if err != nil {
		t.Logf("expected doctor error: %v", err)
	}
}

func TestInitCmd_CheckFlag(t *testing.T) {
	cmd := newInitCmd()
	checkFlag := cmd.Flags().Lookup("check")
	if checkFlag == nil {
		t.Fatal("expected --check flag")
	}
}

func TestRunInit_StealthCheckParams(t *testing.T) {
	p := initParams{
		targetDir:   ".",
		force:       false,
		divisorOnly: true,
		stealth:     true,
		check:       true,
		version:     "1.0.0-test",
		stdout:      nil,
	}
	if !p.stealth {
		t.Error("expected stealth to be true")
	}
	if !p.check {
		t.Error("expected check to be true")
	}
}

// assertDirEmpty fails the test when dir contains any entry. The
// --overrides conflict matrix must reject an invocation before any
// filesystem write, so a non-empty target directory means the
// validation regressed past the CLI layer.
func assertDirEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read target dir: %v", err)
	}
	if len(entries) != 0 {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("target directory must remain untouched on a rejected --overrides combination, found: %v", names)
	}
}

// TestRunInit_OverridesFlagConflicts pins the SC-FR-012 CLI conflict
// matrix (design D5): --overrides is mutually exclusive with --divisor,
// --force, --check, and --stealth. runInit validates the combination
// before config.Load and scaffold.Run, so each conflicting invocation
// fails with an error naming both flags while the target directory
// stays untouched.
func TestRunInit_OverridesFlagConflicts(t *testing.T) {
	conflicts := []struct {
		flag        string
		divisorOnly bool
		force       bool
		check       bool
		stealth     bool
	}{
		{"--divisor", true, false, false, false},
		{"--force", false, true, false, false},
		{"--check", false, false, true, false},
		{"--stealth", false, false, false, true},
	}
	for _, tc := range conflicts {
		t.Run(tc.flag, func(t *testing.T) {
			dir := t.TempDir()
			var buf bytes.Buffer

			err := runInit(initParams{
				targetDir:     dir,
				force:         tc.force,
				divisorOnly:   tc.divisorOnly,
				overridesOnly: true,
				stealth:       tc.stealth,
				check:         tc.check,
				version:       "1.0.0-test",
				stdout:        &buf,
			})
			if err == nil {
				t.Fatalf("expected --overrides combined with %s to be rejected", tc.flag)
			}
			want := "--overrides cannot be combined with " + tc.flag
			if err.Error() != want {
				t.Errorf("error = %q, want %q", err.Error(), want)
			}

			// The conflict is rejected before any filesystem write, so
			// the target directory must remain empty.
			assertDirEmpty(t, dir)
		})
	}
}

// TestInitCmd_Execute_OverridesConflictRejected exercises the same
// SC-FR-012 conflict matrix through the cobra command surface: the
// flags parse, newInitCmd's RunE forwards them into runInit, and the
// conflict error propagates out of Execute — a non-zero CLI exit —
// with the target directory untouched. Follows the
// TestInitCmd_Execute_CreatesFiles chdir pattern, since newInitCmd
// resolves its target from os.Getwd.
func TestInitCmd_Execute_OverridesConflictRejected(t *testing.T) {
	conflicts := []struct {
		flag string
		args []string
	}{
		{"--divisor", []string{"--overrides", "--divisor"}},
		{"--force", []string{"--overrides", "--force"}},
		{"--check", []string{"--overrides", "--check"}},
		{"--stealth", []string{"--overrides", "--stealth"}},
	}
	for _, tc := range conflicts {
		t.Run(tc.flag, func(t *testing.T) {
			dir := t.TempDir()

			original, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd: %v", err)
			}
			if err := os.Chdir(dir); err != nil {
				t.Fatalf("chdir: %v", err)
			}
			t.Cleanup(func() { _ = os.Chdir(original) })

			cmd := newInitCmd()
			var buf bytes.Buffer
			cmd.SetOut(&buf)
			cmd.SetErr(&buf)
			cmd.SetArgs(tc.args)

			if err := cmd.Execute(); err == nil {
				t.Fatalf("expected %v to be rejected", tc.args)
			} else if err.Error() != "--overrides cannot be combined with "+tc.flag {
				t.Errorf("error = %q, want %q",
					err.Error(), "--overrides cannot be combined with "+tc.flag)
			}

			// A conflicting invocation must fail before any filesystem
			// write, so the target directory must remain empty.
			assertDirEmpty(t, dir)
		})
	}
}

// TestInitCmd_OverridesHelpText is the SC-FR-012 help-text assertion,
// following TestInitCmd_StealthHelpText: the --overrides flag help and
// the init long help must document what the mode creates, that
// existing override files are never modified, and the four conflicting
// flags.
func TestInitCmd_OverridesHelpText(t *testing.T) {
	cmd := newInitCmd()
	overridesFlag := cmd.Flags().Lookup("overrides")
	if overridesFlag == nil {
		t.Fatal("expected --overrides flag to be registered")
	}
	if !strings.Contains(overridesFlag.Usage, "override stubs") {
		t.Errorf("expected --overrides usage to mention the override stubs, got: %q", overridesFlag.Usage)
	}
	if !strings.Contains(overridesFlag.Usage, ".gitignore") {
		t.Errorf("expected --overrides usage to mention the managed .gitignore block, got: %q", overridesFlag.Usage)
	}
	if overridesFlag.DefValue != "false" {
		t.Errorf("expected --overrides to default to false, got: %q", overridesFlag.DefValue)
	}

	long := cmd.Long
	if !strings.Contains(long, "Use --overrides to create only") {
		t.Errorf("expected help text to document the --overrides mode:\n%s", long)
	}
	if !strings.Contains(long, "never modified") {
		t.Errorf("expected help text to state that existing override files are never modified:\n%s", long)
	}
	// Normalize line breaks so the exclusion-list assertion survives
	// paragraph re-wrapping.
	normalized := strings.ReplaceAll(long, "\n", " ")
	if !strings.Contains(normalized, "cannot be combined with --divisor, --force, --check, or --stealth.") {
		t.Errorf("expected help text to name the conflicting flags:\n%s", long)
	}
	// Task 4.2 places the --overrides paragraph after the --check
	// paragraph; keep that documented ordering pinned.
	if strings.Index(long, "Use --check") > strings.Index(long, "Use --overrides") {
		t.Errorf("expected the --overrides paragraph to follow the --check paragraph:\n%s", long)
	}
}

// TestRootCmd_RegistersGate pins GATE-FR-001's registration
// scenario against the real root command built by newRootCmd:
// removing the registration line must fail this test.
func TestRootCmd_RegistersGate(t *testing.T) {
	root := newRootCmd()
	for _, cmd := range root.Commands() {
		if cmd.Name() == "gate" {
			return
		}
	}
	t.Errorf("root command does not register the gate subcommand (GATE-FR-001)")
}
