package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/unbound-force/unbound-force/internal/config"
	"github.com/unbound-force/unbound-force/internal/doctor"
	"github.com/unbound-force/unbound-force/internal/scaffold"
	"github.com/unbound-force/unbound-force/internal/setup"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	root := newRootCmd()
	if err := root.Execute(); err != nil {
		os.Exit(exitCode(err))
	}
}

// newRootCmd builds the root command with every subcommand
// registered. Extracted from main so tests can verify the real
// registration surface (for example the gate command, GATE-FR-001).
func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "unbound-force",
		Short:   "Unbound Force specification framework toolkit (alias: uf)",
		Version: fmt.Sprintf("%s (commit %s, built %s)", version, commit, date),
	}
	root.SetVersionTemplate("unbound-force version {{.Version}}\n")

	root.AddCommand(newInitCmd())
	root.AddCommand(newVersionCmd())
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newSetupCmd())
	root.AddCommand(newSandboxCmd())
	root.AddCommand(newGatewayCmd())
	root.AddCommand(newConfigCmd())
	root.AddCommand(newHomebrewCaskCmd())
	root.AddCommand(newGateCmd())

	return root
}

// exitCoder is implemented by errors that carry their own process
// exit code. Commands opt in by implementing the method; main maps
// exit codes through this interface without naming any concrete
// error type. *exec.ExitError also satisfies the interface
// structurally — its ExitCode method reports the child process's
// status — so exitCode exempts it explicitly.
type exitCoder interface {
	ExitCode() int
}

// exitCode maps a command error to a process exit code: 0 for nil,
// the error's own code when it implements exitCoder, 1 otherwise.
// A bare *exec.ExitError — raw or wrapped — never maps to the child
// process's status: it satisfies exitCoder structurally, but only
// errors that explicitly opt in (for example *gate.InternalError,
// including when it wraps an exec failure) carry their own code.
// Commands that propagate subprocess failures exit 1 like every
// other command error.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var coded exitCoder
	if errors.As(err, &coded) {
		if _, isExecErr := coded.(*exec.ExitError); !isExecErr {
			return coded.ExitCode()
		}
	}
	return 1
}

type initParams struct {
	targetDir     string
	force         bool
	divisorOnly   bool
	overridesOnly bool
	stealth       bool
	check         bool
	lang          string
	version       string
	stdout        io.Writer
	accept        []string // record these edited files and do nothing else
	strict        bool     // fail unless the supported tool versions are installed
	// checkTools verifies the tool versions for strict (default:
	// scaffold.CheckSupportedTools).
	checkTools func(scaffold.CustomizationOptions) error
	// refresh updates the customized Speckit and OpenSpec files after
	// scaffolding (default: scaffold.RefreshCustomizations).
	refresh func(scaffold.CustomizationOptions) (bool, error)
}

// partial reports whether a mode that does not deploy every file is set.
func (p initParams) partial() bool {
	return p.overridesOnly || p.divisorOnly || p.check || p.stealth
}

// strictConflict returns an error when --strict is combined with a mode
// that does not refresh the Speckit and OpenSpec files.
func (p initParams) strictConflict() error {
	if !p.strict {
		return nil
	}
	for _, c := range []struct {
		flag string
		set  bool
	}{
		{"--accept", len(p.accept) > 0},
		{"--divisor", p.divisorOnly},
		{"--overrides", p.overridesOnly},
		{"--stealth", p.stealth},
		{"--check", p.check},
	} {
		if c.set {
			return fmt.Errorf("--strict cannot be combined with %s", c.flag)
		}
	}
	return nil
}

