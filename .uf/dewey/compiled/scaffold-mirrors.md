---
topic: scaffold-mirrors
tier: draft
compiled_at: 2026-12-27T23:33:45Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - scaffold-mirrors-20261105T144527-jay-flowers
  - scaffold-mirrors-20261105T174838-jay-flowers
  - scaffold-mirrors-20261105T183457-jay-flowers
  - scaffold-mirrors-20261106T235847-jay-flowers
  - scaffold-mirrors-20261107T191434-jay-flowers
  - scaffold-mirrors-20261107T195540-jay-flowers
  - scaffold-mirrors-20261108T213309-jay-flowers
  - scaffold-mirrors-20261109T202712-jay-flowers
  - scaffold-mirrors-20261110T165458-jay-flowers
  - determinism-20261206T222738-jay-flowers
  - drift-detection-20261104T154539-jay-flowers
  - drift-detection-20261106T201712-jay-flowers
  - drift-detection-20261106T202500-jay-flowers
  - issue-triage-20261102T001325-jay-flowers
  - issue-triage-20261102T034235-jay-flowers
  - issue-triage-20261102T034247-jay-flowers
  - issue-triage-20261102T042236-jay-flowers
  - opencode-v2-migration-20261102T003021-jay-flowers
  - provenance-drift-20261110T190809-jay-flowers
  - review-pr-marker-fix-20260929T203856-jay-flowers
  - review-scope-20261206T222740-jay-flowers
  - review-technique-20261029T155628-jay-flowers
  - review-technique-20261109T212616-jay-flowers
  - review-verification-20261105T225118-jay-flowers
  - reviewer-registration-20261107T160722-jay-flowers
  - scaffold-20261106T200254-jay-flowers
  - scaffold-assets-20261105T170126-jay-flowers
  - scaffold-mirror-20261115T231052-jay-flowers
  - scaffold-mirror-identity-20261115T055156-jay-flowers
  - scaffold-parity-20261110T224502-jay-flowers
  - scaffold-portability-20261108T180825-jay-flowers
  - scaffold-security-20261101T220851-jay-flowers
  - scaffold-sync-20261109T202727-jay-flowers
  - scaffold-sync-20261215T192928-jay-flowers
  - scaffold-twin-contract-20261102T011852-jay-flowers
  - spec-review-20261028T165920-jay-flowers
  - test-quality-20261214T000520-jay-flowers
  - scaffold-drift-20261224T184130-jay-flowers
---

# scaffold-mirrors

## Verify mirror parity from the diff

In unbound-force, canonical assets under `.opencode/` and `.uf/` have byte-identical embedded copies under `internal/scaffold/assets/` where the scaffold requires them [scaffold-mirrors-20261105T174838-jay-flowers, scaffold-mirrors-20261108T213309-jay-flowers].

For each expected pair, compare the `index <old-blob>..<new-blob>` lines in the Git diff’s file headers: matching post-image blob hashes establish that the resulting bytes match, while matching pre-image hashes also establish that the files started from identical content [scaffold-mirrors-20261105T174838-jay-flowers, scaffold-mirrors-20261107T195540-jay-flowers]. Do not require the entire line to match when one copy is new: in PR #948, the canonical lockfile had `00000000..4c66cfd6` and the existing mirror had `ea7f897b..4c66cfd6`, so their final content matched despite different starting states [scaffold-mirrors-20261106T235847-jay-flowers].

In a manifest-delivered review, retrieve the canonical chunk for substantive review and use the mirror’s header to check parity without fetching or rereading its body [scaffold-mirrors-20261105T183457-jay-flowers, scaffold-mirrors-20261107T191434-jay-flowers]. Search the saved patch for the canonical post-image hash, then confirm it appears in the header for the expected mirror path; if the hashes differ, inspect the mirror rather than assuming the copies are in sync [scaffold-mirrors-20261106T235847-jay-flowers, scaffold-mirrors-20261105T174838-jay-flowers, scaffold-mirrors-20261110T165458-jay-flowers].

For deployed agents, review the canonical permission block, mode, and hidden flags as the access-control contract; matching post-image hashes show that the same frontmatter ships in the mirror [scaffold-security-20261101T220851-jay-flowers]. If the canonical file is unchanged and absent from the diff, confirm that the drift-test table explicitly registers the pair and use green CI as enforcement evidence instead of treating an absent header as proof [scaffold-security-20261101T220851-jay-flowers].

## Review examples

