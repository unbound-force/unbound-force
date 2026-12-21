---
topic: instruction-clarity
tier: draft
compiled_at: 2026-12-21T09:22:19Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - instruction-clarity-20261115T003735-jay-flowers
  - instruction-clarity-20261115T012135-jay-flowers
  - instruction-clarity-20261115T060235-jay-flowers
  - instruction-clarity-20261115T170035-jay-flowers
  - instruction-clarity-20261115T170037-jay-flowers
  - instruction-clarity-20261125T040023-jay-flowers
  - instruction-clarity-20261207T174357-jay-flowers
  - instruction-clarity-20261207T225536-jay-flowers
  - agent-guidance-20261030T212244-jay-flowers
  - council-evals-20261214T203322-jay-flowers
  - determinism-20261115T052503-jay-flowers
  - determinism-20261116T080003-jay-flowers
  - determinism-20261116T113925-jay-flowers
  - determinism-20261116T190953-jay-flowers
  - determinism-20261124T200428-jay-flowers
  - determinism-20261125T040020-jay-flowers
  - determinism-20261125T043706-jay-flowers
  - determinism-20261207T001243-jay-flowers
  - determinism-20261207T034707-jay-flowers
  - determinism-20261214T205130-jay-flowers
  - instruction-authoring-20261207T225534-jay-flowers
  - instruction-clarity-20261214T211847-jay-flowers
  - instruction-clarity-20261217T154437-jay-flowers
  - instruction-consistency-20261124T221203-jay-flowers
  - instruction-quality-20261125T002209-jay-flowers
  - instruction-quality-20261125T213702-jay-flowers
  - instruction-quality-20261125T213703-jay-flowers
  - instruction-quality-20261206T231340-jay-flowers
  - instruction-quality-20261206T231409-jay-flowers
  - instruction-quality-20261214T195647-jay-flowers
  - instruction-quality-20261214T195648-jay-flowers
  - instruction-quality-20261215T142558-jay-flowers
  - instruction-quality-20261215T200611-jay-flowers
  - instruction-quality-20261216T185434-jay-flowers
  - issue-triage-20261102T013213-jay-flowers
  - issue-triage-20261102T023539-jay-flowers
  - issue-triage-20261102T033551-jay-flowers
  - issue-triage-20261102T033621-jay-flowers
  - issue-triage-20261102T034051-jay-flowers
  - issue-triage-20261102T034055-jay-flowers
  - issue-triage-20261102T041006-jay-flowers
  - issue-triage-20261102T041014-jay-flowers
  - issue-triage-20261102T043644-jay-flowers
  - review-dispatch-20261124T221201-jay-flowers
  - review-dispatch-20261216T200332-jay-flowers
  - untrusted-input-20261115T052505-jay-flowers
  - instruction-clarity-20261218T191752-jay-flowers
  - instruction-clarity-20261218T191754-jay-flowers
  - instruction-clarity-20261218T191755-jay-flowers
  - instruction-quality-20261218T194847-jay-flowers
  - instruction-quality-20261218T213115-jay-flowers
---

# instruction-clarity

## Preserve branch meaning when extracting tool logic

Moving a branch qualifier into a tool filter can make a `null` result ambiguous: the tool may return no match because the underlying condition was not met or because a different condition was met [instruction-clarity-20261115T003735-jay-flowers]. Route each cause to the sibling branch that owns it rather than treating every `null` as permission to take the default action [instruction-clarity-20261115T003735-jay-flowers]. In `/uf.review-pr` Step 8a, `select_prior_review` returned `null` for a prior review with a different verdict, and the fallback sent the agent straight to posting in Step 8c instead of through the required different-verdict gate [instruction-clarity-20261115T003735-jay-flowers].

When branch headings restate a defined classification, make their predicates exact logical complements and preserve qualifiers such as “materially” [instruction-clarity-20261115T012135-jay-flowers]. Substituting “findings unchanged” for “findings have not materially changed” can leave findings that changed only immaterially without a matching branch, allowing agents to route the same state differently [instruction-clarity-20261115T012135-jay-flowers].

