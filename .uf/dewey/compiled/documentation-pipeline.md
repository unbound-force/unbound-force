---
tier: draft
compiled_at: 2026-12-14T09:37:17Z
compiled_by: dewey-distill-auto
sources:
  - cross-command-consistency-20260623T195632-jay-flowers
  - stale-command-refs-20260929T214200-jay-flowers
  - documentation-pipeline-20261019T022450-jay-flowers
  - documentation-pipeline-20261019T022454-jay-flowers
  - documentation-pipeline-20261019T125054-jay-flowers
  - documentation-pipeline-20261019T182348-jay-flowers
  - documentation-pipeline-20261019T192216-jay-flowers
  - documentation-pipeline-20261019T192222-jay-flowers
  - documentation-pipeline-20261019T202640-jay-flowers
  - documentation-pipeline-20261019T204946-jay-flowers
  - documentation-pipeline-20261019T211515-jay-flowers
  - opsxrouter-pattern-codification-2026-10-19-documentation-pipeline-20261019T212032-jay-flowers
  - documentation-pipeline-20261020T000306-jay-flowers
  - documentation-pipeline-20261020T000308-jay-flowers
  - documentation-pipeline-20261020T001112-jay-flowers
  - documentation-pipeline-20261020T125028-jay-flowers
  - documentation-pipeline-20261020T125030-jay-flowers
  - documentation-pipeline-20261020T125033-jay-flowers
  - documentation-pipeline-20261020T161829-jay-flowers
  - documentation-pipeline-20261020T172443-jay-flowers
  - documentation-pipeline-20261020T195900-jay-flowers
  - documentation-pipeline-20261023T145641-jay-flowers
  - command-design-20261029T154732-jay-flowers
  - content-pipeline-20261031T213217-jay-flowers
  - content-pipeline-20261031T213219-jay-flowers
  - context-management-20261101T174945-jay-flowers
  - convention-packs-20261102T023808-jay-flowers
  - docs-synchronization-20261101T232103-jay-flowers
  - documentation-20261024T160645-jay-flowers
  - documentation-20261028T231756-jay-flowers
  - documentation-20261029T002848-jay-flowers
  - documentation-20261029T115912-jay-flowers
  - documentation-20261102T021407-jay-flowers
  - documentation-20261102T200844-jay-flowers
  - documentation-20261102T212349-jay-flowers
  - documentation-drift-20261102T021405-jay-flowers
  - documentation-drift-20261102T023806-jay-flowers
  - documentation-drift-20261104T152435-jay-flowers
  - documentation-drift-20261104T152439-jay-flowers
  - documentation-drift-20261104T152444-jay-flowers
  - documentation-gate-20261025T171520-jay-flowers
  - documentation-gate-20261025T183455-jay-flowers
  - documentation-gate-20261026T194939-jay-flowers
  - documentation-gate-20261027T011437-jay-flowers
  - documentation-gate-20261027T132015-jay-flowers
  - documentation-gate-20261027T135921-jay-flowers
  - documentation-gate-20261101T230102-jay-flowers
  - documentation-gate-20261102T020103-jay-flowers
  - documentation-gate-20261102T020105-jay-flowers
  - documentation-pipeline-20261025T164507-jay-flowers
  - documentation-pipeline-20261025T185035-jay-flowers
  - documentation-pipeline-20261030T194251-jay-flowers
  - documentation-pipeline-20261031T025132-jay-flowers
  - documentation-pipeline-20261102T151739-jay-flowers
  - documentation-pipeline-20261102T174755-jay-flowers
  - documentation-planning-20261102T013524-jay-flowers
  - documentation-surfaces-20261028T202235-jay-flowers
  - issue-triage-20261101T225744-jay-flowers
  - issue-triage-20261101T232112-jay-flowers
  - issue-triage-20261101T232114-jay-flowers
  - issue-triage-20261101T233554-jay-flowers
  - issue-triage-20261102T001321-jay-flowers
  - documentation-20261110T194949-jay-flowers
  - documentation-consistency-20261108T194944-jay-flowers
  - documentation-consistency-20261108T213311-jay-flowers
  - documentation-consistency-20261108T224022-jay-flowers
  - documentation-consistency-20261109T194239-jay-flowers
  - documentation-pipeline-20261105T174841-jay-flowers
  - documentation-pipeline-20261105T183450-jay-flowers
  - documentation-pipeline-20261107T163907-jay-flowers
  - documentation-pipeline-20261108T171705-jay-flowers
  - documentation-pipeline-20261109T194242-jay-flowers
  - documentation-pipeline-20261110T152114-jay-flowers
  - documentation-pipeline-20261110T194951-jay-flowers
  - documentation-pipeline-20261110T204328-jay-flowers
  - documentation-pipeline-20261110T230606-jay-flowers
