---
topic: scaffold-ownership
tier: draft
compiled_at: 2026-12-27T23:34:38Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-ownership-20261031T183148-jay-flowers
  - scaffold-ownership-20261102T035446-jay-flowers
  - scaffold-ownership-20261102T035448-jay-flowers
  - scaffold-ownership-20261102T040932-jay-flowers
  - scaffold-ownership-20261102T040940-jay-flowers
  - issue-triage-20261102T030017-jay-flowers
  - resilience-20261214T211840-jay-flowers
  - scaffold-20261031T024141-jay-flowers
  - scaffold-20261107T173325-jay-flowers
  - scaffold-file-ownership-20261110T152121-jay-flowers
  - scaffold-governance-20261101T215845-jay-flowers
  - scaffold-ownership-20261102T035444-jay-flowers
  - scaffold-sentinels-20261101T233831-jay-flowers
  - spec-traceability-20261105T164541-jay-flowers
  - scaffold-20261220T000114-jay-flowers
  - scaffold-migration-20261219T233809-jay-flowers
  - scaffold-ownership-20261220T000113-jay-flowers
  - operational-documentation-20261110T195001-jay-flowers
  - path-handling-20261219T233528-jay-flowers
  - scaffold-20261226T182012-jay-flowers
  - skill-migration-20261107T160158-jay-flowers
---

# scaffold-ownership

## Ownership and overwrite rules

The scaffold taxonomy distinguishes tool-owned, project-owned, and user-owned files, but `isToolOwned` is a boolean: it cannot distinguish project-owned from user-owned files. [scaffold-ownership-20261031T183148-jay-flowers]

Project-owned and user-owned files survive plain `uf init` re-runs, but `isToolOwned=false` does not protect them from `--force`. [scaffold-ownership-20261102T035446-jay-flowers] In `internal/scaffold/scaffold.go`, the `isNeverOverwrite` guard runs before the force branch, so `--force` can reset every scaffold asset to its canonical content except the permanently protected `.specify/memory/constitution.md`. [scaffold-ownership-20261102T035446-jay-flowers, scaffold-ownership-20261102T040940-jay-flowers]

Check any claim about force protection against `isNeverOverwrite`, not `isToolOwned`. [scaffold-ownership-20261102T035446-jay-flowers] Issue #649 triage found two misleading examples in `scaffold.go`: the comment for `uf/review-matrix.yaml` implies that force cannot replace it, and the stale-command-reference warning says force re-scaffolds only tool-owned files. [scaffold-ownership-20261102T035446-jay-flowers] The documented contract in `docs/configuration.md` is that the matrix survives plain re-init and is reset to canonical only by `--force`. [scaffold-ownership-20261102T035446-jay-flowers]

Before borrowing an adjacent ownership comment as precedent, check it against the write path: the `uf/model-matrix.yaml` comment correctly says `--force` is the explicit replacement path, while the neighboring review-matrix comment says the opposite. [scaffold-ownership-20261102T035444-jay-flowers]

