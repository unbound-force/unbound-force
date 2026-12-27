---
topic: persona-design
tier: draft
compiled_at: 2026-12-27T23:26:17Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - persona-design-20261106T175259-jay-flowers
  - persona-design-20261106T201705-jay-flowers
  - persona-design-20261108T194947-jay-flowers
  - persona-design-20261108T213316-jay-flowers
  - per-task-delegation-budgets-20261116T095500-jay-flowers
  - persona-design-20261108T194949-jay-flowers
  - determinism-20261219T233527-jay-flowers
  - issue-triage-20261102T030013-jay-flowers
  - issue-triage-20261102T034241-jay-flowers
---

# persona-design

## Treat permissions and command prose as one contract

Update a persona’s bash allowlist and its command instructions together: if the prose tells the agent to run a command the frontmatter denies, the resulting permission prompt can leave a parented child session stuck until timeout because it cannot answer [persona-design-20261106T175259-jay-flowers]. When removing an allowance such as bare `git diff`, update or remove the fallback in the same change, or use a deny rule that takes precedence while keeping the documented fallback permitted [persona-design-20261106T175259-jay-flowers].

When a persona reuses a tool step, check the underlying design decision and copy the sanctioned invocation verbatim from the persona that owns the doctrine, including the command string, bash allow rule, and any deny rules that enforce it [persona-design-20261108T194947-jay-flowers]. A design decision about how “the persona” runs a tool applies to personas added later, even if the guard test checks only the original persona’s file [persona-design-20261108T194947-jay-flowers].

A wrapper established by Makefile routing, a guard test, and a preflight declaration is the repository-wide mechanism for invoking that tool, even when the guard reads only one exemplar file [persona-design-20261108T194949-jay-flowers]. Before adding an invocation, search the Makefile target, guard tests, and sibling personas for the established routing [persona-design-20261108T194949-jay-flowers]. When no wrapper exists, as with `tool-inventory.ts`, invoke the tool directly with Node and explain the difference in the frontmatter comments [persona-design-20261108T194949-jay-flowers].

In PR #959, `divisor-determinism` prescribed and allowed `node .opencode/lib/instruction-lint.ts`, while the same change directed `divisor-linguist` to use the sanctioned `.uf/scripts/instruction-lint` wrapper and prohibited running the library directly [persona-design-20261108T194947-jay-flowers]. Static ESM imports can fail before `main()` can catch them, and Node without type stripping can exit with status 1, making a runtime failure look like lint findings; the wrapper’s pre-checks turn these failures into a distinct exit status of 2 [persona-design-20261108T194947-jay-flowers].

The wrapper reports the reason on stderr [persona-design-20261108T194949-jay-flowers]. The routing guard missed three surfaces in PR #959: the command in Step 1 of `divisor-determinism`, its frontmatter bash allowance, and the direct Node build-command alternative in `AGENTS.md` [persona-design-20261108T194949-jay-flowers].

## Check exclusive rule ownership across personas

When moving a rule domain to an exclusive owner, search all of `.opencode/agents/` for the affected rule IDs or prefixes, such as `DE-0`, rather than checking only the files named in the PR [persona-design-20261106T201705-jay-flowers]. Remove overlapping enforcement instructions or add explicit deferral language in every affected sibling in the same change; an exclusivity claim does not hold if another persona still enforces the same rules [persona-design-20261106T201705-jay-flowers].

In unbound-force PR #959, ownership of `DE-001`–`DE-008` moved from `divisor-linguist` to `divisor-determinism`, and the linguist was told to defer, but `divisor-guard.md` retained its `DE-008` “Deterministic Delegation Discipline” checklist [persona-design-20261106T201705-jay-flowers]. A council dispatching both the guard and the new owner would therefore get duplicate `DE-008` findings, the very overlap the split was meant to eliminate [persona-design-20261106T201705-jay-flowers].

## Verify the persona inventory before scoping refactors

When triaging an agent refactor, verify the persona roster against `.opencode/agents/` and `.uf/review-matrix.yaml` rather than trusting the issue text [issue-triage-20261102T034241-jay-flowers]. In unbound-force, issue #660 named five Divisor agents, reflecting the council in the spec 019 era, but the review matrix lists six advisors in every mode, including `divisor-architect` [issue-triage-20261102T034241-jay-flowers]. The filesystem has nine `divisor-*` files with shared boilerplate, including the later additions `divisor-envoy`, `divisor-herald`, and `divisor-scribe` [issue-triage-20261102T034241-jay-flowers].

Count the affected files for each section: “Step 0: Prior Learnings” appears in all nine, “## Decision Criteria” in six, and “### Out of Scope” in exactly five—adversary, architect, guard, sre, and testing, but not curator [issue-triage-20261102T034241-jay-flowers]. An acceptance criterion based on a stale roster leaves later-added personas with inline duplicates, defeating the purpose of the refactor [issue-triage-20261102T034241-jay-flowers].

## Distinguish session permissions from the branch under review

