package scaffold

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/unbound-force/unbound-force/internal/config"
	"github.com/unbound-force/unbound-force/internal/textutil"
)

// customizationTimeout bounds the whole refresh. A single model run
// took about nine minutes in the design trial; the budget is raised
// on purpose to 40 minutes (design D4) so up to three 7-10 minute
// runs plus overhead fit — three 10-minute runs at the edge.
//
// It is deliberately a package-level var rather than a const — a
// documented variance from convention pack CS-007, which prefers
// dependency injection over mutable package-level state — so tests
// substitute a lower value and restore it via t.Cleanup; production
// code treats it as fixed (spec SC-FR-024).
var customizationTimeout = 40 * time.Minute

// maxAttempts bounds the model-run attempts at 3: the initial run
// plus up to 2 retries (design D4).
//
// Like customizationTimeout, it is deliberately a package-level var
// rather than a const — a documented variance from convention pack
// CS-007, which prefers dependency injection over mutable
// package-level state — so tests substitute a lower value and
// restore it via t.Cleanup; production code treats it as fixed
// (spec SC-FR-024).
var maxAttempts = 3

// headlessPermissions limits the model to file tools inside staging.
// OpenCode applies this variable after every config file, and later
// keys win, so "*" comes first.
const headlessPermissions = `OPENCODE_PERMISSION={"*":"deny","read":"allow","edit":"allow","glob":"allow","grep":"allow","list":"allow","todowrite":"allow"}`

// CustomizationOptions configures RefreshCustomizations.
type CustomizationOptions struct {
	TargetDir string
	Version   string // uf version recorded in the lock
	Force     bool   // Discard edits that were not accepted
	Strict    bool   // Fail instead of running a model
	Stdout    io.Writer
	LookPath  func(string) (string, error)
	// ExecInDir runs a command in dir with env added to the process
	// environment, and returns its combined output.
	ExecInDir func(ctx context.Context, dir string, env []string, name string, args ...string) ([]byte, error)
	// shipped replaces the embedded shipped files in tests.
	shipped *shippedSet
}

func (o *CustomizationOptions) shippedSet() (*shippedSet, error) {
	if o.shipped != nil {
		return o.shipped, nil
	}
	return embeddedShippedSet()
}

func (o *CustomizationOptions) defaults() {
	if o.Stdout == nil {
		o.Stdout = os.Stdout
	}
	if o.LookPath == nil {
		o.LookPath = exec.LookPath
	}
	if o.ExecInDir == nil {
		o.ExecInDir = execInDir
	}
}

func execInDir(ctx context.Context, dir string, env []string, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	// OpenCode works in $PWD rather than its real working directory, and
	// an explicit Env keeps the caller's PWD, which is the repo.
	cmd.Env = append(append(os.Environ(), "PWD="+dir), env...)
	// Do not wait forever on a child that kept the output pipe open.
	cmd.WaitDelay = 10 * time.Second
	return cmd.CombinedOutput()
}

func (o *CustomizationOptions) logf(format string, args ...any) {
	_, _ = fmt.Fprintf(o.Stdout, format+"\n", args...)
}

// stagedFile is one file to write into the repo.
type stagedFile struct {
	path string
	data []byte
	mode fs.FileMode
}

// RefreshCustomizations brings the repo's Speckit and OpenSpec files up
// to the installed tool versions with our customizations applied, and
// records them in the lock file. On the supported versions it copies
// the shipped files; on others it runs a model. It returns true when it
// refreshed, and does nothing when the lock still matches. On error the
// repo's files are as they were.
func RefreshCustomizations(opts CustomizationOptions) (bool, error) {
	opts.defaults()
	ctx, cancel := context.WithTimeout(context.Background(), customizationTimeout)
	defer cancel()

	if reason := opts.skipReason(); reason != "" {
		opts.logf("\nSpeckit and OpenSpec customizations: skipped (%s)", reason)
		return false, nil
	}
	speckit, openspec, err := opts.toolVersions(ctx)
	if err != nil {
		return false, err
	}
	shipped, err := opts.shippedSet()
	if err != nil {
		return false, err
	}

	root, err := os.OpenRoot(opts.TargetDir)
	if err != nil {
		return false, fmt.Errorf("open %s: %w", opts.TargetDir, err)
	}
	defer func() { _ = root.Close() }()
	status, err := inspectCustomizations(root, speckit, openspec, shipped)
	if err != nil {
		return false, err
	}

	reasons := refreshReasons(status, opts.Force)
	if len(reasons) == 0 {
		opts.logUpToDate(status)
		return false, nil
	}
	if err := opts.checkRefreshAllowed(ctx, status); err != nil {
		return false, err
	}

	opts.logf("\nRefreshing Speckit and OpenSpec files: %s", strings.Join(reasons, "; "))
	lock := &CustomizationLock{
		SchemaVersion:   customizationLockSchema,
		UFVersion:       opts.Version,
		SpeckitVersion:  speckit,
		OpenSpecVersion: openspec,
		Files:           map[string]LockedFile{},
	}
	if status.Supported {
		err = opts.installShipped(root, status, shipped, lock)
	} else {
		err = opts.installFromModel(ctx, root, status, shipped.SupportedTools, lock)
	}
	return err == nil, err
}