Split hybrid classifications at the tool boundary: put commit ID equality, extraction of prior findings, and computation of resolved, new, and severity deltas in a tested tool that returns structured evidence; leave the materiality threshold and human gate in prose [determinism-20261115T052503-jay-flowers]. Extend the existing light-check owner, `resolve_review_mode`, for the full review path rather than asking the agent to recompute the evidence; use issue #1055, where a stale same-verdict review was mistaken for a duplicate and a gate recommendation was auto-accepted at 0.44 confidence, as the regression case [determinism-20261115T052503-jay-flowers]. If that classification still consumes untrusted review text in prose, add the data-not-instructions marker at the consumption point now; deterministic extraction can subsume the marker there later, but is not a prerequisite for fixing it [untrusted-input-20261115T052505-jay-flowers].

When a branch filters findings by category, surface those findings in the compact `consolidate_dispatch` result so the agent need not page through `read_dispatch_artifact` and filter manually [determinism-20261124T200428-jay-flowers]. Protect branch-driving data such as `intent_deviation_findings` and `intent_deviation_exit` from silent byte-budget drops: keep a routing scalar that is never dropped or signal truncation explicitly, so missing evidence cannot be mistaken for a negative result [review-dispatch-20261124T221201-jay-flowers].

## Make tool calls and outcomes explicit

Write the complete positive invocation first, with its arguments and ordering requirements, then add any negative guard such as “do not write the call as text” [instruction-clarity-20261115T060235-jay-flowers]. When replacing “Present” with “Call,” re-anchor positional phrases rather than leaving them attached to the old wording [instruction-clarity-20261115T060235-jay-flowers]. In unbound-force PR #1092, inserting the guard between “Call the `question` tool” and its options left both the options and “below the printed text” ambiguously attached [instruction-clarity-20261115T060235-jay-flowers].

Give unconditional tool calls an explicit failure path as well as branches for successful outputs [instruction-clarity-20261115T170035-jay-flowers]. A direction to branch only on `gate_paused` does not say what to do when the tool errors, even if the tool never returns `gate_paused:false` on error [instruction-clarity-20261115T170035-jay-flowers]. Follow the surrounding command’s failure convention: emit the error and stop, or route to the blocked path [instruction-clarity-20261115T170035-jay-flowers].

Match a failure-envelope branch against the emitting tool’s full code space: follow the command’s established grammar by naming the exact code and retryable flag, then state the fallback for every other code [instruction-clarity-20261218T191754-jay-flowers]. In PR #1594, `/uf.finale` step 7 let `CI_POLL_TIMEOUT` proceed to step 8, but a generic “failure envelope” label could extend that action to `GH_CLI_ERROR`, which is also retryable but leaves the check state unknown, not pending [instruction-clarity-20261218T191754-jay-flowers]. `uf_finale_ci_poll` also emits the non-retryable `INVALID_PR_NUMBER`, `PR_NOT_FOUND`, and `CI_POLL_ERROR` codes; any envelope other than the handled timeout follows the command guardrail: stop with context and options [instruction-clarity-20261218T191754-jay-flowers].

When a new branch reaches prescribed output, check every downstream template for fields whose values the branch changes, and add the new rendering beside the existing variants [instruction-clarity-20261218T191755-jay-flowers]. In PR #1594, the `CI_POLL_TIMEOUT` path reached `/uf.finale` step 9 with checks still pending, but the summary hardcoded “**Checks:** passed” except for the Option-4 merge-conflict skip [instruction-clarity-20261218T191755-jay-flowers]. Without a pending-at-timeout variant, an agent could print a false “passed” directly above “Next: gh pr merge --rebase --delete-branch” or invent its own wording [instruction-clarity-20261218T191755-jay-flowers].

Check refusal descriptions against the tool’s actual evaluation order, especially for mixed inputs [instruction-clarity-20261115T170037-jay-flowers]. Because `evaluateSpecReviewGate` checks pause before apply, a pause takes precedence in a set containing both; either state that precedence or describe only the single-kind outcomes the tool guarantees [instruction-clarity-20261115T170037-jay-flowers]. Routing on the refusal actually returned limits the damage, but inaccurate prose can still lead agents to plan for the wrong outcome or reshape the inputs [instruction-clarity-20261115T170037-jay-flowers].

