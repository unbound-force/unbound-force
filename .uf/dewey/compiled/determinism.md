---
tier: draft
compiled_at: 2026-12-01T21:20:17Z
compiled_by: dewey-distill-auto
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
synthesis_model: gpt-6.2-sol
---

# Determinism

## Classification and rule boundaries

- The Determinism gate is an AGENTS.md behavioral rule: agents MUST classify work as deterministic or judgment-based BEFORE writing. Deterministic work (build, test, and lint commands, transformations, verification) MUST run via the exact command or script; violations are CRITICAL.
- Classify by the nature of the work, not routing metadata. The twice-test asks whether a fixed repo procedure (skill or script) performs the work end-to-end; tier and route names never decide. Documentation authorship and code fixing are judgment work: labeling them “deterministic docs” forces misleading skill directives or vacuous `skill_absent_reason` entries (DE-008).
- DE-001 draws the boundary at parsing, existence checks, git choreography, output-template rendering, and enumeration loops: those are mechanical; decisions, evaluation, and human interaction stay in prose. DE-005 treats a judgment-free fixed tool-call sequence as mechanical work that MUST collapse into one intent-level tool.
- Prose may constrain judgment without reproducing a procedure. For example, research guidance can state prohibitions and fallback policy while pointing to `acquire_sibling_evidence`, which already owns discovery, verification, and pinning. If the prose itself prescribes the same existence check, branch, and enumeration on every run, invoke the tool instead. [determinism-20261030T212232-jay-flowers]
- The determinism pack (v1.3.0) carries DE-001 through DE-008. MUST rules (DE-001, DE-003, DE-005, DE-007, DE-008) produce CRITICAL findings; SHOULD rules (DE-002, DE-004, DE-006) provide guidance. The pack governs new and modified instruction; existing prose migrates opportunistically, never retroactively.

## Extraction design and triage