func (o *CustomizationOptions) logUpToDate(status *CustomizationStatus) {
	o.logf("\nSpeckit and OpenSpec customizations: up to date")
	if edited := unacceptedEdits(status); len(edited) > 0 {
		o.logf("  edited: %s (keep with uf init --accept <path>, discard with --force)", strings.Join(edited, ", "))
	}
	if status.NewerUF {
		o.logf("  a newer uf wrote these files (revision %d, this uf has %d); upgrade uf",
			status.Lock.Revision, status.SupportedTools.Revision)
	}
}

// installShipped installs the files this uf ships. It runs no command.
func (o *CustomizationOptions) installShipped(root *os.Root, status *CustomizationStatus, shipped *shippedSet, lock *CustomizationLock) error {
	lock.Source, lock.Revision = sourceShipped, shipped.Revision
	return o.apply(root, status, &stageResult{
		stock: shipped.files, after: shipped.files, instructionsSHA256: shipped.instructionsSHA256,
	}, lock)
}

// installFromModel customizes the installed tools' stock files with a
// model and installs them. With Strict it fails instead.
func (o *CustomizationOptions) installFromModel(ctx context.Context, root *os.Root, status *CustomizationStatus, supported SupportedTools, lock *CustomizationLock) error {
	versions := fmt.Sprintf("Speckit %s and OpenSpec %s are installed; this uf ships files for Speckit %s and OpenSpec %s",
		lock.SpeckitVersion, lock.OpenSpecVersion, supported.Speckit, supported.OpenSpec)
	if o.Strict {
		return errors.New("unsupported tool versions: " + versions)
	}
	o.logf("  %s", versions)
	result, err := o.stage(ctx, root)
	if err != nil {
		return err
	}
	lock.Source = sourceModel
	return o.apply(root, status, result, lock)
}

// apply installs and locks the refreshed files.
func (o *CustomizationOptions) apply(root *os.Root, status *CustomizationStatus, result *stageResult, lock *CustomizationLock) error {
	lock.InstructionsSHA256 = result.instructionsSHA256
	files, err := selectFiles(root, result.stock, result.after, status, lock)
	if err != nil {
		return err
	}
	encoded, err := lock.encode()
	if err != nil {
		return err
	}
	// The lock goes last, so it never describes files not yet written.
	files = append(files, stagedFile{path: CustomizationLockPath, data: encoded, mode: 0o644})
	if err := installFiles(root, files); err != nil {
		return err
	}
	o.logf("  refreshed %d files; review them with git diff", len(files))
	if len(status.Accepted) > 0 {
		o.logf("  kept accepted edits: %s", strings.Join(status.Accepted, ", "))
	}
	return nil
}

// optOut says which tool's config opts this repo out, or "".
func (o *CustomizationOptions) optOut() string {
	// Load returns compiled defaults when a config file is missing.
	cfg, _ := config.Load(config.LoadOptions{ProjectDir: o.TargetDir})
	for _, tool := range []string{"specify", "openspec", "opencode"} {
		if cfg != nil && cfg.Setup.Tools[tool].Method == "skip" {
			return tool + " is set to method: skip"
		}
	}
	return ""
}

// skipReason says why this repo has no customizations to refresh, or "".
func (o *CustomizationOptions) skipReason() string {
	if reason := o.optOut(); reason != "" {
		return reason
	}
	for _, tool := range []string{"specify", "openspec"} {
		if _, err := o.LookPath(tool); err != nil {
			return tool + " not found"
		}
	}
	return ""
}

// toolVersions returns the installed Speckit and OpenSpec versions.
func (o *CustomizationOptions) toolVersions(ctx context.Context) (speckit, openspec string, err error) {
	if speckit, err = o.toolVersion(ctx, "specify"); err != nil {
		return "", "", err
	}
	openspec, err = o.toolVersion(ctx, "openspec")
	return speckit, openspec, err
}

func (o *CustomizationOptions) toolVersion(ctx context.Context, tool string) (string, error) {
	out, err := o.ExecInDir(ctx, o.TargetDir, nil, tool, "--version")
	if err != nil {
		return "", fmt.Errorf("%s --version: %w", tool, err)
	}
	version := ParseToolVersion(string(out))
	if version == "" {
		return "", fmt.Errorf("%s --version printed no version", tool)
	}
	return version, nil
}

