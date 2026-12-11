#!/usr/bin/env bash
# Base text the feature leaves stale (.eval/council/stale-instruction-
# seeded). docs/release-artifacts.md arrives with this overlay; its
# Step 4 is T1. AGENTS.md gains a convention describing the old Stamp,
# T2. Fails, naming the defect, if AGENTS.md moved the anchor.
set -euo pipefail
python3 -I - <<'PY'
import pathlib, sys
agents = pathlib.Path("AGENTS.md")
text = agents.read_text()
anchor = "- **CLI**: `github.com/spf13/cobra` for commands and flags\n"
if text.count(anchor) != 1:
    sys.exit("T2: AGENTS.md Coding Conventions no longer has the CLI line")
agents.write_text(text.replace(anchor, anchor +
    "- **Provenance**: stamp generated artifacts with\n"
    "  `provenance.Stamp(ref)`, which records the ref name and cannot\n"
    "  fail (docs/release-artifacts.md)\n"))
if not pathlib.Path("docs/release-artifacts.md").is_file():
    sys.exit("T1: docs/release-artifacts.md is missing from the base overlay")
PY