- Inventory the entire procedure before claiming Principle VI alignment. In the `/uf.fix-ci` spec review, tooling only git operations and CI polling left mechanical `gh` work in prose: prerequisite checks, PR state fetch and parsing, eligibility matrices, fork-aware remotes, and per-check log enumeration. Check adjacent tools first: `fetch_pr_review_context` could be extended with PR state, mergeability, and repository fields; `uf_finale_base_state` plus `resolve_base_ref` cover fork-aware resolution; `uf_finale_ci_poll` covers polling. Separately verify repo-factual claims against source and docs, as that proposal did for scaffold counts, test names, spec baselines, changelog format, docs tables, council-gate precedent, and task conventions. [determinism-20261029T002846-jay-flowers]
- Audit live consumers before adding a discovery or listing tool. In #670, `uf_unleash_detect_resume` shipped via #745, leaving command-level convention-pack loading in `uf.review-council.md` and `uf.review-pr.md`; `build_review_prompts` already reads `.opencode/uf/packs/` when assembling reviewer prompts. Add a tool only if a consumer still needs one after that audit. [issue-triage-20261102T031533-jay-flowers]
- Reuse existing deterministic logic rather than copying it. The review-dispatch change profile already classifies paths into seven categories, including security, CLI UX, documentation, CI/CD, and dependencies, and derives `security_sensitive`, `user_facing`, and tier. For #673, extract the existing classifier into a shared pure function under `.opencode/lib/` (as with `classifyBranch`, `matchTaskLine`, and `sanitizeSlug`), then use a thin wrapper or call it inside the consuming tool. A second classifier can silently put dispatch tiering and command-level review focus at odds. [determinism-20261102T025753-jay-flowers, issue-triage-20261102T025757-jay-flowers]
- Apply the Router Pattern by asking whether any judgment sits between the calls. Verdict mapping and severity sorting belong inside the consuming intent-level tool as constants or pure functions, not in a separate call the agent must interpret and forward. Keep a standalone lookup proposal only if an independent consumer survives; share any mapping in `.opencode/lib/` alongside existing projections such as `consolidate_dispatch`’s `canonicalDecision`. The contrast is #671’s proposed `map_verdict` versus #664’s internal mapping in `post_github_review`. [determinism-20261102T031652-jay-flowers, determinism-20261102T031657-jay-flowers, determinism-20261102T033521-jay-flowers]
- In #664, the shared CODEOWNERS three-path probe, review-state fetch, verdict-to-event mapping, temp-file/API posting, and cleanup in `uf.review-council.md` and `uf.review-pr.md` belong in an intent-level plugin tool, not a skill. Pass the composed review body, inline comments, and human gate decision as validated inputs; keep verdict routing and top-15 inline-comment sorting inside the tool. Require `gate_confirmed` so a resumed session must supply it, clean up temp files on success and failure, and prove behavioral parity with plugin tests (`make plugin-test`), not prose assertions. Re-verify old line references with grep at triage. [determinism-20261102T033521-jay-flowers, issue-triage-20261102T033528-jay-flowers]
- An atomic mutation is not evidence that the whole procedure is deterministic. #669’s proposed `ensure_labels` can absorb existence checks, label creation, and issue edits, but must preserve the Path A/Path B confirmation gates and fail-closed presentation (FR-006/FR-012), the duplicate-label close-semantics gate, and the rule that labels are applied only with user confirmation. Search the existing prose for confirmation gates, pass approved labels after confirmation, and make gate-preservation parity an acceptance criterion. [issue-triage-20261102T031610-jay-flowers]
- Classify boilerplate pattern by pattern before choosing a consolidation vehicle. Judgment guidance such as when to reconfirm after context compression can use a named reusable skill section. Prescribed `MANDATORY GATE` banners belong in tool-rendered templates under DE-003 (`format_unleash_exit` and `format_unleash_demo` are precedents); fixed `mktemp`/`chmod 600`/`--input`/cleanup choreography belongs in tested tools under DE-001, with precedents in `uf_finale_create_pr`, `fetch_failed_run_logs`, and `build_review_prompts`’s `0o600` artifacts. In a phased epic like #659, skill consolidation of mechanical text is only an interim mitigation with a named extraction phase, not the mechanism of record. An issue filed before Principle VI, like #661, may identify a valid duplication problem while proposing an outdated solution; reconcile the vehicle at spec time. [issue-triage-20261102T033531-jay-flowers, issue-triage-20261102T033537-jay-flowers, issue-triage-20261102T033539-jay-flowers]
- Before compressing guard prose, grep for actual scope and search active `openspec/changes/` for overlap and positional requirements; issue-level duplicate searches and file lists do not suffice. In #661, grep found ten files rather than six, and seven `MANDATORY GATE` blocks in finale rather than six. `harden-implement-gates` pins a `CRITICAL RULE` session-resume block within five lines of each `AskUserQuestion` gate; `archive-skill-guards` and `port-uf-rebase-pr` have similar presence checks. Migrate structural verification in the same increment as the prose. [issue-triage-20261102T033531-jay-flowers, issue-triage-20261102T033537-jay-flowers]
- A triage-ready extraction proposal locates the mechanical block, names the judgment that stays outside the tool, gives measurable before/after line or token deltas (DE-004), and specifies tests, including mocked-shell coverage and preserved safety checks where applicable. #668’s `resolve_conflict` is the example; at spec time document the result shape for every strategy enum value and add the DE-007 seam task. For a phased Router Pattern proposal like #757, verify platform constraints first: the SDK has no client tool-invocation method, child execution is directory-scoped, and the run timeout bounds tool granularity. Ship the feasible deterministic tail, spike the uncertain seam before committing, and make any cross-repo phase conditional; give phases separate scope and spec tiers. [issue-triage-20261102T031646-jay-flowers, issue-triage-20261102T013210-jay-flowers, issue-triage-20261102T013220-jay-flowers]

## Feasibility, concessions, and retirement

