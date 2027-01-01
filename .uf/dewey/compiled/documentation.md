---
topic: documentation
tier: draft
compiled_at: 2026-12-21T09:19:48Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-20261105T183327-jay-flowers
  - documentation-20261105T183329-jay-flowers
  - documentation-20261105T183337-jay-flowers
  - documentation-20261109T202714-jay-flowers
  - documentation-20261110T203028-jay-flowers
  - convention-packs-20261102T023804-jay-flowers
  - dependency-management-20261110T200530-jay-flowers
  - dependency-management-20261110T212421-jay-flowers
  - determinism-20261116T182123-jay-flowers
  - documentation-20261110T185017-jay-flowers
  - documentation-accuracy-20261109T194245-jay-flowers
  - documentation-consistency-20261106T180902-jay-flowers
  - documentation-drift-20261104T225831-jay-flowers
  - documentation-maintenance-20261106T201701-jay-flowers
  - documentation-pipeline-20261106T200256-jay-flowers
  - documentation-pipeline-20261110T212407-jay-flowers
  - documentation-triage-20261110T202828-jay-flowers
  - issue-triage-20261101T233556-jay-flowers
  - issue-triage-20261101T233559-jay-flowers
  - issue-triage-20261101T233601-jay-flowers
  - issue-triage-20261101T233603-jay-flowers
  - issue-triage-20261101T233616-jay-flowers
  - issue-triage-20261101T233620-jay-flowers
  - issue-triage-20261101T233624-jay-flowers
  - issue-triage-20261101T233627-jay-flowers
  - issue-triage-20261101T233829-jay-flowers
  - issue-triage-20261101T233838-jay-flowers
  - issue-triage-20261101T233841-jay-flowers
  - issue-triage-20261102T000204-jay-flowers
  - issue-triage-20261102T000206-jay-flowers
  - issue-triage-20261102T001323-jay-flowers
  - issue-triage-20261102T001324-jay-flowers
  - issue-triage-20261102T001327-jay-flowers
  - issue-triage-20261102T001436-jay-flowers
  - issue-triage-20261102T001439-jay-flowers
  - issue-triage-20261102T001441-jay-flowers
  - issue-triage-20261102T001537-jay-flowers
  - issue-triage-20261102T001541-jay-flowers
  - issue-triage-20261102T001543-jay-flowers
  - issue-triage-20261102T001546-jay-flowers
  - issue-triage-20261102T001551-jay-flowers
  - issue-triage-20261102T001555-jay-flowers
  - issue-triage-20261102T001557-jay-flowers
  - issue-triage-20261102T002922-jay-flowers
  - issue-triage-20261102T005817-jay-flowers
  - delegation-timeouts-20261218T191756-jay-flowers
  - documentation-gate-20261219T215948-jay-flowers
  - documentation-gate-20261219T233812-jay-flowers
  - issue-triage-20261102T005818-jay-flowers
  - issue-triage-20261102T005820-jay-flowers
  - issue-triage-20261102T005822-jay-flowers
  - issue-triage-20261102T005823-jay-flowers
  - issue-triage-20261102T005825-jay-flowers
  - issue-triage-20261102T010159-jay-flowers
  - issue-triage-20261102T010202-jay-flowers
  - issue-triage-20261102T010204-jay-flowers
  - issue-triage-20261102T010206-jay-flowers
  - issue-triage-20261102T010208-jay-flowers
  - issue-triage-20261102T011346-jay-flowers
  - issue-triage-20261102T011347-jay-flowers
  - issue-triage-20261102T011351-jay-flowers
  - issue-triage-20261102T011353-jay-flowers
  - issue-triage-20261102T011419-jay-flowers
  - issue-triage-20261102T011421-jay-flowers
  - issue-triage-20261102T011424-jay-flowers
  - issue-triage-20261102T011426-jay-flowers
  - issue-triage-20261102T011428-jay-flowers
  - issue-triage-20261102T011435-jay-flowers
  - issue-triage-20261102T011437-jay-flowers
  - issue-triage-20261102T011438-jay-flowers
  - issue-triage-20261102T011441-jay-flowers
  - issue-triage-20261102T011442-jay-flowers
  - issue-triage-20261102T011445-jay-flowers
  - issue-triage-20261102T013343-jay-flowers
  - issue-triage-20261102T013345-jay-flowers
  - issue-triage-20261102T013351-jay-flowers
  - issue-triage-20261102T013353-jay-flowers
  - issue-triage-20261102T013358-jay-flowers
  - issue-triage-20261102T013400-jay-flowers
  - issue-triage-20261102T013441-jay-flowers
  - issue-triage-20261102T013443-jay-flowers
  - issue-triage-20261102T013450-jay-flowers
  - issue-triage-20261102T013510-jay-flowers
  - issue-triage-20261102T013515-jay-flowers
  - issue-triage-20261102T014940-jay-flowers
