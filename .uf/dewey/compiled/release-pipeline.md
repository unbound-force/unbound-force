---
tier: draft
compiled_at: 2026-12-21T09:28:11Z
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
  - ci-dependency-bumps-20261211T043741-jay-flowers
  - ci-dependency-bumps-20261216T043752-jay-flowers
  - determinism-20261116T133011-jay-flowers
  - determinism-20261124T152459-jay-flowers
  - determinism-20261128T005046-jay-flowers
  - determinism-20261128T174507-jay-flowers
  - issue-triage-20261102T002944-jay-flowers
  - issue-triage-20261102T003018-jay-flowers
  - issue-triage-20261102T003329-jay-flowers
  - issue-triage-20261102T005711-jay-flowers
  - issue-triage-20261102T011434-jay-flowers
  - issue-triage-20261102T014950-jay-flowers
  - issue-triage-20261102T033556-jay-flowers
  - issue-triage-20261102T040719-jay-flowers
  - issue-triage-20261102T040729-jay-flowers
  - issue-triage-20261102T041009-jay-flowers
  - issue-triage-20261102T052224-jay-flowers
  - issue-triage-20261102T052233-jay-flowers
  - issue-verification-20261016T191149-jay-flowers
  - sibling-evidence-20261102T040717-jay-flowers
  - uf-unleash-20261217T160611-jay-flowers
  - workflow-governance-20261024T160648-jay-flowers
  - workflow-resume-gates-20261105T214909-jay-flowers
  - review-dispatch-20261220T012429-jay-flowers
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

For a Dependabot bump used only by a push-to-main job, green PR checks do not exercise the new pin: verify that it resolves upstream under CI-002, record the prior SHA as the rollback target, and use the first post-merge main-push run as the execution backstop. [ci-dependency-bumps-20261211T043741-jay-flowers, ci-dependency-bumps-20261216T043752-jay-flowers]
If offline verification exhausts the clone, cache, evidence tool, and knowledge graph without a verified candidate, report the gap under CI-002's failure clause, take the rollback SHA from the diff, and route binding confirmation to the human code owner at approval rather than treating the pin as verified. [ci-dependency-bumps-20261216T043752-jay-flowers]
In the gaze 2.8.0→2.9.0 bump, `acquire_sibling_evidence` returned `network-failed-no-verified-candidate` for every sibling, and `.uf/sibling-clones/gaze` still had the v2.7.1 default in `reusable_gaze_ai_report.yml`, no fetched tags or `FETCH_HEAD`, and only `origin/main` in `packed-refs` at a commit matching neither pin. [ci-dependency-bumps-20261216T043752-jay-flowers]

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

For supply-chain audit findings, distinguish the Constitution Principle V and CI-001 MUST for commit-SHA-pinned GitHub Actions `uses:` refs from the SHOULD for digest-pinned container images: a mutable action tag is a bug classified Adversary HIGH, while a tagged container `FROM` is an enhancement opportunity outside CI-001. [issue-triage-20261102T052224-jay-flowers]
Verify the quoted constitutional rule against the current text rather than trusting old line numbers after an amendment. [issue-triage-20261102T052224-jay-flowers]
An audit filed in the governance repo can be valid against the governing standard even when every fix belongs in sibling repos; as in unbound-force issue #560, split the work by affected repo or transfer it rather than expecting one central PR to close it. [issue-triage-20261102T052233-jay-flowers]

