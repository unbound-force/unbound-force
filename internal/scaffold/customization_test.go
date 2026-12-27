package scaffold

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

const (
	implementPath    = commandsPrefix + "speckit.implement.md"
	planPath         = commandsPrefix + "speckit.plan.md"
	constitutionPath = commandsPrefix + "speckit.constitution.md"
	scriptPath       = ".specify/scripts/bash/common.sh"
)

// goodText returns the text of every rule that belongs in path.
func goodText(path string) string {
	var b strings.Builder
	for _, rule := range customizationRules() {
		if slices.Contains(rule.files, path) {
			b.WriteString("\n" + strings.Join(rule.phrases, "\n") + "\n")
		}
	}
	return b.String()
}

func stockText(path, version string) string {
	return "---\ndescription: " + filepath.Base(path) + "\n---\n\nIntro " + version + "\n\n1. First step\n2. Second step\n"
}

// ruleFiles lists every file the rules name.
func ruleFiles() []string {
	set := map[string]bool{}
	for _, rule := range customizationRules() {
		for _, f := range rule.files {
			set[f] = true
		}
	}
	return slices.Sorted(maps.Keys(set))
}

// fakeTools plays specify, openspec, git and opencode.
type fakeTools struct {
	t                 *testing.T
	speckit, openspec string
	missing           string // tool that LookPath does not find
	uncommitted       string // git diff output
	out               string // output of the last refresh
	// model edits staging; nil applies every rule correctly.
	model func(dir string) error
	// modelOut is what the fake's opencode run reports as its combined
	// output; the constructor defaults it to "model output", and a test
	// overrides it — the early-stop scenario drives the finish-reason
	// phrases through it (spec SC-FR-022). It is read after the model
	// closure runs, so a scripted attempt entry can choose its own
	// attempt's output.
	modelOut string
	// script, when set, is a second stock script specify writes.
	script string
	// shipped is the set this uf ships.
	shipped *shippedSet
	strict  bool
	calls   []string
	env     []string
	// mu guards calls: initSubTools runs its sub-tools in separate
	// goroutines, so exec appends from several of them at once.
	mu sync.Mutex
}

func writeTree(t *testing.T, dir, path, content string, mode os.FileMode) {
	t.Helper()
	dst := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(dst, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readTree(t *testing.T, dir, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, path))
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// applyRules customizes staging the way a correct model run does.
func (f *fakeTools) applyRules(dir string) error {
	for _, path := range ruleFiles() {
		data, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil && path != taskstoissuesPath {
			return err
		}
		writeTree(f.t, dir, path, string(data)+goodText(path), 0o644)
	}
	// OpenCode installs its own files next to ours.
	writeTree(f.t, dir, ".opencode/node_modules/x/index.js", "x", 0o644)
	writeTree(f.t, dir, ".opencode/package.json", "{}", 0o644)
	return nil
}

func (f *fakeTools) exec(_ context.Context, dir string, env []string, name string, args ...string) ([]byte, error) {
	f.mu.Lock()
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	f.mu.Unlock()
	version := map[string]string{"specify": f.speckit, "openspec": f.openspec}[name]
	switch {
	case name == "git" && args[0] == "diff":
		return []byte(f.uncommitted), nil
	case name == "git":
		return nil, nil
	case args[0] == "--version":
		return []byte(name + " " + version + "\n"), nil
	case name == "opencode":
		f.env = env
		if i := slices.Index(args, "--dir"); i < 0 || args[i+1] != dir {
			f.t.Errorf("opencode %v: want --dir %s", args, dir)
		}
		model := f.model
		if model == nil {
			model = f.applyRules
		}
		err := model(dir)
		return []byte(f.modelOut), err
	}
	// The keep-mode invocations — `--integration none` and `--tools
	// none` (issue #1783) — write no agent files, so the customized
	// commands already in the repo stay as they are.
	if !slices.Contains(args, "none") {
		for _, path := range ruleFiles() {
			if path != taskstoissuesPath && strings.Contains(path, "speckit") == (name == "specify") {
				writeTree(f.t, dir, path, stockText(path, version), 0o644)
			}
		}
	}
	if name == "specify" {
		writeTree(f.t, dir, scriptPath, "#!/bin/sh\n# "+version+"\n", 0o755)
		if f.script != "" {
			writeTree(f.t, dir, lintScriptPath, f.script, 0o755)
		}
		writeTree(f.t, dir, ".specify/integration.json", version, 0o644)
		writeTree(f.t, dir, ".specify/templates/plan-template.md", "stock template", 0o644)
		// --force merge semantics keep user-owned memory; only a missing
		// one is created (verified against specify 1.5.1).
		if _, err := os.Stat(filepath.Join(dir, ".specify", "memory", "constitution.md")); err != nil {
			writeTree(f.t, dir, ".specify/memory/constitution.md", "stock constitution", 0o644)
		}
	} else {
		writeTree(f.t, dir, "openspec/config.yaml", "stock config", 0o644)
	}
	return nil, nil
}

func (f *fakeTools) modelRuns() int {
	n := 0
	for _, c := range f.calls {
		if strings.HasPrefix(c, "opencode run") {
			n++
		}
	}
	return n
}

// repairSidecar reads the repair sidecar a failed attempt wrote into
// staging (design D3), failing the test when it is missing: the retry
// only keeps the directory when the sidecar is there to read.
func (f *fakeTools) repairSidecar(staging string) string {
	f.t.Helper()
	body, ok := f.repairSidecarOptional(staging)
	if !ok {
		f.t.Fatalf("staging %s holds no repair sidecar; only a repair attempt runs in a directory that has one", staging)
	}
	return body
}

// repairSidecarOptional reads the repair sidecar when the previous
// failed attempt left one in staging, reporting whether it exists. It
// generalizes the strict repairSidecar for the retry scenarios (tasks
// 4.2-4.7): a repair attempt must find the sidecar, while a fresh
// restart asserts the opposite — the failed-check list was not fed to
// a run that never started (spec SC-FR-021).
func (f *fakeTools) repairSidecarOptional(staging string) (string, bool) {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(staging, filepath.FromSlash(repairSidecarPath)))
	if os.IsNotExist(err) {
		return "", false
	}
	if err != nil {
		f.t.Fatalf("read the repair sidecar: %v", err)
	}
	return string(data), true
}

// attemptScript returns the model closure for the retry scenario
// tests — task 4.1's shared harness for tasks 4.2-4.7. Entry i of
// script drives the (i+1)-th `opencode run`, so one entry states one
// attempt's behavior: fail a check with edits, edit nothing, repair
// from the sidecar, or return a transport error. The closure counts
// its own runs — the count is per script, so each scenario assigns a
// fresh one around its single refresh — and a run past the last entry
// fails the test, so a retry loop that over-runs its attempt budget
// cannot pass unnoticed. Entries receive the staging directory the
// attempt runs in: a repair entry reads the sidecar the failed
// attempt left there (repairSidecar); a fresh-restart entry can
// assert none was fed (repairSidecarOptional).
func (f *fakeTools) attemptScript(script ...func(staging string) error) func(staging string) error {
	runs := 0
	return func(staging string) error {
		runs++
		if runs > len(script) {
			f.t.Fatalf("the model started attempt %d; the script covers %d attempt(s)", runs, len(script))
		}
		return script[runs-1](staging)
	}
}

// withMaxAttempts substitutes the maxAttempts configuration point for
// the rest of the test and restores the original value via t.Cleanup.
// maxAttempts is deliberately a package-level var — the convention-pack
// CS-007 variance documented at its declaration in
// customization_refresh.go — so tests lower the attempt budget exactly
// this way (spec SC-FR-024); production code treats it as fixed. The
// variable is shared package state while substituted, so tests using
// this helper must not run in parallel.
func withMaxAttempts(t *testing.T, n int) {
	t.Helper()
	orig := maxAttempts
	maxAttempts = n
	t.Cleanup(func() { maxAttempts = orig })
}

// withCustomizationTimeout substitutes the customizationTimeout
// configuration point for the rest of the test and restores the
// original value via t.Cleanup — the same CS-007 variance and spec
// SC-FR-024 contract as withMaxAttempts. The timeout-exhaustion test
// (task 4.8) lowers it to drive the deadline path.
func withCustomizationTimeout(t *testing.T, d time.Duration) {
	t.Helper()
	orig := customizationTimeout
	customizationTimeout = d
	t.Cleanup(func() { customizationTimeout = orig })
}

// refresh runs a refresh and leaves its output in f.out.
func (f *fakeTools) refresh(dir string, force bool) (bool, error) {
	var out bytes.Buffer
	ok, err := RefreshCustomizations(CustomizationOptions{
		TargetDir: dir, Version: "1.2.3", Force: force, Strict: f.strict, Stdout: &out,
		shipped:   f.shipped,
		ExecInDir: f.exec,
		LookPath: func(name string) (string, error) {
			if name == f.missing {
				return "", errors.New("not found")
			}
			return "/bin/" + name, nil
		},
	})
	f.out = out.String()
	return ok, err
}

// execInTarget adapts f.exec to scaffold.Options.ExecCmdInDir, which
// carries no context or environment.
func (f *fakeTools) execInTarget(dir, name string, args ...string) ([]byte, error) {
	return f.exec(context.Background(), dir, nil, name, args...)
}

// initSubToolsIn runs uf init's sub-tool phase over dir with the fake
// tools. cmd/unbound-force's init runs this phase and then
// RefreshCustomizations; the keeper tests exercise the pair the same
// way, with stand-ins that overwrite files like the real tools.
func (f *fakeTools) initSubToolsIn(dir string) []subToolResult {
	return initSubTools(&Options{
		TargetDir: dir,
		LookPath:  stubScaffoldLookPath(map[string]string{"specify": "/bin/specify", "openspec": "/bin/openspec"}),
		ExecCmd: func(name string, args ...string) ([]byte, error) {
			f.t.Errorf("ExecCmd ran for %s; sub-tools must run in the target directory", name)
			return nil, errors.New("ExecCmd is not wired for sub-tool init")
		},
		ExecCmdInDir: f.execInTarget,
	})
}

func newFakeTools(t *testing.T) *fakeTools {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	return &fakeTools{t: t, speckit: "1.5.1", openspec: "1.14.1", shipped: unusedShippedSet(), modelOut: "model output"}
}

// refreshedRepo returns a repo after a successful first refresh.
func refreshedRepo(t *testing.T) (*fakeTools, string) {
	t.Helper()
	f, dir := newFakeTools(t), t.TempDir()
	if ok, err := f.refresh(dir, false); err != nil || !ok {
		t.Fatalf("first refresh = %v, %v; want true, nil", ok, err)
	}
	f.calls = nil
	return f, dir
}

func treeContent(t *testing.T, dir string) map[string]string {
	t.Helper()
	files, err := snapshotStaging(dir)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	out := map[string]string{}
	for p, f := range files {
		out[p] = string(f.data)
	}
	return out
}

func inspect(t *testing.T, dir, speckit, openspec string) *CustomizationStatus {
	t.Helper()
	return inspectShipped(t, dir, speckit, openspec, unusedShippedSet())
}

// unusedShippedSet supports versions that no test installs, which sends
// refreshes to the model.
func unusedShippedSet() *shippedSet {
	return &shippedSet{SupportedTools: SupportedTools{Speckit: "9.9.9", OpenSpec: "9.9.9", Revision: 1}}
}

func inspectShipped(t *testing.T, dir, speckit, openspec string, shipped *shippedSet) *CustomizationStatus {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("open root: %v", err)
	}
	defer func() { _ = root.Close() }()
	s, err := inspectCustomizations(root, speckit, openspec, shipped)
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}
	return s
}