---

# documentation

## Verify reference ranges against validators

Derive each parameter’s documented range from the validator that enforces it, checking each bound separately rather than inferring it from a default or a sibling parameter [documentation-20261105T183327-jay-flowers, documentation-20261105T183329-jay-flowers, documentation-20261105T183337-jay-flowers].

In PR #950, `docs/configuration.md` incorrectly gave `uf_delegate_command`’s `timeout` the same 60,000 ms floor as `idle_timeout`, even though `timeout` accepts positive integers up to its ceiling and the tests successfully pass `timeout: 5` [documentation-20261105T183327-jay-flowers, documentation-20261105T183329-jay-flowers]. The spec (DT-FR-003) and design doc described ceilings only; the additional floor came from the reference table, not the contract [documentation-20261105T183329-jay-flowers]. When validation is split across clauses, check both the schema ceiling and any kind-dependent refinement; `.positive().max(N)` does not impose a separate minimum like `.min(60_000)` does [documentation-20261105T183337-jay-flowers].

Use the enforcing constant and its tests as the source of record when a tool’s self-description disagrees with reference docs [documentation-accuracy-20261109T194245-jay-flowers]. In PR #1000, the light-check conditions in the architecture and usage docs correctly excluded copied files along with added, removed, and renamed files, matching `STRUCTURAL_FILE_STATUSES` even though `resolve_review_mode`’s embedded description omitted copies [documentation-accuracy-20261109T194245-jay-flowers].

A command-contract test that pins a sentence about another component’s constant verifies that the sentence is present, not that it is true [delegation-timeouts-20261218T191756-jay-flowers]. In #1577, the 25-minute `/uf.finale` delegation wall clock was sized as the 15-minute `uf_finale_ci_poll` fallback (`args.timeoutMinutes ?? 15`, not a Zod default) plus a 10-minute buffer; the silent poll survives the 5-minute idle timeout because `IDLE_DEFERRAL_CAP_MS` (900,000 ms, tunable from 300,000 to 900,000 ms) plus `idle_timeout` exceeds the poll window [delegation-timeouts-20261218T191756-jay-flowers]. The `CI_POLL_TIMEOUT` tests all pass `timeoutMinutes: 1`, leaving the default path untested and allowing independent constant changes to bring back the failure while every suite passes, as in the gh-schema incident (#895) [delegation-timeouts-20261218T191756-jay-flowers]. When correctness depends on arithmetic across components, test the default path in its owning suite and pin bounds on tunable constants, or enforce the relationship directly by clamping the poll to the remaining delegation budget [delegation-timeouts-20261218T191756-jay-flowers].

## Refresh tracking references when issues close

When reviewing an unbound-force tool-extraction PR, collect the issues it closes from `originating_issue` in `.openspec.yaml` and closing references in the PR body, then search `docs/` for those issues and update sentences that still describe the work as pending [documentation-20261109T202714-jay-flowers]. Behavioral descriptions can remain accurate even when their tracking references go stale: PR #1002 closed #965, but `docs/usage.md` still said the issue tracked moving the `/uf.address-feedback` checkout into a tested tool [documentation-20261109T202714-jay-flowers].