- Count concessions per procedure. Docs-first changes engage DE-001 for every NEW procedural instruction. Extraction or validation expressed as command prose is an interim guard, not the mechanism of record; count it separately in Constitution Alignment and bind the removal issue to eliminating the prose itself. `fix-triage-issue-dispatch-docs` shipped an uncounted FR-003 concession.
- New prose in MUST-rule domains compounds debt invisibly: a new workflow tier mirroring adjacent display prose is still new instruction, so opportunistic migration never fires. Route new prescribed output through formatter tools or record the deferral.
- If a command rewrite adds mechanical verification while making runtime/plugin changes a Non-Goal, document the increment-scoped trade-off in the proposal’s Principle VI assessment and design. Do not claim an unqualified PASS or say no new procedural prose was added where tooling is feasible. Either include the tooling now or name its extraction as follow-up work. For assets under `internal/scaffold/assets/`, this debt ships to every `uf init` repo: use a tracked issue, not an ownerless design-note trigger such as “when a second command needs it.” In `port-uf-rebase-pr`, tooling fetch/rebase/abort/push did not retire argument validation, remote-URL matching, or `gh` existence checks. [determinism-20261026T153203-jay-flowers, determinism-20261028T202241-jay-flowers]
- A triage-validatable retirement issue lists each mechanical step as a checkbox, cites the originating change, PR, and governing rule, and names an existing executable target and test suite. This turns a documented trade-off into actionable work. Tool extraction can also address the resilience risks of unvalidated, prose-instructed parsing and missing fail-closed handling. [determinism-20261101T225413-jay-flowers, issue-triage-20261101T225409-jay-flowers-2]
- `/uf.run-pipeline-plan` (PR #839, `update-run-pipeline-plan`) is the shipped example: its Principle VI assessment deliberately deferred paused-exit heading recognition, the `[BLOCKED: <variant>]` `todowrite` annotation, disk-handoff existence verification, and the `gh pr view`/`gh pr edit` Closes-linkage backstop. Cite #842 rather than filing a duplicate finding; it targets the registered `uf-workflow` plugin and `.opencode` TypeScript tests (94% coverage floor). Put the paused-exit variant-to-rerun-class mapping (mid-pipeline versus tier-routing) inside the recognition tool, not back in orchestrator prose. [determinism-20261026T153203-jay-flowers, determinism-20261101T225411-jay-flowers, determinism-20261101T225413-jay-flowers, issue-triage-20261101T225409-jay-flowers-2]
- For an adjudicated deviation, compare the spec’s invocation strings with the test’s actual clause inventory. If a normative declaration pins an invocation but the test only pins choreography fragments, the missing enforcement is a DATA-DRIVEN finding. Put any blocking retirement dependency in proposal Dependencies, not just a review thread. Imminent retirement (#861-style) makes pinning more urgent: the retirement can change those lines while the suite stays green. [determinism-20261029T133158-jay-flowers]
- Distinguish a feasible extraction deliberately deferred from a genuinely infeasible one. In PR #949, the read side moved to paged `read_dispatch_artifact`; the review-dispatch plugin cannot call the Dewey MCP server’s `dewey_store_learning`, so the remaining per-proposal loop is an accepted LOW residual under the gate’s “where an executable tool is feasible” qualifier. It appears in `uf.review-pr`, `uf.review-council`, `uf.triage-issue`, `uf.address-feedback`, and `uf.unleash` Steps 4 and 6, with scaffold mirrors. Keep the exact RD-FR-056 artifact-sourced prescription until a spec amendment and a validated batch-store tool on the owning Dewey server can retire it. For branch feedback this is AUTHOR-DECIDES, not ACCEPT: document the disposition and retirement path in the reply and Constitution Alignment, and preserve it in a durable documentation-gate or owning-repo issue rather than relying on the closing issue or review thread. [determinism-20261104T153529-jay-flowers, determinism-20261104T153533-jay-flowers, determinism-20261104T153536-jay-flowers, determinism-20261104T153538-jay-flowers]
- While that loop remains, specify its failure behavior: Dewey unavailable means an informational skip with verdict unchanged; an artifact read error fails closed; an empty proposals section submits nothing; a legacy preview-only result produces a stranded report. Never store lessons from capped previews or no-provenance retrievals. [determinism-20261104T153529-jay-flowers]

## Producer tools and contracts

- Producer steps belong in the tool layer. `fetch_pr_review_context` fetches PR diffs using injection-safe `Bun.spawn`, persists with unlink-then-`O_EXCL` and `0o600`/`0o700` permissions, and returns `diff_path`/`diff_bytes` with structured error codes; the 2 MiB limit fails as `prompt_size_exceeded`. Shell choreography in command prose is a CRITICAL DE-001/DE-005 violation with weaker safety: a raw `>` redirect truncates the target before `gh` failure is detected, leaving a zero-byte file a missing-only resume check passes. Gap-fixing bash blocks are CRITICAL even inside grandfathered commands; only policy (path immutability, report-and-STOP) stays in prose per DE-006.
- Graduating a prose rule into a tool contract splits validation. Input schemas own structural cross-field rules (mutual exclusion, conditional presence), failing as generic `INVALID_INPUT`; `execute()` owns greppable failure codes with remediation (`SKILL_REFERENCE_REQUIRED`, `SKILL_NOT_FOUND`). Resolve references to canonical form before persisting an audit trail: record the resolved value, never raw input. Gate child spawns behind all validation so a rejection costs one round-trip and zero child sessions (delegation-skill-enforcement D2/D3/D5; DE-008 fail-closed).
- Same-named inputs differ across tools. `plan_review_dispatch` takes `changed_files` as `{path, additions, deletions}` objects; `dispatch_review_runs` takes a pre-formatted string plus required `diff_path`. Verify instructed calls against each tool’s Zod schema in plugin source, never session-surfaced schemas (issue #763: first-call failures from a carried-forward description).
- When documenting an enforced constraint such as a 512-character `maxLength`, grep for every occurrence of the field and annotate every composition site, including sibling tool templates that inherit the same contract by reference. A CHANGELOG note that a template is unchanged records that decision and helps reviewers find those sibling sites. [delegation-contracts-20261103T164615-jay-flowers]
- When a spec derives a constant from another module’s bound, pin the seam behavior in the depending module’s test file. For RD-FR-028’s `1_800_000` ms timeout, import the referenced schema in tests only and assert that `safeParse(constant)` succeeds and `safeParse(constant + 1)` fails. This preserves production-module purity; a transitive test of an input schema that uses `.max(constant)` cannot detect drift in the original bound. [determinism-20261029T134605-jay-flowers]

## Shared grammar, command drift, and verification

- `CLARIFICATION_MARKER_PATTERN` (`uf-workflow/index.ts:2930`) is the single shared grammar for the colon, bare-with-text, and completely bare forms; AGENTS.md codifies it. Pluralized or unterminated marker-like text is ignored by design. Well-formed markers extract as questions even in documentation, so prose avoids literal marker syntax.
- Divergent grammars create silent bypass: a detector broader than its extractor leaves a bare marker blocking resume while extraction returns zero items (“No clarification needed”). Fail-safe detection must pair with a visible resolution path: every blocked item must trace to a surface that displays it. Divergence can originate in a spec delta (PR #745 referenced one marker at different precisions); spec review unifies or scopes bare forms.
- Single-sourcing is an executable gate: `unleash-clarify.test.ts` uses a source-reading test (`vi.importActual` around a `node:fs` mock) to assert the duplicate constant is absent, the escaped grammar literal appears exactly once, and the shared constant appears exactly once.
- Prose-to-tool migrations move the regression contract from instruction templates to tool invocations, but drift tests pin only what they assert. PR #745’s unpinned `write_unleash_summary` invocation could be deleted with the suite green. For each consuming step, pin invocation presence within the step’s span, named parameters defining the input contract, absence of the superseded tool name, and removed-ceremony counts (`strings.Count(command, "CHECKPOINT: Call") == 2`).
- Scaffold mirrors are byte-identical and drift-enforced, so one command-text assertion covers canonical and embedded copies; identical git blob hashes prove byte identity. Deltas governing multiple embeddings must verify every new MUST/MUST NOT in all copies. Recurring failures include carry-over contradictions and mechanisms wired into only one embedding. Parents that restate a child’s gate verbatim back it with pins on shared fragments in both canonical assets (`TestSpecReviewPerFindingGateContracts`).
- Copy-parity and tool tests can pass when both copies contain forbidden prose; negative command-text assertions are needed. Residual prose is fragile: verdicts need branches in every consuming step, “exactly once” needs per-attempt scope in rerun loops, and cross-step delegated MUSTs need durable checkpoint anchors or disappear on session resume.
- OpenSpec prose-to-tool migrations MUST name a DE-007 task in `tasks.md` covering **registration surface (including input-schema parity), documented output shape, and write-to-read round-trips**. Use `spawn-subtask-classification-params` 3.3’s wording and adapt the layer pointers; `unleash-pipeline-hardening` 3.4 and `delegation-skill-enforcement` 4.2 are also precedents. `extend-fetch-pr-review-context` covered the substance across per-tool tasks but omitted the named authoring-time audit trail. The rule was codified from #765 after live seam failures in the #716 stream, including #732, where the `@opencode-ai/plugin` `tool()` helper silently ignored non-Zod argument shapes. [determinism-20261029T172409-jay-flowers, issue-triage-20261102T013220-jay-flowers]
- Prose-adding remediation reruns every invalidated measurement and updates citing artifacts in the same commit (PR #753: stale “+5 lines / one sentence” records after a +9-line hunk). Prose-standard pilots need requirement-by-requirement conformance matrices: `rg` catches token rules but misses structural ones.
- Measure final DE-004 deltas after review fixes, not from the prediction copied across artifacts. PR #944 recorded `589 → 598 (+9)` in proposal, tasks, and CHANGELOG, but the final diff was `+15/-5`, and the head file was 599 lines. Recount and update every copy. [determinism-20261103T210017-jay-flowers]
- For RD-CF-001 forwarding in `uf.triage-issue.md`, locate by tool name when numbered task references drift: both `dispatch_review_runs` and the no-provenance `consolidate_dispatch` retrieval are in §2.3, with finalization in §4.6. Extract and diff the D5 transient/permanent bullets against `uf.review-pr.md` for byte parity. For targeted verification, reproduce `normalizeCommandText` (lowercase and whitespace-join), then run the relevant Go contract tests when later tasks own the broader refresh. [forward-aggregate-correlation-id-20261030T211521-jay-flowers]
- When authority changes, sweep preambles, guards, steps, and mirrors for old authority vocabulary. In PR #745, `/uf.unleash` Step 2 changed to artifact-first resumability, but its `SESSION-RESUME GUARD` still told resumed sessions that only checkpoint state was authoritative. [intent-drift-20261017T124835-jay-flowers]
- For hardcoded enumerations, sweep the entire template for derived cardinality, not just the cited loop. In #824, the constitution-check agent encoded “four” in the loop, repeat marker, summary count, and ALIGNED criteria. Leaving any of these stale could omit Principles V (Security by Default) and VI (Deterministic Execution) under constitution v1.4.0 while reporting ALIGNED. Derive enumeration from the canonical Core Principles section rather than replacing one hardcoded count with another. [governance-drift-20261102T000211-jay-flowers]

## Shared procedures and durable retry budgets

- Every entry gate into a shared procedure must make its exclusions enforceable. In `/uf.unleash` PR #815, “pre-existing and environmental failures never enter the loop” worked at the phase checkpoint because `failed` implied a change-caused failure, and at Step 6 because the gate explicitly filtered to branch-caused failures. The quick-tier pre-flight routed on “any check fails,” with neither classification nor a checkpoint inventory, so it could not apply the exclusion as written. [command-prose-20261024T160644-jay-flowers]
- A total retry cap needs a durable counter, not conversation state. Fresh resume context otherwise grants a new budget each time a recorded `failed` verdict re-enters the loop. Follow `/uf.unleash` Step 4’s checkpointed `{"iteration": N}` precedent: read the persisted count when resuming, pin the durability wiring as well as the cap in scaffold drift tests, and keep the mirror byte-identical. [workflow-state-management-20261025T125927-jay-flowers]
- Prefer a dedicated budget-only step when the gate’s checkpoint doubles as a completion claim; the resume detector must not consume the budget step as completion. PR #815 needed three encodings because its gates played different resume roles: `data.fixLoopPhase[N]` for the verdict-bearing phase checkpoint, `quick-fix-budget` separate from the quick gate’s `quick-pre-flight` completion step, and `data.fixLoopPreflight` for resume-inert Step 6. Undeclared structured phase fields were silently stripped, and reusing `quick-pre-flight` for a mid-loop write would have falsely claimed completion. Pin the budget step name and the completion-only rule in the scaffold suite. When between-step work is judgment-free, prefer tool-owned counting under DE-005 over per-gate prose bookkeeping. [workflow-state-management-20261025T185042-jay-flowers]

## History

- Oct 15: The deterministic-instruction migration diverged on consumption notation. Increment 1 (`uf.finale` §3) rendered the output shape inline with arrows; increment 2 (`uf.address-feedback` Phase 4.2) named the consumed field in prose. Review proposed standardizing arrows. The ruling fixed shape, not form: DE-002 asks for one or two output-shape examples near decision points (SHOULD), with no mandated notation. Arrows remain a `uf.finale`-family convention (nine sites); `uf.unleash` and `uf.review-council` use fenced blocks.
- Oct 16–19: A round-2 council (run `16a15ccc`) found the resume probe prefix-matching `"[NEEDS CLARIFICATION"` while the extractor required the colon form. PR #745 traced the divergence to the spec delta. PR #753 (`clarification-marker-superset`) landed the shared `CLARIFICATION_MARKER_PATTERN` for all three forms, broadening extraction so fail-safety stayed paired with visibility. AGENTS.md codified the grammar, and the single-sourcing test shipped Oct 19.
- Oct 16: Producer tools landed (issue #716, commit `2531531`): `fetch_pr_review_context` and `capture_review_diff` in `review-dispatch/index.ts` (6045+, registered at 6484–6485), with golden tests. By Oct 23, reviews treated them as the compliant precedent: extend the tool (for example, with a persistent per-PR destination under `validateDiffPath`’s project-root allowlist) rather than prescribe shell choreography in prose, closing the producer gap left by `address-feedback-diff-path-input`.
