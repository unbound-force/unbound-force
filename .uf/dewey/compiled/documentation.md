---
topic: documentation
tier: draft
compiled_at: 2026-12-20T20:21:06Z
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
---

# documentation

## Verify reference ranges against validators

Derive each parameter’s documented range from the validator that enforces it, checking each bound separately rather than inferring it from a default or a sibling parameter [documentation-20261105T183327-jay-flowers, documentation-20261105T183329-jay-flowers, documentation-20261105T183337-jay-flowers].

In PR #950, `docs/configuration.md` incorrectly gave `uf_delegate_command`’s `timeout` the same 60,000 ms floor as `idle_timeout`, even though `timeout` accepts positive integers up to its ceiling and the tests successfully pass `timeout: 5` [documentation-20261105T183327-jay-flowers, documentation-20261105T183329-jay-flowers]. The spec (DT-FR-003) and design doc described ceilings only; the additional floor came from the reference table, not the contract [documentation-20261105T183329-jay-flowers]. When validation is split across clauses, check both the schema ceiling and any kind-dependent refinement; `.positive().max(N)` does not impose a separate minimum like `.min(60_000)` does [documentation-20261105T183337-jay-flowers].

Use the enforcing constant and its tests as the source of record when a tool’s self-description disagrees with reference docs [documentation-accuracy-20261109T194245-jay-flowers]. In PR #1000, the light-check conditions in the architecture and usage docs correctly excluded copied files along with added, removed, and renamed files, matching `STRUCTURAL_FILE_STATUSES` even though `resolve_review_mode`’s embedded description omitted copies [documentation-accuracy-20261109T194245-jay-flowers].

## Refresh tracking references when issues close

When reviewing an unbound-force tool-extraction PR, collect the issues it closes from `originating_issue` in `.openspec.yaml` and closing references in the PR body, then search `docs/` for those issues and update sentences that still describe the work as pending [documentation-20261109T202714-jay-flowers]. Behavioral descriptions can remain accurate even when their tracking references go stale: PR #1002 closed #965, but `docs/usage.md` still said the issue tracked moving the `/uf.address-feedback` checkout into a tested tool [documentation-20261109T202714-jay-flowers].

When a change moves a contract from prose to tool parameters, audit related open documentation issues for descriptions of the old interface [issue-triage-20261101T233616-jay-flowers]. In #834, the Swarm delegation contract moved from subtask-description prose to fail-closed parameters on `replicator_forge_spawn_subtask`; the gate issue flagged the stale bullet in unbound-force/website#317 and asked that the existing tracker cover spawn-tool parameter parity rather than filing a duplicate [issue-triage-20261101T233616-jay-flowers, issue-triage-20261101T233620-jay-flowers].

## Record cross-repo documentation work before merge

For a user-facing contract change in a scaffolded plugin or command, file the `unbound-force/website` documentation issue before merging, as required by the `AGENTS.md` documentation gate and the constitution’s Cross-Repo Documentation rule [documentation-20261110T203028-jay-flowers]. Replace tentative proposal language such as “may also apply” with a concrete documentation task and issue reference, and record the linkage on the user-facing `CHANGELOG` entry as `(Docs: #N, unbound-force/website#M)` so reviewers can verify the gate before merge [documentation-20261110T203028-jay-flowers].

The in-repo docs issue and the website issue serve complementary scopes: file the in-repo issue for a user-facing change and verify the paired website tracker for workflow or behavior changes [issue-triage-20261102T001327-jay-flowers, issue-triage-20261102T001555-jay-flowers]. Quick-tier changes waive spec ceremony, not the documentation issue or changelog obligation, and fail-closed tool parameters can change a user-facing workflow contract even when the human-typed command stays the same [issue-triage-20261102T001541-jay-flowers, issue-triage-20261102T005817-jay-flowers]. A small procedural correction may need reference-doc updates without warranting a blog post or tutorial [issue-triage-20261102T001541-jay-flowers].

Treat each scaffolded manifest security-override bump as user-facing: adopters receive the changed pins on their next `uf init` and install cycle, so each bump needs its own docs-labeled issue; a changelog entry does not substitute for it [documentation-20261110T185017-jay-flowers, documentation-triage-20261110T202828-jay-flowers]. The zod and toml bump had #977, and the later effect 4.0.0-beta.103 bump has its own tracker, #1034 [documentation-20261110T185017-jay-flowers, documentation-triage-20261110T202828-jay-flowers]. Before reporting a missing tracker, search the advisory ID across all issue states, search open docs-labeled issues for the dependency and override terms, and check the originating issue; lockless-rollout and scan-infrastructure trackers do not cover individual advisory bumps [documentation-20261110T185017-jay-flowers, documentation-triage-20261110T202828-jay-flowers]. If a review-child session cannot file the issue, include a ready-to-run `gh issue create` command in the finding instead [documentation-triage-20261110T202828-jay-flowers].