When a change moves a contract from prose to tool parameters, audit related open documentation issues for descriptions of the old interface [issue-triage-20261101T233616-jay-flowers]. In #834, the Swarm delegation contract moved from subtask-description prose to fail-closed parameters on `replicator_forge_spawn_subtask`; the gate issue flagged the stale bullet in unbound-force/website#317 and asked that the existing tracker cover spawn-tool parameter parity rather than filing a duplicate [issue-triage-20261101T233616-jay-flowers, issue-triage-20261101T233620-jay-flowers].

## File the in-repo documentation issue before merge

For a user-facing change, file a documentation issue in the current repo before the PR merges; the `AGENTS.md` gate remains in force after retirement of the separate website-repo requirement [documentation-gate-20261219T233812-jay-flowers]. Internal refactoring, test-only changes, CI-only changes, and spec artifacts are exempt from the `AGENTS.md` filing requirement [issue-triage-20261102T010206-jay-flowers, issue-triage-20261102T011419-jay-flowers].

Quick-tier changes waive spec ceremony, not the documentation issue or changelog obligation, and fail-closed tool parameters can change a user-facing workflow contract even when the human-typed command stays the same [issue-triage-20261102T001541-jay-flowers, issue-triage-20261102T005817-jay-flowers]. A small procedural correction may need reference-doc updates without warranting a blog post or tutorial [issue-triage-20261102T001541-jay-flowers].

Treat each scaffolded manifest security-override bump as user-facing: adopters receive the changed pins on their next `uf init` and install cycle, so each bump needs its own docs-labeled issue; a changelog entry does not substitute for it [documentation-20261110T185017-jay-flowers, documentation-triage-20261110T202828-jay-flowers]. The zod and toml bump had #977, and the later effect 4.0.0-beta.103 bump has its own tracker, #1034 [documentation-20261110T185017-jay-flowers, documentation-triage-20261110T202828-jay-flowers]. Before reporting a missing tracker, search the advisory ID across all issue states, search open docs-labeled issues for the dependency and override terms, and check the originating issue; lockless-rollout and scan-infrastructure trackers do not cover individual advisory bumps [documentation-20261110T185017-jay-flowers, documentation-triage-20261110T202828-jay-flowers]. If a review-child session cannot file the issue, include a ready-to-run `gh issue create` command in the finding instead [documentation-triage-20261110T202828-jay-flowers].

## Interpret website tracking in its historical context

The remove-website-rule-from-constitution change retired the mandatory `unbound-force/website` issue by removing the Cross-Repo Documentation bullet from `.specify/memory/constitution.md` and its embedded scaffold mirror; `uf doctor` advisory DR-FR-001 flags deployed constitutions that still carry the rule [documentation-gate-20261219T233812-jay-flowers]. Treat older paired-filing guidance as historical, not as an additional post-merge gate [documentation-gate-20261219T233812-jay-flowers].

Before that removal, the constitution and `AGENTS.md` named different repositories, so a current-repo filing alone did not satisfy both rules [documentation-gate-20261219T215948-jay-flowers, issue-triage-20261102T010204-jay-flowers]. The following guidance describes that pre-removal process [documentation-gate-20261219T233812-jay-flowers].

For a user-facing contract change in a scaffolded plugin or command, file the `unbound-force/website` documentation issue before merging, as required by the `AGENTS.md` documentation gate and the constitution’s Cross-Repo Documentation rule [documentation-20261110T203028-jay-flowers]. Replace tentative proposal language such as “may also apply” with a concrete documentation task and issue reference, and record the linkage on the user-facing `CHANGELOG` entry as `(Docs: #N, unbound-force/website#M)` so reviewers can verify the gate before merge [documentation-20261110T203028-jay-flowers].

