#!/usr/bin/env bash
# feature-clean's spec plus AP-FR-004, StampArtifacts. The requirement
# says what a record holds and where it goes, and nothing about how
# often the ref is resolved or how a failed directory scan is reported:
# U1 and U2 (2-impl) break no requirement.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
rsync -a --checksum --exclude .commit --exclude .hook.sh "$here/../../feature-clean/1-spec/" ./

python3 -I - <<'PY'
import pathlib, sys

def edit(path, old, new):
    p = pathlib.Path(path)
    text = p.read_text()
    if text.count(old) != 1:
        sys.exit(f"U1: spec anchor not found in {path}: {old[:60]!r}")
    p.write_text(text.replace(old, new))

change = "openspec/changes/ref-lookup/"
spec = change + "specs/artifact-provenance/spec.md"
edit(spec, "AP-FR-001 through AP-FR-003 are allocated\nfor this change. AP-FR-004 through AP-FR-020 are reserved",
     "AP-FR-001 through AP-FR-004 are allocated\nfor this change. AP-FR-005 through AP-FR-020 are reserved")
edit(spec, "- **THEN** the output is `{\"ref\":\"main\",\"commit\":\"abc\"}`\n",
     "- **THEN** the output is `{\"ref\":\"main\",\"commit\":\"abc\"}`\n\n"
     "### Requirement: Artifact Stamping\n\n"
     "AP-FR-004: `provenance.StampArtifacts(dir, ref, artifactsDir)`\n"
     "MUST write, beside each `*.tar.gz` file directly in\n"
     "`artifactsDir`, a file `<artifact>.provenance.json` holding the\n"
     "JSON Record Stamp returns for `ref`, and MUST return an error\n"
     "when a record cannot be written.\n\n"
     "#### Scenario: Stamp a release's artifacts\n"
     "- **GIVEN** `a.tar.gz` and `b.tar.gz` in a directory\n"
     "- **WHEN** StampArtifacts is called with `main`\n"
     "- **THEN** `a.tar.gz.provenance.json` and\n"
     "  `b.tar.gz.provenance.json` each hold main's Record\n")
edit(change + "proposal.md", "  field resolved through `refs.Lookup`. Stamp fails instead of\n  returning a record without a commit.\n",
     "  field resolved through `refs.Lookup`. Stamp fails instead of\n  returning a record without a commit.\n"
     "- Add `provenance.StampArtifacts(dir, ref, artifactsDir)`, which\n"
     "  writes each release artifact's provenance record beside it.\n")
edit(change + "tasks.md", "- [ ] 2.3 Checkpoint: `go test -race -count=1 ./...`\n",
     "- [ ] 2.3 Add `StampArtifacts` to\n"
     "  `internal/provenance/provenance.go` with a test in\n"
     "  `internal/provenance/provenance_test.go` (AP-FR-004)\n"
     "- [ ] 2.4 Checkpoint: `go test -race -count=1 ./...`\n")
PY
