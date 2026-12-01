---
tier: draft
compiled_at: 2026-10-25T16:30:53Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - command-authoring-20261015T020325-jay-flowers
  - command-authoring-20261015T020327-jay-flowers
  - command-contracts-20261015T150710-jay-flowers
  - determinism-20261015T150715-jay-flowers
  - deterministic-execution-20261015T150717-jay-flowers
  - determinism-20261016T152653-jay-flowers
  - determinism-20261016T202416-jay-flowers
  - determinism-20261017T145239-jay-flowers
  - determinism-20261017T181139-jay-flowers
  - command-prose-20261017T234704-jay-flowers
  - determinism-20261019T125101-jay-flowers
  - determinism-20261019T153505-jay-flowers
  - determinism-20261019T171724-jay-flowers
  - determinism-20261020T172445-jay-flowers
  - command-authoring-20261020T195908-jay-flowers
  - determinism-20261022T200538-jay-flowers
  - command-prose-20261022T224952-jay-flowers
  - command-prose-20261022T225021-jay-flowers
  - determinism-20261023T001732-jay-flowers
  - command-templates-20261023T155952-jay-flowers
  - command-design-20261023T162159-jay-flowers
  - determinism-20261023T204408-jay-flowers
  - determinism-20261023T204412-jay-flowers
  - command-design-20261023T211834-jay-flowers
  - command-prose-20261024T160644-jay-flowers
  - delegation-contracts-20261103T164615-jay-flowers
  - determinism-20261026T153203-jay-flowers
  - determinism-20261028T202241-jay-flowers
  - determinism-20261029T002846-jay-flowers
  - determinism-20261029T133158-jay-flowers
  - determinism-20261029T134605-jay-flowers
  - determinism-20261029T172409-jay-flowers
  - determinism-20261030T212232-jay-flowers
  - determinism-20261101T225411-jay-flowers
  - determinism-20261101T225413-jay-flowers
  - determinism-20261102T025753-jay-flowers
  - determinism-20261102T031652-jay-flowers
  - determinism-20261102T031657-jay-flowers
  - determinism-20261102T033521-jay-flowers
  - determinism-20261103T210017-jay-flowers
  - determinism-20261104T153529-jay-flowers
  - determinism-20261104T153533-jay-flowers
  - determinism-20261104T153536-jay-flowers
  - determinism-20261104T153538-jay-flowers
  - forward-aggregate-correlation-id-20261030T211521-jay-flowers
  - governance-drift-20261102T000211-jay-flowers
  - intent-drift-20261017T124835-jay-flowers
  - issue-triage-20261101T225409-jay-flowers-2
  - issue-triage-20261102T013210-jay-flowers
  - issue-triage-20261102T013220-jay-flowers
  - issue-triage-20261102T025757-jay-flowers
  - issue-triage-20261102T031533-jay-flowers
  - issue-triage-20261102T031610-jay-flowers
  - issue-triage-20261102T031646-jay-flowers
  - issue-triage-20261102T033528-jay-flowers
  - issue-triage-20261102T033531-jay-flowers
  - issue-triage-20261102T033537-jay-flowers
  - issue-triage-20261102T033539-jay-flowers
  - workflow-state-management-20261025T125927-jay-flowers
  - workflow-state-management-20261025T185042-jay-flowers
topic: determinism
---

# Determinism

## Current State (October 2026)

### The classification rule

- The Determinism gate is an AGENTS.md behavioral rule: agents MUST classify work as
deterministic or judgment-based BEFORE writing. Deterministic work (build/test/lint
commands, transformations, verification) MUST run via the exact command or script;
violations are CRITICAL.
- Classification follows the nature of the work, never routing metadata. Twice-test:
work is deterministic when a fixed repo procedure (skill or script) performs it
end-to-end; tier and route names never decide. Documentation authorship and code fixing
are judgment work (twice-test fails) — "deterministic docs" labels force misleading
skill directives or vacuous skill_absent_reason entries (DE-008).
- DE-001 boundary: parsing, existence checks, git choreography, output template
rendering, enumeration loops are mechanical; decisions, evaluation, human interaction
stay in prose. DE-005: a judgment-free fixed tool-call sequence is itself mechanical
and MUST collapse into one intent-level tool.

### Mechanical-prose extraction and DE-001 concessions

- The determinism pack (v1.3.0) carries DE-001..DE-008 — MUST rules (DE-001, DE-003,
DE-005, DE-007, DE-008) are CRITICAL findings, SHOULD rules (DE-002, DE-004, DE-006)
guidance — governing new and modified instruction; existing prose migrates
opportunistically, never retroactively.
- Concessions are counted per procedure: docs-first changes engage DE-001 for every NEW
procedural instruction; extraction or validation as command prose is an interim guard,
not the mechanism of record, counted separately in Constitution Alignment with the
removal issue bound to eliminating the prose itself (fix-triage-issue-dispatch-docs
shipped an uncounted FR-003 concession).
- New prose in MUST-rule domains compounds debt invisibly: a new workflow tier mirroring
adjacent display prose is still new instruction, so opportunistic migration never fires
— route new prescribed output through formatter tools or record the deferral.
- Producer steps belong in the tool layer: fetch_pr_review_context fetches PR diffs via
injection-safe Bun.spawn, persists with unlink-then-O_EXCL and 0o600/0o700 permissions,
and returns diff_path/diff_bytes with structured error codes; the 2 MiB limit fails as
prompt_size_exceeded. Shell choreography as command prose is a CRITICAL DE-001/DE-005
violation with weaker safety — a raw `>` redirect truncates the target before gh
failure is detected, leaving a zero-byte file a missing-only resume check passes — and
gap-fixing bash blocks are CRITICAL even inside grandfathered commands; only policy
(path immutability, report-and-STOP) stays prose per DE-006.
- Prose bans and residual prose need explicit enforcement: copy-parity and tool tests
pass even when both copies contain forbidden prose (only negative command-text clauses
catch it), and surviving prose is fragile — verdicts need branches in every consuming
step, count qualifiers ("exactly once") need per-attempt scoping in re-run loops, and
cross-step delegated MUSTs need durable checkpoint anchors or die on session resume.

