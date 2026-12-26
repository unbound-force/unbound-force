package scaffold

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// newShippedSet returns the files a correct generation gives for the
// fake tools' versions.
func newShippedSet(f *fakeTools, revision int) *shippedSet {
	f.t.Helper()
	o := CustomizationOptions{
		Stdout: io.Discard, ExecInDir: f.exec,
		LookPath: func(string) (string, error) { return "x", nil },
	}
	root, err := os.OpenRoot(f.t.TempDir())
	if err != nil {
		f.t.Fatalf("open root: %v", err)
	}
	defer func() { _ = root.Close() }()
	r, err := o.stage(context.Background(), root)
	if err != nil {
		f.t.Fatalf("stage: %v", err)
	}
	files, err := installableFiles(r.stock, r.after)
	if err != nil {
		f.t.Fatalf("select files: %v", err)
	}
	f.calls = nil
	return &shippedSet{
		SupportedTools:     SupportedTools{Speckit: f.speckit, OpenSpec: f.openspec, Revision: revision},
		instructionsSHA256: r.instructionsSHA256,
		files:              files,
	}
}

// supportedTools returns fake tools whose versions this uf supports.
// OpenCode is missing, so a model run fails.
func supportedTools(t *testing.T) *fakeTools {
	t.Helper()
	f := newFakeTools(t)
	f.shipped = newShippedSet(f, 3)
	f.missing = "opencode"
	return f
}

func changeLock(t *testing.T, dir string, change func(*CustomizationLock)) {
	t.Helper()
	lock, err := parseCustomizationLock([]byte(readTree(t, dir, CustomizationLockPath)))
	if err != nil {
		t.Fatalf("parse lock: %v", err)
	}
	change(lock)
	data, err := lock.encode()
	if err != nil {
		t.Fatalf("encode lock: %v", err)
	}
	writeTree(t, dir, CustomizationLockPath, string(data), 0o644)
}

func TestRefreshCustomizations_InstallsShippedFiles(t *testing.T) {
	f := supportedTools(t)
	dirs := []string{t.TempDir(), t.TempDir()}
	for i, dir := range dirs {
		writeTree(t, dir, planPath, "old plan", 0o644)
		writeTree(t, dir, taskstoissuesPath, "own version "+dir, 0o644)
		writeTree(t, dir, ".specify/templates/plan-template.md", "my template", 0o644)
		writeTree(t, dir, ".specify/memory/constitution.md", "my constitution", 0o644)
		writeTree(t, dir, "openspec/config.yaml", "my config", 0o644)
		ok, err := f.refresh(dir, false)
		if err != nil {
			t.Fatalf("repo %d: refresh error = %v, want none\n%s", i, err, f.out)
		}
		if !ok || f.modelRuns() != 0 {
			t.Errorf("repo %d: refresh = %v after %d model run(s), want true without one", i, ok, f.modelRuns())
		}
		for path, want := range map[string]string{
			planPath:                              string(f.shipped.files[planPath].data),
			taskstoissuesPath:                     string(f.shipped.files[taskstoissuesPath].data),
			".specify/templates/plan-template.md": "my template",
			".specify/memory/constitution.md":     "my constitution",
			"openspec/config.yaml":                "my config",
		} {
			if got := readTree(t, dir, path); got != want {
				t.Errorf("repo %d: %s = %q, want %q", i, path, got, want)
			}
		}
		s := inspectShipped(t, dir, f.speckit, f.openspec, f.shipped)
		if s.Lock.Source != "shipped" || s.Lock.Revision != 3 || s.Lock.SpeckitVersion != "1.5.1" || s.Lock.OpenSpecVersion != "1.14.1" || s.Lock.UFVersion != "1.2.3" {
			t.Errorf("repo %d: lock = %+v, want revision 3 of the shipped files", i, s.Lock)
		}
		if reasons := refreshReasons(s, true); len(reasons) != 0 {
			t.Errorf("repo %d: still needs a refresh: %v", i, reasons)
		}
		if ok, err := f.refresh(dir, true); ok || err != nil || !strings.Contains(f.out, "up to date") {
			t.Errorf("repo %d: second refresh = %v, %v, %q; want nothing to do", i, ok, err, f.out)
		}
	}
	info, err := os.Stat(filepath.Join(dirs[0], scriptPath))
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("script: %v, %v; want it executable", info, err)
	}
	if !maps.Equal(treeContent(t, dirs[0]), treeContent(t, dirs[1])) {
		t.Error("two repos got different files")
	}
	for _, c := range f.calls {
		if !strings.HasSuffix(c, "--version") {
			t.Errorf("ran %q, want only version checks", c)
		}
	}
}