Under SC-FR-020 (issue #1617), `uf init` treats every `opencode/agents/divisor-*` path in the embedded asset set (`internal/scaffold/assets/opencode/agents/`) as tool-owned: a re-run replaces a deployed persona that differs from the embedded copy and reports it under “updated.” [scaffold-ownership-20261220T000113-jay-flowers] Scaffold writes evaluate `isToolOwned` only for embedded asset paths, so repo-local personas such as `divisor-linguist.md` and `divisor-determinism.md` are left alone because they are not shipped. [scaffold-ownership-20261220T000113-jay-flowers] Keep a customized persona out of the embedded set to preserve it; adding it to that set makes the next init sync overwrite any differing deployed copy. [scaffold-ownership-20261220T000113-jay-flowers] Stale-model-pin advisories in `uf init` (SC-FR-017) and `uf doctor` (SC-FR-018) now cover only user-owned agents, so shipped personas no longer trigger them. [scaffold-ownership-20261220T000113-jay-flowers]

When a scan of deployed files reuses an embedded-path ownership predicate, map the deployed basename into asset-path space with `path.Join`, not `filepath.Join`: Windows-native separators would fail forward-slash prefix matches such as `isToolOwned`’s `opencode/agents/divisor-` prefix. [scaffold-20261220T000114-jay-flowers] The SC-FR-020 change for issue #1617 applies this mapping in `agentAssetPath` in `internal/scaffold/agent_model_pins.go`. [scaffold-20261220T000114-jay-flowers] Unix-only functional tests cannot catch the wrong join because both functions produce the same strings there; exposing the difference requires execution on Windows. [path-handling-20261219T233528-jay-flowers] Centralize the mapping in one helper and document its forward-slash contract in the helper’s comment rather than repeating the join at call sites. [path-handling-20261219T233528-jay-flowers]

## Keep test labels aligned with the taxonomy

When a change introduces or revises the ownership taxonomy, update the classification comments in test tables in the same change. [scaffold-ownership-20261031T183148-jay-flowers] In #884, the flipped `TestIsToolOwned` row for `uf/reviewer-capabilities.yaml` retained the adjacent row’s “User-owned” label even though `docs/architecture.md`, `docs/configuration.md`, and the production comment for `isToolOwned` classified it as project-owned. [scaffold-ownership-20261031T183148-jay-flowers] The row comment is the only part of the test that records that distinction, so a passing boolean assertion cannot catch a stale ownership label. [scaffold-ownership-20261031T183148-jay-flowers]

When reclassifying a tool-owned path as user-owned, pre-seed a foreign file in a `t.TempDir()` target, run `Run()`, and assert that the file survives byte-for-byte. [spec-traceability-20261105T164541-jay-flowers] In PR 957, ownership predicate checks and the `--no-package-lock` command-string assertion verified the mechanism but did not exercise the next `uf init` against an existing lockfile; reviewer feedback prompted the composed survival test already used for custom agents, matrix overrides, and custom packs. [spec-traceability-20261105T164541-jay-flowers]

## Preserve user additions in tool-owned manifests

Follow `preservePluginDevDependencies` and `preservePluginRuntimeDependencies`: parse the target manifest, retain only keys the shipped asset does not declare, and splice them as a sorted, `jsonString`-rendered block at the shipped asset’s fixed anchor. [scaffold-file-ownership-20261110T152121-jay-flowers] If the target adds nothing, return the shipped bytes unchanged so pin-only targets remain byte-identical and report as skipped rather than updated. [scaffold-file-ownership-20261110T152121-jay-flowers] If the target cannot be parsed, return the shipped bytes so `uf init` repairs the manifest rather than failing; `internal/scaffold` deliberately has no warnings channel. [scaffold-file-ownership-20261110T152121-jay-flowers] Test idempotence by merging over the merge’s own output, verify that merging the shipped asset with the repository manifest reproduces the repository manifest byte-for-byte, and test passthrough when the anchor is missing. [scaffold-file-ownership-20261110T152121-jay-flowers]

## Preserve permissions for embedded assets

Go’s `embed.FS` drops file permission bits, so executable assets need separate mode metadata to install correctly. [scaffold-20261226T182012-jay-flowers] The shipped-spec-files change in unbound-force PR #1753 uses a sidecar manifest that records each file’s `sha256` and octal mode, accepts only `0644` and `0755` (rejecting modes such as `4755`), and re-verifies each file’s `sha256` at load time. [scaffold-20261226T182012-jay-flowers] Reuse this pattern for embedded assets that need specific permissions: at generation time, record `0755` if the owner-execute bit is set and `0644` otherwise, so the Git-recordable mode does not depend on the generating machine’s umask. [scaffold-20261226T182012-jay-flowers]

## Make schema drift visible

For structural config whose consumer branches on `version:`, skip-if-present ownership needs either a scaffold-time warning when the on-disk file differs from the canonical copy or an explicit consumer error on version mismatch. [scaffold-ownership-20261102T035448-jay-flowers] Silently accepting both versions leaves repositories on old schemas without telling users that behavior or policy may differ from the current defaults. [scaffold-ownership-20261102T035448-jay-flowers]

Issue #649 illustrates the failure mode: a v2 `uf/review-matrix.yaml` with inline model identities survives plain re-init while the canonical matrix is v3. [scaffold-ownership-20261102T035446-jay-flowers, scaffold-ownership-20261102T035448-jay-flowers] The scaffold skip path records a `Skipped` disposition with a generic force hint but does not compare the on-disk matrix with the canonical copy. [scaffold-ownership-20261102T035446-jay-flowers] At dispatch time, the review-dispatch plugin’s Zod union accepts both v2 and v3, so stale configuration can degrade dispatch without a version error. [scaffold-ownership-20261102T035448-jay-flowers] The reviewer-capabilities work in #884/#886 shows a fail-closed alternative: the consumer names the missing entry and the exact file to edit. [scaffold-ownership-20261102T035448-jay-flowers]

## Migrate never-overwritten templates with doctor advisories

Assets protected by `isNeverOverwrite`, such as `.specify/memory/constitution.md`, are user-owned once scaffolded and survive even `uf init --force`, so a template fix does not reach repositories that already have the file. [scaffold-migration-20261219T233809-jay-flowers] Use a `uf doctor` advisory with severity Warn, never Fail, so the advisory does not change the exit code or break CI that gates on doctor failures. [scaffold-migration-20261219T233809-jay-flowers] Fail open on unreadable or oversized content: check the file with stat before reading, enforce a byte cap, and check the size again after reading. [scaffold-migration-20261219T233809-jay-flowers] Read through the injected `ReadFile` seam with a fallback when it is nil, and give an `InstallHint` that describes a manual fix rather than a command that modifies the user-owned file. [scaffold-migration-20261219T233809-jay-flowers] Follow the precedents in `checkStaleAgentModelPins`, `checkOpencodeGitignoreVisibility`, and `checkStaleWebsiteRule`; the last implements DR-FR-001 by flagging deployed constitutions that still carry the removed Cross-Repo Documentation bullet. [scaffold-migration-20261219T233809-jay-flowers]

## Sweep all consumers when retiring a filesystem root

When retiring a root, search resolvers, validators, doctor checks, scaffold assets, `.gitignore`, `AGENTS.md` structure, and test fixtures; update every remaining consumer or file a tracked follow-up in the same change. [skill-migration-20261107T160158-jay-flowers] PR #948 removed the legacy `.opencode/skill/` root from `uf_delegate_command`’s `SKILL_ROOTS` and added the `uf init` migration, but `internal/doctor/checks.go` still scans both `skill` and `skills`. [skill-migration-20261107T160158-jay-flowers] After migration, the legacy scan is a harmless no-op: `os.Stat` fails and doctor skips the scan. [skill-migration-20261107T160158-jay-flowers]

## Verify configuration authority at triage

Check each file named in acceptance criteria against its actual schema before treating it as the authoritative source. [issue-triage-20261102T030017-jay-flowers] Issue #672 asks `resolve_domain_owner` to read `.uf/reviewer-capabilities.yaml` for authoritative mappings, but its closed v1.0.0 schema carries only `agent`, `capability`, and `scopes`, which describe many-to-many eligibility rather than one owner per dimension. [issue-triage-20261102T030017-jay-flowers] Security appears under both divisor-adversary and divisor-sre, documentation appears under architect, curator, and guard, and neither example domain (architecture or operations) appears in the scope enum. [issue-triage-20261102T030017-jay-flowers] The one-owner-per-dimension mappings instead live in agent files and `specs/019-divisor-council-refinement/data-model.md`. [issue-triage-20261102T030017-jay-flowers] When a revised proposal contradicts itself, flag the likely leftover from the superseded design alongside the current schema facts so the clarify or plan phase can choose the data flow explicitly. [issue-triage-20261102T030017-jay-flowers]

## Explain why each file was skipped

Distinguish permanently protected files, tool-owned files whose content is already identical, and project- or user-owned files preserved by plain re-init. [scaffold-ownership-20261102T040932-jay-flowers, scaffold-ownership-20261102T035446-jay-flowers] The constitution protection added in #495 put protected skips in the same undifferentiated `Result.Skipped` bucket, so `printSummary` tells users to “use --force to overwrite” a file the flag cannot overwrite. [scaffold-ownership-20261102T040932-jay-flowers] Give permanently protected files a distinct explanation, such as “protected: governance file, never overwritten,” and keep them in `Result.Skipped` as required by SC-001 by annotating the reason or tracking protection in parallel. [scaffold-ownership-20261102T040932-jay-flowers, scaffold-ownership-20261102T040940-jay-flowers]

When adding a protection class, audit the result model, summary templates, flag help, and website ownership docs together. [scaffold-ownership-20261102T040932-jay-flowers, scaffold-ownership-20261102T040940-jay-flowers] Replace blanket claims such as “Overwrite all existing files” with the actual scope: all scaffold assets except those guarded by `isNeverOverwrite`. [scaffold-ownership-20261102T040932-jay-flowers, scaffold-ownership-20261102T040940-jay-flowers]

## Use meaningful sentinels for scaffold steps

A heading alone does not prove that scaffold guidance is installed: dewey’s organic “Sibling Repositories” table caused `ensureAGENTSmdSiblingSection` to report “already configured” without appending the permission-safety guidance. [scaffold-20261031T024141-jay-flowers] Spec 030 established a primary heading check with a semantic phrase as a fallback; where a heading may be shared with organic content, probe for a tool-specific phrase such as `acquire_sibling_evidence` or report “heading present, content differs” instead of claiming prior deployment. [scaffold-20261031T024141-jay-flowers] Before approving heading-only detection, search sibling repositories’ `AGENTS.md` files for collisions, and check redundant delivery before assigning severity: in this case the tool-owned canonical content pack still delivered the guidance under FA-005. [scaffold-20261031T024141-jay-flowers]

For sub-tool delegation, detect an install-specific artifact rather than a directory that an earlier phase can create. [scaffold-sentinels-20261101T233831-jay-flowers] The starter constitution created `.specify/` before `initSubTools()`, so the old sentinel silently suppressed `specify init` on fresh runs. [scaffold-sentinels-20261101T233831-jay-flowers] The fix probes `.specify/scripts` and passes `--force` to `specify init` for Specify 1.1.0’s merge behavior, which preserves user-owned files such as the starter constitution. [scaffold-sentinels-20261101T233831-jay-flowers] Show sub-tool skips in the summary and distinguish “binary missing” from “already configured.” [scaffold-sentinels-20261101T233831-jay-flowers]

## Make staging guardrail checks tool-derived

When scaffold drift sync or stray-file removal controls what gets staged and pushed, have a tool return an applicability boolean rather than asking agents to infer it from prose, such as whether `internal/scaffold/assets/` exists. [resilience-20261214T211840-jay-flowers] Prose checks can diverge across agents and have no error contract for permission-denied or I/O failures, so a guardrail can be bypassed silently before `uf_finale_stage` stages and pushes the files. [resilience-20261214T211840-jay-flowers] Use PR targeting through `uf_finale_pr_context` and its `isFork` and `forkParent` fields as the shipped precedent for deferring the check to the tool, keep one DE-002 example, and add DE-007 three-layer seam tests with a negative case proving the value comes from the tool. [resilience-20261214T211840-jay-flowers]

## Ship rollout remedies separately from repo-local CI

`uf init` ships manifests, plugin sources, commands, and agents, not GitHub workflow jobs, so a compensating control in local CI does not reach downstream repositories through the scaffold. [scaffold-20261107T173325-jay-flowers] When removing the tracked `.opencode/package-lock.json` that hero repos relied on for transitive OSV-Scanner and Dependabot coverage, include a copyable recipe for the throwaway-lock OSV scan in the rollout guidance rather than relying on `ci_security.yml` alone. [scaffold-20261107T173325-jay-flowers] Adapt the recipe for downstream repositories: `go-version-file: 'go.mod'` assumes a Go repository, Makefile pin-twin comments do not exist downstream, and SHA-pinned action references must stay pinned. [scaffold-20261107T173325-jay-flowers]

When a runbook paragraph lists a governed set such as security overrides or pinned dependencies, update the enumeration, expected-version verification, and rollback guidance together whenever the set grows. [operational-documentation-20261110T195001-jay-flowers] The `effect-osv-override` change added `effect` to the Provenance paragraph in `docs/osv-transitive-scan.md`, but the last sentence still covered only the `zod`/`toml` revert from PR #957, leaving the new override without rollback guidance. [operational-documentation-20261110T195001-jay-flowers]

## Open Conflicts

- **Implemented behavior and maintainer decision:** During #585 triage, the maintainer confirmed that the constitution’s protection from `--force` is intentional and chose to fix the messaging. [scaffold-ownership-20261102T040940-jay-flowers]
- **In-flight specification:** The `fix-constitution-scaffold` OpenSpec change still says in FR-003 that “Force mode overwrites constitution”; that requirement needs reconciliation before the messaging fix lands. [scaffold-ownership-20261102T040940-jay-flowers]
- **Domain-owner data flow:** Issue #672 describes both code constants inside the tool and runtime reads from the manifest; flag the contradiction for clarification rather than treating either description as settled. [issue-triage-20261102T030017-jay-flowers]
- **Model-matrix ownership after deployment:** The model-matrix-delegation change for #887 deferred hero-repo deployment to #889, but D10 says the tracked `.uf/model-matrix.yaml` becomes team-owned and may diverge after `uf init`, whereas #889 calls for refreshing tool-owned matrix files. [scaffold-governance-20261101T215845-jay-flowers] Decide explicitly in the deployment change whether re-init preserves or replaces a team-edited matrix, using the #884/#886 reviewer-capabilities and review-matrix precedent. [scaffold-governance-20261101T215845-jay-flowers]
- **Meta-prompt extension policy:** The #888 pack describes itself as repo-local governance with no `-custom.md` companion, following `determinism.md`, while #889 plans an initial `meta-prompt-custom.md` template. [scaffold-governance-20261101T215845-jay-flowers] Reconcile the header and companion policy when the pack becomes a scaffold asset: hero repos cannot revise the tool-owned canonical pack and need a user-owned extension point. [scaffold-governance-20261101T215845-jay-flowers] Treat both deployment tensions as decisions for the deployment OpenSpec change, not as blockers that invalidate the issue. [scaffold-governance-20261101T215845-jay-flowers]