## Make documentation trackers verifiable

Name the governing gate, originating change and issue, exact target pages, and concrete behavior deltas; record which related issues are complementary, separate, or superseded and why [issue-triage-20261101T233620-jay-flowers, issue-triage-20261101T233829-jay-flowers]. Disposition the changelog, `AGENTS.md`, `README.md`, and affected reference pages individually, including reasons for no-change decisions and links to trackers that already own pre-existing gaps [issue-triage-20261101T233624-jay-flowers, issue-triage-20261102T001436-jay-flowers]. Record the overlap check in both repos, the website issue, and the blog and tutorial decisions with their significance rationale [issue-triage-20261101T233620-jay-flowers, issue-triage-20261101T233624-jay-flowers, issue-triage-20261102T001436-jay-flowers, issue-triage-20261102T005817-jay-flowers].

An unresolved disposition does not make an issue unclear if it names the file, the concrete question, and the related tracker or decision owner [issue-triage-20261101T233624-jay-flowers, issue-triage-20261101T233627-jay-flowers]. A change that extends an existing contract still needs its own gate record, but it can coordinate shared coverage with the parent tracker rather than duplicating the work [issue-triage-20261101T233620-jay-flowers, issue-triage-20261101T233627-jay-flowers]. Tie closure to the implementing PR and resolved dispositions, or name an owner for deferred decisions; “merge or resolve” can leave a decision orphaned [issue-triage-20261101T233624-jay-flowers, issue-triage-20261101T233627-jay-flowers].

For scaffolded commands, list the canonical command, the embedded mirror, and the scaffold test pins among the verification surfaces; `TestEmbeddedAssets` enforces byte parity for canonical and embedded copies of those commands [issue-triage-20261102T001327-jay-flowers]. For workflow updates, name the new step, the producer of each consumed input, failure or STOP conditions and limits, any renumbered cross-references, the mirror path, and the changelog entry [issue-triage-20261102T001537-jay-flowers, issue-triage-20261102T001543-jay-flowers, issue-triage-20261102T001546-jay-flowers]. The `/uf.address-feedback` follow-up #814 recorded that `fetch_pr_review_context` in §1.4 produces the `diff_path` needed in §2.3.4, and implementing PR #816 explicitly cited the docs issue [issue-triage-20261102T001541-jay-flowers, issue-triage-20261102T001543-jay-flowers].

## Triage documentation issues against repository evidence

Start with three checks: the originating change exists, the named pages exist, and the stated behavior and alleged gap match the implementation and the current prose [issue-triage-20261101T233829-jay-flowers, issue-triage-20261101T233841-jay-flowers]. Compare the issue against the documentation task in `tasks.md`, including target pages, behavior deltas, related issue dispositions, and recorded filing status; a checked filing task establishes that the issue was filed, not that the pages were updated [issue-triage-20261101T233627-jay-flowers, issue-triage-20261101T233838-jay-flowers]. Verify the implementing PR’s tracker references, the complementary website issue, and the changelog entry’s text and section heading; if every disposition is fulfilled, close the tracker with the implementing PR [issue-triage-20261102T001441-jay-flowers, issue-triage-20261102T001551-jay-flowers, issue-triage-20261102T001555-jay-flowers]. If an anchor cannot be verified, ask for clarification rather than assuming an unmerged branch contains the evidence; a single behavior change across multiple pages is still cohesive scope [issue-triage-20261101T233829-jay-flowers, issue-triage-20261101T233841-jay-flowers].

Search for both obsolete wording and coverage of the new behavior, using stable tool, behavior, or change identifiers rather than UI step titles that the prose may paraphrase [issue-triage-20261102T001439-jay-flowers, issue-triage-20261102T001557-jay-flowers]. In #808, docs omitted the new per-invocation correlation lifecycle but did not describe the old binding, so adding coverage was real work while the conditional stale-text rewrite was a verified no-op [issue-triage-20261102T001551-jay-flowers, issue-triage-20261102T001555-jay-flowers, issue-triage-20261102T001557-jay-flowers].

When a path is wrong, search the distinctive quoted phrase repo-wide, compare line anchors, follow command-to-agent delegation, and check for an embedded mirror before sizing the fix [issue-triage-20261102T000204-jay-flowers, issue-triage-20261102T000206-jay-flowers]. In #824, the outdated command path did not invalidate the report: the “four org principles” enumeration appeared at the cited lines in the delegated agent and its scaffold twin, despite the live constitution having six principles [issue-triage-20261102T000204-jay-flowers, issue-triage-20261102T000206-jay-flowers].

