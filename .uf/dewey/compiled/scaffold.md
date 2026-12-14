---
tier: draft
compiled_at: 2026-12-14T09:56:16Z
compiled_by: dewey-distill-auto
sources:
  - scaffold-1
  - uf-init-20260622T203631-jay-flowers
  - uf-init-20260622T203637-jay-flowers
  - uf-init-20260622T203645-jay-flowers
  - scaffold-testing-20260812T175847-jay-flowers
  - scaffold-testing-20260812T175854-jay-flowers
  - scaffold-20260814T213248-jay-flowers
  - scaffold-20260814T213253-jay-flowers
  - scaffold-20260816T181501-jay-flowers
  - scaffold-20260816T181506-jay-flowers
  - scaffold-20260816T184148-jay-flowers
  - add-todowrite-to-pipelines-20260829T193047-jay-flowers
  - add-todowrite-to-pipelines-20260829T193101-jay-flowers
  - add-todowrite-to-pipelines-20260829T193107-jay-flowers
  - opsxuf-init-protect-block-20260929T211418-jay-flowers
  - opsxuf-init-stealth-mode-20261001T170427-jay-flowers
  - opsxuf-init-stealth-mode-20261001T170441-jay-flowers
  - dual-copy-sync-20261010T172859-jay-flowers
  - scaffold-cleanup-20261011T013729-jay-flowers
  - scaffold-drift-20261012T005353-jay-flowers
  - scaffold-template-state-20261012T011816-jay-flowers
  - convention-packs-20261014T120909-jay-flowers
  - convention-packs-20261014T120911-jay-flowers
  - convention-packs-20261014T120916-jay-flowers
  - scaffold-20261014T151515-jay-flowers
  - scaffold-drift-20261014T165537-jay-flowers
  - scaffold-drift-20261014T181320-jay-flowers
  - convention-packs-20261014T220256-jay-flowers
  - scaffold-mirrors-20261016T151128-jay-flowers
  - scaffold-parity-20261016T151133-jay-flowers
  - scaffold-staging-20261017T033610-jay-flowers
  - scaffold-parity-20261019T164211-jay-flowers
  - scaffold-parity-20261020T113858-jay-flowers
  - scaffold-governance-20261022T180325-jay-flowers
  - issue-triage-20261102T001319-jay-flowers
  - issue-triage-20261102T041017-jay-flowers
  - opencode-v2-migration-20261102T003016-jay-flowers
  - scaffold-20261030T212234-jay-flowers
  - scaffold-20261030T212236-jay-flowers
  - scaffold-20261031T024139-jay-flowers
  - scaffold-20261031T135825-jay-flowers
  - scaffold-20261102T015030-jay-flowers
  - scaffold-20261102T023732-jay-flowers
  - scaffold-20261102T055928-jay-flowers
  - scaffold-20261102T133007-jay-flowers
  - scaffold-20261102T133010-jay-flowers
  - scaffold-assets-20261031T025135-jay-flowers
  - scaffold-content-gates-20261102T045330-jay-flowers
  - scaffold-customization-20261102T024333-jay-flowers
  - scaffold-delegation-20261025T183457-jay-flowers
  - scaffold-deployment-20261101T215856-jay-flowers
  - scaffold-deployment-20261101T215901-jay-flowers
  - scaffold-drift-20261102T013541-jay-flowers
  - scaffold-drift-20261102T042225-jay-flowers
  - scaffold-drift-20261102T042231-jay-flowers
  - scaffold-drift-20261102T042242-jay-flowers
  - scaffold-drift-20261102T042248-jay-flowers
  - scaffold-drift-20261102T200853-jay-flowers
  - scaffold-drift-20261104T154537-jay-flowers
  - scaffold-file-ownership-20261102T040938-jay-flowers
  - scaffold-governance-20261102T040930-jay-flowers
  - scaffold-mirror-20261102T170222-jay-flowers
  - scaffold-mirror-verification-20261103T210014-jay-flowers
  - scaffold-mirrors-20261025T145313-jay-flowers
  - scaffold-mirrors-20261028T165923-jay-flowers
  - scaffold-mirrors-20261030T212223-jay-flowers
  - scaffold-mirrors-20261031T133108-jay-flowers
  - scaffold-mirrors-20261101T134630-jay-flowers
  - scaffold-ownership-20261031T145547-jay-flowers
  - scaffold-ownership-20261031T183142-jay-flowers
  - scaffold-ownership-20261031T183146-jay-flowers
  - scaffold-ownership-20261101T215427-jay-flowers
  - scaffold-ownership-20261102T035440-jay-flowers
  - scaffold-ownership-20261102T035442-jay-flowers
  - scaffold-20261105T183458-jay-flowers
  - scaffold-20261106T180912-jay-flowers
  - scaffold-20261106T184049-jay-flowers
  - scaffold-20261107T164843-jay-flowers
  - scaffold-20261108T180415-jay-flowers
  - scaffold-20261115T221636-jay-flowers
  - scaffold-20261116T121816-jay-flowers
  - scaffold-20261116T121826-jay-flowers
  - scaffold-20261130T193741-jay-flowers
  - scaffold-20261206T232924-jay-flowers
  - scaffold-20261206T232927-jay-flowers
  - scaffold-sync-20261105T170137-jay-flowers