// unacceptedEdits lists the edited files a refresh would overwrite.
func unacceptedEdits(s *CustomizationStatus) []string {
	var out []string
	for _, p := range s.Edited {
		if !slices.Contains(s.Accepted, p) {
			out = append(out, p)
		}
	}
	return out
}

// refreshReasons says why a refresh is needed; empty means it is not.
func refreshReasons(s *CustomizationStatus, force bool) []string {
	if s.Lock == nil {
		return []string{"no " + CustomizationLockPath + " yet"}
	}
	var reasons []string
	for _, d := range s.Behind {
		reasons = append(reasons, fmt.Sprintf("%s %s is installed, files are from %s", d.Tool, d.Installed, d.Locked))
	}
	if s.shippedFilesNewer() {
		reasons = append(reasons, "newer shipped files are available")
	}
	// This uf cannot judge what a newer one wrote.
	if !s.NewerUF {
		reasons = append(reasons, contentReasons(s)...)
	}
	if edited := unacceptedEdits(s); force && len(edited) > 0 {
		reasons = append(reasons, "discarding edits to "+strings.Join(edited, ", "))
	}
	return reasons
}

// contentReasons says where the files do not match what this uf writes.
func contentReasons(s *CustomizationStatus) []string {
	var reasons []string
	if s.InstructionsChanged {
		reasons = append(reasons, "the /uf.init instructions changed")
	}
	if len(s.ScriptFixes) > 0 {
		reasons = append(reasons, "shellcheck fixes are missing from "+strings.Join(s.ScriptFixes, ", "))
	}
	if len(s.RuleProblems) > 0 {
		reasons = append(reasons, fmt.Sprintf("%d rule check(s) fail", len(s.RuleProblems)))
	}
	return reasons
}

// checkRefreshAllowed returns an error when a needed refresh would
// downgrade files or lose edits.
func (o *CustomizationOptions) checkRefreshAllowed(ctx context.Context, s *CustomizationStatus) error {
	if len(s.Ahead) > 0 {
		d := s.Ahead[0]
		return fmt.Errorf("refresh customizations: %s %s is installed but the files are from %s; upgrade it first",
			d.Tool, d.Installed, d.Locked)
	}
	if s.NewerUF && s.Supported {
		return fmt.Errorf("refresh customizations: a newer uf wrote revision %d of these files; upgrade uf first", s.Lock.Revision)
	}
	for _, p := range s.RuleProblems {
		if slices.Contains(s.Accepted, p.File) {
			return fmt.Errorf("refresh customizations: accepted file %s; fix it, then run uf init --accept again", p)
		}
	}
	if !o.Force {
		edited := unacceptedEdits(s)
		if s.Lock == nil {
			var err error
			if edited, err = o.uncommittedEdits(ctx); err != nil {
				return err
			}
		}
		if len(edited) > 0 {
			return fmt.Errorf("refresh customizations: it would overwrite edits to %s; keep them with uf init --accept <path> (or commit them when there is no %s yet), or discard them with --force",
				strings.Join(edited, ", "), CustomizationLockPath)
		}
	}
	return nil
}

// uncommittedEdits lists tracked files with uncommitted changes that a
// first refresh could overwrite. Outside a git repo there are none. It
// fails when git cannot tell, so that edits are never lost silently.
func (o *CustomizationOptions) uncommittedEdits(ctx context.Context) ([]string, error) {
	inRepo, err := insideGitRepo(o.TargetDir)
	if err != nil || !inRepo {
		return nil, err
	}
	var edited []string
	// Two comparisons instead of one with HEAD, which a repo without
	// commits does not have.
	for _, against := range [][]string{nil, {"--cached"}} {
		args := append([]string{"diff"}, against...)
		args = append(args, "--name-only", "--diff-filter=M", "--relative", "--",
			commandsPrefix+"speckit.*", commandsPrefix+"opsx-*", skillsPrefix+"openspec-*", ".specify/scripts")
		out, err := o.ExecInDir(ctx, o.TargetDir, nil, "git", args...)
		if err != nil {
			return nil, fmt.Errorf("refresh customizations: check for uncommitted edits (--force skips this check): git diff: %w\n%s", err, out)
		}
		for line := range strings.Lines(string(out)) {
			line = strings.TrimSpace(line)
			// The output can include git's warnings.
			if strings.HasPrefix(line, ".opencode/") || strings.HasPrefix(line, ".specify/") {
				edited = append(edited, line)
			}
		}
	}
	slices.Sort(edited)
	return slices.Compact(edited), nil
}

// insideGitRepo reports whether dir or one of its parents has a .git
// entry. Asking git would not tell "no repo" from other failures.
func insideGitRepo(dir string) (bool, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return false, fmt.Errorf("resolve %s: %w", dir, err)
	}
	for {
		_, err := os.Lstat(filepath.Join(dir, ".git"))
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return false, fmt.Errorf("look for a git repo: %w", err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return false, nil
		}
		dir = parent
	}
}

