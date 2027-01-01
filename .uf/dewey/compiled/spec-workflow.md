---
tier: draft
compiled_at: 2026-12-21T09:36:25Z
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
  - determinism-20261115T053022-jay-flowers
  - determinism-20261115T060026-jay-flowers
  - determinism-20261115T062506-jay-flowers
  - determinism-20261115T072528-jay-flowers
  - determinism-20261115T195956-jay-flowers
  - determinism-20261115T231100-jay-flowers
  - determinism-20261116T115721-jay-flowers
  - determinism-20261116T154101-jay-flowers
  - determinism-20261116T154103-jay-flowers
  - determinism-20261120T153540-jay-flowers
  - determinism-20261124T133038-jay-flowers
  - determinism-20261124T143457-jay-flowers
  - determinism-20261124T145548-jay-flowers
  - determinism-20261130T160526-jay-flowers
  - determinism-20261206T222736-jay-flowers
  - determinism-20261213T210453-jay-flowers
  - determinism-20261213T212908-jay-flowers
  - issue-triage-20261102T005724-jay-flowers
  - issue-triage-20261102T014739-jay-flowers
  - issue-triage-20261102T023534-jay-flowers
  - issue-triage-20261102T031620-jay-flowers
  - issue-triage-20261102T035441-jay-flowers
  - issue-triage-20261102T043650-jay-flowers
  - issue-triage-20261102T052135-jay-flowers
  - issue-triage-20261102T052141-jay-flowers
  - issue-triage-20261102T052515-jay-flowers
  - issue-triage-20261102T052517-jay-flowers
  - openspec-20261105T145755-jay-flowers
  - openspec-consistency-20261027T011431-jay-flowers
  - openspec-deltas-20261107T190501-jay-flowers
  - openspec-governance-20261107T195530-jay-flowers
  - openspec-governance-20261107T203230-jay-flowers
  - opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers
  - spec-conventions-20261102T165030-yvonne-devlin
  - spec-conventions-20261106T144803-jay-flowers
  - spec-governance-20261101T192331-jay-flowers
  - spec-governance-20261104T224935-jay-flowers
  - spec-governance-20261105T151811-jay-flowers
  - spec-governance-20261105T191448-jay-flowers
  - spec-governance-20261105T191451-jay-flowers
  - determinism-20261217T171857-jay-flowers
  - determinism-20261219T220217-jay-flowers
  - openspec-20261217T181719-jay-flowers
  - openspec-validation-20261219T235910-jay-flowers
  - spec-decomposition-20261220T022921-jay-flowers
  - spec-governance-20261105T195330-jay-flowers
  - spec-governance-20261105T195333-jay-flowers
  - spec-governance-20261106T184857-jay-flowers
  - spec-governance-20261107T161041-jay-flowers
  - spec-governance-20261107T171332-jay-flowers
  - spec-review-20261027T011424-jay-flowers
  - spec-review-20261029T002852-jay-flowers
  - spec-review-20261029T060640-jay-flowers
  - spec-review-20261102T013522-jay-flowers
  - spec-review-20261213T212910-jay-flowers
  - spec-review-freshness-20261029T061542-jay-flowers
  - spec-traceability-20261031T231013-jay-flowers
  - spec-traceability-20261103T211855-jay-flowers
  - spec-workflow-20261030T194926-jay-flowers
  - spec-workflow-20261108T180820-jay-flowers
  - spec-workflow-20261110T212405-jay-flowers
  - spec-writing-20261025T200953-jay-flowers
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
- After strengthening a design decision, check the proposal's What Changes and Done-means summaries as well as the delta and tasks: `init-override-stubs-gitignore-sync` still omitted `--stealth` from the proposal's `--overrides` conflict set after design D5, SC-FR-012, and task 4.2 listed all four conflicts [spec-review-20261102T013522-jay-flowers].
- When a CLI or API assumption changes, compare the tool and field names asserted in each design decision with the pinned invocations in the delta and command, not just with the scenario and task order [spec-review-20261029T060640-jay-flowers]. In `uf-fix-ci`, design D3 still claimed `gh pr view` returned `baseRepository` after FR-002, proposal step 3, task 1.2, and the command had switched to deriving the base repository from the PR `url` [spec-review-20261029T060640-jay-flowers].
- If the PR's closes list grows beyond the proposal's documented scope, reconcile the change record before council review: add a What Changes bullet or Bundled fixes note per fix, a task for each, and a Spec pointer on each corresponding changelog entry [openspec-20261104T142424-jay-flowers]. Standalone changelog change names with a Fixes reference but no Spec reference or matching change directory are a signal that the feature branch silently outgrew its artifacts [openspec-20261104T142424-jay-flowers].
- When review corrects the format of a deliverable, update every spec requirement, task, and proposal bullet that prescribes that format so the fallback instructions cannot regenerate the defect [spec-authoring-20261028T202231-jay-flowers]. In `port-uf-rebase-pr`, review added `Fixes: #851` to the changelog entry, but the delta, task 3.4, and proposal still prescribed only Spec and Docs references [spec-authoring-20261028T202231-jay-flowers].
- Before merging a fix loop that explicitly defers a workflow deviation, link a tracked follow-up from the proposal or PR body; an unlinked promise is a non-blocking bookkeeping gap, not evidence that the follow-up exists [spec-governance-20261101T192331-jay-flowers]. In PR #898, the proposal deferred normalization of a quick branch carrying OpenSpec artifacts, but its cited documentation issues did not track that governance work [spec-governance-20261101T192331-jay-flowers].
- `uf_unleash_detect_resume` can report `spec_review: false` and `resume_from: spec_review` when spec artifacts have working-tree edits beyond task-checkbox changes, even if the checkpoint records approval and the approving dispatch's head is an ancestor of the current head [spec-review-freshness-20261029T061542-jay-flowers]. On `opsx/uf-fix-ci`, approval at `83ca1562` predated staged accuracy edits to the delta, design, and proposal; the code council approved the same edited state with `uncommitted: true`, and committing the staged spec edits in `/uf.finale` restored the clean-tree freshness check [spec-review-freshness-20261029T061542-jay-flowers]. If the operator has adjudicated both reviews complete and the code council approved the identical edited state, follow the operator's work order and document the discrepancy rather than redispatching a redundant spec review [spec-review-freshness-20261029T061542-jay-flowers].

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
- Give design-mandated work outside the core capability its own tasks and verification steps, including compensating CI controls, edits reconciling sibling changes, and test removals; reviewers and archive audit the task list, so a design commitment alone does not put the work through verification [spec-governance-20261105T191451-jay-flowers].
- For derivative tasks that say “apply the same pattern,” either enumerate the entire pattern or explicitly inherit its full scope; a partial parenthetical list tends to become the de facto scope [spec-workflow-20261030T194926-jay-flowers]. In `forward-aggregate-correlation-id`, task 2.1 covered capture, pass-ID, and failure-mode reclassification per design D5, but tasks 2.2-2.5 listed only call-site edits and dropped the reclassification that scenario RD-CF-001 #6 required for every command file [spec-workflow-20261030T194926-jay-flowers].
- Split multi-artifact test commitments into one task per artifact, or map each Testing Strategy commitment to a named test before approving [spec-decomposition-20261220T022921-jay-flowers]. In `review-matrix-source-of-truth`, task 3.3 kept the scaffold-template pin `TestRDFR070_TemplateDocumentsMembershipDecides` for RD-FR-070 but dropped the README half of the design bullet, leaving the RD-FR-071 verbatim-sentence scenario without automated coverage [spec-decomposition-20261220T022921-jay-flowers].
- Classify delegated tasks at spec time, including parallel `[P]` tasks: writing code, tests, or docs is judgment even when the result implements a deterministic procedure; running an exact check or applying a fixed transform is deterministic [determinism-20261115T053022-jay-flowers, determinism-20261115T062506-jay-flowers, determinism-20261115T231100-jay-flowers]. Both `uf_delegate_command` and `replicator_forge_spawn_subtask` carry `task_classification` and a skill binding; the `skill` value is a repository file reference such as the repo-root `Makefile` or a repo-relative script path, not a command string [determinism-20261115T053022-jay-flowers]. For every deterministic task, state the full DE-008 binding in the plan: a verified file reference with the applicable targets, or a substantive `skill_absent_reason` naming what was searched and why it did not match; leaving the binding to spawn time can cause `SKILL_REFERENCE_REQUIRED` or `SKILL_NOT_FOUND` and breaks traceability to the plan [determinism-20261116T154101-jay-flowers].
- In `compaction-storm-detector-sums-compactio`, seven authorship tasks were judgment and the deterministic verification task named the repo-root `Makefile` targets `check` and `lint-instructions` [determinism-20261115T231100-jay-flowers]. In `unify-checknotonmain-with-the-shared-branch-resolution`, task 3.1 gave a complete binding, but tasks 1.4 and 3.3 needed absence reasons: the Makefile test target runs `./...` rather than the scoped packages, and `openspec validate` has no repo wrapper [determinism-20261116T154101-jay-flowers].
- Checking `openspec validate --strict` output against a fixed exit code and findings profile is deterministic and has no repository tool owner; a script taking the change name and expected findings would move the comparison out of prose under DE-001 [determinism-20261116T154103-jay-flowers]. Until then, a prose guard is a pack-sanctioned interim measure reportable at LOW when newly added; `unleash-interactive-clarify` task 5.4 and `clarification-marker-superset` are the detailed profile precedents, not the compaction-storm detector change [determinism-20261116T154103-jay-flowers].

