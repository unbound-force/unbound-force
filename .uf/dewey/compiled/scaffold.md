---
tier: draft
compiled_at: 2026-10-25T16:28:46Z
compiled_by: rits/zai-org/glm-5-3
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
  - scaffold-ownership-20261102T035444-jay-flowers
  - scaffold-ownership-20261102T035446-jay-flowers
  - scaffold-ownership-20261102T035448-jay-flowers
  - scaffold-ownership-20261102T040932-jay-flowers
  - scaffold-ownership-20261102T040935-jay-flowers
  - scaffold-ownership-20261102T040940-jay-flowers
  - scaffold-security-20261101T210116-jay-flowers
  - scaffold-security-20261101T220851-jay-flowers
  - scaffold-sentinels-20261101T233831-jay-flowers
  - scaffold-testing-20261025T183451-jay-flowers
  - scaffold-testing-20261030T212248-jay-flowers
  - scaffold-testing-20261101T185714-jay-flowers
  - scaffold-testing-20261101T210118-jay-flowers
  - scaffold-testing-20261101T220853-jay-flowers
  - scaffold-testing-20261101T220859-jay-flowers
  - scaffold-testing-20261102T050001-jay-flowers
  - scaffold-twin-contract-20261102T011852-jay-flowers
  - spec-review-20261028T165920-jay-flowers
topic: scaffold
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
- Most-flagged spec-review finding: modifying `.opencode/` files without syncing the embedded twin (all 6 reviewers flagged it in add-todowrite-to-pipelines). Proposals touching
  live plugin/command/lib files MUST include lockstep scaffold-sync tasks naming the twin paths from the start.

### Tool-owned vs custom assets

- `isToolOwned` (scaffold.go:638-689) gates auto-update on content diff. Tool-owned: `openspec/schemas/`, `uf/schemas/`, `opencode/commands/`, `opencode/skills/`,
  `opencode/package.json`, activation-gated assets, specific `lib/*.ts` files, `uf/reviewer-capabilities.yaml`, canonical convention packs.
- User-owned: agent files (including Divisor personas), `uf/review-matrix.yaml`, `uf/sibling-repos.yaml`, and `*-custom.md` packs — exempt initial deployment templates; `uf init`
  seeds the embedded copy once and never overwrites the canonical file thereafter.
- Orthogonal predicate `isNeverOverwrite` (constitution-class artifacts): user-owned AND survives `--force`; its guard clause sits before the `opts.Force` block to intercept all
  overwrite paths. `TestRun_ForceOverwrites` subtracts never-overwrite files from `expectedAssetPaths` dynamically, so new protected files adapt.

### The edit workflow

- Edit the canonical source first, `cp` to the active copy, then run `go test -run TestEmbeddedAssets_MatchSource ./internal/scaffold/`; run `make check` before review. One `cp`
  per drifted file is the fix — any forgotten file blocks the pipeline. Re-sync after every modification round, including code-review fix loops.
- Session-state hygiene: execution-checklist markers (`[x]`) in pipeline command templates mutate during runs and MUST be reset to `[ ]` before committing — in both copies,
  since baked-in state propagates to every newly scaffolded project.
- Cherry-picking scaffold syncs across branches duplicates scaffold markers (both branches add markers independently); dedup keeps only the first marker per file, applied to
  live files AND embedded copies, or `TestEmbeddedAssets_MatchSource` and `TestEmbeddedAssets_SingleMarker` fail.
- Template conventions: instruction blocks adapt terminology to each command's local structure (steps vs checklist items vs phases); insertion content uses explicit staging
  (`git add <paths>`), never `git add -A`; `<protect>` blocks open after `## Instructions` and close before final sections, with idempotency checks for existing tags.
- `/uf.init` idempotency checks must be split into independent variant checks with distinct structural markers (branch check, dirty tree, commit-before-archive, branch-switch
  confirmation) so partial application is never mistaken for complete application.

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

### Test plumbing and counts

- The CLI "N files processed" assertion (cmd/unbound-force/main_test.go:47-66) is a RANGE check [70,74], parsed via line-anchored regexp `(\d+) files processed$` — a plain
  substring test would let "167 files processed" satisfy the "67" case. The exact asset inventory is pinned by scaffold-level drift tests.
- Programmatically-generated config pattern (dcp.jsonc): `configureFoo(opts *Options) []subToolResult` following `configureOpencodeJSON()`, call site in `initSubTools()` via
  `collect()`, a knownNonEmbeddedFiles entry, and updates to all 5+ initSubTools result-count assertions. Raw-string constants (not embed.FS) suit small fixed-content files.
- JSONC handling: strip full-line `//` comments before `json.Unmarshal` (no parser dependency); fail safe with a malformed-JSON error result. Trivial helpers (<15 lines) may be
  inlined per package (stripDCPComments in doctor vs stripJSONCComments in scaffold); a third consumer triggers extraction to a shared package.
- Directory-walk callbacks need a hidden-file skip (`strings.HasPrefix(info.Name(), ".")`) for macOS `.DS_Store`.
- `uf init --stealth` (local-only, leaves tree git-clean): parse `git ls-files -s -z` and skip gitlink entries (stage mode 160000) — a submodule looks like a directory via
  os.Lstat but must never be os.RemoveAll'd during restore. Rollback is a first-class, baseline-diffing, fail-fast component: pre-init baseline of canonical paths/untracked/
  staged sets; restore `.git/info/exclude` before the untracked sweep; deletion restricted to the canonical scaffolded set; un-staging scoped to staged-now minus staged-at-start;
  error naming residual dirty paths.

### Mirror-sync constraints

- Mirror-synced plugin files multiply refactor surfaces: the canonical tree, the byte-identical mirror, `expectedAssetPaths`, `task42CanonicalAssets` (scaffold_test.go:1470),
  barrel-entry constraints, and closure-test import grammar.
- Dual-copy set: agent-executor.ts, invoke-agent/index.ts, review-dispatch/index.ts, uf-workflow/index.ts, uf-finale/index.ts, and command templates (uf.unleash.md, uf-init.md).
- Import-closure regexes in staging tests (plugin_activation_test.go) must cover every relative-prefix form the module layout can produce: a character class admitting `/` while
  requiring a literal `./` lets parent-relative (`../`) imports from nested modules silently escape the closure — staging gaps fail open. Decide the supported layout grammar
  first; regex and doc comment must state the same layout.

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

## issue-triage-20261102T001319-jay-flowers

In Unbound Force repos, scaffolded user-facing command files (e.g., .opencode/commands/uf.unleash.md) have byte-pinned embedded mirrors under internal/scaffold/assets/ enforced by scaffold drift tests, plus scaffold test pins in scaffold_test.go. When triaging documentation issues that track changes to scaffolded surfaces, verify the issue enumerates BOTH copies and the test pins — a docs issue naming only the .opencode/ path describes a fix that cannot land cleanly, because updating one side of a mirrored pair fails drift detection. Issue #819 models the complete pattern: it lists .opencode/commands/uf.unleash.md, internal/scaffold/assets/opencode/commands/uf.unleash.md, and internal/scaffold/scaffold_test.go as affected surfaces. This mirror-pair pattern recurs across the org (unbound-force uf init, gaze init, replicator init all carry drift-detection mirror pairs).

## issue-triage-20261102T041017-jay-flowers