// The shipped path must not need OpenCode, nor run anything but the
// version checks.
func TestRefreshCustomizations_ShippedNeedsOnlyVersions(t *testing.T) {
	f, dir := supportedTools(t), t.TempDir()
	opts := generateOptions(f, dir)
	refreshed, err := RefreshCustomizations(opts)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if want := []string{"specify --version", "openspec --version"}; !refreshed || !slices.Equal(f.calls, want) {
		t.Errorf("refreshed = %v after running %v, want true after %v", refreshed, f.calls, want)
	}
}

func TestRefreshCustomizations_ShippedTriggers(t *testing.T) {
	for name, change := range map[string]func(*CustomizationLock){
		"files from a model":  func(l *CustomizationLock) { l.Source, l.Revision = sourceModel, 0 },
		"lock without source": func(l *CustomizationLock) { l.Source, l.Revision = "", 0 },
		"older revision":      func(l *CustomizationLock) { l.Revision = 2 },
	} {
		t.Run(name, func(t *testing.T) {
			f, dir := supportedTools(t), t.TempDir()
			first, err := f.refresh(dir, false)
			if err != nil {
				t.Fatalf("first refresh: %v", err)
			}
			if !first {
				t.Fatalf("first refresh = %v, want true", first)
			}
			changeLock(t, dir, change)
			ok, err := f.refresh(dir, false)
			if err != nil {
				t.Fatalf("refresh error = %v, want none", err)
			}
			if !ok || !strings.Contains(f.out, "newer shipped files are available") {
				t.Errorf("refresh = %v, %q; want the shipped files installed", ok, f.out)
			}
			if s := inspectShipped(t, dir, f.speckit, f.openspec, f.shipped); s.Lock.Source != "shipped" || s.Lock.Revision != 3 {
				t.Errorf("lock = %+v, want revision 3", s.Lock)
			}
		})
	}
}

func TestRefreshCustomizations_ShippedKeepsEdits(t *testing.T) {
	f, dir := supportedTools(t), t.TempDir()
	first, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	if !first {
		t.Fatalf("first refresh = %v, want true", first)
	}
	edited := readTree(t, dir, planPath) + "\nour note\n"
	writeTree(t, dir, planPath, edited, 0o644)
	changeLock(t, dir, func(l *CustomizationLock) { l.Revision = 2 })
	before := treeContent(t, dir)
	ok, err := f.refresh(dir, false)
	if err == nil || !strings.Contains(err.Error(), "overwrite edits to "+planPath) {
		t.Errorf("refresh error = %v, want the edited file to stop it", err)
	}
	if ok || !maps.Equal(before, treeContent(t, dir)) {
		t.Errorf("refresh = %v, want false and unchanged files", ok)
	}

	if err := AcceptCustomizations(dir, []string{planPath}); err != nil {
		t.Fatalf("accept: %v", err)
	}
	writeTree(t, dir, implementPath, "edited", 0o644)
	if ok, err := f.refresh(dir, true); !ok || err != nil {
		t.Fatalf("forced refresh = %v, %v; want true, nil", ok, err)
	}
	if got := readTree(t, dir, planPath); got != edited {
		t.Errorf("accepted file changed: %q", got)
	}
	if got := readTree(t, dir, implementPath); got != string(f.shipped.files[implementPath].data) {
		t.Errorf("edited file = %q, want the shipped one", got)
	}
}