### What Requires a Spec

Requires a spec: new features, signature-changing refactors,
multi-function test additions, agent changes, CI changes, data-model
changes. Exempt: constitution amendments, typo fixes, emergency hotfixes
(retroactively documented). When in doubt, start with OpenSpec; escalate
to Speckit if scope grows past 3 stories or crosses repos.

- Codifying a domain rule does not spec the follow-on reviewer persona or evidence tooling: search `openspec/` and `specs/` for the new artifact names and read the predecessor's proposal and tasks before claiming coverage [spec-workflow-20261108T180820-jay-flowers]. If the work is out of scope, route it through its own spec tier and branch pattern; a missing `Spec:` pointer among otherwise linked changelog entries is a useful signal [spec-workflow-20261108T180820-jay-flowers]. PR 959 added the divisor-determinism persona and evidence tooling on a `feat/*` branch without a spec even though instruction lint and determinism codification were both specced [spec-workflow-20261108T180820-jay-flowers].

## OpenSpec Authoring and Review

### Artifact Structure and Checkable Requirements

- Check hand-authored changes against the repository templates: proposals need `## Capabilities` and `## Constitution Alignment`, and deltas need a `Requirement numbering:` allocation header and a `Previously:` paragraph for every MODIFIED requirement [openspec-20261104T200837-jay-flowers]. Use one `specs/<capability>/spec.md` file per capability, not a flat `specs/<capability>.md` file, and open each requirement body with `**ID: <CAP>-FR-NNN** This requirement MUST be satisfied.` [spec-authoring-20261105T170134-jay-flowers]. Use capability-prefixed FR identifiers, record the allocated and reserved ranges, and include ADDED, MODIFIED, and REMOVED headings, explicitly saying when there are no removals [spec-authoring-20261105T170124-jay-flowers]. Do not treat green CI as proof that these repository conventions were checked [spec-authoring-20261105T170134-jay-flowers].
- Read a sibling capability header before allocating IDs under MP-002 and MP-014; use forms such as `MM-FR-001`, `UF-FR-001`, or `RD-FR-019`, not bare Speckit-style `FR-NNN` [spec-conventions-20261102T165030-yvonne-devlin]. A PR's Known Issues section is not a waiver: land the capability header comment, allocation note, and requirement ID lines before merge, using the documented exception where the predecessor is unnumbered [spec-conventions-20261106T144803-jay-flowers]. Validation can pass without these conventions, and MP-002 forbids renumbering or retrofitting after archive, making review the last fix window [spec-conventions-20261106T144803-jay-flowers].
- Allocate a new capability ID for every ADDED requirement, including test mandates, after checking reserved ranges and IDs already taken by siblings; these IDs are the anchors for in-place amendments after archive [spec-workflow-20261110T212405-jay-flowers]. Keep the complete allocation header even when no new IDs are allocated: name the allocated and reserved ranges and identify where sibling capabilities' requirements live, as in `init-override-stubs-gitignore-sync`, which reserves SC-FR-016..018 for future scaffold changes [spec-workflow-20261110T212405-jay-flowers].
- Put any scope qualifier that narrows a MUST in the requirement itself, not only in the design [spec-authoring-20261106T200300-jay-flowers]. In PR #957, SC-FR-005 described a package-pin check more broadly than the implementation and design D2a, which limited it to the two runtime packages and excluded the repository's test dependencies [spec-authoring-20261106T200300-jay-flowers].
- When a MODIFIED requirement introduces behavior for only a subset of its former scope, scope the new obligation to that subset or explicitly carve out the exceptions [spec-writing-20261025T200953-jay-flowers]. In `fix-init-speckit-sentinel`, spec 027 FR-011 said every delegation reports an `already configured` action, but only `simpleTools` did so; `initDewey` still returned an empty result when `.uf/dewey` existed [spec-writing-20261025T200953-jay-flowers].
- Make checkable triggers observable by pinning an exact label substring, marker string, or named upstream contract in the requirement or task's test list [spec-authoring-20261120T170558-jay-flowers]. When delegating to an existing protocol, read its output shape, state whether to select one candidate or evaluate all of them, and add a multi-candidate scenario [spec-authoring-20261120T181924-jay-flowers]. RC-FR-010 expected a single originating issue, but review-context Protocol 2 fetches up to 5 linked issues and extracts criteria from each [spec-authoring-20261120T181924-jay-flowers].
- Define new robustness terms consistently across proposal, design, and delta before writing scenarios, then test the edge case on which the interpretations diverge [spec-authoring-20261115T195958-jay-flowers]. In `feedback-triage-artifact-tool`, an unparseable filename suffix and invalid JSON content were both called a malformed round file, but they imply different next-round numbers when the affected file holds the highest round [spec-authoring-20261115T195958-jay-flowers].
- When a delta pins an exact pattern, have design decisions and tasks reference the canonical requirement instead of reproducing the pattern [spec-consistency-20261116T012915-jay-flowers]. In `heredoc-ban-escaped-and-ansic`, the design and task copies omitted the inner `\s*` from SC-FR-016, so implementing those copies verbatim would fail the pinned positive case `<<\ 'EOF'` [spec-consistency-20261116T012915-jay-flowers].
- In an escape-hatch scenario, specify the failure mode and the class of pinned runner that bypasses it, not the runner's current patch version [openspec-deltas-20261107T190501-jay-flowers]. For SC-FR-004's offline-install failure, “the pinned npm 11 runner” captures the invariant; `npx -y npm@11.6.2` belongs in the scaffold and doctor constants and their parity test, which can move together on a bump without leaving archived spec prose stale [openspec-deltas-20261107T190501-jay-flowers].
- When a documentation-only delta records shipped behavior, enumerate each new THEN clause and search the tests for assertions on every observable claim, including error codes, message content, and side-effect guarantees; unasserted claims are traceability debt introduced by the documentation change [spec-traceability-20261103T211855-jay-flowers].