topic: documentation-pipeline
synthesis_model: gpt-6.2-sol
---

# Documentation Pipeline

## Current State

### Claim-level verification

The verification unit for a false-claim correction is the claim,
not the section. Grep the claim's signature text and paraphrases
(field names like `runs_completed`, not just tool names) across
all command files, scaffold mirrors, docs/, and AGENTS.md. False
tool-output claims live at two sites per command: the call-site
description ("The tool returns <fields>...") and the consumption
site ("use the <field> from..."); a sibling scope from one site
misses the other. After editing, re-grep at head SHA and require
zero surviving hits before writing any CHANGELOG scope sentence.

Triage every hit into three buckets: embedded prose copies of
the corrected claim (fix them); normative references citing a
corrected command's protocol sections (inherit the fix); bare
call instructions making no output claim (no action). replaceAll
only after verifying every occurrence is in scope (exclude
archived specs, changelogs, test logic); grep evidence cited in
specs is itself a claim -- quote actual results, never "no X
references". Cross-repo completion claims need target-repo
verification before past-tense recording; done means a committed
branch or PR with both tracking issue numbers, never uncommitted
website edits.

For hard-wrapped Markdown, search short fragments or individual clauses and read the surrounding section; keep the quoted passage as the acceptance anchor, not the filing-time line numbers [documentation-gate-20261027T011437-jay-flowers, docs-synchronization-20261101T232103-jay-flowers, issue-triage-20261101T232114-jay-flowers]. Review a docs-gate disposition table twice: read each cited passage to verify its disposition, then sweep all user-facing docs, including README and QUICKSTART, for copies the table did not name; cite the sweep results in the review record [documentation-gate-20261027T132015-jay-flowers]. Apply the same completeness check in the website repo: a source-filtered search for website#335 turned a conditional scope into two named pages, `content/blog/unleash-in-practice.md` and `content/docs/getting-started/common-workflows.md` [documentation-gate-20261027T132015-jay-flowers].

A caller-visible output change must reconcile the renderer, tool description, CHANGELOG, and command-template decision-point examples in the same change; mirror drift tests establish byte parity, not agreement between the examples and tool behavior [documentation-drift-20261104T152435-jay-flowers, documentation-drift-20261104T152444-jay-flowers]. For the `dispatch_review_runs` failure suffix ` — error: <message> (retryable: <bool>)`, audit `uf.review-pr`, `uf.address-feedback`, `uf.review-council`, `uf.triage-issue`, and both dispatch phases of `uf.unleash.md`, including every scaffold mirror; search for `dispatch_review_runs:` and `(correlation_id <id>)` separately so wrapping does not hide examples [documentation-drift-20261104T152435-jay-flowers, documentation-drift-20261104T152439-jay-flowers].

