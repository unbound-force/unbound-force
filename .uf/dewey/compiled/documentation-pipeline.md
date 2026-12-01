---
tier: draft
compiled_at: 2026-12-01T21:23:12Z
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
topic: documentation-pipeline
synthesis_model: gpt-6.2-sol
---

# Documentation Pipeline

## Claim-level verification

The verification unit for a false-claim correction is the claim, not the section. Grep the claim's signature text and paraphrases (field names like `runs_completed`, not just tool names) across all command files, scaffold mirrors, `docs/`, and `AGENTS.md`. False tool-output claims live at two sites per command: the call-site description (“The tool returns `<fields>`…”) and the consumption site (“use the `<field>` from…”); a scope derived from one site misses the other. After editing, re-grep at head SHA and require zero surviving hits before writing any CHANGELOG scope sentence.

Triage hits into three buckets: embedded prose copies of the corrected claim (fix them); normative references citing a corrected command's protocol sections (inherit the fix); bare call instructions making no output claim (no action). Use `replaceAll` only after verifying every occurrence is in scope; exclude archived specs, changelogs, and test logic. Grep evidence cited in specs is itself a claim: quote actual results, never “no X references.” Cross-repo completion claims need target-repo verification before past-tense recording; done means a committed branch or PR with both tracking issue numbers, never uncommitted website edits.

- **Search clauses, not sentences.** Use the shortest stable fragment that can survive Markdown wrapping, then read the surrounding passage. Quoted text is a better acceptance anchor than a line number: verify that the old claim is gone and the replacement describes the new behavior. For `/uf.unleash` clarify and exit semantics, check both `docs/usage.md` (“Go Fully Autonomous”) and `docs/architecture.md` (“Autonomous Mode”) in lockstep. The copies wrap differently, and #840's cited locations shifted within days. If grep reports no matches for known `AGENTS.md` text, read the file directly. [docs-synchronization-20261101T232103-jay-flowers, documentation-gate-20261027T011437-jay-flowers, issue-triage-20261101T232114-jay-flowers, documentation-gate-20261102T020103-jay-flowers]
- **Search summaries as well as normative text.** Grep load-bearing clauses of the old and new behavior through command frontmatter and Description bullets, operative protocol, mirrors, spec and design, proposal “What Changes,” and checked task text. PR #839 corrected Delegation 2 to an expected commit-approval handoff in the protocol, spec, and design, while the command Description still promised a commit, push, and PR, and the proposal and checked task still expected a PR URL. [documentation-gate-20261027T135921-jay-flowers]
- **Fix the procedure, not just the learning.** A retrospective note is not a substitute for correcting the command and scaffold mirror, spec, design, and filed docs issues. In PR #839, the new learning identified two tier-routing variants that pause before a durable checkpoint exists and clarified that rerun prompts still need the work-item description. The shipped instructions still made the unqualified resume claim, and the issue bodies omitted the prompt requirement. Require a text correction or a recorded accepted trade-off before merge. [documentation-gate-20261026T194939-jay-flowers]

## Lockstep contracts and scaffold parity

A lockstep group declaring one factual constraint across surfaces (manifest field, README prose, `AGENTS.md` bullet, spec FR) must reconcile every surface to a single authoritative upstream value, diffed as one check. Disjunctive ranges with gaps (`ini` 7: `^22.22.2 || ^24.15.0 || >=26.0.0`) cannot be expressed as a single-value floor; declare the verbatim range. Value-asserting tests ship in the same commit as the correction. Any `package.json` bump must be paired with an `AGENTS.md` Technology Stack update in the same change (now `@opencode-ai/plugin` 1.19.0, in sync).