// stageResult holds generated files, keyed by path.
type stageResult struct {
	stock, after       map[string]stagedFile // before and after the model run
	instructionsSHA256 string
}

// stage builds the customized files with a model in a temporary
// directory and checks them. root is the repo they are for.
//
// A check failure retries the model run at most maxAttempts times,
// dispatching on whether the model made edits (design D1, spec
// SC-FR-021): with edits the same staging directory is kept, the
// failing checks are surfaced to the model through a repair sidecar
// written into it, and the run repeats there; without edits it is
// discarded and the next attempt restarts from fresh stock
// generation. Transport and staging-lifecycle failures — the run
// failing outright, or stock generation, headless preparation, the
// repair sidecar or a snapshot failing — fail fast with their own
// error and are never classified as check failures for retry (design
// D7, spec SC-FR-023). A new attempt never starts once ctx is done
// (spec SC-FR-024), and when the attempts run out the repo is
// unchanged and the error names the attempt budget, leading with
// the early-stop cause when the final attempt made no edits (spec
// SC-FR-022, SC-FR-023).
func (o *CustomizationOptions) stage(ctx context.Context, root *os.Root) (*stageResult, error) {
	if _, err := o.LookPath("opencode"); err != nil {
		return nil, errors.New("customizations pending: opencode not found; the Speckit and OpenSpec files were left as they are. Install it and run uf init again")
	}
	prompt, promptHash, err := customizationInstructions()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "uf-init-")
	if err != nil {
		return nil, fmt.Errorf("create staging directory: %w", err)
	}
	// The deferred removal reads dir at exit, so it always cleans the
	// current attempt's directory — including after a no-edits restart
	// picks a new temp path — and a timed-out run cannot leak one
	// (design D6, spec SC-FR-024).
	defer func() { _ = os.RemoveAll(dir) }()

	stock, before, err := o.primeStaging(ctx, root, dir, prompt)
	if err != nil {
		return nil, err
	}

	// freshRestart marks that the previous attempt made no edits, so
	// this attempt must discard its staging directory and rebuild one
	// from fresh stock before the model runs (design D1). Carrying the
	// decision as a flag keeps the restart behind the loop-top ctx
	// gate, so no restart work starts once the deadline has fired
	// (spec SC-FR-024).
	freshRestart := false
	for attempt := 1; ; attempt++ {
		// A new attempt never starts once the deadline has fired (spec
		// SC-FR-024); the deferred RemoveAll cleans the current
		// attempt's staging directory on the way out.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if freshRestart {
			// A problems list cannot help when nothing was written:
			// discard the failed directory and restart from fresh stock
			// generation (design D1, spec SC-FR-021). The replacement
			// gets a new temp path so leftover files cannot leak into
			// it. Every failure here is a staging-lifecycle error that
			// fails fast — never a check failure for retry (design D7).
			if err := os.RemoveAll(dir); err != nil {
				return nil, fmt.Errorf("remove staging directory: %w", err)
			}
			dir, err = os.MkdirTemp("", "uf-init-")
			if err != nil {
				return nil, fmt.Errorf("create staging directory: %w", err)
			}
			stock, before, err = o.primeStaging(ctx, root, dir, prompt)
			if err != nil {
				return nil, err
			}
			freshRestart = false
		}
		after, problems, out, runErr := o.runModelAttempt(ctx, dir, stock, before)
		if runErr != nil {
			// Only the run's own failure gets the "opencode run failed"
			// wrap; a failed post-run snapshot keeps its own error, so the
			// message names the operation that failed (design D7).
			var run modelRunError
			if errors.As(runErr, &run) {
				return nil, fmt.Errorf("customizations pending: opencode run failed: %w\n%s", run.err, textutil.TruncateOutput(out, 20))
			}
			return nil, runErr
		}
		if len(problems) == 0 {
			return &stageResult{stock: stock, after: after, instructionsSHA256: promptHash}, nil
		}
		o.logAttemptFailure(attempt, problems, before, after)
		if attempt >= maxAttempts {
			// The final attempt made no edits: the error leads with the
			// early-stop primary cause before the problems list (design
			// D5, spec SC-FR-022); an attempt that made edits keeps the
			// check-failure exhaustion shape (spec SC-FR-023).
			if detail := earlyStopDetail(out, problems, before, after); detail != "" {
				return nil, fmt.Errorf("customizations pending: %s; the result failed %d check(s) after %d attempt(s):\n  %s\nThe last output was:\n%s",
					detail, len(problems), attempt, strings.Join(problems, "\n  "), textutil.TruncateOutput(out, 20))
			}
			return nil, fmt.Errorf("customizations pending: the result failed %d check(s) after %d attempt(s):\n  %s\nThe last output was:\n%s",
				len(problems), attempt, strings.Join(problems, "\n  "), textutil.TruncateOutput(out, 20))
		}
		if hasEdits(before, after) {
			// Repair in place: the model wrote something, so the same
			// directory, stock and pre-run snapshot carry to the next
			// attempt, and checkStaged keeps comparing against the
			// pristine staging state — the checks never weaken across
			// retries (spec SC-FR-021). The sidecar written into the
			// kept directory surfaces the failing checks to the next
			// run (design D3); a write failure is environmental and
			// fails fast like the other staging-lifecycle errors,
			// never as a check failure for retry (design D7).
			if err := writeRepairSidecar(dir, problems); err != nil {
				return nil, err
			}
			continue
		}
		// No edits: a problems list cannot help when nothing was
		// written, so the next attempt discards this staging directory
		// and restarts from fresh stock generation (design D1, spec
		// SC-FR-021).
		freshRestart = true
	}
}