When docs restate a tool's decision conditions, verify them against the implementation's constants and predicates rather than relying on the tool description; for CLI contracts, check flags against the CLI's `USAGE` string and exit codes against the wrapper's header comment [documentation-pipeline-20261109T194242-jay-flowers]. In PR #1000 for #996, the corrected `resolve_review_mode` light-check docs matched `.opencode/plugins/review-dispatch/index.ts`: a 200-line cap, `STRUCTURAL_FILE_STATUSES` covering added, removed, renamed, and copied files, `SENSITIVE_PATH_PATTERNS` covering `.github/`, `AGENTS.md`, `constitution.md`, `.opencode/uf/packs/`, and auth, token, secret, or credential matches, and fail-closed behavior for unreadable inputs; the tool description omitted the copied status [documentation-pipeline-20261109T194242-jay-flowers]. For docs-only workflow corrections, verify ask gates and call order in the slash-command file, mechanics, resume behavior, and resolvable decisions in the `.opencode/lib` module, and version compatibility in the schema README [documentation-pipeline-20261110T230606-jay-flowers].

When changing the data shape of a prescribed invocation, grep every writer and compare the governing rule, operative numbered steps, terminal CHECKPOINTs, and prose claiming shape parity [command-design-20261029T154732-jay-flowers]. In PR 868, commit `edb7ac9f` updated the governing rule and design D8 but left the operative 4.2 write and Phase 4 CHECKPOINT with the partial shape; a shallow merge could retain the stale exhaustion flag [command-design-20261029T154732-jay-flowers].

Search the old and new claim clause by clause across compressed summaries as well as normative text: command Description bullets and frontmatter, proposal What Changes items, and checked tasks can all contradict a corrected protocol [documentation-gate-20261027T135921-jay-flowers]. In PR #839, the protocol, spec, and design corrected Delegation 2 to a commit-approval handoff while the command description still promised a commit, push, and PR, and the proposal and task still promised a PR URL [documentation-gate-20261027T135921-jay-flowers]. A retrospective learning in the same diff is not a procedural correction: compare it against the command, mirror, spec, design, and filed issues, and require a text fix or a recorded accepted trade-off before merge [documentation-gate-20261026T194939-jay-flowers]. For the same PR, the rerun instructions needed to distinguish exits that precede a durable checkpoint and preserve the work-item description even when routing context is absent [documentation-gate-20261026T194939-jay-flowers].

After context compression, verify pivotal capture, dispatch, and consolidation results against durable state before recording them: check that the returned diff or artifact exists, check checkpoint records, and query `opencode.db` globally for the correlation ID or diff UUID to confirm the tool call occurred [context-management-20261101T174945-jay-flowers]. In the 2026-11-01 run, those checks exposed both a phantom approval and a phantom capture and test run; append a correction to any progress note that recorded such a result as fact [context-management-20261101T174945-jay-flowers].

### Lockstep surfaces

A lockstep group declaring one factual constraint across
surfaces (manifest field, README prose, AGENTS.md bullet, spec
FR) must reconcile every surface to a single authoritative
upstream value, diffed as one check. Disjunctive ranges with
gaps (ini 7: ^22.22.2 || ^24.15.0 || >=26.0.0) cannot be any
single-value floor; declare the verbatim range. Value-asserting
tests ship in the same commit as the correction. Any
package.json bump must be paired with an AGENTS.md Technology
Stack update in the same change (now @opencode-ai/plugin
1.19.0, in sync).

When a change establishes or tightens an invocation rule, grep the full PR diff for the superseded invocation and check every touched persona and command, its frontmatter permissions, the AGENTS.md build examples, and the rendered rule itself; prose and shell permissions are one contract [documentation-consistency-20261108T194944-jay-flowers]. In PR #959, `divisor-linguist.md` established wrapper-only linting, but `divisor-determinism.md` added a direct Node invocation and a matching shell permission, AGENTS.md duplicated `make lint-instructions` with a prohibited alternative, and a doubled code fence swallowed the rule itself [documentation-consistency-20261108T194944-jay-flowers]. For that rule, sweep the diff for `node .opencode/lib/`, allow only deliberate exceptions such as `tool-inventory.ts`, which has no wrapper, and have the guard test discover subjects the way production does by globbing the directory instead of pinning only `divisor-linguist.md` in `instruction-lint-preflight.test.ts` [documentation-consistency-20261108T194944-jay-flowers].