- **Invocation shapes:** Grep every writer of the invocation and diff the prescribed payloads at the governing rule or design decision, operative numbered steps, terminal `CHECKPOINT` markers, and prose that promises the “same shape.” In PR #868, commit `edb7ac9f` updated step 4.0 and design D8 to the full two-field increment shape but left step 4.2 and the Phase 4 checkpoint at `{"iteration": N}`. A shallow merge cannot clear the stale flag with that partial write. [command-design-20261029T154732-jay-flowers]
- **Caller-visible output:** Update rendering code, tool description, CHANGELOG, and command-template decision-point examples together. For `dispatch_review_runs`, the inventory is **five canonical templates and five mirrors**: `uf.review-council`, `uf.review-pr`, `uf.triage-issue`, `uf.address-feedback`, and `uf.unleash` (both spec-review and code-review dispatch). Search `dispatch_review_runs:` and `(correlation_id <id>)` separately across `.opencode/commands/` and `internal/scaffold/assets/opencode/commands/`. PR #949's #946 fix added ` — error: <message> (retryable: <bool>)` to non-ok summaries but left the templates describing only success; feedback that named the first four commands missed `uf.unleash`. Mirror drift tests enforce byte parity, not agreement with tool behavior. [documentation-drift-20261104T152435-jay-flowers, documentation-drift-20261104T152439-jay-flowers, documentation-drift-20261104T152444-jay-flowers]
- **Config templates and extension points:** Diff the seeded template's commented field list against the schema and grep the template and configuration reference for every author-facing execution requirement: environment variables, cwd by run mode, and exit codes. The `.uf/preflight.yaml` example omitted `timeout_seconds` (default 600, max 3600) despite its presence in the schema and reference. The template also omitted `UF_PREFLIGHT_PROJECT_ROOT` even though PF-FR-009, design D5, code, a test, and website #373 covered it; soft-gate baseline reruns use a merge-base worktree as cwd, where git-excluded `.uf/` trees are absent. Update the canonical template and its byte-identical scaffold mirror together. [documentation-20261102T200844-jay-flowers, documentation-20261102T212349-jay-flowers]
- **Schema-backed codes and samples:** Grep `schemas/` for sibling codes and inspect the constraint before planning a registry edit. `runError.code` in `schemas/review-dispatch/v1.0.0.schema.json` uses `^[a-z][a-z0-9_]*$`, so `host_model_structural` needs no schema change; an enum would need a same-PR update. Review example artifacts for newly misleading content without treating pre-existing tension as introduced by the diff: `valid-local-review-dispatch.json` illustrates `host_model_unavailable` inside `runs[]`, although host-resolution failures exit before execution and write no run file. [documentation-pipeline-20261102T174755-jay-flowers]

Identical `index <before>..<after>` blob hashes across canonical/mirror hunks prove pair sync; drift tests remain authoritative.

## Inventory and documentation-impact sweeps

Enumeration drift outruns command-name greps: tier counts, step numbers, and branch prefixes go stale in entry-point docs (README, QUICKSTART, `docs/`) and the command's own frontmatter. Sweep tier-count phrasing (“two pipelines,” “N tiers,” “both X and Y”), framework enumerations, and external step citations (“uf.unleash Step N” in `AGENTS.md`). Keep line budgets stable so test anchors do not shift, and cover every hit in the tracking issue's impact list.

