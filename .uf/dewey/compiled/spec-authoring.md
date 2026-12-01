---
tier: draft
compiled_at: 2026-12-01T21:36:54Z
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
topic: spec-authoring
synthesis_model: gpt-6.2-sol
---

# Spec Authoring

## Current State (November 2026)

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

Verify rendered variants, enum members, and status codes against the implementation before transcribing
them. `format_unleash_exit` shipped eleven variants, not eight: the spec inventory omitted
`tier-routing-dirty-tree`, `tier-routing-missing-tooling`, and `planner-failure`. Heading-based recognition
tolerated the stale list, but a task copying it into command docs would publish the error.
[spec-authoring-20261026T153201-jay-flowers]

Compare counts and their underlying lists across proposal, design, tasks, and specs. Compare summaries
of fallback contracts against what the fallback actually enumerates, including error text. In
port-uf-rebase-pr, “six phases” disagreed with the nine-step lists; a line break hid the phrase from
single-line grep even though the change's working-tree inventories were accurate.
[spec-authoring-20261028T173424-jay-flowers]

For a rewrite, enumerate the existing function's full return-path set before defining an exhaustive
disposition vocabulary. Map each outcome to the new contract and its tests, or explicitly decide to drop
it. The `ensureGitignore` replacement listed `created`, `upgraded`, `unchanged`, and `skipped` but omitted
the existing `failed` outcome and detail for read and write errors.
[spec-authoring-20261102T013529-jay-flowers]

Use the subsystem's exact machine-readable vocabulary rather than prose synonyms. RD-FR-031's
“completed, failed, skipped” obscured the run store's `success` name and the distinction among `skipped`,
`budget_skipped`, `limit_skipped`, and `cancelled`. Match shared-type comments to the requirement's scope
too: if only recovery records warnings, do not imply that all settled records do unless dispatch also
populates them.
[spec-conventions-20261028T174455-jay-flowers, spec-conventions-20261029T155626-jay-flowers]

Generated instructions should tell readers to enumerate the canonical source rather than hardcode a
count. The OpenSpec schema said three constitution principles, the config listed four, and the live
v1.4.0 constitution held six. Issue #713 repeated the config's four when the constitution already had
five. Point instructions at `.specify/memory/constitution.md` and recheck any retained counts on
regeneration or generator upgrades.
[openspec-integration-20261102T024331-jay-flowers]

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

In alternatives analysis, survey all existing implementations, name the closest candidate, and explain
the semantic divergence for each plausible reuse option. For version parsing in
`internal/doctor/checks.go`, check `parseGoVersion`/`checkGoVersion`, `parseVersionParts`,
`parseNodeVersion`/`checkNodeVersion`, `parsePodmanVersion`/`checkPodmanVersion`,
`parseDevPodVersion`/`checkDevPodVersionMin`, and the review plugin's
`parseExactSemver`/`parseSemverComponent`. Replicator design D4 initially missed that last strict
three-part parser. The amended design justified `parseVersionTriple` without a behavior change:
the strict parser anchors a single line, rejects leading zeros, and uses `uint32` bounds with an
error return; the floor parser extracts a token after a keyword in `git describe` output, strips
suffixes, accepts padded cores, and uses `int` components with a fail-closed `ok` result. An
undocumented duplicate is a DRY finding; a factual survey can establish that keeping both is intentional.
[doctor-architecture-20261027T182837-jay-flowers, design-documents-20261027T190727-jay-flowers]

Verify verbatim quotes byte-for-byte and resolve cited paths from the repo root before publishing a
governance or supersession record. The gitignore proposal transcribed a marker's em dash as `--`,
and the design cited `specs/gitignore.md` instead of the archived path
`openspec/changes/archive/2026-04-28-gitignore-init/specs/gitignore.md`.
[spec-authoring-20261102T013537-jay-flowers]

Repeat the citation check against the final working tree for newly added `.uf/dewey/learnings/*.md`,
after implementation renames settle. Check test names, functions, task IDs, paths, and what the tests
actually assert. In init-override-stubs-gitignore-sync, the learning cited a planned test and task 5.2;
the shipped `TestGitignoreBlock_RepositoryManagedRegionMatchesCanonical` was task 2.3 and uses
`extractManagedRegion` to check byte-for-byte equality. Task 5.2 instead pinned
`TestPluginPackageInputs_GitignoreTracksCanonicalInputs` to the shared `opencodeGitignore` constant.
[learning-hygiene-20261102T055932-jay-flowers]