topic: scaffold
synthesis_model: gpt-6.2-sol
---

# Scaffold

## Current State (October 2026)

### Dual-copy architecture and drift enforcement

- Dual-copy system: canonical source tree `internal/scaffold/assets/` (embedded via `//go:embed assets` / `var assets embed.FS`, scaffold.go:32); active copies in
  `.opencode/commands/`, `.opencode/agents/`, `.opencode/skills/`, `.opencode/uf/packs/` (plus `plugins/` and `lib/`).
- `TestEmbeddedAssets_MatchSource` (scaffold_test.go:93 — underscore in the name) enforces byte-identity between embedded assets and active copies; its failure message prints
  the exact `cp` remediation for each drifted file.
- `TestCanonicalSources_AreEmbedded` walks the canonical dirs; any repo-local file not in `expectedAssetPaths` or `knownNonEmbeddedFiles` fails the test.
- Drift detection is Go tests under `make test` / `make check`. `make plugin-test` is the vitest TypeScript suite only and contains no drift tests — spec artifacts must attach
  drift verification to `make test` / `make check`.
- Review shortcut: identical `index <old>..<new>` blob-hash lines on canonical and mirror hunks of a unified diff prove byte parity; mismatched pairs are immediate, localized
  drift evidence. Quick check only — the Go drift suite is the CI gate.
- Matching old/new hashes verify parity at both base and head without reading either file, subject to the usual caveat about abbreviated hashes; if hashes differ or an expected twin is missing from the diff, run the drift suite rather than treating the pair as verified. [scaffold-mirror-20261102T170222-jay-flowers, scaffold-mirror-verification-20261103T210014-jay-flowers, scaffold-mirrors-20261025T145313-jay-flowers, scaffold-mirrors-20261031T133108-jay-flowers]
- For a head-only check on a manifest-delivered diff, compare just the post-image blob hashes; PR 950 verified all four mirror pairs this way. [scaffold-sync-20261105T170137-jay-flowers]
- Most-flagged spec-review finding: modifying `.opencode/` files without syncing the embedded twin (all 6 reviewers flagged it in add-todowrite-to-pipelines). Proposals touching
  live plugin/command/lib files MUST include lockstep scaffold-sync tasks naming the twin paths from the start.
- In Unbound Force, only the 13 `uf.*` commands under `.opencode/commands/` have UF embedded twins; `speckit.*`, `opsx-*`, and other non-UF commands do not, so inspect the embedded tree before flagging drift. [scaffold-20261030T212236-jay-flowers, scaffold-mirrors-20261030T212223-jay-flowers]
- Documentation issues should enumerate the live copy, embedded twin, and test pins, as issue #819 did for `.opencode/commands/uf.unleash.md`, `internal/scaffold/assets/opencode/commands/uf.unleash.md`, and `internal/scaffold/scaffold_test.go`; the same mirror-pair pattern recurs in UF, Gaze, and Replicator. [issue-triage-20261102T001319-jay-flowers]
- `TestQuestionToolPresentationContractGates` and `TestConsolidateDispatchFinalizationContractGates` read embedded content with `assetContent`; their coverage of the live copy is transitive through `TestEmbeddedAssets_MatchSource`, whereas `assertCommandCopies` in `command_contract_test.go` reads both copies directly. [scaffold-content-gates-20261102T045330-jay-flowers]
- Runtime-gated scaffolds must drift-test every emitted shape, not just the canonical one; Replicator's OpenCode v2 agent kit requires tests for both v1-shaped and v2-native output under issue #804. [opencode-v2-migration-20261102T003016-jay-flowers]

### Tool-owned vs custom assets