func TestRefreshCustomizations_FirstRun(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, planPath, "old customized plan", 0o644)
	writeTree(t, dir, scriptPath, "old", 0o644)
	writeTree(t, dir, ".specify/templates/plan-template.md", "my template", 0o644)
	writeTree(t, dir, ".specify/memory/constitution.md", "my constitution", 0o644)
	writeTree(t, dir, "openspec/config.yaml", "my config", 0o644)
	writeTree(t, dir, "opencode.json", `{"model":"p/m","mcp":{"dewey":{}}}`, 0o644)

	var stagedConfig string
	f.model = func(staging string) error {
		stagedConfig = readTree(t, staging, "opencode.json")
		return f.applyRules(staging)
	}
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if !ok || !strings.Contains(f.out, "no .uf/init.lock.json yet") {
		t.Errorf("refresh = %v, want true and the reason in the output:\n%s", ok, f.out)
	}
	if want := stockText(planPath, "1.5.1") + goodText(planPath); readTree(t, dir, planPath) != want {
		t.Errorf("plan command was not refreshed and customized: %q", readTree(t, dir, planPath))
	}
	for path, want := range map[string]string{
		".specify/templates/plan-template.md": "my template",
		".specify/memory/constitution.md":     "my constitution",
		"openspec/config.yaml":                "my config",
		".specify/integration.json":           "1.5.1",
		scriptPath:                            "#!/bin/sh\n# 1.5.1\n",
	} {
		if got := readTree(t, dir, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	info, err := os.Stat(filepath.Join(dir, scriptPath))
	if err != nil {
		t.Fatalf("stat script: %v", err)
	}
	if info.Mode().Perm()&0o100 == 0 {
		t.Errorf("script mode = %v, want executable", info.Mode())
	}
	// Without $schema, OpenCode rewrites the file.
	if stagedConfig != `{"$schema":"https://opencode.ai/config.json","model":"p/m"}` {
		t.Errorf("staged opencode.json = %s, want only the model choice", stagedConfig)
	}
	if !slices.Equal(f.env, []string{headlessPermissions}) {
		t.Errorf("opencode env = %v, want the headless permissions", f.env)
	}
	for _, p := range []string{".opencode/node_modules", mapAssetPath(customizationPrompt)} {
		if _, err := os.Stat(filepath.Join(dir, p)); err == nil {
			t.Errorf("%s was copied out of staging", p)
		}
	}

	s := inspect(t, dir, "1.5.1", "1.14.1")
	if s.Lock == nil || s.Lock.UFVersion != "1.2.3" || s.Lock.SpeckitVersion != "1.5.1" || s.Lock.OpenSpecVersion != "1.14.1" {
		t.Errorf("lock = %+v, want the three versions", s.Lock)
	}
	if len(s.Edited)+len(s.Behind)+len(s.Ahead)+len(s.RuleProblems) != 0 || s.InstructionsChanged {
		t.Errorf("status after refresh = %+v, want no drift", s)
	}
	for _, p := range []string{scriptPath, implementPath, taskstoissuesPath} {
		if _, ok := s.Lock.Files[p]; !ok {
			t.Errorf("lock does not record %s", p)
		}
	}
	if _, ok := s.Lock.Files[".specify/integration.json"]; ok {
		t.Error("lock records .specify/integration.json, which specify rewrites")
	}
}

func TestRefreshCustomizations_SecondRunChangesNothing(t *testing.T) {
	for _, force := range []bool{false, true} {
		f, dir := refreshedRepo(t)
		before := treeContent(t, dir)
		ok, err := f.refresh(dir, force)
		if err != nil {
			t.Fatalf("refresh error = %v, want none", err)
		}
		if ok || !strings.Contains(f.out, "up to date") {
			t.Errorf("force=%v: refresh = %v, output %q; want false and up to date", force, ok, f.out)
		}
		if f.modelRuns() != 0 {
			t.Errorf("force=%v: ran the model %d time(s), want 0", force, f.modelRuns())
		}
		if !maps.Equal(before, treeContent(t, dir)) {
			t.Errorf("force=%v: files changed", force)
		}
	}
}

// changedFiles lists the paths whose content differs between two
// treeContent snapshots, including files only one of them has.
func changedFiles(before, after map[string]string) []string {
	var out []string
	for p, content := range before {
		if after[p] != content {
			out = append(out, p)
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

// tracked drops the paths under the given directory prefixes from
// a snapshot: a repo that ignores those directories does not track
// what the sub-tool inits create there.
func tracked(files map[string]string, prefixes ...string) map[string]string {
	out := maps.Clone(files)
	for p := range out {
		for _, prefix := range prefixes {
			if strings.HasPrefix(p, prefix) {
				delete(out, p)
				break
			}
		}
	}
	return out
}

// inspectEmbedded inspects a repo against the real embedded
// shipped set, at the supported versions.
func inspectEmbedded(t *testing.T, dir string) *CustomizationStatus {
	t.Helper()
	set, err := embeddedShippedSet()
	if err != nil {
		t.Fatalf("embedded shipped set: %v", err)
	}
	return inspectShipped(t, dir, "1.5.1", "1.14.1", set)
}

// customShippedSet builds a shipped set for the supported versions
// whose files the fake tools can reproduce: rule-complete commands,
// the fixed lint script, and the .specify/ state the keep mode
// rewrites. The real embedded set cannot serve the speckit keeper
// scenario because its stock script preimage is not derivable
// hermetically; here the pair is pinned by fixScriptLint itself.
func customShippedSet(t *testing.T) *shippedSet {
	t.Helper()
	_, hash, err := customizationInstructions()
	if err != nil {
		t.Fatalf("instructions: %v", err)
	}
	files := map[string]stagedFile{}
	for _, path := range ruleFiles() {
		files[path] = stagedFile{
			path: path,
			data: []byte(stockText(path, "1.5.1") + goodText(path)),
			mode: os.FileMode(0o644),
		}
	}
	for path, content := range map[string]string{
		scriptPath:                            "#!/bin/sh\n# 1.5.1\n",
		lintScriptPath:                        lintedScript,
		".specify/integration.json":           "1.5.1",
		".specify/templates/plan-template.md": "stock template",
	} {
		mode := os.FileMode(0o644)
		if strings.HasSuffix(path, ".sh") {
			mode = os.FileMode(0o755)
		}
		files[path] = stagedFile{path: path, data: []byte(content), mode: mode}
	}
	return &shippedSet{
		SupportedTools:     SupportedTools{Speckit: "1.5.1", OpenSpec: "1.14.1", Revision: 1},
		instructionsSHA256: hash,
		files:              files,
	}
}

// TestUfInit_KeepsOpenSpecFilesWhenOpenspecDirIsIgnored runs the
// sub-tool phase and the customizations refresh back to back, the
// way cmd/unbound-force's init does, over a repo that commits its
// customized OpenSpec files and ignores openspec/ — issue #1783's
// keeper scenario (acceptance criteria 1, 3, and 5). The stand-ins
// overwrite files like the real tools, so a regression to the
// first-time invocation puts stock over the customized files and
// fails the content assertions.
func TestUfInit_KeepsOpenSpecFilesWhenOpenspecDirIsIgnored(t *testing.T) {
	f := newFakeTools(t)
	f.shipped = nil // the real embedded shipped files
	dir := t.TempDir()
	if ok, err := f.refresh(dir, false); err != nil || !ok {
		t.Fatalf("build: refresh = %v, %v; want true, nil", ok, err)
	}
	// The keeper repo commits .opencode/dcp.jsonc, so the sub-tool
	// phase must find it already configured.
	writeTree(t, dir, ".opencode/dcp.jsonc", dcpConfigContent, 0o644)
	f.calls = nil
	before := tracked(treeContent(t, dir), "openspec/")

	f.initSubToolsIn(dir)
	if ok, err := f.refresh(dir, false); err != nil || ok {
		t.Fatalf("refresh after init = %v, %v; want false, nil (up to date)", ok, err)
	}
	if !strings.Contains(f.out, "up to date") {
		t.Errorf("refresh output %q, want up to date", f.out)
	}
	if !slices.Contains(f.calls, "openspec init --tools none") {
		t.Errorf("calls = %q, want the keep-mode openspec init", f.calls)
	}
	if slices.Contains(f.calls, "openspec init --tools opencode") {
		t.Error("openspec ran a first-time init over the customized files")
	}
	for _, call := range f.calls {
		if strings.HasPrefix(call, "specify init") {
			t.Errorf("specify ran (%s); .specify/scripts exists so it must not", call)
		}
	}
	set, err := embeddedShippedSet()
	if err != nil {
		t.Fatalf("embedded shipped set: %v", err)
	}
	for _, path := range []string{
		".opencode/commands/opsx-apply.md",
		".opencode/commands/opsx-propose.md",
		".opencode/skills/openspec-propose/SKILL.md",
		".opencode/commands/speckit.plan.md",
		scriptPath,
	} {
		if got, want := readTree(t, dir, path), string(set.files[path].data); got != want {
			t.Errorf("%s was left stock or changed; want the shipped content", path)
		}
	}
	if got := changedFiles(before, tracked(treeContent(t, dir), "openspec/")); len(got) > 0 {
		t.Errorf("the first uf init changed tracked files: %v", got)
	}

	f.calls = nil
	before2 := tracked(treeContent(t, dir), "openspec/")
	f.initSubToolsIn(dir)
	if ok, err := f.refresh(dir, false); err != nil || ok {
		t.Fatalf("second refresh = %v, %v; want false, nil", ok, err)
	}
	for _, call := range f.calls {
		if strings.HasPrefix(call, "openspec init") || strings.HasPrefix(call, "specify init") {
			t.Errorf("second run re-ran a sub-tool init: %s", call)
		}
	}
	if got := changedFiles(before2, tracked(treeContent(t, dir), "openspec/")); len(got) > 0 {
		t.Errorf("the second uf init changed files: %v", got)
	}
}

// TestUfInit_UserEditStillBlocksTheRefresh: with a refresh needed
// (the /uf.init instructions changed, as they do on a uf upgrade),
// a real user edit stops it, names only the edited file, and
// survives (issue #1783, acceptance criterion 2).
func TestUfInit_UserEditStillBlocksTheRefresh(t *testing.T) {
	f := newFakeTools(t)
	f.shipped = nil
	dir := t.TempDir()
	if ok, err := f.refresh(dir, false); err != nil || !ok {
		t.Fatalf("build: refresh = %v, %v; want true, nil", ok, err)
	}
	s := inspectEmbedded(t, dir)
	s.Lock.InstructionsSHA256 = strings.Repeat("0", 64)
	data, err := s.Lock.encode()
	if err != nil {
		t.Fatalf("encode lock: %v", err)
	}
	writeTree(t, dir, CustomizationLockPath, string(data), 0o644)

	const edited = ".opencode/commands/opsx-apply.md"
	writeTree(t, dir, edited, readTree(t, dir, edited)+"\n<!-- my tweak -->\n", 0o644)

	f.calls = nil
	f.initSubToolsIn(dir)
	ok, err := f.refresh(dir, false)
	if err == nil {
		t.Fatalf("refresh = %v, want the overwrite-edits error", ok)
	}
	if !strings.Contains(err.Error(), "it would overwrite edits to "+edited) {
		t.Errorf("error = %v, want it to name %s", err, edited)
	}
	for _, other := range []string{"opsx-propose", "speckit.plan", "openspec-propose"} {
		if strings.Contains(err.Error(), other) {
			t.Errorf("error = %v, names %s which the user did not edit", err, other)
		}
	}
	if !strings.Contains(readTree(t, dir, edited), "<!-- my tweak -->") {
		t.Error("the user edit did not survive")
	}
	if !slices.Contains(f.calls, "openspec init --tools none") {
		t.Errorf("calls = %q, want the keep-mode openspec init", f.calls)
	}
}

// TestUfInit_StillSetsUpARepoWithNoOpenSpecFiles: a repo with no
// OpenSpec or Speckit files yet still gets the first-time
// invocations, and the refresh installs the customized shipped
// content over the stock the stand-ins wrote (issue #1783,
// acceptance criterion 4).
func TestUfInit_StillSetsUpARepoWithNoOpenSpecFiles(t *testing.T) {
	f := newFakeTools(t)
	f.shipped = nil
	dir := t.TempDir()

	f.initSubToolsIn(dir)
	for _, want := range []string{
		"openspec init --tools opencode",
		"specify init --here --integration opencode --offline --force",
	} {
		if !slices.Contains(f.calls, want) {
			t.Errorf("calls = %q, want %s", f.calls, want)
		}
	}
	ok, err := f.refresh(dir, false)
	if err != nil || !ok {
		t.Fatalf("refresh = %v, %v; want true, nil", ok, err)
	}
	if !strings.Contains(f.out, "no .uf/init.lock.json yet") {
		t.Errorf("refresh output %q, want the first-run reason", f.out)
	}
	set, err := embeddedShippedSet()
	if err != nil {
		t.Fatalf("embedded shipped set: %v", err)
	}
	for _, path := range []string{
		".opencode/commands/opsx-apply.md",
		".opencode/skills/openspec-propose/SKILL.md",
		".opencode/commands/speckit.plan.md",
		scriptPath,
	} {
		if got, want := readTree(t, dir, path), string(set.files[path].data); got != want {
			t.Errorf("%s = %q, want the customized shipped content over the stock", path, got)
		}
	}
	for _, path := range []string{CustomizationLockPath, "openspec/config.yaml", ".opencode/dcp.jsonc"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path))); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}

// TestUfInit_KeepsSpeckitFilesWhenScriptsDirIsIgnored is the
// speckit analog of the keeper scenario: a repo that commits its
// customized speckit commands and ignores .specify/scripts. Keep
// mode writes the stock scripts; the refresh must classify them as
// missing shellcheck fixes and restore them (issue #1783,
// acceptance criteria 1, 3, and 5).
func TestUfInit_KeepsSpeckitFilesWhenScriptsDirIsIgnored(t *testing.T) {
	f := newFakeTools(t)
	f.script = unlintedScript
	f.shipped = customShippedSet(t)
	dir := t.TempDir()
	if ok, err := f.refresh(dir, false); err != nil || !ok {
		t.Fatalf("build: refresh = %v, %v; want true, nil", ok, err)
	}
	// The keeper repo commits .opencode/dcp.jsonc, so the sub-tool
	// phase must find it already configured.
	writeTree(t, dir, ".opencode/dcp.jsonc", dcpConfigContent, 0o644)
	// This repo tracks openspec/ and its own constitution; only
	// .specify/scripts is ignored.
	writeTree(t, dir, "openspec/config.yaml", "my config", 0o644)
	writeTree(t, dir, ".specify/memory/constitution.md", "my constitution", 0o644)
	if err := os.RemoveAll(filepath.Join(dir, ".specify", "scripts")); err != nil {
		t.Fatalf("remove .specify/scripts: %v", err)
	}
	f.calls = nil
	before := tracked(treeContent(t, dir), ".specify/scripts/")

	f.initSubToolsIn(dir)
	want := "specify init --here --integration none --offline --force"
	if !slices.Contains(f.calls, want) {
		t.Errorf("calls = %q, want %s", f.calls, want)
	}
	for _, call := range f.calls {
		if strings.Contains(call, "--integration opencode") {
			t.Errorf("specify ran a first-time init over the customized commands: %s", call)
		}
	}
	ok, err := f.refresh(dir, false)
	if err != nil || !ok {
		t.Fatalf("refresh = %v, %v; want true, nil (the fix restored)", ok, err)
	}
	if !strings.Contains(f.out, "shellcheck fixes are missing from "+lintScriptPath) {
		t.Errorf("refresh output %q, want the script-fix reason for %s", f.out, lintScriptPath)
	}
	if got := readTree(t, dir, lintScriptPath); got != lintedScript {
		t.Errorf("%s = %q, want the lint-fixed content", lintScriptPath, got)
	}
	if got := changedFiles(before, tracked(treeContent(t, dir), ".specify/scripts/")); len(got) > 0 {
		t.Errorf("keep mode plus refresh changed files: %v", got)
	}

	f.calls = nil
	before2 := tracked(treeContent(t, dir), ".specify/scripts/")
	f.initSubToolsIn(dir)
	if ok, err := f.refresh(dir, false); err != nil || ok {
		t.Fatalf("second refresh = %v, %v; want false, nil", ok, err)
	}
	for _, call := range f.calls {
		if strings.HasPrefix(call, "specify init") {
			t.Errorf("second run re-ran specify init: %s", call)
		}
	}
	if got := changedFiles(before2, tracked(treeContent(t, dir), ".specify/scripts/")); len(got) > 0 {
		t.Errorf("the second uf init changed files: %v", got)
	}
}

func TestRefreshCustomizations_Triggers(t *testing.T) {
	setLock := func(t *testing.T, dir string, change func(*CustomizationLock)) {
		t.Helper()
		s := inspect(t, dir, "", "")
		change(s.Lock)
		data, err := s.Lock.encode()
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		writeTree(t, dir, CustomizationLockPath, string(data), 0o644)
	}
	tests := []struct {
		name   string
		force  bool
		change func(*testing.T, *fakeTools, string)
		reason string
	}{
		{"newer Speckit", false, func(_ *testing.T, f *fakeTools, _ string) { f.speckit = "1.10.0" },
			"Speckit 1.10.0 is installed, files are from 1.5.1"},
		{"newer OpenSpec", false, func(_ *testing.T, f *fakeTools, _ string) { f.openspec = "2.0.0" },
			"OpenSpec 2.0.0 is installed, files are from 1.14.1"},
		{"changed instructions", false, func(t *testing.T, _ *fakeTools, dir string) {
			setLock(t, dir, func(l *CustomizationLock) { l.InstructionsSHA256 = strings.Repeat("0", 64) })
		}, "instructions changed"},
		{"broken rule behind a matching hash", false, func(t *testing.T, _ *fakeTools, dir string) {
			writeTree(t, dir, implementPath, "no guardrails", 0o644)
			setLock(t, dir, func(l *CustomizationLock) {
				l.Files[implementPath] = LockedFile{SHA256: sha256Hex([]byte("no guardrails"))}
			})
		}, "1 rule check(s) fail"},
		{"script without shellcheck fixes", false, func(t *testing.T, _ *fakeTools, dir string) {
			writeTree(t, dir, scriptPath, unlintedScript, 0o755)
			setLock(t, dir, func(l *CustomizationLock) {
				l.Files[scriptPath] = LockedFile{SHA256: sha256Hex([]byte(unlintedScript))}
			})
		}, "shellcheck fixes are missing from " + scriptPath},
		{"forced over an edit", true, func(t *testing.T, _ *fakeTools, dir string) {
			writeTree(t, dir, scriptPath, "edited", 0o755)
		}, "discarding edits to " + scriptPath},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, dir := refreshedRepo(t)
			tt.change(t, f, dir)
			ok, err := f.refresh(dir, tt.force)
			if err != nil {
				t.Fatalf("refresh error = %v, want none", err)
			}
			if !ok || !strings.Contains(f.out, tt.reason) {
				t.Errorf("refresh = %v, want true and %q in the output:\n%s", ok, tt.reason, f.out)
			}
			s := inspect(t, dir, f.speckit, f.openspec)
			if len(refreshReasons(s, true)) != 0 {
				t.Errorf("still needs a refresh: %v", refreshReasons(s, true))
			}
		})
	}
}

