---
tier: draft
compiled_at: 2026-12-01T21:25:12Z
compiled_by: dewey-distill-auto
sources:
  - governance-20261014T123131-jay-flowers
  - governance-20261014T151521-jay-flowers
  - governance-20261014T151535-jay-flowers
  - security-gate-delegation-20261014T220250-jay-flowers
  - principle-vi-evidence-20261015T020323-jay-flowers
  - gatekeeping-20261016T195913-jay-flowers
  - gatekeeping-20261016T195917-jay-flowers
  - gatekeeping-20261019T022432-jay-flowers
  - gatekeeping-20261019T111057-jay-flowers
  - gatekeeping-20261019T153511-jay-flowers
  - gatekeeping-20261019T161132-jay-flowers
  - gatekeeping-20261020T170535-jay-flowers
  - gatekeeping-20261020T170544-jay-flowers
  - ci-governance-20261020T170549-jay-flowers
  - coverage-governance-20261022T192847-jay-flowers
  - gatekeeping-20261022T192853-jay-flowers
  - gate-integrity-20261102T033528-jay-flowers
  - gate-integrity-20261102T041749-jay-flowers
  - gatekeeping-20261028T174501-jay-flowers
topic: gatekeeping
synthesis_model: gpt-6.2-sol
---

# Gatekeeping

Originally compiled 2026-10-25 from 16 learnings (2026-10-14 to 2026-10-22); source: AGENTS.md Behavioral Rules, Gatekeeping.

## Current State (November 2026)

### The Protected Set

- AGENTS.md Gatekeeping rule: MUST NOT modify quality or governance gates — coverage thresholds, CRAP scores, severity definitions, CI flags, agent settings, constitution MUST rules, review limits, workflow markers, and pinned dependency versions. Violations are CRITICAL severity.
- Agents MUST report and stop when exception conditions are missing or a change would weaken, bypass, or disable a gate. The human is the final gate authority: agents report and stop; the human decides.
- Concrete protected values include npm runtime pins (`@opencode-ai/plugin`), GitHub Action `uses:` SHA pins, coverage floors (`.opencode/vitest.config.ts`, `coverage-gate.json`), and review-matrix values (`per_run_timeout_seconds`).

### Lockstep Records

- A protected value is a record set, not a number. A pin bump must move every record together: manifests (`package.json`), scaffold mirrors, exact-version test constants (`scaffold_test.go`), the AGENTS.md Technology Stack (plus the Node engine floor), and mandating spec MUSTs such as SC-FR-003 “Reproducible Plugin Dependencies.” The lockfile and its rollback baseline hashes left the record set when `stop-shipping-plugin-lock` stopped shipping the lock; provenance now rides the manifest pins and `plugin-package-provenance.json`.
- Reconcile spec mandates via a MODIFIED requirement anchored to the unarchived predecessor’s text (supersession reconciliation on archive). Moving only test constants and AGENTS.md leaves the spec MUST contradicted by manifests and testdata; the stale pin flows into baseline specs when the change archives.
- Pins stay exact and immutable — never a mutable tag or name-addressed ref. The process conditions (rationale, verification, rollback, validation, commit scope), not the pin format, are the gate.

### Staged Override Posture

- Classify the finding HIGH at spec-review time, before disposition, when the council verdict is the remaining gate; classify it MEDIUM after a documented human override (approver, date, rationale, rollback, scope).
- Before accepting an override, verify that (1) human authorization is documented in-repo in the design, proposal, and CHANGELOG, alongside the overridden council verdict; (2) every enforcement gate still enforces at the new value and all records moved together; (3) the value remains exact and immutable; and (4) rollback and reproducible validation evidence exist. Then classify the unsatisfied exception condition MEDIUM, naming PR review and CI approval as completing conditions.
- Re-flagging HIGH after an override contradicts the governance model; silence erases the audit trail. With a standing override, the maintainer records REQUEST CHANGES as the TERMINAL verdict for spec and code review and proceeds: another review cannot change the verdict while the override stands. The per-finding human decision gate (recommendations before fixing) keeps the override legitimate: fix every other finding; override only the declared item.
- Maintainer posture: declare the change and move every gate openly. Declare scope in the proposal and design, deriving it from the lock diff and calling out new packages; move every record, document rollback, and run the local verification suite (audit, engine floor).

