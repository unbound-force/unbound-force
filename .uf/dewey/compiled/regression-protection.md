---
topic: regression-protection
tier: draft
compiled_at: 2026-12-14T09:51:36Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - regression-protection-20261104T224939-jay-flowers
  - regression-protection-20261105T191454-jay-flowers
  - regression-protection-20261105T195342-jay-flowers
  - regression-protection-20261106T200306-jay-flowers
  - regression-protection-20261107T195709-jay-flowers
---

# regression-protection

## Guard against ignored artifacts

When a change stops shipping an artifact and adds a gitignore line for it, move the one-time absence check into the recipe that produces it: chain `test ! -f <artifact>` after the producing command so the recipe fails if the file returns [regression-protection-20261104T224939-jay-flowers]. The ignore entry hides exactly this regression from `git status`, so a clean working tree is no longer evidence that the recipe left no artifact behind [regression-protection-20261104T224939-jay-flowers].

## Test parity across execution surfaces

When a verification-critical pin is duplicated across execution surfaces, write a test that parses the pin from both files and fails if the values differ; reciprocal “keep in sync” comments do not detect drift [regression-protection-20261105T191454-jay-flowers, regression-protection-20261105T195342-jay-flowers, regression-protection-20261106T200306-jay-flowers]. In unbound-force, this applies to the Makefile’s `PLUGIN_TEST_NPM` and the inline npm pin in the `osv_plugin_transitive` job in `.github/workflows/ci_security.yml` [regression-protection-20261105T195342-jay-flowers, regression-protection-20261106T200306-jay-flowers]. Reuse the repository’s executable canonical-to-mirror checks, such as its embedded-asset comparisons and provenance-to-manifest cross-checks [regression-protection-20261105T195342-jay-flowers, regression-protection-20261106T200306-jay-flowers].

## Re-audit coverage at final head

Re-run the enumeration grep after the last commit in a fix series, and support any claim that a surface is the *only* unguarded copy with a same-day grep against head [regression-protection-20261107T195709-jay-flowers]. In PR #957, closing commit `32681e4d` added an `osv_plugin_transitive` job in `ci_scheduled.yml` with `npx -y npm@11.6.2`, `GOTOOLCHAIN=go1.27.0`, and `osv-scanner@v2.7.0`, but only prose sync comments; the parity tests read `ci_security.yml` only, so the earlier audit missed the new surface [regression-protection-20261107T195709-jay-flowers]. If a late commit adds another copy of a governed constant, extend the parity guard to cover it or amend the retrospective before merge so it does not overstate coverage [regression-protection-20261107T195709-jay-flowers].