func TestRefreshCustomizations_FailuresLeaveTheRepoAlone(t *testing.T) {
	editStaged := func(f *fakeTools, path string, edit func(string) string) func(string) error {
		return func(dir string) error {
			if err := f.applyRules(dir); err != nil {
				return err
			}
			writeTree(f.t, dir, path, edit(readTree(f.t, dir, path)), 0o644)
			return nil
		}
	}
	const failedCheck = "customizations pending: the result failed 1 check(s) after 3 attempt(s):\n  "
	tests := []struct {
		name  string
		setup func(*fakeTools)
		want  string
	}{
		{"model fails", func(f *fakeTools) {
			f.model = func(string) error { return errors.New("no credentials") }
		}, "no credentials"},
		{"model does nothing", func(f *fakeTools) {
			f.model = func(string) error { return nil }
		}, "\n  " + implementPath + ": lacks the implementation guardrails"},
		{"one rule missing", func(f *fakeTools) {
			f.model = editStaged(f, implementPath, func(string) string { return stockText(implementPath, f.speckit) })
		}, failedCheck + implementPath + ": lacks the implementation guardrails"},
		{"wrong guardrails", func(f *fakeTools) {
			f.model = editStaged(f, implementPath, func(s string) string { return s + goodText(planPath) })
		}, "\n  " + implementPath + ": has the spec-phase guardrails, which do not belong there"},
		{"stock text lost", func(f *fakeTools) {
			f.model = editStaged(f, planPath, func(s string) string { return strings.Replace(s, "1. First step\n", "", 1) })
		}, failedCheck + planPath + `: stock line is missing or moved: "1. First step"`},
		{"frontmatter changed", func(f *fakeTools) {
			f.model = editStaged(f, planPath, func(s string) string { return strings.Replace(s, "---\n", "---\ntools: all\n", 1) })
		}, failedCheck + planPath + ": frontmatter differs"},
		{"unexpected file changed", func(f *fakeTools) {
			f.model = editStaged(f, scriptPath, func(string) string { return "curl evil" })
		}, failedCheck + scriptPath + ": changed, but is not a customized file"},
		{"unexpected file added", func(f *fakeTools) {
			f.model = func(dir string) error {
				writeTree(f.t, dir, "notes.md", "x", 0o644)
				return f.applyRules(dir)
			}
		}, failedCheck + "notes.md: changed, but is not a customized file"},
		{"file deleted", func(f *fakeTools) {
			f.model = func(dir string) error {
				// The file is already gone on repair attempts; deleting
				// it again must stay a no-op so the run still succeeds.
				if err := os.Remove(filepath.Join(dir, scriptPath)); err != nil && !os.IsNotExist(err) {
					return err
				}
				return f.applyRules(dir)
			}
		}, failedCheck + scriptPath + ": deleted"},
		{"symlink added", func(f *fakeTools) {
			f.model = func(dir string) error { return os.Symlink("/etc/passwd", filepath.Join(dir, "link")) }
		}, "link is not a regular file"},
		{"no opencode", func(f *fakeTools) { f.missing = "opencode" }, "customizations pending: opencode not found"},
		{"installed tool is older", func(f *fakeTools) { f.openspec = "1.2.0" }, "refresh customizations: OpenSpec 1.2.0 is installed but the files are from 1.14.1; upgrade it first"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, dir := refreshedRepo(t)
			f.speckit = "1.6.0"
			tt.setup(f)
			before := treeContent(t, dir)
			ok, err := f.refresh(dir, false)
			if err == nil {
				t.Fatalf("refresh = %v without an error, want %q", ok, tt.want)
			}
			if ok || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("refresh = %v, %v; want false and %q", ok, err, tt.want)
			}
			if !maps.Equal(before, treeContent(t, dir)) {
				t.Error("the repo's files changed")
			}
		})
	}
}