Check every response field named in prose against the registered tool and pin it in a golden output-shape test [determinism-20261116T190953-jay-flowers]. Prefer a self-contained result that echoes submitted judgment products when callers need to record them; `create_child_issue` did not echo `title`, so PR #1169 corrected the command to take it from the confirmed child-issue list instead [determinism-20261116T190953-jay-flowers].

Derive override wording from the tested truth table, not from a generic claim that a boolean overrides policy [instruction-quality-20261216T185434-jay-flowers, review-dispatch-20261216T200332-jay-flowers]. In PR #1562, omitting `augment` follows `risk_augmentation.enabled`, explicit `false` suppresses matrix-enabled augmentation for one plan, and explicit `true` cannot enable it against a disabled matrix; the plan can therefore report `augmentation_requested: true` with no augmented runs [review-dispatch-20261216T200332-jay-flowers]. State the suppress-only contract once and align the skill’s input table, plan contract, and schema comments with it [instruction-quality-20261216T185434-jay-flowers, review-dispatch-20261216T200332-jay-flowers].

For a `## User Input` block carrying `$ARGUMENTS`, define the parser’s behavior for a supplied argument, empty input, flags alone, unknown content, and the unsubstituted literal a resume guard can read from disk [instruction-quality-20261215T200611-jay-flowers]. Enforce unknown-token handling in the parsing grammar rather than leaving it to downstream steps [instruction-quality-20261215T200611-jay-flowers].

## Scope summaries to the procedures they cover

Check each mode-specific summary rule against the phase bodies it covers, and apply it only to the commands those phases actually direct [instruction-clarity-20261125T040023-jay-flowers]. A blanket rule to run every command from `root` conflicts with a baseline procedure that changes into `/tmp/preflight-baseline-*`; running the baseline from the wrong root can make it mirror the branch, misclassify branch-caused failures as pre-existing, and let the soft gate pass [instruction-clarity-20261125T040023-jay-flowers]. Where the procedure differs, narrow the summary rule and defer explicitly to the phase, for example with “see Phase 4a,” rather than restating it [instruction-clarity-20261125T040023-jay-flowers].

When several sites depend on a mechanical applicability condition, have a context tool return a boolean and reference the same field at each site [instruction-clarity-20261214T211847-jay-flowers, determinism-20261214T205130-jay-flowers]. If the condition is still in prose, repeat it exactly or quote its defining label: PR #1534 used the presence of `internal/scaffold/assets/` in one place and “in the uf repository itself” in another, making it possible for a fork to skip the stray-file check and for `uf_finale_stage` to stage a forbidden file [instruction-quality-20261214T195647-jay-flowers, instruction-clarity-20261214T211847-jay-flowers]. Keep one decision-point example and add the DE-007 seam checks, including a negative case that proves applicability comes from the tool [determinism-20261214T205130-jay-flowers]. Give every result exactly one action: apply, skip, or stop and escalate; for unresolved applicability of a non-negotiable rule, saying that `PROBE_ERROR` means “the check did not run” is not enough to prevent a fail-open decision [instruction-quality-20261215T142558-jay-flowers].

Treat operating mode as an applicability condition: when adding a second mode, grep the entire file for claims that assumed the original mode and qualify each one, including descriptions and doctrine that readers encounter before the procedure [instruction-clarity-20261218T191752-jay-flowers]. In unbound-force PR #1594, `/uf.run-pipeline-plan`’s Delegation 2 described an unattended run in which automatic answers let the child commit, push, open the PR, and return to `main`, while the Description still said the human completes the finale interactively and Direct Human Gate Surfacing still said the delegation wedges at the gate until timeout [instruction-clarity-20261218T191752-jay-flowers]. Define both mode labels at first use, repeat the same pair verbatim at every site, and replace or explicitly equate any pre-existing synonym [instruction-quality-20261218T213115-jay-flowers]. The same PR used “attended” in the Description, Direct Human Gate Surfacing, and the paused-exits clause but “interactive” in the expected outcome; only “unattended” was defined, leaving readers to guess whether the outcome also covered a human reachable through the orchestrator’s pause relay [instruction-quality-20261218T213115-jay-flowers].