func runInit(p initParams) error {
	if err := p.strictConflict(); err != nil {
		return err
	}
	// Overrides-only mode is mutually exclusive with the other init
	// modes (design D5): --divisor, --force, --check, and --stealth
	// (whose skip surfaces would make --overrides a silent no-op).
	// Validated here in the CLI layer so the run fails before any
	// filesystem write.
	if p.overridesOnly {
		conflicts := []struct {
			flag string
			set  bool
		}{
			{"--divisor", p.divisorOnly},
			{"--force", p.force},
			{"--check", p.check},
			{"--stealth", p.stealth},
		}
		for _, c := range conflicts {
			if c.set {
				return fmt.Errorf("--overrides cannot be combined with %s", c.flag)
			}
		}
	}
	if len(p.accept) > 0 {
		if p.force || p.partial() {
			return errors.New("--accept cannot be combined with other init modes")
		}
		if err := scaffold.AcceptCustomizations(p.targetDir, p.accept); err != nil {
			return fmt.Errorf("accept edits: %w", err)
		}
		_, _ = fmt.Fprintf(p.stdout, "accepted: %s\n", strings.Join(p.accept, ", "))
		return nil
	}
	customizations := scaffold.CustomizationOptions{
		TargetDir: p.targetDir,
		Version:   p.version,
		Force:     p.force,
		Strict:    p.strict,
		Stdout:    p.stdout,
	}
	if p.strict {
		checkTools := p.checkTools
		if checkTools == nil {
			checkTools = scaffold.CheckSupportedTools
		}
		// Before scaffolding, so a mismatch changes no file.
		if err := checkTools(customizations); err != nil {
			return fmt.Errorf("--strict: %w", err)
		}
	}
	lang := p.lang
	// If --lang was not provided, check config for a language preference.
	if lang == "" {
		cfg, _ := config.Load(config.LoadOptions{ProjectDir: p.targetDir})
		if cfg != nil && cfg.Scaffold.Language != "" && cfg.Scaffold.Language != "auto" {
			lang = cfg.Scaffold.Language
		}
	}
	_, err := scaffold.Run(scaffold.Options{
		TargetDir:     p.targetDir,
		Force:         p.force,
		DivisorOnly:   p.divisorOnly,
		OverridesOnly: p.overridesOnly,
		Stealth:       p.stealth,
		Check:         p.check,
		Lang:          lang,
		Version:       p.version,
		Stdout:        p.stdout,
	})
	// The partial modes do not deploy these files, and stealth must not
	// change tracked ones.
	if err != nil || p.partial() {
		return err
	}
	refresh := p.refresh
	if refresh == nil {
		refresh = scaffold.RefreshCustomizations
	}
	_, err = refresh(customizations)
	return err
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the unbound-force version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(),
				"unbound-force v%s (commit %s, built %s)\n",
				version, commit, date)
		},
	}
}

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Scaffold specification framework into current directory",
		Long: `Initialize the Unbound Force specification framework in the
current directory. This creates the Speckit templates, scripts,
OpenCode commands and agents, Divisor review personas and
convention packs, and OpenSpec schema files needed for both
strategic and tactical specification workflows.

User-owned files (templates, scripts, config, and agent
files other than shipped Divisor personas) are skipped if
they already exist. Tool-owned files (speckit commands,
OpenSpec schema, convention packs, shipped Divisor personas
opencode/agents/divisor-*.md) are updated if their content
has changed.

Use --divisor to deploy only The Divisor review agents,
the /uf.review-council command, and convention packs.

Convention packs for languages the project does not use are
not created. Use --lang to name the project's languages,
comma-separated (for example --lang go,typescript); without it
every language found from go.mod, package.json, pyproject.toml,
etc. is used. When no language is found, a full init deploys
every language's packs and --divisor only the
language-agnostic ones. Packs already on disk are kept and
updated, whatever the language; packs a repo removed are not
recreated.

Use --force to overwrite all files regardless of ownership.

When the Speckit or OpenSpec files are older than the installed
tools, or our customizations changed, init replaces them. Each uf
release ships customized files for one Speckit and one OpenSpec
version. With exactly those installed, init copies the files. With
others it regenerates them and applies /uf.init through OpenCode,
which takes several minutes and needs a model, and checks the result
before changing the repo. It exits non-zero if that fails.
.uf/init.lock.json records the result; commit it. While it matches,
nothing is refreshed.

Use --strict in automation: init then exits non-zero, before changing
any file, unless the supported Speckit and OpenSpec versions are
installed, and never runs a model. It cannot be combined with
--accept, --divisor, --overrides, --stealth, or --check.

Use --accept <path> to keep an edited Speckit or OpenSpec file: a
refresh, even with --force, does not overwrite it.

Use --stealth to scaffold locally without modifying tracked files or
leaving the working tree dirty: scaffolded files are hidden from git via
.git/info/exclude instead of .gitignore. This exclusion is local-only and
is not preserved on re-clone; re-run uf init --stealth to restore it.

Use --check (with --stealth) to verify the git-cleanliness invariant
without writing any files.

Use --overrides to create only the two per-developer override
stubs and the managed .gitignore block; existing override files
are never modified. It cannot be combined with --divisor,
--force, --check, or --stealth.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			force, _ := cmd.Flags().GetBool("force")
			divisorOnly, _ := cmd.Flags().GetBool("divisor")
			overridesOnly, _ := cmd.Flags().GetBool("overrides")
			stealth, _ := cmd.Flags().GetBool("stealth")
			check, _ := cmd.Flags().GetBool("check")
			lang, _ := cmd.Flags().GetString("lang")
			accept, _ := cmd.Flags().GetStringSlice("accept")
			strict, _ := cmd.Flags().GetBool("strict")
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}
			return runInit(initParams{
				targetDir:     cwd,
				force:         force,
				divisorOnly:   divisorOnly,
				overridesOnly: overridesOnly,
				stealth:       stealth,
				check:         check,
				lang:          lang,
				version:       version,
				stdout:        cmd.OutOrStdout(),
				accept:        accept,
				strict:        strict,
			})
		},
	}
	cmd.Flags().StringSlice("accept", nil, "Record an edited Speckit or OpenSpec file as intended (repeatable; does nothing else)")
	cmd.Flags().Bool("force", false, "Overwrite all existing files")
	cmd.Flags().Bool("strict", false, "Fail before any change unless the supported Speckit and OpenSpec versions are installed; never run a model")
	cmd.Flags().Bool("divisor", false, "Deploy only Divisor review agents and convention packs")
	cmd.Flags().Bool("stealth", false, "Scaffold locally without modifying tracked files or dirtying git (local-only)")
	cmd.Flags().Bool("check", false, "Verify git-cleanliness without writing (requires --stealth)")
	cmd.Flags().Bool("overrides", false, "Create only the per-developer override stubs and the managed .gitignore block")
	cmd.Flags().String("lang", "", "Project languages for convention packs, comma-separated (auto-detected if omitted)")
	return cmd
}

// doctorParams holds testable parameters for the doctor command.
type doctorParams struct {
	targetDir string
	format    string
	stdout    io.Writer
}

// runDoctor executes the doctor command with testable parameters.
func runDoctor(p doctorParams) error {
	opts := doctor.Options{
		TargetDir: p.targetDir,
		Format:    p.format,
		Stdout:    p.stdout,
	}

	// Load unified config and populate config-derived fields.
	cfg, _ := config.Load(config.LoadOptions{ProjectDir: p.targetDir})
	if cfg != nil {
		opts.SkipChecks = cfg.Doctor.Skip
		opts.ToolSeverities = cfg.Doctor.Tools
		opts.EmbeddingModel = cfg.Embedding.Model
		// The opencode version probe honors the shared probe bound
		// (SC-FR-025): one knob for the same helper across commands.
		// The opencode check parses it fail-closed.
		opts.ProbeTimeoutSeconds = cfg.Scaffold.ProbeTimeoutSeconds
	}

	report, err := doctor.Run(opts)
	if report != nil {
		switch p.format {
		case "json":
			if fmtErr := doctor.FormatJSON(report, p.stdout); fmtErr != nil {
				return fmt.Errorf("format json: %w", fmtErr)
			}
		default:
			if fmtErr := doctor.FormatText(report, p.stdout); fmtErr != nil {
				return fmt.Errorf("format text: %w", fmtErr)
			}
		}
	}

	return err
}

func newDoctorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose the Unbound Force development environment",
		Long: `Check for required tools, version managers, scaffolded files,