Treat a seeded config template's comments as field documentation: diff them against the schema field list and fix the canonical file and byte-identical scaffold mirror together [documentation-20261102T200844-jay-flowers]. The preflight example omitted `timeout_seconds` (default 600, maximum 3600) even though the schema and configuration reference included it [documentation-20261102T200844-jay-flowers]. For extension points, verify every spec-mandated environment variable, working directory by run mode, and exit code against both the seeded template and the configuration reference, not just spec, code, tests, or website issues [documentation-20261102T212349-jay-flowers]. In preflight authoring docs, `UF_PREFLIGHT_PROJECT_ROOT` matters because a soft-gate baseline rerun uses the merge-base worktree as its working directory, where git-excluded `.uf/` trees are absent [documentation-20261102T212349-jay-flowers].

When adding an error or status code, grep the schema registry for sibling codes and inspect whether the constraint is an enum or a pattern: `runError.code` accepts `host_model_structural` without a schema change under its lowercase snake-case pattern, but an enum would need a same-PR update [documentation-pipeline-20261102T174755-jay-flowers]. Check affected samples for newly misleading examples; the tension between `valid-local-review-dispatch.json` showing `host_model_unavailable` inside `runs[]` and host-resolution failures writing no run file predated the split, so it did not expand that change's scope [documentation-pipeline-20261102T174755-jay-flowers].

Treat remediation strings as executable guidance and check them against the new command's failure modes on every runtime the version gate accepts [documentation-pipeline-20261107T163907-jay-flowers]. In PR #957, replacing `npm ci` with lockless `npm install` left the `uf init` and `uf doctor` remediation strings telling users to rerun the command that crashes npm 10.9.9's Arborist when `devDependencies` are present, even though doctor reports that runtime healthy; the guidance should expose the available escape hatch, the pinned npm 11 runner [documentation-pipeline-20261107T163907-jay-flowers].

### Enumeration sweeps

Enumeration drift outruns command-name greps: tier counts, step
numbers, and branch prefixes go stale in entry-point docs
(README, QUICKSTART, docs/) and the command's own frontmatter.
Sweep phrasings -- tier-count text ("two pipelines", "N tiers",
"both X and Y"), framework enumerations, external step
citations ("uf.unleash Step N" in AGENTS.md) -- keeping line
budgets stable so test anchors do not shift; the tracking
issue's impact list must cover every hit. When a spec bounds a
selection criterion (risk floors on tier routing), grep every
doc presenting it. Still-open gap: risk floors live in
uf.unleash.md and tier-routing SKILL.md but are missing from
the docs/usage.md workflow table and the AGENTS.md Quick row.

Triage of #826 confirmed those two omissions, found mechanical enforcement through `ROUTE_RISK_FLOOR` and its table-driven tests, and verified that the website already carried the floors [issue-triage-20261101T233554-jay-flowers]. Prefer name-based references such as “the Code Review step of /uf.unleash”; use ordinals at the definition site rather than as the only identifier in a cross-reference [documentation-gate-20261102T020105-jay-flowers].

For numeric corrections, grep every touched file for both old and new values in digit and word form across headings, section intros, tables, and running prose; separately re-enumerate the affected set, because finding all the counts does not prove the lists are complete [documentation-consistency-20261108T213311-jay-flowers, documentation-consistency-20261109T194239-jay-flowers]. Match persona counts to the audience: `uf init` delivers 9 canonical personas, while the meta-repo uses 11 including 2 repo-local personas; update the repo-local list that reconciles the counts [documentation-consistency-20261108T224022-jay-flowers, documentation-consistency-20261108T213311-jay-flowers]. PR #959 left an unqualified meta-repo count in consumer-facing passages, a running-prose claim that 9 personas run in parallel in `docs/usage.md`, and a repo-local list that still named only divisor-linguist [documentation-consistency-20261108T224022-jay-flowers, documentation-consistency-20261108T213311-jay-flowers]. PR #1000 corrected the roster across QUICKSTART, usage, and architecture and added a capability bullet to `heroes.md`, but the same section's intro still said “five canonical roles ship by default” [documentation-consistency-20261109T194239-jay-flowers].