The in-repo docs issue and the website issue serve complementary scopes: file the in-repo issue for a user-facing change and verify the paired website tracker for workflow or behavior changes [issue-triage-20261102T001327-jay-flowers, issue-triage-20261102T001555-jay-flowers].

Under the old rules, the uf-init-update-divisor-personas proposal repeated only the current-repo requirement, leaving the website target unaddressed even though treating shipped Divisor personas as tool-owned would make the “Never overwritten on re-run” promise in `content/docs/getting-started/developer.md` inaccurate [documentation-gate-20261219T215948-jay-flowers]. Proposal reviewers should verify that each applicable target is intentional; constitution-alignment adjudication belongs to the Guard [documentation-gate-20261219T215948-jay-flowers].

When auditing historical filings, linked issues can corroborate distinct deliverables: unbound-force/website#316 names #778 as its upstream tracker and mirrors the verdict checklist for public pages rather than duplicating the in-repo command contracts [issue-triage-20261102T011346-jay-flowers]. The tier-routing change’s `tasks.md` separately records #772, unbound-force/website#314, and website PR #315; it was the website PR, not the in-repo issue, that closed the website tracker [issue-triage-20261102T011426-jay-flowers, issue-triage-20261102T011428-jay-flowers].

## Make documentation trackers verifiable

Name the governing gate, originating change and issue, exact target pages, and concrete behavior deltas; record which related issues are complementary, separate, or superseded and why [issue-triage-20261101T233620-jay-flowers, issue-triage-20261101T233829-jay-flowers]. Disposition the changelog, `AGENTS.md`, `README.md`, and affected reference pages individually, including reasons for no-change decisions and links to trackers that already own pre-existing gaps [issue-triage-20261101T233624-jay-flowers, issue-triage-20261102T001436-jay-flowers]. Record the overlap check and the blog and tutorial decisions with their significance rationale; record any website linkage when applicable, without treating a website issue as a mandatory gate after the rule’s retirement [issue-triage-20261101T233620-jay-flowers, issue-triage-20261101T233624-jay-flowers, issue-triage-20261102T001436-jay-flowers, issue-triage-20261102T005817-jay-flowers, documentation-gate-20261219T233812-jay-flowers].

Trace each per-file disposition to the change’s Verification Record, including `CHANGELOG`, `usage.md`, `heroes.md`, `architecture.md`, `AGENTS.md`, and `README.md` when the gate names them; record the blog/tutorial reassessment and overlap check at filing, and tie closure to the implementing PR [issue-triage-20261102T005825-jay-flowers]. Make each user-visible outcome a checkable item tied to a spec requirement, command-contract section, or scaffold mirror, and include an explicit non-regression check for commands whose outputs are unchanged [issue-triage-20261102T011347-jay-flowers, issue-triage-20261102T011351-jay-flowers, issue-triage-20261102T011353-jay-flowers]. For example, #778 maps its six verdict items to FR-009–FR-012, links the originating fix #764 and antecedent #717, and explicitly scopes out #766 and #754; its citation to `uf.address-feedback.md` section 2.3.5 and the mirror made verification possible without a full code review [issue-triage-20261102T011347-jay-flowers, issue-triage-20261102T011351-jay-flowers, issue-triage-20261102T011353-jay-flowers].

An unresolved disposition does not make an issue unclear if it names the file, the concrete question, and the related tracker or decision owner [issue-triage-20261101T233624-jay-flowers, issue-triage-20261101T233627-jay-flowers]. A change that extends an existing contract still needs its own gate record, but it can coordinate shared coverage with the parent tracker rather than duplicating the work [issue-triage-20261101T233620-jay-flowers, issue-triage-20261101T233627-jay-flowers]. Tie closure to the implementing PR and resolved dispositions, or name an owner for deferred decisions; “merge or resolve” can leave a decision orphaned [issue-triage-20261101T233624-jay-flowers, issue-triage-20261101T233627-jay-flowers].