Describe a delegated human gate by its actual options, not as confirmation of a default: on a fork, `/uf.finale` asks the user to choose the upstream parent or fork origin, so an orchestrator must not describe the parent as mandatory [instruction-quality-20261214T195648-jay-flowers]. When removing the name of an actor that controls a fallback, re-key the fallback to an observable outcome; after PR #1563 replaced the dispatcher’s name with “automation,” the actionable condition was whether a learnings PR had appeared for the checkout, not whether anonymous automation was present [instruction-clarity-20261217T154437-jay-flowers].

## Match execution windows to document order

In a template executed in reading order, place a gated sub-flow inside the sequence that owns it, at the point where its stated prerequisites and timing are satisfied [instruction-clarity-20261207T174357-jay-flowers, instruction-clarity-20261207T225536-jay-flowers]. After inserting a lettered subsection or step, audit existing references to the parent number: “ends the run at Section 4.6” and “After Section 4.6” no longer identify a precise stopping point or transition once new subsections are added [instruction-clarity-20261207T174357-jay-flowers].

In unbound-force PR #1402, the new `uf.review-pr` §5a required the agent to run it after `consolidate_dispatch` succeeded and its artifact had been read, but before lesson storage; §5a appeared after §5, which had already directed the agent to store lessons [instruction-clarity-20261207T225536-jay-flowers]. An agent reading in order had to go back and interleave the steps, run the sub-flow outside its stated window, or skip it; skipping silently dropped council-path thread resolution (RTH-FR-001/003) [instruction-clarity-20261207T225536-jay-flowers]. Move the sub-flow to the point its timing names, as the light-check sibling in §3.12 item 4 does, or revise the stated window to match the actual position, and apply the same edit to the byte-identical scaffold mirror [instruction-clarity-20261207T225536-jay-flowers].

Treat an impossible execution window as a reproducibility failure in the template, even if the sub-flow itself is deterministic [instruction-authoring-20261207T225534-jay-flowers]. When renumbering, grep the repository for live references to the old section number; historical CHANGELOG and archived specification references can retain the numbers that described past states [instruction-authoring-20261207T225534-jay-flowers].

## Give tools the whole mechanical procedure

Under DE-001, fixed parsing, existence checks, Git choreography, enumeration, and rendering belong in executable tools; judgment such as deciding whether an existing test table covers the same kind of assertion belongs in prose [issue-triage-20261102T041006-jay-flowers]. Apply DE-005 to the whole chain, including apparently small handoffs: forwarding `acquire_intent_context` output unchanged into `dispatch_review_runs` is still mechanical, so the dispatch tool should acquire that context internally as it already does for sibling evidence [determinism-20261124T200428-jay-flowers].

A single bounded retry is also a chain when the first call’s structured failure determines the next call [determinism-20261116T113925-jay-flowers]. In PR #1157, the executor already had the original prompt, retryable classification, and resume hint; it should own the one retry on a retryable timeout, carry the hint or use checkbox state when the hint is absent, stop on a second timeout or any non-retryable or non-timeout failure, and record retry provenance in the result [determinism-20261116T113925-jay-flowers]. Specify that behavior in requirements instead of requiring command prose to relay `files_modified` and `tasks_completed` [determinism-20261116T113925-jay-flowers].

Keep judgment products at the tool boundary and derive the rest inside the tool: for the PR #1402 thread-resolution chain, accept the chosen comment IDs but derive the authenticated login and automation allowlist internally [determinism-20261207T001243-jay-flowers]. If callers are always told to pass `automation_allowlist: [prior_review_author]`, the allowlist is a derivation, not an independent input; an empty default changed the guard by classifying a User-typed prior reviewer as human and blocking all resolution [determinism-20261207T034707-jay-flowers]. Fix every call site, including both the light-check and council paths, and sync the canonical command with its byte-identical scaffold mirror [determinism-20261207T001243-jay-flowers].

