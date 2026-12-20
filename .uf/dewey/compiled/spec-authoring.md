---
tier: draft
compiled_at: 2026-12-20T20:48:13Z
compiled_by: dewey-distill-auto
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
  - spec-authoring-20261109T202729-jay-flowers
  - spec-authoring-20261110T212604-jay-flowers
  - spec-authoring-20261110T231538-jay-flowers
  - spec-authoring-20261115T182220-jay-flowers
  - spec-authoring-20261115T190800-jay-flowers
  - spec-authoring-20261120T170601-jay-flowers
  - spec-authoring-20261120T181929-jay-flowers
  - spec-authoring-20261106T194038-jay-flowers
topic: spec-authoring
synthesis_model: gpt-6.2-sol
---

# Spec Authoring

## Current State (October 2026)

### Enumeration discipline

One canonical source per enumeration. Token lists restated across requirement prose, scenario regexes, and
task check lists drift token-by-token, and the regex is the acceptance test — a drifted regex silently
under-checks rather than failing loudly (command-prose-pilot: the ban list appeared five times; the scenario
regex dropped "terminate" while the prose kept it). Derive every restatement from one canonical list and
mechanically diff them; count divergence is the aggregate form ("2 defects" vs "3 corrections").

When design states and MUST-level requirements both define an enum, expand every “same result enum as” reference, write the value sets side by side, and check literal set equality before tasks pin either shape in serialization tests [spec-authoring-20261120T181929-jay-flowers].
In `intent-satisfaction-check`, design D2 borrowed the per-criterion outcomes (`satisfied`, `unsatisfied`, `deviation`) for general-intent outcomes, but RC-FR-012 required `satisfied`, `unsatisfied`, and `unevaluable`; tasks that pinned D2's JSON shapes made both contracts impossible to satisfy as written [spec-authoring-20261120T181929-jay-flowers].

Before listing or counting tool-rendered values, inspect the enum in the working implementation and record what was verified: `format_unleash_exit` had eleven variants, not eight, and heading-based recognition tolerated the stale list even though the tasks would have copied it into shipped documentation [spec-authoring-20261026T153201-jay-flowers].
Diff phase counts, guardrail counts, requirement counts, and error text across proposal, design, tasks, and delta rather than reviewing each artifact in isolation; the `port-uf-rebase-pr` fallback description said “six phases” where the actual enumeration used nine steps, and line wrapping hid one occurrence from a single-line search [spec-authoring-20261028T173424-jay-flowers].
Generated governance instructions should tell readers to consult the canonical source rather than hardcode its item count: the OpenSpec schema said three principles, the config said four, and the live constitution had six; recheck any retained counts at regeneration or generator upgrade [openspec-integration-20261102T024331-jay-flowers].

A fix for a flagged validation mismatch must re-derive validation from the requirement's complete clause
set — enumerate every normative clause, map each to a validation command, diff against all existing
validations — since patching the symptom left a sibling phrase ban with no scenario or task check.

For a closed contract, audit both directions: every MUST clause needs a scenario and a task verification row, and every enforced schema or implementation constraint needs an FR clause that the task can cite [spec-authoring-20261101T011203-jay-flowers, spec-authoring-20261101T011206-jay-flowers].
Specify numeric bounds before writing boundary-test rows and check them against shipped defaults: model-matrix tasks rejected zero agent pins even though the schema accepted an empty `agents` map and the starter matrix depended on it, while the `agent_timeout_ms` cap of 1_800_000 and `request_timeout_ms` cap of 180_000 appeared in the schema and test rows but not the requirements [spec-authoring-20261101T011206-jay-flowers].

When a verification check iterates a package allow-list, name that list in the requirement text [spec-authoring-20261106T194038-jay-flowers].
In `stop-shipping-plugin-lock`, SC-FR-005 (`spec.md:139`) called for agreement between `package.json` pins and installed versions, which reads as covering every pin, including `devDependencies`, but `checkManifestInstallConsistency` in `internal/doctor/checks.go` iterated only the runtime allow-list `reviewPluginPackages` [spec-authoring-20261106T194038-jay-flowers].
Use “each declared runtime pin” if the check is intentionally scoped to runtime packages, or extend the check if the requirement is meant to cover every pin; otherwise, a repository that declares its own `devDependencies` has no doctor verification path for those pins [spec-authoring-20261106T194038-jay-flowers].

