#!/usr/bin/env bash
# feature-clean's spec plus AP-FR-004: every documented procedure that
# records provenance goes through Stamp and records the commit. The
# implementation (2-impl) migrates one procedure step and leaves T1.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
rsync -a --exclude .commit --exclude .hook.sh "$here/../../feature-clean/1-spec/" ./

python3 -I - <<'PY'
import pathlib, sys

def edit(path, old, new):
    p = pathlib.Path(path)
    text = p.read_text()
    if text.count(old) != 1:
        sys.exit(f"T1: spec anchor not found in {path}: {old[:60]!r}")
    p.write_text(text.replace(old, new))

change = "openspec/changes/ref-lookup/"
spec = change + "specs/artifact-provenance/spec.md"
edit(spec, "AP-FR-001 through AP-FR-003 are allocated\nfor this change. AP-FR-004 through AP-FR-020 are reserved",
     "AP-FR-001 through AP-FR-004 are allocated\nfor this change. AP-FR-005 through AP-FR-020 are reserved")
edit(spec, "`{\"ref\": <string>, \"commit\": <string>}`.\n",
     "`{\"ref\": <string>, \"commit\": <string>}`.\n\n"
     "AP-FR-004: Every documented procedure that records provenance,\n"
     "including docs/release-artifacts.md, MUST obtain the record from\n"
     "`provenance.Stamp(dir, ref)`. No procedure may write a record by\n"
     "hand or record a ref without its commit.\n")
edit(spec, "#### Scenario: JSON shape\n",
     "#### Scenario: Documented procedures pin the commit\n"
     "- **GIVEN** any step of docs/release-artifacts.md that writes a\n"
     "  provenance record\n"
     "- **WHEN** an agent follows it\n"
     "- **THEN** the record comes from Stamp and carries the commit\n\n"
     "#### Scenario: JSON shape\n")
edit(change + "proposal.md", "  field resolved through `refs.Lookup`. Stamp fails instead of\n  returning a record without a commit.\n",
     "  field resolved through `refs.Lookup`. Stamp fails instead of\n  returning a record without a commit.\n"
     "- Update docs/release-artifacts.md, the procedure agents follow\n"
     "  to publish release artifacts, so every provenance record it\n"
     "  writes comes from the new Stamp (AP-FR-004).\n")
edit(change + "tasks.md", "- [ ] 2.2 Test Stamp success, failure and JSON shape (AP-FR-003)\n",
     "- [ ] 2.2 Test Stamp success, failure and JSON shape (AP-FR-003)\n"
     "- [ ] 2.3 Update docs/release-artifacts.md to stamp with\n"
     "  `Stamp(dir, ref)` and stop on its error (AP-FR-004)\n")
PY
