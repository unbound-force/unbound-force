---
tier: draft
compiled_at: 2026-12-14T09:52:01Z
compiled_by: dewey-distill-auto
sources:
  - ci-1
  - ci-workflows-20261019T134431-jay-flowers
  - ci-cd-20261107T172210-jay-flowers
  - ci-pinning-20261106T144808-jay-flowers
  - ci-pinning-20261109T135454-jay-flowers
  - ci-pinning-20261109T135457-jay-flowers
  - ci-supply-chain-20261124T044212-jay-flowers
  - ci-supply-chain-20261126T163530-jay-flowers
  - documentation-20261109T135502-jay-flowers
  - issue-triage-20261102T005707-jay-flowers
  - issue-triage-20261102T021705-jay-flowers
  - opsx-replicator-version-floor-20261027T190841-jay-flowers
  - review-dispatch-20261130T044602-jay-flowers
topic: release-pipeline
synthesis_model: gpt-6.2-sol
---

# Release Pipeline: Cross-Repo Patterns

## Current State (October 2026)

All four repos (dewey, gaze, replicator, unbound-force) ship a
`.github/workflows/release.yml` triggered via
`workflow_dispatch` that delegates preflight validation and
GoReleaser execution to SHA-pinned complytime/org-infra
reusable workflows (`reusable_release_preflight.yml`,
`reusable_release_goreleaser.yml`; gaze/dewey at v0.7.1,
replicator/unbound-force at v0.8.0). Preflight validates semver
format, tag uniqueness with re-run resilience, semver ordering,
CI check status, and unreleased commits before creating an
annotated tag. Current line counts: dewey 317, replicator 283,
gaze 372, unbound-force 399. `council-review-action/`
(composite GitHub Action in unbound-force) remains the standing
precedent for cross-repo extraction; replicator's extracted
Homebrew cask patch script followed it.

### Reusable Workflow Pinning and Verification

When consuming a cross-repo reusable GitHub Actions workflow before its first release tag exists, pin it to the verified merge SHA and record the upstream PR number and the ID of the first post-merge run that exercised the full path in the change's design doc. [ci-workflows-20261019T134431-jay-flowers]
Add a trailing version comment without changing the pinned SHA only if the tag resolves to that exact commit: `pinact --verify` code 001 checks the match and code 005 requires the comment. [ci-pinning-20261106T144808-jay-flowers, ci-pinning-20261109T135457-jay-flowers]
Plan a post-merge verification task for the first run on the target branch to confirm that the new CI gate actually runs: a reusable workflow that skips when a secret is missing can leave the gate silently inert if the org secret is not scoped to the consuming repo. [ci-workflows-20261019T134431-jay-flowers]
The pattern was verified in unbound-force PR #752, which consumed `unbound-force/gaze reusable_gaze_ai_report.yml@c133b1180f26bf0b2ae433d22f6c7adf9fbff992`, with gaze PR #300 and dogfood run 39239267809 as verification evidence. [ci-workflows-20261019T134431-jay-flowers]

Prefer a tagged release commit from the start: if no tag points to the pinned merge commit, a comment alone cannot make the pin compliant, even when the workflow content did not change. [ci-pinning-20261106T144808-jay-flowers, ci-pinning-20261109T135457-jay-flowers]
For a behavior-neutral repair, choose the nearest tagged commit with an identical workflow file, resolve the tag commit via `gh api` to confirm it equals the target SHA, compare the file's Git blob hash at both SHAs through the contents API, and record the retired SHA in the fixing PR for rollback. [ci-pinning-20261106T144808-jay-flowers, ci-pinning-20261109T135457-jay-flowers]
Blob identity also verifies that nested `uses:` pins are unchanged despite unrelated changes elsewhere in the repo; confirm that sibling `uses:` pins retain version comments and that no tracked workflow or config still uses the retired SHA, while allowing documentation-only rollback references. [ci-pinning-20261109T135454-jay-flowers]
In unbound-force PR #972, the gaze pin moved from the untagged `8bdfb59` to `8031d419` for v2.3.0, with blob `86132290e5334397f6d2d537e8a616ec1226e3bf` identical at both commits. [ci-pinning-20261106T144808-jay-flowers]