- `isToolOwned` (scaffold.go:638-689) gates auto-update on content diff. Tool-owned: `openspec/schemas/`, `uf/schemas/`, `opencode/commands/`, `opencode/skills/`,
  `opencode/package.json`, activation-gated assets, specific `lib/*.ts` files, and canonical convention packs.
- User-owned: agent files (including Divisor personas) and `*-custom.md` packs. Project-owned configuration: `uf/review-matrix.yaml`, `uf/reviewer-capabilities.yaml`, and `uf/sibling-repos.yaml`; a plain re-run preserves these project edits, but `--force` remains the explicit replacement path for files without never-overwrite protection. [scaffold-ownership-20261031T145547-jay-flowers, scaffold-ownership-20261031T183142-jay-flowers, scaffold-ownership-20261102T035442-jay-flowers]
- Orthogonal predicate `isNeverOverwrite` (constitution-class artifacts): user-owned AND survives `--force`; its guard clause sits before the `opts.Force` block to intercept all
  overwrite paths. `TestRun_ForceOverwrites` subtracts never-overwrite files from `expectedAssetPaths` dynamically, so new protected files adapt.
- For issue #585, the maintainer chose to distinguish ordinary skips from protected governance files in the summary and `--force` help, not to weaken the constitution guard; reconcile the stale FR-003 force-overwrite scenario in `fix-constitution-scaffold` at the same time. [scaffold-file-ownership-20261102T040938-jay-flowers, scaffold-governance-20261102T040930-jay-flowers]
- When runtime remediation tells users to edit a scaffolded file, classify it as project-owned so the next plain `uf init` does not undo the fix; issue #884 exposed that mismatch for `.uf/reviewer-capabilities.yaml`. [scaffold-20261031T135825-jay-flowers]
- A closed reviewer-capabilities manifest restricts eligibility to explicitly registered reviewers; it does not make the file immutable, and Spec 005 FR-023 anticipates valid entries for previously unknown agents. [scaffold-ownership-20261031T145547-jay-flowers]
- Make the ownership branch explicit, update `TestIsToolOwned` and its category labels, and test a plain re-run with on-disk bytes differing from the embedded asset: it must report `Skipped` and preserve the bytes. [scaffold-ownership-20261031T145547-jay-flowers, scaffold-ownership-20261031T183142-jay-flowers]
- Align repo documentation and the CHANGELOG with all project-owned members, including `uf/sibling-repos.yaml`, and file the required website sync issue before merge if the website still presents the old taxonomy. [scaffold-ownership-20261031T183142-jay-flowers]
- Cover the changed re-run disposition and loss of automatic canonical updates in release notes; for reviewer capabilities, a fail-closed dispatch error should name the missing agent and exact file to edit. [scaffold-ownership-20261101T215427-jay-flowers]
- A plain skip can conceal schema skew, as when issue #649 left generated `.uf/review-matrix.yaml` files at v2 after the embedded version moved to v3; preserve local bytes but warn on version or canonical-content drift, or provide a fail-closed downstream error that names the file to edit. [scaffold-ownership-20261102T035440-jay-flowers, scaffold-ownership-20261102T035442-jay-flowers]
- Ownership comments must distinguish plain re-init from `--force`; the older review-matrix wording implied protection that only `isNeverOverwrite` provides. [scaffold-ownership-20261102T035440-jay-flowers, scaffold-ownership-20261102T035442-jay-flowers]
- When retiring a tool-owned file such as `.opencode/package-lock.json`, stop reading and writing it, ignore it for fresh checkouts, and document `git rm --cached` for existing deployments; `.gitignore` does not untrack an existing file, so external writers can keep making the tracked copy dirty. [scaffold-20261105T183458-jay-flowers]
- For user-owned agent model pins, SC-FR-017/018 uses `scaffold.FindStaleAgentModelPins` and `FindStaleAgentModelPinsFS` as a shared comparison core for the init warning and doctor advisory, with doctor routing deployed-file reads through its `ReadFile` seam. [scaffold-20261130T193741-jay-flowers]
- Look up the embedded template by deployed basename rather than maintaining an allowlist, so restoring `model:` in a template automatically changes the advisory. [scaffold-20261130T193741-jay-flowers]
- Keep the advisory read-only and fail-open, following the `warnStaleCommandRefs` precedent: skip glob, read, and parse failures, and discard warning-output write errors so the advisory cannot change exit status. [scaffold-20261130T193741-jay-flowers]
- Prove the read seam is used by stubbing reads to flip the doctor advisory from Warn to Pass over the same fixture. [scaffold-20261130T193741-jay-flowers]