- In PR #948, matching hashes verified all four command mirrors (`uf.finale`, `uf.fix-ci`, `uf.rebase-pr`, and `uf.unleash`) and the `uf-workflow` plugin mirror [scaffold-mirrors-20261105T144527-jay-flowers]. The shared blob `0f9560f6` also showed that `SKILL.md` moved from `.opencode/skill/` to `.opencode/skills/` without changing content, despite asymmetric manifest line counts [scaffold-mirrors-20261105T183457-jay-flowers].
- In PR #949, the plugin and schema each showed matching hash pairs across their corresponding canonical, `.uf/`, and embedded locations [scaffold-mirrors-20261105T174838-jay-flowers].
- In PR #1002, both plugin copies showed `abe2a1d5..65e2a498`, and both command copies showed `ee745efd..bd609271` [scaffold-mirrors-20261109T202712-jay-flowers].
- In PR #1007, the command, new library file, and plugin each matched their embedded copies without requiring a reread of the mirror chunk [scaffold-mirrors-20261110T165458-jay-flowers].
- In PR #1001, matching header hashes verified all seven mirrors, including `ci.md` at `1d01a75f9..afaba683b`; another review used the same technique for the shared `run-timeout.ts` and the three copies of `v3.schema.json` [review-technique-20261109T212616-jay-flowers, review-technique-20261029T155628-jay-flowers].
- The command pairs in PR #955 (`uf.address-feedback.md`, `7535c1b4..65c64c2f`) and PR #1024 (`uf.triage-issue.md`, `94f73354..030568ee`) verified parity without rereading either file [review-verification-20261105T225118-jay-flowers, scaffold-parity-20261110T224502-jay-flowers, scaffold-sync-20261109T202727-jay-flowers].
- In review #889, the classifier’s deny-all permissions were verified through mirror parity and explicit registration in `task42CanonicalAssets` [scaffold-security-20261101T220851-jay-flowers].

## Know what the scaffold tests cover

`TestCanonicalSources_AreEmbedded` walks only `.opencode/commands`, `.opencode/agents`, `.opencode/skills`, and `.opencode/uf/packs` [scaffold-mirrors-20261108T213309-jay-flowers]. When a new persona under `.opencode/agents/` is intended to remain repo-local, check for a `knownNonEmbeddedFiles` entry in `internal/scaffold/scaffold_test.go`, following the `divisor-linguist` and `divisor-determinism` precedents [scaffold-mirrors-20261108T213309-jay-flowers].

The test does not walk `.opencode/lib/`: repo-local CLI files such as `instruction-lint.ts`, `tool-inventory.ts`, and `cli-common.ts` do not need mirrors, while `internal/scaffold/assets/opencode/lib/` mirrors the 14 plugin-support modules [scaffold-mirrors-20261108T213309-jay-flowers].

Files under `.opencode/test/` are not mirrored and do not need syncing [scaffold-drift-20261224T184130-jay-flowers].

Use the blob check as direct review evidence, and use `make check` and green CI as independent enforcement evidence for the pairs covered by drift and command-contract tests [scaffold-mirrors-20261106T235847-jay-flowers, scaffold-mirrors-20261107T191434-jay-flowers, scaffold-mirrors-20261110T165458-jay-flowers]. The header check still works when reviewers cannot run the suite or when coverage for a particular pair is uncertain [scaffold-mirrors-20261107T195540-jay-flowers, scaffold-mirrors-20261110T165458-jay-flowers].

For a scaffolded command, copy the canonical file to its embedded path byte for byte; if a fix starts on the embedded side, update the canonical copy too [review-pr-marker-fix-20260929T203856-jay-flowers, scaffold-sync-20261215T192928-jay-flowers]. The `$ARGUMENTS` fix touched 14 files across seven command pairs, and `go test ./internal/scaffold -run TestEmbeddedAssets` provided a focused drift check when the full `make check` hit a pre-existing `TestStealthInit` failure from a missing `specify` binary [scaffold-sync-20261215T192928-jay-flowers].

`TestEmbeddedAssets_MatchSource` and `TestSCFR001_CanonicalAssetSurfaceMatchesMirrors` enforce byte parity for `.opencode/plugins/*/index.ts` and `.opencode/commands/*.md` at the phase gates [scaffold-drift-20261224T184130-jay-flowers]. When a mirror is out of sync, the failing test prints the exact fix command, for example `cp .opencode/plugins/review-dispatch/index.ts internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts` [scaffold-drift-20261224T184130-jay-flowers]. In a repo with `internal/scaffold/assets/`, give every delegated task that edits a mirrored asset the exact `cp` command and the drift-test verification command up front rather than assuming the agent will discover the mirror rule [scaffold-drift-20261224T184130-jay-flowers]. During the `opsx/review-pr-ci-gaze-report` change on 2026-12-24, a Phase 1 plugin edit missed its mirror and cost one delegated fix iteration at the checkpoint; all later gates stayed green after those commands were included in each affected delegation [scaffold-drift-20261224T184130-jay-flowers].

