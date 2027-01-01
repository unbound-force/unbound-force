---
tier: draft
compiled_at: 2026-12-21T09:17:22Z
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
  - determinism-20261105T203121-jay-flowers
  - determinism-20261105T203123-jay-flowers
  - determinism-20261105T203126-jay-flowers
  - determinism-20261105T203128-jay-flowers
  - determinism-20261106T182506-jay-flowers
  - determinism-20261106T200303-jay-flowers
  - determinism-20261106T201702-jay-flowers
  - determinism-20261106T211231-jay-flowers
  - determinism-20261108T171654-jay-flowers
  - determinism-20261108T171710-jay-flowers
  - determinism-20261108T171720-jay-flowers
  - determinism-20261108T180413-jay-flowers
  - determinism-20261108T180414-jay-flowers
  - determinism-20261108T180419-jay-flowers
  - determinism-20261108T180810-jay-flowers
  - determinism-20261108T213307-jay-flowers
  - determinism-20261108T231638-jay-flowers
  - determinism-20261109T202715-jay-flowers
  - determinism-20261109T202726-jay-flowers
  - determinism-20261109T212633-jay-flowers
  - determinism-20261110T151950-jay-flowers
  - determinism-20261110T151951-jay-flowers
  - determinism-20261110T152117-jay-flowers
  - determinism-20261110T165505-jay-flowers
  - determinism-20261110T185013-jay-flowers
  - determinism-20261110T185022-jay-flowers
  - determinism-20261110T194947-jay-flowers
  - determinism-20261110T194954-jay-flowers
  - determinism-20261110T194958-jay-flowers
  - determinism-20261110T221605-jay-flowers
  - determinism-20261110T224510-jay-flowers
  - determinism-20261110T233157-jay-flowers
  - determinism-20261112T172754-jay-flowers
  - determinism-20261114T231830-jay-flowers
  - determinism-20261114T235818-jay-flowers
  - determinism-20261115T003411-jay-flowers
  - determinism-20261115T012134-jay-flowers
  - determinism-20261115T021509-jay-flowers
  - determinism-20261115T050620-jay-flowers
  - determinism-20261115T050622-jay-flowers
  - determinism-20261115T110015-jay-flowers
  - determinism-20261115T182216-jay-flowers
  - determinism-20261115T182217-jay-flowers
  - determinism-20261115T191957-jay-flowers
  - determinism-20261115T193019-jay-flowers
  - determinism-20261115T215306-jay-flowers
  - determinism-20261115T232705-jay-flowers
  - determinism-20261116T013610-jay-flowers
  - determinism-20261116T032123-jay-flowers
  - determinism-20261116T110222-jay-flowers
  - determinism-20261116T110224-jay-flowers
  - determinism-20261116T110416-jay-flowers
  - determinism-20261116T140937-jay-flowers
  - determinism-20261125T182604-jay-flowers
  - determinism-20261207T015446-jay-flowers
  - determinism-20261208T143617-jay-flowers
  - determinism-20261219T225850-jay-flowers
topic: determinism
synthesis_model: gpt-6.2-sol
---

# Determinism