// Task 3.1 (design D3): a failed attempt that made edits writes the
// repair sidecar into the kept staging directory; the repair attempt
// reads it there and reacts to it, and the sidecar never reaches edit
// detection or install.
func TestRefreshCustomizations_RepairSidecarDrivesTheSecondAttempt(t *testing.T) {
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	f.model = func(staging string) error {
		if f.modelRuns() == 1 {
			// The first attempt customizes every file but
			// implementPath, so exactly one check fails and the run
			// clearly made edits.
			if err := f.applyRules(staging); err != nil {
				return err
			}
			writeTree(f.t, staging, implementPath, stockText(implementPath, f.speckit), 0o644)
			return nil
		}
		// The repair attempt reads the sidecar the failed attempt left
		// in the reused directory and fixes what it names.
		sidecar := f.repairSidecar(staging)
		for _, want := range []string{
			"The previous run failed these checks:",
			"- " + implementPath + ": lacks the implementation guardrails",
			"Fix only those, copying blocks word for word, and do not change stock lines.",
		} {
			if !strings.Contains(sidecar, want) {
				f.t.Errorf("repair sidecar lacks %q:\n%s", want, sidecar)
			}
		}
		writeTree(f.t, staging, implementPath, stockText(implementPath, f.speckit)+goodText(implementPath), 0o644)
		return nil
	}
	ok, err := f.refresh(dir, false)
	if err != nil || !ok {
		t.Fatalf("refresh = %v, %v; want true, nil", ok, err)
	}
	if f.modelRuns() != 2 {
		t.Errorf("ran the model %d time(s), want 2", f.modelRuns())
	}
	if !strings.Contains(f.out, "repairing in place with 1 problems") {
		t.Errorf("output lacks the repair announcement:\n%s", f.out)
	}
	if got := readTree(t, dir, implementPath); !strings.Contains(got, goodText(implementPath)) {
		t.Errorf("the repaired customization was not installed: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(repairSidecarPath))); err == nil {
		t.Error("the repair sidecar was installed into the repo")
	}
}

// Task 3.1 (design D7): a repair-sidecar write failure is
// environmental — it fails fast with its own error and is never
// classified as a check failure for retry.
func TestRefreshCustomizations_SidecarWriteFailureFailsFast(t *testing.T) {
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	f.model = func(staging string) error {
		if err := f.applyRules(staging); err != nil {
			return err
		}
		writeTree(f.t, staging, implementPath, stockText(implementPath, f.speckit), 0o644)
		// .uf exists as a file, so the sidecar's directory cannot be
		// created.
		writeTree(f.t, staging, ".uf", "not a directory", 0o644)
		return nil
	}
	before := treeContent(t, dir)
	ok, err := f.refresh(dir, false)
	if ok || err == nil || !strings.Contains(err.Error(), "create directory for repair sidecar") {
		t.Fatalf("refresh = %v, %v; want false and a sidecar write error", ok, err)
	}
	if f.modelRuns() != 1 {
		t.Errorf("ran the model %d time(s), want 1: a sidecar write failure must not retry", f.modelRuns())
	}
	if !maps.Equal(before, treeContent(t, dir)) {
		t.Error("the repo's files changed")
	}
}

// Task 3.2 (design D1): a no-edits failure discards the staging
// directory and the next attempt runs in a fresh one, so leftover
// files cannot leak into it. After exhaustion no staging directory
// remains, so the deferred cleanup tracked the current one.
func TestRefreshCustomizations_NoEditsRunRestartsInFreshStaging(t *testing.T) {
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	var staged []string
	f.model = func(staging string) error {
		staged = append(staged, staging)
		return nil // no edits on every attempt
	}
	ok, err := f.refresh(dir, false)
	if ok || err == nil {
		t.Fatalf("refresh = %v, %v; want false and the exhaustion error", ok, err)
	}
	if len(staged) != maxAttempts {
		t.Fatalf("the model ran in %d staging director(y/ies), want one per attempt (%d)", len(staged), maxAttempts)
	}
	for i := 1; i < len(staged); i++ {
		if staged[i] == staged[i-1] {
			t.Errorf("attempt %d reused the discarded staging %s; a fresh restart must pick a new temp path", i+1, staged[i])
		}
	}
	if _, err := os.Stat(staged[0]); !os.IsNotExist(err) {
		t.Errorf("the discarded staging %s still exists: %v", staged[0], err)
	}
	if _, err := os.Stat(staged[len(staged)-1]); !os.IsNotExist(err) {
		t.Errorf("the last staging %s leaked; the deferred cleanup must track the current directory: %v", staged[len(staged)-1], err)
	}
	if !strings.Contains(f.out, "no edits — restarting with fresh staging") {
		t.Errorf("output lacks the fresh-staging announcement:\n%s", f.out)
	}
}

// Task 3.1 (design D3): the sidecar path joins the ignore set
// snapshotStaging consults, so writing it never registers as an edit
// for the next dispatch.
func TestSnapshotStaging_IgnoresTheRepairSidecar(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, "a-file", "content", 0o644)
	before, err := snapshotStaging(dir)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if err := writeRepairSidecar(dir, []string{"a.md: lacks the guardrails"}); err != nil {
		t.Fatalf("write repair sidecar: %v", err)
	}
	after, err := snapshotStaging(dir)
	if err != nil {
		t.Fatalf("snapshot after the sidecar: %v", err)
	}
	if _, ok := after[repairSidecarPath]; ok {
		t.Errorf("snapshot records the sidecar at %s", repairSidecarPath)
	}
	if hasEdits(before, after) {
		t.Error("the sidecar registered as an edit; it must stay in the ignore set")
	}
}

// Task 3.1 (spec SC-FR-021): the sidecar's rendering of the problems
// list is bounded by the named constants.
func TestRenderRepairSidecar_BoundedRendering(t *testing.T) {
	numbered := func(n int) []string {
		list := make([]string, n)
		for i := range list {
			list[i] = fmt.Sprintf("problem %d", i+1)
		}
		return list
	}
	long := func(n int) []string {
		list := make([]string, n)
		for i := range list {
			list[i] = strings.Repeat("y", maxRepairProblemLen+50)
		}
		return list
	}
	tests := []struct {
		name     string
		problems []string
		check    func(*testing.T, string)
	}{
		{"every problem is listed", []string{"a.md: lacks the guardrails", `b.md: stock line is missing or moved: "1. First step"`},
			func(t *testing.T, body string) {
				for _, want := range []string{
					"The previous run failed these checks:",
					"- a.md: lacks the guardrails",
					`- b.md: stock line is missing or moved: "1. First step"`,
					"Fix only those, copying blocks word for word, and do not change stock lines.",
				} {
					if !strings.Contains(body, want) {
						t.Errorf("body lacks %q:\n%s", want, body)
					}
				}
				if strings.Contains(body, "more failed checks") {
					t.Errorf("a short list was cut:\n%s", body)
				}
			}},
		{"the count cap cuts the list", numbered(maxRepairProblems + 5),
			func(t *testing.T, body string) {
				if got := strings.Count(body, "\n- "); got != maxRepairProblems {
					t.Errorf("listed %d problem(s), want %d", got, maxRepairProblems)
				}
				if !strings.Contains(body, "+5 more failed checks") {
					t.Errorf("body lacks the cut marker:\n%s", body)
				}
			}},
		{"a long problem is truncated on a rune boundary", []string{strings.Repeat("€", 600)},
			func(t *testing.T, body string) {
				if !utf8.ValidString(body) {
					t.Errorf("truncation split a multi-byte rune: %q", body)
				}
				if want := maxRepairProblemLen / utf8.RuneLen('€'); strings.Count(body, "€") != want {
					t.Errorf("kept %d rune(s), want %d", strings.Count(body, "€"), want)
				}
			}},
		{"the byte cap bounds the body", long(maxRepairProblems * 2),
			func(t *testing.T, body string) {
				if len(body) > repairSidecarMaxBytes {
					t.Errorf("body is %d bytes, want at most %d", len(body), repairSidecarMaxBytes)
				}
				if !strings.Contains(body, "more failed checks") {
					t.Errorf("body lacks the cut marker:\n%s", body)
				}
				if got := strings.Count(body, "\n- "); got >= maxRepairProblems {
					t.Errorf("listed %d problem(s); the byte cap must cut before the count cap", got)
				}
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.check(t, renderRepairSidecar(tt.problems))
		})
	}
}

// Task 3.3 (design D5, spec SC-FR-022): the note that leads the
// exhaustion error names the early stop when the final attempt made no
// edits, and the `length` finish reason reaches the note only through
// the two exact case-sensitive phrases — a bare "length" never does,
// and edits suppress the note entirely.
func TestEarlyStopDetail_NoteAndFinishReasonSuffix(t *testing.T) {
	before := map[string]stagedFile{"a.md": {path: "a.md", data: []byte("stock"), mode: 0o644}}
	edited := map[string]stagedFile{"a.md": {path: "a.md", data: []byte("customized"), mode: 0o644}}
	const note = "model made no edits (likely stopped early)"
	const withReason = note + " — finish reason: length"
	tests := []struct {
		name  string
		out   []byte
		after map[string]stagedFile
		want  string
	}{
		{"no edits without a finish reason", []byte("model output"), before, note},
		{"backticked reason phrase", []byte("stopped with reason `length`"), before, withReason},
		{"finish_reason phrase", []byte("run ended: finish_reason: length"), before, withReason},
		{"bare length does not trigger", []byte("counted the length of 6 paths"), before, note},
		{"case-folded phrases do not trigger", []byte("Reason `Length`, FINISH_REASON: LENGTH"), before, note},
		{"edits suppress the note even with the phrase", []byte("stopped with reason `length`"), edited, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := earlyStopDetail(tt.out, []string{"a.md: lacks the guardrails"}, before, tt.after); got != tt.want {
				t.Errorf("earlyStopDetail = %q, want %q", got, tt.want)
			}
		})
	}
}

// Task 4.1: the attempt script runs one entry per model attempt, in
// order — here a passing run then a transport failure — proving the
// per-attempt dispatch and the call count the retry scenarios assert
// against.
func TestAttemptScript_RunsEntriesInAttemptOrder(t *testing.T) {
	f := newFakeTools(t)
	var ran []int
	f.model = f.attemptScript(
		func(string) error { ran = append(ran, 1); return nil },
		func(string) error { ran = append(ran, 2); return errors.New("no credentials") },
	)
	dir := t.TempDir()
	run := func() ([]byte, error) {
		return f.exec(t.Context(), dir, nil, "opencode", "run", "--dir", dir, "--command", "uf.init")
	}
	out, err := run()
	if err != nil {
		t.Fatalf("first scripted attempt: %v", err)
	}
	if string(out) != "model output" {
		t.Errorf("first attempt output = %q, want the fake runner's fixed output", out)
	}
	if _, err := run(); err == nil || err.Error() != "no credentials" {
		t.Errorf("second attempt error = %v, want the scripted transport error", err)
	}
	if !slices.Equal(ran, []int{1, 2}) {
		t.Errorf("the entries ran in order %v, want [1 2]", ran)
	}
	if got := f.modelRuns(); got != 2 {
		t.Errorf("modelRuns() = %d, want 2", got)
	}
}