Scaffold-sync chores ("re-run uf init to refresh scaffolded files") recur across the Unbound Force org as per-repo tracking issues (e.g., replicator issue #52, unbound-force issue #591 for the complytime org). The strongest precedent (replicator #52) defines file-level acceptance criteria — old unprefixed command files removed, new `uf.`-prefixed files present, skills/packs updated to latest scaffold versions, CI-equivalent checks pass — while weaker variants verify only with generic gates (peer review + CI green). Because `uf init` re-runs overwrite tool-owned files deterministically (openspec archive 2026-03-26-uf-init-command, "re-scaffold updates command" scenario), triage of these issues should push verification toward the file-level checklist pattern and should check whether cited known scaffold defect classes (org-specific content leakage, pre-rename command references, schema installed without consumer config alignment) have executable checks rather than conceptual test sketches in comments. Generic CI-green verification confirms the process ran, not that the scaffold landed correctly.

## opencode-v2-migration-20261102T003016-jay-flowers

Runtime-gated dual-emission scaffolds — tools that emit different asset shapes (v1-shaped vs v2-native) based on the detected runtime version — must carry drift tests for every emitted shape, not just the canonical one. A scaffold that emits two shapes but drift-tests only one silently diverges on the untested shape, and the divergence surfaces only on machines running the uncovered runtime. Replicator's agent-kit dual-emission under the OpenCode v2 migration (unbound-force issue #804) mandates drift tests for both shapes; the same requirement should travel with every dual-emission scaffold adopted during the migration.

## scaffold-20261030T212234-jay-flowers

Scaffold AGENTS.md append functions in unbound-force/unbound-force (ensureAGENTSmdPackSection, ensureAGENTSmdSiblingSection in internal/scaffold/scaffold.go) detect idempotency via strings.Contains on a "## Section" heading marker. Any pre-existing same-named user section suppresses the append while reporting "already configured" — concrete case: the dewey sibling repo's AGENTS.md ships a "## Sibling Repositories" org-repos table, so uf init there would skip the UF permission-safety guidance append. When adding new scaffold-appended AGENTS.md sections, probe for a UF-specific content phrase inside the section (e.g., "acquire_sibling_evidence") or emit a distinct action string for heading-present-but-content-differs so operators can distinguish suppression from prior deployment.

## scaffold-20261030T212236-jay-flowers

In unbound-force/unbound-force, only uf.* commands under .opencode/commands/ are embedded scaffold assets (internal/scaffold/assets/opencode/commands/, 13 files) bound to byte-identical mirrors enforced by TestEmbeddedAssets_MatchSource plus the reverse drift detection over expectedAssetPaths. The speckit.*, opsx-*, and other non-uf commands are repo-local with no mirror obligation. When reviewing .opencode/commands/ changes in this repo, glob internal/scaffold/assets/opencode/ first — only files present in the embedded tree require a synchronized mirror edit; flagging drift on non-embedded commands is a false positive.

## scaffold-20261031T024139-jay-flowers

Scaffold heading-marker idempotency false-suppression correlates with the target population rather than being an edge case: repos that already document their sibling repositories in AGENTS.md under a "## Sibling Repositories" heading (dewey ships an org-repos table under exactly that heading) are precisely the repos most likely to declare .uf/sibling-repos.yaml, so ensureAGENTSmdSiblingSection's heading-only strings.Contains probe skips the UF permission-safety guidance on the highest-affinity targets while reporting "already configured". General rule: when an append function's activation gate and its idempotency marker both key off the same concept (siblings here), heading collision is structural, not incidental — probe for tool-specific content inside the section (e.g., "acquire_sibling_evidence") or emit a distinct heading-present-content-differs action string so suppression is distinguishable from prior deployment.

## scaffold-20261031T135825-jay-flowers

When a runtime tool's remediation message directs users to edit a scaffolded file, the scaffold's ownership classification MUST treat that file as user/project-owned — otherwise the next plain `uf init` re-run silently reverts the remediation-directed edit (tool-owned = overwrite-on-diff). unbound-force issue #884: the review-dispatch plugin's fail-closed remediation told users to add entries to `.uf/reviewer-capabilities.yaml` while `isToolOwned` classified the file tool-owned, making custom Divisor reviewer registrations half-persistent. Cross-check every runtime-directed edit surface against the scaffold ownership table before shipping a remediation message; the matrix file already models the correct pattern ('project-owned extension point' comment).

## scaffold-20261102T015030-jay-flowers

extractManagedRegion in internal/scaffold/scaffold.go (init-override-stubs-gitignore-sync, design D7): the returned byte range MUST include the terminator line's line break. Reason: managed-block constants end with a trailing newline (gitignoreBlock's raw string has its closing backtick on its own line), and SC-FR-013/SC-FR-014 require the extracted region to equal the block constant byte-for-byte. If end excludes the terminator's newline, a perfectly current file compares as differing, every run reports upgraded, and each in-place rewrite (content[:start] + canonical + content[end:]) re-appends the original newline that was excluded from the replaced region — unbounded newline growth across runs. Rule of thumb: when a managed-region helper backs byte-identical dispositions and in-place rewrites, the region must span exactly the bytes the canonical constant would occupy, including its trailing line break; clamp end to len(content) when the terminator is the final line with no break. Delimiter comparison is line equality with trailing-\r normalization (CRLF tolerance) so a CRLF marker line still matches and never falls back to the append path (duplicate-block prevention); on CRLF files the region keeps \r\n breaks, differs from the LF canonical, and converges to unchanged after one upgrade.

## scaffold-20261102T023732-jay-flowers

Closing sentinels for managed blocks in gitignore-syntax files (.gitignore, .git/info/exclude) MUST be comment lines (leading '#'). Two independent reasons from init-override-stubs-gitignore-sync task 1.3 (stealthExcludeEndMarker, design D8 / spec review advisory A2): (1) a non-comment line in such files is a live pattern — git would match paths against the sentinel text itself; (2) line-based parsers like stealthExcludedPaths count every non-comment line, so a non-comment sentinel corrupts the extra-path accounting. General rule for managed-region writers built on extractManagedRegion(content, marker, terminator): the terminator constant doubles as both a parser delimiter and file content, so it must be chosen to be inert in the host file format (comment in gitignore syntax, tag in markup, etc.). Extras appended by companion writers (appendNewUntrackedToExclude) go at end of file after the sentinel, outside the region, so in-place upgrades splice content[:start]+canonical+content[end:] without touching them; rollback that restores pre-write bytes wholesale is structurally unaffected by region shape.

## scaffold-20261102T055928-jay-flowers

subToolResult failure literals in unbound-force's scaffold engine split the err-field convention: writeExcludeFile (internal/scaffold/scaffold_stealth.go:287) populates subToolResult.err on write failure, while writeGitignore, ensureOverrideStub, and ensureOpencodeGitignore (internal/scaffold/scaffold.go, init-override-stubs-gitignore-sync) report only action "failed" + detail, leaving err nil. Consumers branch on the field — Run()'s stealth arm treats any sr.err as fatal ("stealth init sub-tool %q failed", scaffold.go:445-454) and printSummary renders an Error line from it (:2665) — so failures from the err-less writers are strictly less observable downstream even though their detail strings carry the same information for humans. Rule: when extending a result-struct family with failure returns, fix the err-field convention for the whole family once (or extract a shared failure-result constructor) rather than inheriting each site's pre-existing shape; an err-less failure literal looks locally fine and silently narrows downstream handling. Surfaced reviewing init-override-stubs-gitignore-sync (2026-11-02).

## scaffold-20261102T133007-jay-flowers

Seeding comment-only YAML stubs from the Go scaffold into per-developer config files consumed by TypeScript loaders is safe only because both loaders treat YAML null as a valid no-op: .opencode/lib/model-matrix.ts parseModelMatrix (null/undefined document resolves to the canonical no-op matrix) and .opencode/plugins/review-dispatch/index.ts parseReviewMatrixOverride (null/undefined override returns early — "empty override is valid"). When a seeder in one language writes config consumed by a loader in another, the no-op safety property lives in the loader, not the seeder — verify the loader's null/empty handling in production code before relying on comment-only seeding. The contract is closed from both sides by pinning the stub content byte-exact in seeder tests (any stub edit forces a test update) plus the loaders' independent null guards.

## scaffold-20261102T133010-jay-flowers

