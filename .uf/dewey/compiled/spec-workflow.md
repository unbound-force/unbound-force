---
tier: draft
compiled_at: 2026-12-14T10:07:51Z
compiled_by: dewey-distill-auto
sources:
  - openspec-workflow-20260623T195615-jay-flowers
  - specify-cli-20260811T174019-jay-flowers
  - openspec-conventions-20261010T140556-jay-flowers
  - openspec-parallel-markers-20261012T000228-jay-flowers
  - spec-workflow-20261015T182731-jay-flowers
  - spec-workflow-20261022T192854-jay-flowers
  - spec-workflow-20261031T133102-jay-flowers
  - documentation-20261107T195532-jay-flowers
  - documentation-pipeline-20261105T183502-jay-flowers
  - instruction-clarity-20261207T174355-jay-flowers
  - instruction-lint-20261109T212640-jay-flowers
  - instruction-quality-20261115T162643-jay-flowers
  - issue-triage-20261102T013054-jay-flowers
  - issue-triage-20261102T023535-jay-flowers
  - issue-triage-20261102T024325-jay-flowers
  - issue-triage-20261102T025833-jay-flowers
  - issue-triage-20261102T035452-jay-flowers
  - openspec-20261029T182748-jay-flowers
  - openspec-20261102T013527-jay-flowers
  - openspec-20261103T213123-jay-flowers
  - openspec-20261104T142424-jay-flowers
  - openspec-20261104T200837-jay-flowers
  - openspec-20261104T200845-jay-flowers
  - openspec-20261104T225834-jay-flowers
  - openspec-20261105T144525-jay-flowers
  - openspec-20261105T162734-jay-flowers
  - openspec-20261105T162737-jay-flowers
  - openspec-20261105T183345-jay-flowers
  - openspec-20261106T144810-jay-flowers
  - openspec-20261106T235839-jay-flowers
  - openspec-20261108T171656-jay-flowers
  - openspec-deltas-20261106T180906-jay-flowers
  - openspec-governance-20261105T162729-jay-flowers
  - openspec-governance-20261106T235845-jay-flowers
  - openspec-governance-20261107T160205-jay-flowers
  - review-posting-20261108T231640-jay-flowers
  - risk-documentation-20261105T160940-jay-flowers
  - spec-authoring-20261028T202231-jay-flowers
  - spec-authoring-20261104T224930-jay-flowers
  - spec-authoring-20261104T224932-jay-flowers
  - spec-authoring-20261105T170124-jay-flowers
  - spec-authoring-20261105T170134-jay-flowers
  - spec-authoring-20261106T200300-jay-flowers
  - spec-authoring-20261115T195958-jay-flowers
  - spec-authoring-20261120T170558-jay-flowers
  - spec-authoring-20261120T181924-jay-flowers
  - spec-consistency-20261116T012915-jay-flowers
topic: spec-workflow
synthesis_model: gpt-6.2-sol
---

# Spec Workflow

## Current State (October 2026)

### Three Tiers

All non-trivial changes route into one of three spec tiers:

| Tier | Tool | Scope | Artifacts | Branch |
|------|------|-------|-----------|--------|
| Strategic | Speckit | >= 3 stories or cross-repo | specs/NNN-*/ | NNN-<name> |
| Tactical | OpenSpec | < 3 stories, single-repo | openspec/changes/* | opsx/<name> |
| Quick | /uf.unleash routing | trivial fixes, chores, docs | none | quick/<name> |

Quick-tier changes carry no spec artifacts but run full quality gates.
Speckit pipeline: constitution -> specify -> clarify -> plan -> tasks ->
analyze -> checklist -> implement.

### Ordering and Phase Boundaries

- Constitution before specs; spec before plan; plan before tasks; tasks
  before implementation.
- Spec artifacts MUST be committed and pushed before implementation
  begins. opsx-propose never commits artifacts by design, so the
  /uf.unleash implement phase can land commits on opsx/<name> while
  openspec/changes/<name>/ stays untracked; guard reviewers flag this
  mixed state (the review context's working-tree note shows the
  committed/uncommitted/untracked split) and remediation is to commit
  and push spec artifacts together with the implementation edit before
  /uf.finale creates the PR.
- Before merge, reconcile review-phase learnings that contradict
  design.md decisions or proposal claims (observed on PR #733, where
  design rationale claimed enforcement a same-PR learning disproved):
  either act on the learning or amend the rationale to cite it as a
  tracked follow-up. Shipping both leaves an inconsistent change record;
  future contributors trust the design doc over the learning.
- When a mid-workflow amendment changes a fact restated in other artifacts, sweep the whole change directory, not just the artifact being amended [spec-workflow-20261031T133102-jay-flowers].
  In unbound-force's `forward-aggregate-correlation-id` change, `tasks.md` task 5.4 added constitution principles V and VI after council review and updated `proposal.md`'s assessment to six principles, but the Context section of `design.md` still read “all four principles PASS” [spec-workflow-20261031T133102-jay-flowers].
  Before closing the amendment task, grep the change directory for restatements of the amended fact (for example, “principles PASS” and “four principles”) and update every hit [spec-workflow-20261031T133102-jay-flowers].
- If the PR's closes list grows beyond the proposal's documented scope, reconcile the change record before council review: add a What Changes bullet or Bundled fixes note per fix, a task for each, and a Spec pointer on each corresponding changelog entry [openspec-20261104T142424-jay-flowers]. Standalone changelog change names with a Fixes reference but no Spec reference or matching change directory are a signal that the feature branch silently outgrew its artifacts [openspec-20261104T142424-jay-flowers].
- When review corrects the format of a deliverable, update every spec requirement, task, and proposal bullet that prescribes that format so the fallback instructions cannot regenerate the defect [spec-authoring-20261028T202231-jay-flowers]. In `port-uf-rebase-pr`, review added `Fixes: #851` to the changelog entry, but the delta, task 3.4, and proposal still prescribed only Spec and Docs references [spec-authoring-20261028T202231-jay-flowers].

### Tier Routing and Risk Floors

/uf.unleash routes changes via the tier-routing skill (Oct 19-20, 2026):

- Scope signals select quick vs. spec tier.
- Escalate-only risk floors forbid quick for security-sensitive, auth,
  data-loss, and public-API-breaking changes.
- Issue references (#NNN or URL) resolve via gh.
- ON_MAIN and UNRECOGNIZED_BRANCH states trigger routing.
- A quick-tier label does not remove the obligation to reconcile live spec contracts: correct code and tests can still leave unarchived plugin-tool requirements mandating obsolete behavior, including weaker fail-closed controls [openspec-20261103T213123-jay-flowers, openspec-governance-20261105T162729-jay-flowers]. If the council finds that the change crossed a risk floor, put the retroactive OpenSpec record and the reconciliation of affected live deltas on the same branch before merge [openspec-governance-20261105T162729-jay-flowers, openspec-governance-20261107T160205-jay-flowers, openspec-20261105T144525-jay-flowers].

### Task Bookkeeping

- Mark checkboxes [x] immediately on completion.
- [P] marks parallel-eligible tasks; verify independence first. [P] is
  validated at the file level, not task-independence: two logically
  independent tasks editing the same file still violate the [P] contract
  because parallel workers conflict on that file (documented in the
  tasks.md template header, easy to overlook).
- When new tasks supersede completed ones, annotate the completed task
  with a supersession note ("superseded by tasks X.Y") instead of
  unchecking it, preserving the audit trail. Conversely, uncheck a
  completed scaffold-sync task when later tasks modify the same file,
  preventing stale scaffold copies.
- Review-dispatch plugin tool specs follow a standing 4-phase task
  structure -- (1) Tool Implementation, (2) Dual-Copy Sync, (3) Tests,
  (4) Verification -- with the FR-009 dual-copy sync requirement repeated
  verbatim across specs (build-review-prompts, dispatch-review-runs,
  fetch-pr-review-context); usable as a template for future tool additions.
- Stable task identifiers apply even when a retroactive record is authored with every checkbox already complete [openspec-20261106T235839-jay-flowers]. Check each checkbox for a leading identifier in the nearest sibling's format, such as `N.N`, `T N.N`, or `Step N`; `openspec validate --strict` does not enforce MP-016 task IDs [openspec-20261106T235839-jay-flowers].
- Give a retroactive change an explicit task to backfill the final `(Spec: openspec/changes/<name>/)` pointer on every changelog entry it canonizes, including entries edited earlier in the same fix loop [documentation-20261107T195532-jay-flowers, documentation-pipeline-20261105T183502-jay-flowers, openspec-governance-20261106T235845-jay-flowers]. In PR #948, the entries for #933, #934, and #947 kept their issue references but did not point to the same-PR record at `openspec/changes/retroactive-push-skill-contracts/` [documentation-20261107T195532-jay-flowers, openspec-governance-20261106T235845-jay-flowers].

### What Requires a Spec

Requires a spec: new features, signature-changing refactors,
multi-function test additions, agent changes, CI changes, data-model
changes. Exempt: constitution amendments, typo fixes, emergency hotfixes
(retroactively documented). When in doubt, start with OpenSpec; escalate
to Speckit if scope grows past 3 stories or crosses repos.

## OpenSpec Authoring and Review

### Artifact Structure and Checkable Requirements

- Check hand-authored changes against the repository templates: proposals need `## Capabilities` and `## Constitution Alignment`, and deltas need a `Requirement numbering:` allocation header and a `Previously:` paragraph for every MODIFIED requirement [openspec-20261104T200837-jay-flowers]. Use one `specs/<capability>/spec.md` file per capability, not a flat `specs/<capability>.md` file, and open each requirement body with `**ID: <CAP>-FR-NNN** This requirement MUST be satisfied.` [spec-authoring-20261105T170134-jay-flowers]. Use capability-prefixed FR identifiers, record the allocated and reserved ranges, and include ADDED, MODIFIED, and REMOVED headings, explicitly saying when there are no removals [spec-authoring-20261105T170124-jay-flowers]. Do not treat green CI as proof that these repository conventions were checked [spec-authoring-20261105T170134-jay-flowers].
- Put any scope qualifier that narrows a MUST in the requirement itself, not only in the design [spec-authoring-20261106T200300-jay-flowers]. In PR #957, SC-FR-005 described a package-pin check more broadly than the implementation and design D2a, which limited it to the two runtime packages and excluded the repository's test dependencies [spec-authoring-20261106T200300-jay-flowers].
- Make checkable triggers observable by pinning an exact label substring, marker string, or named upstream contract in the requirement or task's test list [spec-authoring-20261120T170558-jay-flowers]. When delegating to an existing protocol, read its output shape, state whether to select one candidate or evaluate all of them, and add a multi-candidate scenario [spec-authoring-20261120T181924-jay-flowers]. RC-FR-010 expected a single originating issue, but review-context Protocol 2 fetches up to 5 linked issues and extracts criteria from each [spec-authoring-20261120T181924-jay-flowers].
- Define new robustness terms consistently across proposal, design, and delta before writing scenarios, then test the edge case on which the interpretations diverge [spec-authoring-20261115T195958-jay-flowers]. In `feedback-triage-artifact-tool`, an unparseable filename suffix and invalid JSON content were both called a malformed round file, but they imply different next-round numbers when the affected file holds the highest round [spec-authoring-20261115T195958-jay-flowers].
- When a delta pins an exact pattern, have design decisions and tasks reference the canonical requirement instead of reproducing the pattern [spec-consistency-20261116T012915-jay-flowers]. In `heredoc-ban-escaped-and-ansic`, the design and task copies omitted the inner `\s*` from SC-FR-016, so implementing those copies verbatim would fail the pinned positive case `<<\ 'EOF'` [spec-consistency-20261116T012915-jay-flowers].

### Design Rationale and Review Ownership

- Give every risk bullet a mitigation or explicit acceptance or scope decision; the presence of a Risks section does not by itself establish acceptance [risk-documentation-20261105T160940-jay-flowers]. A compensating control can use ephemeral CI state, such as a throwaway scanner lockfile, without violating a requirement not to track or ship that file [risk-documentation-20261105T160940-jay-flowers]. When a fix resolves a documented risk, mark it resolved and record the mechanism instead of deleting the bullet [openspec-20261105T183345-jay-flowers].
- Verify non-goal rationales about sibling commands against the actual command file, not an inherited design note [review-posting-20261108T231640-jay-flowers]. PR #990 inverted the scope of `/uf.review-council` advisory posting: GitHub posting and advisory approvals exist in Code Review Mode, while Spec Review Mode does not post [review-posting-20261108T231640-jay-flowers].
- Linguist Spec Review Mode classifies instruction files by path, so a change limited to plugin TypeScript, schemas, tests, and changelog can receive a zero-finding APPROVE even when embedded tool descriptions change [instruction-quality-20261115T162643-jay-flowers]. The change's own tasks and code review still check those descriptions: the Architect owns extracted-tool code quality, and the Determinist owns whether steps belong in tools [instruction-quality-20261115T162643-jay-flowers].

## OpenSpec Lineage and Archive Reconciliation

### Find Every Affected Contract

- For each changed MUST, search for the implementing function across active and archived change specs, including older unnumbered requirements and other capability families, and account for each affected contract in the delta or amendment inventory [openspec-20261102T013527-jay-flowers]. The `ensureGitignore` amendment covered numbered scaffold requirements but missed an archived gitignore requirement that prohibited rewriting when the marker was present [openspec-20261102T013527-jay-flowers].
- Search the unarchived stack for the requirement ID, then diff a MODIFIED rewrite clause by clause against the latest predecessor's text, not just the original allocator's version: MODIFIED replaces the accumulated requirement wholesale [spec-authoring-20261104T224930-jay-flowers]. Make the `Previously:` paragraphs and numbering allocation reflect intermediate amendments as well as the original lineage [openspec-20261104T200845-jay-flowers].
- Before changing a command named in normative text, search unarchived deltas for the command even if it belongs to another capability [spec-authoring-20261104T224932-jay-flowers]. For a pinned SHA, version, threshold, or flag, search for both the old and new values across sibling capability deltas and inspect references to the underlying item for already-stale pins; update directly affected siblings in the same PR or document a pre-archive follow-up [openspec-20261106T144810-jay-flowers].
- When retiring deviation records, inventory the full footprint of the reroute—every fragment describing prose it removes—not merely the deviation class named by the authorizing issue [openspec-20261029T182748-jay-flowers]. Keep that inventory in one artifact and reference it elsewhere so parallel lists do not drift or continue to claim enforcement by a rewritten contract test [openspec-20261029T182748-jay-flowers].

### Make Supersession Survive Archive

- Treat live, completed-but-unarchived deltas as requirement records, not historical notes; a quick fix that changes their behavior must reconcile their text in the same PR rather than leave obsolete MUSTs to materialize at archive time [openspec-20261103T213123-jay-flowers, openspec-20261105T144525-jay-flowers, openspec-20261105T162734-jay-flowers]. A new MODIFIED-only delta is not durable on its own when superseded text still lives in siblings and the outcome depends on archive order [openspec-20261105T162737-jay-flowers].
- For a retroactive contract record, write a proposal, design disposition, tasks, and deltas covering every affected capability; use the latest-generation requirement text, MP-013 `Previously:` paragraphs, and MP-014 numbering informed by unarchived siblings [openspec-governance-20261105T162729-jay-flowers, openspec-20261105T162737-jay-flowers, openspec-governance-20261107T160205-jay-flowers]. For restatements of existing requirements, carry forward their allocation rather than minting new FR IDs [openspec-governance-20261107T160205-jay-flowers].
- Put inline superseded-by annotations inside every contradicted requirement's materialized text, and record archive constraints in both the superseding and superseded changes, including the delta headers, requirement prose, proposal, and design as applicable [openspec-20261105T162734-jay-flowers, openspec-20261105T162737-jay-flowers, openspec-governance-20261107T160205-jay-flowers]. A precedence sentence kept only in the change directory can disappear at archive time, leaving ADDED restatements and the clauses they replaced looking equally authoritative [openspec-20261104T225834-jay-flowers].
- If the canonical requirement does not yet exist and a new MODIFIED delta therefore has nothing to match, amend the unarchived sibling deltas in place, cite each edit by file and line, and record the archive order in the new design [openspec-deltas-20261106T180906-jay-flowers]. When reversing a whole unarchived rule set, give disposition its own task: delete the never-archived superseded changes or explicitly record their supersession in the same PR [openspec-20261108T171656-jay-flowers].
- Run `openspec validate --strict` across the unarchived stack, but review cross-change contradictions and ordering separately because validation does not detect them [openspec-governance-20261107T160205-jay-flowers, openspec-20261108T171656-jay-flowers]. If validation exposes a sibling defect outside the change's scope, document its repair as an archive precondition; PR #948 found a sibling using `specs/plugin-tools.md` instead of `specs/plugin-tools/spec.md` [openspec-governance-20261107T160205-jay-flowers].

## Instruction Templates and Generated Copies

- Section numbers are local to each command template, even when two commands implement the same change [instruction-clarity-20261207T174355-jay-flowers]. Make each reference resolve in the current file or name its destination explicitly, as in “Step 3.12 of /uf.review-pr” [instruction-clarity-20261207T174355-jay-flowers].
- For instruction-lint fixes in installed Speckit or OpenSpec commands, grep for the old wording in `.opencode/`, direct mirrors under `internal/scaffold/assets/`, and the fenced generator blocks in `uf.init.md`; update every copy in the same commit [instruction-lint-20261109T212640-jay-flowers]. Init creates the custom Speckit commands, can replace their entire Guardrails sections, and injects `opsx-propose` guardrails, so an installed-only fix can reappear on fresh installs while IL-023 misses the fenced source [instruction-lint-20261109T212640-jay-flowers]. Compare the before-and-after blob hashes of canonical files and their direct mirrors to verify byte identity [instruction-lint-20261109T212640-jay-flowers].

## Issue Triage in Spec-Governed Repositories

- Route migration trackers before judging validity: cross-repo work or work exceeding three user stories belongs in strategic Speckit, with the issue retained as an execution tracker under an umbrella issue [issue-triage-20261102T023535-jay-flowers]. Treat superseding comments as corrections to stale issue-body figures, and verify version pins against the actual `package.json` [issue-triage-20261102T023535-jay-flowers].
- Split compound upgrades when workstreams touch disjoint files and can be verified and shipped independently, even if they share a motivation or phase plan [issue-triage-20261102T024325-jay-flowers]. For #713, generated command, skill, schema, and scaffold refreshes were separable from runtime doctor and init gating, and bundling them exceeded tactical scope [issue-triage-20261102T024325-jay-flowers]. Treat generator version-marker drift as a defect signal because customization anchors keyed to old stock text can silently stop matching [issue-triage-20261102T024325-jay-flowers].
- Check documentation-gap claims against shipped code and the spec delta, not completed task prose [issue-triage-20261102T025833-jay-flowers]. In #676, the completed task called the heavy-cap advisory MEDIUM, but FR-006, the changelog, and the implementation all said HIGH [issue-triage-20261102T025833-jay-flowers]. Before accepting a request to port a capability, check HEAD, current convention packs, and completed follow-up changes; #637 requested council Spec Review Mode after it had already landed and been refined by #777 [issue-triage-20261102T035452-jay-flowers].
- Read a prior exclusion narrowly: the absence of a proposals array in `/speckit.testreview` did not rule out stale lesson-proposal or findings-consumption prose on a different tool path [issue-triage-20261102T013054-jay-flowers]. Compare duplicates by artifact and defect class rather than topic, and verify that a scaffold mirror actually exists before assigning sync work; `speckit.testreview.md` has no such mirror in this repository [issue-triage-20261102T013054-jay-flowers].

## History

- The two-tier model (Speckit strategic / OpenSpec tactical) became
  three-tier when quick routing was added Oct 19-20, 2026: /uf.unleash
  gained the tier-routing skill with scope signals, escalate-only risk
  floors, gh-based issue-reference resolution, and ON_MAIN /
  UNRECOGNIZED_BRANCH triggers.
- specify-cli (Speckit) changed its CLI contract around v0.9.4+: bare
  `specify init` requires --here or a project name; --ai was replaced by
  --integration; non-interactive sessions default to copilot, not
  opencode; --offline uses bundled wheel assets instead of GitHub
  Releases downloads. The pinned uf init invocation is `specify init
  --here --integration opencode --offline`, passed via simpleTools
  extraArgs (scaffold.go:1854) and asserted in tests.
