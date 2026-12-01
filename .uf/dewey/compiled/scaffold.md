---
tier: draft
compiled_at: 2026-12-01T21:33:17Z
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
topic: scaffold
synthesis_model: gpt-6.2-sol
---

# Scaffold

## Current state (November 2026): Scaffold copies and drift gates

- `internal/scaffold/assets/` is the source tree for generation, embedded by `//go:embed assets` into `var assets embed.FS`. The repo keeps active copies in `.opencode/commands/`, `.opencode/agents/`, `.opencode/skills/`, `.opencode/uf/packs/`, and the plugin and library directories. In drift tests and reviews, “canonical repo-root file” means the active file paired with an embedded asset; it does not change which tree `uf init` emits.
- `TestEmbeddedAssets_MatchSource` (`scaffold_test.go:93`, with the underscore) enforces byte identity and prints the exact `cp` remediation for each drifted file. The reverse check, `TestCanonicalSources_AreEmbedded`, walks the canonical directories and fails on files absent from both `expectedAssetPaths` and `knownNonEmbeddedFiles`.
- Under `.opencode/commands/`, only the 13 `uf.*` commands are embedded by UF. `speckit.*`, `opsx-*`, and other non-UF commands are repo-local from UF's perspective; Specify and OpenSpec manage their own command files. Check `internal/scaffold/assets/opencode/` before flagging a missing mirror. [scaffold-20261030T212236-jay-flowers, scaffold-mirrors-20261030T212223-jay-flowers]
- `expectedAssetPaths` pins deployment inventory, not the explicit byte-parity contract for every new template pair. Register new repo-root/embedded pairs in `task42CanonicalAssets`, where `TestSCFR001_CanonicalAssetSurfaceMatchesMirrors` compares them with `bytes.Equal`. `uf/model-matrix.yaml` is the precedent; the missing `uf/preflight.yaml` entry left its parity requirement unenforced. A rerun-preservation substring test is not equivalent. If the meta repo later customizes its own `.uf/preflight.yaml` with real checks, re-scope the parity requirement rather than treating intentional customization as drift. [scaffold-drift-20261102T200853-jay-flowers]
- Content gates have two patterns. `TestQuestionToolPresentationContractGates` and `TestConsolidateDispatchFinalizationContractGates` read embedded files through `assetContent("opencode/commands/<name>")`; the live copy is covered transitively through `TestEmbeddedAssets_MatchSource`. `command_contract_test.go`'s `assertCommandCopies` reads both copies directly. Specs and tasks should name the read path the test actually uses. [scaffold-content-gates-20261102T045330-jay-flowers]
- Drift detection is a Go test gate under `make test` and `make check`. `make plugin-test` runs only the Vitest TypeScript suite; do not attach scaffold drift verification to it.
- Runtime-gated scaffolds need drift tests for **every emitted shape**. Replicator's OpenCode v2 agent-kit migration (#804) requires coverage for both v1-shaped and v2-native output; testing only the canonical shape leaves drift visible only on machines running the uncovered runtime. [opencode-v2-migration-20261102T003016-jay-flowers]

## Editing, reviewing, and triaging scaffold changes