### The edit workflow

- Edit the canonical source first, `cp` to the active copy, then run `go test -run TestEmbeddedAssets_MatchSource ./internal/scaffold/`; run `make check` before review. One `cp`
  per drifted file is the fix — any forgotten file blocks the pipeline. Re-sync after every modification round, including code-review fix loops.
- Evaluate new scaffolded command instructions for DE-001 tool extraction before mirroring; otherwise the determinism violation ships twice and the parity tests lock the copies together. [scaffold-20261108T180415-jay-flowers]
- Session-state hygiene: execution-checklist markers (`[x]`) in pipeline command templates mutate during runs and MUST be reset to `[ ]` before committing — in both copies,
  since baked-in state propagates to every newly scaffolded project.
- Cherry-picking scaffold syncs across branches duplicates scaffold markers (both branches add markers independently); dedup keeps only the first marker per file, applied to
  live files AND embedded copies, or `TestEmbeddedAssets_MatchSource` and `TestEmbeddedAssets_SingleMarker` fail.
- Template conventions: instruction blocks adapt terminology to each command's local structure (steps vs checklist items vs phases); insertion content uses explicit staging
  (`git add <paths>`), never `git add -A`; `<protect>` blocks open after `## Instructions` and close before final sections, with idempotency checks for existing tags.
- `/uf.init` idempotency checks must be split into independent variant checks with distinct structural markers (branch check, dirty tree, commit-before-archive, branch-switch
  confirmation) so partial application is never mistaken for complete application.
- Give per-repo scaffold refresh chores file-level acceptance criteria, as Replicator #52 did: verify obsolete unprefixed commands are gone, new `uf.` commands are present, skills and packs are current, and CI-equivalent checks pass. [issue-triage-20261102T041017-jay-flowers]
- Generic CI green does not establish that a deterministic re-scaffold landed correctly; require executable checks for known defects such as org-specific leakage, pre-rename command references, and schema installation without matching consumer configuration. [issue-triage-20261102T041017-jay-flowers]
- Text-anchor injections into upstream-generated files can silently stop applying after an upgrade, as with the OpenSpec 1.2.0 to 1.14.1 transition in issue #713; validate a stable core of expected files, warn for missing optional expanded-set files, and explicitly reconcile customizations with a KEEP/DROP table after regeneration. [scaffold-customization-20261102T024333-jay-flowers]
- Prefer wrapper files or skills over injections into stock text when possible so upstream regeneration does not break customizations. [scaffold-customization-20261102T024333-jay-flowers]
- `uf init` resolves its target from the current working directory and accepts no positional target; `unbound-force init /some/tmp/dir` silently initializes the current repo, where marker and whitespace changes can break mirror parity. [scaffold-20261116T121826-jay-flowers]
- For a scratch scaffold, change into the temporary directory before running the CLI, or call `scaffold.Run` with `Options.TargetDir` directly. [scaffold-20261116T121826-jay-flowers]

### Cross-repo canonical sources and knownNonEmbeddedFiles