When adding an early-exit mode to a scaffold engine's Run(), design the mode's failure accounting together with its dispositions, diffing against the incumbent soft-failure precedent already in the same function. Case (init-override-stubs-gitignore-sync review, 2026-11-02): the new OverridesOnly early return prints its sub-tool dispositions via printSummary but unconditionally returns an empty Result and nil error, while the same Run() carries the D12 precedent — pluginResult sets Status "partial" and increments FailedSubTools for a failed activation while deliberately keeping the CLI exit code zero. The new mode's I/O failures (action "failed", err nil, detail rendered only on the summary line) therefore leave Status empty, FailedSubTools 0, and exit code 0 — machine-invisible to CI and scripting even though a human reading the summary sees them. Review technique: for every new Run() branch or early exit, enumerate how each disposition it can produce maps onto the Result fields (Status, FailedSubTools) and the error return, and require either coverage or an explicit documented decision — mirroring how D12 documented plugin activation's soft-failure contract. The companion wiring rule: when a safety ordering is expressed as call sequence ("seed X after Y"), check whether the code gates on Y's disposition; sequence alone does not enforce the chain.

## scaffold-assets-20261031T025135-jay-flowers

Verifying cmd/unbound-force/main_test.go embedded-asset arithmetic for scaffold-sync PRs: total embedded assets = len(expectedAssetPaths) + len(nonDeployedAssetPaths) from internal/scaffold/scaffold_test.go (base of PR #882: 77 + 1 = 78; head: 79 after adding one lib asset). The 4 activation-gated assets are exactly the four plugin index.ts files (isActivationGatedAsset, internal/scaffold/scaffold.go:51-52), so the default-deployed count = total − 1 (devcontainer, non-deployed) − 4 (gated) and the asserted range is [deployed, deployed+4]. //go:embed assets (scaffold.go:31, no all: prefix) excludes dot-files, so stray .DS_Store files under internal/scaffold/assets never inflate the count. Counting tip: the glob tool returns 'No files found' for assets/openspec/** patterns even when the files exist — read the directories directly or count expectedAssetPaths entries instead. PR #882's 76→79 count correction was verified this way as a repair, not a defect: the old '76 total' comment was stale (actual base count 78) and the old range [71-75] was latently under-bounded (would fail with 3+ activation probes); the new range [74-78] is exactly correct.

## scaffold-content-gates-20261102T045330-jay-flowers

Scaffold content-gate tests in internal/scaffold/scaffold_test.go (TestQuestionToolPresentationContractGates, TestConsolidateDispatchFinalizationContractGates) read only the embedded mirror assets via assetContent("opencode/commands/<name>") — not the live .opencode/commands/ files. Canonical-source coverage comes transitively: TestEmbeddedAssets_MatchSource walks the full internal/scaffold/assets/ tree and enforces byte-identity against the repo-root canonical files, so embedded-asset pins cover both copies. The dual-read pattern (live canonical + embedded mirror) lives in command_contract_test.go's assertCommandCopies. When a design doc or task describes a new content gate, name the actual read path (embedded mirror + drift-test transitivity vs. assertCommandCopies dual read) — describing an embedded-only gate as reading canonical sources creates record-versus-code drift even though the enforced contract is identical.

## scaffold-customization-20261102T024333-jay-flowers

Customizations layered onto upstream-generated files via text-anchor injection break silently on upstream version upgrades: the anchors match the old stock text, so post-init injections no-op with no error signal. Seen in unbound-force issue #713 (openspec 1.2.0 -> 1.14.1): /uf.init injection anchors matched 1.2.0-era stock text and would silently fail against 1.14.1 output. Mitigations: pin scaffold expected-file checks to a stable core set (warning, not failure, for missing expanded-set files such as legacy-migrated profiles lacking the update workflow); treat regeneration that clobbers customizations as expected and re-apply via an explicit KEEP/DROP reconciliation table; longer term, decouple customizations from stock file internals with wrapper files/skills so upstream regeneration cannot break injections.

## scaffold-delegation-20261025T183457-jay-flowers

Scaffold sentinel-collision pattern (found in unbound-force fix-init-speckit-sentinel): when a scaffold engine's embedded-asset walk runs before sub-tool delegation, any asset whose mapped target path equals or falls under a sub-tool's sentinel path silently creates that sentinel and suppresses the tool's init. The bare `.specify` sentinel was satisfied by the scaffolded starter constitution, so every fresh non-force `uf init` skipped `specify init` with no visible indication — and CI stayed green because unit tests called initSubTools() directly, bypassing Run()'s scaffolding phase that creates the collision. Durable fixes: (1) point sentinels at paths only the real tool creates (`.specify/scripts`, `openspec/config.yaml`), never bare directories the scaffold itself may create; (2) hoist the tool table to package level and guard it with a test that walks the embedded FS through the production mapping and asserts no asset lands under any sentinel; (3) make the sentinel skip a visible result instead of a silent nil return, so regressions surface in output even when tests miss them.

## scaffold-deployment-20261101T215856-jay-flowers

When a convention pack authored as repo-local governance content is later promoted to a scaffolded asset deployed by `uf init`, the deploying change must reconcile the pack's own recorded design statements, not just the deployment mechanics. The meta-prompt pack (#888) shipped with two repo-local design notes — "not a scaffold asset" in its header and "ships no `-custom.md` companion" in its Custom Rules section — that directly contradict slice-2 issue #889's acceptance criterion requiring a `meta-prompt-custom.md` deployment template. The repo-local rationale (customize by revising the canonical pack through a governance change) does not transfer to hero repos: they cannot run governance changes on the meta repo's pack, and re-init refreshes tool-owned canonical packs, so deployed repos need the user-owned `-custom.md` extension point that every other always-deployed language-agnostic pack (default, content, ci, review-voice) carries. Generalizing: triage or review of scaffold-deployment issues should check both sides — the deployment surface (alwaysDeployedPacks, embedded asset tree under internal/scaffold/assets/, isToolOwned classification) AND the canonical asset's own text — for contradictions with the acceptance criteria, and the deploying change must update the asset's recorded decision in the same increment. Related staleness trap: issues citing scaffold.go line ranges may point at isDivisorAsset (~730-758, a DivisorOnly-mode filter) rather than isToolOwned (~640, the deployment ownership list); in the model-matrix case slice 1 had already registered `uf/model-matrix.yaml` as tool-owned (line 685, citing SC-FR-007 design D10) and `uf/schemas/` is blanket tool-owned via prefix (line 644), so the genuine remaining gaps were only the alwaysDeployedPacks entries and the missing embedded meta-prompt pack files.

## scaffold-deployment-20261101T215901-jay-flowers

Unbound Force repo-local governance packs (determinism.md, meta-prompt.md) carry header comments declaring "not a scaffold asset", and meta-prompt.md explicitly states it "ships no -custom.md companion" (project-specific rules are incorporated by revising the pack through a governance change, not a sidecar custom-rules file). Deploying such a pack to hero repos via uf init — as issue #889 requests for meta-prompt with a meta-prompt-custom.md initial-deployment template — is a posture change from repo-local governance to a scaffolded, tool-owned pack with a user-owned custom companion (the established *-custom.md pattern: seeded once, never refreshed, exempt from drift tests). The self-describing header travels with the deployed copy, so the deploying change must revise the pack's header comment in the same increment, or every hero repo's deployed pack contradicts the custom template sitting beside it. When triaging or reviewing governance-pack deployment issues, flag the header revision as in-scope mechanical work rather than a blocker; determinism.md is the likely next candidate for the same trap.

## scaffold-drift-20261102T013541-jay-flowers

Unbound Force's 2026-11 gitignore drift arose because scaffold-managed string blocks evolve without a drift test pinning them to the repository file: internal/scaffold/scaffold.go's gitignoreBlock (lines 1399-1421) was missing six entries (.uf/config.yaml, .uf/dewey/config.yaml, .uf/sibling-clones/, .uf/sibling-cache/, .uf/feedback/, .uf/progress/) that the repo's own .gitignore carried. Two-part prevention, embodied in the init-override-stubs-gitignore-sync change: (1) extract the managed block into a shared Go constant consumed by BOTH the generator and a drift test that asserts every managed line exists in the repo's live file (the TestRun_GitignoreBlockTracksRepositoryFile pattern, task 5.2); (2) never let a drift test re-declare the expected string — a test with its own copy of the block can pass while generated output is stale. When reviewing scaffold changes, check whether new managed lines ship with absence-checks in the shared-constant drift test in the same change.

## scaffold-drift-20261102T042225-jay-flowers

When a sibling Go repo migrates its module path for a major version (e.g., unbound-force/gaze → github.com/unbound-force/gaze/v2, gaze#289), every `go install` command embedded in scaffold-owning repos goes stale silently: `go install <unsuffixed-path>@latest` can never resolve the new major version and keeps resolving the last v1 tag (v1.9.0). The fix must land in the scaffold owner's source templates — both the canonical `.opencode/` files AND their byte-parity embedded mirrors under `internal/scaffold/assets/` (drift-detection tests enforce the pair) — not in downstream patched copies that re-scaffolding overwrites. Verified in unbound-force/unbound-force#633: `.opencode/agents/cobalt-crush-dev.md:110` and `.opencode/commands/uf.review-council.md:604` plus their `internal/scaffold/assets/opencode/` mirrors still carried the unsuffixed command after gaze PR #290 migrated the module and updated gaze's own copies; gaze PR #296's known-issues note explicitly deferred the UF-scaffolded files to the UF issue.

## scaffold-drift-20261102T042231-jay-flowers

When a sibling repo migrates its Go module identity to a major-version suffix (github.com/unbound-force/gaze → github.com/unbound-force/gaze/v2), unsuffixed `go install` commands in UF-owned scaffolded templates do not fail: `@latest` silently resolves to the last pre-migration tag (v1.9.0), so users receive a stale binary with no error signal. Verified while triaging unbound-force/unbound-force#633: the stale path appears not only in the two named `.opencode/` files but also in their byte-identical embedded mirrors under `internal/scaffold/assets/opencode/` (drift-detection pairs — each mirror must be updated in the same change as its canonical `.opencode/` copy or asset-parity tests fail), in `.opencode/agents/gaze-reporter.md` (Gaze-init-scaffolded content with no UF mirror — fix belongs in the Gaze repo), and in executable paths (the Makefile ensure-gaze target; internal/setup/setup.go's installViaGo fallback, which is release-gated: the /v2 path cannot be switched until a corrected stable /v2 tag is published). Module-path migration sweeps should grep the whole repo for the old path and fix each occurrence according to its ownership model.

## scaffold-drift-20261102T042242-jay-flowers

Cross-repo Go module-path migrations break scaffolded install guidance silently: after a sibling repo migrates its module identity to a major-version suffix (github.com/unbound-force/gaze → github.com/unbound-force/gaze/v2), scaffolded text still recommending the unsuffixed path does not error — `go install <unsuffixed>/cmd/...@latest` resolves to the last v1 tag, installing an outdated major version with no failure signal. Fix at the scaffold owner's source templates together with their embedded mirrors (UF: .opencode/ canonical copies paired byte-identically with internal/scaffold/assets/opencode/ mirrors, parity enforced by drift-detection tests); sibling-owned scaffolded copies (e.g., .opencode/agents/gaze-reporter.md, deployed by `gaze init`) refresh via the sibling's smart-sync rather than local edits. Corrected guidance should mirror the sibling's own README install section — primary package manager, /v2 `go install` only after a verified corrected stable release, prereleases by explicit tag only, release binaries as fallback. Upstream PR "Known issues" sections reliably record these cross-repo fix deferrals (gaze PR #296 → unbound-force/unbound-force#633).

## scaffold-drift-20261102T042248-jay-flowers

When a sibling repository migrates its Go module to a major-version suffix path (github.com/unbound-force/gaze → github.com/unbound-force/gaze/v2), every unsuffixed `go install` reference in the UF meta repo silently goes stale: unsuffixed `@latest` freezes at the last v1 tag, so users following the guidance install the outdated major version. The stale path typically appears in more surfaces than a report names — canonical `.opencode/` templates, their byte-parity mirrors under `internal/scaffold/assets/opencode/` (drift-detection tests fail if only one side of a pair is fixed), UF-internal install paths (Makefile `ensure-gaze` target, `internal/setup/setup.go` go-install fallback), and sibling-owned copies refreshed only by that sibling's init command. Triage and fix sweeps for module-path migrations should grep the module path repo-wide (both the unsuffixed and suffixed forms) rather than trust the named-file list in the report.

## scaffold-drift-20261102T200853-jay-flowers

New scaffold template pairs (canonical repo-root file + internal/scaffold/assets mirror) must be added to task42CanonicalAssets in internal/scaffold/scaffold_test.go, enforced by TestSCFR001_CanonicalAssetSurfaceMatchesMirrors via bytes.Equal — the uf/model-matrix.yaml precedent. expectedAssetPaths only pins deployment existence, and a rerun-preservation test's substring check does not enforce a byte-identity MUST. The preflight-project-checks change created the uf/preflight.yaml pair without the drift entry, leaving its spec MUST unenforced (found 2026-11). Caveat: when the meta repo customizes its own deployed copy (e.g., declares real checks in .uf/preflight.yaml), byte-parity goes stale by design and the spec MUST must be re-scoped at that point.

## scaffold-drift-20261104T154537-jay-flowers

unbound-force schema copies form a three-location graph — schemas/<type>/ registry ↔ .uf/schemas/<type>/ ↔ internal/scaffold/assets/uf/schemas/ — but only a subset of the registry ships under .uf/schemas/: the 8 uf/schemas/* entries enumerated in task42CanonicalAssets (lesson-proposal, model-matrix, review-dispatch, review-matrix v2+v3, review-verdict v2.0.0, reviewer-capabilities, sibling-repos). quality-report, hero-manifest, feedback-triage, envelope, issue-triage, review-verdict v1.0.0, and schemas/samples/*.json are registry-only. Drift guards over this graph must pin the known shipped set (derive it from task42CanonicalAssets) rather than require every registry file to have a .uf copy — a symmetric no-skip rule fails the suite. General principle: a verification guard that skips on os.IsNotExist is fail-open; absence checks belong on an enumerated known set, not a compared>0 count (found assessing PR 949 feedback on TestSchemaRegistryMatchesUFCopies).

## scaffold-file-ownership-20261102T040938-jay-flowers

Skip/disposition output in the uf scaffold engine must be protection-class-aware. The engine has three effective file classes — tool-owned (auto-update on content diff), user-owned (skip; --force overwrites), and never-overwrite (skip; --force does NOT overwrite) — but the skip summary emits one generic "(use --force to overwrite)" hint for both skip classes. Because isNeverOverwrite (currently only .specify/memory/constitution.md, evaluated before the opts.Force branch in internal/scaffold/scaffold.go) makes that hint false for the protected class, users following it hit a dead end (unbound-force issue #585). Maintainer direction on record: the protection is by design; fix the message (Option B — distinguish "temporarily skipped, use --force" from "protected governance file, not overwritten"). Implementer corollary: the completed-but-unarchived openspec/changes/fix-constitution-scaffold delta (fixes #213) still carries an FR-003 "Force mode overwrites constitution" scenario that predates the isNeverOverwrite guard and contradicts both the implemented behavior and the maintainer's Option B choice — reconcile that delta when fixing the message, or the spec of record will codify force-overwrite semantics the maintainer explicitly declined. Related but distinct from the #649 user-owned-class finding (review-matrix.yaml): same generic-hint mechanism, different protection class.

## scaffold-governance-20261102T040930-jay-flowers

In the uf scaffold engine (internal/scaffold/scaffold.go), the file-ownership model hides a force-path exception behind a shared skip message: isNeverOverwrite (currently only specify/memory/constitution.md) is checked before the opts.Force branch, so --force overwrites every asset EXCEPT the constitution — yet the summary prints one "skipped: N (use --force to overwrite)" line for all skip dispositions (scaffold.go printSummary) and the flag help says "Overwrite all existing files" (cmd/unbound-force/main.go). The never-overwrite guard is a governance-integrity control: the constitution is each repo's highest-authority artifact (hero repos carry customized MUST rules with parent_constitution references), and removing the guard would let a routine `uf init --force` silently revert customized governance to the starter template outside the PR+review amendment process — a gate-tampering vector. Routing rule for complaints about this messaging: fix the skip reason and --force help text to name the protection (maintainer-selected Option B on issue #585), never remove isNeverOverwrite. Complements learning scaffold-ownership-20261102T035446-jay-flowers, which covers the user-owned class (issue #649).

## scaffold-mirror-20261102T170222-jay-flowers

In unified diffs, the `index <old-blob>..<new-blob>` header line gives cheap cryptographic proof that two mirrored files are byte-identical: when a canonical asset and its scaffold mirror (e.g. .opencode/plugins/review-dispatch/index.ts and internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts) show identical blob hashes in their respective diff headers, both files were byte-identical before and after the change — mirror sync can be confirmed during review without running the drift gate or diffing the files separately. Verified in the split-host-resolution-failure-classes review where both files carried `index 2a73b366..2b78ac4b`.

## scaffold-mirror-verification-20261103T210014-jay-flowers

In repos with scaffold-mirror architecture (canonical file under .opencode/ plus a byte-identical copy under internal/scaffold/assets/), review-time mirror-sync verification needs no file reads: a unified diff carries an `index <old>..<new>` blob-hash pair per file, and git blob hashes are content hashes — identical old/new pairs across the canonical and mirrored paths prove both copies were byte-identical before and after the change, cryptographically. Mismatched pairs, or a mirror absent from the changed-file set, are the failure signals to flag.

## scaffold-mirrors-20261025T145313-jay-flowers

When a diff touches both a canonical scaffolded file and its byte-identical mirror (the TC-007 drift contract, e.g. .opencode/commands/uf.unleash.md and internal/scaffold/assets/opencode/commands/uf.unleash.md), mirror byte-identity is verifiable directly from the diff metadata without running the drift tests: the `index <old>..<new>` line on each file's hunk carries git blob content hashes, and since blob hashes are content-addressed (path-independent), identical hash pairs across the two files prove both base and head contents are byte-identical. Observed on PR 815's fix-loop diff: both uf.unleash.md copies showed `index b17d3c6..85f5794 100644`. Use this as a zero-cost review-time verification of the mirror-sync task (e.g. tasks.md 1.4) when the test suite is not executed in the review environment, and as a cross-check that the CHANGELOG's mirror claims ("Scaffold pins cover the loop in both the command and its mirrored scaffold asset") rest on an actually-synced pair — complementing, not replacing, the CI drift suite.

## scaffold-mirrors-20261028T165923-jay-flowers

In unbound-force, review-matrix schema and plugin assets are mirrored across up to three locations: the root canonical registry (schemas/review-matrix/), the .uf/ scaffolded copy, and the embedded scaffold asset (internal/scaffold/assets/uf/). Only a subset of this copy graph is test-enforced — task42CanonicalAssets maps embedded<->.uf schema identity and the review-dispatch plugin<->index.ts, while root-registry<->.uf identity is convention-only. New .opencode/lib/ modules imported by drift-enforced plugin assets also fall outside the fixed asset-surface enumeration unless explicitly added. Consequence: spec changes touching mirrored assets must enumerate every copy (plus samples, READMEs, and new lib modules) in their Impact section and tasks; an omitted sync target fails silently — an adopting repo can receive a drift-enforced plugin asset importing a lib module it never got. Precedent: optional-profile-models task 5.2 explicitly updated scaffold assets when creating schema v3.

## scaffold-mirrors-20261030T212223-jay-flowers

In the unbound-force repo, scaffold mirror sync for changed `.opencode/` assets can be verified directly from the diff without reading files: canonical and mirror paths must stay byte-identical, and git's content-addressed blob hashes make the `index <old>..<new>` lines on each side of a mirrored pair a zero-read proof — matching hash pairs prove both the before and after states are byte-identical. Files without a mirror need no sync: `internal/scaffold/assets/opencode/` mirrors only `uf.*` commands plus `lib/`, `plugins/`, and `uf/packs/`; `speckit.*` and `opsx-*` commands are deployed by their own frameworks (specify/openspec CLIs), not by `uf init`. Combine the diff hash check with the scaffold drift test suite for full coverage.

## scaffold-mirrors-20261031T133108-jay-flowers

Diff-based mirror-sync verification: when a git diff touches a canonical file and its scaffold mirror (e.g. .opencode/commands/uf.review-pr.md and internal/scaffold/assets/opencode/commands/uf.review-pr.md), identical `index <old>..<new>` blob-hash lines on both entries prove byte-identical content at base and head — mirror sync confirmed directly from the diff, no drift-test run needed. Git blob hashes are content-addressed, so equal hashes mean equal bytes (up to abbreviation-collision improbability; the drift tests remain the CI-authoritative gate). In PR #883 (opsx/forward-aggregate-correlation-id) all five command mirror pairs plus the plugin mirror (plugins/review-dispatch/index.ts, index 5ff98ede..9d1afb37 on both sides) carried identical index lines, closing the mirror question in seconds. Fall back to running the drift tests when a pair's index lines differ or a mirror is absent from the diff.

## scaffold-mirrors-20261101T134630-jay-flowers

Complete scaffold-registration checklist for new shared .opencode/lib modules (demonstrated by the model-matrix-delegation change, PR #894): when a new lib module is consumed by a scaffolded plugin, the full registration surface is eight pieces — (1) isToolOwned entry in internal/scaffold/scaffold.go, (2) stageReviewPluginSources entry in internal/scaffold/plugin_activation.go, (3) expectedAssetPaths + task42CanonicalAssets entries in internal/scaffold/scaffold_test.go, (4) the file-count range arithmetic in cmd/unbound-force/main_test.go (base = total embedded − non-deployed − activation-gated), (5) knownNonEmbeddedFiles entries for deliberately repo-local companions (e.g. hidden classifier agent, governance packs) with the deferral/precedent documented in the entry comment, (6) isDivisorAsset exclusion tests when the asset is not part of review dispatch, (7) the gitignore managed block for per-developer override files, and (8) schema-registry triple copy (root schemas/, .uf/schemas/, scaffold assets) kept in sync by a cross-validation harness with pinned per-fixture verdicts. The scaffold_test.go registries fail closed, so a missed piece surfaces as a test failure rather than silent drift — but knowing the checklist up front avoids a discovery-by-failure cycle. This extends the earlier scaffold-mirrors learning (new lib modules fall outside the fixed asset-surface enumeration unless explicitly added) with the complete registration surface including the non-embedded-companion and Divisor-exclusion dimensions.

## scaffold-ownership-20261031T145547-jay-flowers

Resolving scaffold-vs-runtime ownership contradictions (unbound-force #884, opsx/reviewer-capabilities-init-survival): when a spec calls a manifest "closed" (Spec 005 FR-023: "the closed reviewer-capabilities manifest MUST be the only reviewer eligibility source"), "closed" describes the eligibility funnel — only manifest-listed agents dispatch — not immutability of the file by projects; FR-023's own clause "unknown agents MUST require an explicit valid review entry" anticipates project-added entries. The durable fix symmetrizes ownership across the whole registration surface (agent .md user-owned, uf/review-matrix.yaml project-owned, uf/reviewer-capabilities.yaml flipped tool-owned to project-owned with a comment mirroring the paired matrix branch), keeps the isToolOwned branch explicit rather than relying on the default fallthrough, flips the ownership test-table entry, and pins the contract with a re-run regression test asserting the Skipped disposition and byte-identical on-disk content. A disposition-level test (deployed bytes differ from embedded, plain re-run, assert Skipped) covers both the local-edit-survives and stale-canonical-does-not-auto-flow scenarios, because both exercise the same skip path. Drift-detection tests keep this repository's deployed .uf/ copy byte-identical to the embedded asset even after the reclassification, so canonical-list staleness in generated repos fails closed at dispatch with the precise remediation message rather than silently losing registrations.

## scaffold-ownership-20261031T183142-jay-flowers

Reclassifying a scaffolded file's ownership and naming the new category in user-facing docs requires aligning every pinning surface with the new taxonomy in the same change, not just the code branch. Beyond isToolOwned and the regression test, the surfaces that get left behind are: (1) the TestIsToolOwned table comment — a newly written "User-owned" label on a project-owned file misleads once the docs define user-owned as a different category (personal templates vs. project-committed config); (2) the docs' category-examples cell — it must enumerate all code-classified members, and uf/sibling-repos.yaml (the third project-owned file behind review-matrix and reviewer-capabilities) is easy to omit when the spec scopes docs to a file pair; (3) the website mirror of the ownership model — unbound-force/website developer.md documents a two-category model and needs its constitutionally-required sync issue filed before PR merge. Verified in opsx/reviewer-capabilities-init-survival (#884): code, regression test, repo docs, and CHANGELOG were aligned, but the test-table comment label, the sibling-repos category membership in docs, and the website's two-category model were left behind.

## scaffold-ownership-20261031T183146-jay-flowers

A scaffold ownership flip (isToolOwned true→false) cannot change the fresh-directory deploy count: first deploy creates every embedded asset regardless of ownership, and ownership only affects re-run disposition (Skipped vs Updated). So when a diff that flips an ownership classification also changes a files-processed count expectation (unbound-force opsx/reviewer-capabilities-init-survival: embedded assets 76→78, TestRunInit_FreshDir range [71-75]→[73-77]), the count delta always originates outside the flip — typically a stale base expectation that the range's environment tolerance masked until a probe-complete CI-parity run (base 73 + 4 activation probes = 77) exceeds the old ceiling. Implementers should record the re-derivation's justification (what the prior count predated, why the range moved) in the CHANGELOG entry or the change's design notes, and reviewers should ask for that justification, so the correction stays traceable instead of reading as unexplained scope inside the ownership change.

## scaffold-ownership-20261101T215427-jay-flowers

Scaffold file-ownership reclassifications (tool-owned → project-owned) change user-visible re-run dispositions: `uf init` reports `Skipped` instead of `Updated` for a locally modified `.uf/reviewer-capabilities.yaml`, and canonical capability-list updates stop auto-flowing to already-seeded repositories (the same trade-off previously accepted for `.uf/review-matrix.yaml`). Treat disposition changes as upgrade-path behavior requiring release-notes coverage, not just a changelog entry — users read `uf init` dispositions to confirm local customizations (custom `reviewers:` entries) survived a re-run. Pairing the lost auto-flow with a fail-closed dispatch error that names the missing agent and the exact file to edit keeps the trade-off loud and actionable rather than silent.

## scaffold-ownership-20261102T035440-jay-flowers

unbound-force #649 triage (uf/review-matrix.yaml stale-matrix skip): a user-owned scaffold classification is an intentional extension-point decision, but the defect lives in what the skip path omits — it appends to result.Skipped without comparing the canonical embedded asset to the on-disk file, so schema-version skew (v2 flat provider strings vs v3 structured model/advisor/runs/risk_augmentation/limits sections) is never surfaced and downstream review dispatch (review-council, triage-issue, address-feedback) breaks silently. Verified in internal/scaffold/scaffold.go: --force overwrites every non-isNeverOverwrite asset, so the review-matrix branch comment "without --force replacing their policy" states a protection that does not exist — only isNeverOverwrite files (constitution.md) survive --force. Sibling branches added later (uf/model-matrix.yaml, issue #889) carry the corrected phrasing ("--force remains the explicit replace path"), showing comment-accuracy drift accumulates when older branches are not updated alongside newer ones. Rule: a user-owned skip branch for a versioned-schema asset must compare content and warn on divergence (or pair the skip with a fail-closed downstream error naming the file to edit, per the #884 remediation pattern), and any comment describing --force behavior must match the force-mode code path.

## scaffold-ownership-20261102T035442-jay-flowers

Scaffold extension-point classification needs a drift signal when the deployed file carries a versioned schema. A project-owned file (isToolOwned -> false) is skipped on plain re-init with no content comparison, which protects local customizations but silently preserves stale schema versions — unbound-force issue #649: .uf/review-matrix.yaml stayed at v2 in generated projects while the canonical embedded asset moved to v3 (profiles/defaults/advisor/runs/risk_augmentation/limits), silently breaking review dispatch. When classifying a schema-bearing config file as a project-owned extension point, pair the classification with a version-field or canonical-hash drift check that warns on plain re-init, preserving the extension-point semantics (issues #884/#886 precedent) while making schema evolution visible. Companion rule: ownership-decision comments must state --force semantics explicitly — the uf/model-matrix.yaml branch's wording ("--force remains the explicit replace path") is the correct pattern; the review-matrix branch's "without --force replacing their policy" reads as force-protection the code does not provide (only isNeverOverwrite files, i.e. constitution.md, survive --force).

## scaffold-ownership-20261102T035444-jay-flowers

Scaffold ownership comments must state precise --force semantics: "user-owned" means skip-on-plain-rerun, not force-protection — only isNeverOverwrite files survive --force. In unbound-force (issue #649), the uf/review-matrix.yaml ownership comment in isToolOwned claimed --force would not replace the matrix, while the write path overwrites every non-never-overwrite asset under --force; the newer adjacent uf/model-matrix.yaml comment in the same function already stated the correct semantics ("--force remains the explicit replace path"), leaving two adjacent ownership comments contradicting each other. When reusing an ownership branch as a "precedent" for a new comment, verify the borrowed wording against actual overwrite behavior. Additionally, when a deliberate project-owned classification stops canonical updates from flowing to a structurally versioned file (tool-owned v2/v3 review-matrix schemas update while the user-owned matrix does not), pair the trade-off with a drift signal or fail-closed downstream error, as the #884 reviewer-capabilities fix did.

## scaffold-ownership-20261102T035446-jay-flowers

In the uf scaffold engine, isToolOwned=false (user/project-owned) grants NO protection from --force: the force path (internal/scaffold/scaffold.go, opts.Force branch) overwrites every asset except isNeverOverwrite entries, which is currently only the constitution. In-code comments or warning text claiming a file is preserved "without --force replacing" it, or that "--force re-scaffolds tool-owned files only" (both appear in scaffold.go — the uf/review-matrix.yaml branch comment and the stale-command-reference warning), must be verified against isNeverOverwrite, not isToolOwned; the accurate contract lives in docs/configuration.md ("survives plain uf init re-runs, reset to canonical only by --force"). Verified during unbound-force issue #649 triage. Corollary: project-owned classification of a schema-versioned contract file (uf/review-matrix.yaml, consumed by review-dispatch at dispatch time) needs a staleness signal — the user-owned skip path records only a Skipped disposition with a generic "--force to overwrite" hint and performs no canonical-vs-disk comparison, so seeded repositories accumulate stale matrix schema versions (v2 vs v3) with no drift indication until dispatch degrades.

## scaffold-ownership-20261102T035448-jay-flowers

When a scaffolded config file carries a schema `version:` field that consumer code branches on, classifying it user-owned (skip-if-present) creates silent version skew: re-init never updates it, no drift warning fires, and downstream consumers either degrade silently (zod union accepting v2 and v3 in the review-dispatch plugin) or diverge from canonical policy. The unbound-force review-matrix.yaml case (issue #649): a v2 matrix with inline model identities survives every `uf init` re-run while canonical is v3, with the skip disposition giving no staleness signal. The project's own mitigation pattern, established for reviewer-capabilities.yaml (issues #884/#886), pairs user-owned classification with a fail-closed consumer-side error naming the missing entry and the exact file to edit; a versioned structural file without that loud pairing accumulates undetected drift. Rule of thumb: user-owned classification for versioned structural config requires either drift detection at scaffold time (warn when canonical differs) or a loud consumer-side failure on version mismatch — never silent union acceptance.

## scaffold-ownership-20261102T040932-jay-flowers

When a scaffold engine with skip-if-present semantics adds a new never-overwrite file-protection class, every output message and flag help text that assumes --force is the universal overwrite path becomes actively false for that class. In unbound-force, the shield-constitution-from-force change (#495) added the isNeverOverwrite guard for .specify/memory/constitution.md but routed its skips into the existing undifferentiated Result.Skipped bucket, which printSummary renders with a single generic "(use --force to overwrite)" hint — so the tool advises an action that cannot succeed, and the --force help text ("Overwrite all existing files") overstates the flag. The Result model conflates three distinct skip reasons (never-overwrite protected, tool-owned with identical content, user-owned) behind one bucket and one hint. Pattern: introducing a protection class requires a concurrent audit of the skip-reason taxonomy, the summary message templates, and the flag help text; a spec scenario mandating placement in Result.Skipped (SC-001 of shield-constitution-from-force) constrains the fix to reason-annotation or a parallel bucket rather than removal from Skipped.

## scaffold-ownership-20261102T040935-jay-flowers

unbound-force #585 (`uf init --force` skips `.specify/memory/constitution.md`): maintainer decision 2026-10-01 — the `isNeverOverwrite` protection for the constitution is intentional design, and the accepted remedy is the issue's Option B: keep the protection and reword the skip message so permanently protected governance files are distinguished from force-overwritable user-owned files (e.g., "protected (governance file, not overwritten)") instead of the shared "use --force to overwrite" hint; Options A (remove protection) and C (dedicated reset flag) were declined. The inaccurate "--force overwrites all files" claim ships on multiple surfaces the fix should sweep together: the CLI skip message, the `--force` flag help text ("Overwrite all existing files"), and the docs/architecture ownership-model note ("Use `--force` to overwrite all files regardless of ownership"); the website developer.md File Ownership Model documents only the two-class model (tool-owned/user-owned) and omits the never-overwrite constitution class entirely. Reconciliation caveat for implementers: `openspec/changes/fix-constitution-scaffold/specs/scaffold-constitution` FR-003 specifies the opposite semantics ("Constitution Is User-Owned"; force mode overwrites the constitution — Option A), while shipped code still evaluates `isNeverOverwrite` before the force branch (verified during #649 triage, 2026-11); the maintainer's in-issue comment is the direct decision record for this issue's remedy, and the change artifact must be reconciled (superseded or amended) before the message fix lands so spec and code do not diverge.

## scaffold-ownership-20261102T040940-jay-flowers

Scaffold summary output must distinguish skip-reason classes. A generic "(use --force to overwrite)" hint attached to a never-overwrite-protected file (isNeverOverwrite in internal/scaffold/scaffold.go — currently only .specify/memory/constitution.md, checked before the force branch so --force can never reach it) directs users to a flag that cannot succeed, and the same inaccurate contract propagates to the --force flag help text ("Overwrite all existing files") and the website file-ownership docs. Pattern: emit a separate disposition class for permanently protected files (e.g. "protected: governance file, never overwritten") and align every surface that describes --force with its actual reach (everything except isNeverOverwrite entries). Verified during unbound-force issue #585 triage; the maintainer confirmed the guard is intentional and selected the message-fix option, while an in-flight OpenSpec change (fix-constitution-scaffold, FR-003 "Force mode overwrites constitution") still encodes the opposite semantics and needs reconciliation before the fix lands.

## scaffold-security-20261101T210116-jay-flowers

Flipping a scaffolded config file from tool-owned (overwrite-on-diff) to project-owned (init-survival) is security-safe only when the config's consumer validates fail-closed at load time — the ownership flip removes the tool's auto-heal, so the safety net must move to load-time validation. model-matrix-scaffold-deployment (#889): isToolOwned("uf/model-matrix.yaml") flipped to false so team edits survive plain uf init re-runs (the #884/#886 review-matrix precedent); this is safe because the matrix loader enforces pack existence and schema validity at load time (MM-FR-001) — a preserved-but-corrupt or tampered tracked matrix cannot silently misroute delegations, it blocks loudly with MATRIX_INVALID — and --force remains the documented reset path. When reviewing any ownership flip toward user/team ownership, verify three things: (1) the consumer fails closed on invalid content rather than degrading silently, (2) the file is tracked in git so malicious edits surface in PR review, (3) an explicit reset path (--force) exists and is documented in the ownership table. (Lesson proposal from divisor-adversary, #889 review-council dispatch.)

## scaffold-security-20261101T220851-jay-flowers

When a change embeds and deploys an agent definition to downstream repositories, verify the security-relevant frontmatter travels with the byte-identical mirror: the permission block (edit/bash/webfetch deny), mode, and hidden flags are the deployed access-control contract, and a mirror that diverges silently weakens least privilege in every scaffolded repo. Review technique that needs no file reads: compare the diff's git index blob hashes — a modified canonical agent file's post-image hash in its `index <old>..<new>` line against the new mirror's `index 0000000..<new>` line — and confirm the drift-test table registers the pair so future divergence fails CI. In the model-matrix-scaffold-deployment review (#889) the classifier mirror's deny-all permission set was verified this way (hash match plus task42CanonicalAssets registration); when the canonical agent file is unchanged and absent from the diff (as with model-matrix-classifier.md), the drift-test registration plus green CI is the enforcement evidence, and the reviewer should confirm the registration line explicitly names the pair.

## scaffold-sentinels-20261101T233831-jay-flowers

Gating sub-tool delegation on a bare directory sentinel is fragile when any earlier phase of the same command creates that directory. In `uf init`, the embedded starter-constitution asset walk created `.specify/` before `initSubTools()` ran, so the bare `.specify` sentinel was satisfied on every fresh run and `specify init` never executed — an invisible skip with no summary line. The fix (unbound-force fix-init-speckit-sentinel, issue #827's originating change) probes an install-specific artifact (`.specify/scripts`) instead of the directory, passes `--force` for specify 1.1.0 merge semantics (which preserve user-owned files such as the starter constitution), and renders sentinel skips as visible "already configured" sub-tool summary lines so users and documentation can distinguish "skipped: binary missing" from "skipped: already installed". General rule: sentinels should detect an install-specific artifact, not directory existence, and skips should always be visible in command output.

## scaffold-testing-20261025T183451-jay-flowers

In internal/scaffold, tests that need to enumerate embedded assets should call the existing assetPaths() helper (scaffold.go, doc comment: "Used by tests to verify the asset manifest") rather than inlining fs.WalkDir over the embed.FS. Seven tests in scaffold_test.go and command_contract_test.go already use it; inlining the walk creates a third copy of the enumeration logic (Run()'s walk, assetPaths(), the test) that can silently drift. Also note Run()'s walk applies filters (devcontainer/ assets, activation-gated assets, DivisorOnly packs), so a raw assetPaths() enumeration is a superset of what Run() actually scaffolds — conservative and safe for guard tests, but comments must not claim exact fidelity to Run()'s write set.

## scaffold-testing-20261030T212248-jay-flowers

Go scaffold ensure* sub-tool functions (ensureGitignore, ensureAGENTSmdPackSection, ensureAGENTSmdSiblingSection) carry a reusable nine-test matrix: assert every subToolResult action string exactly (skip-no-target, skip-no-file, already-configured, configured, failed-read, failed-write via injected ReadFile/WriteFile closures), verify appended-content phrase presence plus prefix preservation of existing content, lock idempotency with double-call byte equality, cover the missing-trailing-newline synthesis edge (the section heading must start on its own line, not glue onto the last existing line), and gate Run()-level stealth behavior with a table-driven test over {stealth, normal} using initGitDir + newStealthGitFake — stealth asserts exact-content equality on the tracked file (verifying no sub-tool touched it), normal asserts the section marker appears. The DI asymmetry (os.Stat for the pure existence probe, opts.ReadFile/WriteFile for content I/O) keeps every content path injectable while the existence probe follows the agent-context scan precedent.

## scaffold-testing-20261101T185714-jay-flowers

To sanity-check that an embed-FS guard test in internal/scaffold fails correctly: temporarily move the embedded asset file out of internal/scaffold/assets/ (e.g. mv to a temp dir), run only the guard with go test -race -count=1 -run 'TestName' ./internal/scaffold/ (go test rebuilds the package and re-embeds the changed asset set, so the guard sees the file as missing; -run scoping avoids the cascade of unrelated drift/manifest tests that also fail when an embedded file disappears), then move the file back and verify no residue with git status plus cmp against the canonical source. Used for TestSCFR009_DeploymentCompletenessGuard (model-matrix-scaffold-deployment task 4.4): removing the meta-prompt mirror made the guard fail naming internal/scaffold/assets/opencode/uf/packs/meta-prompt.md, and restoring it returned the suite to green with the mirror byte-identical.

## scaffold-testing-20261101T210118-jay-flowers

Guard-test pattern for embed-FS template references: when a scaffolded template references other embedded assets by name (e.g., a model-matrix template whose `packs:` keys must map to pack files), enforce the reference closure with a dedicated test that parses the embedded template, iterates the referenced names, and fails naming each missing embedded asset path. Two design points make the guard trustworthy: fail loudly when the reference map is empty or absent, so a restructured template cannot pass vacuously; and sort the iterated keys, so failure output is deterministic across map iteration orders. Precedent: TestSCFR009_DeploymentCompletenessGuard (model-matrix-scaffold-deployment, issue #889), which turned the implicit slice-1 assumption that every `packs:` key resolves to an embedded pack into a checked invariant — and would have caught the shipped gap where the starter matrix mapped `meta-prompt` with no embedded pack file, leaving hero-repo matrices unloadable (MATRIX_INVALID). (Lesson proposal from divisor-architect, #889 review-council dispatch.)

## scaffold-testing-20261101T220853-jay-flowers

Scaffold embedded-asset paths in internal/scaffold tests are forward-slash virtual keys into embed.FS, not OS filesystem paths. go.md SC-003's filepath.Join rule governs OS path construction only; applying it to embed.FS lookups breaks them on Windows (filepath.Join emits OS separators, which embed.FS does not recognize). When a review flags raw string concatenation building an embedded-asset path — e.g. TestSCFR009_DeploymentCompletenessGuard's "opencode/uf/packs/" + key + ".md" — verify the path domain before reporting: literal forward-slash concatenation is the conformant idiom, matching the literal path strings used throughout expectedAssetPaths and the embed directives. Generalizing: prior-council advisories listed in a PR body should be independently re-verified rather than carried forward; this one dissolves entirely under path-domain analysis.

## scaffold-testing-20261101T220859-jay-flowers

Embed-FS test seams require slash-separated path construction, not filepath.Join: io/fs paths are always forward-slash and unrooted, so filepath.Join produces OS-specific separators (backslashes on Windows) that fail embed.FS lookups. When a test builds asset paths for an embed.FS reader (e.g. a scaffold assetContent seam), string concatenation with '/' is the correct idiom — production seams like assetContent itself use "assets/" + relPath. Reviewer note: do not flag raw path concatenation against the Go pack's filepath.Join rule (SC-003) without first checking whether the path targets an embed.FS (in-memory, slash-only, concatenation correct) or the real filesystem (filepath.Join correct). Verified during the #900 review-council: TestSCFR009_DeploymentCompletenessGuard's "opencode/uf/packs/" + key + ".md" concatenation matches the production assetContent seam and is Windows-safe precisely because it avoids filepath.Join.

## scaffold-testing-20261102T050001-jay-flowers

Stealth-mode Run() tests that assert a file was NOT deployed must stub LookPath — a real opencode binary found on PATH runs real `opencode debug config` probes during plugin activation (defaulted ExecCmdInDir) and opencode itself writes .opencode/.gitignore into the target, a foreign actor that masquerades as a scaffold deployment and makes the test machine-dependent (discovered in init-override-stubs-gitignore-sync task 5.3, TestRun_OpencodeGitignore_StealthSkipsIt; npm ci only creates node_modules, verified empirically). The inverse trap: stubbing LookPath empty makes activation fail with a non-nil err, and Run()'s stealth arm treats any subResult.err as fatal ("stealth init sub-tool %q failed") — the run aborts and rolls back. The deterministic wiring sits between the two: LookPath finds only node and npm (opencode absent, the CI-machine shape), ExecCmdInDir answers the version probes and npm ci with canned output, so activation lands on its err-free "skipped" disposition and stealth proceeds. Also note runScaffoldWithoutExternalTools preserves a pre-set ExecCmd, so a stealth test can pass the stealthGitFake as ExecCmd and still get the LookPath/ExecCmdInDir guards defaulted. Pre-existing stealth tests wired with a real LookPath (TestRun_OverrideStubs_StealthWritesNeitherFile) pass only accidentally — their asserted paths happen not to collide with what opencode/npm write.

## scaffold-twin-contract-20261102T011852-jay-flowers

Module extraction of a dual-maintained byte-identical file pair (canonical .opencode/plugins/review-dispatch/index.ts ↔ embedded scaffold twin internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts) must keep the drift-detection test (TestEmbeddedAssets_MatchSource, internal/scaffold/scaffold_test.go:96) as the parity gate of record across the new module layout. Two viable strategies exist: lockstep module extraction in both copies, or build-time twin generation with the drift test converted to a staleness/determinism check of the generation output — the choice belongs in an OpenSpec design doc, because the second option re-points a governance gate. Scale compounds the risk: the file grew from 5,992 lines at issue filing (2026-10-19) to 8,634 lines by 2026-11-01, with each change requiring a manual lockstep copy (the cp-command Dual-Copy Sync task pattern) verified only after the fact by CI drift tests. Large hand-synced twins make partial updates likely and lockstep diffs impractical to review, so decomposition is resilience-positive exactly as long as the drift gate survives the restructuring. Related prior learning: scaffold-parity-20261016T151133-jay-flowers (git diff index pairs as zero-cost parity verification).

## spec-review-20261028T165920-jay-flowers

Spec impact inventories in unbound-force must include the internal/scaffold/assets mirror tree: every modified .opencode/plugins/*, .opencode/lib/*, .opencode/commands/*, and .uf/schemas/* file has a byte-identical drift-gated mirror (TestSCFR001_CanonicalAssetSurfaceMatchesMirrors and the embedded-asset tests in internal/scaffold/scaffold_test.go), so tasks naming only the working-tree path fail make check when executed literally. New .opencode/lib/ modules consumed by a mirrored plugin additionally require scaffold asset registration (embedded copy plus the 'Shared lib modules' enumeration and its tests) — an unregistered module breaks fresh uf init deployments in a way drift tests cannot catch, since they compare existing pairs rather than missing new assets. Telltale asymmetry when this is missed: the spec cites the scaffold mirror only for files it explicitly does NOT change ('the canonical .uf/review-matrix.yaml and its scaffold mirror are NOT modified') while omitting mirror handling for every file it does change. Note also that the canonical schemas/review-matrix/ registry is the one surface with NO scaffold mirror (mapping removed per TestMapAssetPath), while .uf/schemas/review-matrix/ is the drift-paired deployed copy that needs an explicit sync-or-record decision. Verified in the derive-per-run-timeout spec review (iteration 2, 2026-10-28): the plugin mirror exists at identical line numbers (index.ts:109/232/834/4039/4748), all five command-file mirrors exist, and the omission spanned proposal.md's Impact section and every implementation phase's tasks.