func TestRefreshCustomizations_NewerUF(t *testing.T) {
	setup := func(t *testing.T) (*fakeTools, string) {
		f, dir := supportedTools(t), t.TempDir()
		first, err := f.refresh(dir, false)
		if err != nil {
			t.Fatalf("first refresh: %v", err)
		}
		if !first {
			t.Fatalf("first refresh = %v, want true", first)
		}
		// The newer uf has other instructions and rules.
		writeTree(t, dir, implementPath, "new guardrails", 0o644)
		changeLock(t, dir, func(l *CustomizationLock) {
			l.Revision = 4
			l.InstructionsSHA256 = strings.Repeat("0", 64)
			l.Files[implementPath] = LockedFile{SHA256: sha256Hex([]byte("new guardrails"))}
		})
		return f, dir
	}
	for name, speckit := range map[string]string{"supported": "1.5.1", "unsupported": "1.4.9"} {
		t.Run(name, func(t *testing.T) {
			f, dir := setup(t)
			f.speckit = speckit
			before := treeContent(t, dir)
			ok, err := f.refresh(dir, false)
			if err != nil {
				t.Fatalf("refresh error = %v, want none", err)
			}
			if ok || !strings.Contains(f.out, "a newer uf wrote these files (revision 4, this uf has 3)") {
				t.Errorf("refresh = %v, %q; want nothing done and the newer uf named", ok, f.out)
			}
			if !maps.Equal(before, treeContent(t, dir)) {
				t.Error("files changed")
			}
		})
	}
	t.Run("forced over an edit", func(t *testing.T) {
		f, dir := setup(t)
		writeTree(t, dir, scriptPath, "edited", 0o755)
		if ok, err := f.refresh(dir, true); ok || err == nil || !strings.Contains(err.Error(), "upgrade uf first") {
			t.Errorf("refresh = %v, %v; want older files refused", ok, err)
		}
	})
}

// Files from a newer tool must not be replaced by older shipped ones.
func TestRefreshCustomizations_ShippedNeverDowngrades(t *testing.T) {
	f := supportedTools(t)
	dir := t.TempDir()
	first, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	if !first {
		t.Fatalf("first refresh = %v, want true", first)
	}
	changeLock(t, dir, func(l *CustomizationLock) { l.Source, l.Revision, l.SpeckitVersion = sourceModel, 0, "1.6.0" })
	before := treeContent(t, dir)
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if ok || !maps.Equal(before, treeContent(t, dir)) {
		t.Errorf("refresh = %v, want false and unchanged files", ok)
	}
}

func TestRefreshCustomizations_FallbackNamesVersions(t *testing.T) {
	f, dir := supportedTools(t), t.TempDir()
	f.speckit, f.missing = "1.4.8", ""
	ok, err := f.refresh(dir, false)
	if err != nil {
		t.Fatalf("refresh error = %v, want none", err)
	}
	if !ok || f.modelRuns() != 1 {
		t.Errorf("refresh = %v after %d model run(s), want true after one", ok, f.modelRuns())
	}
	want := "Speckit 1.4.8 and OpenSpec 1.14.1 are installed; this uf ships files for Speckit 1.5.1 and OpenSpec 1.14.1\n" +
		"  applying customizations with OpenCode (takes several minutes)"
	if !strings.Contains(f.out, want) {
		t.Errorf("output lacks %q:\n%s", want, f.out)
	}
	if s := inspectShipped(t, dir, f.speckit, f.openspec, f.shipped); s.Lock.Source != "model" || s.Lock.Revision != 0 {
		t.Errorf("lock = %+v, want source model", s.Lock)
	}

	f, dir = supportedTools(t), t.TempDir()
	f.speckit, f.missing, f.strict = "1.5.1-beta", "", true
	if ok, err := f.refresh(dir, false); ok || err == nil || !strings.Contains(err.Error(), "Speckit 1.5.1-beta") || f.modelRuns() != 0 {
		t.Errorf("strict refresh = %v, %v after %d model run(s); want an error and no model", ok, err, f.modelRuns())
	}
}