A gate-governed CI matrix extension should explicitly require spec approval under the Gatekeeping behavioral rule, preserve the existing leg and its test suite, and make failures in the new leg blocking rather than advisory. [issue-triage-20261102T005707-jay-flowers]
For org-wide upgrade prerequisites, check actual pins repo by repo and review release notes for every major version crossed, along with any intervening breaking releases; track a breaking migration in its own issue with rollback notes rather than leaving it as a checkbox in an experimental rollout. [issue-triage-20261102T021705-jay-flowers]
In unbound-force issue #730, the proposed upgrade to v0.47.0+ from pins as old as v0.38.0 crossed fullsend v0.46.0, which removed per-org installation, required explicit `inference.auth` in `repos.yaml` for install/status/converge, and renamed the Vertex install flags to `--vertex-*` without aliases. [issue-triage-20261102T021705-jay-flowers]
The migration fix was `fullsend repos set-default defaults.inference.auth vertex-wif`; v0.46.0 also introduced a GitHub-only `openai-wif` repos-install option that the gateway-versus-long-lived-key proposal had not considered. [issue-triage-20261102T021705-jay-flowers]

## Deterministic CI and Shared Tooling

A mechanical procedure inside a GitHub Actions `run:` block is executed by the runner, so it falls outside the literal DE-001 rule for commands, agents, and skills; if a design relies on spec scenarios instead of tests to justify duplicating that procedure inline, require tasks that actually execute the scenarios. [determinism-20261124T152459-jay-flowers]
Test determinate but wrong outcomes as well as indeterminate ones: without `--no-renames`, a rename into a skip prefix can report only the new path and cause CI to skip despite a code deletion. [determinism-20261124T152459-jay-flowers]

Extract duplicated change detection into one SHA-pinned reusable workflow, move detector tests to the owning repo, and verify the consumer contract with a fail-closed required aggregate: a code change requires gated jobs to succeed, a non-code change requires them to be skipped, and an unexpected output fails the aggregate. [determinism-20261128T005046-jay-flowers, determinism-20261128T174507-jay-flowers]
In unbound-force PR #1240, three inline detectors were replaced by the `jflowers/ship` workflow `pr-scope.yml` at `3b0ce8b`, and the gated jobs and required `CI OK` and `Standardized CI OK` jobs consumed `outputs.code`; the local detector and its 24-scenario test were removed together. [determinism-20261128T174507-jay-flowers]
Verify the upstream pin under CI-001 and CI-002, scope any `.pinact.yaml` exemption for an untagged main commit to that exact SHA so it stops applying on a tagged repin, and document `needs.<job>.outputs.code == 'true'` at the gating decisions in `AGENTS.md`. [determinism-20261128T005046-jay-flowers]
The fail-closed aggregate verifies the consumer seam under DE-007, while documenting the output shape preserves DE-002 for future workflow editors. [determinism-20261128T005046-jay-flowers]

When plugins disagree on retryability, use one pure decision table rather than cross-pinning private copies: in unbound-force issue #1023, `gh` exit code 4 meant `rate_limited` and retryable in review-dispatch but `gh_auth_failed` and not retryable in feedback-replies. [determinism-20261116T133011-jay-flowers]
The fix in `openspec/changes/fix-feedback-reply-followups` uses `classifyGhFailure` in `.opencode/lib/gh-error.ts` to match stderr first and use the documented exit code as fallback; thin adapters retain their message templates and attach retryability to the error so consumers do not recalculate it. [determinism-20261116T133011-jay-flowers]
Test the shared decision table and run identical inputs through each adapter's public surface; update the scaffold mirror, `isToolOwned`/`isDivisorAsset`, and `stageReviewPluginSources` in the same change to keep scaffolded repos byte-compatible. [determinism-20261116T133011-jay-flowers]

## Cross-Repo Migration and Issue Triage