When extending an enumeration, read at least one sentence past the list, then sweep the enclosing section for each member and prior-PR reference; adjacent rollback, removal, and verification clauses can still describe the old set [documentation-20261110T194949-jay-flowers, documentation-pipeline-20261110T204328-jay-flowers]. In `docs/osv-transitive-scan.md`, adding effect to the override provenance and verification left rollback pointing to the PR #957 zod/toml pin commit, which did not cover the new override [documentation-20261110T194949-jay-flowers, documentation-pipeline-20261110T204328-jay-flowers]. Compare the CHANGELOG with the tracking issue's documentation deliverables as well as the canonical prose: PR #1031's entry omitted rollback even though #1034 explicitly requested a revert of the override commit and the Gatekeeping rule requires rollback documentation for pin updates [documentation-pipeline-20261110T204328-jay-flowers].

For a new slash command, grep live Markdown for a comparable sibling and distinguish command inventories from incidental mentions [documentation-surfaces-20261028T202235-jay-flowers]. For review commands, the row-bearing surfaces are AGENTS.md PR Review Commands, the usage Quick Reference, and the architecture Review Commands table; do not add rows to capability prose, convention packs, or skill mappings whose scope does not include the new command [documentation-surfaces-20261028T202235-jay-flowers]. Separately verify the AGENTS.md Project Structure count against committed command files, the QUICKSTART “What Gets Scaffolded” count against the scaffold inventory, and the architecture Scaffolded Files listing against the commands that `uf init` deploys [documentation-20261029T002848-jay-flowers]. Check scaffold registration in `expectedAssetPaths` and canonical-to-mirror byte parity; the port review verified these alongside the command rows and counts [documentation-surfaces-20261028T202235-jay-flowers]. The repo has no `CLAUDE.md` to update [documentation-20261029T002848-jay-flowers].

Run the CHANGELOG / AGENTS.md / README gate against structural additions as well as configuration prose: new tracked `.uf` files, schema directories, and repo-local packs can change Project Structure or Convention Packs, and an unlisted pack is not discoverable through AGENTS.md [content-pipeline-20261031T213219-jay-flowers]. For a new pack, skill, or other scaffolded asset, also sweep architecture's Scaffolded Files and Pack Types, usage's Customization, and the CLI reference's `uf init` prose [documentation-20261102T021407-jay-flowers]. Issue #719 demonstrated why current artifacts outrank issue counts: later deployments fixed the AGENTS.md omissions, but usage and architecture still listed only 15 of 18 packs, omitting `determinism.md`, `meta-prompt.md`, and `meta-prompt-custom.md` [convention-packs-20261102T023808-jay-flowers, documentation-drift-20261102T023806-jay-flowers, documentation-20261102T021407-jay-flowers]. Recount directly from `.opencode/uf/packs/`; for durable coverage, prefer a pointer or generated listing over a manual inventory, or extend the AGENTS.md exhaustiveness requirement to the docs that enumerate packs [convention-packs-20261102T023808-jay-flowers, documentation-drift-20261102T023806-jay-flowers, documentation-20261102T021407-jay-flowers].

At spec review, derive CLI and file-ownership documentation tasks from searches for the flag and behavior verbs such as “appended,” “overwritten,” “skipped,” “updated,” “deployed,” and “seeded,” not from recalled passages [documentation-planning-20261102T013524-jay-flowers]. The override-stub plan covered configuration prose but missed the CLI reference's `--force` row and ownership model and architecture's stale append-only wording; every hit should be assigned to a task or verified unaffected [documentation-planning-20261102T013524-jay-flowers].