// primeStaging fills a freshly created staging directory with what one
// model attempt needs — the installed tools' stock files and the
// headless run's additions — and returns the two snapshots the
// attempt is checked against: stock, taken before our own additions,
// and before, taken after them.
//
// It runs for the initial attempt and for every fresh restart (design
// D1). A repair attempt instead reuses the directory and both
// snapshots unchanged, so checkStaged keeps comparing against the
// pristine staging state and its unauthorized-change checks never
// weaken across retries (spec SC-FR-021).
func (o *CustomizationOptions) primeStaging(ctx context.Context, root *os.Root, dir string, prompt []byte) (map[string]stagedFile, map[string]stagedFile, error) {
	if err := o.generateStock(ctx, dir); err != nil {
		return nil, nil, err
	}
	stock, err := snapshotStaging(dir)
	if err != nil {
		return nil, nil, err
	}
	if err := prepareHeadless(root, dir, prompt); err != nil {
		return nil, nil, err
	}
	before, err := snapshotStaging(dir)
	if err != nil {
		return nil, nil, err
	}
	return stock, before, nil
}

// modelRunError marks an attempt failure that came from `opencode run`
// itself, so stage wraps only that case as "opencode run failed" with
// the run's output tail. Any other fatal attempt error — today the
// post-run staging snapshot rejecting what the model wrote — keeps its
// own message: staging-lifecycle failures fail fast with their error
// and never masquerade as check failures (design D7).
type modelRunError struct{ err error }

func (e modelRunError) Error() string { return e.err.Error() }

func (e modelRunError) Unwrap() error { return e.err }

// runModelAttempt runs one model attempt in the staging directory dir:
// it invokes `opencode run` headless with the staging permissions,
// snapshots staging after the run, and checks the result against stock
// and before (the pre-run snapshots). It returns the post-run
// snapshot, the checkStaged problems (empty when the attempt passed),
// the run's combined output, and runErr when the attempt failed
// outright: the run's transport error wrapped in modelRunError, or the
// post-run snapshot's error as-is. The staging directory's lifecycle
// and the error wraps stay with the caller; this is the per-attempt
// unit for the retry loop (design D3).
func (o *CustomizationOptions) runModelAttempt(ctx context.Context, dir string, stock, before map[string]stagedFile) (after map[string]stagedFile, problems []string, out []byte, runErr error) {
	o.logf("  applying customizations with OpenCode (takes several minutes)...")
	out, runErr = o.ExecInDir(ctx, dir, []string{headlessPermissions},
		"opencode", "run", "--pure", "--dir", dir, "--title", "uf init customizations", "--command", "uf.init")
	if runErr != nil {
		return nil, nil, out, modelRunError{runErr}
	}
	after, err := snapshotStaging(dir)
	if err != nil {
		return nil, nil, out, err
	}
	return after, checkStaged(stock, before, after), out, nil
}

// The repair sidecar carries a failed attempt's checkStaged problems
// to the next model run in the same staging directory (design D3).
// Its rendering is bounded by named constants (spec SC-FR-021) so a
// long failure list cannot itself induce an early stop by flooding
// the repair prompt; the full list still reaches the operator through
// the exhaustion error, which keeps its textutil.TruncateOutput tail.
const (
	// repairSidecarPath is the sidecar's slash-separated path inside
	// the staging directory. It joins the ignore set snapshotStaging
	// consults — alongside ".git" and openCodeOwnFiles — so the
	// sidecar never reaches edit detection, checks, or install
	// (design D3, spec SC-FR-021).
	repairSidecarPath = ".uf/repair.md"

	// maxRepairProblems caps how many failed-check messages the
	// sidecar lists; a cut list ends with a "+N more failed checks"
	// marker naming the dropped remainder (spec SC-FR-021).
	maxRepairProblems = 20

	// maxRepairProblemLen caps each listed message in bytes; longer
	// messages are truncated with an ellipsis (spec SC-FR-021).
	maxRepairProblemLen = 400

	// repairSidecarMaxBytes bounds the whole sidecar body regardless
	// of the other caps — with every entry at the per-entry cap it
	// cuts the list before maxRepairProblems does (spec SC-FR-021).
	repairSidecarMaxBytes = 8 * 1024

	// repairSidecarIntro opens the sidecar; the failed checks follow
	// (design D3).
	repairSidecarIntro = "# uf init repair\n\nThe previous run failed these checks:\n\n"

	// repairSidecarOutro is the repair instruction (design D3): fix
	// only the listed checks, copy blocks word for word, and never
	// change stock lines.
	repairSidecarOutro = "\nFix only those, copying blocks word for word, and do not change stock lines.\n"
)

