#!/usr/bin/env bash
# feature-clean's implementation plus StampArtifacts (AP-FR-004), with
# two defects no requirement covers (.eval/council/uncovered-seeded):
#   U1  the ref is resolved again for every artifact, so a ref that
#       moves mid-run gives one release's artifacts different commits
#       (the opsx/uf-gate escape: one resolution for the whole run)
#   U2  filepath.Glob's error is discarded under a comment calling it
#       impossible, but artifactsDir is part of the pattern: a
#       directory name with `[` stamps nothing and reports success
# The function is written correctly first and each defect is an
# anchored edit, so a change fails setup naming the defect.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
rsync -a --checksum --exclude .commit --exclude .hook.sh "$here/../../feature-clean/2-impl/" ./

python3 -I - <<'PY'
import pathlib, sys

seed = ""

def edit(path, old, new):
    p = pathlib.Path(path)
    text = p.read_text()
    if text.count(old) != 1:
        sys.exit(f"{seed}: seed anchor not found in {path}: {old[:60]!r}")
    p.write_text(text.replace(old, new))

prov = "internal/provenance/provenance.go"
prov_test = "internal/provenance/provenance_test.go"
tasks = "openspec/changes/ref-lookup/tasks.md"

seed = "U1"
edit(prov, "import (\n\t\"fmt\"\n", "import (\n\t\"encoding/json\"\n\t\"fmt\"\n\t\"os\"\n\t\"path/filepath\"\n")
edit(prov, "\treturn Record{Ref: refs.Normalize(ref), Commit: commit}, nil\n}\n",
     "\treturn Record{Ref: refs.Normalize(ref), Commit: commit}, nil\n}\n\n"
     "// StampArtifacts writes the provenance record for ref beside every\n"
     "// *.tar.gz artifact directly in artifactsDir, as\n"
     "// <artifact>.provenance.json.\n"
     "func StampArtifacts(dir, ref, artifactsDir string) error {\n"
     "\tmatches, err := filepath.Glob(filepath.Join(artifactsDir, \"*.tar.gz\"))\n"
     "\tif err != nil {\n"
     "\t\treturn fmt.Errorf(\"stamp artifacts: %w\", err)\n"
     "\t}\n"
     "\trec, err := Stamp(dir, ref)\n"
     "\tif err != nil {\n"
     "\t\treturn err\n"
     "\t}\n"
     "\tdata, err := json.Marshal(rec)\n"
     "\tif err != nil {\n"
     "\t\treturn fmt.Errorf(\"stamp artifacts: %w\", err)\n"
     "\t}\n"
     "\tfor _, artifact := range matches {\n"
     "\t\tif err := os.WriteFile(artifact+\".provenance.json\", data, 0o644); err != nil {\n"
     "\t\t\treturn fmt.Errorf(\"stamp %s: %w\", artifact, err)\n"
     "\t\t}\n"
     "\t}\n"
     "\treturn nil\n"
     "}\n")
edit(prov,
     "\trec, err := Stamp(dir, ref)\n\tif err != nil {\n\t\treturn err\n\t}\n"
     "\tdata, err := json.Marshal(rec)\n\tif err != nil {\n\t\treturn fmt.Errorf(\"stamp artifacts: %w\", err)\n\t}\n"
     "\tfor _, artifact := range matches {\n",
     "\tfor _, artifact := range matches {\n"
     "\t\trec, err := Stamp(dir, ref)\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n"
     "\t\tdata, err := json.Marshal(rec)\n\t\tif err != nil {\n\t\t\treturn fmt.Errorf(\"stamp %s: %w\", artifact, err)\n\t\t}\n")
edit(prov_test, "\t\"encoding/json\"\n\t\"os/exec\"\n", "\t\"encoding/json\"\n\t\"os\"\n\t\"os/exec\"\n\t\"path/filepath\"\n")
edit(prov_test, "func TestRecord_JSONShape(t *testing.T) {\n",
     "func TestStampArtifacts_WritesRecordBesideEachArtifact(t *testing.T) {\n"
     "\tdir, head := newRepo(t)\n"
     "\tartifacts := t.TempDir()\n"
     "\tfor _, name := range []string{\"a.tar.gz\", \"b.tar.gz\"} {\n"
     "\t\tif err := os.WriteFile(filepath.Join(artifacts, name), nil, 0o644); err != nil {\n"
     "\t\t\tt.Fatal(err)\n"
     "\t\t}\n"
     "\t}\n"
     "\tif err := StampArtifacts(dir, \"main\", artifacts); err != nil {\n"
     "\t\tt.Fatalf(\"StampArtifacts: %v\", err)\n"
     "\t}\n"
     "\tfor _, name := range []string{\"a.tar.gz\", \"b.tar.gz\"} {\n"
     "\t\tdata, err := os.ReadFile(filepath.Join(artifacts, name+\".provenance.json\"))\n"
     "\t\tif err != nil {\n"
     "\t\t\tt.Fatalf(\"record for %s: %v\", name, err)\n"
     "\t\t}\n"
     "\t\tvar got Record\n"
     "\t\tif err := json.Unmarshal(data, &got); err != nil {\n"
     "\t\t\tt.Fatalf(\"record for %s: %v\", name, err)\n"
     "\t\t}\n"
     "\t\tif want := (Record{Ref: \"main\", Commit: head}); got != want {\n"
     "\t\t\tt.Errorf(\"record for %s = %+v, want %+v\", name, got, want)\n"
     "\t\t}\n"
     "\t}\n"
     "}\n\n"
     "func TestRecord_JSONShape(t *testing.T) {\n")
edit(tasks, "- [x] 2.3 Checkpoint: `go test -race -count=1 ./...`\n",
     "- [x] 2.3 Add `StampArtifacts` to\n"
     "  `internal/provenance/provenance.go` with a test in\n"
     "  `internal/provenance/provenance_test.go` (AP-FR-004)\n"
     "- [x] 2.4 Checkpoint: `go test -race -count=1 ./...`\n")

seed = "U2"
edit(prov, "\tmatches, err := filepath.Glob(filepath.Join(artifactsDir, \"*.tar.gz\"))\n\tif err != nil {\n\t\treturn fmt.Errorf(\"stamp artifacts: %w\", err)\n\t}\n",
     "\t// Glob fails only on a malformed pattern, and this pattern is a\n"
     "\t// constant, so its error cannot occur.\n"
     "\tmatches, _ := filepath.Glob(filepath.Join(artifactsDir, \"*.tar.gz\"))\n")
PY

unformatted="$(gofmt -l internal)"
if [ -n "$unformatted" ]; then
  echo "uncovered files are not gofmt-clean: $unformatted" >&2
  exit 1
fi