For a tracked artifact removal or rename, search for its filename, the replaced command, and renamed identifiers across README, QUICKSTART, docs, the `.opencode` command, agent, and skill instructions, and unarchived sibling OpenSpec deltas [documentation-pipeline-20261105T183450-jay-flowers]. The sweep for `package-lock.json`, `npm ci`, and `manifest-lock` in PR #957 confirmed that docs and QUICKSTART had no stale references after the change [documentation-pipeline-20261105T183450-jay-flowers]. For scaffold behavior changes, search user-facing docs and README for the artifact path even when canonical ownership docs are already updated, because security-remediation runbooks also make claims about current tool behavior [documentation-pipeline-20261110T152114-jay-flowers]. The runtime-dependency merge updated architecture, AGENTS.md, and CHANGELOG but missed the hero-repository runbook in `docs/osv-transitive-scan.md`, which still said `uf init` rewrites `.opencode/package.json` to keep only `devDependencies` and `uf doctor` compares each direct pin [documentation-pipeline-20261110T152114-jay-flowers].

### In-change staleness feedback

Docs written earlier in a change go stale as review-phase fixes
land: corrections must feed back into CHANGELOG entries,
design.md claims, usage docs, and filed gate-issue bodies in
the same commit. Mid-review scope expansion requires
re-deriving the doc-gate task's scope phrase from the full
post-expansion surface. Identical `index <before>..<after>`
blob hashes across canonical/mirror hunks prove pair sync;
drift tests remain authoritative.

When a review fix adds or changes tests, refresh test counts and coverage from the final verification run; reviewers should compare recorded metrics with preflight output [documentation-20261028T231756-jay-flowers]. When a fix changes a documented mechanism, recheck field names, keys, and thresholds in filed work orders in the same change as the CHANGELOG correction, and cite the affected issue in the fix commit [documentation-pipeline-20261025T185035-jay-flowers]. In PR #815, website#322 still described an `iteration` field after the implementation moved to gate-specific free-form data keys and the scaffold test required the old field to be absent [documentation-pipeline-20261025T185035-jay-flowers].

### Deferral routing (in-PR fix vs tracked follow-up)

Before granting a scope-cut sibling gap follow-up treatment:
(1) are the incomplete mandates lines the current diff added?
New mandates carry their failure-contract obligation, so
changed-line impact keeps the fix in-PR. (2) Does the change's
own record (CHANGELOG, proposal Impact) claim the behavior in
those siblings? Then deferral would merge a false record; port
the semantics or narrow the claim. Gaps in pre-existing,
untouched sibling text legitimately route to a tracked
follow-up. Unnamed "follow-up issues" have no enforcement path:
every deferral needs a filed issue by number or a tasks.md item
owning the filing, with the gap's scope verified by grepping
the deferred artifacts for the signature text. Issue-filing
tasks must encode both closure requirements in the task line:
record the filed issue number and apply the target repo's `docs`
label, because the Curator's duplicate checks search by label and
keyword (`gh issue list --label docs --search <keyword>`) and cannot
find an unlabeled issue [documentation-pipeline-20261025T164507-jay-flowers, documentation-gate-20261025T171520-jay-flowers].

For out-of-scope legacy ordinal references, record a name-based conversion as a follow-up comment on the change's documentation-gate issue [documentation-gate-20261102T020105-jay-flowers]. When later work fixes a tracked defect by a different means, cross-reference the issue: #747's stale ordinals were renumbered, but the requested name-based wording was not applied [documentation-gate-20261102T020103-jay-flowers].

### Documentation-gate planning and review

For user-facing Unbound Force changes, plan two cumulative gates: the in-repo AGENTS.md tracking issue and the `unbound-force/website` issue required before merge by the org constitution's Development Workflow → Cross-Repo Documentation rule [content-pipeline-20261031T213217-jay-flowers, documentation-pipeline-20261030T194251-jay-flowers]. The local restatement does not replace the website gate, and a complete CHANGELOG plus in-command docs does not satisfy it; scaffolded commands and review-dispatch plugin changes are user-facing [documentation-20261024T160645-jay-flowers, documentation-pipeline-20261030T194251-jay-flowers]. Use a verified issue pair as precedent, such as tier routing's in-repo #772 and website #314 [documentation-20261024T160645-jay-flowers].