func TestCheckSupportedTools(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*fakeTools, string)
		want  string
	}{
		{"match", func(*fakeTools, string) {}, ""},
		{"both differ", func(f *fakeTools, _ string) { f.speckit, f.openspec = "1.4.8", "1.15.0" },
			"unsupported tool versions: Speckit 1.4.8 is installed, this uf supports 1.5.1; OpenSpec 1.15.0 is installed, this uf supports 1.14.1"},
		{"pre-release", func(f *fakeTools, _ string) { f.speckit = "1.5.1-beta" },
			"unsupported tool versions: Speckit 1.5.1-beta is installed, this uf supports 1.5.1"},
		{"missing", func(f *fakeTools, _ string) { f.missing = "openspec" },
			"unsupported tool versions: OpenSpec is not installed, this uf supports 1.14.1"},
		{"unreadable", func(f *fakeTools, _ string) { f.speckit = "unknown" }, "specify --version printed no version"},
		{"opted out", func(f *fakeTools, dir string) {
			f.speckit = "1.4.8"
			writeTree(f.t, dir, ".uf/config.yaml", "setup:\n  tools:\n    specify:\n      method: skip\n", 0o644)
		}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, dir := supportedTools(t), t.TempDir()
			f.missing = ""
			tt.setup(f, dir)
			err := CheckSupportedTools(CustomizationOptions{
				TargetDir: dir, shipped: f.shipped, ExecInDir: f.exec,
				LookPath: func(name string) (string, error) {
					if name == f.missing {
						return "", errors.New("not found")
					}
					return name, nil
				},
			})
			if tt.want == "" && err != nil || tt.want != "" && (err == nil || err.Error() != tt.want) {
				t.Errorf("CheckSupportedTools = %v, want %q", err, tt.want)
			}
		})
	}
}

// encodeSet renders a set the way ShippedDir holds it.
func encodeSet(t *testing.T, s *shippedSet) fstest.MapFS {
	t.Helper()
	m := &shippedManifest{
		SchemaVersion: 1, Revision: s.Revision, SpeckitVersion: s.Speckit, OpenSpecVersion: s.OpenSpec,
		InstructionsSHA256: s.instructionsSHA256, Files: map[string]shippedFile{},
	}
	fsys := fstest.MapFS{}
	for p, f := range s.files {
		mode := "0644"
		if f.mode&0o100 != 0 {
			mode = "0755"
		}
		m.Files[p] = shippedFile{SHA256: sha256Hex(f.data), Mode: mode}
		fsys[p] = &fstest.MapFile{Data: f.data}
	}
	data, err := m.encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	fsys[shippedManifestName] = &fstest.MapFile{Data: data}
	return fsys
}

