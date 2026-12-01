---
tier: draft
compiled_at: 2026-12-01T21:31:03Z
compiled_by: dewey-distill-auto
sources:
  - review-council-1
  - review-context-skill-20260629T125308-yvonne-devlin
  - review-context-skill-20260629T125311-yvonne-devlin
  - review-pr-20260805T193241-jay-flowers
  - review-council-20260805T193254-jay-flowers
  - review-pr-20260805T201628-jay-flowers
  - review-insight-20260816T181512-jay-flowers
  - review-council-multi-model-fanout-20261002T164840-jay-flowers
  - review-council-multi-model-fanout-20261002T164850-jay-flowers
  - review-council-multi-model-fanout-20261002T164850-jay-flowers-2
  - review-insight-20261007T185906-jay-flowers
  - hero-removal-review-20261011T022008-jay-flowers
  - hero-removal-architecture-20261011T023753-jay-flowers
  - intent-drift-detection-20261012T160739-jay-flowers
  - intent-drift-detection-20261012T173202-jay-flowers
  - review-council-20261014T184912-jay-flowers
  - review-council-20261016T162812-jay-flowers
  - review-council-20261016T162819-jay-flowers
  - review-council-20261017T123525-jay-flowers
  - review-council-20261017T145233-jay-flowers
  - opsxrouter-pattern-codification-2026-10-19-swarm-20261019T212035-jay-flowers
  - intent-drift-20261020T001114-jay-flowers
  - review-workflow-20261022T225001-jay-flowers
  - adversary-provider-failure-20261029T061539-jay-flowers
  - code-review-20261102T133015-jay-flowers
  - convention-packs-20261102T031527-jay-flowers
  - documentation-20261027T190739-jay-flowers
  - documentation-gate-20261031T003530-jay-flowers
  - documentation-gate-20261031T183144-jay-flowers
  - extend-fetch-pr-review-context-20261030T010536-jay-flowers
  - issue-triage-20261102T013513-jay-flowers
  - issue-triage-20261102T013517-jay-flowers
  - opencode-v2-migration-20261102T010044-jay-flowers
  - opsx-replicator-version-floor-20261027T190849-jay-flowers
  - opsx-replicator-version-floor-20261027T190856-jay-flowers
  - review-council-20260811T174015-jay-flowers
  - review-council-20261016T191154-jay-flowers
  - review-council-20261030T212241-jay-flowers
  - review-council-20261102T043643-jay-flowers
  - review-dispatch-20261012T235630-jay-flowers
  - review-dispatch-20261015T234424-jay-flowers
  - review-dispatch-20261019T182401-jay-flowers
  - review-dispatch-20261020T165720-jay-flowers
  - review-dispatch-20261026T182053-jay-flowers
  - review-dispatch-20261028T202831-jay-flowers
  - review-dispatch-20261028T231749-jay-flowers
  - review-dispatch-20261029T133810-jay-flowers
  - review-dispatch-20261030T154511-jay-flowers
  - review-dispatch-20261030T154513-jay-flowers
  - review-dispatch-20261030T154517-jay-flowers
  - review-dispatch-20261030T154521-jay-flowers
  - review-dispatch-20261031T003114-jay-flowers
  - review-dispatch-20261031T003554-jay-flowers
  - review-dispatch-20261031T003607-jay-flowers
  - review-dispatch-20261031T183150-jay-flowers
  - review-dispatch-20261101T192329-jay-flowers
  - review-dispatch-20261101T215705-jay-flowers
  - review-dispatch-20261102T011339-jay-flowers
  - review-dispatch-20261102T013534-jay-flowers
  - review-dispatch-20261102T013536-jay-flowers
  - review-dispatch-20261102T013538-jay-flowers
  - review-dispatch-20261102T013541-jay-flowers
  - review-dispatch-20261102T014953-jay-flowers
topic: review-council
synthesis_model: gpt-6.2-sol
---

# Review Council

## Commands, Review Scope, and Gates

`/uf.review-council` (`.opencode/commands/uf.review-council.md`, 1332+ lines as of October 2026) runs Code Review, Spec Review, triage, and feedback modes. PR reviews resolve immutable base and head SHAs. In local no-PR runs where branch head equals base, review falls back to the working tree: `git diff <base_sha> -- .` for tracked edits and `git ls-files --others --exclude-standard` for untracked files.