Apply both gates independently to each user-facing change unit in a PR, including the author's original work and any fix-ci repair additions; asymmetric Docs references in sibling CHANGELOG entries are a signal to investigate, not evidence that one filing covers both [documentation-pipeline-20261110T194951-jay-flowers]. In PR #1024, the effect-osv-override entry cited #1034 but the adjacent triage-issue-heredoc entry had no Docs reference, and the missing gate flagged in council run 2 remained unresolved at head `705244a4` [documentation-pipeline-20261110T194951-jay-flowers].

For an OpenSpec tool-result change, keep three artifacts aligned: proposal Impact names every affected surface with live-verified references, a numbered design decision states the documentation delta and constitutional obligation, and executable tasks prescribe the CHANGELOG content, the exact docs semantics, both filings, and recording both numbers in the PR body [documentation-pipeline-20261102T151739-jay-flowers]. For user-facing command changes, preserve the change record's Spec and Docs references, including both tracker numbers, and cite the fixing issue where applicable [documentation-20261029T002848-jay-flowers, documentation-surfaces-20261028T202235-jay-flowers].

For each rewritten `.opencode/commands/` workflow, grep `docs/` for the command, compare the existing workflow descriptions with the spec deltas, and use the original change's documentation tasks to recover inherited touchpoints [documentation-pipeline-20261108T171705-jay-flowers]. In PR #993, `tasks.md` covered implementation, mirrors, tests, and validation but not the docs pages, leaving `docs/usage.md` and `docs/architecture.md` describing the old four-option feedback workflow and in-loop review-council gate even though CHANGELOG and AGENTS.md were updated [documentation-pipeline-20261108T171705-jay-flowers].

Put both closure requirements directly in the filing task: apply `--label "docs"` at creation and record the filed issue number in the change artifacts at filing time [documentation-gate-20261025T171520-jay-flowers, documentation-pipeline-20261025T164507-jay-flowers]. Include the full filing command with label and title, a body enumerating the user-visible changes, and a disposition for related open issues; search by keyword without a label filter as well as with one so unlabeled duplicates are visible [documentation-pipeline-20261030T194251-jay-flowers, documentation-gate-20261025T171520-jay-flowers]. PR #815 showed both failure modes: the local companion #819 needed a label correction, and website#322 was invisible to label-filtered searches despite its number having been recorded [documentation-pipeline-20261025T164507-jay-flowers, documentation-gate-20261025T171520-jay-flowers].

Treat filing claims in the CHANGELOG, proposal, or notes as unverified until `gh issue view <N> --repo <owner>/<repo> --json number,title,state,labels,body` confirms the issue is open, correctly labeled, and covers the claimed content [documentation-20261029T115912-jay-flowers, documentation-pipeline-20261031T025132-jay-flowers]. Use the target repo explicitly for cross-repo citations and inspect labels on the issue itself, since a label-filtered list cannot return an unlabeled issue [documentation-20261029T115912-jay-flowers, documentation-gate-20261025T171520-jay-flowers]. Before requesting changes for a missing, closed, or unlabeled citation, search for matching open coverage; a valid open issue counts even if the change record failed to cite it [documentation-pipeline-20261031T025132-jay-flowers].

When verifying existing filings, search both `docs` and `documentation` or use an unfiltered keyword search: #825 tracks the inconsistent label namespace, and review-dispatch-consumer-bounds issue #960 carries only `documentation` [documentation-pipeline-20261105T174841-jay-flowers]. If a checked `tasks.md` gate omits the numbers, run `--state all --search "<change-name>"` in both `unbound-force/unbound-force` and `unbound-force/website`, then read the issue bodies to confirm they name the change and cover its user-facing scope [documentation-pipeline-20261105T174841-jay-flowers].

For a docs-only follow-up, verify three artifacts: a CHANGELOG entry in the diff in the established `- <change-name>: <summary> (<issue>)` format, an open and matching in-repo tracking issue labeled `docs`, and the website issue linked from that tracker [documentation-pipeline-20261110T230606-jay-flowers]. Review context can mark cross-repo links “not validated,” so check the link directly with `gh issue view <N> --repo unbound-force/website` before approving [documentation-pipeline-20261110T230606-jay-flowers]. A docs-only PR that introduces no new capability does not need a separate blog or tutorial issue [documentation-pipeline-20261110T230606-jay-flowers].