Treat an explicit umbrella reference as provenance, not a duplicate, and confirm the relationship against the umbrella's phase checklist; near-identical parallel trackers are intentional when the target repos differ. [issue-triage-20261102T002944-jay-flowers, issue-triage-20261102T003018-jay-flowers, issue-triage-20261102T003329-jay-flowers, issue-triage-20261102T005711-jay-flowers]
OpenCode v2 umbrella #797 lists Phase 3 trackers #802 for dewey, #803 for gaze, #804 for replicator, and #805 for website as parallel work, and lists the #714 plugin port and #800 CI v2 leg as separate, complementary Phase 1 tasks. [issue-triage-20261102T003329-jay-flowers, issue-triage-20261102T005711-jay-flowers]
A phase tracker should state its own goal, bounded scope, explicit deferrals, and testable done-when condition; it should also declare the expected workflow tier and where to file and link compatibility breakage. [issue-triage-20261102T002944-jay-flowers, issue-triage-20261102T003329-jay-flowers]
The website tracker #805 defers install and getting-started documentation to Phase 5 and tests both binaries sequentially against the same committed tree because both claim the `opencode` command and cannot be installed side by side. [issue-triage-20261102T002944-jay-flowers, issue-triage-20261102T005711-jay-flowers]
For #800, the same constraint justified a separate CI matrix leg, with the exact v2 pin left for re-resolution at implementation time. [issue-triage-20261102T005711-jay-flowers]
Check the target repo's real architecture and whether the promised dependency exists: the replicator tracker refers to the kit under `internal/agentkit/content/` scaffolded by `replicator init`, packs under `.opencode/unbound/packs/`, and the Phase 2 dual-emission pattern in #801; its compatibility promise is a bounded courtesy to org-internal consumers. [issue-triage-20261102T003018-jay-flowers]

Treat meta-repo scaffold refreshes as tracking work, not implementation work for an agent limited to that repo: verify precedent PRs and enumerate the remaining adopters, then land template fixes before the sweep so a mechanical re-init does not spread known defects to every repo. [issue-triage-20261102T041009-jay-flowers]

Validate deferred work by checking that the deferring proposal names the follow-up, the parent incident establishes the cause, observability shipped before enforcement, and live tool interfaces still lack the requested behavior; search active specs for the issue number before concluding the work is not already in flight. [issue-triage-20261102T011434-jay-flowers]
For #770, incident #751 tied finalization failure to a child session's context limit, D6 shipped per-run usage reporting first, and `dispatch_review_runs` had a `budget_usd` skip but no token budget while `acquire_sibling_evidence` had per-file bounds but no aggregate budget or truncate/omit policy; RD-FR-032 and the #880 direction bounded only the diff. [issue-triage-20261102T011434-jay-flowers]

An open-issue duplicate search cannot detect a fix that shipped as code: inspect cited sites at current HEAD, search nearby design comments for issue references, and use indexed learnings and merged PRs to find shipped alternatives before declaring the request actionable. [issue-triage-20261102T014950-jay-flowers, issue-triage-20261102T033556-jay-flowers]
For #746, this traced the report to root-cause issue #794 and confirmed both fixes—per-invocation correlation and replacement with the latest supplied session metadata—so the verdict could record a resolved-by state as well as validity. [issue-triage-20261102T014950-jay-flowers]
For #658, PR #729 eliminated the intermediary entirely by switching to direct review dispatch through `plan_review_dispatch` and `dispatch_review_runs`, making the original proposal obsolete despite the lack of duplicate issues. [issue-triage-20261102T033556-jay-flowers]
Compare a feature request component by component with what shipped: for #636, `.uf/sibling-repos.yaml`, `acquire_sibling_evidence`, and review-prompt evidence injection already existed, but evidence went to all dispatched reviewers rather than a dedicated persona, leaving persona ownership and per-sibling routing tags as possible remaining scope. [issue-triage-20261102T040719-jay-flowers, issue-triage-20261102T040729-jay-flowers]
Use that comparison to close delivered work or re-scope the remaining delta without reopening implemented capabilities or closing unshipped scope. [issue-triage-20261102T040719-jay-flowers, issue-triage-20261102T040729-jay-flowers]

