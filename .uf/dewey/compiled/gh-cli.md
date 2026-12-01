---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - gh-cli-20261029T182750-jay-flowers
  - gh-cli-20261030T010350-jay-flowers
  - gh-cli-20261102T230740-jay-flowers
topic: gh-cli
---

## gh-cli-20261029T182750-jay-flowers

gh pr checks --json stdout shape for a PR with ZERO checks is easy to assume and easy to leave unverified. An exit-code-tolerant parsing rule ("stdout that does not parse as a JSON array is a fetch failure regardless of exit code, including exit 0") silently conflicts with a declared "eligibility: passing, including no checks" if gh emits empty or plain-text output instead of [] for checkless PRs — the tool then fails the fetch on a green PR, changing observable command behavior. Verify the zero-checks shape empirically (the same discipline applied to bucket vocabulary and field-validity verification) and pin it with a spec scenario and a test-matrix case before relying on empty-array semantics.

## gh-cli-20261030T010350-jay-flowers

Replacing a fetched boolean with a derived field comparison inherits the derived field's degradation edges. In uf.fix-ci, IS_FORK changed from gh's isCrossRepository to HEAD_REPOSITORY != BASE_REPOSITORY; when base_repository degrades to "" (PR url unparseable by the github.com-only regex, e.g. GHES hostnames), any non-empty head_repository misclassifies a same-repo PR as a fork, flipping fork-aware remote resolution. Whenever replacing a fetched field with a derivation over fetched fields, specify the degraded-input behavior (e.g. treat the derived flag as indeterminate/STOP when a source field is empty or its degradation warning fired).

## gh-cli-20261102T230740-jay-flowers

gh CLI's --json flag validates the requested field list against the installed version's schema and aborts the whole command (non-zero exit, no data emitted) when a requested field does not exist: gh 2.91.0 (2026-04-22) `gh pr checks --json` supports only bucket, completedAt, description, event, link, name, startedAt, state, and workflow — requesting conclusion or detailsUrl fails with `Unknown JSON field: "conclusion"`. Compounding this, gh's exit codes carry state, not just success: pending checks exit 8, failing checks exit 1, and a checkless PR exits 1 with EMPTY stdout and "no checks reported" on stderr (gh never emits `[]`), so a throwing execSync consumer breaks on any non-green PR even with correct field names. Any plugin that shells out to gh MUST pin its --json field list to the verified schema of the deployed CLI and pin the exact argv in golden tests, so future schema drift fails loudly in the suite instead of silently in production. Discovered fixing unbound-force issue #895 (uf_finale_ci_poll, branch opsx/fix-uf-finale-ci-poll-gh-schema, 2026-11-02).

