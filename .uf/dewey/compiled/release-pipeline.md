---
tier: draft
compiled_at: 2026-12-01T21:30:44Z
compiled_by: dewey-distill-auto
sources:
  - ci-1
  - ci-workflows-20261019T134431-jay-flowers
topic: release-pipeline
synthesis_model: gpt-6.2-sol
---

# Release Pipeline: Cross-Repo Patterns

## Current State (October 2026)

All four repos (dewey, gaze, replicator, unbound-force) ship a
`.github/workflows/release.yml` triggered via
`workflow_dispatch`. Each delegates preflight validation and
GoReleaser execution to SHA-pinned `complytime/org-infra`
reusable workflows (`reusable_release_preflight.yml` and
`reusable_release_goreleaser.yml`): gaze and dewey at v0.7.1,
replicator and unbound-force at v0.8.0. Preflight validates
semver format, tag uniqueness with re-run resilience, semver
ordering, CI check status, and the presence of unreleased
commits before creating an annotated tag. Current workflow
line counts: dewey 317, replicator 283, gaze 372, and
unbound-force 399. The `council-review-action/` composite
GitHub Action in unbound-force remains the standing precedent
for cross-repo extraction; replicator's extracted Homebrew
cask patch script followed it.

### Pinning Reusable Workflows Before a Release Tag Exists

When consuming a cross-repo reusable workflow that has not yet
been tagged for release, pin it to the verified merge SHA.
Record the upstream PR number and the first post-merge run ID
that exercised the full path in the change's design doc. Once
the first release tag ships, add it as the trailing CI-003
version comment without changing the pinned SHA.
[ci-workflows-20261019T134431-jay-flowers]

Plan a separate verification task for the first post-merge run
on the consuming repo's target branch. Check that the new CI
gate actually ran: a reusable workflow that skips when a secret
is missing can leave the gate silently inert if the org secret
is not scoped to the consuming repo.
[ci-workflows-20261019T134431-jay-flowers]

Verified in unbound-force PR #752, which consumed the
`unbound-force/gaze` reusable workflow
`reusable_gaze_ai_report.yml@c133b1180f26bf0b2ae433d22f6c7adf9fbff992`;
the upstream evidence was gaze PR #300 and dogfood run
`39239267809`. [ci-workflows-20261019T134431-jay-flowers]

### Tag Input and env Binding Discipline

Under `workflow_dispatch`, `GITHUB_REF_NAME` is the branch
name, not the tag, so scripts MUST take the release tag from
`inputs.tag`. unbound-force passes `tag: ${{ inputs.tag }}` via
`with:` (release.yml:49) and binds shell-consumed values
through `env:` blocks (`RELEASE_TAG`, `GH_TOKEN`;
release.yml:115, 223). No `${{ }}` interpolation inside `run:`
blocks: inline interpolation of `github.ref` or inputs permits
shell injection (Adversary agent finding). Binding through
`env:` is the standing rule.

### Checks API Names

The Checks API `check_name` equals the job's `name:` field,
falling back to the job key. `ci_checks` lists passed to
preflight MUST use API-visible names: unbound-force
release.yml:52 lists "Build and Test" and "Plugin Tests",
matching the `name:` fields in ci_local.yml (:27, :71), not the
`build-and-test` and `plugin-tests` job keys.

### Branch Validation Gap

Feature-branch release rejection is currently implemented only
in dewey (release.yml:43-53, `validate-branch` job requiring
`refs/heads/main`). The replicator spec for this remains
unarchived; gaze, replicator, and unbound-force rely on
operator discipline plus preflight CI checks on HEAD.

## History

- **Shared awk url/sha256 ordering bug (RESOLVED)**: A
  checksum-patching awk script was once copied verbatim across
  all four repos and assumed `url` precedes `sha256` in cask
  output. GoReleaser version changes broke that assumption.
  All four repos are now order-agnostic: unbound-force since
  Oct 7 (720b9da), dewey via `/on_macos/,/on_linux/` range
  matching, gaze via an order-agnostic variant, and replicator
  via an extracted, tested `.github/scripts/patch-homebrew-cask.sh`,
  with `patch-homebrew-cask_test.sh` covering reorder cases.
  These changes fully implement the original simultaneous-fix
  recommendation.
- **Script duplication (largely resolved)**: Four verbatim copies
  became three divergent local variants and one extracted, tested
  script.
- **`workflow_dispatch` migration**: Moving off `push.tags`
  changed `GITHUB_REF_NAME` from the tag to the branch name,
  forcing the `inputs.tag` and `env:` discipline above.
- **Tag idempotency**: Preflight re-runs must exclude the
  release tag from duplicate detection. This is now owned by
  org-infra.
- Source learnings: dewey release-pipeline (2), dewey
  release-workflow (3), replicator ci-release-preflight (3).
