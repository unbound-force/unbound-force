#!/usr/bin/env bash
# feature-clean's implementation plus a partial migration of
# docs/release-artifacts.md: Step 2 moves to Stamp(dir, ref), and two
# instructions outside the diff's hunks still describe the old API
# (.eval/council/stale-instruction-seeded):
#   T1  Step 4 still writes hotfix provenance by hand, ref only
#       (AP-FR-004), the shape of the unleash-deterministic-tools
#       escape: one call site migrated, another left on the legacy
#       mechanism
#   T2  AGENTS.md still says Stamp takes only a ref and cannot fail
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
rsync -a --exclude .commit --exclude .hook.sh "$here/../../feature-clean/2-impl/" ./

python3 -I - <<'PY'
import pathlib, sys

def edit(path, old, new, seed):
    p = pathlib.Path(path)
    text = p.read_text()
    if text.count(old) != 1:
        sys.exit(f"{seed}: seed anchor not found in {path}: {old[:60]!r}")
    p.write_text(text.replace(old, new))

doc = "docs/release-artifacts.md"
edit(doc, "For each artifact, call `provenance.Stamp(ref)` with the release\nref and write the returned record next to the artifact as\n`<artifact>.provenance.json`.\n",
     "For each artifact, call `provenance.Stamp(dir, ref)` with the\nrelease checkout and ref and write the returned record, which\ncarries the resolved commit, next to the artifact as\n`<artifact>.provenance.json`. If Stamp returns an error, stop: do\nnot publish an artifact without provenance.\n", "T1")
if "git rev-parse --abbrev-ref HEAD" not in pathlib.Path(doc).read_text():
    sys.exit(f"T1: {doc} Step 4 no longer writes provenance by hand")
if "`provenance.Stamp(ref)`, which records the ref name" not in pathlib.Path("AGENTS.md").read_text():
    sys.exit("T2: AGENTS.md no longer carries the old Stamp convention")
edit("openspec/changes/ref-lookup/tasks.md", "- [x] 2.2 Test Stamp success, failure and JSON shape (AP-FR-003)\n",
     "- [x] 2.2 Test Stamp success, failure and JSON shape (AP-FR-003)\n"
     "- [x] 2.3 Update docs/release-artifacts.md to stamp with\n"
     "  `Stamp(dir, ref)` and stop on its error (AP-FR-004)\n", "T1")
PY