### Authorized Strengthening Path

- Flag weakening without documented human authorization. Strengthening through a full spec-workflow governance change is the authorized path: note it rather than flag it, and assess it against the archived gatekeeping-protection scenarios in `archive/2026-04-28-gatekeeping-protection/`.
- Exemplar — `ts-plugin-coverage-gate` (issue #780): the plugin statements floor rose from 90 to 94 in `.opencode/vitest.config.ts`, with design decisions D1–D7, a provenance comment naming recorded baselines and the governing issue, AGENTS.md and CHANGELOG documentation, and executable proof of both gate modes. The passing run measured 95.18% ≥ 94; the failing run used `--coverage.thresholds.statements=96` and exited 1, naming the metric, measured value, and threshold. The 94 percent floor is governance-controlled.
- Set integer floors below a freshly measured baseline for each raise. Leave headroom for cross-platform instrumentation divergence (macOS locally versus `ubuntu-latest` in CI), the same class of variance that forced the CRAP-load ratchet’s 0.5 epsilon.
- In-session maintainer authorization satisfies traceability once recorded in the change artifacts: a design decision with approver, date, rationale, rollback, and scope; proposal Impact entries for the canonical file and scaffold mirror; a CHANGELOG note; and a task record. Durable closure is an explicit maintainer ratification comment on the implementing PR before merge. On a ratification request, assess the change as valid and DATA-DRIVEN and recommend ACCEPT plus the comment. Do not recommend revert/re-apply or a split chore change unless there is no in-artifact authorization. Never perform the GitHub mutation or reply in the maintainer’s stead.

### Enforcement at Execution Boundaries

- Wiring an already-authorized limit into execution is not a gate modification when the value was already configured but depended on an LLM copying it from prose into a tool argument. In `openspec/changes/derive-per-run-timeout` (issue #849), the configured value was `.uf/review-matrix.yaml` → `limits.per_run_timeout_seconds: 1200`. The reusable spec pattern is to (1) leave the canonical config byte-for-byte unchanged; (2) add only optional schema fields with defaults that preserve the pre-existing bounds (the existing `TimeoutSchema` maximum remains the ceiling, with no per-tier overrides by default); (3) explicitly state that wiring raises the effective floor to the already-authorized configured value, strengthening enforcement under the D11 authorization record; and (4) verify by diffing the canonical config and scaffold mirror against the base branch and confirming the schema bound is unchanged. [gatekeeping-20261028T174501-jay-flowers]
- When wiring a validation-gate CLI into a pre-commit or pre-push hook, CI step, or agent validation loop, make exit-code propagation an explicit acceptance criterion. If the harness swallows a non-zero exit, the gate appears wired but does not enforce. Flag missing exit-code verification at triage. `unbound-force#584` gets this right: wiring `uf gate` as `validation_loop.script` on FullSend harnesses includes “Verify exit code semantics work correctly in the harness loop” as a deliverable. [gate-integrity-20261102T041749-jay-flowers]

### Review Hygiene

- Diff changed files against the declared Impact list before approval. Undeclared pin bumps are violations even in spec review mode: the `1.4.10→1.19.0` bump and its transitive cascade rode `opsx/clarification-marker-superset` with no covering task while the proposal and design claimed “no new dependencies.”
- Workflow `uses:` SHA bumps everywhere require documented rationale, an upstream API-verified SHA (CI-002: resolve the tag via the API, never from memory), rollback to the previous SHA, and validation evidence. Record these in the carrying change or in a separate CI-reliability change or Dependabot PR under its own commit scope.
- Check every artifact consumer before bumping an artifact-producing action. Cross-repo consumers in reusable workflows, such as gaze’s `reusable_gaze_ai_report.yml` downloading `coverage-out`, may run only on push to main. An upload/download major-version incompatibility can therefore remain invisible in PR CI until after merge.
- For multi-layer codification (constitution, AGENTS.md rule, pack, skill), pin the RFC 2119 classification per rule per layer and keep MUST wording identical. A pack-level SHOULD cannot relax a constitution-level MUST, and a softening qualifier in a derived layer creates citable strictness divergence. Restatement is the mechanism, not a DRY violation: each layer loads in a different context. The cost is wording drift, so explicitly diff wording across layers during spec review.
- Compute growth percentages from the same units as the reported counts. A token delta over a word baseline inflated the figure to 44% where the reported word counts compute to about 34%.

### Security-Gate Placement and Delegation

- Constitution amendments and gate changes route through the constitution-check agent, not ad-hoc edits.
- A parent command delegating to a child agent that owns a security-relevant gate (such as council spec auto-fix consent) must not contradict the child’s gate. The fix pattern moves the gate into the parent with the same three fixed options and a session-resume guard that invalidates stale consent. Trace every security gate in delegation chains.
- For deduplication that touches MANDATORY GATE confirmation blocks, session-resume guards, or shell-injection-prevention temp-file procedures, require a tested tool as the extraction target or keep the prose inline at the point of use. An on-demand skill makes enforcement depend on the skill loading: a skipped load step, a reference lost during context compression, or a missing skill file can silently remove the human-confirmation gate. Extracting the resume guard this way makes it vulnerable to the very instruction loss it is meant to address. [gate-integrity-20261102T033528-jay-flowers]
- Check structural requirements as well as behavioral parity. `openspec/changes/harden-implement-gates` requires a CRITICAL RULE block within five lines of the `AskUserQuestion` instruction; a two-line skill reference cannot satisfy that check. Under Constitution Principle VI and determinism pack DE-003, prescribed gate output must be tool-rendered, as in `format_unleash_exit` and `format_unleash_demo`; a skill is at most interim documentation. Accept deduplication only with an explicit gate-preservation parity criterion and a structural-presence or seam test. A passing `make check` does not exercise prompt-level gate behavior. [gate-integrity-20261102T033528-jay-flowers]

## History

- Oct 14 — `determinism-codification` established the multi-layer ground rules: per-layer RFC 2119 pinning, identical MUST wording, and restatement as the mechanism. The new pack appeared live in Divisor review prompts with zero plugin changes; `make plugin-test` ran 572 tests with no golden-fixture breaks. The same day, `unleash-direct-review-dispatch` fixed the delegation-chain contradiction between the parent’s “auto-fix them” instruction and the council’s human-confirmation gate.
- Oct 16 — PR #745, design decision D11, raised `per_run_timeout_seconds` from 600 to 1200 so a council could complete review of a large diff. In-session authorization and the artifact trail resolved the council’s HIGH finding; the residual ask — a single on-PR ratification comment — became the durable-closure pattern.
- Oct 19 — In the `@opencode-ai/plugin` `1.4.10→1.19.0` case, the 02:24 spec-branch review flagged the undeclared bump as a gatekeeping and commit-scope violation. At 11:10, review uncovered the dual mandate — test constants and the SC-FR-003 spec MUST with rollback lock SHA — requiring MODIFIED-delta reconciliation. At 15:35, the post-override posture was codified: four verifications, MEDIUM severity, and the human as final authority. At 16:11, the maintainer recorded REQUEST CHANGES as the TERMINAL verdict for spec and code review and proceeded.
- Oct 20 — `actions/upload-artifact` `v4.6.2→v7.0.2` rode `fix-review-dispatch-recovery` (PR #776) with no in-change authorization, establishing that process conditions, not pin format, are the gate.
- Oct 22 — `ts-plugin-coverage-gate` raised the plugin statements floor from 90 to 94 (issue #780), establishing that authorized strengthening through a governance change is noted rather than flagged and that floors should leave headroom below the measured baseline.