A review session enforces the bash permissions loaded from its persona file at startup; later commits on the branch do not change that session’s permissions [persona-design-20261108T213316-jay-flowers]. In one session started before `divisor-determinism` was hardened, the enforced profile denied the newly prescribed `.uf/scripts/instruction-lint` wrapper but still allowed `node .opencode/lib/instruction-lint.ts`, which the updated persona no longer prescribed [persona-design-20261108T213316-jay-flowers]. If this drift occurs, collect evidence through the invocation the session still permits, note the mismatch as an environmental limitation in the review summary, and do not count the denial as a defect in the change under review [persona-design-20261108T213316-jay-flowers].

## Put deterministic behavior in tools, not prose

When a determinism review returns REQUEST CHANGES, move formatting and decision logic into the tool layer rather than asking the agent to reconstruct output or rederive decisions from prose [per-task-delegation-budgets-20261116T095500-jay-flowers]. The first `opsx/per-task-delegation-budgets` review on 2026-11-16 (correlation `bd99036f`) returned seven findings, including a CRITICAL `DE-003` finding for reconstructing a checkpoint line from a three-slot template and a MEDIUM `DE-006` finding for deriving retry routing from `timeout.kind` enumerations [per-task-delegation-budgets-20261116T095500-jay-flowers].

One fix delegation addressed both findings: the `uf-workflow` plugin exported the pure `renderPhaseCheckpointLine` function so the checkpoint tool renders `Phase [N] checkpoint: [verdict] (remaining budget: ~[X]ms)` and the command emits the returned `phase_checkpoint_line` verbatim [per-task-delegation-budgets-20261116T095500-jay-flowers]. The retry branch now consumes the envelope’s already-computed `error.retryable` field [per-task-delegation-budgets-20261116T095500-jay-flowers]. Strengthen the scaffold content gate when fixing a determinism finding: pin the corrected contracts and make the gate fail if the old template or kind-enumeration prose returns [per-task-delegation-budgets-20261116T095500-jay-flowers].

The second review (correlation `ea364acd`) returned APPROVE WITH ADVISORIES with seven findings: six MEDIUM and one LOW [per-task-delegation-budgets-20261116T095500-jay-flowers]. The human gate chose to carry those advisories forward rather than fix them before the PR, honoring the rule against code changes between approval and the PR [per-task-delegation-budgets-20261116T095500-jay-flowers]. Fixing advisories after approval requires a fresh review so the merged artifact is the one that was reviewed [per-task-delegation-budgets-20261116T095500-jay-flowers].

When narrowing a compensating advisory, reuse the owning tool’s classification predicate rather than restating its rule [determinism-20261219T233527-jay-flowers]. The stale-model-pin scan in `internal/scaffold/agent_model_pins.go` excludes shipped Divisor personas by calling `isToolOwned(agentAssetPath(base))` in the shared `FindStaleAgentModelPinsFS` core [determinism-20261219T233527-jay-flowers]. The `agentAssetPath` helper maps a deployed basename to the embedded asset path using `path.Join`, not `filepath.Join`, because Windows-native separators would not match the predicate’s forward-slash prefixes [determinism-20261219T233527-jay-flowers].

The `uf init` warning and `uf doctor` advisory share that predicate, so their exclusions cannot drift [determinism-20261219T233527-jay-flowers]. Each consumer’s test checks the shipped-persona exclusion alongside a user-owned control file so the exclusion check cannot pass vacuously: `TestWarnStaleAgentModelPins_ShippedPersonaExcluded` for the warning and `TestCheckStaleAgentModelPins_ExcludesShippedPersonas` for the advisory [determinism-20261219T233527-jay-flowers]. This pattern was observed on branch `opsx/uf-init-update-divisor-personas` (issue #1617) on 2026-12-19 [determinism-20261219T233527-jay-flowers].

## Use the authoritative manifest for reviewer routing

When an issue’s solution prose and acceptance criteria name different data sources, follow the acceptance criteria and check the choice against the repository’s established extension points [issue-triage-20261102T030013-jay-flowers]. In unbound-force issue #672, the solution prose for `resolve_domain_owner` retained a line from an earlier draft saying mappings lived as code constants sourced from the reviewer manifest, but the acceptance criteria required the tool to read `.uf/reviewer-capabilities.yaml` as the authoritative source [issue-triage-20261102T030013-jay-flowers].

The manifest is a project-owned extension point: generated repositories can add local `reviewers:` entries that survive plain `uf init` reruns, and Spec 005 FR-023 makes the manifest the only source for reviewer eligibility [issue-triage-20261102T030013-jay-flowers]. Baked-in constants would make project-registered Divisor agents invisible to domain routing, so the tool must read the manifest at runtime [issue-triage-20261102T030013-jay-flowers].

To verify the duplication, search `.opencode/commands/` for persona names: `uf.triage-issue.md` has a persona table, `uf.address-feedback.md` has inline rules such as “Security concern raised → divisor-adversary,” and `uf.review-council.md` has an agent/capability/scopes table that duplicates the manifest verbatim [issue-triage-20261102T030013-jay-flowers]. Making the manifest the single runtime source removes the risk that these copies drift apart [issue-triage-20261102T030013-jay-flowers].