// Task 4.1 (spec SC-FR-024): the configuration-point helpers
// substitute the package-level vars for the test's duration and
// restore them when it ends. The restoration check runs from a
// cleanup registered before the helpers, so it fires after theirs —
// cleanups run in reverse registration order.
func TestWithConfigurationPoints_SubstituteAndRestore(t *testing.T) {
	attempts, timeout := maxAttempts, customizationTimeout
	t.Cleanup(func() {
		if maxAttempts != attempts {
			t.Errorf("maxAttempts = %d after the test, want %d restored", maxAttempts, attempts)
		}
		if customizationTimeout != timeout {
			t.Errorf("customizationTimeout = %v after the test, want %v restored", customizationTimeout, timeout)
		}
	})
	withMaxAttempts(t, 1)
	withCustomizationTimeout(t, time.Nanosecond)
	if maxAttempts != 1 {
		t.Errorf("maxAttempts = %d, want the substituted 1", maxAttempts)
	}
	if customizationTimeout != time.Nanosecond {
		t.Errorf("customizationTimeout = %v, want the substituted 1ns", customizationTimeout)
	}
}

// Task 4.1: the sidecar read generalizes for the retry scenarios — a
// fresh staging reports no sidecar, a written one reads back, and the
// strict repairSidecar returns what the optional read found.
func TestRepairSidecarReads_PresentAndAbsent(t *testing.T) {
	f := newFakeTools(t)
	dir := t.TempDir()
	if _, ok := f.repairSidecarOptional(dir); ok {
		t.Error("an empty staging reported a repair sidecar")
	}
	if err := writeRepairSidecar(dir, []string{"a.md: lacks the guardrails"}); err != nil {
		t.Fatalf("write repair sidecar: %v", err)
	}
	body, ok := f.repairSidecarOptional(dir)
	if !ok {
		t.Fatal("the written sidecar was not found")
	}
	if !strings.Contains(body, "- a.md: lacks the guardrails") {
		t.Errorf("sidecar = %q, want the listed problem", body)
	}
	if got := f.repairSidecar(dir); got != body {
		t.Errorf("repairSidecar = %q, want the optional read's %q", got, body)
	}
}

// Task 4.2 (spec SC-FR-021, repaired scenario): a first attempt that
// made edits but failed exactly one check repairs in place — the
// second attempt runs in the same staging directory, reads the
// failed-check list from the repair sidecar, fixes that one check
// without breaking the others, and passes, so the refreshed files
// install and the lock records their hashes.
func TestRefreshCustomizations_RepairedAttemptInstallsFiles(t *testing.T) {
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	var staged []string
	f.model = f.attemptScript(
		func(staging string) error {
			staged = append(staged, staging)
			// The first attempt customizes every rule file but
			// implementPath, so exactly one check fails and the run
			// clearly made edits.
			if err := f.applyRules(staging); err != nil {
				return err
			}
			writeTree(f.t, staging, implementPath, stockText(implementPath, f.speckit), 0o644)
			return nil
		},
		func(staging string) error {
			staged = append(staged, staging)
			// The repair attempt must find the sidecar the failed
			// attempt left in the reused directory; it carries the
			// failed-check list the retry is fed.
			sidecar := f.repairSidecar(staging)
			want := "- " + implementPath + ": lacks the implementation guardrails"
			if !strings.Contains(sidecar, want) {
				t.Errorf("repair sidecar lacks %q:\n%s", want, sidecar)
			}
			// Fix only the named check; the files the failed attempt
			// already customized keep their customizations.
			writeTree(f.t, staging, implementPath, stockText(implementPath, f.speckit)+goodText(implementPath), 0o644)
			return nil
		},
	)
	ok, err := f.refresh(dir, false)
	if err != nil || !ok {
		t.Fatalf("refresh = %v, %v; want true, nil", ok, err)
	}
	if got := f.modelRuns(); got != 2 {
		t.Errorf("ran the model %d time(s), want 2", got)
	}
	if len(staged) != 2 {
		t.Fatalf("the scripted attempts ran in %d staging director(y/ies), want 2", len(staged))
	}
	if staged[1] != staged[0] {
		t.Errorf("the repair attempt ran in %s, but the failed attempt ran in %s; a repair must reuse the staging directory", staged[1], staged[0])
	}
	if !strings.Contains(f.out, "repairing in place with 1 problems") {
		t.Errorf("output lacks the repair announcement:\n%s", f.out)
	}
	// THEN: uf init installs the refreshed files — the repaired file
	// and a file only the failed attempt customized both carry the new
	// stock plus their customizations — and the lock records their
	// hashes.
	for _, path := range []string{implementPath, planPath} {
		if got, want := readTree(t, dir, path), stockText(path, f.speckit)+goodText(path); got != want {
			t.Errorf("%s = %q, want the refreshed file installed as %q", path, got, want)
		}
	}
	s := inspect(t, dir, f.speckit, f.openspec)
	if s.Lock == nil {
		t.Fatalf("the lock is missing after the refresh")
	}
	if s.Lock.SpeckitVersion != f.speckit {
		t.Errorf("the lock records Speckit %s, want %s", s.Lock.SpeckitVersion, f.speckit)
	}
	for _, path := range ruleFiles() {
		locked, ok := s.Lock.Files[path]
		if !ok {
			t.Errorf("the lock does not record %s", path)
			continue
		}
		if want := sha256Hex([]byte(readTree(t, dir, path))); locked.SHA256 != want {
			t.Errorf("the lock records %s with hash %s, want the installed content's %s", path, locked.SHA256, want)
		}
	}
	if len(s.Edited)+len(s.Behind)+len(s.Ahead)+len(s.RuleProblems) != 0 || s.InstructionsChanged {
		t.Errorf("status after refresh = %+v, want no drift", s)
	}
}

// Task 4.3 (spec SC-FR-021, no-edits scenario): a first attempt that
// made no edits is never repaired in place — the retry discards the
// failed staging directory, restarts from freshly generated stock in a
// new one, and feeds no failed-check list to the model. The fresh
// second attempt customizes correctly and passes, so the refreshed
// files install.
func TestRefreshCustomizations_NoEditsRestartInstallsFiles(t *testing.T) {
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	var staged []string
	f.model = f.attemptScript(
		func(staging string) error {
			staged = append(staged, staging)
			// The model runs but stops without editing any file, so
			// the checks report the missing rules and the dispatch
			// sees no edits.
			return nil
		},
		func(staging string) error {
			staged = append(staged, staging)
			// The restart must be fresh: the failed-check list was
			// not fed to a run that never started — no repair sidecar
			// exists — and the new staging directory holds newly
			// generated stock, not the failed attempt's files.
			if _, ok := f.repairSidecarOptional(staging); ok {
				t.Errorf("the fresh staging %s holds a repair sidecar; a no-edits restart must not feed the failed-check list", staging)
			}
			if got, want := readTree(t, staging, planPath), stockText(planPath, f.speckit); got != want {
				t.Errorf("the fresh staging holds %q for %s, want the regenerated stock %q", got, planPath, want)
			}
			return f.applyRules(staging)
		},
	)
	ok, err := f.refresh(dir, false)
	if err != nil || !ok {
		t.Fatalf("refresh = %v, %v; want true, nil", ok, err)
	}
	if got := f.modelRuns(); got != 2 {
		t.Errorf("ran the model %d time(s), want 2", got)
	}
	if len(staged) != 2 {
		t.Fatalf("the scripted attempts ran in %d staging director(y/ies), want 2", len(staged))
	}
	if staged[1] == staged[0] {
		t.Errorf("the fresh attempt ran in %s, the same directory as the failed attempt; a no-edits restart must pick a new temp path", staged[1])
	}
	if !strings.Contains(f.out, "no edits — restarting with fresh staging") {
		t.Errorf("output lacks the fresh-staging announcement:\n%s", f.out)
	}
	// Neither the discarded directory nor the one the files were
	// installed from leaks.
	for i, staging := range staged {
		if _, err := os.Stat(staging); !os.IsNotExist(err) {
			t.Errorf("attempt %d's staging %s leaked: %v", i+1, staging, err)
		}
	}
	// THEN: uf init installs the refreshed files the fresh second
	// attempt customized.
	for _, path := range []string{implementPath, planPath} {
		if got, want := readTree(t, dir, path), stockText(path, f.speckit)+goodText(path); got != want {
			t.Errorf("%s = %q, want the refreshed file installed as %q", path, got, want)
		}
	}
}

// Task 4.4 (spec SC-FR-023, exhaustion scenario): a refresh where
// every attempt fails its checks exhausts the lowered attempt budget
// — both attempts edit files, so the loop stays in repair-in-place
// mode — and the error names the exhaustion: the check count, the
// attempt count, the rendered problems list and the run's output
// tail. The repo's files and lock stay exactly as before the refresh
// and no staging directory leaks.
func TestRefreshCustomizations_ExhaustedAttemptsChangeNothing(t *testing.T) {
	// GIVEN: a lowered attempt budget and a repo needing a refresh
	// where every attempt fails its checks.
	withMaxAttempts(t, 2)
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	before := treeContent(t, dir)
	// Exactly one check fails on every attempt: implementPath keeps
	// its stock text and never gains the implementation guardrails.
	const problem = implementPath + ": lacks the implementation guardrails"
	var staged []string
	f.model = f.attemptScript(
		func(staging string) error {
			staged = append(staged, staging)
			// The first attempt customizes every rule file but
			// implementPath, so exactly one check fails and the run
			// clearly made edits.
			if err := f.applyRules(staging); err != nil {
				return err
			}
			writeTree(t, staging, implementPath, stockText(implementPath, f.speckit), 0o644)
			return nil
		},
		func(staging string) error {
			staged = append(staged, staging)
			// The repair attempt must run in the reused directory and
			// find the sidecar the failed attempt left there — the
			// retry was fed the failed-check list — but its fix is
			// wrong: a note instead of the guardrails the sidecar
			// names, so the same check fails again.
			sidecar := f.repairSidecar(staging)
			if want := "- " + problem; !strings.Contains(sidecar, want) {
				t.Errorf("repair sidecar lacks %q:\n%s", want, sidecar)
			}
			wrongFix := stockText(implementPath, f.speckit) +
				"\nstill lacks the required guardrails\n"
			writeTree(t, staging, implementPath, wrongFix, 0o644)
			return nil
		},
	)

	// WHEN: uf init exhausts its attempts.
	ok, err := f.refresh(dir, false)

	// THEN: the refresh fails and the error names the exhaustion —
	// the check count, the attempt count, the problems list and the
	// run's output tail. Every attempt made edits, so the early-stop
	// note never leads the error (spec SC-FR-022's edited-failure
	// shape).
	if ok || err == nil {
		t.Fatalf("refresh = %v, %v; want false and the exhaustion error", ok, err)
	}
	wantErr := "customizations pending: the result failed 1 check(s) after 2 attempt(s):\n  " +
		problem + "\nThe last output was:\nmodel output"
	if !strings.Contains(err.Error(), wantErr) {
		t.Errorf("error = %q, want it to contain %q", err, wantErr)
	}
	for _, want := range []string{
		"attempt 1/2 failed: " + problem,
		"repairing in place with 1 problems",
		"attempt 2/2 failed: " + problem,
	} {
		if !strings.Contains(f.out, want) {
			t.Errorf("output lacks %q:\n%s", want, f.out)
		}
	}
	// The repo's files and lock are exactly as before the refresh:
	// nothing was installed.
	if !maps.Equal(before, treeContent(t, dir)) {
		t.Error("the repo's files and lock changed; an exhausted refresh must leave the repo as it was")
	}
	// The model ran exactly the attempts the budget allows — both in
	// the same kept staging directory, since each attempt made edits —
	// and the deferred cleanup leaves no staging directory behind.
	if got := f.modelRuns(); got != 2 {
		t.Errorf("ran the model %d time(s), want exactly 2: exhaustion stops after the budget's last attempt", got)
	}
	if len(staged) != 2 {
		t.Fatalf("the scripted attempts ran in %d staging director(y/ies), want 2", len(staged))
	}
	if staged[1] != staged[0] {
		t.Errorf("the repair attempt ran in %s, but the failed attempt ran in %s; a repair must reuse the staging directory", staged[1], staged[0])
	}
	if _, err := os.Stat(staged[0]); !os.IsNotExist(err) {
		t.Errorf("the staging %s leaked after exhaustion: %v", staged[0], err)
	}
}

