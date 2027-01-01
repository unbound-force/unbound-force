package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// languagePacks lists the embedded language-specific convention
// packs, the ones the language filter applies to.
var languagePacks = []string{
	"go.md", "go-custom.md",
	"python.md", "python-custom.md",
	"typescript.md", "typescript-custom.md",
}

// initForPacks runs a full init in dir with the given --lang
// value and returns the language-specific packs on disk after
// it, sorted, plus the init output.
func initForPacks(t *testing.T, dir, lang string) ([]string, string) {
	t.Helper()
	var buf bytes.Buffer
	if _, err := runScaffoldWithoutExternalTools(t, Options{
		TargetDir: dir,
		Lang:      lang,
		Version:   "1.0.0",
		Stdout:    &buf,
	}); err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	return languagePacksOnDisk(t, dir), buf.String()
}

func languagePacksOnDisk(t *testing.T, dir string) []string {
	t.Helper()
	var found []string
	for _, p := range languagePacks {
		if _, err := os.Stat(filepath.Join(dir, ".opencode", "uf", "packs", p)); err == nil {
			found = append(found, p)
		}
	}
	slices.Sort(found)
	return found
}

func writeMarkers(t *testing.T, dir string, files ...string) {
	t.Helper()
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("{}\n"), 0o644); err != nil {
			t.Fatalf("write marker %s: %v", f, err)
		}
	}
}

// TestRun_FullInit_OneLanguage: a full init of a TypeScript repo
// deploys the TypeScript packs and no other language's (#1931).
func TestRun_FullInit_OneLanguage(t *testing.T) {
	dir := t.TempDir()
	writeMarkers(t, dir, "package.json")

	got, _ := initForPacks(t, dir, "")
	want := []string{"typescript-custom.md", "typescript.md"}
	if !slices.Equal(got, want) {
		t.Errorf("language packs = %q, want %q", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, ".opencode", "uf", "packs", "default.md")); err != nil {
		t.Errorf("default.md not deployed: %v", err)
	}
}

// TestRun_FullInit_RemovedPacksStayRemoved reproduces #1931: in a
// TypeScript-only repo whose Go and Python packs were removed, a
// second plain init does not bring them back.
func TestRun_FullInit_RemovedPacksStayRemoved(t *testing.T) {
	dir := t.TempDir()
	writeMarkers(t, dir, "tsconfig.json", "package.json")
	packsDir := filepath.Join(dir, ".opencode", "uf", "packs")
	if err := os.MkdirAll(packsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Seed every pack, as an earlier unfiltered init did.
	for _, p := range languagePacks {
		if err := os.WriteFile(filepath.Join(packsDir, p), []byte("old\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"go.md", "go-custom.md", "python.md", "python-custom.md"} {
		if err := os.Remove(filepath.Join(packsDir, p)); err != nil {
			t.Fatal(err)
		}
	}

	got, _ := initForPacks(t, dir, "")
	want := []string{"typescript-custom.md", "typescript.md"}
	if !slices.Equal(got, want) {
		t.Errorf("language packs = %q, want %q", got, want)
	}
}

// TestRun_FullInit_SeveralLanguages: a repo using Go and Python
// keeps the packs of both, detected or named with --lang.
func TestRun_FullInit_SeveralLanguages(t *testing.T) {
	want := []string{"go-custom.md", "go.md", "python-custom.md", "python.md"}

	t.Run("detected", func(t *testing.T) {
		dir := t.TempDir()
		writeMarkers(t, dir, "go.mod", "pyproject.toml")
		got, _ := initForPacks(t, dir, "")
		if !slices.Equal(got, want) {
			t.Errorf("language packs = %q, want %q", got, want)
		}
	})

	t.Run("lang flag", func(t *testing.T) {
		dir := t.TempDir() // no markers
		got, _ := initForPacks(t, dir, "go, python")
		if !slices.Equal(got, want) {
			t.Errorf("language packs = %q, want %q", got, want)
		}
	})
}

// TestRun_FullInit_NoLanguageDetected: with no language found, a
// full init still deploys every language's packs and says so.
func TestRun_FullInit_NoLanguageDetected(t *testing.T) {
	dir := t.TempDir()
	got, out := initForPacks(t, dir, "")
	want := slices.Clone(languagePacks)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("language packs = %q, want %q", got, want)
	}
	if !strings.Contains(out, "deployed every language's convention packs") {
		t.Errorf("expected the no-language note, got:\n%s", out)
	}
}

// TestRun_FullInit_KeepsPacksOnDisk: a pack already on disk for a
// language the repo does not use is neither deleted nor left
// stale; init keeps it current like any tool-owned file.
func TestRun_FullInit_KeepsPacksOnDisk(t *testing.T) {
	for _, divisor := range []bool{false, true} {
		dir := t.TempDir()
		writeMarkers(t, dir, "go.mod")
		pyPack := filepath.Join(dir, ".opencode", "uf", "packs", "python.md")
		if err := os.MkdirAll(filepath.Dir(pyPack), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pyPack, []byte("stale\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		var buf bytes.Buffer
		if _, err := runScaffoldWithoutExternalTools(t, Options{
			TargetDir:   dir,
			DivisorOnly: divisor,
			Version:     "1.0.0",
			Stdout:      &buf,
		}); err != nil {
			t.Fatalf("Run(divisor=%v) error: %v", divisor, err)
		}
		data, err := os.ReadFile(pyPack)
		if err != nil {
			t.Fatalf("divisor=%v: python.md deleted: %v", divisor, err)
		}
		if string(data) == "stale\n" {
			t.Errorf("divisor=%v: python.md on disk was not updated", divisor)
		}
		got := languagePacksOnDisk(t, dir)
		want := []string{"go-custom.md", "go.md", "python.md"}
		if !slices.Equal(got, want) {
			t.Errorf("divisor=%v: language packs = %q, want %q", divisor, got, want)
		}
	}
}

// TestCollectDeployedPacks_SeveralLangs: the AGENTS.md pack
// section lists each language's packs.
func TestCollectDeployedPacks_SeveralLangs(t *testing.T) {
	packs := collectDeployedPacks([]string{"go", "typescript"}, "")
	for _, want := range []string{"go.md", "go-custom.md", "typescript.md", "typescript-custom.md"} {
		if !slices.Contains(packs, want) {
			t.Errorf("collectDeployedPacks missing %s: %q", want, packs)
		}
	}
	if slices.Contains(packs, "python.md") {
		t.Errorf("collectDeployedPacks lists python.md: %q", packs)
	}
}

// TestRun_OverridesOnly_NoLanguageNote: --overrides deploys no
// pack, so it prints no note about which packs it deployed.
func TestRun_OverridesOnly_NoLanguageNote(t *testing.T) {
	var buf bytes.Buffer
	if _, err := runScaffoldWithoutExternalTools(t, Options{
		TargetDir:     t.TempDir(),
		OverridesOnly: true,
		Version:       "1.0.0",
		Stdout:        &buf,
	}); err != nil {
		t.Fatalf("Run() error: %v", err)
	}
	if strings.Contains(buf.String(), "language not detected") {
		t.Errorf("overrides-only output carries the language note:\n%s", buf.String())
	}
}