### Design Rationale and Review Ownership

- Give every risk bullet a mitigation or explicit acceptance or scope decision; the presence of a Risks section does not by itself establish acceptance [risk-documentation-20261105T160940-jay-flowers]. A compensating control can use ephemeral CI state, such as a throwaway scanner lockfile, without violating a requirement not to track or ship that file [risk-documentation-20261105T160940-jay-flowers]. When a fix resolves a documented risk, mark it resolved and record the mechanism instead of deleting the bullet [openspec-20261105T183345-jay-flowers].
- If a MUST preserve user entries and the merge relies on an exact template anchor, explicitly decide what happens when the anchor is missing; a unit test that pins a no-op does not ratify an exception [spec-governance-20261107T171332-jay-flowers]. Record the boundary in design and spec, justify the branch in a CS-006 comment, and warn at runtime with the file and reason if preservation cannot be honored; failing the operation outright is a separate availability decision [spec-governance-20261107T171332-jay-flowers]. In PR 957, `preservePluginDevDependencies` could lose user entries on an anchor miss despite D2a documenting reinsertion, and doctor's declared-to-installed check could not detect entries already dropped from the declaration [spec-governance-20261107T171332-jay-flowers].
- Verify non-goal rationales about sibling commands against the actual command file, not an inherited design note [review-posting-20261108T231640-jay-flowers]. PR #990 inverted the scope of `/uf.review-council` advisory posting: GitHub posting and advisory approvals exist in Code Review Mode, while Spec Review Mode does not post [review-posting-20261108T231640-jay-flowers].
- Linguist Spec Review Mode classifies instruction files by path, so a change limited to plugin TypeScript, schemas, tests, and changelog can receive a zero-finding APPROVE even when embedded tool descriptions change [instruction-quality-20261115T162643-jay-flowers]. The change's own tasks and code review still check those descriptions: the Architect owns extracted-tool code quality, and the Determinist owns whether steps belong in tools [instruction-quality-20261115T162643-jay-flowers].
- For `fix-init-gitignore-gaps` iteration 2, the proposed impact was limited to Go source, tests, repo `.gitignore`, and `CHANGELOG.md`, so the Linguist approved with zero findings; the Determinist owned planned-delta quality and seam and classification checks, and the Guard owned constitution alignment [spec-review-20261213T212910-jay-flowers]. On a re-review after a per-finding gate, check each adjudicated fix against the current artifacts: this iteration verified the I–VI constitution assessment, terminal `Previously:` paragraphs for both MODIFIED requirements under MP-013, 72-column wrapping with long verification commands fenced under MP-004, and the task header's parallelism permissions [spec-review-20261213T212910-jay-flowers].