## Current State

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
- Apply the boundary to the prose itself: research guidance may state prohibitions and fallbacks and route agents to `acquire_sibling_evidence`, which owns discovery, verification, and pinning; prose that repeats a fixed existence check, branch, and enumeration is the procedure and belongs in the tool [determinism-20261030T212232-jay-flowers].
- Inventory the whole command before declaring Principle VI satisfied: in the uf-fix-ci review, delegating git operations and CI polling did not cover prerequisite existence checks, PR state fetch and parsing, eligibility branching, fork-aware remote resolution, or per-check log enumeration [determinism-20261029T002846-jay-flowers]. Check existing executable surfaces before accepting a prose-only design: `fetch_pr_review_context` can be extended for PR state and repository metadata, `uf_finale_base_state` and `resolve_base_ref` cover fork-aware resolution, and `uf_finale_ci_poll` covers polling [determinism-20261029T002846-jay-flowers].
- Design-time judgment does not make runtime evaluation judgment-based: keep chosen thresholds and path sets in the tool under DE-006, and extract the fixed fetch, parse, compare, select, and render procedure in the same increment [determinism-20261108T171654-jay-flowers, determinism-20261108T180413-jay-flowers, determinism-20261108T180419-jay-flowers]. PR #993's light-versus-full re-review evaluator had feasible precedents in `fetch_pr_checks` and `fetch_pr_review_context`; extraction could validate untrusted response schemas, fail closed on compare-fetch as well as review-fetch failures, and pin the sensitive-path matcher [determinism-20261108T171654-jay-flowers, determinism-20261108T180413-jay-flowers].
- The determinism review surface is path-gated to agent, command, skill, pack, and AGENTS.md instructions plus tool code in `.opencode/plugins` and `.opencode/lib`; human-facing runbooks in `docs/` and changelog prose are outside it, even when they contain copy-paste commands and conditional fallbacks [determinism-20261110T221605-jay-flowers, determinism-20261112T172754-jay-flowers]. Corroborate a docs-only diff with empty instruction-delta and seam lists, then approve without out-of-diff or cross-domain findings; runbook accuracy belongs to Scribe/Curator [determinism-20261110T221605-jay-flowers, determinism-20261112T172754-jay-flowers].
- Passing the twice-test does not establish correctness: compare an extracted guard's truth table against the spec row by row, and test every producer-emitted input class, including empty and unknown values [determinism-20261207T015446-jay-flowers]. In PR #1402, both `isHumanThread` implementations routed an empty `authorType` from the parser into the automation branch around the RTH-FR-004 consent gate; comments and the tool description did not make the branches fail closed [determinism-20261207T015446-jay-flowers].
- Apply the twice-test to the detector as a whole, not just to each poll: the same message history must yield the same result regardless of sampling phase [determinism-20261219T225850-jay-flowers]. A detector that reads only the latest message misses work completed between polls unless a sample lands before the next message, and can count one logical event multiple times when it spans messages such as a compaction trigger, summary, and continuation prompt [determinism-20261219T225850-jay-flowers]. Anchor each poll on the previously observed message ID and read every message since it, widening the window in a fixed sequence (1, 4, 16, 64) only while the anchor is out of reach and stopping at the full session history [determinism-20261219T225850-jay-flowers]. The uf#1576 compaction-storm replay pins identical counts across all 30 sampling phases; before the fix, counts ranged from 1 to 9 depending on phase [determinism-20261219T225850-jay-flowers].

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
- A runtime or plugin Non-Goal does not make new mechanical prose an unqualified Principle VI pass: acknowledge the increment-scoped trade-off in the proposal's Constitution Alignment and in the design, and name the extraction follow-up, or widen the current scope to include tooling [determinism-20261026T153203-jay-flowers]. For scaffold-owned assets that ship to every `uf init` repo, count each deferred procedure and file a tracked issue; a design-only promise to revisit extraction when another command needs it has neither an owner nor a trigger [determinism-20261028T202241-jay-flowers].
- Validate extraction follow-ups by checking that each deferred step has a checkbox and is genuinely mechanical, that the named target plugin and test suite exist, and that provenance cites the originating change, PR, and governing pack rule [determinism-20261101T225413-jay-flowers, issue-triage-20261101T225409-jay-flowers-2]. Tool extraction can also address resilience risks: prose-directed parsing can drift after context compression and lacks schema validation and fail-closed handling [issue-triage-20261101T225409-jay-flowers-2].
- PR #839's `/uf.run-pipeline-plan` rewrite documents four retained procedures: paused-exit heading recognition, `[BLOCKED: <variant>]` annotation, disk-handoff verification, and the Closes-linkage backstop using `gh pr view` and `gh pr edit` [determinism-20261101T225411-jay-flowers]. Cite issue #842, which tracks extraction into tested `uf-workflow` tooling, rather than refiling the adjudicated deviation [determinism-20261101T225411-jay-flowers, determinism-20261101T225413-jay-flowers]. The recognition tool should own the mapping from paused-exit variants to mid-pipeline or tier-routing re-run classes under DE-006 [determinism-20261101T225411-jay-flowers].
- An adjudicated deviation is only as well guarded as its interim tests: diff the spec's pinned invocation strings against the contract-test clauses, and classify an omitted normative invocation as DATA-DRIVEN even if choreography fragments are already pinned [determinism-20261029T133158-jay-flowers]. Record any blocking retirement dependency in proposal Dependencies, not just the review thread; imminent retirement makes exact pins more important because the rewiring can leave incomplete tests green [determinism-20261029T133158-jay-flowers].
- Quick-tier and incident fixes have no authoring-time exemption for new choreography, and modified procedures are also in scope: PR #1007's schema update changed an existing artifact-recording rule without removing its hand-executed round scan, atomic write, and envelope construction [determinism-20261105T203123-jay-flowers, determinism-20261105T203128-jay-flowers, determinism-20261110T151950-jay-flowers]. A CRITICAL DE-001/DE-005 violation stays CRITICAL even if the reviewer labels the thread low or the maintainer schedules the fix for later; severity describes the violation, not the fix timing [determinism-20261105T203123-jay-flowers].
- A design risk note or Non-Goal is not a remedy: bind any deferred extraction in the same change to a numbered issue referenced from the PR or design, or to a tracked extraction task in `tasks.md`; name the seam-verification work as part of that remedy [determinism-20261108T171710-jay-flowers, determinism-20261108T171720-jay-flowers, determinism-20261108T180419-jay-flowers, determinism-20261110T151950-jay-flowers]. Tracking a follow-up does not exempt newly shipped mechanical prose; same-increment extraction is the compliant shape when the tool is feasible [determinism-20261108T171654-jay-flowers, determinism-20261108T180413-jay-flowers, determinism-20261108T180414-jay-flowers]. PR #993's re-review evaluator and light check had neither a binding task nor a referenced issue, so the CRITICAL finding stood despite the design note [determinism-20261108T171720-jay-flowers, determinism-20261108T180414-jay-flowers].
- PR #1129 shows the compliant judgment-prose counterpart: the long-analysis guidance in `gaze.md` and `gaze-fix.md` expressly leaves backgrounding to an applicability judgment based on runtime and scope, without prescribing a loop, interval, completion check, or output format [determinism-20261115T232705-jay-flowers]. The change records an owner lookup showing that the closest tool, `uf_finale_ci_poll`, polls PR CI rather than local processes, and calls for migration if a launch-and-poll tool is registered later; that conditional clause is forward compatibility, not an unbound extraction obligation for mechanical prose [determinism-20261115T232705-jay-flowers].
- For feedback like PR #955 item 7, verify DE-001/DE-005 and plugin feasibility, then compare the complete extraction footprint with the item's immutable file inventory; if the tool, unit tests, command and mirror collapse, contract-test changes, and DE-007 seams exceed that inventory, use AUTHOR-DECIDES rather than treating the extraction as an in-PR ACCEPT [determinism-20261105T203121-jay-flowers]. When the maintainer explicitly chooses longer-term remediation, use ACCEPT-by-record: check for an existing issue, consolidate parallel recommendations into one tool-creation record, and specify the tool name, return contract, plugin placement, and coupled mirror and test updates [determinism-20261105T203126-jay-flowers]. For a quick increment that cannot absorb the extraction, record the trade-off and tracked follow-up in the same PR and execute the extraction as a spec'd change [determinism-20261105T203128-jay-flowers]. An argument-array tool also removes the local shell-interpolation hazard from PR-derived refnames such as `head_ref` [determinism-20261105T203121-jay-flowers].

