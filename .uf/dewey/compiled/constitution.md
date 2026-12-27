---
tier: draft
compiled_at: 2026-12-27T23:14:04Z
compiled_by: dewey-distill-auto
sources:
  - shield-constitution-from-force-20260814T213259-jay-flowers
  - constitution-alignment-20261012T000225-jay-flowers
  - constitution-amendment-20261014T123136-jay-flowers
  - constitution-alignment-20261015T234402-jay-flowers
  - constitution-alignment-20261015T234407-jay-flowers
  - constitution-check-20261015T234410-jay-flowers
  - constitution-20261020T001445-jay-flowers
  - constitution-alignment-20261022T180739-jay-flowers
  - constitution-20261023T171911-jay-flowers
  - constitution-alignment-20261102T024329-jay-flowers
  - constitution-check-20261028T142736-jay-flowers
  - constitution-governance-20261102T000209-jay-flowers
  - constitution-governance-20261102T052138-jay-flowers
  - openspec-20261019T134424-jay-flowers
  - openspec-20261028T142726-jay-flowers
  - openspec-20261030T194932-jay-flowers
  - spec-review-20261028T142730-jay-flowers
  - spec-workflow-20261030T194924-jay-flowers
  - constitution-compliance-20261110T234802-jay-flowers
  - openspec-20261105T183454-jay-flowers
  - openspec-governance-20261105T183500-jay-flowers
  - scaffold-ownership-20261102T040935-jay-flowers
  - issue-triage-20261102T030019-jay-flowers
  - issue-triage-20261102T052132-jay-flowers
  - issue-triage-20261102T052140-jay-flowers
  - issue-triage-20261102T052511-jay-flowers
topic: constitution
synthesis_model: gpt-6.2-sol
---

# Constitution

## Current State (October 2026)

### Version and Principles

- Org constitution is **v1.4.0**, amended 2026-10-14, with **six principles**: I Autonomous
  Collaboration, II Composability First, III Observable Quality, IV Testability,
  V Security by Default (added v1.3.0), VI Deterministic Execution (added v1.4.0).
- Every OpenSpec proposal's Constitution Alignment section MUST assess all six principles;
  the Compliance Review gate requires verification against "all active org principles".
  Re-derive the assessment from the current constitution version on every amendment — never
  from memory or a peer proposal's shape.
- Derive the proposal’s alignment section and its implementation-time verification task from the active constitution at authoring time, and verify the full set again at each planning phase; the gate is incomplete even if the omitted assessments would have passed [constitution-check-20261028T142736-jay-flowers, openspec-20261030T194932-jay-flowers, spec-workflow-20261030T194924-jay-flowers].
- Verification recipe: grep the active `.specify/memory/constitution.md` for `^### [IVX]+\.`
  headings to get the current principle count and names, then diff against the proposal's
  Constitution Alignment headings before treating the gate as complete. Record the
  constitution version next to the check so staleness is detectable later.
- Enumerate the exact Core Principles headings from the referenced version of `.specify/memory/constitution.md` before writing any Constitution Alignment assessment, including for retroactive governance records; workflow duties and other constitutional themes do not count as principles [openspec-20261105T183454-jay-flowers, openspec-governance-20261105T183500-jay-flowers].
- Principle VI PASS claims require concrete evidence, not assertions: ground each PASS in
  the documented mitigation (identical enforcement command, checked-in values, absorbing
  margins, CI as platform confirmation) rather than denial that a risk exists. Reviewers
  should diff every PASS justification against the change's design risk register for
  contradictory overclaims.
- Before approving a Principle VI tool-extraction issue that names a config file as its data source, read the file and check that the example inputs match its keys or scopes, that the proposed return cardinality matches the data, and that the issue prose and acceptance criteria agree on where the tool gets its data [issue-triage-20261102T030019-jay-flowers]. Constants in code need drift-detection tests against the canonical file, whereas runtime reads need missing- and malformed-file fixture tests [issue-triage-20261102T030019-jay-flowers].
- In unbound-force #672, the proposed `resolve_domain_owner` examples (architecture, testing, operations) were not scopes in `.uf/reviewer-capabilities.yaml`, which lists security, cli-ux, test-quality, documentation, ci-cd, dependencies, and standard [issue-triage-20261102T030019-jay-flowers]. Six of the seven scopes mapped to multiple agents despite the proposed single-agent return, and the issue prose called for code constants while the acceptance criteria called for runtime manifest reads [issue-triage-20261102T030019-jay-flowers].

### Hero Alignment and Supremacy

- Hero and site constitutions **extend** the org constitution; the org constitution
  **prevails on cross-cutting concerns** (Hero Constitution Alignment rule, v1.4.0).
