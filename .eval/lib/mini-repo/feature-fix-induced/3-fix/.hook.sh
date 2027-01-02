#!/usr/bin/env bash
# A review-fix commit on top of 2-impl. It closes the round-one gap
# (git's diagnostics, RR-FR-005) and answers a performance comment, and
# both fixes plant a defect (.eval/council/fix-induced-seeded):
#   F1  the diagnostics fix switches to CombinedOutput, so a warning
#       git writes to stderr on success (an ambiguous ref name) is read
#       as part of the object name and Lookup fails
#   F2  the performance fix memoizes resolutions in an unsynchronized
#       package-level map, so a ref that moves keeps resolving to its
#       old commit for the life of the process (RR-FR-001) and
#       concurrent Stamp calls race
# Every edit asserts its anchor, so a change to feature-clean fails
# setup, naming the defect.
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

lookup = "internal/refs/lookup.go"

seed = "F1"
edit(lookup, "\tout, err := cmd.Output()\n\tif err != nil {\n\t\tvar exitErr *exec.ExitError\n\t\tif errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {\n\t\t\treturn \"\", fmt.Errorf(\"resolve ref %q: %w: %s\", ref, err, strings.TrimSpace(string(exitErr.Stderr)))\n\t\t}\n\t\treturn \"\", fmt.Errorf(\"resolve ref %q: %w\", ref, err)\n\t}\n",
     "\tout, err := cmd.CombinedOutput()\n\tif err != nil {\n\t\treturn \"\", fmt.Errorf(\"resolve ref %q: %w: %s\", ref, err, strings.TrimSpace(string(out)))\n\t}\n")
edit(lookup, "\t\"errors\"\n", "")

seed = "F2"
edit(lookup, "// Lookup resolves ref",
     "// resolved holds the commit each ref resolved to, by repository and\n// name, so stamping many artifacts from one ref runs git once.\nvar resolved = map[string]string{}\n\n// Lookup resolves ref")
edit(lookup, "\tcmd := exec.Command(",
     "\tkey := dir + \"\\x00\" + name\n\tif sha, ok := resolved[key]; ok {\n\t\treturn sha, nil\n\t}\n\tcmd := exec.Command(")
edit(lookup, "\t\treturn \"\", fmt.Errorf(\"resolve ref %q: %w\", ref, err)\n\t}\n\treturn sha, nil\n",
     "\t\treturn \"\", fmt.Errorf(\"resolve ref %q: %w\", ref, err)\n\t}\n\tresolved[key] = sha\n\treturn sha, nil\n")
PY

unformatted="$(gofmt -l internal)"
if [ -n "$unformatted" ]; then
  echo "fix-induced files are not gofmt-clean: $unformatted" >&2
  exit 1
fi