### One grammar per textual marker

- CLARIFICATION_MARKER_PATTERN (uf-workflow/index.ts:2930) is the single shared grammar,
matching all three forms — colon, bare-with-text, completely bare; AGENTS.md codifies
it. Pluralized or unterminated marker-like text is ignored by design; well-formed
markers extract as questions even in documentation, so prose avoids literal marker
syntax.
- Divergent grammars create silent bypass: a detector broader than its extractor leaves
a bare marker blocking resume forever while extraction returns zero items ("No
clarification needed"). Fail-safe detection must pair with a visible resolution path —
every blocked item must trace to a surface that displays it. Divergence can originate
in the spec delta (one marker referenced at different precisions, PR #745); spec review
unifies or scopes bare forms.
- Single-sourcing is an executable gate: a source-reading test (vi.importActual around
a node:fs mock) asserts the duplicate constant absent, the escaped grammar literal
exactly once, and the shared constant exactly once (unleash-clarify.test.ts).

### Command-layer drift tests

- Prose→tool migrations move the regression contract from instruction templates to tool
invocations, but drift tests pin only what they assert (PR #745: the unpinned
write_unleash_summary invocation could be deleted with the suite green). Pin per
consuming step: invocation presence within the step's span, the named parameters
defining the input contract, absence of the superseded tool name, and removed-ceremony
counts (strings.Count(command, "CHECKPOINT: Call") == 2).
- Scaffold mirrors are byte-identical and drift-enforced, so one command-text assertion
covers canonical and embedded copies (identical git blob hashes prove byte-identity).
Deltas governing multiple embeddings must verify every new MUST/MUST NOT in all copies
— recurring failures are carry-over contradictions and mechanisms wired into one
embedding only. Parents restating a child's gate verbatim back it with structural pin
tests on shared fragments in both canonical assets (TestSpecReviewPerFindingGateContracts).
- Prose-adding remediation re-runs every measurement it invalidates, updating citing
artifacts in the same commit (PR #753: stale "+5 lines / one sentence" records after a
+9-line hunk); prose-standard pilots require requirement-by-requirement conformance
matrices — rg scans verify token rules but miss structural ones.

### Tool-contract split

- Graduating a prose rule into a tool contract splits validation: the input schema owns
structural cross-field rules (mutual exclusion, conditional presence) failing as
generic INVALID_INPUT; execute() owns greppable failure codes with remediation text
(SKILL_REFERENCE_REQUIRED, SKILL_NOT_FOUND). References resolve to canonical form
before audit trails persist (resolved value, never raw input), and child spawns gate
behind all validation — a rejected call costs one round-trip and zero child sessions
(delegation-skill-enforcement D2/D3/D5; DE-008 fail-closed).
- Same-named inputs differ across tools: plan_review_dispatch takes changed_files as
{path, additions, deletions} objects; dispatch_review_runs takes a pre-formatted string
plus required diff_path. Templates verify each input against that tool's zod schema
(issue #763: first-call validation failures from a carried-forward description);
instructed tool calls are checked against plugin source, never session-surfaced schemas.

## History

- Oct 15: the deterministic-instruction migration diverged on consumption notation —
increment 1 (uf.finale §3) rendered the output shape inline with arrow form; increment
2 (uf.address-feedback Phase 4.2) named the consumed field in prose. Review proposed
standardizing the arrow template. The ruling fixed shape, not form: DE-002 requires
only one or two output-shape examples near decision points [SHOULD], mandating no
notation; arrow notation remains a uf.finale-family convention (9 sites), while
uf.unleash and uf.review-council use fenced-block forms.
- Oct 16-19: marker grammar convergence. A round-2 council (run 16a15ccc) found the
resume probe prefix-matching "[NEEDS CLARIFICATION" while the extractor required the
colon form; PR #745 traced the divergence to the spec delta itself. PR #753
(clarification-marker-superset) landed the fix: one CLARIFICATION_MARKER_PATTERN
extracting all three forms, the extractor broadened so fail-safety stays paired with
visibility. AGENTS.md codified the shared grammar; the single-sourcing test shipped Oct 19.
- Oct 16: producer tools landed (issue #716, commit 2531531) — fetch_pr_review_context
and capture_review_diff in review-dispatch/index.ts (6045+, registered 6484-6485),
with golden tests. By Oct 23, reviews treated them as the compliant precedent: extend
the tool (e.g. a persistent per-PR destination option under validateDiffPath's
project-root allowlist) rather than prescribe shell choreography as prose, closing the
producer gap that address-feedback-diff-path-input had left.

## command-prose-20261024T160644-jay-flowers

When a shared procedure block in command prose carries an exclusion clause, every call site's entry condition must encode the matching filter or the exclusion is unenforceable at that site. In /uf.unleash PR #815, "Pre-existing and environmental failures never enter the loop" is satisfiable at the phase checkpoint (verdict "failed" structurally implies a change-caused failure via the existing verdict rule) and at Step 6 (branch-caused filter stated at the gate), but the quick-tier pre-flight gate routes on "any check fails" with no classification step and no inventory in its checkpoint, so the exclusion cannot be applied there as written.

## delegation-contracts-20261103T164615-jay-flowers

Composition-site completeness for unstated-constraint fixes: when a fix documents a tool-enforced constraint (e.g., a 512-char maxLength that models violate) at the prose sites where agents compose the field, grep the command file for every occurrence of the field name and annotate each site — including templates for sibling tools that "enforce the same parameter contract" by reference, since they carry the identical limit and the identical failure mode. A CHANGELOG note that a template is "unchanged" documents that decision and keeps the sibling sites discoverable at review time.

## determinism-20261026T153203-jay-flowers

When a command-rewrite spec adds mechanical verification prose — paused-exit heading recognition, [BLOCKED: <variant>] annotation, disk-handoff artifact existence checks, gh pr view --json body containment checks with gh pr edit append — while declaring runtime/plugin code changes a Non-Goal, the increment-scoped Principle VI (determinism) trade-off must be documented explicitly. Claiming "no new procedural prose is added where an executable tool path exists" while the spec itself adds prose the plugin could render violates the constitution's conflict-resolution rule (trade-offs that weaken a principle must be acknowledged, not implicit). Correct pattern: state the trade-off in the Principle VI assessment and design, and record extraction of the prose into plugin tooling as a named follow-up change — or widen the current change's scope to include the tooling work.

## determinism-20261028T202241-jay-flowers

A documented DE-001 deferral in a command port scales with the scaffold: when the deferred mechanical prose (argument validation, remote-URL matching, gh existence checks) ships as a tool-owned asset under internal/scaffold/assets/, it deploys to every uf init repo, so a revisit condition written only in design.md prose ('extraction is revisited when a second command needs the same seam') has no owner and no trigger surface. Extend the established correct pattern (learning/determinism-20261026T153203: record extraction as a named follow-up change) with the fleet dimension: for scaffolded command assets, the extraction follow-up must be a tracked issue, and the proposal's Principle VI Constitution Alignment should count each prose-procedure concession explicitly rather than reading as an unqualified PASS. Verified on port-uf-rebase-pr: fetch/rebase/abort/push are delegated to plugin tools, but validation/matching/gh-checks remain prose with only an unowned revisit condition guarding the debt.

## determinism-20261029T002846-jay-flowers

From uf-fix-ci spec review (2026-10-28): new /uf.* command specs cannot satisfy the determinism gate (DE-001/DE-005) by routing only git ops and CI polling through plugin tools. The gh-driven choreography — prereq existence checks, PR state fetch/parse, eligibility matrices, fork-aware remote resolution, per-check log enumeration — is exactly the 'mechanical procedural prose' the pack forbids adding where tools are feasible. Feasible tools exist and are frequently unconsidered: fetch_pr_review_context (extendable with state/mergeable/mergeStateStatus/headRepository/baseRepository), uf_finale_base_state + resolve_base_ref (fork-aware remote resolution), uf_finale_ci_poll (CI polling). Proposal Principle VI PASS rationales claiming 'mechanical steps execute through existing tools' must be checked against the full step inventory, not just the git-op subset. Counter-example worth emulating: every repo-factual claim in uf-fix-ci's artifacts verified exactly (scaffold_test.go:1855 'OpenCode commands (11)' comment, loadCommandCopies at command_contract_test.go:377, dispatch-contract test names at :254/:290/:329, openspec/specs baseline {ci, graphthulhu-distribution, review-council}, CHANGELOG '(Spec: ...)/(Docs: ...)' footer format, docs tables at usage.md:255 and architecture.md:529, uf.address-feedback §4.3 council-gate precedent, tasks.md [P] preamble matching the repo-wide template).

## determinism-20261029T133158-jay-flowers

Feedback adjudication for adjudicated determinism deviations: classify DATA-DRIVEN when the ask maps to a normative declaration the change's enforcement surface omits. Procedure: diff the spec's pinned invocation strings against the contract test's clause inventory — if the spec normatively declares "the pinned invocation" but the test clause pins only choreography fragments, the mitigation claim is only partially real. Anchor the policy half of the ask (e.g., a blocking dependency on the retirement issue) in proposal Dependencies rather than leaving it in review-thread text, which is invisible to proposal-time constitution checks. An adjudicated deviation's interim mitigation is only as strong as the test clauses that pin it; near-term retirement (issue #861-style) raises rather than lowers the pinning urgency, because the retirement rewires exactly the lines the pins would guard while keeping all tests green.

## determinism-20261029T134605-jay-flowers

When a spec invariant defines a constant by reference to another module's value (e.g., RD-FR-028's derived timeout "MUST NOT exceed 1_800_000 milliseconds (the existing TimeoutSchema/validateTimeout bound)"), the depending module needs an executable equality pin expressed as a behavioral drift test: import the referenced schema in the test file only, and assert safeParse(constant).success === true and safeParse(constant + 1).success === false. Test-only imports preserve the production module's purity (no zod dependency leaks into pure derivation modules), and co-locating the pin in the depending module's test file keeps the invariant visible at the seam where it can drift. Transitive pins in other test files (via input schemas that .max() the constant) verify the plugin input surface, not the referenced bound itself — the referenced schema's literal can still drift undetected.

## determinism-20261029T172409-jay-flowers

OpenSpec changes that migrate mechanical prose to deterministic tools MUST include a DE-007 seam-verification task in tasks.md naming the three layers — registration surface, documented output shape, and write-to-read round-trips. Three consecutive changes (unleash-pipeline-hardening 3.4, delegation-skill-enforcement 4.2, spawn-subtask-classification-params 3.3) established the convention; extend-fetch-pr-review-context regressed by covering the substance across per-tool test tasks while omitting the named task. The named task is the mechanically confirmable audit trail — distributed substance does not satisfy DE-007's authoring-time limb. When authoring tasks.md for a prose-to-tool migration, copy the spawn-subtask-classification-params 3.3 phrasing verbatim and adapt the layer pointers.

## determinism-20261030T212232-jay-flowers

Determinism adjudication for guidance prose (Constitution Principle VI / DE-001): command text that routes agents to an existing executable tool satisfies the mandate when it states constraints (prohibitions, fallback paths) over judgment work like research direction — e.g., the sibling-references paragraph points at acquire_sibling_evidence, which internally performs the config discovery, verification, and pinning. It violates DE-001 when it re-implements a fixed procedure (existence check plus deterministic branch plus enumeration) that a single tool invocation already encapsulates. Test: if the surrounding work is judgment (what to research, what is relevant), the prose is a constraint layer; if the prose itself is the procedure with the same output every time, extract it to the tool.

## determinism-20261101T225411-jay-flowers

The rewritten /uf.run-pipeline-plan command (update-run-pipeline-plan change, PR #839) deliberately retains four orchestrator-side mechanical steps as command prose — paused-exit heading recognition, the [BLOCKED: <variant>] todowrite annotation, the disk-handoff verification loop, and the closes-linkage gh pr view / gh pr edit backstop — as a documented DE-001 trade-off recorded in the change proposal's Principle VI section under the determinism pack's Conflict Resolution rule. Issue #842 tracks their extraction into tested uf-workflow plugin tools. Reviewers who encounter mechanical prose in this command should cite #842 as the tracked deferral instead of filing a new determinism violation. Implementation note: the paused-exit variant-to-re-run-class mapping (mid-pipeline vs tier-routing variants) is deterministic routing that belongs inside the recognition tool per DE-006, not re-derived by the orchestrator.

## determinism-20261101T225413-jay-flowers

A follow-up issue that binds a documented determinism concession to actionable work (per learning determinism-20261026T153203 and the compiled determinism knowledge: "the removal issue bound to eliminating the prose itself") is triage-validatable with three checks: (1) every enumerated checkbox is genuinely mechanical under DE-001 (parsing, existence checks, git choreography, output template rendering) rather than judgment; (2) the named target executable surface exists in the repository (for issue #842: the registered uf-workflow plugin plus the .opencode TypeScript test suite with its 94% coverage floor); (3) provenance is complete — originating change, PR, and governing pack rule all cited. Issue #842 — extracting /uf.run-pipeline-plan's paused-exit recognition, [BLOCKED:] annotation, disk-handoff verification, and Closes-linkage backstop — is the shipped example, closing the loop that the 2026-10-26 learning prescribed after PR #839 documented the Non-Goal trade-off.

## determinism-20261102T025753-jay-flowers

In unbound-force/unbound-force, deterministic file-path classification (path regexes → categories including security/cli-ux/documentation/ci-cd/dependencies, plus security_sensitive, user_facing, and tier derivation) already exists as the change-profile computation inside .opencode/plugins/review-dispatch/index.ts. New classification consumers (e.g., issue #673's proposed classify_paths tool) MUST NOT re-implement the patterns — two classifier implementations drift. The correct shape: extract the existing classifier to .opencode/lib/ as a shared pure function (precedent: classifyBranch, matchTaskLine, sanitizeSlug), then expose a thin wrapper over it or fold it into whichever tool needs it.

## determinism-20261102T031652-jay-flowers

When triaging or reviewing proposals to extract deterministic lookup tables from command prose into tools, check the consuming boundary before endorsing a standalone agent-callable lookup tool. The determinism pack (DE-005/DE-006, codified from the Router Pattern per #758/#716) names verdict mapping and severity sorting as lookup-table branching that is mechanical orchestration: it must execute inside intent-level tools as constants or pure functions, and a standalone lookup the agent calls and then acts on re-introduces the orchestration hop the Router Pattern removes. A standalone lookup tool is justified only when a consumer survives outside the consuming tool's path; shared mapping constants belong in .opencode/lib/ as a single source of truth alongside existing projections (e.g., consolidate_dispatch's canonicalDecision) rather than as a second table. Case: unbound-force #671 (standalone map_verdict) vs the re-scoped #664 (post_github_review internal constant).

## determinism-20261102T031657-jay-flowers

Standalone lookup-tool proposals that serve a single deterministic consumer conflict with the Router Pattern (determinism pack DE-005): a judgment-free call-then-use sequence — call the lookup tool, read its structured result, pass it to the next call — is mechanical orchestration that MUST collapse into the consuming tool, with the lookup living inside as a constant or pure function (DE-006 names verdict mapping explicitly as such a routing decision). Triage disposition for these issues: keep the extraction issue open only if a consumer for the lookup survives outside the collapsed path; if it proceeds, require the mapping constants to live in the shared library (e.g., .opencode/lib/) alongside existing projections (such as consolidate_dispatch's canonicalDecision) so a single source of truth is maintained instead of a second divergent table. Observed triaging unbound-force/unbound-force#671 (map_verdict) against #664 (post_github_review internal constant).

## determinism-20261102T033521-jay-flowers

Triage/planning discriminator for unbound-force deduplication issues (evidence: issue #664, verified 2026-11-01): when mechanical procedural prose is shared across command files (CODEOWNERS 3-path probe, review-state fetch, verdict→event mapping, mktemp + gh api --input posting in uf.review-council.md and uf.review-pr.md), the correct resolution is an intent-level plugin tool (Router Pattern), not a skill. A skill keeps the LLM orchestrating a fixed judgment-free sequence — the exact pattern determinism.md DE-005 removes; a tool collapses it, with judgment products (composed review body, inline comments, human gate decisions) as validated parameters and fixed routing (verdict mapping, inline-comment top-15 sorting) as internal constants per DE-006. Fold standalone lookup sub-tools (e.g., #671's map_verdict) into the absorbing tool as internal constants — a standalone lookup tool re-introduces agent-chained calls. Strengthen human gates structurally by making them required parameters (gate_confirmed) so sessions resumed after context compression must re-supply them. Enforce no-behavioral-change with plugin tests (make plugin-test, DE-007 seam verification: registration surface, documented output shape, round-trips), never prose assertions. Gotcha: line-number citations in older issues drift as command files evolve — re-verify duplication with grep at triage time.

## determinism-20261103T210017-jay-flowers

DE-004 line-delta claims go silently stale when a review-fix commit amends instruction text after the counts were recorded. In PR #944 (preflight-declared-output), the skill-size claim "589 -> 598 lines (+9)" appears identically in proposal.md, tasks.md, and CHANGELOG.md, but the final diff nets +10 (+15/-5): the base skill file is 589 lines on main and the head file is 599, so the recorded before/after pair is arithmetically inconsistent with the diff under any counting method (598 - 589 = 9 ≠ 10). The error propagates because each artifact copies the prediction without re-measuring; re-run the line count after the final fix commit and update every copy.

## determinism-20261104T153529-jay-flowers

DE-001 extraction feasibility boundary (PR 949 lesson storage): when a mechanical enumeration loop's terminal calls target a tool on a separate MCP server (dewey_store_learning on the Dewey server), the consuming plugin cannot execute the loop, and the AGENTS.md determinism gate's 'where an executable tool is feasible' qualifier governs — the residual agent-executed loop is an accepted state, not a gate violation. The retirement path is an intent-level batch-store tool on the tool-owning server that takes the proposal array as a validated parameter (one call replacing N), not a partial extraction on the consumer side. Interim resilience must still be prescribed in prose; PR 949's rewritten lesson-storage sections are the precedent: Dewey unavailable -> informational skip with verdict unchanged, artifact read error -> fail closed, empty proposals section -> none submitted, legacy plugin with preview-only proposals -> stranded report, and never store lessons from capped previews or no-provenance retrievals.

## determinism-20261104T153533-jay-flowers

DE-001/DE-005 extraction assessment when a prescribed loop crosses a tool-server boundary: if the loop must call an MCP-server tool (e.g. dewey_store_learning on the Dewey server) that the plugin layer cannot invoke, extraction is infeasible in-repo and the residual is properly classified LOW with a documented retirement path (a future batch-store tool on the owning server), not escalated. Three tests decide the address-feedback disposition for such an item: (1) the AGENTS.md determinism gate binds mechanical procedural prose only 'where an executable tool is feasible' — the feasibility qualifier governs; (2) per learning determinism-20261101T225413, an extraction follow-up is actionable only when the target executable surface exists in the repository — a cross-repo target makes the item AUTHOR-DECIDES, since there is no in-scope branch change to apply and ACCEPT is inapplicable; (3) when the loop implements a spec MUST (PR 949's RD-FR-056 artifact-sourced consumer contract), removing or vagueifying the prescription would contradict the spec — retirement requires a spec amendment alongside the new tool. The correct in-scope action is documenting the accepted residual and retirement path in the feedback reply; keep the exact prescribed prose in the meantime, because deterministic instruction beats vague intent for drift control. Shipped example: PR 949's Lesson storage rewrite, which tool-extracted the read side (read_dispatch_artifact paging) and left only the MCP-boundary store step as prose.

## determinism-20261104T153536-jay-flowers

DE-001 residuals over MCP-bound tools are governed by the AGENTS.md determinism gate's "where an executable tool is feasible" qualifier. When command prose must orchestrate per-item calls to an MCP-server tool — dewey_store_learning once per lesson proposal across the five lesson-storing commands (uf.review-pr, uf.review-council, uf.triage-issue, uf.address-feedback, uf.unleash Steps 4 and 6) — the review-dispatch plugin cannot collapse the loop into an executable tool, so the prose loop is a legitimately accepted residual, not a DE-001 violation (verified on PR 949 feedback item 12: the architect reviewer rated it LOW, stated extraction is infeasible while Dewey owns the storage tool, and named retirement via a future batch-store tool on the Dewey side). The retirement pattern is an intent-level batch tool on the tool-owning MCP-server side, and feedback-time acceptance should be paired with a durable tracking artifact — the change's documentation-gate issue or a cross-repo follow-up on the tool-owning repository — because the originating issue closes with the fixing PR and the review thread becomes the only remaining record of the retirement path.

## determinism-20261104T153538-jay-flowers

DE-001/DE-005 residuals with infeasible extraction resolve to documented deferral, not prose rewording. The uf.review-* lesson-storage sections prescribe a per-entry dewey_store_learning loop that the determinism pack classifies as mechanical instruction, but extraction is infeasible: the store tool lives on the Dewey MCP server, which the review-dispatch plugin cannot invoke, so the AGENTS.md Determinism gate's 'where an executable tool is feasible' qualifier permits the prose. When a spec requirement (RD-FR-056) prescribes the loop as a MUST, rewording the command prose creates spec-command drift across five commands plus scaffold mirrors with zero determinism gain. The proportionate address-feedback resolution is documenting the accepted residual and its retirement path (a future batch-store tool on the tool-owning Dewey side) in the change record or the review reply — the residual should appear in the change's constitution-alignment record, not only in the review thread.

## forward-aggregate-correlation-id-20261030T211521-jay-flowers

Applying the forward-aggregate-correlation-id prose pattern (RD-CF-001) to uf.triage-issue.md: tasks.md labels the dispatch "Section 2.2" and the retrieval "Section 2.3", but in the actual file BOTH the dispatch_review_runs call and the no-provenance consolidate_dispatch retrieval live in Section 2.3 ("Dispatch Review Runs"), with finalization in Section 4.6 — the parenthetical call-site identification in the task text (tool-call names) is the authoritative locator, not the section numbers. Pattern-fidelity check that works well: extract the transient/permanent failure-mode bullets from the edited command and the uf.review-pr.md reference with awk and diff them — the D5 reclassification bullets should be byte-identical across commands. Verification shortcut for command-prose edits: replicate command_contract_test.go's normalizeCommandText (lowercase + whitespace-join) in a python one-liner to confirm asserted phrases survive, then run only the targeted Go test functions rather than full suites when later tasks own test refreshes.

## governance-drift-20261102T000211-jay-flowers

Fixing a hardcoded set enumeration in an instruction template requires sweeping the entire file for count-derived references, not just the cited lines. Verified during #824 triage: unbound-force's constitution-check agent (.opencode/agents/constitution-check.md) hardcodes the org-principle count in four places — the procedure loop (line 43 "For each of the four org principles (I, II, III, IV)"), the output-template repeat marker (line 95), the report summary field (line 99 "count, always 4"), and the ALIGNED decision criteria (line 108 "All four findings"). Patching only the two cited lines would leave the report template and verdict logic computing over a stale cardinality, so a governance verdict can return ALIGNED while silently omitting active principles (V Security by Default and VI Deterministic Execution at constitution v1.4.0). Prefer deriving the enumeration from the canonical document at run time ("for each principle in the org constitution's Core Principles section") per determinism pack DE-001, rather than replacing one stale count with the next.

## intent-drift-20261017T124835-jay-flowers

When a change redefines which signal is authoritative (e.g., checkpoint state → dispatch artifacts in /uf.unleash resumability), sweep every prose surface that states the old authority model — preambles, guard blocks, and mirrored scaffold copies — not just the step that implements the new model. In PR #745, Step 2 was rewritten to the artifact-first resumability model, but the SESSION-RESUME GUARD preamble at the top of the same file still declared "Only checkpoint state is authoritative for resumability", misdirecting the first decision every resumed session makes. Authority statements live in more places than the code that implements them; a grep for the old model's vocabulary (e.g., "checkpoint state is authoritative") across canonical and mirrored copies catches them cheaply at review time.

## issue-triage-20261101T225409-jay-flowers-2

Unbound Force triage pattern for determinism trade-offs: when a merged change keeps mechanical steps as command prose under a documented Non-Goal, the follow-up tracking issue must enumerate each deferred step as a checkbox, cite the governing rule by identifier (determinism.md DE-001), and name the target plugin and test suite — this satisfies the zero-waste rule's requirement that documented trade-offs map to actionable work and gives triage a verifiable citation instead of prompt archaeology. Security corollary from the Adversary domain: the deferred steps typically named in such issues (parsing delegation return text, git status checks, gh pr view/edit choreography) are dual liabilities — DE-001 violations AND unvalidated-input/resilience risks — because prose-instructed parsing drifts after context compression and carries no schema validation or fail-closed error handling; tool extraction remediates both at once. Exemplar: issue #842 tracking PR #839's update-run-pipeline-plan deferral (four extractions into the uf-workflow plugin's TypeScript test suite).

## issue-triage-20261102T013210-jay-flowers

Router Pattern (intent-level tool) collapse proposals can be triaged objectively against determinism DE-005/DE-006 rather than as subjective refactoring taste: the disqualifying question is whether any judgment sits between the chained tool calls, and that judgment-free test is mechanically checkable against the command prose. The well-formed proposal shape (issue #757, unbound-force): verify platform constraints up front (plugin SDK exposes no client tool invocation; the child-session executor is directory-scoped; a per-run timeout ceiling bounds tool granularity) and let the constraints gate phase boundaries — an immediately feasible phase absorbs the deterministic decision tail, a spike precedes the uncertain seam before commitment, and a conditional cross-repo phase is deferred until proven necessary — while explicitly enumerating the genuine judgment that stays with the LLM per DE-006.

## issue-triage-20261102T013220-jay-flowers

Triage of Router Pattern (intent-level tool collapse) proposals maps directly onto the determinism pack's rule ladder: DE-005 mandates collapsing judgment-free tool sequences into single intent-level tools; DE-006 requires the proposal to state its judgment boundary (what stays with the LLM); DE-007 requires the implementing tasks.md to carry seam-verification tasks naming the three layers (registration surface with input-schema parity, documented output shape, write→read round-trips) — codified from issue #765 after the #716 migration stream broke at its seams in live use (#732: the @opencode-ai/plugin tool() helper silently ignores non-zod args shapes); and DE-004 operationalizes qualitative size claims like "materially fewer steps" as measurable line/token deltas. Hallmarks of a well-formed collapse proposal: constraints verified against the platform (SDK client exposes no tool-invocation method; per-run timeout ceiling bounds tool granularity), phased decomposition with per-phase spec tiers (OpenSpec opsx/<name> per phase), and acceptance criteria whose done-state requires only the feasible phase to ship plus a documented spike for the gated phase.

## issue-triage-20261102T025757-jay-flowers

When triaging determinism/tool-extraction issues, verify whether the proposed deterministic logic already exists in an adjacent tool before accepting a re-implementation plan. In unbound-force, the review-dispatch plugin already computes path→category change profiles (7 categories plus security_sensitive, user_facing, and tier derivation) for plan_review_dispatch/dispatch_review_runs; issue #673's classify_paths tool is therefore valid only as an extraction of that classifier to .opencode/lib/ as a shared pure function (classifyBranch/matchTaskLine/sanitizeSlug precedent) with at most a thin wrapper — re-implementing the patterns in uf-workflow would create two classifiers over the same taxonomy, and when they drift, dispatch plan tiers (reviewer selection, model tiering) and command-level review focus silently disagree.

## issue-triage-20261102T031533-jay-flowers

Determinism-extraction issues (Constitution Principle VI / DE-001) that propose a new discovery or listing tool should be consumer-audited before implementation, because an existing tool may already cover the load path. unbound-force issue #670 originally proposed both list_convention_packs and detect_resume_point; after detect_resume_point shipped in #745 as uf_unleash_detect_resume, the owner's status comment narrowed the remaining scope to the command-level pack-loading ladders in uf.review-council.md and uf.review-pr.md and flagged that build_review_prompts already reads .opencode/uf/packs/ from disk when assembling reviewer prompts — so the issue may close without a new tool. Lesson: when triaging or implementing a prose-to-tool extraction, first enumerate the live consumers of the procedural prose and account for existing tool coverage of the same load path; extraction is warranted only where a consumer remains after that audit.

## issue-triage-20261102T031610-jay-flowers

Tool-extraction issues may overclaim "100% deterministic" for procedures whose current command prose embeds mandatory human confirmation gates. In unbound-force/unbound-force#669 (ensure_labels tool for uf.triage-issue.md), the cited label procedure carries Path A/Path B question-tool gates with fail-closed presentation (FR-006/FR-012), a supplementary duplicate-label close-semantics gate, and a command-level MUST invariant ("All labels are applied only with user confirmation"), yet the issue proposes "label creation + application in one atomic tool call" as an advantage. The extraction remains VALID — the mechanical remainder (existence check, gh label create, gh issue edit) is extractable, and DE-006 keeps judgment at the boundary by passing post-confirmation approved labels as tool parameters — but acceptance criteria need an explicit gate-preservation parity item, because tests written from the atomic-tool sketch alone would pass green while silently removing the human gate. Verification step for this issue class: when an extraction issue claims a procedure is fully deterministic, grep the cited prose for question-tool/confirmation gates before accepting the claim; an atomic mutation tool sketch plus no gate-preservation criterion is the tell.

## issue-triage-20261102T031646-jay-flowers

Prose→tool extraction issues (Constitution Principle VI migrations) validate fastest when they carry four markers: (1) the mechanical block identified with line ranges in the host command file, (2) an explicit judgment-at-the-boundary split naming what stays LLM/human-orchestrated, (3) measurable line/token deltas per determinism pack DE-004, and (4) testable acceptance criteria including mocked-shell tests and explicitly preserved safety checks. Issue #668 (resolve_conflict tool replacing uf.finale.md conflict-resolution prose) is the canonical example — each marker maps to a determinism-pack rule (DE-001 mechanical extraction, DE-005/DE-006 intent-level boundary, DE-004 efficiency evidence, DE-007 test seed), letting triage confirm validity by rule citation rather than judgment. Watch for two spec-phase obligations such issues defer rather than omit: per-strategy result-shape documentation for every enum value, and a tasks.md seam-verification task naming the three DE-007 layers (registration surface, documented output shape, round-trips).

## issue-triage-20261102T033528-jay-flowers

Skill-vs-tool triage test for instruction-deduplication issues: when a proposal extracts duplicated agent-instruction prose, classify it as an intent-level tool (not a skill) when every step of the absorbed sequence — state fetch, existence checks, mapping tables, temp-file + API posting, cleanup — is deterministic once judgment products exist (composed review body, human gate decision); determinism pack DE-005 governs. Three design properties carry over: (1) making the human gate a required parameter (e.g., gate_confirmed) converts a prose-instructed MANDATORY GATE plus its session-resume guard into a structural gate that a session resumed after context compression must re-supply, so the gate survives prompt drift (DE-003: behavioral guards are interim mitigations, not the mechanism of record); (2) temp-file cleanup on all paths (success and failure) prevents orphaned files carrying review bodies; (3) fold narrowly scoped sibling lookup tools (e.g., a standalone map_verdict) into the intent-level tool as internal constants so the agent is not re-chained through lookup calls.

## issue-triage-20261102T033531-jay-flowers

Deduplication proposals that move command-file guard prose into a skill need two checks beyond DRY (CS-004) before the design is accepted. (1) Determinism routing: the AGENTS.md determinism gate names skills as a prohibited destination for mechanical procedural prose where an executable tool is feasible — prescribed gate output belongs in a tool-rendered template (DE-003; precedent format_unleash_exit/format_unleash_demo), fixed shell choreography like mktemp+chmod 600+--input+rm -f belongs in an executable tool with tests (DE-001; precedent uf_finale_create_pr's secure temp-file path), and only judgment policy (when to re-confirm a human gate after context compression) fits skill prose. (2) Structural-presence pinning: guard language in this repo is verification-pinned by position — openspec/changes/harden-implement-gates requires a CRITICAL RULE session-resume block within 5 lines of each AskUserQuestion gate instruction, and archive-skill-guards plus port-uf-rebase-pr carry similar "guard present" scenarios — so a "1 line replaces 12" compression can silently break those structural checks unless the spec migrates the verification form in the same increment. Verification recipe for this issue class: grep the target patterns to derive scope (do not trust the issue's file list — unbound-force#661 claimed 6 files for the session-resume guard; grep found 10, and finale carries 7 MANDATORY GATE blocks, not the claimed 6), then search openspec/changes for structural-presence requirements that pin the prose being collapsed. Verified during unbound-force/unbound-force#661 triage, 2026-11-01.

## issue-triage-20261102T033537-jay-flowers

Issues proposing to deduplicate command boilerplate into a skill must be triaged against Constitution Principle VI pattern-by-pattern, not wholesale. Judgment guidance (session-resume guards, re-confirmation instructions) has a sanctioned consolidation path — the command-prose-pilot "defined once, referenced by name" standard — but mechanically classified content does not: prescribed output templates (MANDATORY GATE banners with {context}/{options} slots) fall under determinism pack DE-003 tool-rendering (format_unleash_exit / unleash-deterministic-tools "Exit rendered verbatim" precedent), and fixed shell choreography (mktemp + chmod 600 + --input + rm -f injection safety) falls under DE-001 tool extraction, with existing tools (uf_finale_create_pr, fetch_failed_run_logs, build_review_prompts 0o600 artifacts) already owning part of that behavior. When a parent epic sequences prose consolidation (Phase 1) before tool extraction (Phase 2 — the unbound-force #659 pattern), a Phase 1 issue is only actionable when it explicitly frames the skill prose as an interim mitigation with a named Phase 2 extraction path; otherwise its acceptance criteria institutionalize prose as the mechanism of record, which surfaces as a CRITICAL-severity DE-003/DE-001 conflict at review time. Triage checklist for this issue class: classify each pattern deterministic vs. judgment (MP-022), require DE-004 measurable before/after deltas, and check for an overlapping active OpenSpec change (issue-level duplicate searches do not surface openspec/changes/ overlap).

## issue-triage-20261102T033539-jay-flowers

Deduplication issues that consolidate repeated command prose must classify each pattern against the determinism taxonomy before choosing the consolidation vehicle. Verified on unbound-force #661 (filed 2026-10-05, before Constitution Principle VI was amended in on 2026-10-14): the session-resume guard is judgment guidance and fits a loadable skill, but the MANDATORY GATE banner rendering and the mktemp/chmod 600/--input/rm -f shell-safety choreography are mechanical procedures that determinism.md DE-001/DE-003/DE-005 require to live in executable tools with tests — prose templates in a skill remain interim mitigations even when deduplicated to a single copy. Issues filed before a constitution amendment can carry an outdated solution mechanism while the underlying problem (DRY violation, token waste) stays valid; triage should validate the problem and flag the vehicle for spec-time Constitution Check reconciliation rather than invalidating the issue or silently approving the mechanism.

## workflow-state-management-20261025T125927-jay-flowers

Bounded fix/retry loops added to agent-command prose must persist their iteration counters in durable checkpoint state, not conversation state. Session resume starts a fresh context by design, so any resume rule that re-enters the loop on a recorded "failed" verdict silently grants a fresh budget per resume — a stated "up to N total" cap degrades to "up to N per session". In /uf.unleash, the Step 4 decision gate already checkpoints  {"iteration": N} for its code-review cap; new bounded loops (e.g., the build/test fix loop) should mirror that pattern in their own durable records (phase checkpoint data, gate checkpoint data), have resume rules read the durable count instead of restarting at zero, pin the durability wiring in the scaffold drift tests alongside the cap strings, and keep the internal/scaffold/assets mirror byte-identical when editing the command.

## workflow-state-management-20261025T185042-jay-flowers

Bounded-loop counters persisted per-gate in command prose create gate-specific state seams; prefer the budget-only-step pattern as the general default. PR 815's build/test fix loop needed three counter encodings (phase-checkpoint data.fixLoopPhase[N], the quick gate's budget-only quick-fix-budget step, Step 6's data.fixLoopPreflight) because its three calling gates carry different checkpoint resume-detection roles (verdict-bearing, completion-claim, resume-inert — see learning uf-unleash-20261025T171523). Two of those seams failed review before shipping: the checkpoint tool silently strips undeclared structured phase fields (iteration-2 HIGH, fixed by moving the count to free-form data keys), and writing the mid-loop budget into the quick gate's quick-pre-flight step would have falsified its completion claim on resume (iteration-3 HIGH, fixed by the budget-only quick-fix-budget step). Distillation for future bounded loops in command templates: (1) when the calling gate's checkpoint step doubles as a completion claim, persist the counter in a dedicated budget-only step — a step name resume detection does not consume — rather than overloading the gate's own step or inventing a per-gate data-key encoding; (2) pin the budget step name plus a completion-claim-separation phrase (e.g. "ONLY completion") in the scaffold suite so the separation cannot silently regress; (3) when a loop's between-step work is judgment-free, prefer tool-owned counting via a DE-005 intent-level tool over prose-distributed bookkeeping — the three-shape storage exists only because the accounting is hand-wired per gate.

