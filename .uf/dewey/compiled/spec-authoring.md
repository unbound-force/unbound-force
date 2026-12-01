---
tier: draft
compiled_at: 2026-10-25T16:32:18Z
compiled_by: rits/zai-org/glm-5-3
sources:
  - schema-design-20261009T171028-jay-flowers
  - spec-retroactive-amendment-20261012T145521-jay-flowers
  - spec-codification-20261015T161947-jay-flowers
  - spec-quality-20261016T151130-jay-flowers
  - spec-authoring-20261017T222148-jay-flowers
  - spec-authoring-20261017T234712-jay-flowers
  - spec-authoring-20261017T234720-jay-flowers
  - spec-quality-20261019T022503-jay-flowers
  - spec-authoring-20261019T223559-jay-flowers
  - spec-authoring-20261019T223601-jay-flowers
  - spec-authoring-20261019T223602-jay-flowers
  - spec-quality-20261020T001110-jay-flowers
  - spec-authoring-20261020T001113-jay-flowers
  - spec-authoring-20261020T125026-jay-flowers
  - spec-quality-20261020T125035-jay-flowers
  - spec-authoring-20261020T161831-jay-flowers
  - spec-authoring-20261020T161833-jay-flowers
  - spec-authoring-20261022T180323-jay-flowers
  - spec-authoring-20261022T200531-jay-flowers
  - spec-authoring-20261022T200536-jay-flowers
  - spec-authoring-20261022T205120-jay-flowers
  - spec-authoring-20261023T114007-jay-flowers
  - bug-patterns-20261101T213522-jay-flowers
  - design-documents-20261027T190727-jay-flowers
  - doctor-architecture-20261027T182837-jay-flowers
  - filesystem-write-safety-20261016T191145-jay-flowers
  - input-validation-20261102T052531-jay-flowers
  - input-validation-20261102T052534-jay-flowers
  - issue-triage-20261102T021511-jay-flowers
  - issue-triage-20261102T052132-jay-flowers-2
  - issue-triage-20261102T052140-jay-flowers-2
  - learning-hygiene-20261102T055932-jay-flowers
  - observable-quality-20261027T190744-jay-flowers
  - openspec-20261030T010349-jay-flowers
  - openspec-20261030T194934-jay-flowers
  - openspec-20261031T135828-jay-flowers
  - openspec-integration-20261102T024331-jay-flowers
  - provenance-20261102T052513-jay-flowers
  - schema-evolution-20261102T043559-jay-flowers
  - spec-authoring-20261026T153201-jay-flowers
  - spec-authoring-20261026T212609-jay-flowers
  - spec-authoring-20261026T213454-jay-flowers
  - spec-authoring-20261026T214120-jay-flowers
  - spec-authoring-20261026T214126-jay-flowers
  - spec-authoring-20261026T214959-jay-flowers
  - spec-authoring-20261028T172744-jay-flowers
  - spec-authoring-20261028T172747-jay-flowers
  - spec-authoring-20261028T173424-jay-flowers
  - spec-authoring-20261028T202238-jay-flowers
  - spec-authoring-20261101T011201-jay-flowers
  - spec-authoring-20261101T011203-jay-flowers
  - spec-authoring-20261101T011206-jay-flowers
  - spec-authoring-20261101T210120-jay-flowers
  - spec-authoring-20261101T220857-jay-flowers
  - spec-authoring-20261102T013529-jay-flowers
  - spec-authoring-20261102T013537-jay-flowers
  - spec-authoring-20261102T033335-jay-flowers
  - spec-authoring-20261102T200848-jay-flowers
  - spec-consistency-20261027T182847-jay-flowers
  - spec-conventions-20261028T174455-jay-flowers
  - spec-conventions-20261029T155626-jay-flowers
  - spec-governance-20261101T174942-jay-flowers
  - spec-traceability-20261031T231013-jay-flowers
  - spec-traceability-20261104T145208-jay-flowers
  - spec-traceability-20261104T145210-jay-flowers
  - spec-workflow-20261030T194926-jay-flowers
  - spec-writing-20261025T200953-jay-flowers
  - test-quality-20261027T211149-jay-flowers
  - test-quality-20261101T210124-jay-flowers
topic: spec-authoring
---

# Spec Authoring

## Current State (October 2026)

### Enumeration discipline

One canonical source per enumeration. Token lists restated across requirement prose, scenario regexes, and
task check lists drift token-by-token, and the regex is the acceptance test — a drifted regex silently
under-checks rather than failing loudly (command-prose-pilot: the ban list appeared five times; the scenario
regex dropped "terminate" while the prose kept it). Derive every restatement from one canonical list and
mechanically diff them; count divergence is the aggregate form ("2 defects" vs "3 corrections").

A fix for a flagged validation mismatch must re-derive validation from the requirement's complete clause
set — enumerate every normative clause, map each to a validation command, diff against all existing
validations — since patching the symptom left a sibling phrase ban with no scenario or task check.

Drift runs in both directions: token lists drift between artifacts, and applicability scope drifts between
a standard's generic scenarios and a pilot's conformance subset — record excluded requirements and why
when a pilot scopes down, or later reviewers false-positive against preserved behavior.

Codifying a manual procedure into a spec: diff the codified rule against the recipe it replaces — implicit
conditions drop silently. "Most recent artifact records an approving verdict" lost branch matching and
head-SHA recency; dispatch artifacts live in a flat repo-global directory, so another branch's approving
artifact falsely marks review steps done. Completion evidence MUST pin branch and head-SHA matching.

Input contracts: prefer discriminated unions or mode-conditional optional fields over uniform required
fields in multi-mode aggregate tools. For enum-coupled parameters, enumerate cross-field validation across
every combination of optional parameters, and audit fixed output wording restating an input field's value.

### Inventory verification

Verify inventories against the working tree at authoring time — file:line spans, helper names, call-site
shapes (a cited uf.unleash.md span was the adjacent rendered-shape block; an "executeTool" precedent was
actually invokeTool). Prefer marker-string text anchors over line numbers when pinning command-document
spans; text anchors survived where line-number and helper-name citations drifted.