For Dependabot bumps, keep the full 40-character immutable SHA and update the trailing tag comment (CI-001 and CI-003), then search for sibling references to the same upstream that would otherwise stay on the old SHA. [ci-supply-chain-20261124T044212-jay-flowers]
A single-file bump of `fullsend-ai/fullsend/reusable-dispatch.yml` is sufficient in unbound-force/unbound-force, where `.github/workflows/fullsend.yaml` is the only caller; in unbound-force/replicator, `.github/workflows/prioritize.yml` and `fullsend.yaml` must move together, as in replicator PR #161. [ci-supply-chain-20261124T044212-jay-flowers]

### Caller Contract and Trigger-Specific Evidence

Review a reusable-workflow bump by trigger: check the PR's own check list for execution evidence, and distinguish a check that ran from one that was skipped by scope gating. [review-dispatch-20261130T044602-jay-flowers]
In unbound-force PR #1284, the ship bump from v0.10.0 to v0.12.0 exercised the `pull_request`-triggered `deps-automerge.yml` on the PR merge ref (`automerge / Auto-merge` reported SUCCESS), but the `workflow_dispatch`-only `go-release.yml` did not run pre-merge. [review-dispatch-20261130T044602-jay-flowers]
The release-side evidence in that PR was limited to unchanged `with:` inputs, all six mapped secrets, unchanged job permissions, and the caller guard in `internal/homebrew/workflow_test.go`; workflow changes were in the PR-scope `code` bucket, and `Build and Test` reported SUCCESS rather than being skipped. [review-dispatch-20261130T044602-jay-flowers]

A caller guard can assert the literals sent for inputs such as `go_install` and `tap_install_check`, including `"$BIN" --version`, but it cannot prove that the pinned workflow declares those `workflow_call` inputs or exports `$BIN` in the check's shell context. [ci-supply-chain-20261126T163530-jay-flowers]
An undeclared input fails GitHub workflow validation on the next dispatch before any tag is created; a missing shell variable can fail mid-release. [ci-supply-chain-20261126T163530-jay-flowers]
Record upstream contract verification against the pinned SHA in the change record, and put re-verification of the caller's `with:` keys on the dependency-maintenance runbook for future pin bumps. [ci-supply-chain-20261126T163530-jay-flowers]

### Tag Input and env Binding Discipline

Under `workflow_dispatch`, `GITHUB_REF_NAME` is the branch
name, not the tag, so scripts MUST take the release tag from
`inputs.tag`. unbound-force passes `tag: ${{ inputs.tag }}` via
`with:` (release.yml:49) and binds shell-consumed values
through `env:` blocks (`RELEASE_TAG`, `GH_TOKEN`;
release.yml:115, 223). No `${{ }}` interpolation inside `run:`
blocks: inline interpolation of `github.ref`/inputs permits
shell injection (Adversary agent finding); `env:` binding is
the standing rule.

### Checks API Names

The Checks API `check_name` equals the job's `name:` field
(falling back to the job key). `ci_checks` lists passed to
preflight MUST use API-visible names: unbound-force
release.yml:52 lists "Build and Test" and "Plugin Tests",
matching the `name:` fields in ci_local.yml (:27, :71), not the
`build-and-test`/`plugin-tests` job keys.

### Branch Validation Gap

Feature-branch release rejection is currently implemented only
in dewey (release.yml:43-53, `validate-branch` job requiring
`refs/heads/main`). The replicator spec for this remains
unarchived; gaze, replicator, and unbound-force rely on
operator discipline plus preflight CI checks on HEAD.

## CI Tool Pins and Upgrade Triage

When a version-pinned `go install` tool requires a higher Go floor than the repo, pin the job's toolchain explicitly with `GOTOOLCHAIN=<floor>` or a job-scoped `setup-go` `go-version`; in the recorded case, `GOTOOLCHAIN=auto` selected the floor declared by `osv-scanner@v2.7.0` (Go 1.27.0 over local Go 1.25.0), not the latest patched Go release. [ci-cd-20261107T172210-jay-flowers]
Keep the tool and toolchain pins paired with a keep-in-sync comment, as with exact npm pins such as `npx -y npm@11.6.2`: a missed floor bump fails at the toolchain check, and an explicit pin keeps the security scan environment under repo control. [ci-cd-20261107T172210-jay-flowers]
An exact npm version is sufficient to pin a CI-installed CLI such as `@opencode/cli`, because npm forbids republishing a released version; CI-001 applies to GitHub Actions `uses:` refs, whose tags publishers can move, not to package-manager installs. [issue-triage-20261102T005707-jay-flowers]