For scaffolded commands, list the canonical command, the embedded mirror, and the scaffold test pins among the verification surfaces; `TestEmbeddedAssets` enforces byte parity for canonical and embedded copies of those commands [issue-triage-20261102T001327-jay-flowers]. For workflow updates, name the new step, the producer of each consumed input, failure or STOP conditions and limits, any renumbered cross-references, the mirror path, and the changelog entry [issue-triage-20261102T001537-jay-flowers, issue-triage-20261102T001543-jay-flowers, issue-triage-20261102T001546-jay-flowers]. The `/uf.address-feedback` follow-up #814 recorded that `fetch_pr_review_context` in §1.4 produces the `diff_path` needed in §2.3.4, and implementing PR #816 explicitly cited the docs issue [issue-triage-20261102T001541-jay-flowers, issue-triage-20261102T001543-jay-flowers].

## Triage documentation issues against repository evidence

Start with three checks: the originating change exists, the named pages exist, and the stated behavior and alleged gap match the implementation and the current prose [issue-triage-20261101T233829-jay-flowers, issue-triage-20261101T233841-jay-flowers]. Compare the issue against the documentation task in `tasks.md`, including target pages, behavior deltas, related issue dispositions, and recorded filing status; a checked filing task establishes that the issue was filed, not that the pages were updated [issue-triage-20261101T233627-jay-flowers, issue-triage-20261101T233838-jay-flowers]. Verify the implementing PR’s tracker references, any complementary website issue, and the changelog entry’s text and section heading; if every disposition is fulfilled, close the tracker with the implementing PR [issue-triage-20261102T001441-jay-flowers, issue-triage-20261102T001551-jay-flowers, issue-triage-20261102T001555-jay-flowers, documentation-gate-20261219T233812-jay-flowers]. If an anchor cannot be verified, ask for clarification rather than assuming an unmerged branch contains the evidence; a single behavior change across multiple pages is still cohesive scope [issue-triage-20261101T233829-jay-flowers, issue-triage-20261101T233841-jay-flowers].

Verify the linkage in both directions by searching the originating change’s `tasks.md` for the issue number itself, and compare the filed dispositions with the current docs to distinguish recorded intent from delivered coverage [issue-triage-20261102T011419-jay-flowers, issue-triage-20261102T011426-jay-flowers, issue-triage-20261102T011428-jay-flowers]. If the record conflicts with the filing, reconcile it rather than rejecting the issue: for #789, task 3.3 still recorded a maintainer exemption, but the maintainer’s actual filing superseded it for the local gate and did not establish that the historical website gate had been met [issue-triage-20261102T010159-jay-flowers, issue-triage-20261102T010204-jay-flowers]. Use shipped artifacts to confirm the change landed, and use concrete outcomes such as decision options, exit reasons, and severity ordering to verify scope without re-reviewing the implementation [issue-triage-20261102T010159-jay-flowers, issue-triage-20261102T010206-jay-flowers, issue-triage-20261102T010208-jay-flowers].

Search for both obsolete wording and coverage of the new behavior, using stable tool, behavior, or change identifiers rather than UI step titles that the prose may paraphrase [issue-triage-20261102T001439-jay-flowers, issue-triage-20261102T001557-jay-flowers]. In #808, docs omitted the new per-invocation correlation lifecycle but did not describe the old binding, so adding coverage was real work while the conditional stale-text rewrite was a verified no-op [issue-triage-20261102T001551-jay-flowers, issue-triage-20261102T001555-jay-flowers, issue-triage-20261102T001557-jay-flowers].

After the implementation PR lands, check what remains rather than assuming the original checklist is untouched: search paraphrases of the old policy as well as exact labels, separate live instructions from historical changelog and spec text, and inventory screenshot assets before assigning screenshot work [issue-triage-20261102T010159-jay-flowers, issue-triage-20261102T010202-jay-flowers, issue-triage-20261102T010208-jay-flowers]. PR #792 had already updated the main instructions for #789, and triage found no stale old-flow text or PNG assets, leaving advisory follow-up and closure verification rather than a prose rewrite [issue-triage-20261102T010202-jay-flowers].