Drift runs in both directions: token lists drift between artifacts, and applicability scope drifts between
a standard's generic scenarios and a pilot's conformance subset — record excluded requirements and why
when a pilot scopes down, or later reviewers false-positive against preserved behavior.

When a protocol covers multiple variants, partition them by the actual checkpoint and recovery semantics and pin at least one Given/When/Then scenario per class [spec-authoring-20261026T214120-jay-flowers, spec-authoring-20261026T214126-jay-flowers].
On PR #839, mid-pipeline exits could resume from durable feature-branch state, but dirty-tree and missing-tooling exits occurred before branch creation; their retry needed to carry the work-item description and issue refs again, so “no routing context” needed an explicit scope [spec-authoring-20261026T214120-jay-flowers, spec-authoring-20261026T214126-jay-flowers].

Codifying a manual procedure into a spec: diff the codified rule against the recipe it replaces — implicit
conditions drop silently. "Most recent artifact records an approving verdict" lost branch matching and
head-SHA recency; dispatch artifacts live in a flat repo-global directory, so another branch's approving
artifact falsely marks review steps done. Completion evidence MUST pin branch and head-SHA matching.

Before approving a replacement disposition list, map every existing return path, including I/O errors, to a new disposition or an explicit decision to remove it; the proposed `ensureGitignore` vocabulary listed only created/upgraded/unchanged/skipped and omitted the existing `failed` disposition with detail for read and write errors [spec-authoring-20261102T013529-jay-flowers].

Input contracts: prefer discriminated unions or mode-conditional optional fields over uniform required
fields in multi-mode aggregate tools. For enum-coupled parameters, enumerate cross-field validation across
every combination of optional parameters, and audit fixed output wording restating an input field's value.

### Inventory verification

Verify inventories against the working tree at authoring time — file:line spans, helper names, call-site
shapes (a cited uf.unleash.md span was the adjacent rendered-shape block; an "executeTool" precedent was
actually invokeTool). Prefer marker-string text anchors over line numbers when pinning command-document
spans; text anchors survived where line-number and helper-name citations drifted.

Verify supersession and governance quotes byte-for-byte and resolve every path from the repo root before publishing; an em dash transcribed as a double hyphen made a scaffold marker unsearchable, and a remembered spec path missed its actual archive location [spec-authoring-20261102T013537-jay-flowers].
Repeat the citation audit at final review for newly added learning files: verify test and function names, task numbers, paths, and the scope of each assertion against the shipped tree, since names captured during review may not survive implementation [learning-hygiene-20261102T055932-jay-flowers].
When task phases move, recheck proposal references against final `tasks.md`, including header comments and Impact bullets; in model-matrix-scaffold-deployment the documentation issue moved from task 5.4 to 6.1 [spec-authoring-20261101T210120-jay-flowers].
Resolve sibling FR allocation citations at review time by checking the numbered Speckit tree, the archived OpenSpec capability tree, and the pending change's delta tree; cite `openspec/changes/<change>/specs/<capability>/spec.md` for an unarchived sibling or label an archive-only path as such [spec-authoring-20261101T220857-jay-flowers].