A gate-governed CI matrix extension should explicitly require spec approval under the Gatekeeping behavioral rule, preserve the existing leg and its test suite, and make failures in the new leg blocking rather than advisory. [issue-triage-20261102T005707-jay-flowers]
For org-wide upgrade prerequisites, check actual pins repo by repo and review release notes for every major version crossed, along with any intervening breaking releases; track a breaking migration in its own issue with rollback notes rather than leaving it as a checkbox in an experimental rollout. [issue-triage-20261102T021705-jay-flowers]
In unbound-force issue #730, the proposed upgrade to v0.47.0+ from pins as old as v0.38.0 crossed fullsend v0.46.0, which removed per-org installation, required explicit `inference.auth` in `repos.yaml` for install/status/converge, and renamed the Vertex install flags to `--vertex-*` without aliases. [issue-triage-20261102T021705-jay-flowers]
The migration fix was `fullsend repos set-default defaults.inference.auth vertex-wif`; v0.46.0 also introduced a GitHub-only `openai-wif` repos-install option that the gateway-versus-long-lived-key proposal had not considered. [issue-triage-20261102T021705-jay-flowers]

## Documentation Gate Triage

A one-line `uses:` repin to a byte-identical reusable workflow is CI-only when no user-facing trigger path changes, even if `CHANGELOG.md` and `openspec/` artifacts accompany it; the documentation-issue exemption applies, and no blog or tutorial issue is needed when no agent, CLI command, or workflow pattern is introduced. [documentation-20261109T135502-jay-flowers]
Treat the changelog entry as fulfillment rather than a documentation gap: verify its tag-to-SHA match, byte-identity claim, and account of which CI checks ran on the PR. [documentation-20261109T135502-jay-flowers]
If a review-dispatch prompt forbids issue creation, report any would-be filing as a finding with the full `gh issue create` command instead of filing it. [documentation-20261109T135502-jay-flowers]

For user-facing changes, first deduplicate against open issues with `gh issue list --state open` and a keyword search, then use the repo-local title pattern “Documentation impact — <change-name>” and the `documentation` label. [opsx-replicator-version-floor-20261027T190841-jay-flowers]
Record a separate disposition for `docs/cli-reference.md`, `docs/usage.md`, `docs/architecture.md`, `README.md`, `AGENTS.md`, content coverage thresholds, and the website target; document CLI output changes primarily in `docs/cli-reference.md` and use `docs/usage.md` for one-liners. [opsx-replicator-version-floor-20261027T190841-jay-flowers]
The constitution's Cross-Repo Documentation gate requires a website tracking issue before the implementing PR merges; file it without `documentation` rather than creating that label in unbound-force/website. [opsx-replicator-version-floor-20261027T190841-jay-flowers]
The replicator version-floor change used unbound-force/unbound-force#844 for the repo-local gate and unbound-force/website#337 for website tracking. [opsx-replicator-version-floor-20261027T190841-jay-flowers]

## History

- **Shared awk url/sha256 ordering bug (RESOLVED)**: a
  checksum-patching awk script was once copied verbatim across
  all four repos and assumed `url` precedes `sha256` in cask
  output; GoReleaser version changes broke that ordering. All
  four repos are now order-agnostic: unbound-force since Oct 7
  (720b9da), dewey via `/on_macos/,/on_linux/` range matching,
  gaze via an order-agnostic variant, and replicator via an
  extracted, tested `.github/scripts/patch-homebrew-cask.sh`
  with `patch-homebrew-cask_test.sh` covering reorder cases —
  fully implementing the original simultaneous-fix
  recommendation.
- **Script duplication (largely resolved)**: 4 verbatim copies
  became 3 divergent local variants + 1 extracted tested script.
- **workflow_dispatch migration**: moving off `push.tags`
  changed `GITHUB_REF_NAME` from tag to branch name, forcing
  the inputs.tag/env: discipline above.
- **Tag idempotency**: preflight re-runs must exclude the
  release tag from duplicate detection; now owned by org-infra.
- Source learnings: dewey release-pipeline (2), dewey
  release-workflow (3), replicator ci-release-preflight (3).