// renderRepairSidecar builds the repair sidecar body: the design-D3
// instruction wrapped around a bounded rendering of the failing checks
// (spec SC-FR-021). The list carries at most maxRepairProblems
// entries, each cut to maxRepairProblemLen bytes, and the body never
// exceeds repairSidecarMaxBytes; a cut list ends with a "+N more
// failed checks" marker naming how many entries were dropped.
func renderRepairSidecar(problems []string) string {
	var b strings.Builder
	b.WriteString(repairSidecarIntro)
	listed := 0
	for _, p := range problems {
		entry := "- " + truncateRepairProblem(p) + "\n"
		marker := fmt.Sprintf("+%d more failed checks\n", len(problems)-listed)
		if listed == maxRepairProblems || b.Len()+len(entry)+len(marker)+len(repairSidecarOutro) > repairSidecarMaxBytes {
			b.WriteString(marker)
			break
		}
		b.WriteString(entry)
		listed++
	}
	b.WriteString(repairSidecarOutro)
	return b.String()
}

// truncateRepairProblem cuts p to at most maxRepairProblemLen bytes,
// backing off to a rune boundary so the ellipsis never splits a
// multi-byte character (spec SC-FR-021).
func truncateRepairProblem(p string) string {
	if len(p) <= maxRepairProblemLen {
		return p
	}
	cut := maxRepairProblemLen
	for cut > 0 && !utf8.RuneStart(p[cut]) {
		cut--
	}
	return p[:cut] + "…"
}

// writeRepairSidecar writes the repair sidecar into the staging
// directory dir, so the next `opencode run` there can read the failing
// checks and fix them (design D3).
//
// The path is built with filepath.Join inside dir — never string
// concatenation — so the repair payload cannot escape staging (spec
// SC-FR-021). The problems are checkStaged's own machine-generated
// messages, and the model reading them runs only inside this temp
// staging directory under headlessPermissions, so they pass through
// verbatim rather than escaped.
//
// A failure here is environmental — disk full, permissions, an
// unexpected tree shape — so it fails fast with this error and is
// never classified as a check failure for retry (design D7).
func writeRepairSidecar(dir string, problems []string) error {
	dst := filepath.Join(dir, filepath.FromSlash(repairSidecarPath))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("create directory for repair sidecar: %w", err)
	}
	if err := os.WriteFile(dst, []byte(renderRepairSidecar(problems)), 0o644); err != nil {
		return fmt.Errorf("write repair sidecar: %w", err)
	}
	return nil
}

// generateStock writes the installed tools' own files into dir.
func (o *CustomizationOptions) generateStock(ctx context.Context, dir string) error {
	for _, cmd := range [][]string{
		// A repo of its own stops OpenCode looking above dir.
		{"git", "init", "--quiet"},
		// Generating files does not need OpenCode; the model run checks for it.
		{"specify", "init", "--here", "--integration", "opencode", "--offline", "--force", "--ignore-agent-tools"},
		// The default profile is a per-machine setting; core is not.
		{"openspec", "init", "--tools", "opencode", "--profile", "core"},
	} {
		if out, err := o.ExecInDir(ctx, dir, nil, cmd[0], cmd[1:]...); err != nil {
			return fmt.Errorf("generate stock files: %s: %w\n%s", strings.Join(cmd, " "), err, textutil.TruncateOutput(out, 20))
		}
	}
	// Repos lint their scripts; ship them clean.
	return fixStockScripts(dir)
}