### Feasibility at tool-server boundaries

- The AGENTS.md gate applies to mechanical prose where an executable tool is feasible: in PR #949 the review-dispatch plugin could own artifact reads and paging, but could not invoke `dewey_store_learning` on the separate Dewey MCP server, so the per-proposal store loop across five commands was an accepted LOW residual, not a DE-001 violation [determinism-20261104T153529-jay-flowers, determinism-20261104T153533-jay-flowers, determinism-20261104T153536-jay-flowers, determinism-20261104T153538-jay-flowers]. Retire it with an intent-level batch tool on the owning server that accepts a validated proposal array, not another partial extraction on the consumer side [determinism-20261104T153529-jay-flowers, determinism-20261104T153536-jay-flowers].
- When the extraction target is outside the branch's repository, use AUTHOR-DECIDES rather than ACCEPT for an in-scope fix, and keep the exact RD-FR-056 artifact-sourced loop until the batch tool and corresponding spec amendment exist [determinism-20261104T153533-jay-flowers, determinism-20261104T153538-jay-flowers]. Record the residual in Constitution Alignment and track retirement durably in a documentation-gate issue or an owning-repository follow-up, rather than relying on the review thread after the originating issue closes [determinism-20261104T153536-jay-flowers, determinism-20261104T153538-jay-flowers].
- Prescribe interim failure handling: Dewey unavailable means an informational skip with the verdict unchanged; artifact read errors fail closed; an empty proposals section means none submitted; legacy preview-only proposals are reported as stranded; and capped previews or no-provenance retrievals never supply stored lessons [determinism-20261104T153529-jay-flowers].

### Router Pattern and extraction triage