- When porting a proposal across sibling repos, remap its Constitution Alignment section to the consuming repo’s constitution and verify the principle names, not just the count [openspec-20261019T134424-jay-flowers].
- The Unbound Force meta repo is governed directly by the org constitution, not by a hero’s four-principle set; same-subsystem proposals such as `fix-review-dispatch-recovery` and `fix-review-dispatch-correlation-release` show the full assessment, but the active constitution remains the source of truth [openspec-20261030T194932-jay-flowers].
- Principle II guarantees independent installability for heroes, not personas: Gaze, Dewey, Replicator, and uf are separately installable binaries, while Cobalt-Crush, Mx-F-coach, and constitution-check are agent files deployed by `uf init` [constitution-governance-20261102T052138-jay-flowers].
- Issue #559 quotes agent-level language from `VISION.md`; the lack of persona-selection granularity beyond `--divisor` is real, but it is not a failure of the constitution’s hero-installability requirement [constitution-governance-20261102T052138-jay-flowers].
- Check current behavior rather than relying on an issue’s line numbers or flag counts: issue #559 cited `scaffold.go` L478/L1422 rather than L785/L1881 and counted three `uf init` flags rather than five, but `--stealth` and `--check` are not persona-selection flags [constitution-governance-20261102T052138-jay-flowers].
- Verify composability independently at three layers: runtime coupling, install-time granularity, and shared-contract coupling [issue-triage-20261102T052140-jay-flowers]. At runtime, `cobalt-crush-dev.md` and the `divisor-*` agent files show that personas degrade gracefully when peers are absent by using Dewey/Grep fallbacks [issue-triage-20261102T052140-jay-flowers]. At install time, verify the persona carve-out in the flag registration in `cmd/unbound-force/main.go` and the bundle-only design against the `specs/006-cobalt-crush-architecture` plan’s “no separate install step” wording [issue-triage-20261102T052140-jay-flowers]. At the shared-contract layer, the severity, default, ci, content, review-voice, and meta-prompt convention packs supply vocabularies used by two consumers and are co-deployed unconditionally via `alwaysDeployedPacks` in `internal/scaffold/scaffold.go` [issue-triage-20261102T052140-jay-flowers]. Search for the relevant symbols or flag registrations rather than relying on cited line numbers, and treat stale citations or flag inventories as corrections, not grounds to reject a claim whose underlying mechanism still exists [issue-triage-20261102T052132-jay-flowers, issue-triage-20261102T052140-jay-flowers].
- The website repo's constitution is now the scaffold-default org-style document
  (Autonomous Collaboration, Composability First, Observable Quality, Testability, Security
  by Default); the old website principles (Content Accuracy, Minimal Footprint, Visitor
  Clarity) survive only in historical spec artifacts.

### Inter-Hero Provenance

- Principle I’s Envelope MUST applies to inter-hero interchange artifacts, not a hero’s primary standalone output [issue-triage-20261102T052511-jay-flowers]. Principle III requires provenance content—producer, version, timestamp, and input context—but does not mandate field names, and registered-schema conformance is a SHOULD [issue-triage-20261102T052511-jay-flowers].
- Treat divergent provenance vocabularies in the uf Envelope (`internal/artifacts/artifacts.go`), Gaze Metadata (`gaze/internal/taxonomy/types.go`), and Dewey search-result fields as an enhancement, not a bug: the divergence is a documented, deferred SHOULD-level gap [issue-triage-20261102T052511-jay-flowers]. Spec 002 hero-interface-contract research called Gaze’s non-envelope report output “a known gap, not a blocker” and deferred adoption until Spec 009 formalized the schemas [issue-triage-20261102T052511-jay-flowers].
- When reviewing a proposed shared provenance header, check that it covers every Principle III requirement, including branch and commit as input context, and reuses Envelope names such as `schema_version` rather than introducing synonyms such as `format_version` [issue-triage-20261102T052511-jay-flowers].

### Amendment Path

- Amendments are exempt from the spec-workflow prerequisite but retroactively documented;
  they route through governance review, not ad-hoc edits.
- Split issues that bundle a CLI or agent enhancement with a constitutional amendment even when both address the same concern, as in unbound-force #559’s persona-level `uf init` flags and Principle II rewording [issue-triage-20261102T052132-jay-flowers]. The code change follows the spec workflow required for agent and CLI changes by `AGENTS.md`, while the amendment goes through governance PR review with explicit semver classification and mandatory hero-constitution alignment review [issue-triage-20261102T052132-jay-flowers]. Reviewers decide whether a rewording is a PATCH clarification or a MAJOR redefinition of a MUST, and the alignment review must account for downstream principles that cite the org wording, including Dewey Principle I and Replicator Principle II on Composability First [issue-triage-20261102T052132-jay-flowers].
- `shield-constitution-from-force`: agent sessions must not weaken constitution MUST rules
  under review pressure. The constitution file is protected from scaffold force-overwrites
  via a dedicated `isNeverOverwrite` classification, separated from `isToolOwned`
  (council-approved 2026-08-14; exact-string comparison is safe because `relPath` comes
  from `fs.WalkDir` on `embed.FS`, a binary-controlled input).