Before writing a delta that modifies a tool's input contract, grep the command templates for the tool name
and classify every call site by shape — command-path, prompt-only, alternate delegation paths (e.g.
replicator subtask spawn); a one-minute grep falsifies the inventory before it hardens into requirements.
Coverage-gap claims ("currently unpinned") must be verified against the base commit by reading cited test
files in full — landed changes may already deliver the coverage (#765; naming an existing variable while
claiming it does not exist is the telltale). The glob tool fails silently on absolute paths containing
'@' (this workspace's path includes one) — use directory reads there; prefer repo-relative paths.

### Delta-stacking rules

MODIFIED-delta stacking is one-level absorption and archive-order-fragile: application replaces
requirements by name and `openspec validate` passes regardless of ordering, so a delta drafted against an
older baseline absorbs only the immediately-prior delta's text — no archive order produces the full union
(PR #793: three stacked deltas on one requirement; one order silently drops the classification contract).
Enumerate sibling deltas for the same capability and requirement, base replacement text and the
"Previously:" paragraph on the latest accumulated state, absorb the FULL chain, record the archive-order
constraint in design.md Risks, or prefer all-ADDED deltas (append semantics, order-tolerant).

Standing requirements MUST NOT pin mutable artifact values as eternal assertions ("MUST be 1.1.0" is
falsified by the next coordinated bump). Phrase version changes as change-scoped bump directives or
floors, and keep exact-value checks inside the change's own verification scenario.

Sibling amendments: when one change amends a pending sibling, reconcile ALL of the sibling's artifacts —
proposal, design, specs delta, tasks — and verify "recorded in both changes" claims against its actual
content; a prose claim with no reciprocal artifact is a false anchor that archives permanently. After any
fix round that alters a MUST-level rule, grep both changes' artifacts for the old rule's distinguishing
tokens; numbering-scheme canonicalizations must sweep every consumer.

Proposals are living artifacts until archive: when a design decision reverses a mechanism the proposal
names, update every passage describing it (What Changes, Constitution Alignment) in the same commit, or
proposal-first readers inherit a wrong model of the delivered design.

### Marker grammar

One shared grammar for spec.md clarification markers: colon, bare-with-text, and completely bare forms all
extract as questions; pluralized or unterminated marker-like text is ignored by design. Codified in
AGENTS.md. Well-formed marker syntax extracts as a question even in documentation — quoted, fenced, or
prose — so avoid literal marker syntax in prose.

### Conventions

RFC 2119 keywords (MUST/SHOULD/MAY), Given/When/Then scenarios, FR-NNN numbering, line length under 72.
Never retroactively amend ratified specs to match a code change — create a new spec or OpenSpec change
justifying the behavior and leave the originals as point-in-time design records.

Deltas mandating new tool-call steps need failure-mode scenarios, not just happy paths: bounded-retry
guidance for side-effect-free calls, explicit degradation (proceed with authoritative data, mark fields
unavailable, record the gap) for unavailable sources. Prose exclusions are unenforceable when the mandated
detector's grammar cannot distinguish the excluded class (issues and PRs share one number space) — pin the
real behavior, including collision outcomes, with a scenario or test; only a pinned scenario makes the
outcome a contract.

Governance changes spanning repo-local artifacts and scaffold-embedded mirrors must keep scaffolded
sources self-describing: repo-local packs and skills do not ship via uf init, so rule-ID citations dangle
downstream. Reconcile spec/learning contradictions before merge (amend overstated guards — "drift would
surface as a tsc failure" against tsc-silent drift — or add supersession notes). When a fix extracts one
procedure into a tested tool, sweep sibling procedures in the same requirement — partial extraction
leaves the class unenforced.

## History

- Grammar evolution — divergent per-artifact clarification-marker grammars converged into one shared
  superset (colon, bare-with-text, completely bare all extract as questions), codified in AGENTS.md.
- Oct 9-12 — single-artifact findings: union schemas for multi-mode tools; retroactive-amendment ban.
- Oct 15-17 — codification and enumeration failures: implicit conditions dropping (branch/head-SHA
  matching); command-prose-pilot's five-way ban-list drift with the regex silently under-checking; count
  divergence (2 vs 3); the symptomatic fix leaving a sibling clause unvalidated; bidirectional drift.
- Oct 19-20 — inventory drift: file:line and helper-name citations wrong while text anchors survived;
  coverage-gap claims falsified by existing tests (#765); mutable values pinned in standing requirements;
  proposal/design divergence after mid-change reversals; sibling reconciliation and old-rule token sweeps.
- Oct 22-23 — MODIFIED-delta absorption findings: #787 exposed call-site inventory gaps and the repo-local
  vs scaffold-embedded citation boundary; PR #793 verified one-level absorption and archive-order
  fragility, yielding the full-chain, design-Risks, all-ADDED rules.

## bug-patterns-20261101T213522-jay-flowers

gh CLI JSON field expectations baked into spec-time tool contracts drift from installed gh versions and break tools at call time. unbound-force issue #895: uf_finale_ci_poll failed with \"Unknown JSON field: conclusion\" because the finale-token-reduction spec contract defines failedChecks as {name, conclusion, url} and the plugin requests that field from gh pr checks --json, while the installed gh CLI (2.91.0) exposes bucket/state — which the host-side fetch_pr_checks tool parses correctly, leaving two divergent schemas for one external command in the same ecosystem. Same failure class as uf-fix-ci's nonexistent baseRepository field (see learning spec-review-20261029T060640-jay-flowers). Durable practices: verify every requested --json field against the installed gh at spec time; centralize the external-command schema across consumers (one shared field mapping or a version-tolerant parser with a deprecation path) instead of patching consumers in isolation; when the tool's output contract itself must change, thread the correction through spec FRs, command prose, and embedded scaffold mirrors, and fail closed on unrecognized values.

## design-documents-20261027T190727-jay-flowers

When a review round finds that a design doc's rejected-alternatives analysis missed a real existing implementation (e.g., a second strict three-part version parser in the same file), the remediation that closes the DRY finding is amending the design decision with the complete inventory survey — naming every existing vocabulary, the closest candidate, and the precise semantic divergence per reuse candidate — rather than forcing consolidation. In the replicator-version-floor change (round 2), design.md D4 gained a note surveying the previously missed parseExactSemver/parseSemverComponent pair (anchored single-line pattern, leading-zero rejection, uint32 bounds, (uint32, error) shape) against the floor parser's requirements (token-after-keyword extraction from git-describe output, suffix cutting, padded-core acceptance, int components, (int, ok) fail-closed contract). The divergence became documented and intentional, and the round-1 finding closed without behavior change. The general rule: an undocumented duplicate is a DRY violation; a documented, semantically-justified divergence with a factual inventory survey is a design decision.

## doctor-architecture-20261027T182837-jay-flowers

internal/doctor/checks.go accretes per-tool version vocabularies: parseGoVersion/checkGoVersion, parseVersionParts, parseNodeVersion/checkNodeVersion, parsePodmanVersion/checkPodmanVersion, parseDevPodVersion/checkDevPodVersionMin, and the strict three-part parseExactSemver/parseSemverComponent used by review-plugin runtime checks. When a design doc justifies adding (or rejecting reuse of) a version parser for this package, survey ALL of these vocabularies and name the closest existing implementation in the alternatives analysis — not just the most visible one. The replicator-version-floor change (design D4) rejected reuse by characterizing the package's vocabulary as "major.minor-only" via parseVersionParts, missing the strict three-part parser in the same file, and consequently shipped a second strict three-part parser (parseVersionTriple) with undocumented semantic divergence (leading-zero acceptance, int vs uint32).

## filesystem-write-safety-20261016T191145-jay-flowers

When a change introduces multiple tools that all perform filesystem writes (write_unleash_summary, resolve_clarification, mark_task_complete), verify that each tool applies the project's established write-safety pattern consistently: (1) resolveRepoRelative traversal guard before any I/O, (2) lstat-based symlink refusal on both the target file and its parent directory (the persist_unleash_summary dual-check pattern), and (3) restrictive file modes (0o600 file, 0o700 directory). In the unleash-deterministic-tools change, write_unleash_summary applies all three layers, but resolve_clarification and mark_task_complete delegate writes through injected writeText dependencies that bypass the symlink and mode checks — acceptable because they write to spec.md and tasks.md (existing user-owned files in the feature directory, not tool-created artifacts in .uf/), but the distinction should be documented so future tools writing to .uf/ paths follow the full pattern.

## input-validation-20261102T052531-jay-flowers

A validator that exists and passes its own tests provides no runtime protection until it is wired into the consumption path — green unit tests on the validator do not exercise the read path. In unbound-force (issue #561), internal/schemas/validate.go (ValidateArtifact/ValidateBytes via santhosh-tekuri/jsonschema/v6) is CI-exercised, yet ReadEnvelope (internal/artifacts/artifacts.go) unmarshals artifact envelopes without calling it, so FindArtifacts/FindArtifactsByHero/FindArtifactsSince consume unvalidated cross-agent file contents — and enforcement is further gated by a writer/schema mismatch (the writer emits the schema-required `context` field as omitempty, issue #557), so a validator's enforcement readiness also depends on writer-schema reconciliation. When auditing input validation, trace the call chain from each external-input boundary to the validator; "the validator exists and is tested" is an integration claim to verify, not a fact.

## input-validation-20261102T052534-jay-flowers

Validation infrastructure that exists and passes CI does not imply enforcement at the consumption boundary. In unbound-force (issue #561), internal/schemas ValidateBytes/ValidateArtifact have extensive _test.go coverage across eight test files, yet a repo-wide grep shows zero production call sites — ReadEnvelope (internal/artifacts/artifacts.go) unmarshals artifact envelopes with no schema check. CI tests that exercise a validator prove the validator works, not that consumers call it. When triaging or reviewing validation-gap reports, verify the call chain from the input boundary to the validator — grep for production call sites — rather than accepting the validator's existence as evidence of enforcement.

## issue-triage-20261102T021511-jay-flowers

When triaging documentation issues that prescribe an artifact or schema contract, verify the field list against the producing tool's actual contract rather than accepting summary characterizations. Issue #739 (unbound-force) described the unleash-summary artifact body as "camelCase" while its own field list — and the write_unleash_summary tool schema — mixes snake_case (change_name, feature_dir, review_verdicts, learnings_stored) with camelCase (whatWasBuilt, howToVerify, testResults). Documentation implemented from the characterization instead of the verbatim list would drift from the real cross-plugin contract. Triagers with access to the live tool environment can confirm such claims in seconds; when the environment is unavailable, the explicit field list in the issue should be treated as authoritative over prose characterizations of casing or format.

## issue-triage-20261102T052132-jay-flowers-2

When triaging metadata-field bugs in artifact contracts, resolve field semantics against the registered schema and spec contract before classifying. Issue #556 (unbound-force/unbound-force) is the precedent: the artifact envelope carries both `version` ("Hero version (semver)" — producer provenance, must be dynamic) and `schema_version` ("Schema version (semver)" — format version, legitimately constant). A hardcoded "1.0.0" in `version` looks defensible until the schema description and Spec 002's Envelope Fields table ("Version of the producing hero") prove the field is producer provenance. The disambiguation check: does the contract document a separate field for format versioning? If yes, the remaining version-like field is provenance and constant values are false provenance data (a traceability/audit defect, typically MEDIUM — misleading metadata, no direct exploit path). Verification sources that settle such questions, in order: registered JSON Schema field descriptions, the owning spec's field table, then the writer implementation.

## issue-triage-20261102T052140-jay-flowers-2

When triaging "hardcoded version" claims against artifact-metadata writers, disambiguate format-version from producer-version semantics before ruling. The unbound-force artifact envelope carries BOTH `version` (documented "Hero version (semver)" in schemas/envelope/v1.0.0.schema.json:14) and a separate required `schema_version` field — this coexistence is what makes `const Version = "1.0.0"` in internal/artifacts/artifacts.go:34 a genuine defect (issue #556): the producer-version slot can never be correctly populated by a package constant, while a hardcoded value in a format-version-only field would be correct-by-design. Supporting evidence that settled the VALID verdict: Spec 002's quickstart example envelope shows a per-hero dynamic value ("version": "1.2.0" for gaze, "schema_version": "1.0.0"), Gaze's gaze_version is the shipped precedent, and .goreleaser.yaml:19 already injects `-X main.version={{.Version}}` into cmd/unbound-force/main.go's `version = "dev"` var — so the fix is pure wiring, not new release infrastructure. Also verified: the exported `artifacts.Version` constant has zero external consumers (no blast radius), and issue line citations drift over time (const cited at :47, now at :34) — verify substance, not line numbers.

## learning-hygiene-20261102T055932-jay-flowers

Learning artifacts captured during spec review or retrospective phases cite planned artifact names (test functions, task ids, code paths) that implementation later renames — citations rot at rename time because learnings are write-once files. Case: the scaffold-drift learning in init-override-stubs-gitignore-sync (2026-11-02) cited "TestRun_GitignoreBlockTracksRepositoryFile, task 5.2", but the shipped change named the drift test TestGitignoreBlock_RepositoryManagedRegionMatchesCanonical (task 2.3, byte-for-byte region equality via the shared extractManagedRegion helper) and pinned TestPluginPackageInputs_GitignoreTracksCanonicalInputs to the opencodeGitignore shared constant (task 5.2). Review technique: when a diff adds .uf/dewey/learnings/*.md files, grep every cited identifier (test names, function names, task numbers, file:line) against the final working tree — a citation matching nothing is a retrieval dead-end for every future semantic search, and an understated assertion description quietly weakens the standard the change established. The spec-authoring discipline "verify quotes byte-exact before publishing" extends verbatim to learning citations, but must be applied at review time, after implementation renaming has happened, not at capture time.

## observable-quality-20261027T190744-jay-flowers

When a spec requires a governing value (version floor, threshold, limit) to be visible to machine consumers of structured output, serialize it in a dedicated field on every outcome class — pass, below-threshold, and fail-open — not only in the failure-path message. Message-only placement leaves the value invisible on pass (the message carries just the detected value) and on fail-open (the message carries neither), which is precisely when consumers need to key on it. In the replicator-version-floor change (unbound-force), round-1 review flagged this as intent drift against the spec's "detected version, applicable floor, and severity visible to machine consumers" requirement; the round-2 fix added "version floor: v0.7.0" to CheckResult.Detail on all three outcome classes and extended the JSON round-trip test to assert Detail per outcome class, closing the gap. Spec writers should name the carrier field per outcome when machine visibility of a governing value is required.

## openspec-20261030T010349-jay-flowers

When a late-verified edge case forces a parsing-rule carve-out in code, back-port the carve-out into the spec requirement text and the design's parsing-rule paragraph — not just code, tests, command prose, and CHANGELOG. The requirement record is what future re-implementations and contract tests are authored from; an uncarved requirement re-introduces the regression the change exists to prevent. In extend-fetch-pr-review-context, the zero-checks carve-out (empty stdout + "no checks reported" stderr marker at exit 1 → passing) reached code, tests, command prose, tool description, and CHANGELOG but not FR-013 or design D4, leaving the spec mandating failure for a shape the implementation deliberately passes.

## openspec-20261030T194934-jay-flowers

When a tasks.md uses "apply the same pattern" shorthand across sibling files (task 2.1 sets the pattern; tasks 2.2-2.4 apply it to other files), each per-file task's parenthetical section enumeration must include every component of the pattern — capture prose, parameter pass-through at each call site, retry instructions, and any prose reclassification the primary task names — or explicitly defer to "all components of the 2.1 pattern". Partial enumerations read as exhaustive scope definitions to implementers and parallel [P] workers, so unlisted pattern components silently under-deliver, and contract-test locks scoped to the listed components will not catch the omission. Verified instance (forward-aggregate-correlation-id): tasks 2.2-2.4 omitted the design-D5 failure-mode reclassification required by the RD-CF-001 permanent-failure scenario, while three of the four target command files carry the identical "Permanent failure (a tool-reported error status, or a dispatch session that does not exist for a dispatch that executed runs)" classification clause that needed the edit.

## openspec-20261031T135828-jay-flowers

OpenSpec proposal.md Capabilities sections must name the same capabilities as the change's delta spec directories. In unbound-force, the convention is 1:1 — dewey-init-ownership's proposal names `init-force-reindex` and `setup-step-count` appear verbatim as that change's delta requirement headers. Naming capabilities in a proposal that never materialize as delta specs, or labeling a capability "Modified" when no prior spec establishes it (openspec/specs/ held only review-council, graphthulhu-distribution, and ci), creates phantom capability names: at archive time a capability dir unrelated to the proposal inventory materializes, and future changes grepping for the proposal's names find nothing. Verify proposal capability names against the delta specs/ directory and the openspec/specs/ corpus before the spec review gate.

## openspec-integration-20261102T024331-jay-flowers

Hardcoded enumerable counts cascade into stale governance artifacts across generator eras: unbound-force's openspec schema.yaml instructs assessment against "all three org constitution principles" (schema.yaml:15-20), openspec/config.yaml's context block says "Four core principles" (listing I-IV only), while the live org constitution v1.4.0 has six principles — and issue #713 (filed 2026-10-13, one day before the 2026-10-14 Principle VI amendment; the constitution already had five principles at filing) then propagated the config.yaml count ("the constitution has FOUR principles") into its agreed decisions. Verified via grep of .specify/memory/constitution.md principle headings (lines 58/85/113/141/162/199) against schema.yaml and config.yaml. Pattern: generated instructions should not hardcode counts of enumerable sets (principles, workflows, files) when the source of truth is a readable file — instruct consumers to read the source, as schema.yaml already does ("Read the constitution from .specify/memory/constitution.md"), and re-verify counts at every regeneration or generator upgrade.

## provenance-20261102T052513-jay-flowers

Cross-tool provenance vocabulary divergence in the Unbound Force ecosystem (uf Envelope per specs/002 + 009: hero/version/timestamp/artifact_type/schema_version/context; Gaze Meta gaze_version/language/language_version/timestamp/duration_ms; Dewey search results: page/source/similarity/indexed_at) sits in an undocumented tension between org Constitution Principle I (inter-hero communication MUST use the Hero Interface Contract envelope; heroes MUST NOT invent ad-hoc exchange formats) and Principle II (Composability First — specs 015/020/021 deliberately keep Dewey an optional enhancement with 3-tier degradation). The constitution's conflict-resolution clause requires principle tradeoffs to be explicitly documented in a spec, so undocumented cross-tool format divergence is itself an architectural finding even when the divergence is the composable choice. Triage frame for similar issues: verify the cited structs, search the knowledge graph for a documented tradeoff (envelope, Hero Interface Contract, shared-data-model specs), and route any unification spanning multiple repos to the Speckit strategic tier per the AGENTS.md workflow table.

## schema-evolution-20261102T043559-jay-flowers

Issue #571 (unbound-force) surfaced the pattern that prompt-instructed metadata is not audit-grade until the artifact schema enforces it structurally: Divisor personas were prompt-instructed to cite convention-pack rule IDs (CS-003 etc.) in finding prose, but the review-verdict findings schema captured only severity/category/description/file/line, so rule traceability required natural-language parsing. Remediation pattern: add an optional, regex-constrained field (backward compatible, no required-list change). Operational checks before implementing such an addition: (1) verify which schema version is canonical in the live pipeline — the registry held both review-verdict v1.0.0 (cited by the issue) and v2.0.0 (canonical for the dispatch tooling), so the change must target the version the pipeline actually emits; (2) finding objects use additionalProperties: false, so validators pinned to the pre-change schema will reject new artifacts carrying the new field — the versioned-directory registry is the upgrade-path mechanism for that skew; (3) update the full producer chain (submission tool validators, agent prompt output contracts, consolidation logic), not just the published JSON Schema, or the field stays empty in practice.

## spec-authoring-20261026T153201-jay-flowers

When spec artifacts enumerate tool-rendered values (exit variants, zod enums, status codes), verify the enumeration against the tool's implementation, not memory. In the update-run-pipeline-plan spec review, the artifacts claimed format_unleash_exit renders "eight" exit variants while the uf-workflow plugin ships eleven (tier-routing-dirty-tree, tier-routing-missing-tooling, and planner-failure were omitted). Heading-keyed recognition in the consuming command tolerates a stale list, but task text that transcribes the enumeration into command documentation propagates the error into shipped docs. Before asserting counts or lists of tool-rendered values in spec artifacts, grep the tool source (e.g. the variant enum fed to format_unleash_exit in .opencode/plugins/uf-workflow/index.ts) and record what was verified.

## spec-authoring-20261026T212609-jay-flowers

A change that ships a Dewey learning refuting its own normative claim must reconcile the two before its tasks are marked complete: a learning recorded during the change's own implementation is evidence against the change's behavioral claims, not an appendix. Reviewer check (guard / spec review): after collecting a change's key behavioral assertions, grep the learnings the same diff adds (.uf/dewey/learnings/*.md) for the same mechanism names; a learning documenting the mechanism failing (hang, timeout, cannot-surface) while the spec asserts it works is an unreconciled, merge-blocking contradiction. Verified on PR 839 (update-run-pipeline-plan, 2026-10-26): command, spec delta, design D3, and CHANGELOG all claimed 'human gates inside delegated commands surface directly' while the co-shipped learning uf-workflow-20261026T182050 recorded 'delegated children cannot surface question-tool prompts' with a verified 30-minute hang at the spec-review gate; the constitution-alignment task was checked without the comparison ever being made. A checked verification checkbox provides no protection when the contradicting evidence is never diffed against the claim.

## spec-authoring-20261026T213454-jay-flowers

When spec artifacts assert runtime behavior of a delegation or interaction mechanism, verify the assertion against the tool's current state before marking tasks complete — and treat a retrospective learning shipped in the same PR that falsifies the assertion as a blocking contradiction requiring lockstep reconciliation, not an aside. Verified on update-run-pipeline-plan (PR 839, 2026-10-26): the spec delta's ADDED requirement 'Direct Human Gate Surfacing' (gates MUST surface directly through parented child sessions), the REMOVED-requirement rationale, design D3 plus Context/Goals/Risks, the proposal's Why/What-Changes/Impact, tasks.md instruction text, the CHANGELOG entry, and the command plus its scaffold mirror all repeated the claim, while same-PR learning uf-workflow-20261026T182050 recorded two 30-minute delegation timeout hangs at question gates (delegated children cannot surface question-tool prompts; corroborated by security-gate-delegation-20261014T220250 and quick-fix-push-state-catch-to-zero-20261025T195219, which shows uf_delegate_command timeout as a recurring failure mode). Reviewer recipe: for every behavioral MUST in a delta, search the change's own .uf/dewey/learnings/ and the Dewey store for observations of that behavior (grep the claim's key phrase across the change directory to enumerate every surface carrying it — the count routinely exceeds the surfaces the author listed); a falsifying observation requires rewriting the requirement to the observed behavior (explicit delegation timeouts, routing gate-hangs into the blocked/pause-relay protocol, recording the runtime gap as a named follow-up change per the determinism-20261026T153203 pattern) before merge. Reconciliation is lockstep across command, scaffold mirror (byte-identical, TestEmbeddedAssets_MatchSource), spec delta, design, proposal, tasks, and CHANGELOG — fixing one surface leaves the false claim live in the others, and an archived delta propagates it into the capability registry.

## spec-authoring-20261026T214120-jay-flowers

When a spec requirement or command enumerates N variants of a condition but prescribes a single handling protocol, the scenario set must cover each variant class, not one representative. Verified on PR 839 feedback item 3 (update-run-pipeline-plan, 2026-10-26): the "Unleash Paused-Exit Handling" requirement enumerated eleven /uf.unleash paused-exit variants but its only re-run scenario was GIVEN implement-phase-checkpoint (mid-pipeline); the re-run rule "the child resumes from its durable state" is false for tier-routing-dirty-tree and tier-routing-missing-tooling, which exit inside uf_unleash_route_decision pre-branch (the tool auto-checkpoints tier-routing only on success), so a re-run restarts on main and the delegation prompt must re-carry the work-item description and issue refs — omitting them makes the child ask the human what to build, and that question cannot surface from a parented child session, hanging the delegation until timeout. Reviewer recipe: partition enumerated variants by where they actually fire (pre-branch vs mid-pipeline), verify every resume/re-anchor claim against the tool's checkpoint semantics, require one scenario per variant class, and define scope-limiting phrases like "no routing context" inline so they cannot be read as "omit the work-item description".

## spec-authoring-20261026T214126-jay-flowers

When a spec requirement enumerates variant classes (e.g., /uf.unleash paused-exit variants) and its follow-up semantics differ by class, the scenario set must exercise at least one variant per class — otherwise requirement text that generalizes across the enumeration is verified only for the exercised class. Verified on PR 839 feedback item 3 (2026-10-26, update-run-pipeline-plan): the "Unleash Paused-Exit Handling" requirement's re-run step claimed "the child re-anchors on the feature branch's durable state and resumes" for all eleven variants, but its only re-run scenario was GIVEN an implement-phase-checkpoint (mid-pipeline) exit; the claim is false for tier-routing-dirty-tree/-missing-tooling, which fire inside uf_unleash_route_decision before any branch exists (the tool auto-checkpoints tier-routing only on success). The false claim then shipped in lockstep across four surfaces: the command file, its byte-identical scaffold mirror (propagating to every uf init scaffold), the spec delta, and design D4. Reviewer recipe for spec and feedback review: partition the requirement's variant enumeration by where each variant actually fires (pre-branch vs branch-scoped), confirm each partition has a pinning Given/When/Then scenario, and treat any claim generalized across the enumeration but scenario-pinned to only one partition as a false-claim defect requiring lockstep correction across command + mirror + spec + design (mirror enforced by TestEmbeddedAssets_MatchSource).

## spec-authoring-20261026T214959-jay-flowers

When a reviewer correction targets a protocol sentence that a change repeated across artifacts, enumerate every repetition site before editing — and grep per-clause, because line-wrapping splits phrases across lines. On update-run-pipeline-plan (PR 839, feedback item 4, 2026-10-26), the re-run instruction ('delegate /uf.unleash again with the same command_path and no routing context — the child resumes from its durable state') appeared in six places: canonical command (lines 224-226), scaffold mirror (line 225), spec delta requirement item 4 (lines 256-259), design D4 (lines 136-139) plus Goals (line 51), tasks.md task 1.3 (line 61), and the proposal's What Changes item 4 (line 64, as 're-runs /uf.unleash on the feature branch (resumability continues)'), while the reviewer's fix list named three (spec req 4, design D4, mirror — canonical implied by the mirror sync). The spec's instance was line-wrapped ('and no' ending one line, 'routing context' starting the next), so a single-phrase grep missed it entirely. Only the canonical↔mirror pair is drift-test-enforced; the spec delta, design, tasks, and proposal copies have no mechanical sync, so a partial fix leaves the requirement of record contradicting the corrected command. Recipe for feedback-mode text corrections: (1) grep the changed files and the change directory for each load-bearing clause of the offending sentence separately — the phrase, its wrapped fragments, and paraphrases (e.g. 'resumability continues' for 'resumes from its durable state'); (2) fix or consciously annotate every hit in one commit; (3) re-sync the mirror byte-identically; (4) record the correction in the docs issue(s) that document the protocol.

## spec-authoring-20261028T172744-jay-flowers

In this repository's tasks.md template, tasks WITHOUT the [P] marker run sequentially first, then [P] tasks run in parallel. A non-[P] task that depends on a [P] task in the same phase therefore has its dependency inverted: the dependent task executes in the earlier sequential group while its dependency executes later in the parallel group. When task N (non-[P]) must consume an artifact created by task M ([P]) in the same phase, either remove [P] from M so both run sequentially in listed order, or fold the dependent work into M. Verified against openspec/schemas/unbound-force/templates/tasks.md (execution-contract header) and the 100+ changes that carry it.

## spec-authoring-20261028T172747-jay-flowers

When a spec's documentation-gate task (the docs-issue-vs-exemption classification) enumerates the user-facing surfaces the classification MUST weigh, generate the enumeration from the change's complete surface inventory: input contracts, output fields, command prose, AND new configuration fields. Config fields added to schema-validated, scaffold-deployed matrices (.uf/review-matrix.yaml and its registry/deployed/embedded copies) are user-facing configuration surface even when optional with code defaults — sibling website-gate rules classify config fields as user-facing. Observed on derive-per-run-timeout iteration 3: task 8.3 enumerated the input contract, output fields, and command prose but omitted the two new RD-FR-009 review-matrix config fields (per_run_timeout_ceiling_seconds, per_run_timeout_tiers), so an exemption rationale built from the list could skip the config surface and under-enforce the constitution's Cross-Repo Documentation rule. Enumerations assembled from the proposal Impact section's tool-behavior bullets systematically miss config surfaces; cross-check the change's schema deltas when authoring the gate task.

## spec-authoring-20261028T173424-jay-flowers

Cross-artifact enumeration drift survives individual plausibility: in the port-uf-rebase-pr OpenSpec change, design.md described the command as having "six phases" while its own phase-ordering parenthetical, the proposal's behavior list, and the delta spec's requirements all used a nine-step granularity — each artifact read fine in isolation because line wrapping split "six" and "phases" onto adjacent lines in tasks.md, defeating single-line grep. When reviewing spec artifact sets, diff the same enumerated concept (phase counts, guardrail counts, requirement counts, error texts) across proposal/design/tasks/spec explicitly, and treat a fallback-contract description that summarizes by counts ("captures six phases and error text") as a claim to verify against what the fallback artifact literally enumerates. Factual claims about repo state (file counts like 32→33 commands and 11→12 scaffold assets, test names, docs table formats, precedent change names, .git/info/exclude entries) were all verifiable and accurate — the drift lived only in the intra-change descriptions.

## spec-authoring-20261028T202238-jay-flowers

When a review iteration corrects a shipped artifact away from a format pinned in spec/tasks text (typically because the pin was inherited from a precedent with a different metadata shape), back-propagate the correction into the pin texts in the same iteration. Verified on port-uf-rebase-pr (2026-10-28): spec review iteration 2 added the convention-required 'Fixes: #851' to the CHANGELOG entry, but the delta spec's Documentation-updates requirement and tasks.md task 3.4 still pin the closing line as (Spec: ...) + (Docs: ...) without the Fixes element — the pin was the root cause of the original omission (the replicator-version-floor precedent carries no originating_issue), and leaving it uncorrected means the archived canonical spec re-seeds the same incomplete template into future precedent-following changes. Artifact corrections that leave their pins stale convert a fixed defect into a recurring one; fix the pin while the change is still mutable pre-archive.

## spec-authoring-20261101T011201-jay-flowers

A blanket resilience rule in a spec ("X MUST NEVER block Y" / "no error is surfaced to the caller") silently swallows adjacent fail-closed requirements unless every fail-closed scenario names its failure surface. Pattern seen in model-matrix-delegation (unbound-force/unbound-force): MM-FR-005's classifier-never-blocks enumeration (timed-out, errored, malformed, below-threshold, matrix-invalid → static fallback) collides with MM-FR-006's literal-apiKey and non-loopback-endpoint scenarios ("fails closed with a non-retryable error") — both a delegation-blocking error and a silent engine-skip satisfy the text, and the design's structural/runtime failure dichotomy (D4) omitted the third class, engine-config validation. When authoring a fail-closed requirement inside a never-block flow: state in the scenario THEN-clause whether the failure blocks the calling operation or only skips the component (the spec's own unset-env-var scenario — "the engine is skipped, the cascade falls back statically" — is the model), and extend the design's failure taxonomy to classify the new failure. Symptom: a fail-closed scenario whose "it" (the engine vs. the delegation call) is the only difference between loud and silent failure on a security misconfiguration.

## spec-authoring-20261101T011203-jay-flowers

Closed-surface spec requirements need a bidirectional traceability audit at authoring time: every MUST clause needs a scenario and a task verification row, and every bound the schema or implementation enforces needs an FR home. Found on the model-matrix-delegation spec review (iteration 4): MM-FR-001's `agents` MUST clauses carried no scenarios while the Zod schema enforced undocumented bounds (agent-pin count 1-32, agent_timeout_ms cap 1_800_000, classifier.llm.request_timeout_ms cap 180_000) — the spec surface and the enforced surface diverged in both directions despite MM-FR-008's 'runtime validation MUST enforce the same surface as the schema' parity clause, and even though the spec had stated the analogous profile-count and cache bounds. Detection signal: task test rows enumerating bounds that appear in no requirement text. Fix pattern: when an FR declares a closed surface, diff the schema's constraint list against the FR text in both directions before writing the task list, and point every task bound row at the FR clause it verifies.

## spec-authoring-20261101T011206-jay-flowers

When a validation schema enforces numeric bounds (entry counts, timeout caps, length limits), anchor each bound in the requirement text before the task that enumerates boundary test rows is authored — otherwise the requirement, the schema, and the test enumeration diverge silently. Demonstrated on model-matrix-delegation (iteration 4): MM-FR-001 stated no agents count bound, the landed Zod schema enforced an upper bound only (<= 32, so `agents: {}` parsed), task 2.5's enumeration said "0 and 33 pins rejected, 32 accepted" (a 1-32 bound), and the tracked starter matrix required empty `agents` to load — making the task row unimplementable without breaking the starter matrix. The same change left agent_timeout_ms (1_800_000) and request_timeout_ms (180_000) caps in the schema and test rows but out of MM-FR-005/006, while sibling bounds (profiles 1-32, cache 128, 50 MiB response cap) were properly spec-anchored. Symptom: a boundary-test task whose enumerated row fails against the landed schema, or a closed contract that rejects documents the requirement text accepts. Fix pattern: when a bound is enforced in code, record it in the FR (MP-006) in the same edit, and diff the task's enumerated boundary rows against both the requirement and the schema before executing the task.

## spec-authoring-20261101T210120-jay-flowers

Task-number cross-references in OpenSpec proposals drift when tasks.md phases are reorganized during authoring. In model-matrix-scaffold-deployment, the proposal cited "task 5.4" for the documentation-issue filing (header comment and the Impact "Documentation gate" bullet) while the final tasks.md numbered that task 6.1 inside a separate Bookkeeping phase — the change's notes.md recorded the correct number, proving the proposal simply was not re-checked. When a change's tasks.md gains, splits, or reorders phases after the proposal is drafted, grep the proposal for task-number references and re-verify each against the final tasks.md before the spec-review gate; stale references misdirect implementers and reviewers to nonexistent tasks. (Lesson proposal from divisor-curator, #889 review-council dispatch.)

## spec-authoring-20261101T220857-jay-flowers

OpenSpec spec-delta numbering headers that cite sibling capabilities should use paths that resolve at review time. Unarchived changes keep their capability deltas at openspec/changes/<change>/specs/<capability>/spec.md — they only move to openspec/specs/<capability>/spec.md at archive time — and the numbered Speckit tree (specs/NNN-*/) never holds them. In the model-matrix-scaffold-deployment review (issue #889), the delta's allocation header cited specs/model-matrix/spec.md and specs/unleash/spec.md, neither of which existed; the requirements actually lived in the unarchived slice-1 change directory. When reviewing or authoring allocation headers, verify sibling citations with three globs — specs/*/spec.md, openspec/specs/*/spec.md, openspec/changes/*/specs/*/spec.md — and cite the path that actually resolves (or note it will resolve post-archive).

## spec-authoring-20261102T013529-jay-flowers

When a spec enumerates an exhaustive disposition vocabulary for a rewrite of existing error-handling code, diff the enumeration against the current function's full return-path set before approving the contract. Spec-driven rewrites can silently drop I/O-failure handling: the disposition list in the spec came from the happy-path state matrix and renamed "already configured" to "unchanged" while omitting the existing "failed" disposition for read/write errors, and the task's test list covered only the four success paths — so an implementer following the spec verbatim would have regressed error handling with no test to catch it. Concrete case: ensureGitignore in internal/scaffold/scaffold.go returns action "failed" with detail on read errors (1436-1443) and write errors (1467-1473), but the spec's replacement contract for it listed only created/upgraded/unchanged/skipped. The check is mechanical: for every rewritten function, list its current return paths (including error returns) and require each to map to a disposition in the new contract, or to an explicit decision to drop it.

## spec-authoring-20261102T013537-jay-flowers

When authoring spec/design supersession or governance records, verify every verbatim quote byte-exact against its source and resolve every cited path from the repo root before writing it. Two failure modes observed in init-override-stubs-gitignore-sync iteration 2: (1) hand-transcribed quotes normalize Unicode punctuation — the proposal rendered the scaffold marker's em-dash (gitignoreMarker, scaffold.go:1426) as an ASCII double hyphen, making the quoted form un-greppable against the code; (2) citation paths are written from memory of the repo layout — design cited specs/gitignore.md, but the file lives at openspec/changes/archive/2026-04-28-gitignore-init/specs/gitignore.md after archival. Both are caught by a single grep/read of the cited source before publishing the record.

## spec-authoring-20261102T033335-jay-flowers

The host-fallback-provenance OpenSpec proposal demonstrates the documentation-complete spec-phase pattern for unbound-force changes: an Impact-section \"Documentation impact\" block that names every documentation surface — CHANGELOG.md entry, the targeted docs/ section (naming the existing section heading), the in-repo documentation issue per the AGENTS.md documentation-gate precedent, and the unbound-force/website issue per the org constitution's Cross-Repo Documentation rule — cites precedent issue pairs (#778 ↔ website#316, #891 ↔ website#360), and tasks each item in tasks.md with PR-body linkage. Reviewing specs against this checklist is mechanical: every user-facing behavior change should map to a tasked CHANGELOG entry, a tasked docs note or an explicit no-change assessment for AGENTS.md/README.md, and tasked in-repo + website documentation issues.

## spec-authoring-20261102T200848-jay-flowers

OpenSpec spec deltas in unbound-force/meta must carry capability-prefixed FR identifiers: each '### Requirement:' body opens with '**ID: XX-FR-NNN** This requirement MUST be satisfied.', and each delta opens with the MP-014 allocation header (allocated FR range, reserved range, sibling capability locations). Before approving a change, grep its specs/ directory for 'FR-', 'ID: ', and 'capability:' — the repo carries 77 compliant id instances across sibling changes, yet recent changes (unleash-pipeline-hardening, preflight-project-checks) were drafted with zero ids in their deltas. Retrofitting after archive violates MP-002's no-renumbering rule, so the omission is only cheaply fixable at review time.

## spec-consistency-20261027T182847-jay-flowers

When a spec requirement enumerates fields that must be "visible to machine consumers" in serialized output, verify each enumerated field in EVERY outcome shape, not just the failure path. Outcome-specific result tables (e.g., a design doc's condition/severity/message table) and Given/When/Then scenarios tend to pin the informative failure message while leaving the happy-path message minimal, so an implementation can satisfy every scenario and still under-deliver a MUST clause from the requirement prose. In the replicator-version-floor change (openspec/changes/replicator-version-floor/), the spec required the detected version, the applicable floor, and the severity to be machine-visible in doctor JSON, but only the below-floor message carried the floor — the pass message ("v0.7.0") and fail-open message ("version could not be verified") omitted it from all serialized CheckResult fields. Pattern: cross-check each enumerated machine-visible field against each row of the design's result-shape table before implementation; if the table and requirement disagree, reconcile the artifacts while the change is still un-archived.

## spec-conventions-20261028T174455-jay-flowers

When a spec mandates machine-readable operational records (run counts, status enumerations, persisted fields), derive the field names and bucket vocabulary from the subsystem's existing implementation contracts rather than writing prose synonyms. In the derive-per-run-timeout spec review, RD-FR-031 specified "completed, failed, skipped" while the dispatch run store's run_counts contract uses "success" and separates skipped/budget_skipped/limit_skipped/cancelled — a synonym drift that forces the implementer to guess the bucket mapping and makes the requirement harder to test. Aligning spec enumerations with established implementation vocabulary keeps specs unambiguous and directly verifiable.

## spec-conventions-20261029T155626-jay-flowers

When a spec's MUST clauses scope a behavior to a subset of operation kinds (e.g., "Recovery operations ... MUST record those warnings"), a shared-type doc comment written at the general level ("Settled records carry what was known at settle time") creates a silent asymmetry: non-mandated paths (dispatch) omit the field while mandated paths (recovery) populate it. When writing or reviewing such specs, either scope the shared field's doc comment to match the MUST's scope or flag the asymmetry so the doc comment and all call sites stay reconciled. Seen in derive-per-run-timeout: RD-FR-031 scopes warning recording to recoveries, but OperationRecord.warnings' doc comment reads generally, and the dispatch settle call (index.ts:5006) omits warnings while recovery settles (6322/6331/6631) populate it.

## spec-governance-20261101T174942-jay-flowers

Reshaping an OpenSpec requirement from MODIFIED to ADDED (the orphan-rescue move when no predecessor text can ever exist) collides two MUST rules: MP-002/MP-013 require every requirement to carry a stable FR-NNN id line, while `openspec validate --strict` enforces a ~500-character description budget on ADDED requirements only (MODIFIED is exempt so existing text stays whole). The id line consumes that budget, so the reshape tempts dropping the identifier to stay under the limit — leaving a new requirement uncitable by FR id and internally inconsistent with id-carrying siblings in the same delta (observed on accept-variantless-parent-model, quick/accept-variantless-parent-model branch, 2026-11-01: the ADDED 'Finalization Model Validation' carries no id while the same delta's MODIFIED 'Review Dispatch Artifact' opens with '**ID: RD-FR-008**'). Plan the FR allocation before the reshape and re-run strict validation after adding the id line; if the budget forces a choice, record the id omission as an explicit convention-pack exception in design.md rather than leaving it implicit.

## spec-traceability-20261031T231013-jay-flowers

A MUST-level fail-closed security control in a spec requirement is not traceable until a task whose file scope covers the implementing code owns it. A test-scenario row inside a test-reconciliation task ("a tracked file with populated classifier.llm values fails load naming the override file") makes the gap visible once the test is written, but assigns no one to write the check — and adjacent implementation tasks already marked [x] can claim the requirement is done while its most security-critical clause is missing. When reviewing tasks.md against a spec, verify each MUST/fail-closed security clause maps to an implementation task naming the file that must change, not merely a test that must fail. Seen in model-matrix-delegation iteration 3 (2026-10-31): MM-FR-001's tracked-role credential-population rule existed only as task 2.4's test row while loadModelMatrix (task 2.1, complete) silently accepted populated classifier.llm credentials in the tracked .uf/model-matrix.yaml — the closed schema deliberately accepts populated values for merged views, so no other layer could catch a committed credential.

## spec-traceability-20261104T145208-jay-flowers

When a spec delta mandates exact output-message content (path quoting, guidance text), the verification obligation lands with the delta even when the emitting code is pre-existing — codifying existing behavior into MUST text amplifies the obligation, it does not inherit its test coverage. Quick traceability check: grep the test tree for a distinctive keyword from the mandated message; zero matches means the normative clause is unenforced and a later refactor can drop the text without failing any test. Anchor the new assertions in the test cases that already exercise the emitting code path, and when a shared unexported helper (e.g. diffPathFailure behind validateDiffPath, serving both build_review_prompts and read_diff_chunk) produces the message, each consuming tool's error-path test should assert the mandated content.

## spec-traceability-20261104T145210-jay-flowers

Spec deltas that add THEN-clauses mandating exact error-message content need the same enumeration check as new error codes: before merging, grep each distinctive content token across the test suite — zero matches means the normative requirement has no enforcement and a later refactor can silently drop spec-mandated behavior. Verified on PR 949 feedback item 6 (unbound-force/unbound-force): the build-review-prompts delta required the diff_not_found message to quote the path and carry copy-don't-retype guidance; production emitted the guidance ('Copy the path exactly from the prompt or manifest; do not retype it.') while 'retype' returned zero matches in .opencode/test — build-review-prompts.test.ts asserted only data.code and read-diff-chunk.test.ts asserted path quoting but not the guidance. Extends the error-code enumeration pattern (learning/review-dispatch-20261031T025137-jay-flowers) from code discriminants to message-content clauses.

## spec-workflow-20261030T194926-jay-flowers

When a tasks.md uses a fully-specified pattern-setter task followed by 'apply the same pattern' tasks with parenthetical enumerations, the enumerations silently become the de facto scope. In forward-aggregate-correlation-id, task 2.1 defines three prose edits (capture, pass-ID, failure-mode reclassification per design D5) but tasks 2.2-2.5 enumerate only the call-site edits, dropping the reclassification that spec scenario RD-CF-001 #6 mandates for every command file. Derivative-task enumerations must either be complete or explicitly state they inherit the pattern-setter's full scope.

## spec-writing-20261025T200953-jay-flowers

When an OpenSpec delta MODIFIES a generically-scoped requirement but the change implements the new behavior for only a subset of that scope, the MODIFIED text must be scoped to the subset or carry an explicit carve-out. Example: fix-init-speckit-sentinel modified spec 027 FR-011 ("Each tool delegation MUST be idempotent — reported as a subToolResult with action 'already configured'") while only simpleTools delegations report that action; initDewey keeps its silent empty-result skip when .uf/dewey exists. Archiving the delta as written would codify a MUST the codebase does not satisfy, and the false claim resurfaces on the next sentinel/skip behavior change.

## test-quality-20261027T211149-jay-flowers

A design doc that sanctions a deliberate divergence from a sibling implementation's semantics pins the decision in prose only unless a test row exercises the divergent input — and prose-only pinning is half a decision. In unbound-force's replicator-version-floor change, design D4 documents that parseVersionTriple accepts padded cores (v0.07.0 orders as 0.7.0) as a deliberate divergence from the sibling parseSemverComponent, which rejects leading-zero components; the divergence was documented in review round 1, but through rounds 2 and 3 no test table ever gained a padded-core row. A future consistency refactor toward the sibling's stricter semantics would pass the full suite while silently flipping documented behavior. Review check: for every "deliberate divergence" or "rejected reuse because semantics differ" note in a design's alternatives analysis, grep the test tables for the divergent input; if absent, flag a LOW unpinned-divergence gap. Complements learning test-quality-20261027T182852 (design matrices describe intent, not coverage completeness): that rule covers behaviors added during implementation; this one covers behaviors the design explicitly chose to keep different from an existing implementation.

## test-quality-20261101T210124-jay-flowers

In scenario-driven test design (OpenSpec/speckit), requirement bullets that state negative invariants ("X is never scaffolded", "Y is preserved") without a dedicated Given/When/Then scenario get skipped by tests built strictly from the scenario list. Indirect guards — exact-set asset-manifest tests and exact created-count assertions — do catch unexpected additions, but the lockstep-update workflow (adding the new path to the expected-asset manifest to make the suite green) silently converts the violated invariant into sanctioned behavior, with no test ever citing the spec clause that forbade it. When a spec requirement bullet carries a MUST that no scenario covers, add an explicit preservation/negative assertion to the behavior test: seed the file, then assert content is byte-unchanged and the path appears in no disposition list after every subsequent run. Observed in the model-matrix-scaffold-deployment change (SC-FR-010's .uf/model-matrix.override.yaml clause had no direct assertion in TestRun_ModelMatrixPreservedOnRerun while every scenario-backed clause did). (Lesson proposal from divisor-testing, #889 review-council dispatch.)