When a path is wrong, search the distinctive quoted phrase repo-wide, compare line anchors, follow command-to-agent delegation, and check for an embedded mirror before sizing the fix [issue-triage-20261102T000204-jay-flowers, issue-triage-20261102T000206-jay-flowers]. In #824, the outdated command path did not invalidate the report: the “four org principles” enumeration appeared at the cited lines in the delegated agent and its scaffold twin, despite the live constitution having six principles [issue-triage-20261102T000204-jay-flowers, issue-triage-20261102T000206-jay-flowers].

A filing can be valid even when every disposition is exempt or no change is needed: the change’s own tasks may require a gate record, or a conditional edit may have no matching pages [issue-triage-20261102T011435-jay-flowers, issue-triage-20261102T013510-jay-flowers]. Verify the rationale and close condition, then record that the scope was satisfied rather than treating the absence of edits as grounds to reject the issue [issue-triage-20261102T011435-jay-flowers, issue-triage-20261102T013510-jay-flowers].

For convention-pack records, verify version and rule claims in the pack’s frontmatter and text, and check its stated repo-local or scaffold classification against the disposition [issue-triage-20261102T011437-jay-flowers]. Match the evidence to the time of the claim: for #781, confirm the determinism pack’s 1.1.0 → 1.2.0 bump in the historical `CHANGELOG`, not in the later 1.4.0 file, and cross-check the issue against the completed documentation tasks and the filing reference in `metrics.md` [issue-triage-20261102T011445-jay-flowers]. Under the old website rule, adding DE-007 to an existing repo-local pack was recorded as internal test architecture, unlike determinism-codification, which added a new pack, a new skill, and Principle VI; verify that distinction from the changed surfaces and the exemption rationale in `metrics.md` [issue-triage-20261102T011437-jay-flowers, issue-triage-20261102T011441-jay-flowers]. Separately, a pack rule can change user-facing review behavior without a CLI change because Divisor dispatch loads every pack into review prompts; #762’s local coverage criteria concern DE-005/DE-006 themselves, not the pack version at filing [issue-triage-20261102T013510-jay-flowers, issue-triage-20261102T013515-jay-flowers].

For a newly shipped plugin surface, verify claims against the implementing PR summary in Dewey and the live tool registrations, then search the reference docs for the actual gap [issue-triage-20261102T013345-jay-flowers, issue-triage-20261102T013351-jay-flowers]. A changelog entry records the change but does not fulfill missing operator-reference coverage; absent coverage for a new surface is an enhancement, while prose that misstates a tool-enforced rule is a bug [issue-triage-20261102T013351-jay-flowers].

## Distinguish duplicate trackers from related deliverables

Check duplicates by originating behavior change, PR, or spec linkage—not shared command names, file lists, or tracker structure—and corroborate the match in the proposal’s Impact section or documentation task [issue-triage-20261102T001323-jay-flowers, issue-triage-20261102T001324-jay-flowers, issue-triage-20261102T001327-jay-flowers, issue-triage-20261102T005817-jay-flowers]. Likewise, an explicitly linked migration phase is not a duplicate of its umbrella: triage it by its own scope and exit criteria so its sign-off can feed the next gate [issue-triage-20261102T002922-jay-flowers].

Gate issues reuse a template, so compare the originating OpenSpec directories and issue references before treating similar bodies as duplicates [issue-triage-20261102T005818-jay-flowers, issue-triage-20261102T005823-jay-flowers]. For successive changes to the same rule, read the later spec delta’s “Previously” paragraph: #791 tracked DE-008 enforcement on `uf_delegate_command`, while #834 extended it to the forge spawn tool, so the issues remain separate even when both need to coordinate `heroes.md` coverage [issue-triage-20261102T005820-jay-flowers, issue-triage-20261102T005822-jay-flowers, issue-triage-20261102T005825-jay-flowers]. For pack-related matches, compare the originating change or branch and specific rule IDs, not generic labels or vocabulary: #781 tracks DE-007, while #791 tracks DE-008 [issue-triage-20261102T011438-jay-flowers, issue-triage-20261102T011442-jay-flowers].