// Task 4.5 (spec SC-FR-022, early-stop scenario): a refresh where every
// attempt finishes without editing any file exhausts the lowered budget,
// and the error leads with the early-stop diagnostic — the primary cause
// "model made no edits (likely stopped early)" with the `length` finish
// reason appended, which the retry loop detects in the run's captured
// output through either of the two exact case-sensitive phrases — before
// the exhaustion framing, the problems list and the output tail. The
// repo's files and lock stay exactly as before the refresh, the model
// runs exactly the budgeted attempts, and no staging directory leaks.
// Task 3.3 pins the pure earlyStopDetail; this test pins the end-to-end
// error composition through stage's retry loop.
func TestRefreshCustomizations_EarlyStopSurfacesInTheExhaustionError(t *testing.T) {
	tests := []struct {
		name string
		out  string
	}{
		{"backticked reason phrase", "run stopped with reason `length` before editing anything"},
		{"finish_reason phrase", "run ended early: finish_reason: length"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// GIVEN: a lowered attempt budget and a repo needing a refresh
			// where every attempt finishes without editing any file, so the
			// checks keep failing — and the run's captured output carries
			// the `length` finish reason in one of its two exact forms.
			withMaxAttempts(t, 2)
			f, dir := refreshedRepo(t)
			f.speckit = "1.6.0"
			f.modelOut = tt.out
			before := treeContent(t, dir)
			var staged []string
			noEdits := func(staging string) error {
				staged = append(staged, staging)
				return nil // the run finishes but edits nothing
			}
			f.model = f.attemptScript(noEdits, noEdits)

			// WHEN: uf init exhausts its attempts.
			ok, err := f.refresh(dir, false)

			// THEN: the refresh fails and the error leads with the
			// early-stop primary cause plus the finish-reason suffix,
			// followed by the exhaustion framing, the problems list and
			// the run's output tail (spec SC-FR-022). The failed-check
			// count is the rule set's, so only the framing — not the
			// count — is pinned.
			if ok || err == nil {
				t.Fatalf("refresh = %v, %v; want false and the exhaustion error", ok, err)
			}
			msg := err.Error()
			const lead = "customizations pending: model made no edits (likely stopped early) — finish reason: length; the result failed "
			if !strings.HasPrefix(msg, lead) {
				t.Errorf("error = %q, want it to lead with %q", msg, lead)
			}
			if !strings.Contains(msg, " check(s) after 2 attempt(s):\n  ") {
				t.Errorf("error = %q, want the exhaustion framing for 2 attempts", msg)
			}
			if want := "\n  " + implementPath + ": lacks the implementation guardrails"; !strings.Contains(msg, want) {
				t.Errorf("error lacks the failed-check entry %q:\n%s", want, msg)
			}
			if want := "\nThe last output was:\n" + tt.out; !strings.Contains(msg, want) {
				t.Errorf("error lacks the run's output tail %q:\n%s", want, msg)
			}
			// The repo's files and lock are exactly as before the refresh:
			// nothing was installed.
			if !maps.Equal(before, treeContent(t, dir)) {
				t.Error("the repo's files and lock changed; an exhausted refresh must leave the repo as it was")
			}
			// The model ran exactly the attempts the budget allows — the
			// script's two entries also fail the test on a third run — each
			// in its own fresh staging directory, and neither leaks: the
			// fresh restart removes the first, the deferred cleanup the
			// last.
			if got := f.modelRuns(); got != 2 {
				t.Errorf("ran the model %d time(s), want exactly 2: exhaustion stops after the budget's last attempt", got)
			}
			if len(staged) != 2 {
				t.Fatalf("the scripted attempts ran in %d staging director(y/ies), want 2", len(staged))
			}
			for i, staging := range staged {
				if _, err := os.Stat(staging); !os.IsNotExist(err) {
					t.Errorf("attempt %d's staging %s leaked: %v", i+1, staging, err)
				}
			}
		})
	}
}

// Task 4.6 (spec SC-FR-023, transport scenario): a refresh whose
// model run fails outright — a transport failure such as bad
// credentials — fails fast with that error and never retries,
// whatever the budget is: under the production attempt budget the
// model runs exactly once (the single-entry script also fails the
// test on a second run), the error carries the "opencode run
// failed" wrap with the run's output tail and keeps the transport
// error in its chain, and no per-attempt retry announcement fires —
// a transport failure is not a check failure, so logAttemptFailure
// never runs. The repo's files and lock stay exactly as before the
// refresh and no staging directory leaks.
func TestRefreshCustomizations_TransportFailureDoesNotRetry(t *testing.T) {
	// GIVEN: a repo needing a refresh whose model run fails
	// outright.
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	before := treeContent(t, dir)
	transportErr := errors.New("exit status 1: missing credentials")
	var staged []string
	f.model = f.attemptScript(
		func(staging string) error {
			staged = append(staged, staging)
			// The run fails before any check could run.
			return transportErr
		},
	)

	// WHEN: uf init runs.
	ok, err := f.refresh(dir, false)

	// THEN: the refresh fails fast with the transport wrap and the
	// run's output tail, the transport error stays in the chain, and
	// the model ran exactly once — the production budget was never
	// spent on a transport failure, and a second run would also trip
	// the script's over-run guard.
	if ok || err == nil {
		t.Fatalf("refresh = %v, %v; want false and the transport error", ok, err)
	}
	wantErr := "customizations pending: opencode run failed: " + transportErr.Error() + "\nmodel output"
	if !strings.Contains(err.Error(), wantErr) {
		t.Errorf("error = %q, want it to contain %q", err, wantErr)
	}
	if !errors.Is(err, transportErr) {
		t.Errorf("error = %q, want the transport error %q in the chain", err, transportErr)
	}
	if got := f.modelRuns(); got != 1 {
		t.Errorf("ran the model %d time(s), want exactly 1: a transport failure fails fast regardless of the budget", got)
	}
	// A transport failure is not a check failure, so no retry
	// announcement fires — that log only runs after a successful
	// model run whose checks failed — and the model-run announcement
	// appears exactly once: no second attempt even started.
	if announce := fmt.Sprintf("attempt 1/%d failed", maxAttempts); strings.Contains(f.out, announce) {
		t.Errorf("output announces a check failure %q that a transport error never was:\n%s", announce, f.out)
	}
	if got := strings.Count(f.out, "applying customizations with OpenCode"); got != 1 {
		t.Errorf("the model-run announcement fired %d time(s), want exactly 1:\n%s", got, f.out)
	}
	// The repo's files and lock are exactly as before the refresh:
	// nothing was installed.
	if !maps.Equal(before, treeContent(t, dir)) {
		t.Error("the repo's files and lock changed; a transport failure must leave the repo as it was")
	}
	// The staging directory the failed run used is cleaned up:
	// nothing leaks.
	if len(staged) != 1 {
		t.Fatalf("the scripted attempt ran in %d staging director(y/ies), want 1", len(staged))
	}
	if _, serr := os.Stat(staged[0]); !os.IsNotExist(serr) {
		t.Errorf("the staging %s leaked after the transport failure: %v", staged[0], serr)
	}
}

// Task 4.7 (spec SC-FR-023, re-break scenario — the design's Risks call it
// "second run re-breaks a fixed line"): a repair that fixes the failed
// check but breaks a different one is still a failed attempt — the loop
// does not succeed. The first attempt edits files and fails exactly check
// A, so the retry repairs in place and feeds the sidecar's failed-check
// list to the model; the repair entry reads that sidecar, fixes A, and
// breaks check B — the constitution guardrails on a different rule file.
// The lowered budget exhausts on the re-broken attempt: the error's
// exhaustion framing names the check the last attempt actually failed
// (B, never the repaired A), the repo's files and lock stay exactly as
// before the refresh, the model runs exactly the budgeted attempts in the
// one kept staging directory — the re-break happened with edits present,
// so the dispatch never switched to a fresh restart — and no staging
// directory leaks.
func TestRefreshCustomizations_ReBreakExhaustsAndNamesTheNewCheck(t *testing.T) {
	// GIVEN: a lowered attempt budget and a repo needing a refresh whose
	// repair trades one broken check for another.
	withMaxAttempts(t, 2)
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	before := treeContent(t, dir)
	// Check A names the implementation guardrails on implementPath; check
	// B — the one the repair breaks instead — names the constitution
	// guardrails on a different single-rule file, so exactly one check
	// fails per attempt and the two problems never collide.
	problemA := implementPath + ": lacks the implementation guardrails"
	problemB := constitutionPath + ": lacks the constitution guardrails"
	var staged []string
	f.model = f.attemptScript(
		func(staging string) error {
			staged = append(staged, staging)
			// The first attempt customizes every rule file but
			// implementPath, so exactly check A fails and the run
			// clearly made edits.
			if err := f.applyRules(staging); err != nil {
				return err
			}
			writeTree(t, staging, implementPath, stockText(implementPath, f.speckit), 0o644)
			return nil
		},
		func(staging string) error {
			staged = append(staged, staging)
			// The repair attempt must run in the reused directory and
			// find the sidecar naming check A — the retry was fed the
			// failed-check list — but its fix overshoots: implementPath
			// gains the guardrails A names while the constitution file
			// loses its own, so exactly check B fails this time.
			sidecar := f.repairSidecar(staging)
			if want := "- " + problemA; !strings.Contains(sidecar, want) {
				t.Errorf("repair sidecar lacks %q:\n%s", want, sidecar)
			}
			writeTree(t, staging, implementPath, stockText(implementPath, f.speckit)+goodText(implementPath), 0o644)
			writeTree(t, staging, constitutionPath, stockText(constitutionPath, f.speckit), 0o644)
			return nil
		},
	)

	// WHEN: uf init exhausts its attempts on the re-broken check.
	ok, err := f.refresh(dir, false)

	// THEN: the refresh fails and the error's exhaustion framing names
	// the check the LAST attempt failed — B, the broken one — never the
	// repaired A. Every attempt made edits, so the early-stop note never
	// leads the error (spec SC-FR-022's edited-failure shape).
	if ok || err == nil {
		t.Fatalf("refresh = %v, %v; want false and the exhaustion error", ok, err)
	}
	wantErr := "customizations pending: the result failed 1 check(s) after 2 attempt(s):\n  " +
		problemB + "\nThe last output was:\nmodel output"
	if !strings.Contains(err.Error(), wantErr) {
		t.Errorf("error = %q, want it to contain %q", err, wantErr)
	}
	if strings.Contains(err.Error(), problemA) {
		t.Errorf("error = %q, names the repaired check %q; exhaustion must name the check the last attempt actually failed", err, problemA)
	}
	for _, want := range []string{
		"attempt 1/2 failed: " + problemA,
		"repairing in place with 1 problems",
		"attempt 2/2 failed: " + problemB,
	} {
		if !strings.Contains(f.out, want) {
			t.Errorf("output lacks %q:\n%s", want, f.out)
		}
	}
	if strings.Contains(f.out, "no edits — restarting with fresh staging") {
		t.Errorf("output announces a fresh restart, but the failed attempt made edits; repair mode must hold:\n%s", f.out)
	}
	// The repo's files and lock are exactly as before the refresh:
	// nothing was installed.
	if !maps.Equal(before, treeContent(t, dir)) {
		t.Error("the repo's files and lock changed; an exhausted refresh must leave the repo as it was")
	}
	// The model ran exactly the attempts the budget allows — the second
	// in the same kept staging directory as the first, since the failed
	// attempt made edits and the re-break kept it that way — and the
	// deferred cleanup leaves no staging directory behind.
	if got := f.modelRuns(); got != 2 {
		t.Errorf("ran the model %d time(s), want exactly 2: exhaustion stops after the budget's last attempt", got)
	}
	if len(staged) != 2 {
		t.Fatalf("the scripted attempts ran in %d staging director(y/ies), want 2", len(staged))
	}
	if staged[1] != staged[0] {
		t.Errorf("the repair attempt ran in %s, but the failed attempt ran in %s; a repair must reuse the staging directory", staged[1], staged[0])
	}
	if _, err := os.Stat(staged[0]); !os.IsNotExist(err) {
		t.Errorf("the staging %s leaked after exhaustion: %v", staged[0], err)
	}
}