- **Routing constraints and step references:** When a spec bounds a selection criterion, grep every doc presenting it. For #826, the tier-routing risk floors are in `uf.unleash.md` and the tier-routing `SKILL.md`, and are enforced by the plugin's `ROUTE_RISK_FLOOR` rejection with table-driven tests. Website docs already cover them; the remaining gaps verified in triage were the `docs/usage.md` workflow table and the `AGENTS.md` Quick row. Use step names for cross-command references (“the Code Review step of `/uf.unleash`”), not bare ordinals. The later tier-routing change corrected #747's stale Step 8 references to “Step 6, Code Review” without fully applying the requested name-based form. For legacy references outside the current scope, record the conversion on the docs-gate issue. [issue-triage-20261101T233554-jay-flowers, documentation-gate-20261102T020103-jay-flowers, documentation-gate-20261102T020105-jay-flowers]
- **New commands:** Grep a sibling command across live Markdown and classify references by purpose. For `uf.rebase-pr`, the three row-bearing tables were `AGENTS.md` PR Review Commands, `docs/usage.md` Quick Reference, and `docs/architecture.md` Review Commands. Also check the `AGENTS.md` Project Structure count against committed `.opencode/commands/*.md`, scaffold mirrors and `expectedAssetPaths`, QUICKSTART's “What Gets Scaffolded” count, and the architecture scaffolded-command inventory. The in-flight command made 33 files on disk before the committed count rose from 32; the scaffold inventory moved from 11 to 12. QUICKSTART is a scaffold-count surface, not a slash-command table. Do not add rows to README's dispatch-specific examples, `docs/heroes.md` capability prose, review-voice packs, the review-context skill table, or historical artifacts merely because a sibling appears there. `CLAUDE.md` was absent when checked. Use the established CHANGELOG footer to record the spec, fixed issue where applicable, and both docs issue numbers. [documentation-20261029T002848-jay-flowers, documentation-surfaces-20261028T202235-jay-flowers]
- **New tracked paths and convention packs:** Run the full CHANGELOG / `AGENTS.md` / README check for structural changes, not only the configuration-doc task. New `.uf` files, schema directories, and repo-local packs can affect Project Structure or Convention Packs; a pack omitted from the `AGENTS.md` list is undiscoverable to agents relying on that list. For every new pack, skill, or scaffolded asset, check architecture's “Scaffolded Files” and “Pack Types,” usage's “Customization,” and the CLI reference's `uf init` prose. Prefer directory pointers or generated listings for user-facing docs; if retaining hand-maintained lists, extend an exhaustiveness check to them. In #719 triage, later work had repaired earlier omissions, but `docs/usage.md` and `docs/architecture.md` still listed only 15 of 18 packs, missing `determinism.md`, `meta-prompt.md`, and `meta-prompt-custom.md`; `AGENTS.md` listed all 18 under its explicit exhaustiveness requirement. Recount from `.opencode/uf/packs/`, not the original issue. [content-pipeline-20261031T213219-jay-flowers, convention-packs-20261102T023808-jay-flowers, documentation-20261102T021407-jay-flowers, documentation-drift-20261102T023806-jay-flowers]
- **CLI flags and ownership:** Build the impact list from a live vocabulary sweep, not recalled passages. Search the flag and verbs such as “appended,” “overwritten,” “skipped,” “updated,” “deployed,” and “seeded.” The override-stub change's plan covered configuration prose but missed the CLI reference's `--force` blanket overwrite promise, its two-class ownership introduction, and architecture's “appended” wording after the managed block gained upgrade-in-place behavior. Give every hit a doc task or a verified no-change disposition. [documentation-planning-20261102T013524-jay-flowers]

## Documentation gates and review evidence

User-facing changes in the Unbound Force meta repo require **both** a repo-local docs issue and an `unbound-force/website` tracking issue before the implementing PR merges. Derive the website obligation from the org constitution's Development Workflow → Cross-Repo Documentation rule; `AGENTS.md` restates only the local gate. Scaffolded commands and review-dispatch plugin changes are user-facing; a complete CHANGELOG and in-command docs do not substitute for the issues. Precedents include tier routing (#772 / website #314), delegation contract (#791 / website #317), and dispatch recovery (#766 / website #313, plus tutorial #767). A proposal calling its change user-facing while scheduling just one filing is a spec-review signal. [content-pipeline-20261031T213217-jay-flowers, documentation-20261024T160645-jay-flowers, documentation-pipeline-20261030T194251-jay-flowers]

For a user-visible tool-result change, align proposal Impact, a numbered design decision, and executable tasks. Impact names the affected surfaces and verifies the live sections and ranges; design states the exact semantic change and the constitutional obligation; tasks prescribe the CHANGELOG content, page edits, and both filings, cite precedent, and require both issue numbers in the PR body. The host-resolution failure-class split followed this pattern for its changed error and retryability semantics. [documentation-pipeline-20261102T151739-jay-flowers]

