---
topic: gh-cli
tier: draft
compiled_at: 2026-12-27T23:19:11Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - gh-cli-20261029T182750-jay-flowers
  - gh-cli-20261030T010350-jay-flowers
  - gh-cli-20261102T230740-jay-flowers
  - ci-20261124T193000-jay-flowers
  - cli-tooling-20261106T182501-jay-flowers
  - cli-tooling-20261106T182510-jay-flowers
  - cli-tooling-20261108T200025-jay-flowers
  - cli-tooling-20261108T200028-jay-flowers
  - cli-tooling-20261108T200030-jay-flowers
  - command-authoring-20261105T201334-jay-flowers
  - gh-cli-20261105T194520-jay-flowers
  - gh-pr-checkout-20261105T194522-jay-flowers
  - gh-pr-checkout-20261105T194532-jay-flowers
  - gh-pr-checkout-20261105T194534-jay-flowers
  - gh-pr-checkout-20261105T200702-jay-flowers
  - gh-pr-checkout-20261105T225116-jay-flowers
  - git-choreography-20261105T201336-jay-flowers
  - git-tooling-20261105T144523-jay-flowers
  - git-tooling-20261105T162732-jay-flowers
  - git-workflow-20261105T200658-jay-flowers
  - git-workflow-20261105T200700-jay-flowers
  - github-actions-20261124T143459-jay-flowers
  - instruction-quality-20261108T184628-jay-flowers
  - testing-20261125T002210-jay-flowers
  - gh-cli-20261217T194100-jay-flowers
  - github-actions-20261211T192935-jay-flowers
---

# gh-cli

## JSON schema compatibility

The `gh` CLI validates the entire `--json` field list against the installed version’s schema; an unsupported field aborts the command with a non-zero exit and no data [gh-cli-20261102T230740-jay-flowers].
In gh 2.91.0 (2026-04-22), `gh pr checks --json` supports only `bucket`, `completedAt`, `description`, `event`, `link`, `name`, `startedAt`, `state`, and `workflow` [gh-cli-20261102T230740-jay-flowers].
Neither `conclusion` nor `detailsUrl` is supported in that version; requesting `conclusion` produces `Unknown JSON field: "conclusion"` [gh-cli-20261102T230740-jay-flowers].
Plugins that shell out to `gh` should pin the `--json` field list to the verified schema of the deployed CLI and assert the exact argv in golden tests so schema drift fails in the test suite rather than in production [gh-cli-20261102T230740-jay-flowers].

Match test fixtures to the CLI’s actual JSON shape, even when the parser also accepts a simpler form [testing-20261125T002210-jay-flowers].
For example, `gh issue view` emits labels as objects with `name`, `color`, and `description`; string-only fixtures left the production object-parsing path and its strict-grounding tier detection untested [testing-20261125T002210-jay-flowers].
Compare stub payloads with the producer’s documented output before trusting a passing suite [testing-20261125T002210-jay-flowers].

## Check status and checkless PRs

With gh 2.91.0, pending checks exit 8, failing checks exit 1, and a PR with no checks exits 1 with empty stdout and `no checks reported` on stderr, not `[]` [gh-cli-20261102T230740-jay-flowers].
A consumer that lets `execSync` throw on every non-zero exit cannot handle those outcomes even when the requested fields are valid [gh-cli-20261102T230740-jay-flowers].
Tolerating non-zero exits is not enough: if no checks count as passing, a rule that treats all non-array stdout as a fetch failure will wrongly reject a checkless PR [gh-cli-20261029T182750-jay-flowers, gh-cli-20261102T230740-jay-flowers].
Verify the zero-check output on the deployed CLI, just as you verify bucket values and supported fields, and capture it in both a spec scenario and a test-matrix case [gh-cli-20261029T182750-jay-flowers].

## Fork detection with degraded metadata

In `uf.fix-ci`, replacing the fetched `isCrossRepository` boolean with `IS_FORK` derived from `HEAD_REPOSITORY != BASE_REPOSITORY` made fork detection depend on both repository values being valid [gh-cli-20261030T010350-jay-flowers].
If the GitHub.com-only PR URL regex cannot parse a URL, as can happen with a GHES hostname, `base_repository` degrades to an empty string; a non-empty `head_repository` then makes a same-repository PR look like a fork and changes fork-aware remote resolution [gh-cli-20261030T010350-jay-flowers].
When replacing a fetched flag with a derivation, specify what happens if a source value is empty or its degradation warning fired—for example, treat the derived flag as indeterminate and stop rather than assuming a fork [gh-cli-20261030T010350-jay-flowers].

