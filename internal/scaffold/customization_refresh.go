package scaffold

import (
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

	"github.com/unbound-force/unbound-force/internal/config"
	"github.com/unbound-force/unbound-force/internal/textutil"
)

// customizationTimeout bounds the model run, which took about nine
// minutes in the design trial.
const customizationTimeout = 30 * time.Minute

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
	defer func() { _ = os.RemoveAll(dir) }()

	if err := o.generateStock(ctx, dir); err != nil {
		return nil, err
	}
	stock, err := snapshotStaging(dir)
	if err != nil {
		return nil, err
	}
	if err := prepareHeadless(root, dir, prompt); err != nil {
		return nil, err
	}
	before, err := snapshotStaging(dir)
	if err != nil {
		return nil, err
	}

	o.logf("  applying customizations with OpenCode (takes several minutes)...")
	out, runErr := o.ExecInDir(ctx, dir, []string{headlessPermissions},
		"opencode", "run", "--pure", "--dir", dir, "--title", "uf init customizations", "--command", "uf.init")
	if runErr != nil {
		return nil, fmt.Errorf("customizations pending: opencode run failed: %w\n%s", runErr, textutil.TruncateOutput(out, 20))
	}
	after, err := snapshotStaging(dir)
	if err != nil {
		return nil, err
	}
	if problems := checkStaged(stock, before, after); len(problems) > 0 {
		return nil, fmt.Errorf("customizations pending: the result failed %d check(s):\n  %s\nThe last output was:\n%s",
			len(problems), strings.Join(problems, "\n  "), textutil.TruncateOutput(out, 20))
	}
	return &stageResult{stock: stock, after: after, instructionsSHA256: promptHash}, nil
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
// path, except git's and OpenCode's own. A symlink is an error: nothing
// we run should create one.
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
		if rel == ".git" || slices.Contains(openCodeOwnFiles, rel) {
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