- `knownNonEmbeddedFiles` (scaffold_test.go:2704) is the sanctioned registry for repo-local files not produced by `uf init`: speckit commands/templates/scripts, openspec config
  and skills, gaze agents/commands (gaze agents' canonical source is `gaze/internal/scaffold/assets/agents/`), legacy reviewer agents (Spec 019), replicator-scaffolded
  agents/commands/skills, dewey commands, DCP config (`dcp.jsonc`), determinism pack/skill.
- Cleanup gotcha: grep scaffold_test.go for removed hero/feature names — dead `knownNonScaffolded`/`knownExternalFiles` entries are a frequently missed deletion target during
  large removals.
- Governance rule: scaffold-embedded templates, plugin remediation text, and agent checklists must only reference artifacts that are themselves scaffold-embedded (scaffolded
  skills: always-on-guidance, dispatch-advisor, pre-flight, review-context, speckit-workflow, tier-routing). Repo-local artifacts cited by scaffolded sources (determinism pack,
  determinism-first skill) dangle in hero repos after `uf init`.
- Adding a convention pack triggers two gates: `TestCanonicalSources_AreEmbedded` (knownNonEmbeddedFiles entry) and `TestValidateConventionPack_AllPacksValid`
  (internal/schemas/packvalidator_test.go — non-coding packs need a skip-list entry with rationale: severity.md, content.md, ci.md, determinism.md). Cover both or `make test` fails.
- Rule-ID prefixes form one global namespace across all packs co-loaded into Divisor review prompts (readdir auto-discovery injects every pack into each prompt): CS/AP/SC/TC/DR
  (default + language packs), VB/BA/PR/TD/FA/FT (content), CI (ci). Grep `.opencode/uf/packs/` and its embedded mirror for collisions before assigning NN-NNN identifiers.
- Citation accuracy: severity.md defines only the LOW/MEDIUM spec-review auto-fix boundary; the enumerated fix-scope list is the review council's hybrid fix policy
  (uf.review-council.md). Paraphrases must cite the council command, not severity.md.
- When promoting a repo-local pack to a deployed pack, update its self-description in the same change as the embedded files, `alwaysDeployedPacks`, and ownership registration; issue #889's `meta-prompt-custom.md` template would otherwise ship beside a pack claiming it is not scaffolded and has no custom companion. [scaffold-deployment-20261101T215856-jay-flowers, scaffold-deployment-20261101T215901-jay-flowers]
- Deployed repositories need the user-owned `*-custom.md` extension point because re-init refreshes the tool-owned canonical pack and downstream projects cannot customize it through the meta repo's governance process. [scaffold-deployment-20261101T215856-jay-flowers, scaffold-deployment-20261101T215901-jay-flowers]
- Check the actual predicate instead of trusting stale issue line ranges: `isDivisorAsset` filters mode scope, not ownership, and the model-matrix slice already registered `uf/model-matrix.yaml` and covered `uf/schemas/` through its tool-owned prefix. [scaffold-deployment-20261101T215856-jay-flowers]
- After a sibling Go major-version migration, an unsuffixed `go install` with `@latest` can silently install the last old-major release; after Gaze moved to `github.com/unbound-force/gaze/v2`, the old path still resolved to v1.9.0. [scaffold-drift-20261102T042225-jay-flowers, scaffold-drift-20261102T042231-jay-flowers, scaffold-drift-20261102T042242-jay-flowers, scaffold-drift-20261102T042248-jay-flowers]
- Grep for both module-path forms repo-wide and route changes by ownership: update UF's templates and embedded twins together, refresh `.opencode/agents/gaze-reporter.md` via Gaze's own scaffold, and check executable consumers such as `ensure-gaze` and the `internal/setup/setup.go` install fallback. [scaffold-drift-20261102T042225-jay-flowers, scaffold-drift-20261102T042231-jay-flowers, scaffold-drift-20261102T042242-jay-flowers, scaffold-drift-20261102T042248-jay-flowers]
- Follow the sibling README's install guidance: prefer its primary package manager, switch the Go fallback to `/v2` only after verifying a corrected stable release, use explicit tags for prereleases, and retain release binaries as a fallback; upstream known-issues notes can identify deferred cross-repo fixes, as Gaze PR #296 did for UF #633. [scaffold-drift-20261102T042231-jay-flowers, scaffold-drift-20261102T042242-jay-flowers]

### Test plumbing and counts

- The CLI "N files processed" assertion (cmd/unbound-force/main_test.go:47-66) is a RANGE check, parsed via line-anchored regexp `(\d+) files processed$` — a plain
  substring test would let "167 files processed" satisfy the "67" case. The exact asset inventory is pinned by scaffold-level drift tests.
- Derive the CLI range from `len(expectedAssetPaths) + len(nonDeployedAssetPaths)`, subtracting the non-deployed devcontainer and the four activation-gated plugin entry points for the lower bound, then adding back the four gated assets for the upper bound; PR #882's 79 total assets give [74,78]. [scaffold-assets-20261031T025135-jay-flowers]
- Despite the range assertion, a fresh run can produce only base or base+4, never an intermediate count: `scaffold.Run` adds `pluginResult.activated` to `result.Created` only when `installAndActivateReviewPlugins` succeeds, and `atomicallyActivateReviewPlugins` discards its partial list on error. [scaffold-20261206T232927-jay-flowers]
- Update the `TestRunInit_FreshDir` window and its comment arithmetic in `cmd/unbound-force/main_test.go` in the same change as any new always-deployed embedded asset; each such asset moves both bounds by one. [scaffold-20261115T221636-jay-flowers, scaffold-20261116T121816-jay-flowers, scaffold-20261206T232924-jay-flowers]
- Check the window first if an asset change fails `make check`, and verify the upper bound on a machine where Node, npm, and OpenCode are present and activation can succeed. [scaffold-20261115T221636-jay-flowers, scaffold-20261206T232924-jay-flowers]
- CI without review-plugin activation checks only the lower count, so it can miss four consecutive unbumped additions; an activation-capable machine fails on the first, as happened with `.opencode/lib/report-recovery.ts` at count 91 while CI stayed green. [scaffold-20261206T232924-jay-flowers, scaffold-20261206T232927-jay-flowers]
- `//go:embed assets` excludes dotfiles without an `all:` prefix, so stray `.DS_Store` files do not change the count; if an `assets/openspec/**` glob returns nothing, read the directories directly or count the inventory entries. [scaffold-assets-20261031T025135-jay-flowers]
- An ownership flip only changes re-run disposition, not fresh-directory deployment counts; if a PR also corrects a stale range that activation-probe tolerance had masked, record the independent derivation in the design notes or CHANGELOG. [scaffold-ownership-20261031T183146-jay-flowers]
- `TestRunInit` can leak `cmd/unbound-force/.github/workflows/dewey-distill.yml.example` into the test binary's working directory; remove the stray artifact if it appears. [scaffold-20261116T121826-jay-flowers]
- Programmatically-generated config pattern (dcp.jsonc): `configureFoo(opts *Options) []subToolResult` following `configureOpencodeJSON()`, call site in `initSubTools()` via
  `collect()`, a knownNonEmbeddedFiles entry, and updates to all 5+ initSubTools result-count assertions. Raw-string constants (not embed.FS) suit small fixed-content files.
- JSONC handling: strip full-line `//` comments before `json.Unmarshal` (no parser dependency); fail safe with a malformed-JSON error result. Trivial helpers (<15 lines) may be
  inlined per package (stripDCPComments in doctor vs stripJSONCComments in scaffold); a third consumer triggers extraction to a shared package.
- Directory-walk callbacks need a hidden-file skip (`strings.HasPrefix(info.Name(), ".")`) for macOS `.DS_Store`.
- `uf init --stealth` (local-only, leaves tree git-clean): parse `git ls-files -s -z` and skip gitlink entries (stage mode 160000) — a submodule looks like a directory via
  os.Lstat but must never be os.RemoveAll'd during restore. Rollback is a first-class, baseline-diffing, fail-fast component: pre-init baseline of canonical paths/untracked/
  staged sets; restore `.git/info/exclude` before the untracked sweep; deletion restricted to the canonical scaffolded set; un-staging scoped to staged-now minus staged-at-start;
  error naming residual dirty paths.

### Managed regions, idempotency, and delegation

- Heading-only `strings.Contains` probes in `ensureAGENTSmdPackSection` and `ensureAGENTSmdSiblingSection` can report “already configured” for a user-authored section with different content; Dewey's `## Sibling Repositories` table suppresses UF permission-safety guidance in exactly the kind of repo likely to configure `.uf/sibling-repos.yaml`. [scaffold-20261030T212234-jay-flowers, scaffold-20261031T024139-jay-flowers]
- Use a UF-specific phrase within the section, such as `acquire_sibling_evidence`, or report heading-present/content-differs separately from actual prior deployment. [scaffold-20261030T212234-jay-flowers, scaffold-20261031T024139-jay-flowers]
- For managed blocks, `extractManagedRegion` must include the terminator line break, clamping to `len(content)` when the final line has no break; otherwise byte comparison against `gitignoreBlock` fails and each in-place upgrade adds another newline. [scaffold-20261102T015030-jay-flowers]
- Match delimiters by whole-line equality with trailing `\r` normalization, but retain the original breaks in the extracted bytes so CRLF blocks are upgraded once rather than missed and duplicated. [scaffold-20261102T015030-jay-flowers]
- Closing sentinels in `.gitignore` and `.git/info/exclude` must be comments so they neither act as Git patterns nor pollute `stealthExcludedPaths` accounting; extra paths added by `appendNewUntrackedToExclude` belong after the sentinel so managed rewrites leave them intact and whole-file rollback remains unaffected. [scaffold-20261102T023732-jay-flowers]
- Have the generator and `TestRun_GitignoreBlockTracksRepositoryFile` use the same `gitignoreBlock` constant, with the test asserting every managed line appears in the live repository file rather than repeating an expected string. [scaffold-drift-20261102T013541-jay-flowers]
- The drift that prompted this check omitted `.uf/config.yaml`, `.uf/dewey/config.yaml`, `.uf/sibling-clones/`, `.uf/sibling-cache/`, `.uf/feedback/`, and `.uf/progress/` from generated ignores even though the live file contained them. [scaffold-drift-20261102T013541-jay-flowers]
- Comment-only YAML override stubs are safe because the TypeScript consumers, `parseModelMatrix` and `parseReviewMatrixOverride`, independently treat a null or undefined document as a no-op; pin seeder bytes exactly and verify the production loader's empty-document behavior before relying on it. [scaffold-20261102T133007-jay-flowers]
- A literal anchor-and-splice helper such as `preservePluginDevDependencies` must report whether preservation succeeded, warn, or fail if existing state needs to be preserved but the anchor is absent; silently returning the generated asset is safe only when there was nothing to preserve. [scaffold-20261106T180912-jay-flowers]
- Otherwise the dropped state may only become visible downstream, for example when `npx` resolves an unpinned version from the registry. [scaffold-20261106T180912-jay-flowers]
- When asset deployment precedes delegation, use sentinels created only by the delegated tool, such as `.specify/scripts` or `openspec/config.yaml`; the starter constitution created bare `.specify` before delegation and silently skipped `specify init`, a failure that direct `initSubTools()` tests missed. [scaffold-delegation-20261025T183457-jay-flowers]
- Hoist the tool table, test the production embedded-path mapping against every sentinel, and make sentinel skips visible in results. [scaffold-delegation-20261025T183457-jay-flowers]
- Standardize failed `subToolResult` construction: `writeExcludeFile` sets `err`, while `writeGitignore`, `ensureOverrideStub`, and `ensureOpencodeGitignore` were observed returning a failed action and detail without it, making those failures invisible to the stealth fatal-error check and the summary's Error line. [scaffold-20261102T055928-jay-flowers]
- For every `Run()` early exit, map each disposition to `Status`, `FailedSubTools`, and the error return: `OverridesOnly` printed failures but returned an empty `Result` and nil error, unlike the D12 plugin-activation precedent that reports `partial` and counts failures while deliberately keeping the exit code zero. [scaffold-20261102T133010-jay-flowers]
- Where later writes depend on an earlier safety step, gate them on that step's disposition; call order alone does not enforce the dependency. [scaffold-20261102T133010-jay-flowers]
- Put activation-failure remedies in the consumer-shipped scaffold and doctor remediation text and doctor `InstallHints`; meta-repo escape hatches such as Makefile `PLUGIN_TEST_NPM`, CI jobs, and `AGENTS.md` do not reach consumers through `uf init`. [scaffold-20261107T164843-jay-flowers]
- Under D2, update all four remediation constants together (runtime and install in both scaffold and doctor), and update any spec-delta scenario that pins the changed text verbatim, such as SC-FR-004's offline-install command. [scaffold-20261107T164843-jay-flowers]
- If the remediation constants gain conditional logic, extract them to a shared internal package. [scaffold-20261107T164843-jay-flowers]
- PR 948 kept the two legacy-directory migrations separate: `migrateCommandDir` does a flat merge, moving old-only files and byte-comparing collisions before keeping the `commands/` copy and deleting the old one, with a warning on differences. [scaffold-20261106T184049-jay-flowers]
- `migrateSkillDir` walks recursively, creates destination directories for moves, removes byte-identical duplicates or stale tool-owned files recognized by `isScaffoldSkillFile`, and preserves both copies with a warning for other differing collisions; it cleans empty directories deepest-first and reports `skipped` on an idempotent rerun. [scaffold-20261106T184049-jay-flowers]
- CS-004 requires extraction only when logic appears in more than two locations, so the shared skeleton was deliberately left in place at two call sites. [scaffold-20261106T184049-jay-flowers]
- Before implementing a third migration policy in `internal/scaffold`, extract the shared `DivisorOnly` guard, `Lstat` probe, silent no-op and symlink skip, atomic rename for an old-only directory, and `subToolResult` reporting across all sites in the same change; keep the per-directory merge policy separate. [scaffold-20261106T184049-jay-flowers]

### Mirror-sync constraints

- Mirror-synced plugin files multiply refactor surfaces: the canonical tree, the byte-identical mirror, `expectedAssetPaths`, `task42CanonicalAssets` (scaffold_test.go:1470),
  barrel-entry constraints, and closure-test import grammar.
- Dual-copy set: agent-executor.ts, invoke-agent/index.ts, review-dispatch/index.ts, uf-workflow/index.ts, uf-finale/index.ts, and command templates (uf.unleash.md, uf-init.md).
- Import-closure regexes in staging tests (plugin_activation_test.go) must cover every relative-prefix form the module layout can produce: a character class admitting `/` while
  requiring a literal `./` lets parent-relative (`../`) imports from nested modules silently escape the closure — staging gaps fail open. Decide the supported layout grammar
  first; regex and doc comment must state the same layout.
- Register new template pairs in `task42CanonicalAssets` so `TestSCFR001_CanonicalAssetSurfaceMatchesMirrors` checks `bytes.Equal`; `expectedAssetPaths` pins deployment existence, and a preservation test's substring assertion is not a parity check. [scaffold-drift-20261102T200853-jay-flowers]
- The `uf/model-matrix.yaml` pair is the precedent for the missing `uf/preflight.yaml` pin; if the meta repo later uses a deliberately customized `.uf/preflight.yaml`, re-scope the byte-parity requirement rather than treating intentional divergence as drift. [scaffold-drift-20261102T200853-jay-flowers]
- Schema changes can span `schemas/`, `.uf/schemas/`, and `internal/scaffold/assets/uf/schemas/`; enumerate each affected copy, samples, READMEs, and newly imported libraries in the spec impact and tasks because a fixed mirror inventory does not discover every affected surface. [scaffold-mirrors-20261028T165923-jay-flowers, scaffold-drift-20261104T154537-jay-flowers]
- For registry-to-deployed schema checks, derive the expected shipped set from `task42CanonicalAssets` and fail on absence within that set; requiring every registry schema to ship is wrong, and skipping on `os.IsNotExist` with only a `compared>0` check fails open. [scaffold-drift-20261104T154537-jay-flowers]
- The shipped set includes lesson proposal, model matrix, review dispatch, review matrix v2 and v3, review verdict v2.0.0, reviewer capabilities, and sibling repos; quality report, hero manifest, feedback triage, envelope, issue triage, review verdict v1.0.0, and `schemas/samples/*.json` are registry-only. [scaffold-drift-20261104T154537-jay-flowers]
- For a new shared `.opencode/lib/` dependency of a scaffolded plugin, register ownership in `isToolOwned`, staging in `stageReviewPluginSources`, deployment and parity in `expectedAssetPaths` and `task42CanonicalAssets`, and re-derive the CLI count range. [scaffold-mirrors-20261101T134630-jay-flowers]
- Where applicable, also document deliberately repo-local companions in `knownNonEmbeddedFiles`, test `isDivisorAsset` exclusions, add per-developer overrides to the managed ignore block, and cross-validate the three schema copies with pinned per-fixture verdicts, as in PR #894. [scaffold-mirrors-20261101T134630-jay-flowers]

## History

- Apr 2026 (earliest learning): cherry-pick marker duplication — dual-copy coordination predates the test-enforced workflow.
- Jun 2026: /uf-init edits caught in spec review for missing embedded-copy sync; idempotency checks split into variant checks; explicit-staging rule applied to insertion content.
- Aug 2026: skills added to the reverse-drift canonicalDirs walk (forcing knownNonEmbeddedFiles registration plus a hidden-file skip); Spec 022 hivemind guard; isNeverOverwrite
  separated from isToolOwned; dcp.jsonc + JSONC parsing; TodoWrite blocks in pipeline templates. The August compile carried 5 scaffold-prefixed learnings; 20 exist as of Oct 2026.
- Hivemind migration (Spec 022): `hivemind_*` renamed to `replicator_org_*` / `replicator_comms_*` / `replicator_forge_*` / `dewey_*`, guarded by
  `TestScaffoldOutput_NoHivemindReferences` (scaffold_test.go:3348). Stale references surfaced in always-on-guidance/SKILL.md during scaffolding — update tool names before
  scaffolding files with legacy references.
- Count assertions evolved from hardcoded values ("39 files processed") to the [70,74] range with regexp parsing, as the asset inventory grew and exact lists moved to
  scaffold-level drift tests.
- knownNonEmbeddedFiles grew steadily: speckit files, then openspec config/skills, replicator agents/commands/skills, dewey commands, gaze agents (cross-repo canonical), legacy
  reviewers, DCP config, determinism pack/skill.
- Convention packs grew from default/custom to severity, content, ci, determinism — acquiring the two-gate requirement, the validator skip list, and the global rule-ID prefix
  namespace along the way.
- Oct 2026: plugin mirror-sync discipline hardened (review-dispatch/index.ts synced twice during fetch-pr-review-context), blob-hash parity review technique, staging closure
  regex fail-open fix (PR 745 round 2), scaffold-embedded-references-only governance rule.