- Ask whether any judgment occurs between the calls: under DE-005, state fetches, existence probes, mapping, temporary-file posting, and cleanup belong in one intent-level tool once the review body, inline comments, and human decisions are available as inputs [issue-triage-20261102T013210-jay-flowers, determinism-20261102T033521-jay-flowers, issue-triage-20261102T033528-jay-flowers]. A skill leaves the agent orchestrating the same fixed sequence; validate the judgment products as parameters, keep fixed routing and sorting inside the tool, and clean up temporary review files on both success and failure [determinism-20261102T033521-jay-flowers, issue-triage-20261102T033528-jay-flowers].
- Audit both ends of an extraction for DE-005: collapse a fixed continuation whose call and arguments are determined by the prior structured result, but keep a downstream workflow sink separate when it takes judgment products the first tool neither accepts nor returns [determinism-20261115T182217-jay-flowers, determinism-20261116T032123-jay-flowers, determinism-20261116T110416-jay-flowers]. In PR #1147, `write_feedback_triage_artifact` stays separate from `post_feedback_replies` because it consumes triage decisions and must also run when the human gate skips posting, making `replies_result` optional [determinism-20261116T032123-jay-flowers, determinism-20261116T110416-jay-flowers]. The writer absorbs the judgment-free `clear_progress` call with an injectable test hook and warning-only failure handling because the artifact is already durable [determinism-20261116T032123-jay-flowers].
- Fold a single-consumer lookup into its absorbing tool as a constant or pure function rather than making the agent call it and relay its result; keep a standalone tool proposal only if a consumer remains outside the collapsed path [determinism-20261102T031652-jay-flowers, determinism-20261102T031657-jay-flowers]. The #671 `map_verdict` proposal versus #664's `post_github_review` illustrates the split: verdict mapping and severity sorting belong inside the intent-level path, and shared mappings belong in the library alongside existing projections such as `canonicalDecision`, not in a second table [determinism-20261102T031652-jay-flowers, determinism-20261102T031657-jay-flowers].
- Audit live consumers and existing tool coverage before proposing a new extraction [issue-triage-20261102T031533-jay-flowers]. For #670, `uf_unleash_detect_resume` already shipped in #745, and `build_review_prompts` already loads convention packs from disk for reviewer prompts; a new listing tool is warranted only if the remaining command-level ladders have a consumer that existing coverage does not serve [issue-triage-20261102T031533-jay-flowers]. For #673, reuse the existing review-dispatch path classifier by extracting it into `.opencode/lib/` as a pure function with at most a thin wrapper; duplicating the taxonomy can make command focus disagree with dispatch tiers, reviewer selection, and model tiering [determinism-20261102T025753-jay-flowers, issue-triage-20261102T025757-jay-flowers].
- Do not mistake an embedded human gate for a deterministic step: grep for confirmation and question-tool gates before accepting a claim of full determinism, and make gate preservation an explicit parity criterion [issue-triage-20261102T031610-jay-flowers]. In #669, label existence, creation, and application are extractable only after confirmation; parity must preserve the fail-closed Path A/Path B gates, duplicate-label close semantics, and the invariant that all applied labels were approved [issue-triage-20261102T031610-jay-flowers]. A required parameter such as `gate_confirmed` makes confirmation a structural input the agent must re-supply on resume, rather than relying on a behavioral guard to survive context compression [determinism-20261102T033521-jay-flowers, issue-triage-20261102T033528-jay-flowers].
- Triage an extraction issue by checking the cited block against live command text, naming what stays with the agent or human, asking for measurable DE-004 line or token deltas, and requiring testable acceptance criteria with mocked-shell coverage and explicitly preserved safety checks [issue-triage-20261102T031646-jay-flowers, determinism-20261102T033521-jay-flowers]. Issue #668 is the model; at spec time, document the result shape for every strategy enum value and add the named DE-007 seam-verification task [issue-triage-20261102T031646-jay-flowers].
- Verify platform constraints before committing to a collapse: the SDK client lacks tool invocation, the child executor is directory-scoped, and the per-run timeout caps tool granularity [issue-triage-20261102T013210-jay-flowers, issue-triage-20261102T013220-jay-flowers]. As in #757, ship the feasible phase that absorbs the deterministic decision tail, use a documented spike for the uncertain seam, and leave cross-repo work conditional; state what judgment remains with the LLM and give each phase its own spec tier [issue-triage-20261102T013210-jay-flowers, issue-triage-20261102T013220-jay-flowers].
- Deduplicate by class, not by file: resume and re-confirmation policy can be defined once and referenced from a skill, but prescribed MANDATORY GATE banners need tool rendering under DE-003 and fixed temporary-file shell choreography needs tested extraction under DE-001 [issue-triage-20261102T033531-jay-flowers, issue-triage-20261102T033537-jay-flowers, issue-triage-20261102T033539-jay-flowers]. If consolidation precedes extraction, frame skill prose as an interim mitigation and name the extraction phase; measure the delta and check active OpenSpec changes as well as open issues for overlap [issue-triage-20261102T033537-jay-flowers]. Older issues such as #661 can identify real duplication while proposing a vehicle that predates Principle VI; retain the problem and reconcile the mechanism at spec time [issue-triage-20261102T033539-jay-flowers].
- Before compressing guards, grep for actual occurrences and for specs that pin their placement; #661's inventory missed four files and one finale gate, and `harden-implement-gates` pins a CRITICAL RULE resume block within 5 lines of each `AskUserQuestion` instruction [issue-triage-20261102T033531-jay-flowers]. Migrate the structural verification in the same increment rather than assuming a named reference will satisfy the old presence check [issue-triage-20261102T033531-jay-flowers].
- The twice-test applies across tools as well as runs: when a second CLI uses the same root discovery, I/O injection, git wrappers, or error formatting, share the implementation in that increment [determinism-20261106T182506-jay-flowers]. In PR #959, parallel root helpers disagreed about whether a file named `.opencode` qualified, allowing an empty inventory with a successful exit; unify on the stricter directory predicate and pin it with a unit test [determinism-20261106T182506-jay-flowers].
- Audit reviewer scoping prose against the evidence tool's existing output before shipping both: the determinism and linguist personas derived a path list for `--only` that `instruction-lint --base` already reported in `delta.files` [determinism-20261106T201702-jay-flowers]. A single `--changed` call should scope findings and delta together; running once to recover the path list and again to apply it is itself a fixed DE-005 chain [determinism-20261106T201702-jay-flowers].
- A severity-conditioned verdict table is an extraction trigger, not just another row: PR #990's added condition required enumeration, severity recognition, a fail-closed default for unknown severity, and coordinated event, option-set, and body-note selection [determinism-20261108T231638-jay-flowers]. Use structured findings and the existing `canonicalDecision` precedent, keep severity policy inside the tool under DE-006, and convert the spec scenarios into behavior tests rather than pinning the prose clauses [determinism-20261108T231638-jay-flowers].
- Review the call shape introduced by a shell-safety fix: in PR #1024, the old single call was exempt under DE-005's one-call calibration, but its replacement made the agent relay a temporary path through shell, host file-write, and posting calls with no intervening judgment [determinism-20261110T185013-jay-flowers, determinism-20261110T185022-jay-flowers, determinism-20261110T194947-jay-flowers, determinism-20261110T224510-jay-flowers, determinism-20261110T233157-jay-flowers]. Prefer the approach used by `file_feedback_issue`, `post_feedback_replies`, and `uf_finale_create_pr`: accept composed text as validated input and own temporary-file creation, permissions, serialization, posting, and cleanup inside the tool instead of relying on hand-escaped JSON and path transcription [determinism-20261110T194947-jay-flowers, determinism-20261110T224510-jay-flowers]. Read the changed instructions in full: numbered steps interleaving shell blocks and host tools can evade IL-041 even when the sequence clearly violates DE-005 [determinism-20261110T194954-jay-flowers]. If the compliant security fix exceeds quick-tier scope, use MP-009 tier escalation or split out a tracked spec change before merge; do not treat the prose chain as the finished fix [determinism-20261110T194958-jay-flowers].
- Before repairing a misbranch by adding prose, run `tool-inventory` owner lookup for the mechanical predicates and check tools the command already invokes [determinism-20261115T050620-jay-flowers]. In PR #1077, the stale same-verdict incident behind issue #1055 led to more classification prose even though `resolve_review_mode` already found the latest review, compared it with the head, and returned prior findings [determinism-20261115T012134-jay-flowers, determinism-20261115T050620-jay-flowers]. Return structured presentation inputs such as the prior verdict, short SHAs, and resolved or new findings where the tool can calculate them; preserve dual-channel visibility, option reasoning, and recommendation wording in prose, and measure the expected command-token reduction [determinism-20261115T050622-jay-flowers].
- If a gate tool already computes routing, invoke it unconditionally at the gate and branch on its structured result [determinism-20261115T021509-jay-flowers]. In `harden-spec-review-gate`, a prose state check before the relay would make `gate_paused: false` unreachable during correct execution and let a mis-evaluating orchestrator bypass the tool entirely [determinism-20261115T021509-jay-flowers].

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
- Static source discovery must distinguish code from examples in comments and strings and cover supported entry idioms: `tool-inventory.ts` listed `instruction-lint.ts` because a comment mentioned `import.meta.main`, and a test pinned the accidental result [determinism-20261108T180810-jay-flowers]. Use a code-aware scan such as `skipNonCode` so rewording a comment cannot change review evidence [determinism-20261108T180810-jay-flowers].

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
- Recount instruction lines after the final review fix and update every citing artifact: PR #944 carried “589 -> 598 lines (+9)” in the proposal, tasks, and changelog, but the final file had 599 lines and the net diff was +10 (+15/-5) [determinism-20261103T210017-jay-flowers].
- A prose-to-tool OpenSpec change MUST include a named DE-007 task in `tasks.md` covering the registration surface with input-schema parity, the documented output shape, and write-to-read round-trips [determinism-20261029T172409-jay-flowers, issue-triage-20261102T013220-jay-flowers]. Use the `spawn-subtask-classification-params` task 3.3 wording and adapt its layer pointers; dispersed per-tool checks, as in `extend-fetch-pr-review-context`, do not satisfy the authoring-time audit requirement [determinism-20261029T172409-jay-flowers]. Test actual registration rather than inferring it from implementation: #732 showed that the `@opencode-ai/plugin` `tool()` helper silently ignores non-Zod argument shapes [issue-triage-20261102T013220-jay-flowers]. Use plugin tests to demonstrate behavioral parity, not assertions that merely repeat the old prose [determinism-20261102T033521-jay-flowers].
- When a tool-derived field replaces an agent-supplied value, add a negative seam test that sends a decoy and checks the durable read-back: `uf-workflow.test.ts` supplies `phase.remaining_ms: 1` and checks that `get_progress` returns the registry-derived `440_000` instead [determinism-20261116T140937-jay-flowers].
- When numeric limits are defined by reference to another module, pin the referenced bound at the dependent seam: import the schema only in the depending module's test, assert parsing the derived constant succeeds, and assert parsing the constant plus one fails [determinism-20261029T134605-jay-flowers]. For RD-FR-028, this checks the `TimeoutSchema`/`validateTimeout` ceiling of `1_800_000` milliseconds without importing Zod into the pure production derivation; a transitive `.max()` check tests the plugin input surface, not whether the referenced ceiling drifted [determinism-20261029T134605-jay-flowers].
- When task section numbers drift, use named calls as locators: in `uf.triage-issue.md`, both `dispatch_review_runs` and the no-provenance `consolidate_dispatch` retrieval are in Section 2.3, with finalization in Section 4.6 [forward-aggregate-correlation-id-20261030T211521-jay-flowers]. For RD-CF-001, extract and diff the D5 transient/permanent failure bullets against `uf.review-pr.md` to check byte parity; mirror `normalizeCommandText` by lowercasing and joining whitespace, then run the targeted Go contract tests if later tasks own the broader refresh [forward-aggregate-correlation-id-20261030T211521-jay-flowers].
- When a new command step must run after one action and before another, insert it physically between them rather than appending it as a sibling heading [determinism-20261208T143617-jay-flowers]. In PR #1402, `5a. Review Thread Resolution` was appended after `5. Finalize Dispatch`, which already contained lesson storage, even though the new step required running before lesson storage [determinism-20261208T143617-jay-flowers]. Before moving or demoting a heading, search for inbound section-number references and distinguish live command and current spec references from archived references to earlier file states [determinism-20261208T143617-jay-flowers].
- When an authoritative signal changes, grep for the old authority language across preambles, guards, and mirrors, not just the rewritten step; PR #745 changed `/uf.unleash` to artifact-first resume in Step 2 while its opening SESSION-RESUME GUARD still declared checkpoint state authoritative [intent-drift-20261017T124835-jay-flowers].
- When an enumeration changes, sweep all count-derived prose and derive the enumeration from the canonical source rather than updating a hardcoded count [governance-drift-20261102T000211-jay-flowers]. In #824, the constitution-check agent embedded the old cardinality in its loop, repeat marker, summary count, and ALIGNED criterion, allowing a verdict that omitted Principles V and VI; the procedure should derive its iteration set from the organization constitution's Core Principles section [governance-drift-20261102T000211-jay-flowers].
- Update consuming branch tables when a tool adds an output enum value, even if broader consumer changes are deferred [determinism-20261115T110015-jay-flowers]. In the compaction-storm change, `uf_delegate_command` could emit `TimeoutKind` value `storm` on retryable `context_thrash` with a resume envelope, but `uf.run-pipeline-plan.md` covered only `idle`, `wall_clock`, and `budget`, leaving the orchestrator to improvise between resume and blocked-item handling; the existing budget-as-wall-clock row shows how to add a one-line mapping [determinism-20261115T110015-jay-flowers].
- Test twin version pins by reading the Make `?=` default and the workflow YAML literal and asserting equality; a “keep in sync” comment cannot prevent CI and local tests from using different dependency trees after a one-sided bump [determinism-20261106T200303-jay-flowers].
- For DE-004, name the measurement base and paste the final-head instruction linter's JSON totals and complete per-file line/token rows, including load-token data and small convention or persona edits [determinism-20261106T211231-jay-flowers, determinism-20261108T213307-jay-flowers, determinism-20261110T151951-jay-flowers, determinism-20261110T165505-jay-flowers]. Rerun after the final instruction edit: PR #959 retained mid-branch persona counts after hardening grew both files, while PR #1007's published endpoints did not reproduce against the PR base even though the net line and token deltas matched [determinism-20261108T213307-jay-flowers, determinism-20261110T151951-jay-flowers, determinism-20261110T165505-jay-flowers]. When endpoints disagree, verify the net change and the named base rather than accepting matching deltas as proof that the absolute counts reproduce [determinism-20261110T151951-jay-flowers, determinism-20261110T165505-jay-flowers].
- For wording-only lint remediation that changes no procedure, review changed-line IL-040/IL-041/IL-042 hints and collect DE-004 size evidence; warning-count reductions are not a substitute for the line and token totals and per-file rows [determinism-20261109T212633-jay-flowers].
- Check checkout state before trusting empty evidence: a base-side checkout can yield an empty `delta.files` and an empty seam list even when the caller's diff changes instruction files [determinism-20261110T152117-jay-flowers]. In that case, scope from the caller's diff, use its changed-files counts, and disclose the limitation rather than reporting that no instruction files changed [determinism-20261110T152117-jay-flowers].

