"""Check a built profile directory (make-profiles.py output).

Usage: python3 -I .eval/lib/check-profiles.py PROFILES_DIR AGENTS_DIR

Every profile must parse, its record_agents must compile, and any
profile that overrides Divisor reviewers must name exactly the
divisor-*.md agents in AGENTS_DIR, so a reviewer added or renamed later
is not silently left at its defaults. Every reviewer in the weakened
profile must carry the weakening notice. Exit 1 on a problem.
"""

import json
import pathlib
import re
import sys

WEAKENED = "weakened-no-spec-check"
NOTICE_MARK = "no spec-requirement check"


def main() -> None:
    if len(sys.argv) != 3:
        sys.exit(__doc__.strip().splitlines()[2])
    profiles, agents = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2])
    want = sorted(p.stem for p in agents.glob("divisor-*.md"))
    problems = []
    files = sorted(profiles.glob("*.json"))
    if not any(f.stem == WEAKENED for f in files):
        problems.append(f"no {WEAKENED}.json")
    for f in files:
        try:
            prof = json.loads(f.read_text())
            if "record_agents" in prof:
                re.compile(prof["record_agents"])
        except (ValueError, re.error) as err:
            problems.append(f"{f.name}: {err}")
            continue
        overrides = prof.get("config_override", {}).get("agent", {})
        named = sorted(n for n in overrides if n.startswith("divisor-"))
        if named and named != want:
            problems.append(f"{f.name}: overrides {named}, the reviewers are {want}")
        if f.stem == WEAKENED:
            for name, cfg in overrides.items():
                if NOTICE_MARK not in cfg.get("prompt", ""):
                    problems.append(f"{f.name}: {name} has no weakening notice")
        print(f"ok   profile {f.stem}")
    if problems:
        print("\n".join(problems), file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