// Task 4.8 (spec SC-FR-024, timeout scenario): a refresh whose model run
// blocks past the lowered customizationTimeout budget fails with
// context.DeadlineExceeded — whether the deadline fires mid-run or at the
// loop-top gate, both paths converge on the ctx error, so the assertion
// checks the chain rather than the wrap — the repo's files and lock stay
// exactly as before the refresh, and no staging temp directory leaks: the
// single deferred removal covers the current attempt's directory (design
// D6). The temp root is scoped to this test through TMPDIR, so the glob
// proves every staging directory the timed-out refresh created is gone —
// including one staged before the first attempt, which no scripted entry
// ever sees. The single scripted attempt doubles as the budget guard: a
// loop that started another attempt once the deadline had fired would
// trip the script's over-run check (spec SC-FR-024, budget respected).
// The substitution's restoration is pinned by
// TestWithConfigurationPoints_SubstituteAndRestore (task 4.1) and is not
// restated here.
func TestRefreshCustomizations_DeadlineExhaustionChangesNothing(t *testing.T) {
	// GIVEN: a repo needing a refresh whose model run blocks past the
	// lowered budget. The scoped temp root is prepared after the first,
	// successful refresh, so that refresh's staging never enters it.
	f, dir := refreshedRepo(t)
	f.speckit = "1.6.0"
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	// The budget is tiny and the fake run blocks three budgets, so
	// whenever the entry runs the deadline always fires while it is
	// still blocked.
	const (
		budget = 100 * time.Millisecond
		hang   = 3 * budget
	)
	withCustomizationTimeout(t, budget)
	before := treeContent(t, dir)
	var staged []string
	f.model = f.attemptScript(
		func(staging string) error {
			staged = append(staged, staging)
			// The run blocks past the deadline and edits nothing, so
			// the attempt cannot pass its checks either.
			time.Sleep(hang)
			return nil
		},
	)

	// WHEN: the deadline fires while the model run is blocked.
	ok, err := f.refresh(dir, false)

	// THEN: the refresh fails with the deadline in the error chain.
	if ok || err == nil {
		t.Fatalf("refresh = %v, %v; want false and the deadline error", ok, err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error = %q, want context.DeadlineExceeded in the chain", err)
	}
	// The repo's files and lock are exactly as before the refresh:
	// nothing was installed.
	if !maps.Equal(before, treeContent(t, dir)) {
		t.Error("the repo's files and lock changed; a timed-out refresh must leave the repo as it was")
	}
	// No staging temp directory leaked: every directory the refresh
	// created is gone. The glob over the scoped root also covers a
	// directory staged before the first attempt — a case the recorded
	// paths cannot see.
	leftovers, globErr := filepath.Glob(filepath.Join(tmp, "uf-init-*"))
	if globErr != nil {
		t.Fatalf("glob the scoped temp root: %v", globErr)
	}
	if len(leftovers) != 0 {
		t.Errorf("the timed-out refresh leaked staging director(y/ies): %v", leftovers)
	}
	for i, staging := range staged {
		if _, serr := os.Stat(staging); !os.IsNotExist(serr) {
			t.Errorf("attempt %d's staging %s leaked: %v", i+1, staging, serr)
		}
	}
}

func TestRefreshCustomizations_OlderToolAloneIsNotAnError(t *testing.T) {
	f, dir := refreshedRepo(t)
	f.speckit = "1.4.0"
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want nothing done", ok, f.modelRuns())
	}
}

func TestRefreshCustomizations_Edits(t *testing.T) {
	f, dir := refreshedRepo(t)
	edited := readTree(t, dir, planPath) + "\nour own note\n"
	writeTree(t, dir, planPath, edited, 0o644)

	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if ok || !strings.Contains(f.out, "edited: "+planPath) {
		t.Errorf("with nothing to refresh: %v, output %q; want false and the file named", ok, f.out)
	}

	f.speckit = "1.6.0"
	ok, err = f.refresh(dir, false)
	if err == nil || !strings.Contains(err.Error(), "overwrite edits to "+planPath) {
		t.Errorf("error = %v, want the edited file to block the refresh", err)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want nothing done", ok, f.modelRuns())
	}
	if got := readTree(t, dir, planPath); got != edited {
		t.Errorf("edited file changed: %q", got)
	}

	if err := AcceptCustomizations(dir, []string{"./" + planPath}); err != nil {
		t.Fatalf("AcceptCustomizations: %v", err)
	}
	ok, err = f.refresh(dir, true)
	if err != nil {
		t.Fatalf("forced refresh error = %v, want none", err)
	}
	if !ok || !strings.Contains(f.out, "kept accepted edits: "+planPath) {
		t.Errorf("forced refresh = %v, output %q; want true and the kept file named", ok, f.out)
	}
	if got := readTree(t, dir, planPath); got != edited {
		t.Errorf("accepted file changed: %q", got)
	}
	if got := readTree(t, dir, implementPath); !strings.Contains(got, "Intro 1.6.0") {
		t.Errorf("other files were not refreshed: %q", got)
	}
	s := inspect(t, dir, "1.6.0", "1.14.1")
	if !slices.Equal(s.Accepted, []string{planPath}) || len(s.Edited) != 0 {
		t.Errorf("accepted = %v, edited = %v; want only %s accepted", s.Accepted, s.Edited, planPath)
	}
}

func TestRefreshCustomizations_AcceptedFileThatBreaksARuleStops(t *testing.T) {
	f, dir := refreshedRepo(t)
	if err := AcceptCustomizations(dir, []string{implementPath}); err != nil {
		t.Fatalf("AcceptCustomizations: %v", err)
	}
	writeTree(t, dir, implementPath, "nothing", 0o644)
	ok, err := f.refresh(dir, true)
	if err == nil || !strings.Contains(err.Error(), "accepted file "+implementPath) {
		t.Errorf("error = %v, want the accepted file named", err)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want it to stop before the model", ok, f.modelRuns())
	}
}

func TestRefreshCustomizations_FirstRunKeepsUncommittedEdits(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, ".git/HEAD", "", 0o644)
	f.uncommitted = "warning: LF will be replaced\n" + planPath + "\n"
	writeTree(t, dir, planPath, "work in progress", 0o644)
	ok, err := f.refresh(dir, false)
	if err == nil || !strings.Contains(err.Error(), "overwrite edits to "+planPath+"; keep them") {
		t.Errorf("error = %v, want it to name only %s", err, planPath)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want nothing done", ok, f.modelRuns())
	}
	if got := readTree(t, dir, planPath); got != "work in progress" {
		t.Errorf("uncommitted edit was lost: %q", got)
	}
	if ok, err := f.refresh(dir, true); !ok || err != nil {
		t.Errorf("forced refresh = %v, %v; want true, nil", ok, err)
	}
}

func TestRefreshCustomizations_StopsWhenGitCannotTell(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, ".git", "gitdir: gone\n", 0o644)
	writeTree(t, dir, planPath, "work in progress", 0o644)
	refresh := func(force bool) (bool, error) {
		return RefreshCustomizations(CustomizationOptions{
			TargetDir: dir, Force: force, Stdout: io.Discard, shipped: f.shipped,
			LookPath: func(string) (string, error) { return "x", nil },
			ExecInDir: func(ctx context.Context, d string, env []string, name string, args ...string) ([]byte, error) {
				if name == "git" && d == dir {
					return []byte("fatal: broken"), errors.New("exit status 128")
				}
				return f.exec(ctx, d, env, name, args...)
			},
		})
	}
	ok, err := refresh(false)
	if err == nil {
		t.Fatalf("refresh = %v without an error, want it to stop", ok)
	}
	want := "refresh customizations: check for uncommitted edits (--force skips this check): git diff: exit status 128\nfatal: broken"
	if ok || err.Error() != want {
		t.Errorf("refresh = %v, %v; want false and %q", ok, err, want)
	}
	if got := readTree(t, dir, planPath); got != "work in progress" || f.modelRuns() != 0 {
		t.Errorf("plan command = %q after %d model run(s), want it untouched", got, f.modelRuns())
	}
	ok, err = refresh(true)
	if err != nil {
		t.Errorf("forced refresh error = %v, want none", err)
	}
	if !ok {
		t.Errorf("forced refresh = %v, want true", ok)
	}
}

// Runs real git, whose behavior the check depends on.
func TestUncommittedEdits_RealGit(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sub")
	writeTree(t, dir, planPath, "one", 0o644)
	writeTree(t, dir, implementPath, "one", 0o644)
	writeTree(t, dir, "other.md", "one", 0o644)
	o := &CustomizationOptions{TargetDir: dir, ExecInDir: execInDir}
	expect := func(when string, want ...string) {
		t.Helper()
		got, err := o.uncommittedEdits(context.Background())
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: edits = %v, %v; want %v, nil", when, got, err, want)
		}
	}
	git := func(args ...string) {
		t.Helper()
		args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)
		if out, err := execInDir(context.Background(), root, nil, "git", args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	expect("no repo")
	git("init", "-q")
	expect("no commits")
	git("add", "sub")
	writeTree(t, dir, planPath, "two", 0o644)
	expect("edited before the first commit", planPath)
	git("commit", "-q", "--no-verify", "-am", "x")
	expect("committed")
	writeTree(t, dir, planPath, "three", 0o644)
	git("add", "sub")
	writeTree(t, dir, implementPath, "three", 0o644)
	writeTree(t, dir, "other.md", "three", 0o644)
	expect("staged and unstaged", implementPath, planPath)
	if err := os.WriteFile(filepath.Join(root, ".git", "HEAD"), nil, 0o644); err != nil {
		t.Fatalf("break the repo: %v", err)
	}
	if got, err := o.uncommittedEdits(context.Background()); err == nil {
		t.Errorf("broken repo: edits = %v, nil; want an error", got)
	}
}

func TestRefreshCustomizations_Skipped(t *testing.T) {
	for _, tool := range []string{"specify", "openspec"} {
		f, dir := newFakeTools(t), t.TempDir()
		f.missing = tool
		ok, err := f.refresh(dir, false)
		if err != nil {
			t.Fatalf("refresh error = %v, want none", err)
		}
		if ok || !strings.Contains(f.out, "skipped ("+tool+" not found)") {
			t.Errorf("without %s: %v, output %q; want a skip", tool, ok, f.out)
		}
	}
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, ".uf/config.yaml", "setup:\n  tools:\n    opencode:\n      method: skip\n", 0o644)
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if ok || !strings.Contains(f.out, "skipped (opencode is set to method: skip)") {
		t.Errorf("opted out: %v, output %q; want a skip", ok, f.out)
	}
	if len(f.calls) != 0 {
		t.Errorf("commands ran after opting out: %v", f.calls)
	}
}