func TestLoadShippedSet(t *testing.T) {
	f := newFakeTools(t)
	set := newShippedSet(f, 7)
	got, err := loadShippedSet(encodeSet(t, set))
	if err != nil {
		t.Fatalf("loadShippedSet: %v", err)
	}
	if got.SupportedTools != (SupportedTools{"1.5.1", "1.14.1", 7}) || got.instructionsSHA256 != set.instructionsSHA256 {
		t.Errorf("set = %+v, want the encoded versions, revision and hash", got.SupportedTools)
	}
	if len(got.files) != len(set.files) || got.files[scriptPath].mode != 0o755 || got.files[planPath].mode != 0o644 ||
		string(got.files[planPath].data) != string(set.files[planPath].data) {
		t.Errorf("files = %v, want the encoded files with their modes", slices.Sorted(maps.Keys(got.files)))
	}

	setField := func(key string, value any) func(*testing.T, fstest.MapFS) {
		return func(t *testing.T, fsys fstest.MapFS) {
			t.Helper()
			var m map[string]any
			if err := json.Unmarshal(fsys[shippedManifestName].Data, &m); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if value == nil {
				delete(m, key)
			} else {
				m[key] = value
			}
			data, err := json.Marshal(m)
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			fsys[shippedManifestName].Data = data
		}
	}
	entry := func(path, hash, mode string) func(*testing.T, fstest.MapFS) {
		return setField("files", map[string]any{path: map[string]string{"sha256": hash, "mode": mode}})
	}
	hash := strings.Repeat("a", 64)
	for name, tt := range map[string]struct {
		change func(*testing.T, fstest.MapFS)
		want   string
	}{
		"no manifest":              {func(_ *testing.T, m fstest.MapFS) { delete(m, shippedManifestName) }, "read shipped manifest"},
		"not JSON":                 {func(_ *testing.T, m fstest.MapFS) { m[shippedManifestName].Data = []byte("<<<") }, "parse shipped manifest"},
		"no schema version":        {setField("schema_version", nil), "schema_version is 0"},
		"newer schema version":     {setField("schema_version", 2), "schema_version is 2"},
		"no revision":              {setField("revision", nil), "invalid revision 0"},
		"negative revision":        {setField("revision", -1), "invalid revision -1"},
		"no Speckit version":       {setField("speckit_version", nil), "invalid speckit_version"},
		"range as a version":       {setField("openspec_version", "^1.14.1"), "invalid openspec_version"},
		"bad instructions hash":    {setField("instructions_sha256", "x"), "invalid instructions_sha256"},
		"no files":                 {setField("files", nil), "lists no files"},
		"absolute path":            {entry("/etc/passwd", hash, "0644"), `path "/etc/passwd"`},
		"parent path":              {entry("../x", hash, "0644"), `path "../x"`},
		"hidden parent path":       {entry("a/../../x", hash, "0644"), `path "a/../../x"`},
		"backslash path":           {entry(`..\x`, hash, "0644"), "is not a plain path"},
		"bad file hash":            {entry("x", "zz", "0644"), `invalid sha256 for "x"`},
		"bad mode":                 {entry("x", hash, "4755"), `invalid mode "4755"`},
		"missing file":             {func(_ *testing.T, m fstest.MapFS) { delete(m, planPath) }, planPath + " is missing"},
		"changed file":             {func(_ *testing.T, m fstest.MapFS) { m[planPath].Data = []byte("x") }, planPath + " does not match its sha256"},
		"file not in the manifest": {func(_ *testing.T, m fstest.MapFS) { m["extra"] = &fstest.MapFile{} }, "extra is not in the manifest"},
	} {
		fsys := encodeSet(t, set)
		tt.change(t, fsys)
		if got, err := loadShippedSet(fsys); err == nil || !strings.Contains(err.Error(), tt.want) || got != nil {
			t.Errorf("%s: got %v, %v; want nil and an error with %q", name, got, err, tt.want)
		}
	}
}

// The real shipped files: offline checks from design D8. Loading them
// already checks the file list and the hashes.
func TestShippedFiles_AreCurrent(t *testing.T) {
	set, err := embeddedShippedSet()
	if err != nil {
		t.Fatalf("load shipped files: %v", err)
	}
	if _, hash, err := customizationInstructions(); err != nil || hash != set.instructionsSHA256 {
		t.Errorf("shipped files are from other /uf.init instructions (%v); run make ship-spec-files", err)
	}
	customized := map[string][]byte{}
	for p, f := range set.files {
		if isCustomizable(p) {
			customized[p] = f.data
		}
		if isSpeckitScript(p) && string(fixScriptLint(f.data)) != string(f.data) {
			t.Errorf("%s lacks shellcheck fixes; run make ship-spec-files", p)
		}
		if strings.HasPrefix(p, ".specify/memory/") || strings.HasPrefix(p, "openspec/") {
			t.Errorf("%s belongs to each repo and must not be shipped", p)
		}
	}
	for _, p := range checkRules(customized) {
		t.Errorf("%s; run make ship-spec-files", p)
	}
	v, err := SupportedToolVersions()
	if err != nil {
		t.Fatalf("SupportedToolVersions: %v", err)
	}
	if v != set.SupportedTools {
		t.Errorf("SupportedToolVersions = %+v, want %+v", v, set.SupportedTools)
	}
}