### Shared procedures and durable loop state

- A shared procedure's exclusion is enforceable only if every entry gate applies the filter or supplies enough information to apply it [command-prose-20261024T160644-jay-flowers]. In PR #815, the phase verdict structurally distinguished change-caused failures and Step 6 stated the branch-caused filter, but quick-tier pre-flight routed on any failure without a classification step or checkpoint inventory, so it could not enforce the exclusion of pre-existing and environmental failures as written [command-prose-20261024T160644-jay-flowers].
- Persist bounded retry counts in durable checkpoint state and have resume read that state, or a total cap turns into a per-session allowance [workflow-state-management-20261025T125927-jay-flowers]. Use the `/uf.unleash` Step 4 review counter as precedent and pin the storage and resume wiring alongside the cap in drift tests, keeping the scaffold mirror byte-identical [workflow-state-management-20261025T125927-jay-flowers].
- A resume hint is no longer merely advisory when command prose prescribes when to relay it, a once-only retry bound, a fallback anchor, and stop conditions; that fixed chain belongs in the delegation tool under DE-005 [determinism-20261116T110222-jay-flowers]. Follow the `post_feedback_replies` pattern of taking composed text as input while the tool owns retry, failure-stop, and ordering, and amend the spec's command-prose requirement in the same change [determinism-20261116T110222-jay-flowers].
- Selecting the latest envelope from the current phase's own delegations, with existence checks and a prohibition on reaching back to earlier phases, is DE-001 mechanical instruction, not simple parameter threading [determinism-20261116T110224-jay-flowers]. Derive the value in the consumer at call time, as in `resolveInheritedBudget`, or persist it when computed for the consumer to read after resume [determinism-20261116T110224-jay-flowers].
- If a gate's checkpoint also claims completion, use a separate budget-only step that resume detection does not consume; pin both the step name and a completion-separation phrase such as “ONLY completion” [workflow-state-management-20261025T185042-jay-flowers]. PR #815 used phase data, `quick-fix-budget`, and Step 6 data for gates with different resume roles; review caught both silent stripping of undeclared phase fields and the risk that writing a budget to `quick-pre-flight` would falsely claim completion [workflow-state-management-20261025T185042-jay-flowers]. Where between-step work is judgment-free, prefer a DE-005 tool-owned counter to bookkeeping distributed across gate prose [workflow-state-management-20261025T185042-jay-flowers].
- Route live and persisted reads of the same mutable registry through one snapshot function so both expose the same shape and derived values [determinism-20261116T013610-jay-flowers]. In issue #1125, `foldProbeObservations` and `registeredProbeCounters` share `snapshotCounters`, including the observation-order tie-break for `stormSessionID`, and tests assert equality across both read paths [determinism-20261116T013610-jay-flowers].

