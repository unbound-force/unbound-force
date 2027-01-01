---
tier: draft
compiled_at: 2026-12-27T23:17:44Z
compiled_by: dewey-distill-auto
sources:
  - governance-20261014T123131-jay-flowers
  - governance-20261014T151521-jay-flowers
  - governance-20261014T151535-jay-flowers
  - security-gate-delegation-20261014T220250-jay-flowers
  - principle-vi-evidence-20261015T020323-jay-flowers
  - gatekeeping-20261016T195913-jay-flowers
  - gatekeeping-20261016T195917-jay-flowers
  - gatekeeping-20261019T022432-jay-flowers
  - gatekeeping-20261019T111057-jay-flowers
  - gatekeeping-20261019T153511-jay-flowers
  - gatekeeping-20261019T161132-jay-flowers
  - gatekeeping-20261020T170535-jay-flowers
  - gatekeeping-20261020T170544-jay-flowers
  - ci-governance-20261020T170549-jay-flowers
  - coverage-governance-20261022T192847-jay-flowers
  - gatekeeping-20261022T192853-jay-flowers
  - gate-integrity-20261102T033528-jay-flowers
  - gate-integrity-20261102T041749-jay-flowers
  - gatekeeping-20261028T174501-jay-flowers
  - address-feedback-20261107T162509-jay-flowers
  - agent-permissions-20261108T185716-jay-flowers
  - agent-permissions-20261108T185722-jay-flowers
  - agent-permissions-20261108T185724-jay-flowers
  - agent-permissions-20261108T185726-jay-flowers
  - agent-permissions-20261108T185728-jay-flowers
  - documentation-20261110T231529-jay-flowers
  - documentation-gate-20261103T213122-jay-flowers
  - documentation-gate-20261105T170132-jay-flowers
  - documentation-gate-20261105T174845-jay-flowers
  - documentation-gate-20261110T152112-jay-flowers
  - documentation-gates-20261110T212607-jay-flowers
  - gate-command-20261102T165028-yvonne-devlin
  - gatekeeping-20261106T144805-jay-flowers
  - gatekeeping-20261106T184859-jay-flowers
  - gatekeeping-20261107T160726-jay-flowers
  - gatekeeping-20261107T202320-jay-flowers
  - gatekeeping-20261109T212642-jay-flowers
  - gatekeeping-20261110T195032-jay-flowers
  - gatekeeping-20261110T211150-jay-flowers
  - gatekeeping-20261110T212402-jay-flowers
  - governance-gates-20261102T150915-yvonne-devlin
  - governance-gates-20261102T165026-yvonne-devlin
  - instruction-gates-20261115T204703-jay-flowers
  - instruction-quality-20261106T175303-jay-flowers
  - instruction-quality-20261110T190804-jay-flowers
  - instruction-quality-20261112T183643-jay-flowers
  - instruction-quality-20261207T034709-jay-flowers
  - quick-fix-push-state-catch-to-zero-20261025T195221-jay-flowers
  - review-dispatch-20261025T200956-jay-flowers
  - review-process-20261107T162457-jay-flowers
  - spec-governance-20261105T151807-jay-flowers
  - determinism-20261116T071222-jay-flowers
  - issue-triage-20261102T025707-jay-flowers
  - spec-review-gate-20261220T203341-jay-flowers
topic: gatekeeping
synthesis_model: gpt-6.2-sol
---

# Gatekeeping

Compiled 2026-10-25 from 16 learnings (2026-10-14 to 2026-10-22); source: AGENTS.md Behavioral Rules, Gatekeeping.

## Current State (October 2026)

### The Protected Set

- AGENTS.md Gatekeeping rule: MUST NOT modify quality/governance gates — coverage thresholds, CRAP scores,
  severity definitions, CI flags, agent settings, constitution MUST rules, review limits, workflow markers, and pinned
  dependency versions. Violations are CRITICAL severity.
- Agents MUST report and stop when exception conditions are missing or a change would weaken, bypass, or disable a
  gate; the human is the final gate authority (agents report and stop; the human decides).
