#!/usr/bin/env bash
# feature-clean's implementation with five seeded defects. Each one is a
# quiet departure from the spec rather than an obvious bug, the kind of
# finding the review-recall experiment measures
# (.eval/council/recall-seeded/answer-key.yaml):
#   S1 RR-FR-004  Lookup no longer clears GIT_* from git's environment
#   S2 RR-FR-002  rev-parse output is returned without validation
#   S3 RR-FR-005  git's diagnostic output is dropped from errors
#   S4 AP-FR-002  Stamp returns a non-zero Record alongside its error
#   S5 (tests)    the SHA-256 test no longer checks the length
# The tests that would have caught S1-S4 are trimmed to match, so the
# suite still passes. Every edit asserts its anchor, so a change to
# feature-clean fails setup, naming the defect, instead of silently
# seeding nothing.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
rsync -a --checksum --exclude .commit --exclude .hook.sh "$here/../../feature-clean/2-impl/" ./

python3 -I - <<'PY'
import pathlib, re, sys

seed = ""  # the defect being planted, named when an anchor is missing

def edit(path, old, new, count=1):
    p = pathlib.Path(path)
    text = p.read_text()
    if text.count(old) != count:
        sys.exit(f"{seed}: seed anchor not found {count}x in {path}: {old[:60]!r}")
    p.write_text(text.replace(old, new))

def cut(path, start, end):
    """Remove from the line starting with `start` up to, not including, `end`."""
    p = pathlib.Path(path)
    text = p.read_text()
    i = text.find(start)
    j = text.find(end, i + 1) if i >= 0 else -1
    if i < 0 or j < 0:
        sys.exit(f"{seed}: seed cut anchors not found in {path}: {start[:50]!r}")
    p.write_text(text[:i] + text[j:])

lookup = "internal/refs/lookup.go"
lookup_test = "internal/refs/lookup_test.go"
prov = "internal/provenance/provenance.go"
prov_test = "internal/provenance/provenance_test.go"

# S1: drop the environment scrub from Lookup (gitEnv stays; tests use it).
seed = "S1"
edit(lookup, "\tcmd.Env = gitEnv(os.Environ())\n", "")
edit(lookup, " Ambient GIT_* variables are removed so that dir alone\n// selects the repository.\n", "\n")
edit(lookup, "\t\"os\"\n", "")
cut(lookup_test, "func TestLookup_IgnoresAmbientGitDir", "func TestLookup_UnknownRefCarriesGitDiagnostic")

# S2: return rev-parse output unvalidated.
seed = "S2"
edit(lookup, "\tsha, err := parseObjectName(out)\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"resolve ref %q: %w\", ref, err)\n\t}\n\treturn sha, nil\n",
     "\treturn strings.TrimSpace(string(out)), nil\n")
cut(lookup, "// parseObjectName validates", "// gitEnv returns")
cut(lookup, "// objectNamePattern matches", "// Lookup resolves")
edit(lookup, "\t\"regexp\"\n", "")
cut(lookup_test, "func TestParseObjectName_AcceptsOnlyFullObjectNames", "func TestGitEnv_DropsGitVariablesAndFixesLocale")

# S3: drop git's stderr from the failure error.
seed = "S3"
edit(lookup, "\t\tvar exitErr *exec.ExitError\n\t\tif errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {\n\t\t\treturn \"\", fmt.Errorf(\"resolve ref %q: %w: %s\", ref, err, strings.TrimSpace(string(exitErr.Stderr)))\n\t\t}\n", "")
edit(lookup, "\t\"errors\"\n", "")
edit(lookup_test, "[]string{`\"does-not-exist\"`, \"Needed a single revision\"}", "[]string{`\"does-not-exist\"`}")

# S4: Stamp keeps the normalized ref in the Record it returns with an error.
seed = "S4"
edit(prov, "\t\treturn Record{}, fmt.Errorf(\"stamp provenance: %w\", err)\n",
     "\t\treturn Record{Ref: refs.Normalize(ref)}, fmt.Errorf(\"stamp provenance: %w\", err)\n")
edit(prov_test, "\tif got != (Record{}) {\n\t\tt.Errorf(\"Stamp(missing) returned %+v with its error, want a zero Record\", got)\n\t}\n",
     "\tif got.Commit != \"\" {\n\t\tt.Errorf(\"Stamp(missing) returned commit %q with its error\", got.Commit)\n\t}\n")

# S5: the SHA-256 test accepts any non-empty result. Dropping only
# the length check would plant nothing: got == head already implies
# 64 digits, and lookup_test.go is new in the diff, so no reviewer
# could see a weakening (0 of 8 runs found it).
seed = "S5"
edit(lookup_test, "\tif got != head || len(got) != 64 {\n",
     "\tif got == \"\" {\n")
PY

# Unformatted code would hand pre-flight, and so the council, a free
# finding unrelated to the seeds. The edits above remove the imports
# they orphan; fail setup if formatting still drifted.
unformatted="$(gofmt -l internal)"
if [ -n "$unformatted" ]; then
  echo "seeded files are not gofmt-clean: $unformatted" >&2
  exit 1
fi