Keep the canonical command and its scaffold copy (`internal/scaffold/assets/opencode/commands/uf.review-council.md`) byte-identical. `TestCommandContracts_CanonicalScaffoldParity` checks parity, and `normalizeCommandText` substring checks pin phrases such as `base_sha...head_sha` exactly.

The council uses CRITICAL/HIGH/MEDIUM/LOW severity and returns APPROVE, APPROVE WITH ADVISORIES, REQUEST CHANGES, INCONCLUSIVE, or UNAVAILABLE. Run through ordinary steps without inventing confirmation pauses, but honor the actual gates: Phase 1a stops on branch-caused pre-flight failures, the pre-flight skill runs in soft-gate mode, Step 7f requires human confirmation before posting, and Spec Review has per-finding consent gates (#777). The August guidance that there were no explicit gates beyond a blocking verdict is obsolete. [review-council-20260811T174015-jay-flowers]

In Spec Review, carry recorded overrides forward across reruns: a finding with the same file and root cause is already resolved, and the overrides array accumulates. Without this no-re-ask rule, fresh reviewers re-report waived findings and fix-plus-override cycles can exhaust the iteration cap citing findings already waived (opsx/spec-review-per-finding-gate, 2026-10-22).

**Originating-issue intent remains a separate gap.** `/uf.unleash` records `issue_number` in branch-scoped checkpoint state, and `.openspec.yaml` may carry `originating_issue`, but `/uf.finale` consumes those fields to emit `Closes #N` in the PR body. The review-context skill's Issue Linking protocol is conditional on an explicit PR number for `/uf.review-council`, skips the local pre-PR path used by `/uf.unleash` Step 6, and treats GitHub fetch failures as advisory. Guard checks fidelity to the spec, not to the originating issue. The pre-PR council therefore has no machine-readable path to that issue's acceptance criteria; #563 proposes required issue-ID threading and an intent-satisfaction check. [review-council-20261102T043643-jay-flowers]

## Composition, Dispatch, and Verdicts

Six review personas—adversary, architect, curator, guard, sre, and testing—are declared in `.uf/reviewer-capabilities.yaml`. Three content-only personas (envoy, herald, scribe) are discovered but never dispatched for review; AGENTS.md says “5+ Divisor agents.” Dispatch uses parallel batches capped at `max_parallel_runs: 4` (`.uf/review-matrix.yaml:72`), with `per_run_timeout_seconds: 1200`. `/uf.unleash` Step 6 satisfies the pre-PR council requirement by calling the plugin directly, not by spawning the command file.

Auto-discovered plugins under `.opencode/plugins/` do not load into sessions started before the plugins existed. Restart after scaffolding them. Without the dispatch tools, the council can perform an embodied multi-persona review and produce sound findings, but it does not produce canonical dispatch artifacts or a native `finalize_review_dispatch` verdict.

**A failed reviewer is not a failed council.** Check artifact `runs[]` statuses before retrying. Consolidation requires at least one successful structured assessment; unsuccessful runs are non-voting and contribute neither findings nor lesson proposals. Under RD-FR-025, an excluded persona does not by itself force INCONCLUSIVE or UNAVAILABLE. The `uf-fix-ci` spec and code reviews, `replicator-version-floor` rounds, `port-uf-rebase-pr`, and `review-dispatch-diff-manifest` all consolidated successfully despite adversary failures; the rebase review recorded six non-blocking advisories. [adversary-provider-failure-20261029T061539-jay-flowers, opsx-replicator-version-floor-20261027T190856-jay-flowers, review-dispatch-20261028T202831-jay-flowers, review-dispatch-20261031T003114-jay-flowers]

**Retry the missing coverage, not the whole panel.** Repeated sub-second, retryable `child_prompt_failed` errors with “Unexpected server error” and null usage, while standard-tier reviewers succeed, point to provider or model-route availability rather than a bad prompt or plan. This affected both the Vertex Opus route and, on the correlation-forwarding change, the heavy-tier `google-vertex-anthropic/enmaas/rits/zai-org/glm-5-3` route. A targeted `redispatch_failed_runs` attempt can establish persistence; stop after identical instant failures repeat, record the reduced panel in the checkpoint and final report, and consolidate the successful assessments. There is no in-round per-run retry, and rerunning the aggregate dispatch costs another panel. If missing adversary coverage matters for a security-sensitive change, use the dispatch `correlation_id` to target only the failed runs from a fresh parent session. [opsx-replicator-version-floor-20261027T190856-jay-flowers, review-dispatch-20261026T182053-jay-flowers, adversary-provider-failure-20261029T061539-jay-flowers, review-dispatch-20261031T003607-jay-flowers, review-dispatch-20261031T183150-jay-flowers]

**Read the operational verdict for pipeline progression.** Canonical review-verdict v2 maps APPROVE to `APPROVED`, REQUEST CHANGES to `CHANGES_REQUESTED`, and APPROVE WITH ADVISORIES to `ESCALATED`. The last mapping defers advisories to the existing human PR-review gate created by `/uf.finale`; it is not a mid-pipeline stop. Use `operation_verdict`, `payload.verdict`, or `workflow_result` for progression. MEDIUM and LOW findings on an otherwise approving review can be non-blocking advisories; report them rather than treating severity alone as a progression gate. [review-dispatch-20261031T183150-jay-flowers, review-dispatch-20261031T003114-jay-flowers]

The top-level `workflow_result.value` and `verdict` use the same vote-derived `calculatedWorkflowValue` as finalizer validation; `verdict_reason` and advisories remain severity-derived through `computeVerdict`. This fixes the emission/validation split seen in #764 on PR #761. Under FR-009–FR-012, a successful zero-findings ACCEPT takes precedence in feedback panels, split triage follows the persona majority, and zero-success panels pass through INCONCLUSIVE or UNAVAILABLE. Council and test-review outputs did not change because their derivations already agreed. [review-dispatch-20261102T011339-jay-flowers]

## Dispatch Identity, Recovery, and Resume

**The old two-dispatch collision is fixed.** Historically, a second dispatch in one OpenCode conversation reused the first correlation and `session-metadata.json`, mixing workflows or overwriting agent-keyed run files. A spec-then-code review (#760) or later per-item feedback review (#746) could return INCONCLUSIVE or `tier2_unavailable` despite successful runs, with “artifact commit must equal the immutable reviewed head SHA” and “run has no included plan entry.” Operators used child-session searches and manual verdict aggregation or rewrote metadata before retrying. Do **not** apply the old metadata rewrite to current dispatch state. Recovery design D5 now replaces metadata whenever supplied; correlation-release design D1 (#794, landed October 23) mints a fresh correlation per `dispatch_review_runs` invocation and repoints the session map after validation, before prompt building or session-creating side effects. Direct `dispatch_agent_run` calls still intentionally share a parent-session correlation, with metadata refreshed on supply. Check current code and live behavior before treating an open issue or old workaround as current. [review-dispatch-20261012T235630-jay-flowers, review-dispatch-20261015T234424-jay-flowers, review-dispatch-20261019T182401-jay-flowers, review-dispatch-20261020T165720-jay-flowers, review-dispatch-20261102T013534-jay-flowers, review-dispatch-20261102T013536-jay-flowers, review-dispatch-20261102T013538-jay-flowers, review-dispatch-20261102T013541-jay-flowers, review-dispatch-20261102T014953-jay-flowers]

**Durable IDs require command-level wiring.** #751 (RD-FR-027/D3) added explicit `correlation_id` lookup to `consolidate_dispatch` and `dispatch_status`; #794 made `dispatch_review_runs` return the minted ID. At #872 triage on October 30, `uf.review-pr.md`, `uf.review-council.md`, `uf.triage-issue.md`, `uf.address-feedback.md`, and `uf.unleash.md` still relied on the in-memory map. Cross-process or restarted-session consolidation therefore returned `not_found` (“no dispatch session for this session”), which `/uf.review-pr` §5a treated as a permanent failure. Audit command Markdown as well as code: capture the returned ID, persist it for resume, and pass it to subsequent calls, scoped per dispatch or feedback item. Treat the map as a same-session convenience, not a durable lookup mechanism. [review-dispatch-20261030T154511-jay-flowers, review-dispatch-20261030T154513-jay-flowers, review-dispatch-20261030T154517-jay-flowers, review-dispatch-20261030T154521-jay-flowers, review-dispatch-20261102T014953-jay-flowers]

For an already-stranded dispatch with a known correlation, call `consolidate_dispatch` from a fresh session with that explicit ID and matching provenance. On an artifact `EEXIST` collision, the finalizer uses a fresh artifact UUID rather than overwriting the first artifact. More broadly, persist phase progress: on `extend-fetch-pr-review-context`, the checkpoint and council progress files let code review resume at Divisor dispatch without repeating pre-flight, gaze, or context collection. [review-dispatch-20261102T013538-jay-flowers, extend-fetch-pr-review-context-20261030T010536-jay-flowers]

## Fix-Loop Convergence and Advisory Tracking

Fix loops converge when each blocking round addresses HIGH and MEDIUM findings, defers LOWs to verified-OPEN issues with concrete fix text, runs the full gate between rounds (`make check`: 818 Vitest tests, Go `-race` suites, coverage), and re-derives the diff from the working tree rather than reusing the prior manifest. On `unleash-deterministic-tools` (October 16), round 1 exposed structural gaps; round 2 caught byte-level defects invisible to prose review (CRLF in a single-byte checkbox flip and a staging closure missing three of eight library modules); round 3 had only LOW advisories and returned APPROVE WITH ADVISORIES. In the duplicate-check step, confirm each tracker is OPEN and contains the corresponding finding and fix text; then treat it as addressed by tracking rather than re-raising it (#741–#743).

Batch related fixes into one delegated judgment run rather than delegating each finding separately. On `replicator-version-floor`, one Cobalt Crush pass handled all eight first-round findings, and the second round returned APPROVE WITH ADVISORIES with one new LOW. The HIGH was a process gap: filing website#337 and recording issue numbers in CHANGELOG and `tasks.md`, not editing `checks.go`. The machine-visible floor gap required adding `Detail: "version floor: v0.7.0"` to all three serialized outcome classes and extending the JSON round-trip test, not weakening the spec to match a narrower design message table. [opsx-replicator-version-floor-20261027T190849-jay-flowers]

**Read retrospective learnings before drafting findings.** Grep the changed `.uf/dewey/learnings/*.md` files for touched function and gate names. Corroborate documented advisories rather than re-reporting them as novel. On `init-override-stubs-gitignore-sync`, the 18 learnings already covered the `.gitignore` failure ordering, split `subToolResult` error-field conventions, a tautological stub test, machine-dependent `LookPath` tests, and the missing label on docs issue #916. [code-review-20261102T133015-jay-flowers]

Also use the learnings as a defect-observation queue. Sort by `created_at` relative to fix commits; for each learning newer than the last fix, grep the named file for the prescribed state and report it if absent. Spot-check older learnings. With a learnings-only head commit, treat all diff learnings as fresh and route them by tag rather than dismissing them as out of scope: `uf-workflow-testing` to Tester, `plugin-architecture` to Architect, and `review-council`/`documentation-gate` to Curator (PR #745). For a learning that says “add a test,” corroboration alone is not closure: the regression test must land or the learning must cite a verified-open tracker. Raise a finding if neither exists. [review-council-20261016T191154-jay-flowers]

**Advisory prose is not a tracker.** An APPROVE WITH ADVISORIES follow-up can disappear if it exists only in dispatch context and the PR's prior-verdict summary. On PR #898, the docs follow-ups had verified-open trackers (#891 and website#360), but the tier-escalation governance follow-up was never filed. Verify tracker existence and state before marking an advisory addressed; file actionable follow-ups during the same iteration, or make filing an explicit blocking task if it is required. [review-dispatch-20261101T192329-jay-flowers]

## Documentation Gates and Cross-Repo Remediation

For user-facing scaffold changes, prepare three documentation surfaces before council: in-PR updates to `docs/architecture.md`, `docs/configuration.md`, and `CHANGELOG.md`; a docs-labeled follow-up issue in the current repo; and a website issue under the constitution's Cross-Repo Documentation rule, including tutorial disposition when relevant. The reviewer-capabilities ownership change used #886 and website#350 (docs and tutorial), the latter covering registration via `.opencode/agents/divisor-<name>.md`, `.uf/review-matrix.yaml`, and `.uf/reviewer-capabilities.yaml`. [documentation-gate-20261031T183144-jay-flowers]

A dispatched Curator is read-only: invocation prohibitions override the agent definition's `gh issue create` step. Verify referenced issues with `gh issue view <N> --repo <owner>/<repo> --json number,title,state,labels`; if an issue is missing, emit a structured finding with the complete filing command for the parent. The correlation-forwarding review verified #879 (OPEN, docs label) and website#348 (OPEN) without child-run filing. In uncommitted-local review, also read the working-tree file before calling documentation missing when context says it was committed in HEAD. On `replicator-version-floor` round 2, the diff showed only the added #844/website#337 traceability line; the full CHANGELOG entry and upgrade path were already in HEAD `4b3d0fe0`. [documentation-gate-20261031T003530-jay-flowers, documentation-20261027T190739-jay-flowers]

Cross-repo actions such as filing a website issue or commenting on a docs issue cannot be cleared by local edits or by the review child, and can deadlock local no-PR review at REQUEST CHANGES even with clean code. The parent should execute the actions exactly as specified in the findings, record the URLs or issue numbers in-repo (e.g., `proposal.md` Documentation Impact and CHANGELOG), and run one confirmation round with read-only `gh issue view` verification. On `fix-tui-git-output-leak` (October 14), this moved the review from six findings to three to APPROVE WITH ADVISORIES.

An explicit, in-scope human deferral is also a valid disposition. Record who decided, when, through which gate, and exactly what was deferred. On `sibling-evidence-agent-guidance`, the CHANGELOG recorded jflowers's October 30 curation-gate decision to defer in-repo docs, website, and tutorial issues. The next Curator verified the record and tracker state instead of reinstating the HIGH finding. Retain scope notes as non-blocking advisories if useful; do not override the recorded human decision. [review-council-20261030T212241-jay-flowers]

## Convention Packs and Governance

There are two pack consumer classes. `build_review_prompts` auto-discovers `.opencode/uf/packs/*.md` and injects every pack into dispatched child prompts (PR #692, FR-004); this replaced general prompt-pack loading in `uf.review-council.md`. It does not supply packs to the command executor for prose it writes itself. `/uf.review-pr` §3.9 still documents a manual ladder—directory check, `default.md`, language-specific `go.md`/`typescript.md`, `-custom.md`, and `severity.md`—including passing loaded content to children. `/uf.review-pr`, `/uf.review-council`, and `/uf.triage-issue` also load review-voice packs for executor-authored prose. Before adding `list_convention_packs` or removing a ladder (#670), classify all consumers, including `/uf.cobalt-crush`, `/uf.agent-brief`, and `/uf.address-feedback`, and update the byte-identical scaffold mirrors. [convention-packs-20261102T031527-jay-flowers]

Rules added to auto-discovered packs change repo-wide review behavior and count as user-facing governance, not exempt internal, test, CI, or spec work. Repo-local packs such as `determinism.md` require a current-repo docs tracker, not a website issue; precedents are #720 and #762 (the latter references #758). Verify the live rules and spec delta, check for duplicate trackers, and either document the live rule inventory or explicitly scope the existing listing. Pack versions drift quickly (`determinism.md` went from 1.1.0 to 1.4.0, adding DE-007/DE-008); first check whether any user-facing docs enumerate the rules at all, since CHANGELOG may be the substantive record. [issue-triage-20261102T013513-jay-flowers, issue-triage-20261102T013517-jay-flowers]

## Review Checks That Catch Real Defects

- **Tester:** Sole dissent on the `fix-review-pr-step7-gate` spec: HIGH gaps in pass/fail criteria for verification tasks and no task for the zero-findings APPROVE scenario—the reported bug itself.
- **Curator:** Most actionable verdict on `scaffold-dcp-config`: missing CHANGELOG and docs issue (#503) while five agents approved with LOWs. Verify claimed issues are OPEN.
- **Guard:** Watch for `.opencode/commands/` changes not mirrored in `internal/scaffold/assets/`; `TestEmbeddedAssets_MatchSource` caught a dismissed finding in CI. When removing a hero, grep all constitution sections for stale references.
- **Regression testing:** Three of five reviewers independently caught a bug-fix proposal without regression tasks (TC-006). Test the original failure (`strings.NewReader("y\r")`, not `"y\n"`), and verify coverage claims in the files.
- **Documentation and traceability:** Look for missing CHANGELOG entries, stale AGENTS.md structure comments, and missing content assertions in activation-test branches. Where implementation deliberately takes a simpler path than aspirational spec language, cite the design decision in a code comment; specs should state the minimum required imports.
- **Dispatch/recovery symmetry:** Audit every caller of a helper that returns a status alongside its payload. `resolveTimeoutLimits` warned on the dispatch path but silently dropped `degraded` on redispatch, shrinking a 1200-second window to 600 seconds on the rescue path; a new `restorePriorRunFile` caller similarly dropped the failure report. Sharing `derivePerRunTimeoutMs` was not enough while dispatch and redispatch duplicated its input wiring. Extract invariant assembly and pin each path with a non-default `per_run_timeout_tiers` test (PR #860). [review-dispatch-20261028T231749-jay-flowers, review-dispatch-20261029T133810-jay-flowers]
- **Provenance contracts:** Update validators in lockstep with writers when a field becomes optional. PR #898 fixed the finalizer's rejection of successful host and host-resolved-advisor runs with a legitimately null `resolved_parent_variant` (seen as INCONCLUSIVE on Dewey PR #135). Keep `resolved_parent_model` required and mirror the narrow fix into the scaffold. [review-dispatch-20261101T215705-jay-flowers]
- **Derived fields and spec parity:** `extend-fetch-pr-review-context` approved on iteration one with four successful reviewers and 13 advisories (four MEDIUM, nine LOW). Prioritize guarding `IS_FORK` against an empty `base_repository` on non-github.com URLs and back-porting the zero-checks carve-out to FR-013: empty stdout plus “no checks reported” on stderr at exit 1 means passing. Other debt included triplicated `gh` availability/auth setup and `findGhArgv` helpers that belonged in the shared mock harness. [extend-fetch-pr-review-context-20261030T010536-jay-flowers]
- **Test harnesses and error branches:** `review-dispatch-diff-manifest` approved with eight advisories (four MEDIUM, four LOW), including duplicated `withBun` setup and no coverage for `manifest_write_failed` or `chunkSection`'s mid-hunk split. Reuse the shared harness and test new error and boundary paths. [review-dispatch-20261031T003114-jay-flowers]
- **Golden-test site labels:** Re-derive all labels in touched files from actual content, not diff offsets. A corrected stale label can move in an unedited region. Check hunk-adjacent labels against hunk boundaries and reconcile divergent references to the same site; the correlation-forwarding review confirmed both patterns. [review-dispatch-20261031T003554-jay-flowers]
- **Runtime migration:** For the OpenCode v2 spike (#798), confirm whether the plugin runtime is Bun or Node and inventory all `Bun.*` calls, not just `createBunYamlParser`. Review dispatch also uses `Bun.spawn` for production `gh` subprocesses. The Node-side Vitest shims (`bun-runtime.ts`, `gh-spawn-mock.ts`, `yaml-subset.ts`) and the parser's explicit fail-closed `Bun.YAML.parse` error are existing compatibility seams. [opencode-v2-migration-20261102T010044-jay-flowers]

## Adjacent Review-Workflow Patterns

Triage that resolved dependency, parity, and verification questions before spec review produced a clean 5/5 APPROVE with zero HIGH/CRITICAL (#295). Scaffold-embedded skills are structurally guaranteed present, so fallback logic adds a second path to maintain.

Watch for collateral gating in command files: one condition controlling both framing text and the `AskUserQuestion` prompt caused the `/uf.review-pr` Step 7 gap (#441). Each conditional block should gate exactly its own instructions. For intent fidelity, MODIFIED and REMOVED requirements on the same file both need tasks, PR-scoped checkpoint keying needs `key` in every call, and a reversed design decision requires a proposal update.

Coverage gates that derive package scope from `git merge-base` can pass vacuously on uncommitted work. Classify packages by actual purity: `internal/artifacts` and `internal/schemas` perform filesystem I/O and belong in the 80% helper scope. Fresh swarm worktrees cannot read untracked spec directories; pass pinned design content verbatim in `shared_context`, cherry-pick worker branches, and run `scan_conflict_markers`.

## History

- **May 2026:** Five-reviewer council; 3/5 independently caught a missing regression-test requirement, demonstrating the value of separate domain reviewers.
- **June:** Triage-before-spec produced a clean 5/5 APPROVE; scaffold-embedded skills treated as hard dependencies.
- **August:** Adversary, Architect, Guard, SRE, and Tester lineup; Tester-only dissent, scaffold parity, and collateral gating (#441). The no-explicit-gates guidance from this period is stale. [review-council-20260811T174015-jay-flowers]
- **October 2:** `opsx/review-council-multi-model-fanout` recorded working-tree fallback, plugin session reload, and coverage-scope classification.
- **October 14–17:** Parent-executed cross-repo remediation, verified deferrals, gates between rounds, and learnings-as-queue codified (PR #745).
- **October 22:** Spec Review per-finding consent and override carryforward (#777).
- **October 23 onward:** Per-invocation correlations and replace-on-supply metadata closed the old aggregate dispatch collision; later triage identified command-level ID forwarding as a separate integration gap (#872). [review-dispatch-20261102T013534-jay-flowers, review-dispatch-20261030T154517-jay-flowers]
- **Composition and execution evolution:** Five reviewers became six review plus three content-only personas; driver sessions gave way to direct plugin dispatch in `/uf.unleash` Step 6; the per-run timeout rose from 600 to 1200 seconds, with a parallel cap of four.