A parity check cannot catch a required entry removed from the constant that supplies both the generated text and the expected result [test-quality-20261214T000520-jay-flowers]. For spec-mandated values, add exact whole-line membership checks beside parity: `assertRegionCarriesRuntimePaths` independently pins `.uf/gateway.pid`, `.uf/replicator/replicator.log`, and `.opencode/undefined/` for SC-FR-013, rejecting negated, partial, or suffixed matches [test-quality-20261214T000520-jay-flowers]. Likewise, test a provenance record against the artifact it claims to describe: compare `plugin-package-provenance.json` entries directly with the `package.json` override pins, as `TestPluginPackageInputs_ApprovedMaintenanceProvenance` does, rather than relying on separate literal expectations that can stay green while the record goes stale [provenance-drift-20261110T190809-jay-flowers].

## Scope the whole change at triage and spec review

For a documentation companion or content fix, name the canonical file, embedded twin, and relevant scaffold test pins in the issue, and grep the stale text repo-wide before confirming the scope [issue-triage-20261102T001325-jay-flowers, issue-triage-20261102T042236-jay-flowers]. Issue #633 named only the canonical files even though both embedded copies contained the same stale install guidance; by contrast, `.opencode/agents/gaze-reporter.md` is scaffolded by gaze, so fixes belong in the gaze repository rather than in a new UF mirror [issue-triage-20261102T042236-jay-flowers].

List affected embedded assets in both the spec impact inventory and the implementation tasks, including deployed plugins, shared plugin libraries, commands, and `.uf/schemas/` copies [spec-review-20261028T165920-jay-flowers]. For review-matrix schemas, `TestMapAssetPath` distinguishes the registry under `schemas/review-matrix/`, which has no direct scaffold mapping, from the deployed `.uf/schemas/review-matrix/` copy, which needs an explicit sync-or-record decision [spec-review-20261028T165920-jay-flowers].

For Divisor refactors, check the roster against `.uf/review-matrix.yaml` and the scaffold command contract rather than trusting the issue count: adversary, architect, curator, guard, sre, and testing are the six review roles across code, spec, triage, and feedback; envoy, herald, and scribe are discovered content agents, not dispatched reviewers [issue-triage-20261102T034235-jay-flowers, issue-triage-20261102T034247-jay-flowers]. A claim of five review agents commonly misses architect, and a refactor of shared boilerplate must also check the content agents that use it [issue-triage-20261102T034235-jay-flowers, issue-triage-20261102T034247-jay-flowers]. Sync the deployed agent twins, preserve the curator’s Content Portability and CP-001 assertions and the guard’s DE-008 Swarm-path checklist, and enroll any new dependency such as a shared skill in the scaffold manifest so `uf init --divisor` actually delivers it [issue-triage-20261102T034235-jay-flowers, issue-triage-20261102T034247-jay-flowers].

In OpenSpec tactical review, the Architect checks mirror parity as structural alignment even when the asset is Markdown [scaffold-mirror-identity-20261115T055156-jay-flowers]. The Linguist’s mirror scope is extension-gated to `internal/scaffold/assets/opencode/**/*.md`; a TypeScript-only mirror change is tool code for the Architect, Tester, and Determinist, not an instruction-quality finding [review-scope-20261206T222740-jay-flowers]. Do not flag a plain byte-identical copy task as DE-001 mechanical prose: it is a single operation, no sync owner or scaffold make target was found, and the drift guard in `make check` owns verification; flag the task only if it bypasses a sync tool that actually exists [determinism-20261206T222738-jay-flowers].

## Ship the plugin dependency closure

When a canonical plugin starts importing a new shared library, land the plugin change, both mirrors, and the library registrations together [scaffold-mirror-20261115T231052-jay-flowers, spec-review-20261028T165920-jay-flowers]. `TestStageReviewPluginSources_CoversImportedLibModules` checks that each imported library exists as an embedded asset, is staged by `stageReviewPluginSources`, matches its canonical source byte for byte, and is classified by both `isToolOwned` and `isDivisorAsset`; copying only the plugin leaves fresh deployments without the module [scaffold-mirror-20261115T231052-jay-flowers]. Update the Go asset path and classification pins in `scaffold_test.go`, including `expectedAssetPaths` and `task42CanonicalAssets`, as well as the fresh-directory file-count window in `cmd/unbound-force/main_test.go` and the asset list under `.opencode/test` [scaffold-assets-20261105T170126-jay-flowers].