### Review Fixes and Implementation Traceability

- Propagate every adjudicated tool-contract fix in the same iteration through the delta's numbered steps and scenarios, the design decisions, the implementation and test tasks, and the proposal's impact bullets [determinism-20261217T171857-jay-flowers, openspec-20261217T181719-jay-flowers]. Under MP-019, implementation completes tasks against their own verification, so a delta-only MUST can ship unimplemented with every checkbox green [determinism-20261217T171857-jay-flowers]. Check both the task and any design section it cites by name, and look for task wording that narrows a requirement, such as covering command failure but not unparseable output [determinism-20261217T171857-jay-flowers].
- An iteration summary that names design and task landing spots for some fixes but only delta steps and scenarios for others is a signal to check propagation [determinism-20261217T171857-jay-flowers]. In `fix-finale-fork-detection` iteration 2, the validation split and trim/length fixes reached design D3 and tasks 1.1 and 2.1, while the credential-hygiene and malformed-output fail-soft fixes were initially left without tasked tests [determinism-20261217T171857-jay-flowers]. The latter fixes were propagated into design D1/D4/D5 and tasks 1.1/2.1, and iteration 3 verified every delta scenario against a design decision, a test task, and a proposal bullet [openspec-20261217T181719-jay-flowers].
- Audit a safety invariant by walking the FR scenario order, the proposal's numbered behavior sequence, and the task phases with explicit gate citations, rather than relying on design prose [spec-review-20261029T002852-jay-flowers]. In `uf-fix-ci`, D6 promised human confirmation before mutations, but FR-004 did not gate the rebase, FR-005 scoped its gate to fixes, and task 1.4 put rebase before the mandatory gate in task 1.5 [spec-review-20261029T002852-jay-flowers]. Check abbreviated sequences too: FR-005's fix-to-re-poll summary omitted FR-006's council gate between commit and push [spec-review-20261029T002852-jay-flowers].
- Map every fail-closed MUST to an implementation task whose file scope includes the code that enforces it, not just to a test row [spec-traceability-20261031T231013-jay-flowers]. In `model-matrix-delegation`, MM-FR-001's tracked-role credential rule was only in task 2.4's test list while completed task 2.1's `loadModelMatrix` still accepted populated `classifier.llm` credentials in `.uf/model-matrix.yaml`; the shared schema intentionally allowed populated values for merged views [spec-traceability-20261031T231013-jay-flowers].

### Determinism: Executable Ownership and Test Seams

- Review where a fixed procedure actually executes, not whether the design calls it “mechanical” or cites Principle VI; putting detection or selection in command or skill prose leaves the agent to recompute it, and skill prose is not executable test coverage [determinism-20261120T153540-jay-flowers]. Look up the existing tool owner before designing an extraction: `uf_finale_pr_context` already resolves originating-issue context from the route decision and `.openspec.yaml`, and `uf_unleash_resolve_issue` already resolves references through gh, so extend an owner or add a sibling rather than duplicating the procedure in prose [determinism-20261120T153540-jay-flowers]. When acquisition and processing are a judgment-free chain, fold acquisition into the intent-level tool, as in `dispatch_review_runs` [determinism-20261120T153540-jay-flowers].
- State mechanical procedures as MUSTs on the owning executable, including counting, detection, classification, and config validation [determinism-20261115T062506-jay-flowers]. For invalid config values, require the documented default and a warning naming the key, invalid value, and applied default, so misconfiguration cannot silently disable a gate or detector [determinism-20261115T062506-jay-flowers]. When the contract is a closed set, enumerate it as a constant, require exact equality rather than pattern matching, substrings, or case folding, and name the owning function [determinism-20261213T210453-jay-flowers]. In `fix-init-gitignore-gaps`, SC-FR-015 puts the closed removal set beside `opencodeGitignore` and assigns filtering to `subvertingOpencodeGitignoreLines`; SC-FR-019 assigns exit-code-to-Pass/Warn/Fail routing to `checkOpencodeGitignoreVisibility` [determinism-20261213T210453-jay-flowers].
- Before deleting an emitted reason code or other enum-like signal, grep the tool for every reader, including counts that set floors and membership checks that assign priority; if a claimed automatic consequence depends on the retired signal, specify and task the replacement logic [determinism-20261219T220217-jay-flowers]. In `review-matrix-source-of-truth`, design D3's independence claim missed `TIER_CAP_PRIORITY` and `alwaysRequiredCount` in `.opencode/plugins/review-dispatch/index.ts`; deleting the sole emitter in `relevance()` would strand the priority entry and zero the count used to clamp the tier cap [determinism-20261219T220217-jay-flowers].
- Task tests for every documented guard and failure path, not just the feature's happy path [determinism-20261115T060026-jay-flowers]. In `compaction-storm-on-a-tight-context-mode`, design D1 and task 1.1 specified path-traversal rejection, symlink-escape rejection, and an I/O-failure fallback with an audit record, but no test task covered the footprint estimator; happy-path integration tests through the owning tool could not reach those branches [determinism-20261115T060026-jay-flowers].
- For a prose-to-tool migration, add a DE-007 task for all three seam layers: registration and input-schema parity, documented output shape, and a write→read round trip with the named consuming tool [determinism-20261115T062506-jay-flowers, determinism-20261120T153540-jay-flowers]. Verify the consumer with a tool-inventory owner lookup before authoring tasks; the compaction-storm seam task checks config registration and range validation, result codes, envelopes and audit fields, and the round trip through `get_progress`, while `delegation-skill-enforcement` task 4.2 is another seam-task precedent [determinism-20261115T062506-jay-flowers, determinism-20261120T153540-jay-flowers].
- When an extracted tool consumes prior per-item results, forward the stable join key verbatim and perform the join inside the consumer, rejecting duplicates, unmatched items, and type mismatches fail-closed [determinism-20261115T195956-jay-flowers]. In `/uf.address-feedback` Section 4.7, `write_feedback_triage_artifact` joins `post_feedback_replies` outcomes by `comment_id`, strips input-only keys to satisfy the `additionalProperties:false` schema, and derives round numbers and counts internally rather than accepting them from the agent [determinism-20261115T195956-jay-flowers]. Keep agent work at the DE-006 boundary and use argument parity, a golden output, and the write→read round trip to verify the contract [determinism-20261115T195956-jay-flowers].
- A bracketed fill rule that tells an agent which prior envelope to select and when to omit the value is a mechanical procedure, especially fragile after session resume [determinism-20261116T115721-jay-flowers]. Check whether the executor already computes the required value; if the spec says to derive it via `resolveInheritedDeadline` on the current session, let the consuming tool do so and remove the agent-supplied parameter and its selection guards [determinism-20261116T115721-jay-flowers]. Envelope availability, including worktree spawns and tasks already complete on entry, must not suppress a report whose only spec-defined omission condition is the absence of a budgeted ancestor [determinism-20261116T115721-jay-flowers].