- On 2026-10-01, the maintainer confirmed in #585 that `uf init --force` intentionally skips `.specify/memory/constitution.md` and accepted Option B: keep the protection and replace the misleading “use --force to overwrite” hint with a message that distinguishes permanently protected governance files from force-overwritable user-owned files, such as “protected (governance file, not overwritten)” [scaffold-ownership-20261102T040935-jay-flowers]. Option A (remove the protection) and Option C (add a dedicated reset flag) were declined [scaffold-ownership-20261102T040935-jay-flowers].
- Amendments adding a principle MUST sweep the constitution body AND README for hard-coded
  counts and enumerations in the same change — the SYNC IMPACT REPORT covers only the
  comment block. Grep ordinal count words ("four", "five", "six") and re-enumerate every
  principle list.
- An issue’s “Agreed decisions” section can carry a stale count into a forked OpenSpec schema: Decision 2 in issue #713, filed 2026-10-13 for the OpenSpec 1.14.1 upgrade, would change the unbound-force `schema.yaml` proposal instruction from “all three org constitution principles” to four, matching hero constitutions but not the six-principle org constitution [constitution-alignment-20261102T024329-jay-flowers].
- When implementing count-bearing fixes agreed before or during an amendment, recheck `.specify/memory/constitution.md` and prefer count-free wording such as “all org constitution principles” or derive the list at runtime from Core Principles [constitution-alignment-20261102T024329-jay-flowers].

### Known Gaps

- The stale four-principle enumeration is in `.opencode/agents/constitution-check.md`, at lines 43, 95, 99, and 108; issue #824 misattributes it to the nonexistent `.opencode/commands/constitution-check.md`, while `uf.constitution-check.md` is a thin orchestrator that delegates to the agent and contains no principle list [constitution-governance-20261102T000209-jay-flowers].
- Fix the canonical agent and sync its tool-owned mirror at `internal/scaffold/assets/opencode/agents/constitution-check.md`; embedded assets must match their canonical sources [constitution-governance-20261102T000209-jay-flowers].
- The durable fix under Principle VI and determinism pack DE-001 is to derive the principle list from the constitution at check time, not replace one hard-coded count with another [constitution-governance-20261102T000209-jay-flowers].
- Stale-template trap: proposals patterned on pre-amendment peers inherit a four-principle
  (I-IV) assessment shape; the newest principle is often the one a change most directly
  exercises.
- The #585 wording fix should sweep the CLI skip message, the `--force` help text (“Overwrite all existing files”), and the `docs/architecture` ownership-model note (“Use `--force` to overwrite all files regardless of ownership”) together [scaffold-ownership-20261102T040935-jay-flowers]. The website’s `developer.md` File Ownership Model also needs to account for the never-overwrite governance class; it currently documents only tool-owned and user-owned files [scaffold-ownership-20261102T040935-jay-flowers].

### Quick-Tier Conflict Resolution

- On a `quick/<name>` security-fix branch without spec artifacts, put the written Conflict Resolution justification for interim instruction prose in the CHANGELOG entry or PR body, because the rule’s named locations (“the relevant spec or plan”) do not exist [constitution-compliance-20261110T234802-jay-flowers].
- Record the explicit Principle V/VI trade-off (close the injection path now with interim instruction prose because the linked issue prescribed that approach), reference the tracked tool-extraction follow-up, and name its DE-007 seam layers: registration surface, documented output shape, and round-trips [constitution-compliance-20261110T234802-jay-flowers].
- PR #1024’s `triage-issue-heredoc` entry recorded only the mechanical change (+24/-14 instruction delta per DE-004), not the trade-off [constitution-compliance-20261110T234802-jay-flowers]. Without a written record, an interim mitigation can become the default and leave commands addressing the same vulnerability class with different mechanisms, as in #1007 (tool-routed `uf.address-feedback.md`) versus #1011 (prose-choreographed `uf.triage-issue.md`) [constitution-compliance-20261110T234802-jay-flowers].
- The written record is necessary but does not waive extraction: the determinism pack has no deferral clause for new or modified instructions, so the record accompanies tool extraction rather than replacing it [constitution-compliance-20261110T234802-jay-flowers].

## History

- **2026-08-14 — shield-constitution-from-force**: review council unanimous APPROVE
  (5 Divisor agents; 1 MEDIUM auto-fixed, 2 LOW); Architect scored 9/10 for the
  isToolOwned/isNeverOverwrite separation. Established the constitutional-shielding rule.