func generateOptions(f *fakeTools, dir string) CustomizationOptions {
	return CustomizationOptions{
		TargetDir: dir, Stdout: io.Discard, ExecInDir: f.exec, shipped: f.shipped,
		LookPath: func(name string) (string, error) {
			if name == f.missing {
				return "", errors.New("not found")
			}
			return name, nil
		},
	}
}

func TestGenerateShippedFiles(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	got, changed, err := GenerateShippedFiles(generateOptions(f, dir))
	if err == nil || !strings.Contains(err.Error(), "source checkout") {
		t.Errorf("outside the checkout: error = %v, want it refused", err)
	}
	if got != (SupportedTools{}) {
		t.Errorf("outside the checkout: versions = %+v, want none", got)
	}
	if changed || f.modelRuns() != 0 {
		t.Errorf("outside the checkout: changed = %v after %d model run(s), want nothing done", changed, f.modelRuns())
	}
	writeTree(t, dir, ShippedDir+"/manifest.json", "{}", 0o644)
	writeTree(t, dir, ShippedDir+"/.opencode/commands/gone.md", "removed upstream", 0o644)

	if _, _, err := GenerateShippedFiles(generateOptions(f, dir)); err != nil {
		t.Fatalf("first generation: %v", err)
	}
	set, err := loadShippedSet(os.DirFS(filepath.Join(dir, ShippedDir)))
	if err != nil {
		t.Fatalf("the result does not load: %v", err)
	}
	if string(set.files[planPath].data) != stockText(planPath, "1.5.1")+goodText(planPath) || set.files[scriptPath].mode != 0o755 {
		t.Errorf("plan = %q, script mode %v; want the customized file and an executable", set.files[planPath].data, set.files[scriptPath].mode)
	}
	if _, ok := set.files["openspec/config.yaml"]; ok {
		t.Error("ships openspec/config.yaml, which belongs to each repo")
	}

	before := treeContent(t, dir)
	f.model = func(string) error { return errors.New("no credentials") }
	if _, _, err := GenerateShippedFiles(generateOptions(f, dir)); err == nil || !maps.Equal(before, treeContent(t, dir)) {
		t.Errorf("failed model run: error = %v, want an error and unchanged files", err)
	}
}

func TestGenerateShippedFiles_Revision(t *testing.T) {
	f, dir := newFakeTools(t), t.TempDir()
	writeTree(t, dir, ShippedDir+"/manifest.json", "{}", 0o644)
	for _, tt := range []struct {
		name, speckit string
		wantChanged   bool
		wantRevision  int
	}{
		{"first", "1.5.1", true, 1},
		{"same output", "1.5.1", false, 1},
		{"new Speckit", "1.6.0", true, 2},
	} {
		f.speckit = tt.speckit
		before := treeContent(t, dir)
		got, changed, err := GenerateShippedFiles(generateOptions(f, dir))
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if changed != tt.wantChanged {
			t.Errorf("%s: changed = %v, want %v", tt.name, changed, tt.wantChanged)
		}
		want := SupportedTools{Speckit: tt.speckit, OpenSpec: "1.14.1", Revision: tt.wantRevision}
		if got != want {
			t.Errorf("%s: versions = %+v, want %+v", tt.name, got, want)
		}
		if same := maps.Equal(before, treeContent(t, dir)); same == tt.wantChanged {
			t.Errorf("%s: files unchanged = %v, want %v", tt.name, same, !tt.wantChanged)
		}
	}
}