### Determinism: Scope the Review Before Applying Rules

- Use `instruction-lint --base <merge-base> --changed` to check whether `delta.files` is empty, then search consuming commands, skills, and packs under `.opencode/` for the exact strings or behaviors the change alters; no instruction-file diff does not mean no instruction contract needs updating [determinism-20261115T072528-jay-flowers]. In `dispatch-tier-resolvability`, the dispatch-advisor plan contract did not enumerate advisories, and its fail-closed list already covered invalid explicit runs, so the no-prose-changes non-goal held [determinism-20261115T072528-jay-flowers].
- For CI-only workflow and ruleset changes such as `ci-skip-learnings-only-prs` (#1194), an empty instruction delta and empty `tool-inventory --seams` support a zero-finding determinism review when the proposal assigns the fixed logic to executable CI configuration [determinism-20261124T133038-jay-flowers, determinism-20261124T143457-jay-flowers, determinism-20261124T145548-jay-flowers]. A changed-files job, `needs:` and `if:` gating, and an `if: always()` aggregate run on the CI runner, so they satisfy Principle VI without plugin extraction or DE-007 seams; duplicated detection belongs to the Architect's DRY review, and a documented decision against a new dependency is design judgment [determinism-20261124T133038-jay-flowers, determinism-20261124T143457-jay-flowers, determinism-20261124T145548-jay-flowers]. A one-time `gh api` ruleset migration with merge-relative timing, read-back verification, and human escalation or rollback choices is not a judgment-free DE-005 instruction chain [determinism-20261124T143457-jay-flowers, determinism-20261124T145548-jay-flowers].
- For Go-only changes with no instruction delta, plugin seams, or delegation contracts, DE-004, DE-006, DE-007, and DE-008 do not trigger; check instead that the proposal's Principle VI assessment classifies each fixed procedure and the design assigns it to a named, tested helper [determinism-20261130T160526-jay-flowers, determinism-20261213T212908-jay-flowers]. In `warn-stale-agent-model-pins` (#1286), `FindStaleAgentModelPins` gives init and doctor one comparison core instead of two independent glob, parse, and compare implementations [determinism-20261130T160526-jay-flowers]. In `fix-init-gitignore-gaps`, the existing Go CLI paths owned the work, with table tests through injected `ReadFile`, `WriteFile`, and `ExecCmd` seams and exact CI-derived verification commands such as `go test -race -count=1`, `make lint`, and `make check` [determinism-20261213T212908-jay-flowers].
- A tool-internal change such as narrowing `refuseSymlinkedArtifactParents` in `.opencode/lib/feedback-replies.ts` does not require a fresh DE-007 task if registration, documented output shape, and write→read round trips stay unchanged [determinism-20261206T222736-jay-flowers]. Verify that the procedure remains classified as mechanical and tool-owned, that tests cover the changed boundary, and that the plan states exact checks such as `make plugin-test` and `make check`; use the seam inventory and the original extraction's verified seams as evidence [determinism-20261206T222736-jay-flowers].

## OpenSpec Lineage and Archive Reconciliation

### Find Every Affected Contract

- For each changed MUST, search for the implementing function across active and archived change specs, including older unnumbered requirements and other capability families, and account for each affected contract in the delta or amendment inventory [openspec-20261102T013527-jay-flowers]. The `ensureGitignore` amendment covered numbered scaffold requirements but missed an archived gitignore requirement that prohibited rewriting when the marker was present [openspec-20261102T013527-jay-flowers].
- Search the unarchived stack for the requirement ID, then diff a MODIFIED rewrite clause by clause against the latest predecessor's text, not just the original allocator's version: MODIFIED replaces the accumulated requirement wholesale [spec-authoring-20261104T224930-jay-flowers]. Make the `Previously:` paragraphs and numbering allocation reflect intermediate amendments as well as the original lineage [openspec-20261104T200845-jay-flowers].
- Build the MP-013 `Previously:` paragraph by listing each MUST from the latest predecessor and marking it carried forward or dropped; removing a mechanism can otherwise silently delete an unrelated obligation [openspec-20261105T145755-jay-flowers]. In PR 957, removing the lock from SC-FR-003 also dropped the MIT-license retention clause introduced by `clarification-marker-superset`, while the proposal cited only the original `review-council-multi-model-fanout` change and neither Design nor Impact recorded the loss [openspec-20261105T145755-jay-flowers]. When a verification gate moves from a live artifact to a static provenance record, cross-check the record's version expectations against the manifest so pin bumps cannot silently leave the record-based test stale [openspec-20261105T145755-jay-flowers].
- Before changing a command named in normative text, search unarchived deltas for the command even if it belongs to another capability [spec-authoring-20261104T224932-jay-flowers]. For a pinned SHA, version, threshold, or flag, search for both the old and new values across sibling capability deltas and inspect references to the underlying item for already-stale pins; update directly affected siblings in the same PR or document a pre-archive follow-up [openspec-20261106T144810-jay-flowers].
- When a dependency pin changes through the documented security gate, sweep the requirement's pin sentence, override enumerations, scenario fixtures, and proposal bullets before archive; manifest and provenance tests do not check spec prose [spec-governance-20261106T184857-jay-flowers]. The `stop-shipping-plugin-lock` plan for the zod 4.1.8→4.6.6 bump named only one of the delta's three pin sites [spec-governance-20261106T184857-jay-flowers].
- For a shared Make target, command, or config rewrite, search for the artifact filename, the replaced mechanism, and renamed identifiers, then classify each hit as a forward contract to reconcile in the same PR or a historical record to leave intact [spec-governance-20261104T224935-jay-flowers, spec-governance-20261105T191448-jay-flowers]. In PR 957, changing `make plugin-test` from `npm ci` to `npx -y npm@11.6.2 install --no-package-lock` contradicted the live `ts-plugin-coverage-gate` requirement; searching only for `npm ci` would still miss sibling references to `package-lock.json`, `manifest-lock`, or pinned file content [spec-governance-20261104T224935-jay-flowers, spec-governance-20261105T191448-jay-flowers, spec-governance-20261105T151811-jay-flowers].
- Sweep the full vocabulary of the change across each reconciled sibling's deltas, proposal, design, and tasks, including retired test and fixture names rather than only files already listed for amendment [spec-governance-20261105T195330-jay-flowers]. Classify hits by what the section does: migration plans, rollout instructions, and adoption guidance are forward contracts when they prescribe future work, just as requirements and lockstep lists can be [spec-governance-20261105T195333-jay-flowers].
- Compare the amended-file sets across siblings after the term sweep; if one sibling is missing an artifact class amended in the others, inspect it and record which remaining hits are historical instead of silently leaving them in place [spec-governance-20261107T161041-jay-flowers]. In PR #957, `ts-plugin-coverage-gate` and `init-override-stubs-gitignore-sync` received spec, proposal, design, and task edits, but `fix-triage-issue-dispatch-docs` retained six stale task references and a Migration Plan that still prescribed lockfile-backed `npm ci` [spec-governance-20261107T161041-jay-flowers].
- Treat a requirement ID cited in a code comment as a live pointer: open its owning delta and check exact counts, canonical lists, and expected strings, not just command names [spec-governance-20261105T151811-jay-flowers]. In PR 957, adding `package-lock.json` as a fifth canonical line to `opencodeGitignore` contradicted the exactly-four-lines contract in SC-FR-015, which the edited constant's comment cited [spec-governance-20261105T151811-jay-flowers].
- When command prose changes, search by both requirement heading and distinctive normative phrase, even if there is no archived baseline and a related capability is unaffected [openspec-consistency-20261027T011431-jay-flowers]. `unleash-interactive-clarify` left `unleash-autonomy` unaffected but still needed a MODIFIED disposition for the `unleash` capability's `Guardrail consistency` requirement: live deltas in `unleash-deterministic-tools` and `unleash-direct-review-dispatch` called the Step 4 gate “the single legitimate mid-pipeline human interaction” [openspec-consistency-20261027T011431-jay-flowers].
- Before accepting MODIFIED anchors as complete, list every live owner found by the heading-and-phrase search and confirm the new change modifies or explicitly reconciles with each one; that check surfaced `unleash-deterministic-tools` as a second live owner during `unleash-interactive-clarify` iteration 1 [spec-review-20261027T011424-jay-flowers].
- When retiring deviation records, inventory the full footprint of the reroute—every fragment describing prose it removes—not merely the deviation class named by the authorizing issue [openspec-20261029T182748-jay-flowers]. Keep that inventory in one artifact and reference it elsewhere so parallel lists do not drift or continue to claim enforcement by a rewritten contract test [openspec-20261029T182748-jay-flowers].

### Make Supersession Survive Archive

- Treat live, completed-but-unarchived deltas as requirement records, not historical notes; a quick fix that changes their behavior must reconcile their text in the same PR rather than leave obsolete MUSTs to materialize at archive time [openspec-20261103T213123-jay-flowers, openspec-20261105T144525-jay-flowers, openspec-20261105T162734-jay-flowers]. A new MODIFIED-only delta is not durable on its own when superseded text still lives in siblings and the outcome depends on archive order [openspec-20261105T162737-jay-flowers].
- For a retroactive contract record, write a proposal, design disposition, tasks, and deltas covering every affected capability; use the latest-generation requirement text, MP-013 `Previously:` paragraphs, and MP-014 numbering informed by unarchived siblings [openspec-governance-20261105T162729-jay-flowers, openspec-20261105T162737-jay-flowers, openspec-governance-20261107T160205-jay-flowers]. For restatements of existing requirements, carry forward their allocation rather than minting new FR IDs [openspec-governance-20261107T160205-jay-flowers].
- Put inline superseded-by annotations inside every contradicted requirement's materialized text, and record archive constraints in both the superseding and superseded changes, including the delta headers, requirement prose, proposal, and design as applicable [openspec-20261105T162734-jay-flowers, openspec-20261105T162737-jay-flowers, openspec-governance-20261107T160205-jay-flowers]. A precedence sentence kept only in the change directory can disappear at archive time, leaving ADDED restatements and the clauses they replaced looking equally authoritative [openspec-20261104T225834-jay-flowers].
- Treat a supersession sweep as a testable scope claim: derive its scope from the Goal, inventory every contract-moving edit in the same PR, and compare the annotation list with hits for retired tokens, versions, hashes, and rollback baselines across the entire unarchived stack, including secondary capability deltas [openspec-governance-20261107T195530-jay-flowers, openspec-governance-20261107T203230-jay-flowers]. PR 948 annotated the old `.opencode/skill/` example in several places but missed `delegation-skill-enforcement/specs/determinism-policy/spec.md`, which would materialize at archive [openspec-governance-20261107T195530-jay-flowers]. The same PR's zod 4.1.8→4.6.6 bump also left `clarification-marker-superset` SC-FR-003 pinning the old version and rollback-baseline lock SHA; the remedy is an inline SUPERSEDED-BY blockquote referencing the bump commit and CHANGELOG, with the design, proposal, and task inventory updated to match [openspec-governance-20261107T203230-jay-flowers].
- If the canonical requirement does not yet exist and a new MODIFIED delta therefore has nothing to match, amend the unarchived sibling deltas in place, cite each edit by file and line, and record the archive order in the new design [openspec-deltas-20261106T180906-jay-flowers]. When reversing a whole unarchived rule set, give disposition its own task: delete the never-archived superseded changes or explicitly record their supersession in the same PR [openspec-20261108T171656-jay-flowers].
- Run `openspec validate --strict` across the unarchived stack, but review cross-change contradictions and ordering separately because validation does not detect them [openspec-governance-20261107T160205-jay-flowers, openspec-20261108T171656-jay-flowers]. If validation exposes a sibling defect outside the change's scope, document its repair as an archive precondition; PR #948 found a sibling using `specs/plugin-tools.md` instead of `specs/plugin-tools/spec.md` [openspec-governance-20261107T160205-jay-flowers].
- OpenSpec 1.14.1 rejects `.openspec.yaml` with the `originating_issue` key under `openspec validate <change> --type change --strict`, despite the convention documented in `AGENTS.md`; its schema recognizes only `schema`, `created`, `goal`, `affected_areas`, `initiative`, `skip_specs`, and `retire_capabilities` [openspec-validation-20261219T235910-jay-flowers]. On `opsx/remove-website-rule-from-constitution`, removing the key preserved issue linkage because `/uf.finale` prefers `/uf.unleash`'s route decision `issue_number` from `.uf/progress/<key>/uf.unleash.json`, and the proposal still carried the Closes reference [openspec-validation-20261219T235910-jay-flowers]. Roughly 13 other active changes carried the key; track the choice between amending `AGENTS.md` and extending the schema as a governance follow-up rather than fixing siblings piecemeal in a feature change [openspec-validation-20261219T235910-jay-flowers].

## Instruction Templates and Generated Copies

- Section numbers are local to each command template, even when two commands implement the same change [instruction-clarity-20261207T174355-jay-flowers]. Make each reference resolve in the current file or name its destination explicitly, as in “Step 3.12 of /uf.review-pr” [instruction-clarity-20261207T174355-jay-flowers].
- For instruction-lint fixes in installed Speckit or OpenSpec commands, grep for the old wording in `.opencode/`, direct mirrors under `internal/scaffold/assets/`, and the fenced generator blocks in `uf.init.md`; update every copy in the same commit [instruction-lint-20261109T212640-jay-flowers]. Init creates the custom Speckit commands, can replace their entire Guardrails sections, and injects `opsx-propose` guardrails, so an installed-only fix can reappear on fresh installs while IL-023 misses the fenced source [instruction-lint-20261109T212640-jay-flowers]. Compare the before-and-after blob hashes of canonical files and their direct mirrors to verify byte identity [instruction-lint-20261109T212640-jay-flowers].

## Issue Triage in Spec-Governed Repositories

- Route migration trackers before judging validity: cross-repo work or work exceeding three user stories belongs in strategic Speckit, with the issue retained as an execution tracker under an umbrella issue [issue-triage-20261102T023535-jay-flowers]. Treat superseding comments as corrections to stale issue-body figures, and verify version pins against the actual `package.json` [issue-triage-20261102T023535-jay-flowers].
- Read all umbrella and tracker comments before judging consistency: a superseding decision can replace issue-only tracking with strategic spec routing without invalidating the execution tracker, and distinct phases under an umbrella are not duplicates [issue-triage-20261102T023534-jay-flowers]. A phase issue should cite the umbrella decision that authorizes it, distinguish its deliverable from sibling phases, and enumerate the governance gates it must preserve [issue-triage-20261102T005724-jay-flowers]. Under #797 decision D5, #798 produced compatibility and surface findings, #799 produced the spec consuming them, and #714 remained the execution tracker; triage verified `@opencode-ai/plugin` 1.19.0 in both manifests rather than propagating the stale 1.4.10 figure [issue-triage-20261102T005724-jay-flowers, issue-triage-20261102T023534-jay-flowers]. The spec issue also recorded the dependency-addition conditions—rationale, verified target, rollback, and review plus CI approval—and preserved the 94% coverage floor [issue-triage-20261102T005724-jay-flowers].
- Split compound upgrades when workstreams touch disjoint files and can be verified and shipped independently, even if they share a motivation or phase plan [issue-triage-20261102T024325-jay-flowers]. For #713, generated command, skill, schema, and scaffold refreshes were separable from runtime doctor and init gating, and bundling them exceeded tactical scope [issue-triage-20261102T024325-jay-flowers]. Treat generator version-marker drift as a defect signal because customization anchors keyed to old stock text can silently stop matching [issue-triage-20261102T024325-jay-flowers].
- Split a code enhancement from a constitution amendment even when both come from the same analysis and appear under one Proposed actions section [issue-triage-20261102T052135-jay-flowers, issue-triage-20261102T052141-jay-flowers]. The CLI or scaffold change follows the spec, tests, and changelog or website-docs path; the spec-exempt amendment follows its own PR, approval, migration plan, and org-wide hero-constitution alignment review within one release cycle, with a separate constitution and principle-documentation path [issue-triage-20261102T052135-jay-flowers, issue-triage-20261102T052141-jay-flowers].
- Check documentation-gap claims against shipped code and the spec delta, not completed task prose [issue-triage-20261102T025833-jay-flowers]. In #676, the completed task called the heavy-cap advisory MEDIUM, but FR-006, the changelog, and the implementation all said HIGH [issue-triage-20261102T025833-jay-flowers]. Before accepting a request to port a capability, check HEAD, current convention packs, and completed follow-up changes; #637 requested council Spec Review Mode after it had already landed and been refined by #777 [issue-triage-20261102T035452-jay-flowers].
- Read a prior exclusion narrowly: the absence of a proposals array in `/speckit.testreview` did not rule out stale lesson-proposal or findings-consumption prose on a different tool path [issue-triage-20261102T013054-jay-flowers]. Compare duplicates by artifact and defect class rather than topic, and verify that a scaffold mirror actually exists before assigning sync work; `speckit.testreview.md` has no such mirror in this repository [issue-triage-20261102T013054-jay-flowers].
- Verify implementation follow-ups against the predecessor's explicit Non-Goal or follow-up decision before assessing validity [issue-triage-20261102T014739-jay-flowers]. For #755, design D4 and task 5.4 of `fix-triage-issue-dispatch-docs` already identified the move from parsing `PersistedRunData.text` to consolidation payload fields without changing the command-layer contract [issue-triage-20261102T014739-jay-flowers]. Classify that as an internal enhancement, cross-reference the predecessor's docs-gate issue rather than filing new docs, blog, or tutorial issues, and leave alternative implementation locations to design rather than splitting them at triage [issue-triage-20261102T014739-jay-flowers].
- For a tool-extraction issue, verify the current mechanism, not merely that the prose still exists: #669 described `gh api --paginate --slurp` and `gh label list`, but the current command used a per-page `--paginate` projection and no longer named the label-list command verbatim [issue-triage-20261102T031620-jay-flowers]. Derive the tool contract from current instructions and explicitly preserve mandatory human-confirmation gates at the DE-006 boundary; the tool can perform mechanical label creation and application after confirmation, but “command updated to use tool” alone does not preserve the gates [issue-triage-20261102T031620-jay-flowers].
- Triage an RFC as VALID when it gives a clear purpose, evidence-backed options and elimination rationale, a recommended implementation path, and explicit open questions; those questions are the design agenda, not missing intent or context [issue-triage-20261102T035441-jay-flowers]. A duplicate search returning only the issue itself and a recommendation consistent with repo governance further support actionability [issue-triage-20261102T035441-jay-flowers].
- Treat a design-discussion issue as a valid, objective enhancement when its facts are verifiable, it names a concrete consumer and the governing trade-off, and it presents options—including no change—and a recommendation [issue-triage-20261102T052515-jay-flowers, issue-triage-20261102T052517-jay-flowers]. In #558, core Envelope, Gaze Metadata, and Dewey provenance use different vocabularies that can each satisfy local requirements; cross-tool audits expose the tension between self-describing provenance and composability [issue-triage-20261102T052515-jay-flowers, issue-triage-20261102T052517-jay-flowers]. Triage verifies the evidence and routes a cross-repo implementation to strategic Speckit without preempting the design decision [issue-triage-20261102T052515-jay-flowers, issue-triage-20261102T052517-jay-flowers].
- Do not equate spec-alignment review with originating-issue acceptance: an intent-drift reviewer can compare against branch-resolved specs while issue linking is optional and PR-number-dependent, and the no-spec fallback uses the PR title and description rather than the issue [issue-triage-20261102T043650-jay-flowers]. Before accepting a proposed issue-intent check, verify machine-readable issue-ID threading from intake to review, a documented evidence standard that distinguishes tested Given/When/Then criteria from best-effort semantic evaluation, and a typed deviation path to amend legitimately wrong criteria rather than forcing a binary verdict [issue-triage-20261102T043650-jay-flowers].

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

### Case Study: Managed Gitignore Reconciliation

- In `fix-init-gitignore-gaps` (#1465), append-only reconciliation preserved the `.gitignore` line that made `.opencode/.gitignore` ignore itself, so the file never reached the scaffold commit [opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers]. Remove deployment-neutralizing lines by closed exact equality before appending missing canonical lines, preserving unknown user lines and idempotence; the SC-FR-015 removal set also names `package.json` and `/package.json` alongside `.gitignore` and `/.gitignore` [opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers, determinism-20261213T210453-jay-flowers]. The read-only `checkOpencodeGitignoreVisibility` probe uses discrete, canonicalized `git check-ignore` arguments to detect the issue in existing repos, while the managed-region upgrade delivers `.uf/gateway.pid`, `.uf/replicator/replicator.log`, and `.opencode/undefined/` without keeping repo-local workaround tails [opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers].
- Spec review approved with advisories because SC-FR-019 did not explicitly require discrete `TargetDir` argv and SC-FR-015 did not explicitly state atomic-write semantics [opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers]. Code review approved with advisories for the missing automated assertion on the unmanaged repo-gitignore tail, legacy `0755` literals in `doctor_test.go`, and the missing genuine exit-128 Warn subtest [opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers].
- Durable checkpoint state preserved phases, spec-review iterations, and `human_decision_ref` through a context storm; `get_progress` and `detect_resume` recovered green steps without re-execution [opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers]. A recurring plugin-test lock race from a concurrent opencode host writing a gitignored `package-lock.json` was verified by its signature as environmental at all six gates, not attributed to the branch [opsx-fix-init-gitignore-gaps-20261214T000603-jay-flowers].