When no repository argument is supplied, `gh` resolves the repository from Git remotes and prefers `upstream` over `origin`, so a no-argument `gh repo view` on a fork checkout with that setup describes the parent rather than the fork [gh-cli-20261217T194100-jay-flowers].
If the question is which repository `git push origin` reaches, read `git remote get-url --push origin` through injectable Git plumbing and pass the resolved repository explicitly to `gh repo view` [gh-cli-20261217T194100-jay-flowers].
To extract the owner/name slug, trim the push URL, enforce length and control-character bounds, and handle GitHub SSH, `ssh://`, and HTTPS forms, discarding userinfo before examining the host and path [gh-cli-20261217T194100-jay-flowers].
Validate both slug segments against strict allow-lists before interpolating the slug into a command string, and use the no-argument call only when the slug cannot be resolved [gh-cli-20261217T194100-jay-flowers].
This fix shipped for `uf_finale_pr_context` fork detection in `openspec/changes/fix-finale-fork-detection/` (#1583) [gh-cli-20261217T194100-jay-flowers].
A related precedent is `/uf.fix-ci`, which derives `BASE_REPOSITORY` from the PR URL because `gh pr view` exposes no `baseRepository` field [gh-cli-20261217T194100-jay-flowers].

## PR checkout and push-target validation

`gh pr checkout` can succeed on a fork PR the operator cannot push to, including one with “Allow edits by maintainers” disabled, while setting `branch.<b>.remote` to the base repository and `branch.<b>.merge` to `refs/pull/<N>/head` [gh-cli-20261105T194520-jay-flowers, gh-pr-checkout-20261105T194522-jay-flowers, gh-pr-checkout-20261105T194532-jay-flowers, gh-pr-checkout-20261105T194534-jay-flowers].
Both config values are present and a fetch can succeed, but GitHub rejects every push to `refs/pull/*` with “deny updating a hidden ref”; retrying cannot make it writable [gh-cli-20261105T194520-jay-flowers, gh-pr-checkout-20261105T194522-jay-flowers].
Require a real branch ref under `refs/heads/` and stop on a `refs/pull/` target before assessment, triage, commits, or review dispatches [gh-pr-checkout-20261105T194522-jay-flowers, gh-pr-checkout-20261105T194532-jay-flowers].

For a cross-repository PR whose head is the fork’s default branch, `gh pr checkout` can name the local branch `<owner>/<branch>` (for example, `contrib/main` for `head_ref` `main`) and store its tracking config under that actual local name [gh-pr-checkout-20261105T200702-jay-flowers, git-workflow-20261105T200700-jay-flowers].
Verify checkout by comparing `git rev-parse HEAD` with the frozen `head_sha`, and look up `branch.<name>.remote` and `branch.<name>.merge` using the actual name from `git branch --show-current`, not `head_ref` [git-workflow-20261105T200658-jay-flowers, git-workflow-20261105T200700-jay-flowers].
Change both checks together: requiring a matching local name falsely rejects valid fork checkouts, while fixing only the identity check can leave the push pointed at an unrelated local branch’s upstream [gh-pr-checkout-20261105T200702-jay-flowers, git-workflow-20261105T200658-jay-flowers, git-workflow-20261105T200700-jay-flowers].

A merge ref matching `refs/heads/<head_ref>` verifies the branch name, not the repository; even a local branch that descends from the frozen `head_sha` can push successfully to a mirror or another fork without updating the PR [gh-pr-checkout-20261105T225116-jay-flowers].
Freeze the head repository alongside the PR refs and SHAs, then verify that `HEAD_REMOTE` resolves to it with `git remote get-url` for a named remote or URL comparison for a direct URL; alternatively, resolve the target server-side in `checkout_pr_head` [gh-pr-checkout-20261105T225116-jay-flowers].

## State-changing Git commands

For prescribed `gh pr checkout`, `git fetch`, and `git push` steps, document the failure path alongside the command: explicitly stop on failure and surface its exact error output rather than relying on a later branch or SHA check [command-authoring-20261105T201334-jay-flowers].
A guard using `git status --porcelain --untracked-files=no` ignores untracked files, so it can pass just before checkout refuses to overwrite a colliding untracked path [command-authoring-20261105T201334-jay-flowers, git-choreography-20261105T201336-jay-flowers].
Report the checkout error and tell the operator to remove, rename, or use `git stash -u` on the colliding files; plain `git stash` skips untracked files, and a fetch-and-checkout fallback for remote resolution hits the same checkout guard [git-choreography-20261105T201336-jay-flowers].

Agent-facing push tools should require a branch and reject empty names, names over 255 characters, leading hyphens, whitespace, colons, and the literal `HEAD` [git-tooling-20261105T162732-jay-flowers].
Use `symbolic-ref -q HEAD` to compare the checked-out branch’s full ref with `refs/heads/<branch>` and fail with `BRANCH_MISMATCH` on detached HEAD or a mismatch; comparing full refs avoids ambiguity with a same-named tag [git-tooling-20261105T144523-jay-flowers, git-tooling-20261105T162732-jay-flowers].
Instead of a bare push, use `--porcelain` and an explicit `<sha>:refs/heads/<branch>` refspec with the verified HEAD SHA so tracking config or a checkout switch cannot redirect the push [git-tooling-20261105T144523-jay-flowers, git-tooling-20261105T162732-jay-flowers].
For force pushes, lease against a caller-recorded expected SHA that resolves locally, failing with `EXPECTED_SHA_UNKNOWN` before pushing if it does not; without a caller-recorded SHA, use the remote-tracking ref with `--force-if-includes`, or an empty-expect lease when no tracking ref exists so the destination branch must not exist [git-tooling-20261105T162732-jay-flowers].
Parse `git push --porcelain` output only on success, and validate any SHA fragment from that output before passing it to `rev-parse` [git-tooling-20261105T162732-jay-flowers].

## GitHub API mutations

Do not interpolate raw finding or review text into JSON heredocs: quotes, backslashes, and newlines can invalidate the payload even if the heredoc is quoted [instruction-quality-20261108T184628-jay-flowers].
Use an escaping-aware mechanism such as `jq -n --arg`, `gh api -f`, or `gh issue create --title/--body-file`, retaining the temporary-file and `--input` discipline when sending a JSON payload [instruction-quality-20261108T184628-jay-flowers].
If a follow-up artifact depends on a successful mutation, such as a FILE reply that must link a newly created issue, prescribe one retry; if it fails again, stop, report the failure, and do not post the dependent artifact [instruction-quality-20261108T184628-jay-flowers].

## Shared CLI plumbing and text output

When adding a second runnable CLI to `.opencode/lib/`, extract the plumbing both tools actually use in the same change: root discovery, injectable IO, subprocess wrappers, and error formatting [cli-tooling-20261106T182501-jay-flowers, cli-tooling-20261106T182510-jay-flowers].
In PR 959, `tool-inventory.ts` accepted a file named `.opencode` as a root marker and could silently report zero tools and scripts, while `instruction-lint.ts` required a directory; a shared root finder with a regression test for the file marker closes the gap [cli-tooling-20261106T182501-jay-flowers, cli-tooling-20261106T182510-jay-flowers].
Verify that each proposed extraction is actually shared: `listDir`, for example, was present in only one of those CLIs [cli-tooling-20261106T182510-jay-flowers].

Include output safety in the extraction: move `escapeControlChars` into `cli-common.ts` and retain a re-export so existing tests still pin the contract [cli-tooling-20261108T200025-jay-flowers, cli-tooling-20261108T200030-jay-flowers].
In each CLI’s main or print path, route text through one wrapper such as `const print = (s) => io.out(escapeControlChars(s))`; leave JSON on raw `io.out` after serialization, and do not rely on `runMain` because injected test writers bypass its process writers [cli-tooling-20261108T200025-jay-flowers, cli-tooling-20261108T200028-jay-flowers].
Whitespace collapsing does not sanitize ESC, OSC, or C1 controls, and escaping a whole text line preserves the tabs and newlines that listings rely on [cli-tooling-20261108T200028-jay-flowers].
Unit-test those control sequences and whitespace guarantees, and exercise a file-derived field containing a control character in the new CLI’s text mode; JSON fixtures alone won’t expose an unescaped text path [cli-tooling-20261108T200025-jay-flowers, cli-tooling-20261108T200028-jay-flowers, cli-tooling-20261108T200030-jay-flowers].

## GitHub Actions change detection and required checks

Limit full-history checkout (`fetch-depth: 0`) to events that need a PR merge-base diff; on pushes where the shared change-detection job returns a constant, use conditional fetch depth or skip the diff-only work [ci-20261124T193000-jay-flowers].
A job-level `if:` skip can satisfy a required check of the same name, but a skipped matrix job does not report expanded per-leg check names, and a skipped reusable-workflow caller reports its own name rather than nested check names [github-actions-20261124T143459-jay-flowers].
Workflow-level `paths-ignore` can leave a required check unreported and stuck at “Expected — Waiting for status to be reported” [github-actions-20261124T143459-jay-flowers].
Require one aggregate job per workflow: give it `if: always()`, have it `needs` the detection job and every gated job, and fail it if any dependency ends in a state other than success or skipped [github-actions-20261124T143459-jay-flowers].

## GitHub Actions input defaults

In a GitHub Actions workflow, `${{ inputs.name || default }}` treats a numeric input of `0` as falsy and silently substitutes the default, so an invalid value such as a repetition count of zero never reaches the downstream validator [github-actions-20261211T192935-jay-flowers].
When zero is a meaningful invalid value, apply the default only when the input is absent so the validator can reject an explicit zero [github-actions-20261211T192935-jay-flowers].