Check duplicates by originating behavior change, PR, or spec linkage—not shared command names, file lists, or tracker structure—and corroborate the match in the proposal’s Impact section or documentation task [issue-triage-20261102T001323-jay-flowers, issue-triage-20261102T001324-jay-flowers, issue-triage-20261102T001327-jay-flowers, issue-triage-20261102T005817-jay-flowers]. Likewise, an explicitly linked migration phase is not a duplicate of its umbrella: triage it by its own scope and exit criteria so its sign-off can feed the next gate [issue-triage-20261102T002922-jay-flowers].

## Document enforced constraints on every selection path

For a reported omission, search a distinctive constraint term across implementation, tests, specs, and each named reference surface; use Dewey semantic search to recover the originating change and previously recorded gaps [issue-triage-20261101T233556-jay-flowers, issue-triage-20261101T233559-jay-flowers, issue-triage-20261101T233603-jay-flowers]. In #826, the tier-routing risk floor was documented in the skill and command and enforced by the tested `ROUTE_RISK_FLOOR` guard, but was absent from the workflow table in `docs/usage.md` and the Quick row in `AGENTS.md` [issue-triage-20261101T233556-jay-flowers, issue-triage-20261101T233559-jay-flowers, issue-triage-20261101T233603-jay-flowers]. An omission that hides a tool-enforced eligibility rule is a documentation bug: even when the tool fails closed, readers can encounter an unexpected late rejection [issue-triage-20261101T233559-jay-flowers, issue-triage-20261101T233603-jay-flowers]. Check the manual path separately: in this case the branch gate accepts manually created Quick branches without rechecking the routing floor, so each selection reference needs a summary or pointer even though mediated routing enforces it [issue-triage-20261101T233601-jay-flowers].

## Keep interface prose and inventories in sync

Give every documented consumer input a producing step in the same revision, and sweep cross-references when sections are renumbered [issue-triage-20261102T001537-jay-flowers, issue-triage-20261102T001543-jay-flowers]. At each consumer of a structured tool result, use the actual return field names and show a one-line response shape, not just the request; the `uf.triage-issue` recording step asked for a title that `CreateChildIssueData` did not return [determinism-20261116T182123-jay-flowers]. If the consumer needs a missing input value, prefer having the tool echo it over telling an agent to recover it from earlier conversation state [determinism-20261116T182123-jay-flowers].

When extending a registered JSON Schema payload, sweep the registry directory’s README contract summary as well as the schema and mirrors; mirror parity tests do not check the README’s field enumeration [documentation-drift-20261104T225831-jay-flowers]. When a change redefines what “in sync” means, update the authoritative convention and its remediation instructions in the same change; PR #957 made the embedded plugin manifest a derived asset without dev dependencies, so the blanket byte-parity statement in `AGENTS.md` and a copy-based fix no longer applied to that manifest [documentation-consistency-20261106T180902-jay-flowers].

Enumerate `.opencode/uf/packs/` from the live directory and reconcile the Convention Packs list in `AGENTS.md`, the Customization listing in `docs/usage.md`, and Pack Types in `docs/architecture.md` [convention-packs-20261102T023804-jay-flowers]. Only `AGENTS.md` formally requires every pack file to be listed; both docs lists lacked a drift guard and showed 15 of 18 files at the time of review, with the meta-prompt pair missing and `determinism.md` tracked separately [convention-packs-20261102T023804-jay-flowers]. For agent rosters, prefer discovery-based wording or a single canonical roster over repeated counts, distinguish repo-local personas from the `uf init` scaffold set, and search for the old count when adding a persona [documentation-maintenance-20261106T201701-jay-flowers].

## Verify dependency instructions against the manifest

When the runbook is the only verification path for a governed field, treat its command as procedure, not as an example: `uf doctor` checks direct pins but does not read npm `overrides`, so the `npm ls` recipe in `docs/osv-transitive-scan.md` is how adopters verify those overrides in the installed tree [dependency-management-20261110T200530-jay-flowers, dependency-management-20261110T212421-jay-flowers, documentation-pipeline-20261110T212407-jay-flowers]. Sweep the verification command, expected-version sentence, heading, and pin table against the manifest and the runbook’s provenance paragraph; uuid and effect were omitted from the recipe even as machine-checked surfaces were updated [dependency-management-20261110T212421-jay-flowers, documentation-pipeline-20261110T212407-jay-flowers]. Prefer a drift test that parses the fenced `npm ls` command and checks that its package set equals the keys in `.opencode/package.json`’s `overrides` block [dependency-management-20261110T200530-jay-flowers, dependency-management-20261110T212421-jay-flowers].

Include `.uf/dewey/compiled/` in old-version searches, or run an incremental `dewey_compile` after a bump so future semantic search does not surface stale pins as current facts [documentation-pipeline-20261106T200256-jay-flowers]. PR #957 updated the primary surfaces for zod 4.1.8 → 4.6.6, but the compiled plugin-architecture article still stated the old version [documentation-pipeline-20261106T200256-jay-flowers].