Keep sibling evidence structurally untrusted: declare roles and read scopes in the tracked, PR-reviewed `.uf/sibling-repos.yaml`, serve contract files only from clean, origin-verified, commit-pinned clones using gitignored in-workspace paths such as `.uf/sibling-clones/` and `.uf/sibling-cache/`, record SHA-256 per file, and delimit served content as data rather than instructions. [sibling-evidence-20261102T040717-jay-flowers]
Enforce read-scope globs as least-privilege controls, not routing metadata, and disallow out-of-workspace reads because permission prompts can leave child sessions stalled until timeout. [sibling-evidence-20261102T040717-jay-flowers]

Check an issue's `state`, `stateReason`, and `closedAt` when composing or reviewing a PR body, even if a completed task requires a closing keyword: PR #745 was told to close #707 after the issue had already closed as COMPLETED. [issue-verification-20261016T191149-jay-flowers]
Closing keywords no-op on already-closed issues; use `Refs #N` and note the prior closure rather than reopening the issue. [issue-verification-20261016T191149-jay-flowers]

## Workflow Governance and Resume Gates

Review `/uf.unleash` behavior changes for the workflow entry path separately from implementation quality: prior pipeline-behavior changes used OpenSpec, and quick-tier routing produces a `quick/<name>` branch. [workflow-governance-20261024T160648-jay-flowers]
Check `openspec/changes/` and the branch prefix against the tier table; a bare branch with no tier decision or risk-floor check, a PR body as the only intent record, and a changelog without a Spec path indicate that no tier was entered. [workflow-governance-20261024T160648-jay-flowers]
Faithful implementation, a changelog, a byte-identical scaffold mirror, and a pin test cap the entry-path finding at HIGH rather than CRITICAL; they do not cure it, and user-facing workflow changes still need the `AGENTS.md` documentation-issue gate checked separately. [workflow-governance-20261024T160648-jay-flowers]

When a dispatch-policy change removes a silent fallback such as host-model runs and makes explicit configuration a hard gate, inventory every reviewer that reached the panel through the fallback, not just the personas named in the design's risk section, and record an operator decision for each. [review-dispatch-20261220T012429-jay-flowers]
Use the removed test assertion for `source: "host"` to identify which reviewers the fallback actually ran. [review-dispatch-20261220T012429-jay-flowers]
Add a plan-level regression test against the repo's own live policy files: fixture-based suites can stay green on synthetic matrices while live policy silently drops a review dimension with no CI signal. [review-dispatch-20261220T012429-jay-flowers]

On quick-tier `/uf.unleash` resume, if `get_progress` returns null because the previous run exited before persisting checkpoints, re-verify the working tree against the work item and restore the tier-routing and implementation checkpoints with prior-completion evidence rather than re-delegating verified work. [uf-unleash-20261217T160611-jay-flowers]
In the fork case, `resolve_base_ref` selected `upstream/main` over the stale origin; when the branch had no commits ahead and `capture_review_diff` found HEAD equal to base, review used `uncommitted: true` and `pr_number: null`, and the hard preflight and soft gate could share one execution because nothing changed between them. [uf-unleash-20261217T160611-jay-flowers]

An ancestry check such as `git merge-base --is-ancestor <frozen_sha> HEAD` proves commit containment, not branch identity, so it can also accept main after an upstream merge or a local branch that merged the PR head for testing. [workflow-resume-gates-20261105T214909-jay-flowers]
Before pushing from a resumed session, require `HEAD_MERGE_REF` to equal `refs/heads/<head_ref>` and `HEAD_REMOTE` to resolve to the frozen PR's head repository; ref equality alone cannot distinguish a fork head named main from the operator's own main. [workflow-resume-gates-20261105T214909-jay-flowers]
In `/uf.address-feedback` PR #955, Section 1.2.1 could direct a push to the wrong ref because it relied on configured upstream presence and a `refs/pull/` check, while an explicit `PR_NUMBER` bypassed Section 1.1's open-PR check and let a merged-PR rerun reach the descendant check. [workflow-resume-gates-20261105T214909-jay-flowers]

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