### Contract and scenario coverage

For a closed contract, audit in both directions: each MUST clause needs a scenario and a task
verification row, and each enforced schema or implementation constraint needs an FR home. Anchor numeric
bounds in the requirement before writing boundary rows, then compare those rows with the schema and
shipped starter inputs. Model-matrix delegation left `agents` clauses without scenarios and put
the `agent_timeout_ms` cap of 1,800,000 and the `classifier.llm.request_timeout_ms` cap of 180,000 in
the schema and task rows but not the requirements. A blanket schema-parity clause did not close those
gaps. See Open Conflicts for the reported `agents` lower bound.
[spec-authoring-20261101T011203-jay-flowers, spec-authoring-20261101T011206-jay-flowers]

Partition enumerated variants by the behavior that matters to the next step and pin at least one
Given/When/Then scenario per class. For PR #839, a mid-pipeline checkpoint did not prove that pre-branch
`/uf.unleash` exits could resume: dirty-tree and missing-tooling exits occur before a feature branch
exists, and routing checkpoints only on success. A pre-branch rerun starts on main and must carry the
work-item description and issue refs again; otherwise the child may ask a question the parent cannot
surface. Define phrases such as “no routing context” inline so they cannot be read as dropping that
work-item context.
[spec-authoring-20261026T214120-jay-flowers, spec-authoring-20261026T214126-jay-flowers]

When a never-block flow contains a fail-closed rule, name the failure surface in the scenario's THEN:
does the error block the calling operation, or reject only the component and trigger fallback? Give
engine-config validation its own place in the failure taxonomy when structural and runtime categories
do not cover it. In model-matrix delegation, the literal `apiKey` and non-loopback endpoint scenarios
left that distinction ambiguous; the unset-env-var scenario explicitly skipped the engine and used
static fallback.
[spec-authoring-20261101T011201-jay-flowers]

Name the serialized carrier for each machine-visible value in each outcome. Put governing values in
a dedicated structured field rather than failure-only prose, and compare every result-table row and
round-trip test with the required field list. For the replicator floor, a below-floor message alone
did not meet the JSON contract for detected version, floor, and severity. The fix carried the floor
in `CheckResult.Detail` on pass, below-floor, and fail-open outcomes and pinned it in round-trip tests.
[observable-quality-20261027T190744-jay-flowers, spec-consistency-20261027T182847-jay-flowers]

For sibling filesystem writers, audit the write policy per destination. The established pattern for
tool-created `.uf/` artifacts is a `resolveRepoRelative` guard before I/O, `lstat`-based symlink refusal
on the target and its parent, and restrictive modes (`0o600` files, `0o700` directories).
`write_unleash_summary` applies all three. `resolve_clarification` and `mark_task_complete` use injected
`writeText` dependencies without the symlink and mode checks; document that narrower policy as applying
to existing, user-owned `spec.md` and `tasks.md`, not to new `.uf/` writers.
[filesystem-write-safety-20261016T191145-jay-flowers]

### External and artifact schemas

Verify external CLI fields against the installed tool at spec time. In #895, `uf_finale_ci_poll`
requested `conclusion` from `gh pr checks --json`, but `gh` 2.91.0 exposed `bucket` and `state`, which
host-side `fetch_pr_checks` already parsed. This is the same failure class as uf-fix-ci's nonexistent
`baseRepository` field. Share one external-field mapping across consumers, or use a version-tolerant
parser with a deprecation path; fail closed on unrecognized values. If the public output contract
changes, update its FRs, command prose, and embedded scaffold mirrors together.
[bug-patterns-20261101T213522-jay-flowers]

Trace each external-input boundary to a production validator call. Green validator unit tests prove
the validator works, not that consumers use it. In #561, production `ReadEnvelope` unmarshaled
without calling `ValidateArtifact` or `ValidateBytes`, so the `FindArtifacts` readers also consumed
unchecked envelopes. Before enforcing the schema, reconcile writer/schema mismatches such as #557's
schema-required `context` field emitted with `omitempty`.
[input-validation-20261102T052531-jay-flowers, input-validation-20261102T052534-jay-flowers]