- Edit the embedded source first, copy it to the active path, run `go test -run TestEmbeddedAssets_MatchSource ./internal/scaffold/`, then run `make check` before review. One `cp` per drifted file is the fix. Re-sync after every modification round, including review fixes; one forgotten copy can block the pipeline.
- Name mirror-sync tasks and twin paths from the start. In `add-todowrite-to-pipelines`, all six reviewers flagged the missing embedded twin. Issue triage should likewise name both files and any scaffold test pins: #819 lists `.opencode/commands/uf.unleash.md`, `internal/scaffold/assets/opencode/commands/uf.unleash.md`, and `internal/scaffold/scaffold_test.go`. The same mirror-pair pattern recurs in `uf init`, `gaze init`, and `replicator init`. [issue-triage-20261102T001319-jay-flowers]
- For a quick review, compare the unified diff's `index <old>..<new>` lines. Matching Git blob-hash pairs establish byte parity at both base and head, subject to the negligible collision risk with abbreviated hashes. A mismatch or missing mirror warrants checking the files or running the Go drift gate; the diff shortcut does not replace CI. This also lets reviewers verify changelog claims about synchronized copies. [scaffold-mirror-20261102T170222-jay-flowers, scaffold-mirror-verification-20261103T210014-jay-flowers, scaffold-mirrors-20261025T145313-jay-flowers, scaffold-mirrors-20261030T212223-jay-flowers, scaffold-mirrors-20261031T133108-jay-flowers]
- For per-repo scaffold refresh issues, use file-level acceptance criteria rather than “peer review and CI green.” Replicator #52 specifies removal of old unprefixed commands, presence of new `uf.` commands, refreshed skills and packs, and CI-equivalent checks; compare the weaker generic gates in issues such as UF #591. Plain `uf init` deterministically refreshes tool-owned files. Test known defect classes explicitly: org-specific content leakage, pre-rename command references, and schemas installed without matching consumer config changes. [issue-triage-20261102T041017-jay-flowers]
- Reset pipeline command-template checklists from `[x]` to `[ ]` in both copies before committing; baked-in session state propagates to newly scaffolded projects. Cherry-picks can duplicate scaffold markers when both branches independently added them. Keep only the first marker in both live and embedded files, or `TestEmbeddedAssets_MatchSource` and `TestEmbeddedAssets_SingleMarker` fail.
- Match inserted instructions to the command's structure—steps, checklist items, or phases. Use explicit staging (`git add <paths>`), never `git add -A`. Open `<protect>` after `## Instructions`, close it before the final sections, and check for existing tags before insertion. `/uf.init` variant checks need separate structural markers for the branch check, dirty tree, commit-before-archive, and branch-switch confirmation so partial application cannot pass as complete.

## Ownership, overrides, and upgrade behavior

- `isToolOwned` gates overwrite-on-diff on plain re-init. Tool-owned assets include `openspec/schemas/`, `uf/schemas/`, `opencode/commands/`, `opencode/skills/`, `opencode/package.json`, activation-gated assets, specific `lib/*.ts` files, and canonical convention packs.
- Personal templates such as agent files (including Divisor personas) and `*-custom.md` packs are seeded once and left alone on plain re-init. Distinguish those **user-owned** templates from **project-owned** committed extension points: `.uf/review-matrix.yaml`, `.uf/reviewer-capabilities.yaml`, and `.uf/sibling-repos.yaml`. The distinction should be consistent across code comments, `TestIsToolOwned`, documentation examples, the changelog, and the website's `developer.md`. When the website still documents the old two-category model, file its required sync issue before merging. [scaffold-ownership-20261031T145547-jay-flowers, scaffold-ownership-20261031T183142-jay-flowers]
- `isNeverOverwrite` is a separate protection predicate, checked **before** `opts.Force`; `TestRun_ForceOverwrites` dynamically subtracts protected files from `expectedAssetPaths`. The current protected asset is `.specify/memory/constitution.md`. Other preserved assets can be explicitly replaced with `--force`; neither the generic skip hint “use --force to overwrite” nor the flag help “Overwrite all existing files” is accurate for the constitution. Issue #585's maintainer-selected Option B is to distinguish the skip reasons and document the exception, not remove the governance guard. Reconcile the unarchived `fix-constitution-scaffold` FR-003 scenario from #213, which still says force overwrites the constitution. [scaffold-file-ownership-20261102T040938-jay-flowers, scaffold-governance-20261102T040930-jay-flowers]
- Any file a runtime remediation tells users to edit must survive a plain re-init. In #884, review-dispatch instructed users to add `.uf/reviewer-capabilities.yaml` entries, but scaffold treated the file as tool-owned. The reclassification aligns the manifest with the project-owned review matrix and user-owned agent definitions. “Closed” in Spec 005 FR-023 refers to who qualifies for dispatch—only explicitly listed agents—not whether projects can register entries. Use an explicit `isToolOwned` branch, update the ownership test table, and test a plain rerun with bytes differing from the embedded asset: it must report `Skipped` and preserve the file byte-for-byte. That one path covers both local edits surviving and new defaults not automatically flowing to already-seeded repos; the meta repo's `.uf/` mirror still stays byte-identical to the embedded asset. [scaffold-20261031T135825-jay-flowers, scaffold-ownership-20261031T145547-jay-flowers]
- Treat an `Updated` → `Skipped` change as upgrade behavior and cover it in release notes. Lost auto-refresh is the trade-off for persistent customization; a fail-closed dispatch error should name the missing reviewer and the exact file to edit. For versioned project-owned assets, warn on schema-version or canonical-hash divergence at re-init, or make the downstream failure explicit and actionable. In #649, `.uf/review-matrix.yaml` silently remained on flat v2 provider strings while the scaffold moved to v3's structured profiles, defaults, advisor, runs, risk augmentation, and limits, breaking dispatch paths such as review council, issue triage, and feedback handling. Ownership comments must say `--force` is an explicit replacement path, not suggest ordinary project-owned files are force-protected. [scaffold-ownership-20261101T215427-jay-flowers, scaffold-ownership-20261102T035440-jay-flowers, scaffold-ownership-20261102T035442-jay-flowers]
- Comment-only per-developer YAML stubs are safe because the TypeScript consumers treat the parsed null document as a no-op: `.opencode/lib/model-matrix.ts`'s `parseModelMatrix` returns the canonical no-op matrix for null/undefined, and `.opencode/plugins/review-dispatch/index.ts`'s `parseReviewMatrixOverride` accepts an empty override. Verify that behavior in the production loader before depending on it across languages; pin the stub bytes in Go seeder tests and keep the independent loader guards. [scaffold-20261102T133007-jay-flowers]

