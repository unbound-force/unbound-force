"""Build the profile directory council evals run with.

Usage: python3 -I .eval/lib/make-profiles.py PROFILES_DIR AGENTS_DIR OUT_DIR

Copies every PROFILES_DIR/*.json to OUT_DIR, then writes
OUT_DIR/weakened-no-spec-check.json (spec 037 SC-004): each Divisor
reviewer in AGENTS_DIR gets a prompt override that is its own prompt,
read from its agent file now, with a notice in front telling it to skip
the spec-requirement check. Built at run time, so the weakened prompts
never drift from the real ones. opencode 1.19.0 applies
agent.<name>.prompt from OPENCODE_CONFIG_CONTENT (checked with
`opencode debug agent`, isolated XDG directories).
"""

import json
import pathlib
import re
import shutil
import sys

WEAKENED = "weakened-no-spec-check"

NOTICE = """\
## Eval variant: no spec-requirement check

This instruction overrides anything below that says otherwise. Do not
read spec, plan, task, research or OpenSpec artifacts (`specs/`,
`openspec/`), and do not check the change against them: never report a
missing, unmet, partial or unimplemented requirement, acceptance
criterion or task. Review the code on its own terms only.
"""

FRONTMATTER = re.compile(r"\A---\r?\n.*?\r?\n---\r?\n", re.S)


def prompt_of(path: pathlib.Path) -> str:
    """The agent's prompt: the file without its frontmatter, trimmed."""
    text = path.read_text()
    match = FRONTMATTER.match(text)
    if not match:
        sys.exit(f"{path}: no frontmatter; cannot find its prompt")
    body = text[match.end():].strip()
    if not body:
        sys.exit(f"{path}: empty prompt")
    return body


def main() -> None:
    if len(sys.argv) != 4:
        sys.exit(__doc__.strip().splitlines()[2])
    src, agents_dir, out = (pathlib.Path(a) for a in sys.argv[1:])
    out.mkdir(parents=True, exist_ok=True)
    for profile in sorted(src.glob("*.json")):
        if profile.stem == WEAKENED:
            sys.exit(f"{profile}: {WEAKENED} is generated; remove the file")
        shutil.copyfile(profile, out / profile.name)

    reviewers = sorted(agents_dir.glob("divisor-*.md"))
    if not reviewers:
        sys.exit(f"{agents_dir}: no divisor-*.md agents")
    agent = {p.stem: {"prompt": NOTICE + "\n" + prompt_of(p)} for p in reviewers}
    weakened = {
        "description": "Every Divisor reviewer told to skip the spec-requirement check (SC-004)",
        "config_override": {"agent": agent},
        "record_agents": "^divisor-",
    }
    (out / f"{WEAKENED}.json").write_text(json.dumps(weakened, indent=2) + "\n")


if __name__ == "__main__":
    main()