Verify artifact field names against the producer's actual contract, not a prose summary. Issue #739
called the unleash-summary body “camelCase,” but `write_unleash_summary` uses both `change_name`,
`feature_dir`, `review_verdicts`, and `learnings_stored` and `whatWasBuilt`, `howToVerify`, and
`testResults`. If the live tool is unavailable, prefer the explicit field list over a casing label.
[issue-triage-20261102T021511-jay-flowers]

For version-like metadata, check the registered schema descriptions, then the owning spec's field
table, then the writer. In #556, envelope `version` is producer provenance and `schema_version` is
format version; a constant may be correct for the latter but was false provenance in the former.
Spec 002's dynamic Gaze example and shipped `gaze_version` confirmed the distinction. Existing
GoReleaser injection into `main.version` made the fix a wiring change, and the exported
`artifacts.Version` constant had no external consumers. Classify misleading provenance as a
traceability defect, typically medium severity, and verify evidence independently of drifting line
citations.
[issue-triage-20261102T052132-jay-flowers-2, issue-triage-20261102T052140-jay-flowers-2]

Make audit metadata structural rather than relying on prompts or natural-language parsing. For #571,
Divisor's convention-pack IDs belonged in an optional, regex-constrained finding field, not only in
finding prose. Target the schema actually emitted by dispatch (review-verdict v2.0.0, not the cited
v1.0.0), account for older validators rejecting new fields under `additionalProperties: false` via the
versioned registry, and update submission validators, prompt output contracts, and consolidation so the
field is actually populated.
[schema-evolution-20261102T043559-jay-flowers]

Document constitutional tradeoffs around exchange formats. The `uf` envelope, Gaze's `Meta`, and
Dewey's search results use different provenance vocabularies. That creates a tension between
Principle I's Hero Interface Contract requirement and Principle II's composability goal, under which
Specs 015/020/021 keep Dewey optional with three-tier degradation. Verify the structs and look for an
existing spec decision before treating divergence as justified; route cross-repo unification to the
Speckit strategic tier under the AGENTS.md workflow table.
[provenance-20261102T052513-jay-flowers]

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

Check proposal Capabilities entries one-for-one against the delta directories and check each “Modified”
entry against the archived corpus. A proposal-only capability name or a “Modified” entry with no
predecessor creates a phantom inventory. At review time, cite pending siblings under
`openspec/changes/<change>/specs/<capability>/spec.md`; their stable archive location is
`openspec/specs/<capability>/spec.md`, not the numbered Speckit tree. Check all three trees and mark
any intentionally post-archive path as such.
[openspec-20261031T135828-jay-flowers, spec-authoring-20261101T220857-jay-flowers]

In unbound-force/meta, open each delta with the MP-014 allocation header: allocated FR range, reserved
range, and sibling capability locations. Open every requirement body with
`**ID: XX-FR-NNN** This requirement MUST be satisfied.` Grep the delta for `FR-`, `ID: `, and
`capability:` before approval; the omissions in unleash-pipeline-hardening and preflight-project-checks
were cheaply fixable only before archive, given MP-002's no-renumbering rule.
[spec-authoring-20261102T200848-jay-flowers]

When rescuing an orphaned MODIFIED requirement by making it ADDED, allocate the stable ID before
rewriting and rerun `openspec validate --strict`. The roughly 500-character ADDED description budget
includes the ID line, whereas MODIFIED is exempt. Tighten the description rather than silently
dropping the ID; if omission is unavoidable, record the convention-pack exception in design.md.
In accept-variantless-parent-model, the ADDED “Finalization Model Validation” lacked an ID while
the MODIFIED sibling retained `RD-FR-008`.
[spec-governance-20261101T174942-jay-flowers]

### Keeping corrections in sync

Verify behavioral MUSTs against the live mechanism before completing tasks. Search co-shipped learnings
and the Dewey store for observations about each mechanism; treat falsifying evidence as a merge
blocker, not a retrospective aside. PR #839 claimed that human gates surface directly from parented
children, while its own learning recorded 30-minute question-gate hangs. The correction must describe
observed behavior, including delegation timeouts and the blocked/pause-relay path, and record the
runtime gap as named follow-up work. Reconcile the command, byte-identical scaffold mirror, delta
(including removal rationale), design, proposal, tasks, and CHANGELOG before archive; checking a
verification box is not evidence that the comparison happened.
[spec-authoring-20261026T212609-jay-flowers, spec-authoring-20261026T213454-jay-flowers]