func TestCheckShippedFiles(t *testing.T) {
	change := func(path string, edit func(*stagedFile)) func(*fakeTools) {
		return func(f *fakeTools) {
			file := f.shipped.files[path]
			edit(&file)
			f.shipped.files[path] = file
		}
	}
	setData := func(old, new string) func(*stagedFile) {
		return func(s *stagedFile) { s.data = []byte(strings.Replace(string(s.data), old, new, 1)) }
	}
	for name, tt := range map[string]struct {
		change func(*fakeTools)
		want   []string
	}{
		"match":           {func(*fakeTools) {}, nil},
		"stock text lost": {change(planPath, setData("1. First step\n", "")), []string{planPath + `: stock line is missing or moved: "1. First step"`}},
		"script differs":  {change(scriptPath, setData("#!", "#")), []string{scriptPath + ": differs from the stock file"}},
		"mode differs":    {change(scriptPath, func(s *stagedFile) { s.mode = 0o644 }), []string{scriptPath + ": mode is 0644, stock has 0755"}},
		"not shipped":     {func(f *fakeTools) { delete(f.shipped.files, planPath) }, []string{planPath + ": not shipped"}},
		"not generated":   {change("extra", func(s *stagedFile) { s.data = []byte("x") }), []string{"extra: shipped, but not generated"}},
	} {
		f := supportedTools(t)
		tt.change(f)
		got, err := CheckShippedFiles(generateOptions(f, t.TempDir()))
		if err != nil {
			t.Fatalf("%s: error = %v, want none", name, err)
		}
		if !slices.Equal(got, tt.want) || f.modelRuns() != 0 {
			t.Errorf("%s: problems = %q after %d model run(s), want %q without one", name, got, f.modelRuns(), tt.want)
		}
		// CI has no OpenCode, and specify init insists on it otherwise.
		if !slices.ContainsFunc(f.calls, func(c string) bool {
			return strings.HasPrefix(c, "specify init ") && strings.Contains(c, "--ignore-agent-tools")
		}) {
			t.Errorf("%s: calls = %v, want specify init not to need OpenCode", name, f.calls)
		}
	}
	f := supportedTools(t)
	f.openspec = "1.15.0"
	if _, err := CheckShippedFiles(generateOptions(f, t.TempDir())); err == nil || !strings.Contains(err.Error(), "OpenSpec 1.15.0 is installed") {
		t.Errorf("other version: error = %v, want it refused", err)
	}
}

func TestSameGenerated(t *testing.T) {
	const old = `{"files": {"a": "1", "b": "2"}, "installed_at": "x", "tools": [{"id": "s", "updated_at": "x"}]}`
	for name, tt := range map[string]struct {
		path, content string
		want          bool
	}{
		"identical":       {"m.json", old, true},
		"times and order": {"m.json", `{"installed_at": "y", "tools": [{"updated_at": "y", "id": "s"}], "files": {"b": "2", "a": "1"}}`, true},
		"changed value":   {"m.json", strings.Replace(old, `"2"`, `"3"`, 1), false},
		"missing entry":   {"m.json", strings.Replace(old, `, "b": "2"`, "", 1), false},
		"invalid JSON":    {"m.json", "{", false},
		"not a JSON file": {"m.md", strings.Replace(old, `"x"`, `"y"`, 1), false},
	} {
		if got := sameGenerated(tt.path, []byte(old), []byte(tt.content)); got != tt.want {
			t.Errorf("%s: sameGenerated = %v, want %v", name, got, tt.want)
		}
	}
}

func TestCustomizationStatus_Origin(t *testing.T) {
	for name, tt := range map[string]struct {
		lock                 *CustomizationLock
		wantModel, wantOlder bool
	}{
		"no lock":        {nil, false, false},
		"from a model":   {&CustomizationLock{Source: sourceModel}, true, false},
		"without source": {&CustomizationLock{}, true, false},
		"older revision": {&CustomizationLock{Source: sourceShipped, Revision: 2}, false, true},
		"same revision":  {&CustomizationLock{Source: sourceShipped, Revision: 3}, false, false},
		"newer revision": {&CustomizationLock{Source: sourceShipped, Revision: 4}, false, false},
	} {
		s := &CustomizationStatus{Lock: tt.lock, SupportedTools: SupportedTools{Revision: 3}}
		if got := s.FromModel(); got != tt.wantModel {
			t.Errorf("%s: FromModel = %v, want %v", name, got, tt.wantModel)
		}
		if got := s.OlderRevision(); got != tt.wantOlder {
			t.Errorf("%s: OlderRevision = %v, want %v", name, got, tt.wantOlder)
		}
	}
}