hero availability, Swarm plugin status, MCP server configuration,
and agent/skill integrity. Produces a colored terminal report by
default, or structured JSON for CI pipelines.

Exit code 0 when all checks pass or only warnings exist.
Exit code 1 when any check fails.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			format, _ := cmd.Flags().GetString("format")
			dir, _ := cmd.Flags().GetString("dir")

			// Validate format flag.
			if format != "text" && format != "json" {
				return fmt.Errorf("invalid format %q: must be 'text' or 'json'", format)
			}

			if dir == "" || dir == "." {
				cwd, err := os.Getwd()
				if err != nil {
					return fmt.Errorf("get working directory: %w", err)
				}
				dir = cwd
			}

			return runDoctor(doctorParams{
				targetDir: dir,
				format:    format,
				stdout:    cmd.OutOrStdout(),
			})
		},
	}
	cmd.Flags().String("format", "text", "Output format: text or json")
	cmd.Flags().String("dir", ".", "Target directory to check")
	return cmd
}

// setupParams holds testable parameters for the setup command.
type setupParams struct {
	targetDir          string
	dryRun             bool
	yesFlag            bool
	opencodeMajor      string
	opencodeMajorGiven bool
	stdout             io.Writer
	stderr             io.Writer
}

// runSetup executes the setup command with testable parameters.
func runSetup(p setupParams) error {
	cfg, _ := config.Load(config.LoadOptions{ProjectDir: p.targetDir})
	opts := setup.Options{
		TargetDir:          p.targetDir,
		DryRun:             p.dryRun,
		YesFlag:            p.yesFlag,
		Stdout:             p.stdout,
		Stderr:             p.stderr,
		Version:            version,
		OpencodeMajor:      p.opencodeMajor,
		OpencodeMajorGiven: p.opencodeMajorGiven,
	}
	if cfg != nil {
		opts.PackageManager = cfg.Setup.PackageManager
		opts.SkipTools = cfg.Setup.Skip
		opts.ToolMethods = cfg.Setup.Tools
		opts.NpmTimeoutSeconds = cfg.Setup.NpmTimeoutSeconds
		// The opencode version probe behind the post-install major
		// report honors the shared probe bound (SC-FR-025): one knob
		// for the same helper across commands, as in runDoctor.
		opts.ProbeTimeoutSeconds = cfg.Scaffold.ProbeTimeoutSeconds
		opts.EmbeddingModel = cfg.Embedding.Model
		opts.EmbeddingDimensions = cfg.Embedding.Dimensions
	}
	return setup.Run(opts)
}

func newSetupCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Install and configure the Unbound Force development tool chain",
		Long: `Detect existing version and package managers, install missing
tools through the appropriate manager, configure the Swarm plugin
in opencode.json, and scaffold project files. Idempotent -- safe
to run multiple times.

Use --dry-run to preview actions without executing.
Use --yes to skip confirmation prompts for curl|bash installs.
Use --opencode v2 to install the pinned opencode v2 runtime from
npm with integrity verification (opt-in; version-manager pins are
always honored).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			dryRun, _ := cmd.Flags().GetBool("dry-run")
			yesFlag, _ := cmd.Flags().GetBool("yes")
			dir, _ := cmd.Flags().GetString("dir")

			if dir == "" || dir == "." {
				cwd, err := os.Getwd()
				if err != nil {
					return fmt.Errorf("get working directory: %w", err)
				}
				dir = cwd
			}

			// Only a provided --opencode flag is validated by the
			// setup package; an absent flag means the default (v1)
			// install path (SETUP-FR-002, FR-019).
			opencodeMajor := ""
			opencodeMajorGiven := cmd.Flags().Changed("opencode")
			if opencodeMajorGiven {
				opencodeMajor, _ = cmd.Flags().GetString("opencode")
			}

			return runSetup(setupParams{
				targetDir:          dir,
				dryRun:             dryRun,
				yesFlag:            yesFlag,
				opencodeMajor:      opencodeMajor,
				opencodeMajorGiven: opencodeMajorGiven,
				stdout:             cmd.OutOrStdout(),
				stderr:             cmd.ErrOrStderr(),
			})
		},
	}
	cmd.Flags().String("dir", ".", "Target directory for setup")
	cmd.Flags().Bool("dry-run", false, "Print actions without executing")
	cmd.Flags().Bool("yes", false, "Skip confirmation prompts")
	cmd.Flags().String("opencode", "", "OpenCode major to install: v1 or v2 (v2 is opt-in; absent means the default v1 path)")
	return cmd
}