Use issue-number order within a repository to establish chronology, not as a substitute for comparing scope [issue-triage-20261102T011419-jay-flowers, issue-triage-20261102T011426-jay-flowers]. A later report about a residual gap is not grounds to mark the original gate record as a duplicate: #772 recorded tier-routing documentation delivery, while #826 identified risk-floor omissions that remained on some of the same pages [issue-triage-20261102T011421-jay-flowers, issue-triage-20261102T011424-jay-flowers, issue-triage-20261102T011428-jay-flowers]. Verify delivery from current docs, tracker comments, and linked PRs before consolidating or closing either issue [issue-triage-20261102T011424-jay-flowers].

Search both the current repo and the website repo or Dewey for related trackers, then compare the requested artifact, audience, and item-by-item coverage [issue-triage-20261102T013353-jay-flowers, issue-triage-20261102T013441-jay-flowers, issue-triage-20261102T013443-jay-flowers, issue-triage-20261102T013450-jay-flowers]. When a later issue carves out a deliverable, narrow the umbrella to its remaining scope and cross-link both ways; reserve a duplicate verdict for full coverage of the same deliverable [issue-triage-20261102T013343-jay-flowers, issue-triage-20261102T013358-jay-flowers, issue-triage-20261102T013400-jay-flowers, issue-triage-20261102T013450-jay-flowers]. For review-dispatch recovery, #766 owns reference details, including `dispatch_status` per-run usage and `dispatch_agent_run` metadata replacement; #767 owns the end-to-end operator tutorial, and unbound-force/website#313 owns public website coverage [issue-triage-20261102T013343-jay-flowers, issue-triage-20261102T013345-jay-flowers, issue-triage-20261102T013353-jay-flowers, issue-triage-20261102T013358-jay-flowers]. Because the website tracker and tutorial enumerate some of the same steps, agree on which artifact owns each explanation before writing [issue-triage-20261102T013441-jay-flowers, issue-triage-20261102T013443-jay-flowers].

## Document enforced constraints on every selection path

For a reported omission, search a distinctive constraint term across implementation, tests, specs, and each named reference surface; use Dewey semantic search to recover the originating change and previously recorded gaps [issue-triage-20261101T233556-jay-flowers, issue-triage-20261101T233559-jay-flowers, issue-triage-20261101T233603-jay-flowers]. In #826, the tier-routing risk floor was documented in the skill and command and enforced by the tested `ROUTE_RISK_FLOOR` guard, but was absent from the workflow table in `docs/usage.md` and the Quick row in `AGENTS.md` [issue-triage-20261101T233556-jay-flowers, issue-triage-20261101T233559-jay-flowers, issue-triage-20261101T233603-jay-flowers]. An omission that hides a tool-enforced eligibility rule is a documentation bug: even when the tool fails closed, readers can encounter an unexpected late rejection [issue-triage-20261101T233559-jay-flowers, issue-triage-20261101T233603-jay-flowers]. Check the manual path separately: in this case the branch gate accepts manually created Quick branches without rechecking the routing floor, so each selection reference needs a summary or pointer even though mediated routing enforces it [issue-triage-20261101T233601-jay-flowers].

## Keep interface prose and inventories in sync

Give every documented consumer input a producing step in the same revision, and sweep cross-references when sections are renumbered [issue-triage-20261102T001537-jay-flowers, issue-triage-20261102T001543-jay-flowers]. At each consumer of a structured tool result, use the actual return field names and show a one-line response shape, not just the request; the `uf.triage-issue` recording step asked for a title that `CreateChildIssueData` did not return [determinism-20261116T182123-jay-flowers]. If the consumer needs a missing input value, prefer having the tool echo it over telling an agent to recover it from earlier conversation state [determinism-20261116T182123-jay-flowers].