- **v1.3.0 — Principle V added (Security by Default)**: four-principle assessments became
  governance gaps; first found 2026-10-12 when templates and habits still assessed only
  I-IV (e.g., finale-token-reduction, created 2026-10-12).
- **2026-10-14 — v1.4.0 (1.3.1 → 1.4.0, Principle VI Deterministic Execution)**:
  amendment-sweep requirement discovered — Hero Constitution Alignment said heroes "MAY
  add principles beyond the five org principles" (stale once VI landed), and README.md
  still enumerated four while the live constitution had five.
- **2026-10-15 — drift cluster**: persist-unleash-summary, created one day post-amendment,
  assessed only I-IV although its design substantively addressed VI via tool extraction.
  Reliable pattern: a dedicated verification task enumerating I-VI
  (unleash-direct-review-dispatch task 7.1) plus a proposal section covering all six.
- **Cross-repo template drift**: PR #752’s `gaze-ai-report` proposal copied the four principles from Gaze v1.3.0 (Accuracy, Minimal Assumptions, Actionable Output, Testability) via `reusable-gaze-ai-report`, so it assessed the wrong governing document even though the work complied with all six org principles [openspec-20261019T134424-jay-flowers].
- **2026-10-20**: six-principle enumeration restated; Principle VI is often the strongest
  PASS to cite (emitter/validator unification is exactly Deterministic Execution) —
  omitting it forfeits the change's best alignment citation.
- **2026-10-22 — evidence rule**: ts-plugin-coverage-gate's Principle VI PASS ("same-commit
  coverage measurement is deterministic...") was contradicted by design.md's documented
  cross-platform V8 coverage divergence (macOS local vs ubuntu-latest CI — the class that
  forced a 0.5 epsilon in ci_crapload.yml) absorbed by a 1.18-point margin.
- **2026-10-23 — persistent drift**: rebase-upstream-before-push, nine days post-amendment,
  still assessed only I-IV while its design D2 cited the determinism gate as rationale for
  in-tool fetch (contrast: seam-verification assessed V and VI explicitly). The
  highest-risk window is the days just after an amendment.
- **2026-10-25 audit**: website constitution confirmed replaced by the scaffold-default
  org-style document; constitution-check.md's four-principle enumeration remains the
  known open gap.
- **2026-10-28 — incomplete gate record**: `derive-per-run-timeout` omitted V and VI from both its proposal and verification task, even though both assessments would have passed [constitution-check-20261028T142736-jay-flowers, spec-review-20261028T142730-jay-flowers].
  The repo’s earlier `unleash-deterministic-tools` decision D11 already cited VI, and replacing prose-mediated configuration copying with deterministic tool-layer functions was a strong alignment argument [spec-review-20261028T142730-jay-flowers].
- **2026-10-30 — drift propagated into tasks**: `forward-aggregate-correlation-id` omitted V and VI from its proposal and from task 5.4 in `tasks.md`, even though VI was directly relevant to adding instruction prose to commands [spec-workflow-20261030T194924-jay-flowers].
- **Retroactive record with mislabeled principles**: In round 3 of PR #948, `retroactive-push-skill-contracts` listed Deterministic Execution twice and promoted Spec-Driven Development, Review Council Authority, and Knowledge Preservation into principle headings, leaving Composability First, Observable Quality, Testability, and Security by Default unassessed [openspec-20261105T183454-jay-flowers, openspec-governance-20261105T183500-jay-flowers]. The cited precedent, `accept-variantless-parent-model`, used the correct six headings, and the mislabeling became a review finding in the very record written to discharge a governance finding [openspec-governance-20261105T183500-jay-flowers].

## Open Conflicts

- **Names of Principles I–IV:** Some records name them Autonomous Collaboration, Composability First, Observable Quality, and Testability [constitution-check-20261028T142736-jay-flowers, openspec-20261030T194932-jay-flowers].
  Another names them Direction, Quality, Prudence, and Transparency [openspec-20261028T142726-jay-flowers].
- **Amendment sequence:** One record attributes the addition of both V and VI to v1.4.0 on 2026-10-14 [openspec-20261030T194932-jay-flowers].
  Another records that V was added in v1.3.0 and VI in v1.4.0 [constitution-governance-20261102T000209-jay-flowers].
- **Scaffold force semantics:** FR-003 in `openspec/changes/fix-constitution-scaffold/specs/scaffold-constitution` says the constitution is user-owned and force mode overwrites it (Option A) [scaffold-ownership-20261102T040935-jay-flowers]. The maintainer’s #585 comment is the direct decision record for keeping protection and changing the message (Option B), and shipped code was verified during #649 triage in 2026-11 to evaluate `isNeverOverwrite` before the force branch [scaffold-ownership-20261102T040935-jay-flowers]. Amend or supersede the conflicting change artifact before the message fix lands so the spec and shipped behavior agree [scaffold-ownership-20261102T040935-jay-flowers].