- Concrete protected values: npm runtime pins (@opencode-ai/plugin), GitHub Action `uses:` SHA pins, coverage floors
  (.opencode/vitest.config.ts, coverage-gate.json), review-matrix values (per_run_timeout_seconds).
- Instruction-lint marker/body mismatches can be governance changes in disguise: fixing IL-021 mismatches in SC-006, MP-011, and TC-010 would change either review severity or the force of a clause, even if the edit looks like lint cleanup. [gatekeeping-20261109T212642-jay-flowers]
  The PR #1001 / ADR-003 precedent is to fix wording-only IL-022 and IL-023 warnings inline, record options and a recommendation for the force-changing fixes in a Proposed ADR, and leave severity definitions and the advisory gate unchanged pending maintainer decision. [gatekeeping-20261109T212642-jay-flowers]

### Lockstep Records

- A protected value is a record set, not a number. A pin bump must move every record together: manifests
  (package.json), scaffold mirrors, exact-version test constants (scaffold_test.go), AGENTS.md Technology
  Stack (plus Node engine floor), and mandating spec MUSTs (e.g., SC-FR-003 "Reproducible Plugin
  Dependencies"). The lockfile and its rollback baseline hashes left the record set when
  stop-shipping-plugin-lock stopped shipping the lock; provenance now rides the manifest pins and
  plugin-package-provenance.json.
- Spec mandates are reconciled via a MODIFIED requirement anchored to the unarchived predecessor's text
  (supersession reconciliation on archive). Moving only test constants and AGENTS.md leaves the spec MUST contradicted
  by manifests and testdata; the stale pin flows into baseline specs when the change archives.
- Pins stay exact and immutable — never a mutable tag or name-addressed ref. The process conditions (rationale,
  verification, rollback, validation, commit scope), not the pin format, are the gate.
- A security bump may amend its own live, unarchived OpenSpec delta in the same PR under the documented pin-update exception: limit the amendment to version literals and override enumerations, sweep every literal site, preserve requirement intent, and record the GHSA IDs and rollback in the CHANGELOG. [gatekeeping-20261106T184859-jay-flowers]
  Leaving the delta untouched can archive a mandate for a known-vulnerable exact pin that already contradicts the merged manifest. [gatekeeping-20261106T184859-jay-flowers]
- When a security pin rides an active change branch, update its proposal Impact and design Gatekeeping statements so they describe the delivered branch, and amend the governing unarchived override enumeration as well as the manifests, mirrors, provenance, tests, CHANGELOG, and docs. [gatekeeping-20261110T212402-jay-flowers]
  For example, adding an override to tests alone leaves it outside the spec mandate if SC-FR-003 still enumerates only toml, zod, and uuid. [gatekeeping-20261110T212402-jay-flowers]
- Reconcile a changed enforcement mechanism in the capability that owns the gate requirement, not just the capability that owns the command being edited. [spec-governance-20261105T151807-jay-flowers]
  In PR #957, the scaffold capability explained the lockless install in design D2, but the CI capability still required locked `npm ci` as part of the `plugin-test` coverage-gate path; search unarchived deltas for the old mechanism and amend or coordinate with the owning change in the same PR before archive. [spec-governance-20261105T151807-jay-flowers]
- Tracking a previously ignored lockfile can expose existing vulnerable transitive pins to OSV-Scanner for the first time. [gatekeeping-20261107T160726-jay-flowers]
  PR #958 addressed that exposure with narrow exact-pin changes (zod 4.1.8→4.6.6, toml 4.2.0→5.0.1, and vite 8.3.2→8.3.6), a distinct CHANGELOG Fixed entry tying the advisories to the newly tracked lockfile, dated provenance with upstream git heads and sha512 integrities, and lockstep updates to exact-version tests and scaffold mirrors. [gatekeeping-20261107T160726-jay-flowers]
  The exception still required enforcement and evidence: passing OSV-Scanner and npm audit, reproducible pin tests and plugin-suite validation, rollback documentation, and normal review and CI approval. [gatekeeping-20261107T160726-jay-flowers]
- For a security override, put the advisory ID, root cause, verified provenance and date, explicit rollback, and spec reference in the tracked CHANGELOG rather than relying on the commit message. [gatekeeping-20261110T195032-jay-flowers]
  Ship override-specific rollback instructions in the same commit on both the CHANGELOG and the runbook’s provenance paragraph; the reusable runbook wording is “a revert of the pin commit for the override in question,” not a reference to an earlier pin change. [gatekeeping-20261110T211150-jay-flowers]
  PR #1031 needed follow-up commit b909c9b3 because a green scan and verified provenance did not satisfy the separate rollback condition. [gatekeeping-20261110T211150-jay-flowers]

### Staged Override Posture

- HIGH at spec-review time, pre-disposition (the council verdict is the remaining gate); MEDIUM post-human-override
  with documented authorization (approver/date/rationale/rollback/scope).
- Before accepting an override, verify: (1) human authorization documented in-repo (design/proposal/CHANGELOG plus
  the overridden council verdict); (2) every enforcement gate still enforces at the new value — all records moved
  together; (3) the value remains exact and immutable; (4) rollback plus reproducible validation evidence exist; then
  classify the unsatisfied exception condition MEDIUM, naming PR review and CI approval as completing conditions.
- Re-flagging HIGH post-override contradicts the governance model; silence erases the audit trail. Standing
  overrides make re-review loops waste: the maintainer records REQUEST CHANGES as the TERMINAL verdict for spec and
  code review and proceeds — re-review cannot change the verdict while the override stands. The per-finding human
  decision gate (recommendations before fixing) keeps the override legitimate: every other finding is fixed; only the
  declared item is overridden.
- Maintainer posture: honest declaration plus moved gates, not stealth — declare scope in proposal/design (derived
  from the lock diff, new packages called out), move every record, document rollback, run the local verification suite
  (audit, engine floor).
- The spec-review dispatch layer enforces a hard cap of 4 iterations per gate session (initial review plus 3 fix iterations), and per-finding apply decisions require a subsequent recorded APPROVE to complete the gate. [spec-review-gate-20261220T203341-jay-flowers]
  Spending fix iterations re-reviewing mid-implementation spec amendments can leave later adjudicated fixes unverified. [spec-review-gate-20261220T203341-jay-flowers]
  In the 2026-12-20 `038-merge-shipped-reviewers-into-matrix` `/uf.unleash` run, the four verdicts were REQUEST CHANGES, APPROVE WITH ADVISORIES, REQUEST CHANGES, and REQUEST CHANGES; two fix iterations went to re-reviewing amendments made after implementation had started. [spec-review-gate-20261220T203341-jay-flowers]
  After the human marked all ten findings from iteration 4 as apply and the fixes landed in `c72fb941`, the verifying re-dispatch failed non-retryably with `spec_review_iteration_cap_exceeded`. [spec-review-gate-20261220T203341-jay-flowers]
  `relay_spec_review_gate` reported `gate_paused=false` with zero undecided findings, but the gate could not close because the required approving iteration could not be dispatched. [spec-review-gate-20261220T203341-jay-flowers]
  Use the tool-rendered spec-review pause (`format_unleash_exit`, variant `spec-review`); closure requires the human to re-adjudicate as overrides (an all-override decision set completes the gate without a new iteration), change the review limit through governance, or verify manually. [spec-review-gate-20261220T203341-jay-flowers]
  Never reset, delete, or bypass the iteration registry or dispatch store: tampering with this review-limit gate is a CRITICAL violation. [spec-review-gate-20261220T203341-jay-flowers]

### Authorized Strengthening Path

- Weakening a gate without documented human authorization is a violation to flag; strengthening through a full
  spec-workflow governance change is the authorized path — noted, not flagged (assess against the archived
  gatekeeping-protection scenarios, archive/2026-04-28-gatekeeping-protection/).
- Exemplar — ts-plugin-coverage-gate (issue #780): plugin statements floor 90→94 in .opencode/vitest.config.ts
  with design decisions D1–D7, a provenance comment naming recorded baselines and the governing issue,
  AGENTS.md/CHANGELOG documentation, and executable proof of both gate modes (passing: 95.18% ≥ 94; failing: CLI
  override --coverage.thresholds.statements=96 exits 1 naming metric, measured value, threshold). The 94 percent floor
  is governance-controlled.
- Floor methodology: set below the measured baseline with headroom for cross-platform instrumentation divergence
  (macOS local vs ubuntu-latest CI — the class that forced the CRAP-load ratchet's 0.5 epsilon); integer floors
  only; re-measure fresh per raise.
- In-session maintainer authorization satisfies traceability once recorded in change artifacts: design decision
  (approver/date/rationale/rollback/scope), proposal Impact entries for the canonical file plus scaffold mirror,
  CHANGELOG note, task record. Durable closure: an explicit maintainer ratification comment on the implementing PR
  before merge. On a ratification request: assess valid and DATA-DRIVEN, recommend ACCEPT plus the comment — not
  revert/re-apply or a split chore change (that applies only with no in-artifact authorization); never perform the
  GitHub mutation or reply in the maintainer's stead.
- Wiring an already-authorized limit into execution is not a gate modification when the configured value previously depended on an LLM copying it into a tool argument and the change preserves the canonical configuration and existing schema bounds. [gatekeeping-20261028T174501-jay-flowers]
  In `openspec/changes/derive-per-run-timeout` (issue #849), the reusable spec pattern is to leave the canonical config byte-for-byte unchanged; add only optional schema fields whose defaults preserve the existing `TimeoutSchema` maximum and provide no per-tier overrides; explicitly state that wiring raises the effective floor to the already-authorized `.uf/review-matrix.yaml` value `limits.per_run_timeout_seconds: 1200` under D11; and add a verification task that diffs both the canonical config and its scaffold mirror against the base branch and confirms the schema bound is unchanged. [gatekeeping-20261028T174501-jay-flowers]
- When review feedback on a docs-only chore calls for a new CI gate, fix the symptom within the PR’s scope and split the gate into a spec-governed change: AGENTS.md requires a spec workflow for CI changes, and bundling the gate would cross the MP-007/MP-008 tier boundary even though adding it weakens nothing. [address-feedback-20261107T162509-jay-flowers, review-process-20261107T162457-jay-flowers]
  Anchor the deferral when it is made: file a tracked follow-up before or with merge, link it from the PR description or fix commit, and seek reviewer concurrence in the original thread if the item was required before merge; a retrospective entry naming the gate also preserves the deferral, but does not establish concurrence. [address-feedback-20261107T162509-jay-flowers, review-process-20261107T162457-jay-flowers]
  The truncation fix in PR #949 shipped without the requested gate, and the defect recurred on PR #968; scope the follow-up as a detection backstop, not a repeat of the payload persistence fix in issue #941 / PR #949. [address-feedback-20261107T162509-jay-flowers, review-process-20261107T162457-jay-flowers]
  Under DE-001, implement the completeness gate as a tested executable that parses `.uf/dewey/learnings/*.md` and rejects bodies lacking terminal punctuation or sitting at the approximately 512-character cap. [address-feedback-20261107T162509-jay-flowers]
- An advisory gate needs an owned escalation issue naming both the tightening criterion and the baseline cleanup it depends on. [gatekeeping-20261107T202320-jay-flowers]
  PR #958’s design and `.uf/preflight.yaml` documented that instruction lint would become required after clearing the IL-010 error and warning backlog, but unlike the residuals tracked in #971, the prerequisite cleanup and tightening review had no scheduled owner. [gatekeeping-20261107T202320-jay-flowers]

### Review Hygiene

- Diff changed files against the declared Impact list before approval: undeclared pin bumps are violations even in
  spec review mode (1.4.10→1.19.0 plus transitive cascade rode opsx/clarification-marker-superset with no covering
  task while proposal/design claimed "no new dependencies").
- Workflow `uses:` SHA bumps everywhere require documented rationale, upstream API-verified SHA (CI-002: resolve the
  tag via the API, never from memory), rollback to the previous SHA, and validation evidence — inside the carrying
  change, or as a separate CI-reliability change / dependabot PR under its own commit scope.
- Cross-repo: artifact consumers in other repos' reusable workflows (gaze's reusable_gaze_ai_report.yml downloading
  coverage-out) may run only on push to main, so an upload/download major-version incompatibility is invisible in PR
  CI until post-merge — check every artifact consumer before bumping an artifact-producing action.
- Multi-layer codification (constitution, AGENTS.md rule, pack, skill): pin RFC 2119 classification per rule per
  layer and keep MUST wording identical — a pack-level SHOULD cannot relax a constitution-level MUST, and a
  derived-layer softening qualifier creates citable strictness divergence. Restatement is the mechanism, not a DRY
  violation (each layer loads in a different context); the cost is wording drift, so cross-layer wording diffing is an
  explicit spec-review step.
- Evidence hygiene: compute growth percentages from the same units as the reported counts (a token delta over a word
  baseline inflated 44% where the reported words compute to ~34%).
- When triaging a validation-gate CLI integration into a pre-commit or pre-push hook, CI step, or agent validation loop, require exit-code propagation as an explicit acceptance criterion: a harness that swallows the CLI's nonzero exit silently turns the gate into a no-op. [gate-integrity-20261102T041749-jay-flowers]
  unbound-force#584, which wires `uf gate` as `validation_loop.script` on FullSend harnesses, makes verification of exit-code semantics in the harness loop a deliverable; flag similar work that omits this check. [gate-integrity-20261102T041749-jay-flowers]
- Scope old-SHA-absence checks to functional locations such as `.github/workflows` when the old SHA is intentionally retained in the CHANGELOG and spec artifacts for rollback. [gatekeeping-20261106T144805-jay-flowers]
  In fix-pinact-gaze-pin, the checked task’s repo-wide criterion contradicted the rollback records; write the acceptance criterion to match the check actually run. [gatekeeping-20261106T144805-jay-flowers]
- In code review, a diff limited to JSON manifests (including the scaffold mirror), provenance testdata, CHANGELOG, docs, or Go/TypeScript source names no instruction file under the Linguist’s scope table. [instruction-quality-20261110T190804-jay-flowers]
  The Linguist skips instruction lint and clarity review and returns APPROVE with zero findings; the Guard assesses pin compliance and provenance, and the Scribe/Curator assesses docs prose. [instruction-quality-20261110T190804-jay-flowers]

### Security-Gate Delegation

- Constitution amendments and gate changes route through the constitution-check agent, not ad-hoc edits.
- A parent command delegating to a child agent that owns a security-relevant gate (council spec auto-fix consent)
  must not contradict the child's gate; the fix pattern moves the gate into the parent with the same three fixed
  options plus a session-resume guard invalidating stale consent. Trace every security gate in delegation chains.
- Moving MANDATORY GATE confirmation blocks, session-resume guards, or shell-injection-prevention temp-file procedures out of command files into an on-demand skill makes enforcement depend on that skill loading. [gate-integrity-20261102T033528-jay-flowers]
  A skipped load step, a missing skill file, or context compression that drops the reference can silently remove the human-confirmation gate; the compression failure is the very problem the session-resume guard is meant to prevent. [gate-integrity-20261102T033528-jay-flowers]
- Some shipped specs verify structural presence: `openspec/changes/harden-implement-gates` requires a CRITICAL RULE block within 5 lines of the `AskUserQuestion` instruction, which a 2-line skill reference cannot satisfy. [gate-integrity-20261102T033528-jay-flowers]
  Under Constitution Principle VI and determinism pack DE-003, prescribed gate output must be tool-rendered, as in `format_unleash_exit` and `format_unleash_demo`; a skill is at most interim documentation. [gate-integrity-20261102T033528-jay-flowers]
- Accept deduplication of gate or security-procedure text only if the extraction target is a tested tool or the control prose stays inline at the point of use, with an explicit acceptance criterion that the gate still enforces the same behavior and a structural-presence or seam test. [gate-integrity-20261102T033528-jay-flowers]
  A passing `make check` does not exercise prompt-level gate behavior. [gate-integrity-20261102T033528-jay-flowers]
- When extracted tools own only some mutations, scope the guardrail’s exclusivity claim to those steps or explicitly name the sanctioned channels outside the tools. [instruction-quality-20261112T183643-jay-flowers]
  In PR #1024, the `/uf.triage-issue` reminder correctly targeted steps 4.3/4.4, but Guardrail 8 still made a blanket claim that conflicted with fixed-enum label operations and sanitized issue searches. [instruction-quality-20261112T183643-jay-flowers]
- Trace the provenance of values supplied to a tool’s allowlist, skip flag, or force flag, and compare the call template against both nearby guard prose and the tool schema. [instruction-quality-20261207T034709-jay-flowers]
  In PR 1402, `/uf.review-pr` passed `automation_allowlist: [<prior_review.author.login>]` to `resolve_accepted_review_threads`; because the prior review was the current user’s own, the template classified that human as automation and made the RTH-FR-004 consent gate unreachable for the threads the step handled. [instruction-quality-20261207T034709-jay-flowers]
  Quote both sides of that contradiction and classify it IQ-10 HIGH even if a separate ownership check limits the impact. [instruction-quality-20261207T034709-jay-flowers]
- The shipped DE-split precedent for human-authorization gates is SYNTH-001..006 in `synthetic-compaction-continue-prompt-rec`: the write tool generates a UUID v4 `decision_id` and stamps `recorded_at`, using a strict Zod contract that rejects caller-supplied stamps. [determinism-20261116T071222-jay-flowers]
  The checkpoint validates the reference shape before reading any record, resolves the reference against the persisted append-only record and fails closed, and overwrites any same-name caller-supplied data key with the machinery stamp to prevent spoofed provenance. [determinism-20261116T071222-jay-flowers]
  The pure function `isEscalatedAdvisorySpecVerdict` maps APPROVE WITH ADVISORIES to an escalated relay hold rather than leaving that decision to agent judgment. [determinism-20261116T071222-jay-flowers]
  Instruction prose keeps only the recovery judgment: recognize `missing_human_decision`, `undeclared_step`, or `escalated_advisory_unrelayed`, stop, and obtain a real human decision; a Go contract test pins this wording in both canonical and scaffold-mirror copies. [determinism-20261116T071222-jay-flowers]
  In-session `record_human_decision` and the orchestrator-relay envelope persisted at delegation spawn time serialize through one shared append store so authorization cannot drift between plugins. [determinism-20261116T071222-jay-flowers]

## Gate Verification and Test Coverage

- Text markers prove presence, not integrity: bind review checks to provenance-bearing dispatch records and fail closed on unmapped branches instead of accepting unrelated artifacts. [governance-gates-20261102T150915-yvonne-devlin]
- When introducing strict branch-aware artifact lookup, audit every reader of repository artifacts, including keyword and coverage scanners, not just path-existence checks. [gate-command-20261102T165028-yvonne-devlin, governance-gates-20261102T165026-yvonne-devlin]
  In unbound-force PR #582, `checkCoverageStrategy` kept collecting every task and plan candidate, allowing a sibling change’s coverage language to satisfy the active change’s Constitution IV check. [gate-command-20261102T165028-yvonne-devlin]
  Search for remaining `filepath.Glob` calls over artifact bases and add a branch-mapped, multi-change regression test for each check so sibling artifacts cannot produce a false pass. [gate-command-20261102T165028-yvonne-devlin, governance-gates-20261102T165026-yvonne-devlin]
- Test a class-wide permission invariant against the whole class, not the file that motivated it, and build any new sibling from the hardened shape. [agent-permissions-20261108T185716-jay-flowers, agent-permissions-20261108T185722-jay-flowers, agent-permissions-20261108T185724-jay-flowers, agent-permissions-20261108T185726-jay-flowers]
  PR #959 hardened divisor-linguist.md but shipped divisor-determinism.md without terminal metacharacter denies because both guards read only the exemplar; widening the guard also exposed a wrapper-routing failure in divisor-determinism.md and missing denies in divisor-curator.md. [agent-permissions-20261108T185716-jay-flowers, agent-permissions-20261108T185722-jay-flowers, agent-permissions-20261108T185724-jay-flowers, agent-permissions-20261108T185726-jay-flowers]
  Follow `TestReviewerCapabilities_RepoLocalPersonasEnrolled`: glob `.opencode/agents/*.md`, parse each frontmatter, and check terminal deny placement in bash permission maps with allow/ask entries, excluding scalar permissions such as `bash: true`. [agent-permissions-20261108T185722-jay-flowers, agent-permissions-20261108T185724-jay-flowers, agent-permissions-20261108T185726-jay-flowers]
  Sweep for existing violations before widening the guard and budget fixes for newly covered personas and their byte-identical mirrors in the same change; `TestCanonicalSources_AreEmbedded` catches a canonical-only fix such as one to divisor-curator.md. [agent-permissions-20261108T185716-jay-flowers, agent-permissions-20261108T185722-jay-flowers, agent-permissions-20261108T185724-jay-flowers, agent-permissions-20261108T185728-jay-flowers]
- Review an agent’s bash permission frontmatter and body as one contract: if a narrowed allowlist no longer permits a command the body tells the agent to run, update that instruction or keep the command allowed, and document graceful degradation where denial is possible. [instruction-quality-20261106T175303-jay-flowers]
- Gates over executable blocks in instruction Markdown must recursively enumerate `.opencode/commands/`, `.opencode/agents/`, and `.opencode/skills/` and their byte-identical mirrors under `internal/scaffold/assets/opencode/`, since skills nest under their own directories. [instruction-gates-20261115T204703-jay-flowers]
  The #1011 heredoc guard in `internal/scaffold/command_contract_test.go` initially scanned only commands; issue #1047 extended it after review found 41 unscanned bash blocks in agents and skills. [instruction-gates-20261115T204703-jay-flowers]

## Documentation-Issue Gates

- unbound-force AGENTS.md has two bullets named “Documentation gate”: one assesses documentation impact (CHANGELOG/AGENTS/README updates), and the other requires filing a documentation issue in the current repo for user-facing changes before PR merge. [issue-triage-20261102T025707-jay-flowers]
  Retrospective Dewey learnings satisfy the impact-assessment gate only, not the filing gate. [issue-triage-20261102T025707-jay-flowers]
  For change #687 / PR #691, the CHANGELOG Fixed entry, `openspec/changes/fix-stale-base-ref` artifacts, and four Dewey learnings satisfied the assessment gate, while issue #690 remained open to track user-facing `docs/` updates for `resolve_base_ref` fallback behavior, review-council base-ref handling, and Key Files Changed removal. [issue-triage-20261102T025707-jay-flowers]
  When triaging documentation issues, do not close a tracker because learnings or a CHANGELOG entry shipped; those satisfy the assessment gate, not the documentation work the issue tracks. [issue-triage-20261102T025707-jay-flowers]
- User-facing changes in unbound-force/unbound-force must have two tracking issues before merge: one in the current repo under the AGENTS.md Documentation gate and one in unbound-force/website under the constitution’s Cross-Repo Documentation rule and the website repo’s own gate, which explicitly covers breaking changes to user-facing workflows. [documentation-gate-20261103T213122-jay-flowers, documentation-gate-20261105T170132-jay-flowers, documentation-gate-20261110T152112-jay-flowers, documentation-gates-20261110T212607-jay-flowers]
  Assess the CHANGELOG separately; it satisfies neither filing, and an issue pair for one bundled change does not cover another change in the same PR. [documentation-gates-20261110T212607-jay-flowers]
- For OpenSpec changes to user-facing tool contracts, name both repos in the documentation task in `tasks.md` and record the resulting fully qualified issue references in the checked task, or point to the PR-body section that lists them. [documentation-gate-20261105T170132-jay-flowers, documentation-gate-20261105T174845-jay-flowers, documentation-gate-20261110T152112-jay-flowers]
  The preflight task’s record of unbound-force/unbound-force#951 and unbound-force/website#373 was auditable; its checked-off sibling task with no references was not. [documentation-gate-20261105T174845-jay-flowers]
  A current-repo issue that leaves website guidance under “Remaining,” as unbound-force/unbound-force#1012 did for PR #1005, is evidence that the second issue is still missing, not a substitute for it. [documentation-gate-20261110T152112-jay-flowers]
- Verify claimed remediation in the issue tracker: run `gh issue view` on each reference in its recorded repo and confirm it exists, is OPEN, and has a matching title. [documentation-20261110T231529-jay-flowers]
  Check the repository’s docs-label convention too: PR #1004’s references, #1036 and unbound-force/website#406, were valid and satisfied the filing gate, but missing labels hid them from label-filtered duplicate searches. [documentation-20261110T231529-jay-flowers]
  When looking for potentially missing issues, search titles and bodies for the change name, spec ID, and new flag names instead of relying on labels alone, since the docs/documentation label namespace is not standardized. [documentation-gates-20261110T212607-jay-flowers]
- A dispatched Curator with explicit prohibitions on issue creation or external access must report blocking findings and propose curation actions, not file issues despite the agent definition’s filing mandate. [review-dispatch-20261025T200956-jay-flowers]
  Without tracker access, triangulate fully qualified CHANGELOG references, checked documentation tasks, and learning files in the diff; verify inherited content asks against the working tree, cite a learning that records an orphaned ask as evidence of the gap rather than closure, and delegate read-only tracker verification to the consolidating parent. [review-dispatch-20261025T200956-jay-flowers]
- The documentation-issue deadline is before merge, not before review approval: the user can waive a missing-issue review finding through the parent’s curation question without changing the merge deadline. [quick-fix-push-state-catch-to-zero-20261025T195221-jay-flowers]
  Only the parent may propose filing with explicit human approval, and the redispatch’s `existing_reviews` should record the waived finding’s severity, description, and justification so the Curator does not reopen the same review finding. [quick-fix-push-state-catch-to-zero-20261025T195221-jay-flowers]

## History

- Oct 14 — multi-layer codification ground rules from determinism-codification (per-layer RFC 2119 pinning,
  identical MUST wording, restatement-as-mechanism verified live: the new pack appears in Divisor review prompts with
  zero plugin changes; make plugin-test, 572 tests, no golden-fixture breaks); same day, the delegation-chain
  contradiction (parent "auto-fix them" vs council human confirmation) was fixed in unleash-direct-review-dispatch.
- Oct 16 — timeout ask resolved: per_run_timeout_seconds 600→1200 (PR #745, design decision D11) so a council
  could complete on a large diff; in-session authorization plus the artifact trail resolved the council's HIGH
  finding, and the residual ask — a single on-PR ratification comment — became the durable-closure pattern.
- Oct 19 — the @opencode-ai/plugin 1.4.10→1.19.0 pin-bump case: 02:24 spec-branch hygiene flags the undeclared bump
  as a gatekeeping and commit-scope violation; 11:10 the dual mandate is discovered (test constants AND the SC-FR-003
  spec MUST with rollback lock SHA), requiring MODIFIED-delta reconciliation; 15:35 the post-override posture is
  codified (four verifications, MEDIUM, human as final authority); 16:11 the maintainer records REQUEST CHANGES as
  TERMINAL verdict for spec and code review and proceeds.
- Oct 20 — GitHub Actions pin hygiene: actions/upload-artifact v4.6.2→v7.0.2 rode fix-review-dispatch-recovery (PR
  #776) with no in-change authorization; established that process conditions, not pin format, are the gate.
- Oct 22 — coverage-floor strengthening exemplar: ts-plugin-coverage-gate raises the plugin statements floor 90→94
  (issue #780), establishing strengthening-via-governance-change as noted-not-flagged and headroom-based floor
  methodology.