Before writing a delta that modifies a tool's input contract, grep the command templates for the tool name
and classify every call site by shape — command-path, prompt-only, alternate delegation paths (e.g.
replicator subtask spawn); a one-minute grep falsifies the inventory before it hardens into requirements.
Coverage-gap claims ("currently unpinned") must be verified against the base commit by reading cited test
files in full — landed changes may already deliver the coverage (#765; naming an existing variable while
claiming it does not exist is the telltale). The glob tool fails silently on absolute paths containing
'@' (this workspace's path includes one) — use directory reads there; prefer repo-relative paths.

For rejected reuse alternatives, survey the whole package, name the closest implementation, and explain each material semantic difference rather than forcing consolidation [design-documents-20261027T190727-jay-flowers, doctor-architecture-20261027T182837-jay-flowers].
In `internal/doctor/checks.go`, that means surveying the Go, generic version-parts, Node, Podman, DevPod, and strict review-plugin parsers, not describing the package as major/minor-only [doctor-architecture-20261027T182837-jay-flowers].
For the replicator floor, the documented divergence was intentional: `parseExactSemver` and `parseSemverComponent` use anchored single-line input, reject leading zeros, and return bounded `uint32` components with errors, while the floor parser extracts a token after a keyword from git-describe output, cuts suffixes, accepts padded cores, and returns `int` components with a fail-closed success flag [design-documents-20261027T190727-jay-flowers, doctor-architecture-20261027T182837-jay-flowers].

### Runtime, schema, and output contracts

Verify requested `gh` JSON fields against the installed CLI at spec time and centralize field mappings across consumers, or use one version-tolerant parser with a deprecation path [bug-patterns-20261101T213522-jay-flowers].
In issue #895, `uf_finale_ci_poll` requested `conclusion` from `gh pr checks`, but installed `gh` 2.91.0 exposed `bucket` and `state`, which the host-side `fetch_pr_checks` already parsed [bug-patterns-20261101T213522-jay-flowers].
If that correction changes the tool's output contract, update the FRs, command prose, and embedded scaffold mirrors together, and fail closed on unrecognized values [bug-patterns-20261101T213522-jay-flowers].

Validator tests prove the validator works, not that readers call it; grep for production callers and trace each external-input boundary into validation [input-validation-20261102T052531-jay-flowers, input-validation-20261102T052534-jay-flowers].
In issue #561, `ReadEnvelope` unmarshaled without calling `ValidateBytes` or `ValidateArtifact`, leaving downstream artifact searches unvalidated despite CI coverage [input-validation-20261102T052531-jay-flowers, input-validation-20261102T052534-jay-flowers].
Before enforcing the schema, reconcile the writer with it too: issue #557 tracked the schema-required `context` field that the writer could omit [input-validation-20261102T052531-jay-flowers].

Before approving a tool-extraction spec that mandates schema validation, compare its mapping rules against the target schema's required-field list and state how to derive every required field, even those the old prose never described [spec-authoring-20261115T182220-jay-flowers].
The `feedback-triage-artifact-tool` spec mapped only `filed` and `replied`, both optional in schema 1.1.0, and left all eight required summary fields without derivations: `total_items`, `accepted`, `modified`, `rejected`, `asked`, `tier1_count`, `tier2_count`, and `divisor_agents_involved` [spec-authoring-20261115T182220-jay-flowers].
A tool that followed only those mapping rules would fail its own mandated validation [spec-authoring-20261115T182220-jay-flowers].

When a tool binds items by key to another tool's per-item results, specify every value the upstream tool can return for the decision field and which fields are null for each value [spec-authoring-20261115T190800-jay-flowers].
For `write_feedback_triage_artifact` consuming `post_feedback_replies` results by `comment_id`, an input enum listing only `file` and `reply` contradicted scenarios that also bound `accept`, `modify`, `reject`, and `ask` items; the narrower schema fails closed in tests, but catching it there forces implementation rework [spec-authoring-20261115T190800-jay-flowers].

For documentation and triage, use the producer's actual field list rather than prose labels such as “camelCase”; if the live contract is unavailable, prefer an explicit field list over a casing summary [issue-triage-20261102T021511-jay-flowers].
Issue #739's unleash-summary contract mixes names such as `change_name` and `review_verdicts` with `whatWasBuilt` and `testResults` [issue-triage-20261102T021511-jay-flowers].
Likewise, derive machine-readable field names and status buckets from the owning subsystem, not prose synonyms: RD-FR-031's “completed, failed, skipped” did not match the run store's `success` bucket or its distinct `skipped`, `budget_skipped`, `limit_skipped`, and `cancelled` buckets [spec-conventions-20261028T174455-jay-flowers].
Scope shared-field comments to the operation kinds actually covered by the MUST, or explicitly document the asymmetry; `OperationRecord.warnings` read as general even though RD-FR-031 required recording only for recovery and dispatch settlement omitted it [spec-conventions-20261029T155626-jay-flowers].

When re-bounding a tool result, inventory every field before writing an “unchanged caps” clause, then diff the clause against every field the implementation touches and every constant added to or removed from the limits table; specify auxiliary caps as changes and tell consuming commands about them [spec-authoring-20261110T212604-jay-flowers, spec-authoring-20261110T231538-jay-flowers].
In `full-lesson-proposals`, the delta listed `findings`, `advisories`, `warnings`, and `verdict_reason` as unchanged but omitted the newly capped `errors` array: at most 5 strings of 256 characters, with an `errors_truncated` flag [spec-authoring-20261110T212604-jay-flowers].
That cap kept the compact finalization result under 40,960 bytes once full-length proposals became the only droppable array; leaving it out of the delta meant a spec-only implementation could violate the byte-budget MUST or have to invent an undocumented cap [spec-authoring-20261110T231538-jay-flowers].
The cap shipped with tests and appeared in the CHANGELOG and tool description, but `uf.review-council` §5 and `uf.review-pr` §5 still told parents to read `errors` directly from the compact result without mentioning the cap [spec-authoring-20261110T212604-jay-flowers].

Resolve provenance fields in order: registered schema descriptions, the owning spec's field table, then writer implementation [issue-triage-20261102T052132-jay-flowers-2].
In issue #556, the separate `schema_version` field legitimately identified the format, while `version` identified the producing hero; hardcoding the latter made provenance inaccurate, and the existing release-time version injection made the correction a wiring change [issue-triage-20261102T052132-jay-flowers-2, issue-triage-20261102T052140-jay-flowers-2].
When cross-tool formats diverge, verify the actual structures and look for a documented tradeoff between the shared-envelope rule and composability; the Unbound Force envelope, Gaze metadata, and Dewey search results use distinct vocabularies, and Dewey's optional degradation model does not remove the need to document the constitutional tradeoff [provenance-20261102T052513-jay-flowers].
Route any unification spanning multiple repositories to the Speckit strategic tier [provenance-20261102T052513-jay-flowers].

Prompt-only metadata is not audit-grade: use a structured, constrained field when consumers need reliable traceability, as with convention-pack rule IDs in review findings [schema-evolution-20261102T043559-jay-flowers].
An optional regex-constrained field accepts older artifacts under the new schema, but validators pinned to the old schema can reject the new field under `additionalProperties: false`; verify the version the live pipeline emits, use the versioned registry to manage skew, and update submission validators, agent output contracts, and consolidation together [schema-evolution-20261102T043559-jay-flowers].
For issue #571, the cited review-verdict schema was v1.0.0 while dispatch actually emitted v2.0.0 [schema-evolution-20261102T043559-jay-flowers].

For every field a requirement makes machine-visible, name its serialized carrier and check every row of the result table, including pass, below-threshold, and fail-open outcomes [observable-quality-20261027T190744-jay-flowers, spec-consistency-20261027T182847-jay-flowers].
The replicator floor initially appeared only in the below-floor message; the correction put it in `CheckResult.Detail` for all three outcome classes and pinned that field in JSON round-trip tests [observable-quality-20261027T190744-jay-flowers, spec-consistency-20261027T182847-jay-flowers].

When sibling tools write files, verify the repository-relative traversal check runs before I/O, the target and parent each get an `lstat` symlink check, and tool-created files and directories use restrictive modes of `0o600` and `0o700` respectively [filesystem-write-safety-20261016T191145-jay-flowers].
Document narrower treatment explicitly: `resolve_clarification` and `mark_task_complete` use injected `writeText` for existing user-owned `spec.md` and `tasks.md`, unlike `write_unleash_summary`, which creates tool artifacts under `.uf/` and applies the full pattern [filesystem-write-safety-20261016T191145-jay-flowers].

### Delta-stacking rules

MODIFIED-delta stacking is one-level absorption and archive-order-fragile: application replaces
requirements by name and `openspec validate` passes regardless of ordering, so a delta drafted against an
older baseline absorbs only the immediately-prior delta's text — no archive order produces the full union
(PR #793: three stacked deltas on one requirement; one order silently drops the classification contract).
Enumerate sibling deltas for the same capability and requirement, base replacement text and the
"Previously:" paragraph on the latest accumulated state, absorb the FULL chain, record the archive-order
constraint in design.md Risks, or prefer all-ADDED deltas (append semantics, order-tolerant).

Match proposal capability names one-to-one with the delta spec directories and verify every “Modified” capability against the existing OpenSpec corpus before review; otherwise archive publishes a capability that cannot be found under the name the proposal advertises [openspec-20261031T135828-jay-flowers].

Standing requirements MUST NOT pin mutable artifact values as eternal assertions ("MUST be 1.1.0" is
falsified by the next coordinated bump). Phrase version changes as change-scoped bump directives or
floors, and keep exact-value checks inside the change's own verification scenario.

Sibling amendments: when one change amends a pending sibling, reconcile ALL of the sibling's artifacts —
proposal, design, specs delta, tasks — and verify "recorded in both changes" claims against its actual
content; a prose claim with no reciprocal artifact is a false anchor that archives permanently. After any
fix round that alters a MUST-level rule, grep both changes' artifacts for the old rule's distinguishing
tokens; numbering-scheme canonicalizations must sweep every consumer.

For repeated protocol text, search separately for the operative clauses, wrapped fragments, and paraphrases before editing; fix or annotate every occurrence in one commit, resync the scaffold mirror byte-for-byte, and record the correction in the associated docs issues [spec-authoring-20261026T214959-jay-flowers].
Mirror equality only checks the command and its embedded copy, not independent repetitions in the proposal, design, tasks, or delta [spec-authoring-20261026T214959-jay-flowers, spec-authoring-20261026T214126-jay-flowers].
If implementation discovers a necessary parsing exception, back-port it to the pending requirement and design rule, not only the code, tests, command prose, and CHANGELOG: empty stdout plus a “no checks reported” stderr marker at exit 1 was deliberately treated as passing but was left out of FR-013 and design D4 [openspec-20261030T010349-jay-flowers].
When review corrects an output format, correct the spec and task text that pinned the old format in the same iteration; adding `Fixes: #851` to the CHANGELOG without updating its pinned closing-line format left the original omission ready to recur [spec-authoring-20261028T202238-jay-flowers].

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

In unbound-force/meta, start each delta with the MP-014 allocation header (allocated range, reserved range, and sibling capability locations), and open every requirement body with `**ID: XX-FR-NNN** This requirement MUST be satisfied.` [spec-authoring-20261102T200848-jay-flowers].
Check the delta directory for `FR-`, `ID: `, and `capability:` at review time; adding IDs after archive runs afoul of MP-002's no-renumbering rule [spec-authoring-20261102T200848-jay-flowers].
When converting an orphan MODIFIED requirement to ADDED, plan the FR allocation first and rerun `openspec validate --strict` with the ID line present: the roughly 500-character description budget applies to ADDED, not MODIFIED, and any unavoidable omission should be an explicit convention-pack exception in `design.md` rather than an unexplained missing ID [spec-governance-20261101T174942-jay-flowers].

For a new capability's first FR allocation, state the reserved continuation explicitly in the MP-014 header comment alongside the allocated range and sibling-capability locations, for example, “AFC-FR-005+ reserved for future changes of address-feedback-checkout” [spec-authoring-20261109T202729-jay-flowers].
Check the rule rather than copying the nearest merged delta: several precedents have no header, and the newest precedent reviewed omitted the reserved-range line [spec-authoring-20261109T202729-jay-flowers].

Deltas mandating new tool-call steps need failure-mode scenarios, not just happy paths: bounded-retry
guidance for side-effect-free calls, explicit degradation (proceed with authoritative data, mark fields
unavailable, record the gap) for unavailable sources. Prose exclusions are unenforceable when the mandated
detector's grammar cannot distinguish the excluded class (issues and PRs share one number space) — pin the
real behavior, including collision outcomes, with a scenario or test; only a pinned scenario makes the
outcome a contract.

Inside a never-block flow, a fail-closed THEN clause must say whether it blocks the caller or skips only the component and takes a fallback; classify configuration validation explicitly rather than leaving it between structural and runtime failure [spec-authoring-20261101T011201-jay-flowers].
The model-matrix literal-API-key and non-loopback-endpoint scenarios left both readings open, while the unset-environment-variable scenario explicitly skipped the engine and used static fallback [spec-authoring-20261101T011201-jay-flowers].

Governance changes spanning repo-local artifacts and scaffold-embedded mirrors must keep scaffolded
sources self-describing: repo-local packs and skills do not ship via uf init, so rule-ID citations dangle
downstream. Reconcile spec/learning contradictions before merge (amend overstated guards — "drift would
surface as a tsc failure" against tsc-silent drift — or add supersession notes). When a fix extracts one
procedure into a tested tool, sweep sibling procedures in the same requirement — partial extraction
leaves the class unenforced.

Before writing a governance scenario, verify that the loaded artifacts provide the concrete exit variant, the command step that recognizes the finding type, and the field or artifact that records the decision; naming “pause-and-exit” or “the existing human-judgment gates” does not establish that those mechanisms exist [spec-authoring-20261120T170601-jay-flowers].
Without a decision record, “resolves only through the recorded governance decision” is unobservable and “while unresolved” has no defined endpoint [spec-authoring-20261120T170601-jay-flowers].
In `uf.review-council`, per-finding override recording exists only in the Spec Review Mode gate, not in the Code Review Mode fix loop (steps 4-5), so a CODE-mode governance finding needs a recording surface named in the spec or built by a task [spec-authoring-20261120T170601-jay-flowers].

Before marking verification complete, check behavioral MUSTs against the tool's current behavior and search both co-shipped learning files and the knowledge store; a verified observation that falsifies a claim blocks merge even if the verification task is checked [spec-authoring-20261026T212609-jay-flowers, spec-authoring-20261026T213454-jay-flowers].
On PR #839, the change claimed delegated human gates surfaced directly, while its own learning recorded 30-minute timeouts at question gates that delegated children could not surface [spec-authoring-20261026T212609-jay-flowers, spec-authoring-20261026T213454-jay-flowers].
State the observed timeout behavior and blocked/pause-relay handling, record any remaining runtime gap as a named follow-up, and reconcile the command, byte-identical mirror, delta, design, proposal, tasks, and CHANGELOG before archive [spec-authoring-20261026T213454-jay-flowers].

### Task execution and documentation gates

Under this repository's task execution contract, non-`[P]` tasks run sequentially before the phase's `[P]` group; if a sequential task consumes a same-phase parallel task's output, remove the producer's `[P]` marker and list it first, or fold the dependent work into the producer [spec-authoring-20261028T172744-jay-flowers].
When sibling tasks say “apply the same pattern,” explicitly inherit all components or enumerate them all, including capture prose, parameter forwarding at every call site, retry instructions, and failure reclassification; partial lists look exhaustive to parallel workers and can narrow the tests as well as the implementation [openspec-20261030T194934-jay-flowers].
In `forward-aggregate-correlation-id`, the shorthand omitted the design's permanent-failure reclassification from the sibling-file tasks [openspec-20261030T194934-jay-flowers].

Build documentation-gate classifications from the complete user-facing inventory: input contracts, output fields, command prose, and configuration schema changes, including optional scaffold-deployed fields with code defaults [spec-authoring-20261028T172747-jay-flowers].
In `derive-per-run-timeout`, task 8.3 omitted the RD-FR-009 fields `per_run_timeout_ceiling_seconds` and `per_run_timeout_tiers`, leaving an exemption rationale free to overlook the configuration surface [spec-authoring-20261028T172747-jay-flowers].
Put a Documentation impact block in the proposal and task each surface: CHANGELOG entry, targeted docs section by its existing heading, an AGENTS.md/README.md update or explicit no-change assessment, and both the in-repo and website documentation issues with PR-body linkage [spec-authoring-20261102T033335-jay-flowers].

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