When decomposing a large hand-synced plugin twin, keep `TestEmbeddedAssets_MatchSource` as the parity gate across the new layout [scaffold-twin-contract-20261102T011852-jay-flowers]. Either extract modules in lockstep or generate the twin at build time and turn the same gate into an output staleness and determinism check; record the choice in the OpenSpec design because generation changes what the gate verifies [scaffold-twin-contract-20261102T011852-jay-flowers].

## Require presence as well as parity

A drift test that skips each missing mirror detects changed bytes only for surviving pairs; it can pass when a newly added file has no mirror at all [drift-detection-20261104T154539-jay-flowers]. Where deployment intentionally ships only part of a registry, scope required presence by family: in `TestSchemaRegistryMatchesUFCopies`, require a byte-identical `.uf` copy of every `schemas/<family>/*.json` when `.uf/schemas/<family>/` exists, but leave unshipped families and `schemas/samples/*.json` exempt [drift-detection-20261104T154539-jay-flowers].

Exempt a project-owned policy from byte identity only when it actually diverges, and add its content-level replacement check in the same change; extension-point status and schema validation alone are not enough [drift-detection-20261106T202500-jay-flowers]. Keep `.uf/model-matrix.yaml` under byte identity until it diverges; in PR #958, both `uf/preflight.yaml` and `uf/reviewer-capabilities.yaml` received extends-canonical tests, while `uf/review-matrix.yaml` stayed under byte-identity enforcement [drift-detection-20261106T202500-jay-flowers]. Issue #941 illustrates the failure mode: a canonical edit that missed its `.uf/` copy went unnoticed until a mirror test existed [drift-detection-20261106T202500-jay-flowers].

For an extends-canonical check, validate the embedded canonical asset against the schema or known entries, require the repository copy to preserve canonical entries unchanged and in canonical order where order is contractual, and validate that additions reference real artifacts [drift-detection-20261106T201712-jay-flowers, drift-detection-20261106T202500-jay-flowers]. Also independently require the intended extensions to be present: “every extra entry has an agent definition” passes with no extras, so assert the inverse enrollment rule that every `.opencode/agents/divisor-*.md` file has an entry in the repository manifest [drift-detection-20261106T201712-jay-flowers]. PR #959 exposed that gap for `divisor-determinism` and `divisor-linguist` even after canonical-side and repository-side checks were added [drift-detection-20261106T201712-jay-flowers].

## Keep repo-local reviewers out of the deployed roster

Register a reviewer that depends on repo-local tooling in the repository’s `.uf/reviewer-capabilities.yaml` extension, update the `AGENTS.md` agent count, and list the agent file in `knownNonEmbeddedFiles` [reviewer-registration-20261107T160722-jay-flowers]. Do not add that reviewer to scaffolded command rosters or `.uf/review-matrix.yaml` advisor lists: downstream repositories receive those assets but not the local agent, and the commands already allow additional personas when the validated manifest and returned plan enroll them as review-capable [reviewer-registration-20261107T160722-jay-flowers]. Keep any reference in deployed instructions conditional and deployment-neutral: name the enrollment condition instead of saying “this repository adds” the local persona, or downstream agents may defer checks to a reviewer they do not have [scaffold-portability-20261108T180825-jay-flowers].

## Preserve bytes when generated assets allow local content

When a tool-owned manifest must retain a user-declared block without causing needless rewrites, splice the block at a stable text anchor instead of reserializing the whole JSON document [scaffold-20261106T200254-jay-flowers]. For `preservePluginDevDependencies`, test that preserving against the live repository manifest reproduces its exact bytes, and separately pin the missing-anchor behavior: returning the shipped bytes drops the user block, so format drift must not go unnoticed [scaffold-20261106T200254-jay-flowers]. Update the format-coupled `shippedPluginManifest` test helper with the production inserter whenever the anchor or layout changes [scaffold-20261106T200254-jay-flowers].

## Test both scaffold shapes during a migration

For the OpenCode v2 migration, distinguish the committed-tree contract from the init-output contract: both binaries must run against one committed v1-shaped config with no plugins, which v2 normalizes in memory without rewriting, while init must emit the shape appropriate to the detected runtime [opencode-v2-migration-20261102T003021-jay-flowers]. Inherit the umbrella decisions verbatim, extend the existing mirror or smart-sync drift tests to cover both emitted shapes, and bound dual emission to the org-internal transition window [opencode-v2-migration-20261102T003021-jay-flowers]. File and link non-plugin compatibility failures upstream rather than working around them locally, and land scaffold dual emission before v2 promotion because `uf setup` installs OpenCode unpinned [opencode-v2-migration-20261102T003021-jay-flowers].