## Cross-repo ownership, schemas, and convention packs

- `knownNonEmbeddedFiles` (`scaffold_test.go:2704`) is the sanctioned registry for repo-local files not produced by `uf init`: Speckit commands/templates/scripts; OpenSpec config and skills; Gaze agents/commands; legacy Spec 019 reviewer agents; Replicator-scaffolded agents/commands/skills; Dewey commands; `dcp.jsonc`; and the determinism pack/skill. Gaze's canonical agent sources live in `gaze/internal/scaffold/assets/agents/`. During large removals, grep `scaffold_test.go` for removed hero or feature names; dead `knownNonScaffolded` or `knownExternalFiles` entries are easy to miss.
- Embedded templates, plugin remediation text, and agent checklists must only reference artifacts that are themselves scaffolded. Scaffolded skills include `always-on-guidance`, `dispatch-advisor`, `pre-flight`, `review-context`, `speckit-workflow`, and `tier-routing`. References to repo-local artifacts such as the determinism pack or `determinism-first` skill dangle in hero repos after `uf init`.
- Schema copies can occupy three locations: `schemas/`, `.uf/schemas/`, and `internal/scaffold/assets/uf/schemas/`. The embedded↔`.uf` equality is pinned by `task42CanonicalAssets`; the root registry↔`.uf` edge was historically convention-only. A registry parity guard should derive its required shipped set from `task42CanonicalAssets` and fail on missing copies from that set, not silently skip `os.IsNotExist` or rely on `compared > 0`. The eight shipped entries are lesson-proposal, model-matrix, review-dispatch, review-matrix v2 and v3, review-verdict v2.0.0, reviewer-capabilities, and sibling-repos. Quality-report, hero-manifest, feedback-triage, envelope, issue-triage, review-verdict v1.0.0, and `schemas/samples/*.json` are registry-only. [scaffold-mirrors-20261028T165923-jay-flowers, scaffold-drift-20261104T154537-jay-flowers]
- In schema/plugin change proposals, enumerate every copy plus affected samples, READMEs, and any new library dependencies in Impact and tasks. A pinned plugin can still reach an adopting repo without a new imported module if that module was never registered for deployment. The `optional-profile-models` change's task 5.2 explicitly included scaffold copies for schema v3. [scaffold-mirrors-20261028T165923-jay-flowers]
- Adding a convention pack triggers both `TestCanonicalSources_AreEmbedded` (register a deliberately repo-local pack in `knownNonEmbeddedFiles`) and `TestValidateConventionPack_AllPacksValid` (`internal/schemas/packvalidator_test.go`; non-coding packs require a reasoned skip-list entry, as for `severity.md`, `content.md`, `ci.md`, and `determinism.md`). Cover both or `make test` fails.
- Promoting a governance pack to scaffold deployment changes both its registration and its stated customization model. For meta-prompt (#888/#889), update the embedded tree, `alwaysDeployedPacks`, and ownership as needed, and replace the pack's “not a scaffold asset” and “ships no `-custom.md` companion” statements in the same change. Hero repos need the seeded-once, user-owned `meta-prompt-custom.md` extension point; they cannot revise the meta repo's canonical pack through their own governance process. Treat the text revisions as in-scope mechanical work. The determinism pack has the same repo-local header trap. Verify identifiers rather than old issue line numbers: `isDivisorAsset` is a mode filter, not the ownership list; at #889 triage, slice 1 had already registered `uf/model-matrix.yaml`, and `uf/schemas/` already had blanket tool ownership. [scaffold-deployment-20261101T215856-jay-flowers, scaffold-deployment-20261101T215901-jay-flowers]
- Pack rule IDs share one global namespace because readdir discovery loads all packs into each Divisor prompt. Existing prefixes include CS/AP/SC/TC/DR (default and language packs), VB/BA/PR/TD/FA/FT (content), and CI (CI). Grep `.opencode/uf/packs/` and its embedded mirror before allocating `NN-NNN` IDs.
- `severity.md` defines only the LOW/MEDIUM spec-review auto-fix boundary. The enumerated fix-scope list is the hybrid fix policy in `uf.review-council.md`; cite that command when paraphrasing the list.
- Sweep the whole repo for old and new Go module paths after a sibling's major-version migration. After Gaze moved to `github.com/unbound-force/gaze/v2`, unsuffixed `go install …@latest` silently kept returning v1.9.0. UF #633 covered UF-owned `cobalt-crush-dev.md` and `uf.review-council.md` plus their embedded twins; a full sweep also found Makefile `ensure-gaze`, the release-gated `internal/setup/setup.go` fallback, and Gaze-owned `gaze-reporter.md`, which must refresh through Gaze's scaffold rather than a UF-local patch. Follow the sibling README's package-manager-first guidance, switch stable `/v2` Go install only after verifying a corrected stable release, use explicit tags for prereleases, and retain release binaries as fallback. Upstream “Known issues” notes can identify deferred ownership, as Gaze PR #296 did for UF #633 after PR #290's migration. [scaffold-drift-20261102T042225-jay-flowers, scaffold-drift-20261102T042231-jay-flowers, scaffold-drift-20261102T042242-jay-flowers, scaffold-drift-20261102T042248-jay-flowers]

## Plugin staging, asset registration, and test counts

- Mirror-synced plugin refactors span the live and embedded trees, `expectedAssetPaths`, `task42CanonicalAssets`, barrel-entry constraints, and import-closure tests. The dual-copy set includes `agent-executor.ts`, `invoke-agent/index.ts`, `review-dispatch/index.ts`, `uf-workflow/index.ts`, `uf-finale/index.ts`, and command templates such as `uf.unleash.md` and `uf-init.md`.
- For a new `.opencode/lib/` module consumed by a scaffolded plugin, register both copies and check `isToolOwned`, `stageReviewPluginSources`, `expectedAssetPaths`, `task42CanonicalAssets`, and the CLI test's count range. Where applicable, register repo-local companions in `knownNonEmbeddedFiles` with the rationale, test `isDivisorAsset` exclusions for assets outside review dispatch, add per-developer overrides to the managed gitignore block, and synchronize all three schema copies with a cross-validation harness that pins fixture verdicts. PR #894 is the model-matrix precedent. [scaffold-mirrors-20261101T134630-jay-flowers]
- Staging import-closure regexes in `plugin_activation_test.go` must cover every supported relative prefix. A regex that admits `/` in a character class but requires literal `./` lets `../` imports in nested modules escape the closure silently. Decide the allowed layout first, then make the regex and its comment describe the same grammar.
- The CLI's “N files processed” test (`cmd/unbound-force/main_test.go:47–66`) parses a line-anchored `(\d+) files processed$` regexp and checks a range; a substring test could let “167 files processed” satisfy a check for “67.” Exact inventory belongs in the scaffold tests.
- Derive the range from `len(expectedAssetPaths) + len(nonDeployedAssetPaths)`: subtract the one non-deployed devcontainer and the four activation-gated plugin `index.ts` files for the lower bound, then add the four gated files for the upper bound. PR #882's base had 78 assets (`77 + 1`); its head had 79 after adding one library asset, so the range was `[74,78]`. The old “76 total” comment was stale and `[71,75]` was under-bounded. `//go:embed assets` without `all:` excludes dot-files such as `.DS_Store`; if `assets/openspec/**` returns “No files found” in the glob tool, inspect the directories directly or count inventory entries. [scaffold-assets-20261031T025135-jay-flowers]
- An ownership flip changes rerun dispositions, not fresh-directory asset counts. If a PR also updates a fresh-dir count assertion, document the independent re-derivation in the changelog or design notes. The #884 change's correction to `[73,77]` at 78 assets was a stale-baseline repair exposed by a run with all four activation probes, not a consequence of reclassifying reviewer capabilities. [scaffold-ownership-20261031T183146-jay-flowers]

## Initialization, managed regions, and failure reporting

- Tool delegation follows asset deployment, so never use a sentinel the scaffold itself can create. A bare `.specify` directory was created by the starter constitution and suppressed `specify init` on fresh non-force runs; tests calling `initSubTools()` directly bypassed the collision. Use tool-exclusive sentinels such as `.specify/scripts` and `openspec/config.yaml`. Hoist the tool table, test the embedded FS through the production path mapping for assets equal to or under a sentinel, and emit a visible skip result. [scaffold-delegation-20261025T183457-jay-flowers]
- `ensureAGENTSmdPackSection` and `ensureAGENTSmdSiblingSection` use heading-only `strings.Contains` checks. Dewey's pre-existing `## Sibling Repositories` table can suppress UF's permission-safety guidance while reporting “already configured.” The collision is structural: repos documenting siblings are also likely to declare `.uf/sibling-repos.yaml` and trigger the append. Probe within the section for a UF-specific phrase such as `acquire_sibling_evidence`, or distinguish “heading present, content differs” from prior deployment in the action string. [scaffold-20261030T212234-jay-flowers, scaffold-20261031T024139-jay-flowers]
- For generated config such as `dcp.jsonc`, follow `configureFoo(opts *Options) []subToolResult` after `configureOpencodeJSON()`, collect it in `initSubTools()`, register it in `knownNonEmbeddedFiles`, and update all five or more result-count assertions. Small fixed files can use raw-string constants instead of `embed.FS`. For JSONC, strip full-line `//` comments before `json.Unmarshal` and return a malformed-JSON error result; helpers under 15 lines can stay package-local (`stripDCPComments` in doctor, `stripJSONCComments` in scaffold), with extraction on a third consumer. Directory-walk callbacks need a hidden-file skip (`strings.HasPrefix(info.Name(), ".")`) for macOS `.DS_Store`.
- Give generated gitignore blocks a drift test that reads the **same Go constant** the writer uses. `TestRun_GitignoreBlockTracksRepositoryFile` checks that every managed line exists in the live repository file; do not redeclare the expected block in the test. The November drift involved six missing entries: `.uf/config.yaml`, `.uf/dewey/config.yaml`, `.uf/sibling-clones/`, `.uf/sibling-cache/`, `.uf/feedback/`, and `.uf/progress/`. Add checks for new managed entries in the same change. [scaffold-drift-20261102T013541-jay-flowers]
- `extractManagedRegion` must return the exact span occupied by the canonical block, including the closing sentinel's line break, or clamp to `len(content)` when the final line has no break. Omitting the newline makes current content compare unequal and makes `content[:start] + canonical + content[end:]` keep appending newlines. Match delimiters by line equality after trimming trailing `\r`; a CRLF file then upgrades once to the LF canonical block instead of taking the append path and duplicating the block. [scaffold-20261102T015030-jay-flowers]
- Closing sentinels in `.gitignore` and `.git/info/exclude` must be comments: a non-comment sentinel becomes an active pattern and miscounts extras in parsers such as `stealthExcludedPaths`. More generally, choose delimiters that are inert in the host format. `appendNewUntrackedToExclude` adds extras after the sentinel at EOF, outside the region replaced by in-place upgrades. Rollback that restores pre-write bytes wholesale is unaffected by the region shape. [scaffold-20261102T023732-jay-flowers]
- `uf init --stealth` is local-only and should leave the tree git-clean. Parse `git ls-files -s -z` and skip mode `160000` gitlinks; a submodule looks like a directory to `os.Lstat` but must never be passed to `os.RemoveAll` during restore. Rollback is baseline-diffed and fail-fast: capture canonical, untracked, and staged sets before init; restore `.git/info/exclude` before sweeping untracked files; restrict deletions to the canonical scaffold set; unstage only paths newly staged by the run; and name residual dirty paths in the error.
- Make failure literals consistent across `subToolResult` writers. `writeExcludeFile` sets `err`; `writeGitignore`, `ensureOverrideStub`, and `ensureOpencodeGitignore` were found returning `action: "failed"` and detail with nil `err`. This matters because stealth `Run()` treats `sr.err` as fatal and `printSummary` uses it to print an `Error` line. Fix the convention across the writer family, or use a shared failure constructor. [scaffold-20261102T055928-jay-flowers]
- For each early return from `Run()`, map every possible disposition to `Result.Status`, `FailedSubTools`, and the returned error or explicitly document why it is omitted. The reviewed `OverridesOnly` branch printed failures but returned an empty result and nil error. D12's plugin activation behavior is the soft-failure precedent: report `Status: "partial"` and increment `FailedSubTools` while deliberately keeping exit code zero. Also check that safety ordering is enforced by the prerequisite's disposition; simply calling the seeder after the prerequisite does not make it conditional on success. [scaffold-20261102T133010-jay-flowers]
- Text-anchor injections into upstream-generated files can silently stop applying after upstream changes. In UF #713, `/uf.init` anchors written for OpenSpec 1.2.0 did not match 1.14.1 output. Require only a stable core file set and warn on optional expanded-set omissions, such as a legacy-migrated profile without the update workflow. Expect regeneration to clobber customizations, reapply them through an explicit KEEP/DROP table, and prefer wrappers or skills over depending on stock file internals. [scaffold-customization-20261102T024333-jay-flowers]

## History

- **Apr 2026:** Cherry-pick marker duplication was the earliest recorded learning; dual-copy coordination predated the test-enforced workflow.
- **Jun 2026:** `/uf-init` edits were caught in spec review for missing embedded-copy sync. Idempotency checks were split into independent variants, and explicit staging was applied to inserted instructions.
- **Aug 2026:** Skills joined the reverse-drift directory walk, requiring `knownNonEmbeddedFiles` registration and a hidden-file skip. Other additions included the Spec 022 Hivemind guard, separate `isNeverOverwrite`, `dcp.jsonc` with JSONC parsing, and TodoWrite blocks in pipeline templates. The August compile carried five scaffold-prefixed learnings; October had 20.
- **Spec 022 Hivemind migration:** `hivemind_*` was renamed to `replicator_org_*`, `replicator_comms_*`, `replicator_forge_*`, and `dewey_*`, guarded by `TestScaffoldOutput_NoHivemindReferences` (`scaffold_test.go:3348`). Stale references surfaced in `always-on-guidance/SKILL.md`; update legacy tool names before scaffolding affected files.
- **Inventory evolution:** The CLI test moved from hardcoded values such as “39 files processed” to a regexp-parsed `[70,74]` range as exact inventories moved to scaffold-level tests. Later corrections derived the range from deployment and activation counts rather than treating the old range as fixed. [scaffold-assets-20261031T025135-jay-flowers]
- **Registry and pack growth:** `knownNonEmbeddedFiles` expanded from Speckit to OpenSpec config and skills, Replicator assets, Dewey commands, cross-repo Gaze agents, legacy reviewers, DCP config, and the determinism pack/skill. Packs grew from default/custom to include severity, content, CI, and determinism, bringing the two-gate check, validator skip list, and global rule-ID namespace.
- **Oct 2026:** Plugin mirror-sync discipline hardened; `review-dispatch/index.ts` was synced twice during `fetch-pr-review-context`. Blob-hash parity checks, PR #745 round 2's staging-closure fix, and the scaffold-embedded-references-only rule became part of review practice.