Before editing repeated protocol text, search for each load-bearing clause, wrapped fragment, and
paraphrase across changed files and the change directory. Do not treat the reviewer's fix list as
exhaustive. In PR #839, wrapped “routing context” and paraphrased “resumability continues” escaped
a literal search for the rerun instruction. Fix or explicitly qualify every occurrence in one commit,
resync the byte-identical command mirror (`TestEmbeddedAssets_MatchSource`), and record the correction
in the relevant docs issues. The mirror test does not synchronize the delta, design, tasks, or proposal.
[spec-authoring-20261026T214959-jay-flowers, spec-authoring-20261026T214126-jay-flowers]

Back-propagate late implementation carve-outs and corrected artifact formats into their governing
requirements while the change remains mutable. In extend-fetch-pr-review-context, code, tests, command
prose, tool description, and CHANGELOG treated exit 1 with empty stdout and the “no checks reported”
stderr marker as passing, but FR-013 and design D4 still omitted the carve-out. In port-uf-rebase-pr,
adding `Fixes: #851` to CHANGELOG left the spec and task 3.4 pinning the older `(Spec: ...)` and
`(Docs: ...)` format, inherited from a precedent without an `originating_issue`. Correct the rule or
format pin in the same iteration so the archived spec does not reintroduce the defect.
[openspec-20261030T010349-jay-flowers, spec-authoring-20261028T202238-jay-flowers]

### Task execution and documentation gates

In this repository's task template, non-`[P]` tasks run sequentially before the `[P]` batch within a
phase. A sequential task cannot consume an artifact from a later parallel task in that phase. Remove
`[P]` from the prerequisite and put the pair in dependency order, or fold the dependent work into
the prerequisite task. After splitting or reordering phases, recheck proposal task references,
including comments and Impact bullets: model-matrix-scaffold-deployment still cited 5.4 for docs
filing after it moved to Bookkeeping task 6.1.
[spec-authoring-20261028T172744-jay-flowers, spec-authoring-20261101T210120-jay-flowers]

If sibling-file tasks say “apply the same pattern,” enumerate every component or explicitly delegate
all components of the primary task. A partial parenthetical reads as the full scope for implementers,
parallel workers, and contract tests. In forward-aggregate-correlation-id, the inventory needed capture
prose, parameter pass-through at every call site, retries, and D5's permanent-failure reclassification
from RD-CF-001; tasks 2.2–2.4 omitted the reclassification.
[openspec-20261030T194934-jay-flowers]

Derive the docs-issue-versus-exemption decision from the full user-facing inventory: inputs, output
fields, command prose, and configuration schema changes. Optional fields with defaults are still
user-facing when shipped through deployed or embedded matrices. Derive-per-run-timeout task 8.3
omitted `per_run_timeout_ceiling_seconds` and `per_run_timeout_tiers` from that assessment; checking
schema deltas catches omissions that a tool-behavior summary misses.
[spec-authoring-20261028T172747-jay-flowers]

Use an Impact “Documentation impact” block and matching tasks to account for the CHANGELOG, targeted
`docs/` heading, any AGENTS.md/README.md updates or explicit no-change assessment, and the in-repo and
website documentation issues under the respective docs gates. Task the PR-body links as well.
Host-fallback-provenance demonstrates the pattern with precedent pairs #778 ↔ website#316 and
#891 ↔ website#360.
[spec-authoring-20261102T033335-jay-flowers]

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

## Open Conflicts

- **Model-matrix `agents` lower bound.** One iteration-4 account lists a 1–32 agent-pin count among
  undocumented bounds enforced by the Zod schema.
  [spec-authoring-20261101T011203-jay-flowers]
- **Model-matrix `agents` lower bound, landed-schema account.** The other iteration-4 account says
  the landed schema enforced only a maximum of 32, accepted `agents: {}`, and had to load the
  tracked starter matrix with empty `agents`; task 2.5, not the landed schema, specified rejecting
  zero pins.
  [spec-authoring-20261101T011206-jay-flowers]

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