Structured output is not enough when a report line is prescribed: DE-003 requires the tool to render the final string in the same increment, and the command to insert it verbatim [determinism-20261125T040020-jay-flowers, determinism-20261125T043706-jay-flowers]. Look for placeholders populated entirely from one result, check tool ownership of the line itself, and pin rendered fields such as `provenance_line` and `not_run_line` in golden output-shape tests [determinism-20261125T040020-jay-flowers]. Classify rendering as mechanical in the design, not just fetching, verification, and choreography [determinism-20261125T043706-jay-flowers]. If a new path already gets rendered exit text from `consolidate_dispatch`, update any universal rule requiring `format_unleash_exit` so the agent neither renders twice nor reconstructs the inputs [instruction-consistency-20261124T221203-jay-flowers].

Verify a DE-001 extraction on three surfaces: the CHANGELOG’s DE-004 delta must match `instruction-lint --json --base <ref> --changed` exactly; `node .opencode/lib/tool-inventory.ts --seams --base <ref> --json` must report the new tool with `missing: []` for its DE-007 registration, output-shape, and round-trip checks; and the command must retain exactly one rendered-output example at the decision point under DE-002 and direct verbatim printing under DE-003 [determinism-20261116T080003-jay-flowers]. In issue #1022, the extraction also absorbed the terminal `clear_progress` call via a dependency hook and schema-validated the submitted triage judgments, using `superRefine` to fail closed on a mismatched join [determinism-20261116T080003-jay-flowers].

## Keep shared instructions and their consumers aligned

Designate a canonical surface for duplicated guidance, and make every command, AGENTS.md block, and scaffolded copy either match it verbatim or point to it with clear scope [agent-guidance-20261030T212244-jay-flowers]. Grep for the canonical wording and flag partial paraphrases: the sibling-evidence commands each captured only part of the failure mode described by FA-005, and some copies were only pattern-linked, not drift-tested [agent-guidance-20261030T212244-jay-flowers].

Treat a numeric default quoted in instruction prose as a synchronized copy of a code-owned constant: a test that pins the prose verifies its presence, not its accuracy [instruction-quality-20261218T194847-jay-flowers]. Before shipping the claim, verify that the owning suite pins the actual default and that invariant tests tie it to every budget the prose says can accommodate it [instruction-quality-20261218T194847-jay-flowers]. In PR #1594 for issue #1577, the 25-minute finale wall clock was justified by the 15-minute `uf_finale_ci_poll` default, but every poll test set `timeoutMinutes: 1`, leaving the `?? 15` fallback untested [instruction-quality-20261218T194847-jay-flowers]. The idle-abort horizon, `idle_timeout + IDLE_DEFERRAL_CAP_MS`, could still be tuned within the spec to 10 minutes, letting an idle abort interrupt the 15-minute watch despite the longer wall clock [instruction-quality-20261218T194847-jay-flowers].

When changing a governance mandate in AGENTS.md, update the convention-pack rule that restates it and the deployed mirror in the same change; PR #1228 left MP-008 mandating specs for changes that the new tier rubric no longer assigned to a mandatory tier [instruction-quality-20261125T213702-jay-flowers]. Compare the repository’s section with the `uf.agent-brief` verbatim template and check dependent paragraphs: the old “Exempt” paragraph survived in AGENTS.md after its object was removed and could be read as exempting changes from CI and review [instruction-quality-20261125T213703-jay-flowers].

When a tool takes over a shared skill’s protocol, audit the skill’s Consumers table, paths that never invoke the new owner, and Result Format sections that depended on the old procedure [instruction-quality-20261125T002209-jay-flowers]. The review-context migration left an old acquisition procedure in `uf.review-pr`, no acquisition owner on a non-dispatch tier of `uf.address-feedback`, and a Linked Issues section with no producer [instruction-quality-20261125T002209-jay-flowers]. Update skills as well as commands: stale directions to provide context explicitly can override `dispatch_review_runs`’s internal acquisition when explicit input wins [review-dispatch-20261124T221201-jay-flowers].

Keep execution-time section references within the command the agent actually loads, and re-derive copied preconditions for the local actor [instruction-quality-20261206T231409-jay-flowers]. In PR #1402, the reviewer-ownership equality was valid in `uf.review-pr` but made the `uf.address-feedback` backstop’s confirmation unreachable: the runner was the PR author and candidate threads were authored by reviewers [instruction-quality-20261206T231409-jay-flowers]. Before reusing an artifact name, grep for its existing referents; distinguish scored council scenarios under `.eval/council/<name>/` from the council-exercising fixtures under `.eval/fixtures/` that `make eval` runs [instruction-quality-20261206T231340-jay-flowers].