Preserve differences in parameter requirements across related tools: `redispatch_failed_runs` and `discard_orphaned_submissions` require an explicit `correlation_id`, whereas `dispatch_status` and `consolidate_dispatch` accept it optionally and default to the latest [issue-triage-20261102T013351-jay-flowers, issue-triage-20261102T013358-jay-flowers].

When extending a registered JSON Schema payload, sweep the registry directory’s README contract summary as well as the schema and mirrors; mirror parity tests do not check the README’s field enumeration [documentation-drift-20261104T225831-jay-flowers]. When a change redefines what “in sync” means, update the authoritative convention and its remediation instructions in the same change; PR #957 made the embedded plugin manifest a derived asset without dev dependencies, so the blanket byte-parity statement in `AGENTS.md` and a copy-based fix no longer applied to that manifest [documentation-consistency-20261106T180902-jay-flowers].

Enumerate `.opencode/uf/packs/` from the live directory and reconcile the Convention Packs list in `AGENTS.md`, the Customization listing in `docs/usage.md`, and Pack Types in `docs/architecture.md` [convention-packs-20261102T023804-jay-flowers]. Only `AGENTS.md` formally requires every pack file to be listed; both docs lists lacked a drift guard and showed 15 of 18 files at the time of review, with the meta-prompt pair missing and `determinism.md` tracked separately [convention-packs-20261102T023804-jay-flowers]. For agent rosters, prefer discovery-based wording or a single canonical roster over repeated counts, distinguish repo-local personas from the `uf init` scaffold set, and search for the old count when adding a persona [documentation-maintenance-20261106T201701-jay-flowers].

## Verify dependency instructions against the manifest

When the runbook is the only verification path for a governed field, treat its command as procedure, not as an example: `uf doctor` checks direct pins but does not read npm `overrides`, so the `npm ls` recipe in `docs/osv-transitive-scan.md` is how adopters verify those overrides in the installed tree [dependency-management-20261110T200530-jay-flowers, dependency-management-20261110T212421-jay-flowers, documentation-pipeline-20261110T212407-jay-flowers]. Sweep the verification command, expected-version sentence, heading, and pin table against the manifest and the runbook’s provenance paragraph; uuid and effect were omitted from the recipe even as machine-checked surfaces were updated [dependency-management-20261110T212421-jay-flowers, documentation-pipeline-20261110T212407-jay-flowers]. Prefer a drift test that parses the fenced `npm ls` command and checks that its package set equals the keys in `.opencode/package.json`’s `overrides` block [dependency-management-20261110T200530-jay-flowers, dependency-management-20261110T212421-jay-flowers].

For a tracker that documents supply-chain facts, verify both the gap and the provenance: confirm that the named pages lack the material and that every engine floor, adopted pin, or fail-closed retrieval rule reflects an already-reviewed decision [issue-triage-20261102T014940-jay-flowers]. In #754, the Node ≥ 22.22.2 floor and `@opencode-ai/plugin` 1.4.10 → 1.19.0 adoption traced to the merged lockstep change, and the issue identified the `README` and `AGENTS.md` updates already made at commit 0868c22d [issue-triage-20261102T014940-jay-flowers]. Route a proposed change to a pin or engine floor through the spec workflow rather than treating it as a documentation edit [issue-triage-20261102T014940-jay-flowers].

Include `.uf/dewey/compiled/` in old-version searches, or run an incremental `dewey_compile` after a bump so future semantic search does not surface stale pins as current facts [documentation-pipeline-20261106T200256-jay-flowers]. PR #957 updated the primary surfaces for zod 4.1.8 → 4.6.6, but the compiled plugin-architecture article still stated the old version [documentation-pipeline-20261106T200256-jay-flowers].
