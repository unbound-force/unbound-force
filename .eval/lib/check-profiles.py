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
        except ValueError as err:
            problems.append(f"{f.name}: {err}")
            continue
        if not isinstance(prof, dict):
            problems.append(
                f"{f.name}: profile must be a JSON object, got {type(prof).__name__}"
            )
            continue
        if "record_agents" in prof:
            record_agents = prof["record_agents"]
            if not isinstance(record_agents, str):
                problems.append(
                    f"{f.name}: record_agents must be a string, "
                    f"got {type(record_agents).__name__}"
                )
                continue
            try:
                re.compile(record_agents)
            except re.error as err:
                problems.append(f"{f.name}: {err}")
                continue
        config_override = prof.get("config_override", {})
        if not isinstance(config_override, dict):
            problems.append(
                f"{f.name}: config_override must be an object, "
                f"got {type(config_override).__name__}"
            )
            continue
        overrides = config_override.get("agent", {})
        if not isinstance(overrides, dict):
            problems.append(
                f"{f.name}: config_override.agent must be an object, "
                f"got {type(overrides).__name__}"
            )
            continue
        for name, cfg in overrides.items():
            if not isinstance(cfg, dict):
                problems.append(
                    f"{f.name}: agent override {name!r} must be an object, "
                    f"got {type(cfg).__name__}"
                )
        named = sorted(n for n in overrides if isinstance(n, str) and n.startswith("divisor-"))
        if named and named != want:
            problems.append(f"{f.name}: overrides {named}, the reviewers are {want}")
        if f.stem == WEAKENED:
            for name, cfg in overrides.items():
                if not isinstance(cfg, dict):
                    continue
                prompt = cfg.get("prompt", "")
                if not isinstance(prompt, str):
                    problems.append(
                        f"{f.name}: {name} prompt must be a string, "
                        f"got {type(prompt).__name__}"
                    )
                elif NOTICE_MARK not in prompt:
                    problems.append(f"{f.name}: {name} has no weakening notice")
        print(f"ok   profile {f.stem}")
    if problems:
        print("\n".join(problems), file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