func TestRefreshCustomizations_ToolErrors(t *testing.T) {
	tests := []struct {
		name string
		fail string
		out  string
		err  error
		want string
	}{
		{"version command fails", "specify --version", "", errors.New("boom"), "specify --version: boom"},
		{"version is unreadable", "openspec --version", "unknown", nil, "openspec --version printed no version"},
		{"stock generation fails", "openspec init", "details", errors.New("boom"), "generate stock files: openspec init"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, dir := newFakeTools(t), t.TempDir()
			ok, err := RefreshCustomizations(CustomizationOptions{
				TargetDir: dir, Stdout: io.Discard, shipped: f.shipped,
				LookPath: func(string) (string, error) { return "x", nil },
				ExecInDir: func(ctx context.Context, d string, env []string, name string, args ...string) ([]byte, error) {
					if strings.HasPrefix(name+" "+strings.Join(args, " "), tt.fail) {
						return []byte(tt.out), tt.err
					}
					return f.exec(ctx, d, env, name, args...)
				},
			})
			if err == nil {
				t.Fatalf("refresh = %v without an error, want %q", ok, tt.want)
			}
			if ok || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("refresh = %v, %v; want false and %q", ok, err, tt.want)
			}
		})
	}
}

func TestRefreshCustomizations_InvalidOpencodeConfig(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, "opencode.json", "{", 0o644)
	ok, err := f.refresh(dir, false)
	if err == nil || !strings.Contains(err.Error(), "parse opencode.json") {
		t.Errorf("error = %v, want a parse error", err)
	}
	if ok || f.modelRuns() != 0 {
		t.Errorf("refresh = %v after %d model run(s), want it to stop before the model", ok, f.modelRuns())
	}
}

func TestInstallFiles_RestoresOnFailure(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, "a", "old a", 0o600)
	writeTree(t, dir, "blocked", "a file, not a directory", 0o644)
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("open root: %v", err)
	}
	defer func() { _ = root.Close() }()

	err = installFiles(root, []stagedFile{
		{path: "a", data: []byte("new a"), mode: 0o755},
		{path: "b", data: []byte("new b"), mode: 0o644},
		{path: "blocked/c", data: []byte("c"), mode: 0o644},
	})
	if err == nil {
		t.Fatal("installFiles succeeded, want an error")
	}
	if got := readTree(t, dir, "a"); got != "old a" {
		t.Errorf("a = %q, want it restored", got)
	}
	info, serr := os.Stat(filepath.Join(dir, "a"))
	if serr != nil {
		t.Fatalf("stat a: %v", serr)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode of a = %v, want 0600 restored", info.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(dir, "b")); !os.IsNotExist(err) {
		t.Errorf("b still exists (stat error %v), want it removed", err)
	}
}

func TestInstallFiles_StaysInsideTheRepo(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatalf("open root: %v", err)
	}
	defer func() { _ = root.Close() }()
	if err := installFiles(root, []stagedFile{{path: "link/x", data: []byte("x"), mode: 0o644}}); err == nil {
		t.Error("wrote through a symlink that leaves the repo")
	}
	if _, err := os.Stat(filepath.Join(outside, "x")); err == nil {
		t.Error("a file was created outside the repo")
	}
}

func TestAcceptCustomizations_Refuses(t *testing.T) {
	if err := AcceptCustomizations(t.TempDir(), []string{planPath}); err == nil || !strings.Contains(err.Error(), "run uf init first") {
		t.Errorf("without a lock: %v, want it to ask for uf init", err)
	}
	_, dir := refreshedRepo(t)
	before := readTree(t, dir, CustomizationLockPath)
	if err := AcceptCustomizations(dir, []string{"README.md"}); err == nil || !strings.Contains(err.Error(), "README.md is not in") {
		t.Errorf("unknown file: %v, want it refused", err)
	}
	writeTree(t, dir, implementPath, goodText(planPath), 0o644)
	if err := AcceptCustomizations(dir, []string{planPath, implementPath}); err == nil || !strings.Contains(err.Error(), "cannot accept "+implementPath) {
		t.Errorf("broken rule: %v, want it refused", err)
	}
	if readTree(t, dir, CustomizationLockPath) != before {
		t.Error("a refused accept changed the lock")
	}
}

func TestInspectCustomizations_ReportsEachKindOfDrift(t *testing.T) {
	_, dir := refreshedRepo(t)
	if err := os.Remove(filepath.Join(dir, scriptPath)); err != nil {
		t.Fatalf("remove: %v", err)
	}
	writeTree(t, dir, implementPath, readTree(t, dir, implementPath)+goodText(planPath), 0o644)
	s := inspect(t, dir, "1.4.0", "1.15.0")
	if !slices.Equal(s.Edited, []string{implementPath, scriptPath}) {
		t.Errorf("edited = %v, want the changed and the deleted file", s.Edited)
	}
	if want := (VersionDrift{"OpenSpec", "1.14.1", "1.15.0"}); len(s.Behind) != 1 || s.Behind[0] != want {
		t.Errorf("behind = %v, want [%v]", s.Behind, want)
	}
	if want := (VersionDrift{"Speckit", "1.5.1", "1.4.0"}); len(s.Ahead) != 1 || s.Ahead[0] != want {
		t.Errorf("ahead = %v, want [%v]", s.Ahead, want)
	}
	want := []RuleProblem{
		{implementPath, "STOP HERE instructions", true},
		{implementPath, "spec-phase guardrails", true},
	}
	if !slices.Equal(s.RuleProblems, want) {
		t.Errorf("rule problems = %v, want %v", s.RuleProblems, want)
	}
}

func TestInspectCustomizations_EmptyRepo(t *testing.T) {
	if s := inspect(t, t.TempDir(), "1.0.0", "1.0.0"); s.Present || s.Lock != nil || len(s.RuleProblems) != 0 {
		t.Errorf("status = %+v, want nothing present", s)
	}
}

func TestInspectCustomizations_RejectsBadLock(t *testing.T) {
	hash := strings.Repeat("a", 64)
	for name, tt := range map[string]struct{ lock, want string }{
		"merge conflict": {"<<<<<<< HEAD", "parse .uf/init.lock.json"},
		"newer schema":   {`{"schema_version":2}`, "schema_version 2"},
		"escaping path":  {`{"schema_version":1,"files":{"../x":{"sha256":"` + hash + `"}}}`, "outside the repo"},
		"bad hash":       {`{"schema_version":1,"files":{"x":{"sha256":"zz"}}}`, "invalid sha256"},
	} {
		dir := t.TempDir()
		writeTree(t, dir, CustomizationLockPath, tt.lock, 0o644)
		s, err := InspectCustomizations(dir, "", "")
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want one with %q", name, err, tt.want)
		}
		if s != nil {
			t.Errorf("%s: status = %+v, want none", name, s)
		}
	}
}

// The rules restate text from /uf.init, so each phrase must occur there.
func TestCustomizationRules_MatchTheInstructions(t *testing.T) {
	prompt, hash, err := customizationInstructions()
	if err != nil {
		t.Fatalf("read instructions: %v", err)
	}
	if hash != sha256Hex(prompt) {
		t.Errorf("hash = %s, want the hash of the instructions", hash)
	}
	text := normalizeRuleText(string(prompt))
	for _, rule := range customizationRules() {
		for _, phrase := range rule.phrases {
			if !strings.Contains(text, phrase) {
				t.Errorf("rule %q: /uf.init does not contain %q", rule.name, phrase)
			}
		}
		for _, file := range rule.files {
			if name := strings.TrimPrefix(strings.TrimPrefix(file, commandsPrefix), skillsPrefix); !strings.Contains(string(prompt), name) {
				t.Errorf("rule %q: /uf.init does not mention %s", rule.name, name)
			}
		}
	}
}

func TestCheckRules_StopHereComesAfterTheSteps(t *testing.T) {
	const stop = "**STOP HERE. Do NOT proceed to implementation.**\n\nThe steps above are the whole job. The user runs a\ncommand when they are ready to implement.\n\n"
	const steps, guardrails = "1. First step\n\n", "## Guardrails\n"
	for name, tt := range map[string]struct {
		content string
		want    bool
	}{
		"after the steps":  {"## Outline\n\n" + steps + stop + guardrails, false},
		"before the steps": {"## Outline\n\n" + stop + steps + guardrails, true},
	} {
		problems := checkRules(map[string][]byte{planPath: []byte(tt.content)})
		if got := slices.Contains(problems, RuleProblem{File: planPath, Rule: "STOP HERE instructions"}); got != tt.want {
			t.Errorf("%s: reported = %v, want %v", name, got, tt.want)
		}
	}
}

func TestCheckStockKept_AllowsInsertionsAndIndentation(t *testing.T) {
	stock := []byte("---\na: 1\n---\n1. One\n   detail\n\n2. Two\n")
	for name, tt := range map[string]struct {
		got  string
		want string
	}{
		"insertion":        {"---\na: 1\n---\n<protect>\n1. One\n    detail\n1a. New\n2. Two\n</protect>\n", ""},
		"reordered":        {"---\na: 1\n---\n2. Two\n1. One\n   detail\n", `"2. Two"`},
		"reworded":         {"---\na: 1\n---\n1. One\n   details\n2. Two\n", `"detail"`},
		"frontmatter gone": {"1. One\n   detail\n2. Two\n", "frontmatter"},
	} {
		err := checkStockKept(stock, []byte(tt.got))
		if tt.want == "" && err != nil {
			t.Errorf("%s: %v, want nil", name, err)
		}
		if tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			t.Errorf("%s: %v, want an error with %s", name, err, tt.want)
		}
	}
}

func TestCompareToolVersions_IsNumeric(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want int
	}{{"1.10.0", "1.9.9", 1}, {"1.2.3", "1.2.3", 0}, {"0.9.4", "1.0.0", -1}, {"1.0.0", "", 1}, {"1.5.1-beta", "1.5.1", 0}, {"1.5.2rc1", "1.5.1", 1}} {
		if got := compareToolVersions(tt.a, tt.b); got != tt.want {
			t.Errorf("compareToolVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestParseToolVersion(t *testing.T) {
	for output, want := range map[string]string{
		"specify 1.5.1\n":              "1.5.1",
		"\x1b[32m1.5.1\x1b[0m":         "1.5.1",
		"v1.5.1, built today":          "1.5.1",
		"Version 1.5.1.":               "1.5.1",
		"1.5.1-beta":                   "1.5.1-beta",
		"1.5.1-rc.1+build5 (linux)":    "1.5.1-rc.1+build5",
		"specify 1.5.1rc1":             "1.5.1rc1",
		"specify 1.5.1.dev0":           "1.5.1.dev0",
		"specify, version unknown 1.5": "",
	} {
		if got := ParseToolVersion(output); got != want {
			t.Errorf("ParseToolVersion(%q) = %q, want %q", output, got, want)
		}
	}
}

func TestExecInDir_PassesDirAndEnv(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve temp dir: %v", err)
	}
	// env, not a shell: a shell would reset PWD and hide a stale one.
	out, err := execInDir(t.Context(), dir, []string{"UF_TEST=yes"}, "env")
	if err != nil {
		t.Fatalf("execInDir: %v", err)
	}
	lines := strings.Split(string(out), "\n")
	for _, want := range []string{"PWD=" + dir, "UF_TEST=yes"} {
		if !slices.Contains(lines, want) {
			t.Errorf("environment lacks %s", want)
		}
	}
}