### Documentation-issue triage

Re-read each tracked artifact before acting: a later change can partially resolve an issue, renumber its anchors, or add a reference unrelated to the original work [documentation-gate-20261102T020103-jay-flowers, documentation-gate-20261101T230102-jay-flowers]. Date no-update search assertions in issue bodies, and check chronology and behavior scope before treating a new hit as proof that the earlier assessment was wrong [documentation-gate-20261101T230102-jay-flowers]. In #838, the later Delegation Model Matrix reference in `docs/configuration.md` belonged to #893's scope, not to the behavior the earlier issue cleared [documentation-gate-20261101T230102-jay-flowers]. Read AGENTS.md directly when a grep result conflicts with known text [documentation-gate-20261102T020103-jay-flowers].

Re-verify founding-change issue inventories against the current artifact, or explicitly scope the list to the founding change: #720's determinism pack range of DE-001 through DE-004 was accurate at filing, but later changes extended the pack through DE-008 and had their own docs issues [documentation-drift-20261102T021405-jay-flowers]. When closing an issue as superseded, compare page lists item by item and explicitly carry forward, resolve, or rule out every dropped item; #827 omitted #478's still-unresolved README request despite the “same pages” claim [documentation-gate-20261025T183455-jay-flowers].

For interaction-model changes, confirm the source work landed by checking completed tasks and recorded CI-parity runs, then verify all copies of the old behavior and consolidate overlapping rewrites [issue-triage-20261101T232112-jay-flowers]. The `/uf.unleash` switch from exit-on-ambiguity to interactive clarification with defer fallback affected both usage's Go Fully Autonomous section and architecture's Autonomous Mode section; #840 was deliberately routed to consolidate with #739 [docs-synchronization-20261101T232103-jay-flowers, issue-triage-20261101T232112-jay-flowers]. Acceptance requires both removing the superseded passage and describing the replacement behavior [issue-triage-20261101T232114-jay-flowers].

Check terminology as well as coverage: a search for a new mechanism's short name can reveal an existing meaning, as when #819's automatic build/test fix loop collided with `/uf.fix-ci`'s human-gated “Gated fix loop”; choose distinct canonical terms [issue-triage-20261102T001321-jay-flowers]. Docs and tutorial issues for the same change are complementary when their deliverables differ: the docs issue owns reference updates, while the tutorial owns the guided workflow and decision points; verify the distinction and cross-reference rather than closing by keyword overlap [issue-triage-20261101T225744-jay-flowers].

## History

- Cross-command consistency (2026-06-23): reviewers flag DRY
  violations when shared command-file instructions differ in
  substance; copy from the most complete version.
- Proposals-array claim fixes (fix-triage-issue-dispatch-docs,
  PR 761, 2026-10-19): the false claim that `dispatch_review_runs`
  returns a validated `proposals` array survived at dispatch
  sections of uf.review-council, uf.review-pr, and uf.triage-issue
  while corrections landed elsewhere in the same files, and the
  CHANGELOG overclaimed the counts-only contract. All instances
  now scope to the consolidate_dispatch no-provenance payload
  (~333/~442/~345), each followed by "Never source the proposals
  from dispatch_review_runs".
- Two-tier text sweep (unleash-tier-routing, 2026-10-20): after
  the quick tier landed, stale "two tiers"/"both Speckit and
  OpenSpec" text survived in usage.md, architecture.md, README,
  QUICKSTART, and heroes.md; swept repo-wide, zero hits remain.
- Plugin-version lockstep fix (PR 761 feedback, 2026-10-19): the
  Node engine floor shipped as four surfaces carrying three
  values (manifest engines, AGENTS.md bullet, README, FR-007);
  reconciled, and AGENTS.md now documents plugin 1.19.0.
- Deferral rule (20261019T204946): legitimized tracked
  follow-ups for pre-existing gaps; diff-added mandates and
  record-claimed behaviors stay in-PR.