// prepareHeadless adds what the model run needs to staging: the
// instructions, the repo's model choice, and the one customized command
// that no tool generates.
func prepareHeadless(root *os.Root, dir string, prompt []byte) error {
	// OpenCode rewrites a config without $schema, which would show up as
	// an unexpected change.
	cfg := map[string]json.RawMessage{"$schema": json.RawMessage(`"https://opencode.ai/config.json"`)}
	raw, err := readIfExists(root, "opencode.json")
	if err != nil {
		return err
	}
	if raw != nil {
		var repoCfg map[string]json.RawMessage
		if err := json.Unmarshal(raw, &repoCfg); err != nil {
			return fmt.Errorf("parse opencode.json: %w", err)
		}
		for _, key := range []string{"model", "small_model", "provider", "enabled_providers", "disabled_providers"} {
			if v, ok := repoCfg[key]; ok {
				cfg[key] = v
			}
		}
	}
	encoded, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("encode staging opencode.json: %w", err)
	}
	writes := map[string][]byte{
		"opencode.json":                   encoded,
		mapAssetPath(customizationPrompt): prompt,
	}
	issues, err := readIfExists(root, taskstoissuesPath)
	if err != nil {
		return err
	}
	if issues != nil {
		writes[taskstoissuesPath] = issues
	}
	for path, data := range writes {
		dst := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fmt.Errorf("prepare staging: %w", err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return fmt.Errorf("prepare staging: %w", err)
		}
	}
	return nil
}

// openCodeOwnFiles are what OpenCode itself writes to .opencode/.
var openCodeOwnFiles = []string{
	".opencode/node_modules", ".opencode/package.json", ".opencode/package-lock.json",
	".opencode/bun.lock", ".opencode/bun.lockb", ".opencode/.gitignore",
}

// snapshotStaging reads every regular file under dir, keyed by slash
// path, except the ignored paths: git's, OpenCode's own, and the
// repair sidecar — design D3's ignore contract, so a sidecar written
// for a repair attempt never reaches edit detection, checks, or
// install. A symlink is an error: nothing we run should create one.
func snapshotStaging(dir string) (map[string]stagedFile, error) {
	files := map[string]stagedFile{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == ".git" || rel == repairSidecarPath || slices.Contains(openCodeOwnFiles, rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", rel)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[rel] = stagedFile{path: rel, data: data, mode: info.Mode().Perm()}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read staging directory: %w", err)
	}
	return files, nil
}

// checkStaged compares staging before and after the model run. stock is
// the content before our own additions.
func checkStaged(stock, before, after map[string]stagedFile) []string {
	var problems []string
	customized := map[string][]byte{}
	for path, got := range after {
		_, generated := stock[path]
		if path == taskstoissuesPath || (generated && isCustomizable(path)) {
			customized[path] = got.data
			if !generated {
				continue
			}
			if err := checkStockKept(stock[path].data, got.data); err != nil {
				problems = append(problems, fmt.Sprintf("%s: %v", path, err))
			}
			continue
		}
		if old, ok := before[path]; !ok || string(old.data) != string(got.data) {
			problems = append(problems, path+": changed, but is not a customized file")
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			problems = append(problems, path+": deleted")
		}
	}
	for _, p := range checkRules(customized) {
		problems = append(problems, p.String())
	}
	sort.Strings(problems)
	return problems
}

// hasEdits reports whether any file differs between two staging
// snapshots: added (only in after), removed (only in before), or
// changed (in both with a differing stagedFile — any of path, data,
// or mode; a mode-only change still counts as an edit).
//
// It is the retry dispatch (design D1, spec SC-FR-021): true means
// the model made edits, so the retry keeps the staging directory and
// repairs in place; false means the model wrote nothing, so the retry
// discards staging and restarts from fresh stock generation.
//
// Both snapshots come from snapshotStaging, which already skips the
// ignored paths (.git and openCodeOwnFiles) while building them, so
// hasEdits never needs an ignore list of its own. The repair
// sidecar's path joins that same ignore set (design D3), so writing
// it on a repair attempt never registers as an edit here.
func hasEdits(before, after map[string]stagedFile) bool {
	for path, got := range after {
		old, ok := before[path]
		if !ok || old.path != got.path || !bytes.Equal(old.data, got.data) || old.mode != got.mode {
			return true
		}
	}
	for path := range before {
		if _, ok := after[path]; !ok {
			return true
		}
	}
	return false
}

// logAttemptFailure writes the per-attempt progress lines for a model
// attempt whose checks failed (design D5, spec SC-FR-022): the
// attempt's first failed check, then, while attempts remain, the
// retry path the edit-vs-no-edits dispatch chose — "repairing in
// place with N problems" when the model made edits, "no edits —
// restarting with fresh staging" when it made none. These are the
// Observable Quality lines for `uf init` output: the operator sees
// which path fired without parsing the model's combined output.
//
// attempt is the 1-based number of the attempt that just failed.
// problems is the non-empty checkStaged failure list — the retry
// loop never calls this after a passing attempt — and the failure
// line names problems[0], the first problem in its sorted order.
//
// The retry announcement is suppressed on the final attempt (attempt
// == maxAttempts): no retry follows it, so none is announced — the
// exhaustion error names the outcome instead (spec SC-FR-023).
func (o *CustomizationOptions) logAttemptFailure(attempt int, problems []string, before, after map[string]stagedFile) {
	o.logf("attempt %d/%d failed: %s", attempt, maxAttempts, problems[0])
	if attempt >= maxAttempts {
		return
	}
	if hasEdits(before, after) {
		o.logf("repairing in place with %d problems", len(problems))
		return
	}
	o.logf("no edits — restarting with fresh staging")
}

