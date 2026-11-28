---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - config-migration-20261102T001503-jay-flowers
  - determinism-20261101T225411-jay-flowers
  - fullsend-inference-20261102T021703-jay-flowers
  - issue-triage-20261102T013213-jay-flowers
  - issue-triage-20261102T013215-jay-flowers
  - issue-triage-20261102T013220-jay-flowers
  - opsxspawn-subtask-classification-params-20261026T023820-jay-flowers
  - preflight-20261102T212346-jay-flowers
topic: uf-unleash
---

## config-migration-20261102T001503-jay-flowers

Cutover issues that flip configuration defaults across an organization are strongest when they bind three resilience elements into the tracker itself (pattern observed in unbound-force issue #807, OpenCode v2 Phase 5): (1) explicit pre-start gates tied to upstream stability signals (plugin API stable, no open critical compatibility bugs, prior-phase dogfood complete) so the cutover cannot begin on an unstable target; (2) an all-at-once per-file conversion rule — a file using any new-shape field is read as the new shape wholesale, never mixed — which eliminates ambiguous parse states during staggered per-repo migration; and (3) a rollback mapped to revertible commits plus a security-fixes-only support branch cut from the pre-cutover commit with a defined archival window (90 days). When config shapes change, explicitly re-adding security-relevant ask rules in the new shape (e.g., the external_directory ask rule preserving the v1 security posture) prevents silent security-posture regression, because the new format's defaults may not preserve the old format's deny-by-default behavior.

## determinism-20261101T225411-jay-flowers

The rewritten /uf.run-pipeline-plan command (update-run-pipeline-plan change, PR #839) deliberately retains four orchestrator-side mechanical steps as command prose — paused-exit heading recognition, the [BLOCKED: <variant>] todowrite annotation, the disk-handoff verification loop, and the closes-linkage gh pr view / gh pr edit backstop — as a documented DE-001 trade-off recorded in the change proposal's Principle VI section under the determinism pack's Conflict Resolution rule. Issue #842 tracks their extraction into tested uf-workflow plugin tools. Reviewers who encounter mechanical prose in this command should cite #842 as the tracked deferral instead of filing a new determinism violation. Implementation note: the paused-exit variant-to-re-run-class mapping (mid-pipeline vs tier-routing variants) is deterministic routing that belongs inside the recognition tool per DE-006, not re-derived by the orchestrator.

## fullsend-inference-20261102T021703-jay-flowers

Fullsend inference-auth gotcha (surfaced triaging unbound-force issue #730): the `.fullsend/config.yaml` WIF settings — `inference.project` and `inference.wif_provider`, backed by the `FULLSEND_GCP_PROJECT_ID` and `FULLSEND_GCP_WIF_PROVIDER` repo secrets — carry the Vertex inference route that Claude Code agent runs in all four org repos (unbound-force, replicator, gaze, dewey) depend on; they are not OpenAI credentials even though the repos share one OpenAI account. Corroboration: fullsend v0.46.0 renamed the setup flags `--inference-wif-provider`/`--inference-project` to `--vertex-wif-provider`/`--vertex-project`. Deleting those secrets or the GCP identity-pool provider mapping (as issue #730's original body checklist proposed) would break every agent run. A self-deployed agentgateway replaces only the long-lived OpenAI API key: keep Vertex on WIF, allowlist the repos via strict GitHub-OIDC jwtAuth, remove per-model x-api-key, and route only `gateway/<model>` entries through it. The gateway route requires fullsend v0.47.0+, and org CLI pins diverge (v0.47.1, v0.43.0, v0.38.0, v0.38.0), so per-repo version upgrades are the first prerequisite of any gateway rollout.

## issue-triage-20261102T013213-jay-flowers

Router-Pattern collapse proposals — collapsing a fixed per-task tool sequence into a single intent-level tool — can be triaged against governance text rather than taste. Determinism pack rules DE-005/DE-006 enumerate exactly which routing concerns belong inside tools ("exit-variant selection, batch scheduling, failure-stop"), so a proposal whose absorbed sequence maps onto that enumeration is directly verifiable. unbound-force#757 (uf.unleash Step 6 per-task lifecycle: worktree create → spawn → wait → merge → conflict scan → cleanup → mark complete) models the full validation signal set: (1) the collapsed sequence is judgment-free, with every branch determined by the previous call's structured result; (2) the judgment boundary is explicit — batch composition, conflict resolution, and (until later phases) worktree MCP calls stay with the LLM; (3) platform constraints are verified rather than assumed — the @opencode-ai/plugin SDK exposes no MCP tool invocation, executeAgentSession is directory-scoped, and the 1,800s per-run timeout ceiling bounds granularity to per-task/per-batch; (4) scope is phase-gated with the cross-repo ask (unbound-force/replicator) deferred as conditional. A collapse proposal missing the explicit judgment boundary or the verified constraints warrants NEEDS-CLARIFICATION even when the sequence itself looks mechanical.

## issue-triage-20261102T013215-jay-flowers

When triaging Router Pattern (intent-level tool collapse) proposals, validity hinges on three structural signals: (1) the target sequence is judgment-free — every branch is a lookup on a structured result (determinism pack DE-005); (2) the proposed tool boundaries fall on verified platform constraints — which operations are LLM-only MCP calls versus plugin-native child-session spawning, and whether granularity respects the 1,800s per-run timeout ceiling (per-task/per-batch, never whole-phase); and (3) scope is gated — spike-first phases and cross-repo contingencies deferred with explicit "only if needed" conditions rather than committed. Issue #757 (uf.unleash Step 6 per-task lifecycle collapse) exhibits all three: its phase boundaries (decision-tail collapse, batch spawn, cross-repo option) track the @opencode-ai/plugin SDK constraints exactly, making the feasibility claims objective rather than aspirational. Weak-signal variants to reject or clarify: proposals that name a tool but leave the boundary undefined, or that absorb judgment steps (conflict resolution, batch composition) into the tool against DE-006.

## issue-triage-20261102T013220-jay-flowers

Triage of Router Pattern (intent-level tool collapse) proposals maps directly onto the determinism pack's rule ladder: DE-005 mandates collapsing judgment-free tool sequences into single intent-level tools; DE-006 requires the proposal to state its judgment boundary (what stays with the LLM); DE-007 requires the implementing tasks.md to carry seam-verification tasks naming the three layers (registration surface with input-schema parity, documented output shape, write→read round-trips) — codified from issue #765 after the #716 migration stream broke at its seams in live use (#732: the @opencode-ai/plugin tool() helper silently ignores non-zod args shapes); and DE-004 operationalizes qualitative size claims like "materially fewer steps" as measurable line/token deltas. Hallmarks of a well-formed collapse proposal: constraints verified against the platform (SDK client exposes no tool-invocation method; per-run timeout ceiling bounds tool granularity), phased decomposition with per-phase spec tiers (OpenSpec opsx/<name> per phase), and acceptance criteria whose done-state requires only the feasible phase to ship plus a documented spike for the gated phase.

## opsxspawn-subtask-classification-params-20261026T023820-jay-flowers

2026-10-26, branch opsx/spawn-subtask-classification-params: the uf_delegate_command harness timeout can fire AFTER a cobalt-crush-dev child session has already completed its work — in this change's Phase 3 (tasks 3.1 and 3.3) the delegation envelope returned DELEGATE_FAILED retryable while the child had in fact finished; the work landed in the working tree and tests ran green. Before re-delegating any timed-out uf_delegate_command call, always check git status/diff for the expected artifact and run the relevant tests; re-delegating completed work wastes a full child session and can duplicate edits.

## preflight-20261102T212346-jay-flowers

When classifying check failures as branch-caused vs pre-existing via a merge-base worktree baseline, run the branch's check script (resolved from the primary checkout root) with the worktree as cwd, rather than re-running the worktree's copy of the script. Git-excluded script trees (e.g. stealth installs under git-excluded .uf/scripts/) do not exist in a merge-base worktree, so re-running the worktree's copy would fail every baseline and misclassify all failures. Pinning the script and varying only the code under test (via cwd) is exactly the variable causality classification asks about; expose the primary root to scripts through an env var (UF_PREFLIGHT_PROJECT_ROOT) so they can locate their config. Validated in opsx/preflight-project-checks design decision D5 with round-trip coverage (pre-existing and branch-caused classifications both verified against merge base e64a6564).

