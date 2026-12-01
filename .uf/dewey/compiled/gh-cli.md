---
topic: gh-cli
tier: draft
compiled_at: 2026-12-01T21:26:21Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - gh-cli-20261029T182750-jay-flowers
  - gh-cli-20261030T010350-jay-flowers
  - gh-cli-20261102T230740-jay-flowers
---

# gh-cli

## `gh pr checks`: JSON schema and exit status

`gh pr checks --json` validates the entire requested field list against the installed CLI’s schema. An unsupported field causes a non-zero exit with no data emitted. In `gh` 2.91.0 (2026-04-22), the supported fields are `bucket`, `completedAt`, `description`, `event`, `link`, `name`, `startedAt`, `state`, and `workflow`. Neither `conclusion` nor `detailsUrl` is supported; requesting `conclusion` produces `Unknown JSON field: "conclusion"`. [gh-cli-20261102T230740-jay-flowers]

Exit status conveys check state, not just whether the fetch worked: pending checks exit `8`, failing checks exit `1`, and a PR with no checks exits `1` with empty stdout and `no checks reported` on stderr—not a JSON `[]`. A consumer that lets `execSync` throw on every non-zero exit can therefore lose valid check results even when the field list is correct. [gh-cli-20261102T230740-jay-flowers]

If the eligibility policy treats a PR with no checks as passing, handle the verified no-check result before applying the general JSON-array requirement. Tolerating non-zero exits alone is not enough: a parser that rejects all non-array stdout, regardless of exit status, will still turn a checkless PR into a fetch failure. Do not use exit `1` alone to identify the no-check case, because failing checks also use it. [gh-cli-20261029T182750-jay-flowers, gh-cli-20261102T230740-jay-flowers]

Pin the `--json` field list to the deployed CLI’s verified schema and assert the exact argument vector in golden tests. Verify the zero-check output empirically, then pin its exit status, stdout, stderr, and expected eligibility in both a spec scenario and a test-matrix case. [gh-cli-20261029T182750-jay-flowers, gh-cli-20261102T230740-jay-flowers]

## Fork detection with incomplete repository data

In `uf.fix-ci`, replacing `gh`’s `isCrossRepository` with `HEAD_REPOSITORY != BASE_REPOSITORY` made fork detection depend on both repository values being available. If the `github.com`-only URL regex cannot parse a PR URL—for example, on a GitHub Enterprise Server hostname—`BASE_REPOSITORY` can degrade to an empty string. Comparing that with a non-empty `HEAD_REPOSITORY` misclassifies a same-repository PR as a fork and changes which remote is selected. [gh-cli-20261030T010350-jay-flowers]

When replacing a fetched flag with a value derived from other fields, define what happens when those inputs are missing or degraded. For fork detection, treat the result as indeterminate and stop before choosing a remote if either repository value is empty or a corresponding degradation warning was emitted. [gh-cli-20261030T010350-jay-flowers]