- **File and record:** Each checked filing task must require both `--label docs` and recording the issue number in the change artifacts at filing time. Search both target trackers by label and keyword, also run an unfiltered keyword search, and record the disposition of adjacent open issues with immutable references. Include the full filing command with repo, label, and title, and a body listing the user-visible changes. An unlabeled issue is invisible to `gh issue list --label docs`; PR #815 exposed that problem in local #819 and website #322. [documentation-pipeline-20261030T194251-jay-flowers, documentation-gate-20261025T171520-jay-flowers, documentation-pipeline-20261025T164507-jay-flowers]
- **Verify before approval:** Notes, proposals, CHANGELOG footers, and PR references are claims, not evidence. Use `gh issue view <N> --repo <owner>/<repo> --json number,title,state,labels,body` to verify the tracker, open state, label, and scope; specify `--repo` for cross-repo citations. Check for existing open coverage before calling an issue missing. A matching open issue can satisfy the gate even if uncited; a missing, closed, mislabeled, or wrong-scope cited issue does not. If no valid coverage exists, request changes (HIGH). PR #860's #859 / website #341 and PR #882's #880 / website #349 passed direct verification. [documentation-20261024T160645-jay-flowers, documentation-20261029T115912-jay-flowers, documentation-pipeline-20261031T025132-jay-flowers, documentation-gate-20261025T171520-jay-flowers]
- **Verify completeness separately from accuracy:** Read each disposition-table row's cited passage, then sweep a wrap-safe fragment across all of `docs/`, README, QUICKSTART, and `docs/heroes.md`; the table cannot account for pages it never names. Record actual sweep results. For the corresponding website task, a source-filtered Dewey search (`source_id: disk-website`) can replace “if documented” with a named checklist: website #335 implicated the `unleash-in-practice.md` blog post and the `common-workflows.md` getting-started page. For behavior follow-ups, verify that the source change landed using its completed tasks and recorded CI-parity runs. Interactive clarify deliberately deferred edits for #840 to consolidate with #739's rewrite of the same two sections. [documentation-gate-20261027T132015-jay-flowers, documentation-gate-20261027T011437-jay-flowers, issue-triage-20261101T232112-jay-flowers, docs-synchronization-20261101T232103-jay-flowers]

## In-change staleness and durable evidence

Docs written earlier in a change go stale as review fixes land. Corrections must feed back into CHANGELOG entries, `design.md` claims, usage docs, and filed gate-issue bodies in the same commit. Mid-review scope expansion requires re-deriving the doc-gate task's scope phrase from the full post-expansion surface.

- **Refresh measurable claims from the final verification run.** If a fix loop adds or modifies tests, diff the change-record figures against final pre-flight output. The per-run-timeout CHANGELOG recorded 95.27% statements, 88.1% branches, and 127 dispatch-suite tests before the fix loop; the final coverage was 95.35% and 88.23% against unchanged 94/85 floors. The change record must describe the merged state, not an intermediate run. [documentation-20261028T231756-jay-flowers]
- **Refresh filed work orders when the mechanism changes.** Check issue-body field names, keys, and thresholds in the same change that updates the command, mirror, and CHANGELOG; cite the tracking issue in the fix commit. In PR #815, website #322 still described a checkpoint `iteration` field after the implementation moved to gate-specific free-form keys (`data.fixLoopPhase[N]`, `quick-fix-budget` / `data.fixLoopQuick`, and `data.fixLoopPreflight`) and the scaffold test pinned `iteration:` absent. [documentation-pipeline-20261025T185035-jay-flowers]
- **Re-verify pivotal tool results after context compression.** Confirm returned diff and artifact paths exist on disk, query the correlation ID or diff UUID globally in `opencode.db` via `db_search`, and check durable checkpoint records rather than trusting a compressed summary. The 2026-11-01 quick-tier run recorded a phantom APPROVE (`2a3556dd`, no artifact or dispatch-store entry) and a phantom capture/`make check` round (`fd606da3`, no diff file and invented test counts). Append a correction to any progress note that recorded an unverified result as fact. [context-management-20261101T174945-jay-flowers]

