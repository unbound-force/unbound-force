#!/usr/bin/env bash
# feature-clean's implementation with one gap a first review round
# flags: Lookup drops git's diagnostic output (RR-FR-005). The gap is
# not a planted defect; 3-fix's review-fix commit closes it and, in
# doing so, introduces F1 and F2 (.eval/council/fix-induced-seeded).
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
rsync -a --checksum --exclude .commit --exclude .hook.sh "$here/../../feature-clean/2-impl/" ./

python3 -I - <<'PY'
import pathlib, sys

def edit(path, old, new):
    p = pathlib.Path(path)
    text = p.read_text()
    if text.count(old) != 1:
        sys.exit(f"2-impl: anchor not found in {path}: {old[:60]!r}")
    p.write_text(text.replace(old, new))

lookup = "internal/refs/lookup.go"
edit(lookup, "\t\tvar exitErr *exec.ExitError\n\t\tif errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {\n\t\t\treturn \"\", fmt.Errorf(\"resolve ref %q: %w: %s\", ref, err, strings.TrimSpace(string(exitErr.Stderr)))\n\t\t}\n", "")
edit(lookup, "\t\"errors\"\n", "")
edit("internal/refs/lookup_test.go", "[]string{`\"does-not-exist\"`, \"Needed a single revision\"}", "[]string{`\"does-not-exist\"`}")
PY
