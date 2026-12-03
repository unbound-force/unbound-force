---
topic: gh-cli
tier: draft
compiled_at: 2026-12-02T19:54:07Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - gh-cli-20261029T182750-jay-flowers
  - gh-cli-20261030T010350-jay-flowers
  - gh-cli-20261102T230740-jay-flowers
---

# gh-cli

## JSON schema compatibility

The `gh` CLI validates the entire `--json` field list against the installed version’s schema; an unsupported field aborts the command with a non-zero exit and no data [gh-cli-20261102T230740-jay-flowers].
In gh 2.91.0 (2026-04-22), `gh pr checks --json` supports only `bucket`, `completedAt`, `description`, `event`, `link`, `name`, `startedAt`, `state`, and `workflow` [gh-cli-20261102T230740-jay-flowers].
Neither `conclusion` nor `detailsUrl` is supported in that version; requesting `conclusion` produces `Unknown JSON field: "conclusion"` [gh-cli-20261102T230740-jay-flowers].
Plugins that shell out to `gh` should pin the `--json` field list to the verified schema of the deployed CLI and assert the exact argv in golden tests so schema drift fails in the test suite rather than in production [gh-cli-20261102T230740-jay-flowers].

## Check status and checkless PRs

With gh 2.91.0, pending checks exit 8, failing checks exit 1, and a PR with no checks exits 1 with empty stdout and `no checks reported` on stderr, not `[]` [gh-cli-20261102T230740-jay-flowers].
A consumer that lets `execSync` throw on every non-zero exit cannot handle those outcomes even when the requested fields are valid [gh-cli-20261102T230740-jay-flowers].
Tolerating non-zero exits is not enough: if no checks count as passing, a rule that treats all non-array stdout as a fetch failure will wrongly reject a checkless PR [gh-cli-20261029T182750-jay-flowers, gh-cli-20261102T230740-jay-flowers].
Verify the zero-check output on the deployed CLI, just as you verify bucket values and supported fields, and capture it in both a spec scenario and a test-matrix case [gh-cli-20261029T182750-jay-flowers].

## Fork detection with degraded metadata

In `uf.fix-ci`, replacing the fetched `isCrossRepository` boolean with `IS_FORK` derived from `HEAD_REPOSITORY != BASE_REPOSITORY` made fork detection depend on both repository values being valid [gh-cli-20261030T010350-jay-flowers].
If the GitHub.com-only PR URL regex cannot parse a URL, as can happen with a GHES hostname, `base_repository` degrades to an empty string; a non-empty `head_repository` then makes a same-repository PR look like a fork and changes fork-aware remote resolution [gh-cli-20261030T010350-jay-flowers].
When replacing a fetched flag with a derivation, specify what happens if a source value is empty or its degradation warning fired—for example, treat the derived flag as indeterminate and stop rather than assuming a fork [gh-cli-20261030T010350-jay-flowers].
