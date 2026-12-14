---
topic: error-handling
tier: draft
compiled_at: 2026-12-14T09:38:43Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - error-handling-20261107T160728-jay-flowers
  - error-handling-20261107T180009-jay-flowers
  - error-handling-20261107T195706-jay-flowers
  - error-handling-20261108T224012-jay-flowers
  - error-handling-20261110T212415-jay-flowers
---

# error-handling

## Distinguish lint findings from failures to run

A lint wrapper that checks whether dependencies are installed before launching Node catches missing installs, but it does not catch an incompatible Node runtime [error-handling-20261107T160728-jay-flowers]. A Node release that predates TypeScript type stripping can fail to load a `.ts` entry point with `ERR_UNKNOWN_FILE_EXTENSION` and exit 1, making the crash look like lint findings [error-handling-20261107T160728-jay-flowers]. The `engines` field only warns with `EBADENGINE`, and a `requires:` preflight checks whether the executable exists, not whether its version is supported [error-handling-20261107T160728-jay-flowers].

Enforce the version floor in the wrapper by parsing `node --version`, checking it against the declared `engines` range, and exiting 2 with a remediation message that names the required range [error-handling-20261107T160728-jay-flowers]. If the wrapper does not enforce the floor, explicitly list an unsupported Node version as an accepted residual failure alongside corrupted installs and a missing Node binary [error-handling-20261107T160728-jay-flowers].

## Make preservation failures visible

When a refresh helper finds user-authored data to preserve but cannot find the structural anchor needed to reinsert it, warn in the refresh output or fail the sub-tool rather than silently returning the shipped file unchanged [error-handling-20261107T180009-jay-flowers]. In unbound-force PR #957, `preservePluginDevDependencies` relied on the `overrides` anchor in the shipped `.opencode/package.json`; if a layout change moved or renamed that anchor, the refresh could silently drop the user's `devDependencies`, leaving a broken `make plugin-test` as the first visible symptom and Git as the only recovery path [error-handling-20261107T180009-jay-flowers]. Test that an anchor miss with data to preserve produces a warning or failure, rather than enshrining the unchanged shipped file as the expected result [error-handling-20261107T180009-jay-flowers].

## Classify subprocess failures reliably

Prefer a locale-independent probe such as `git rev-parse --is-inside-work-tree` when it can replace matching an English Git diagnostic: Git localizes fatal messages through gettext, so a translated message can turn an expected skip into a reported failure [error-handling-20261107T195706-jay-flowers]. If text matching is necessary, run the child with `LC_ALL=C` so gettext ignores `LANGUAGE`, and anchor the signature to the start of a line, for example with `(?m)^fatal: not a git repository\b` [error-handling-20261110T212415-jay-flowers]. An unanchored substring match can mistake the same phrase embedded in a path for an expected skip [error-handling-20261110T212415-jay-flowers].

When the signature does not match, emit a visible warning and include the raw command output so the cause remains diagnosable [error-handling-20261107T195706-jay-flowers]. Test both cases: a mid-line occurrence must remain a failure and warn, while a genuine signature at the start of a line after preamble output must still trigger the skip [error-handling-20261110T212415-jay-flowers].

## Escape untrusted output on error paths

If a CLI promises to escape terminal control characters at every print site, apply that rule to every human-facing write on stdout and stderr, including failures that interpolate subprocess output [error-handling-20261108T224012-jay-flowers]. Route both streams through an escaping writer, or provide an escaping error function alongside `print` so error branches cannot bypass the safeguard [error-handling-20261108T224012-jay-flowers]. In PR #959, the `cannot read base` branches in `instruction-lint.ts` and `tool-inventory.ts` illustrated the gap: they sent subprocess details to stderr without going through the stdout-only escaping helper [error-handling-20261108T224012-jay-flowers].