### Tool-contract split

- Graduating a prose rule into a tool contract splits validation: the input schema owns
structural cross-field rules (mutual exclusion, conditional presence) failing as
generic INVALID_INPUT; execute() owns greppable failure codes with remediation text
(SKILL_REFERENCE_REQUIRED, SKILL_NOT_FOUND). References resolve to canonical form
before audit trails persist (resolved value, never raw input), and child spawns gate
behind all validation — a rejected call costs one round-trip and zero child sessions
(delegation-skill-enforcement D2/D3/D5; DE-008 fail-closed).
- A reference-based gate spec must name the persisted record the validator can actually read; the unbound-force tool factories receive only `exec` and `cwd`, so session context and delegation input cannot prove that a reference names a recorded decision [determinism-20261115T193019-jay-flowers]. Specify the read-side handoff as well as the write: the recording tool returns the stamped `decision_id`, and the orchestrator or relay surfaces it to the delegated caller so no agent has to read a record file to construct the reference [determinism-20261115T215306-jay-flowers]. When owner lookup confirms a genuinely new tool, verify how its consuming decision point obtains that input as rigorously as the write-side contract [determinism-20261115T215306-jay-flowers].
- Same-named inputs differ across tools: plan_review_dispatch takes changed_files as
{path, additions, deletions} objects; dispatch_review_runs takes a pre-formatted string
plus required diff_path. Templates verify each input against that tool's zod schema
(issue #763: first-call validation failures from a carried-forward description);
instructed tool calls are checked against plugin source, never session-surfaced schemas.
- Verify a producer's actual result interface before approving an extraction spec, and specify artifact renames as tool-internal mappings: `post_feedback_replies` returns `issue_number` and `issue_url` in `ReplyItemResult`, not the artifact names `filed_issue_number` and `filed_issue_url` that FTA-FR-001 originally listed [determinism-20261115T182216-jay-flowers]. Enumerate the join key on both input lists: FTA-FR-001 required binding by `comment_id` but omitted it from the reply-result field list even though `ReplyItemResult` already exposed it [determinism-20261115T191957-jay-flowers]. If a closed output schema forbids the input-only key, specify that rendering strips it [determinism-20261115T191957-jay-flowers].
- When documenting a tool-enforced constraint such as a 512-character `maxLength`, grep the command for every occurrence of the field and annotate every composition site, including sibling-tool templates that inherit the same contract by reference [delegation-contracts-20261103T164615-jay-flowers]. If a template is intentionally unchanged, say so in the changelog so reviewers can find and assess that decision [delegation-contracts-20261103T164615-jay-flowers].
- For per-code failure envelopes, assert exact equality between the exported code list and handling bullets in every consuming command copy; the #965 test reads Section 1.2.1 in both copies and compares it with `CHECKOUT_PR_HEAD_ERROR_CODES`, catching omissions and impossible documented errors [determinism-20261109T202715-jay-flowers].
- Compute failure-envelope classification from structured state inside the delegation tool under DE-006: in PR #1206, `uf_delegate_command` marks a command-path `MessageAbortedError` retryable exactly when delegate resume state is readable, uses `REPORT_RECOVERY_CODES` for pure error-code routing, and exposes `final_text`, `final_text_source`, `report_diagnostics`, and `resume` so the caller only judges whether to re-delegate [determinism-20261125T182604-jay-flowers]. Test both expected field values and field absence on unrelated paths such as timeout failures, and round-trip persisted progress state to verify the full resume payload [determinism-20261125T182604-jay-flowers].
- Argument arrays protect only the tool's own calls, so validate any returned value that a downstream shell template still interpolates before emitting a success envelope [determinism-20261109T202726-jay-flowers]. The `checkout_pr_head` tool fails closed with `UNSAFE_PUSH_TARGET` for refs outside the allowed character set or remotes that are neither plain names nor userinfo-free HTTPS URLs, because the command still interpolates `HEAD_REMOTE` and `HEAD_MERGE_REF` [determinism-20261109T202726-jay-flowers].
- In spec review, DE-008 applies when a change adds or edits delegation instructions or explicitly plans delegation calls, not to ordinary implementation checklists in `tasks.md` [determinism-20261115T003411-jay-flowers]. The fail-closed, audited carrier is the delegation call: `uf.unleash` classifies before calling `uf_delegate_command` or `replicator_forge_spawn_subtask` and passes `task_classification` plus `skill` or `skill_absent_reason` [determinism-20261115T003411-jay-flowers]. If a deterministic task has no repo tool, pass the owner-lookup search and result to the author as evidence for a substantive `skill_absent_reason` [determinism-20261115T003411-jay-flowers].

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

## Open Conflicts

- **How much of a hybrid confirmation gate must be extracted?** One review classified the combined predicate as judgment when it tested both a commit match and whether findings had materially changed; it treated the inline comparison as permissible and a tool-provided commit-match flag as opportunistic migration [determinism-20261114T231830-jay-flowers]. Other reviews classified the gate's fixed filtering, prior-review selection, SHA comparison, and routing as a mechanical core that must move into `resolve_review_mode` or a sibling, even when the semantic finding-set comparison remains in prose or is supplied as a validated judgment input [determinism-20261114T235818-jay-flowers, determinism-20261115T050620-jay-flowers].
- **Is the finding-set comparison itself mechanical?** One account leaves matching prior and current findings to assess material change as the semantic judgment left in prose [determinism-20261114T235818-jay-flowers, determinism-20261115T050620-jay-flowers]. Another treats stale-versus-duplicate classification, including the resolved/new/severity diff, as a pure function of structured inputs and assigns both the branch and diff to the tool, with prose limited to presentation and recommendation [determinism-20261115T012134-jay-flowers, determinism-20261115T050622-jay-flowers].