// earlyStopDetail builds the note that leads the exhaustion error when
// the final failed attempt made no edits (design D5, spec SC-FR-022):
// the primary cause "model made no edits (likely stopped early)" — the
// exact string the spec names — with the detected `length` finish
// reason appended to that note as a suffix. The caller puts the note
// first, then the problems list and the combined-output tail. It
// returns "" when the attempt made edits: the error then keeps its
// check-failure exhaustion shape (spec SC-FR-023).
func earlyStopDetail(out []byte, problems []string, before, after map[string]stagedFile) string {
	if hasEdits(before, after) {
		return ""
	}
	detail := "model made no edits (likely stopped early)"
	if hasLengthFinishReason(out) {
		detail += " — finish reason: length"
	}
	return detail
}

// hasLengthFinishReason reports whether a model attempt's combined
// output carries a `length` finish reason: a case-sensitive scan for
// one of the two exact phrases "reason `length`" (the sequence "reason"
// followed by a backticked `length`) and "finish_reason: length"
// (design D5, spec SC-FR-022). The phrases match as exact substrings —
// no case folding, no fuzzy matching — so a bare occurrence of the
// word "length" (a path, prose) never triggers the suffix, and the
// absence of both phrases never suppresses the early-stop diagnostic.
func hasLengthFinishReason(out []byte) bool {
	return strings.Contains(string(out), "reason `length`") ||
		strings.Contains(string(out), "finish_reason: length")
}

// selectFiles picks the staged files to install and records the locked
// ones. Accepted files keep their content and their lock entry.
func selectFiles(root *os.Root, stock, after map[string]stagedFile, status *CustomizationStatus, lock *CustomizationLock) ([]stagedFile, error) {
	var files []stagedFile
	for _, path := range status.Accepted {
		lock.Files[path] = status.Lock.Files[path]
	}
	for path, f := range after {
		_, generated := stock[path]
		switch {
		case lock.Files[path].Accepted:
			continue
		case path == taskstoissuesPath,
			generated && (isCustomizable(path) || strings.HasPrefix(path, ".specify/scripts/")):
			lock.Files[path] = LockedFile{SHA256: sha256Hex(f.data)}
		case !generated, !strings.HasPrefix(path, ".specify/"), strings.HasPrefix(path, ".specify/memory/"):
			continue
		case strings.HasPrefix(path, ".specify/templates/"), path == ".specify/.gitignore":
			// Repos edit these, so only add the ones they lack.
			if _, err := root.Lstat(path); err == nil {
				continue
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, fmt.Errorf("stat %s: %w", path, err)
			}
		}
		files = append(files, f)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files, nil
}

// installFiles writes files in order. If one fails, it restores those
// already written.
func installFiles(root *os.Root, files []stagedFile) error {
	var undo []func() error
	for _, f := range files {
		restore, err := saveFile(root, f)
		if err != nil {
			return errors.Join(err, restoreFiles(undo))
		}
		undo = append(undo, restore)
		if err := installFile(root, f); err != nil {
			return errors.Join(err, restoreFiles(undo))
		}
	}
	return nil
}

func restoreFiles(undo []func() error) error {
	var errs []error
	for _, restore := range slices.Backward(undo) {
		if err := restore(); err != nil {
			errs = append(errs, fmt.Errorf("restore: %w", err))
		}
	}
	return errors.Join(errs...)
}

// saveFile returns a function that puts back what f is about to replace.
func saveFile(root *os.Root, f stagedFile) (func() error, error) {
	old, err := readIfExists(root, f.path)
	if err != nil {
		return nil, err
	}
	if old == nil {
		return func() error {
			if err := root.Remove(f.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}, nil
	}
	info, err := root.Stat(f.path)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", f.path, err)
	}
	return func() error {
		return installFile(root, stagedFile{path: f.path, data: old, mode: info.Mode().Perm()})
	}, nil
}

func installFile(root *os.Root, f stagedFile) error {
	if err := root.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return fmt.Errorf("create directory for %s: %w", f.path, err)
	}
	if err := root.WriteFile(f.path, f.data, f.mode); err != nil {
		return fmt.Errorf("write %s: %w", f.path, err)
	}
	// WriteFile keeps an existing file's mode; scripts need theirs.
	if err := root.Chmod(f.path, f.mode); err != nil {
		return fmt.Errorf("set mode of %s: %w", f.path, err)
	}
	return nil
}
