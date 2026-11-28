---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - ci-integration-20261019T134427-jay-flowers
  - ci-workflows-20261019T134431-jay-flowers
  - review-dispatch-20261031T003537-jay-flowers
topic: release-pipeline
---

## ci-integration-20261019T134427-jay-flowers

When consuming a sibling repo's reusable GitHub Actions workflow, pin it by the full 40-char merge-commit SHA per org constitution Principle V — even when the publisher's own consumer docs recommend pinning to a release tag (gaze's ci-integration guide suggests tag pins; tags are mutable and constitutionally insufficient, and the org constitution supersedes hero-repo docs on conflict). Record the provenance in the consuming change's design.md: the source PR number, the merge SHA, and a verification run ID (gaze-ai-report: PR #300, SHA c133b118..., verified by gaze run 39239267809). This satisfies CI-002 authoring-time verification without API access at review time. Repo precedent (openspec/specs/ci "Reusable Workflow Pinning") further expects such SHAs to be managed by dependabot's github-actions ecosystem, which updates reusable workflow `uses:` refs the same as action pins. Add a version comment when a tagged release containing the workflow becomes available (e.g. `# v2.3.0`) — a comment-only refinement that does not move the pin.

## ci-workflows-20261019T134431-jay-flowers

When consuming a cross-repo reusable GitHub Actions workflow whose release tag does not exist yet, pin by the verified merge SHA and record verification evidence in the change's design doc (upstream PR number plus the first post-merge run ID that exercised the full path); defer the CI-003 version comment until the first release tag ships, then add the tag as a trailing comment without moving the SHA. Also plan a post-merge verification task for the first run on the target branch, because skip-on-missing-secret reusable workflows can leave a newly added CI gate silently inert when an org secret is not scoped to the consuming repo. Verified in unbound-force PR #752 consuming unbound-force/gaze reusable_gaze_ai_report.yml@c133b1180f26bf0b2ae433d22f6c7adf9fbff992 (gaze PR #300, dogfood run 39239267809).

## review-dispatch-20261031T003537-jay-flowers

Spec-scenario to test-lock traceability: the forward-aggregate-correlation-id change (issue #872; reviewed 2026-10-30) locked every RD-CF-001 scenario (four behavioral cross-session tests at .opencode/test/dispatch-review-runs.test.ts:826-1026 plus two Go phrase-contract locks in internal/scaffold/command_contract_test.go), RD-CF-003 (registration-surface schema lock, .opencode/test/registration-surface.test.ts:223-289), and RD-CF-002's mirror-identity scenario (pre-existing scaffold drift tests) — but RD-CF-002's 'Description carries forwarding guidance' scenario shipped with no lock. Root cause: design D7 enumerated locks by mechanism (suite / schema lock / phrase contracts / label refresh) rather than by scenario, so one scenario fell through every lock's scope. The sentence is deletable from both the plugin source and its scaffold mirror with every test green: drift tests prove only mirror==source, the registration-surface loop checks only typeof description === 'string', and the phrase contracts read command files. The codebase already had the fix pattern — tool-description content locks via expect(toolDef.description).toContain(...): dispatch-review-runs.test.ts:186, dispatch-agent-run.test.ts:1211, sibling-evidence.test.ts:218, invoke-agent.test.ts:507. Pattern: when a change ships a spec delta, enumerate every scenario per requirement and map each to a concrete lock (or a recorded, justified exemption) before declaring the test strategy complete; tool-surface prose contracts close with a one-line toContain on the registered description.