## Deferrals, supersession, and issue triage

Before granting a sibling gap follow-up treatment, ask whether the incomplete mandate was added by the current diff and whether the change's own CHANGELOG or proposal Impact claims the behavior for that sibling. New mandates carry their failure-contract obligation, so changed-line impact keeps the fix in-PR. A deferral that would merge a false record also stays in-PR: port the semantics or narrow the claim. Pre-existing, untouched gaps can go to a tracked follow-up. Every deferral needs a filed issue by number or a `tasks.md` item owning the filing, with scope verified by grepping the deferred artifacts for the signature text.

- **Preserve scope when superseding.** Compare the old and new page lists item by item. Carry over each unresolved item or explicitly mark it resolved or no longer applicable. Closing #478 as superseded by #827 under a “same pages” claim orphaned the README request to mention the starter constitution in the `uf init` description. [documentation-gate-20261025T183455-jay-flowers]
- **Re-read current artifacts before acting on a follow-up.** Later changes can fix part of a gap or fix it differently; cross-reference the original issue when that happens. Date no-update grep assertions and distinguish a later reference from a false original claim. The `/uf.run-pipeline-plan` reference now in `docs/configuration.md` came from the later Delegation Model Matrix change (#893), concerns model selection, and did not invalidate #838's filing-time result or its no-update disposition. Recheck enumerations too: #720's `determinism.md` range DE-001–DE-004 was accurate for the founding change, but subsequent changes tracked by #762, #781, and #791 extended it through DE-008. Use the current range or explicitly scope the list. [documentation-gate-20261101T230102-jay-flowers, documentation-gate-20261102T020103-jay-flowers, documentation-drift-20261102T021405-jay-flowers]
- **Distinguish overlapping deliverables and terminology.** Docs and tutorial issues for the same change are complementary if one updates reference pages and the other guides an audience through a workflow. Verify labels and deliverables before deduplicating, and cross-reference the pair when both are valid. Search the new mechanism's short name across user-facing docs as well: #819 needs a distinct term for `/uf.unleash`'s automatic build/test repair loop because “Gated fix loop” already describes `/uf.fix-ci`'s human-gated CI diagnosis. [issue-triage-20261101T225744-jay-flowers, issue-triage-20261102T001321-jay-flowers]

## History

- **Cross-command consistency (2026-06-23):** Reviewers flag DRY violations when shared command-file instructions differ in substance; copy from the most complete version.
- **Proposals-array claim fixes (fix-triage-issue-dispatch-docs, PR #761, 2026-10-19):** The false claim that `dispatch_review_runs` returns a validated `proposals` array survived in dispatch sections of `uf.review-council`, `uf.review-pr`, and `uf.triage-issue` while corrections landed elsewhere in the same files, and the CHANGELOG overclaimed the counts-only contract. All instances now scope to the `consolidate_dispatch` no-provenance payload (~333/~442/~345), each followed by “Never source the proposals from dispatch_review_runs.”
- **Two-tier text sweep (unleash-tier-routing, 2026-10-20):** After the quick tier landed, stale “two tiers” / “both Speckit and OpenSpec” text survived in `usage.md`, `architecture.md`, README, QUICKSTART, and `heroes.md`; swept repo-wide, zero hits remain.
- **Plugin-version lockstep fix (PR #761 feedback, 2026-10-19):** The Node engine floor shipped as four surfaces carrying three values (manifest engines, `AGENTS.md` bullet, README, FR-007); reconciled, and `AGENTS.md` now documents plugin 1.19.0.
- **Deferral rule (20261019T204946):** Legitimated tracked follow-ups for pre-existing gaps; diff-added mandates and record-claimed behaviors stay in-PR.