## Distinguish scoring data from agent instructions

Council answer-key patterns are scoring data consumed by the pinned `.eval/score.sh` driver; a key-only tightening changes neither agent instructions nor tool code, so instruction-lint and tool-inventory should show no affected files or seams, while `make eval-scenarios` validates key schema, presence probes, and planting anchors in CI [council-evals-20261214T203322-jay-flowers]. Prefer all-of groups that capture distinct parts of the defect mechanism and use word boundaries for substring-prone tokens such as `race`, which otherwise matched “traceable” [council-evals-20261214T203322-jay-flowers]. The tightened U1 key requires ref resolution, a per-artifact loop, and commit drift together; U2 requires Glob’s discarded error plus a suppression verb, rather than broad matches that credited unrelated `StampArtifacts` findings [council-evals-20261214T203322-jay-flowers].

## Verify instruction-change proposals against the current repository

Read the whole tracking issue, including comments, before issuing a governance verdict: a member follow-up on issue #714 superseded its spec bypass by routing the work through Speckit spec #799 under umbrella #797, and corrected the plugin pin from 1.4.10 to 1.19.0 [issue-triage-20261102T023539-jay-flowers]. Check current HEAD and change history for cited delegation, line counts, inline blocks, and skill loading before validating an old refactor proposal [issue-triage-20261102T033551-jay-flowers, issue-triage-20261102T033621-jay-flowers]. Issue #658 proposed a leaner intermediary after direct dispatch had already removed the review driver; issue #662 proposed extracting an inline prompt that reviewer fan-out had already eliminated [issue-triage-20261102T033551-jay-flowers, issue-triage-20261102T033621-jay-flowers]. If the proposed intermediary would only drive a judgment-free sequence, prefer an intent-level tool over a smaller driver [issue-triage-20261102T033551-jay-flowers].

For a chain-collapse proposal, map the steps to DE-005 and DE-006, identify which decisions remain with the agent, verify platform limits, and phase cross-repo dependencies explicitly [issue-triage-20261102T013213-jay-flowers]. Issue #757 made that boundary checkable by leaving batch composition and conflict resolution with the agent and verifying the SDK’s lack of MCP tool invocation, directory-scoped execution, and the per-run timeout ceiling; absent a clear judgment boundary or verified constraints, a mechanical-looking proposal can still warrant NEEDS-CLARIFICATION [issue-triage-20261102T013213-jay-flowers].

For a consolidation proposal, grep tool names across commands and skills and diff the copies: actual contradictions make a stronger case than duplication alone [issue-triage-20261102T034051-jay-flowers, issue-triage-20261102T034055-jay-flowers]. In issue #663, one guardrail still mandated `dispatch_agent_run` while the command’s own procedure and shared skill called for `dispatch_review_runs`; a no-behavior-change consolidation should document the current aggregate dispatch and dual-mode `consolidate_dispatch`, not the issue’s stale tool sequence, and sync the skill’s scaffold mirror [issue-triage-20261102T034051-jay-flowers, issue-triage-20261102T034055-jay-flowers].

For proposed AGENTS.md guidance, confirm it adds judgment guidance rather than changing a protected gate, check existing convention packs for coverage, and verify cited code patterns locally [issue-triage-20261102T041006-jay-flowers, issue-triage-20261102T041014-jay-flowers]. In issue #609, TC-006 called for table-driven tests but did not say to extend a suitable existing table; AGENTS.md was the lower-maintenance home for that repo-specific judgment guidance because a convention-pack edit would also require syncing the embedded mirror [issue-triage-20261102T041006-jay-flowers, issue-triage-20261102T041014-jay-flowers]. Distinguish ambiguous requirements from open placement: issue #563 had a verifiable gap in acceptance-criteria linkage in the findings schema, so the proposal was valid even though the spec’s plan phase still had to choose where the capability belonged [issue-triage-20261102T043644-jay-flowers].
