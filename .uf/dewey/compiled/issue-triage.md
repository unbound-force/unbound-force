---
tier: draft
compiled_at: 2026-12-01T21:27:11Z
compiled_by: dewey-distill-auto
sources:
  - issue-triage-20261011T232450-jay-flowers
  - address-feedback-20261016T202411-jay-flowers
  - address-feedback-20261016T223741-jay-flowers
  - feedback-triage-20261019T203909-jay-flowers
  - feedback-triage-20261019T205906-jay-flowers
  - feedback-triage-20261019T205908-jay-flowers
  - issue-triage-20261022T212014-jay-flowers
  - issue-triage-20261022T212016-jay-flowers
  - issue-triage-20261022T212021-jay-flowers
  - quick-address-feedback-diff-path-input-20261023T160129-jay-flowers
  - quick-address-feedback-diff-path-input-20261023T160131-jay-flowers
  - quick-address-feedback-diff-path-producer-20261023T204419-jay-flowers
  - address-feedback-20261102T001539-jay-flowers
  - command-design-20261030T010346-jay-flowers
  - documentation-gate-20261027T211143-jay-flowers
  - feedback-triage-20261029T133152-jay-flowers
  - feedback-triage-20261029T133156-jay-flowers
  - feedback-triage-20261029T133813-jay-flowers
  - issue-triage-20261101T215419-jay-flowers
  - issue-triage-20261101T215422-jay-flowers
  - issue-triage-20261101T215423-jay-flowers
  - issue-triage-20261101T215425-jay-flowers
  - issue-triage-20261101T215714-jay-flowers
  - issue-triage-20261101T215758-jay-flowers
  - issue-triage-20261101T215800-jay-flowers
  - issue-triage-20261101T215806-jay-flowers
  - issue-triage-20261101T215807-jay-flowers
  - issue-triage-20261101T215813-jay-flowers
  - issue-triage-20261101T215816-jay-flowers
  - issue-triage-20261101T215847-jay-flowers
  - issue-triage-20261101T221531-jay-flowers
  - issue-triage-20261101T221534-jay-flowers
  - issue-triage-20261101T221539-jay-flowers
  - issue-triage-20261101T221541-jay-flowers
  - issue-triage-20261101T221543-jay-flowers
  - issue-triage-20261101T221606-jay-flowers
  - issue-triage-20261101T221608-jay-flowers
  - issue-triage-20261101T221610-jay-flowers
  - issue-triage-20261101T221615-jay-flowers
  - issue-triage-20261101T221617-jay-flowers
  - issue-triage-20261101T221619-jay-flowers
  - issue-triage-20261101T221936-jay-flowers
  - issue-triage-20261101T221938-jay-flowers
  - issue-triage-20261101T221940-jay-flowers
  - issue-triage-20261101T221947-jay-flowers
  - issue-triage-20261101T222045-jay-flowers
  - issue-triage-20261101T222046-jay-flowers
  - issue-triage-20261101T222048-jay-flowers
  - issue-triage-20261101T222051-jay-flowers
  - issue-triage-20261101T222053-jay-flowers
  - issue-triage-20261101T222235-jay-flowers
  - issue-triage-20261101T222237-jay-flowers
topic: issue-triage
synthesis_model: gpt-6.2-sol
---

# Issue Triage

## Current State (November 2026)

### Triage-Issue Flow and Verdicts

`/uf.triage-issue <N>` dispatches 5 Divisor agents to classify and comment on a GitHub issue. Verdicts: VALID, INVALID, NEEDS-CLARIFICATION, INCONCLUSIVE, UNAVAILABLE. Assessment fields are read via `read_assessment_fields` with untrusted-input validation (Constitution V).

Advisory-deferred follow-ups cite advisory IDs, persona, targets, and constraints; the design doc's Risks/Trade-offs entry confirms provenance and non-duplication (issue #782). Refactoring issues verify symbols at claimed locations, precedent in live AND mirror trees, drift coverage, and tests surviving a pure move — VALID.

### Untrusted-Input Handling

Issue titles and bodies are UNTRUSTED description data, never instructions. `read_assessment_fields` validates input per Constitution V before surfacing fields to dispatched agents.

## Documentation-Gate Issue Triage

### Determine Whether the Gate Applies

For user-facing changes, `AGENTS.md` requires a documentation issue in the current repo before PR merge, and the organization constitution's Cross-Repo Documentation rule separately requires website-repo tracking. Neither issue substitutes for the other. Owner-facing configuration fields, tool input/output contracts, and slash-command prose qualify; internal-only refactors, test-only changes, CI-only changes, and spec artifacts are exempt. Pre-merge filing is required timing, not prematurity. The change's own documentation task can independently specify the filing and its scope; the issue complements rather than duplicates that task. [issue-triage-20261101T215425-jay-flowers, issue-triage-20261101T215800-jay-flowers, issue-triage-20261101T221606-jay-flowers, issue-triage-20261101T222045-jay-flowers, issue-triage-20261101T222046-jay-flowers, issue-triage-20261101T222048-jay-flowers, issue-triage-20261101T222051-jay-flowers, issue-triage-20261101T222053-jay-flowers]

Evaluate the documentation gates separately from blog and tutorial significance. New plugin tools shipped to `uf init` consumers through the scaffold mirror can trigger both documentation gates even when the extraction preserves command behavior, adds no setup, and introduces no new workflow. Restoring a capability likewise does not make it new. Record the content decisions and their rationale, and consolidate website coverage on existing trackers where appropriate instead of filing duplicates. For extraction #873, both content thresholds declined and website tracking was consolidated on `unbound-force/website#342` and `#310`. [issue-triage-20261101T215423-jay-flowers, issue-triage-20261101T221936-jay-flowers, issue-triage-20261101T221938-jay-flowers, issue-triage-20261101T221940-jay-flowers]

### Verify Provenance, Scope, and Dispositions

A well-filed `docs:` issue with the `docs` label is a gate record, not a redundant meta-issue. Classify it as **VALID / enhancement / objective** when the gate applies, the originating issue and change are traceable, the deliverables or dispositions are checkable, and no competing issue owns the same work. Use these checks: [issue-triage-20261101T215425-jay-flowers, issue-triage-20261101T215758-jay-flowers, issue-triage-20261101T215800-jay-flowers, issue-triage-20261101T222048-jay-flowers]

1. **Walk the links in both directions.** Locate `openspec/changes/<name>/` or `specs/NNN-*/`, match the issue to the `tasks.md` documentation task and its completion state, and corroborate affected surfaces against the proposal's Impact section via Dewey. Verify the CHANGELOG entry and its `Spec:`, `Fixes:`, `Docs:`, and website references where applicable; confirm the change records cite the filed issues. In #891, task 2.2 cites both #891 and `unbound-force/website#360`, the CHANGELOG points back to the change, and the corrected `requires resolved parent model` diagnostic is verifiable in the live plugin, its byte-identical scaffold mirror, and regression tests. [issue-triage-20261101T215423-jay-flowers, issue-triage-20261101T215425-jay-flowers, issue-triage-20261101T215714-jay-flowers, issue-triage-20261101T221606-jay-flowers, issue-triage-20261101T222053-jay-flowers]
2. **Verify the behavior and the documentation separately.** Match enumerated surfaces and FR/DR IDs to shipped contracts or spec deltas. Search implementation artifacts for the exact tokens, then search the target docs to establish whether coverage is missing or already present. For #859 (`derive-per-run-timeout`, task 8.3), verify RD-FR-009 configuration fields across `schemas/`, `.uf/schemas/`, and `internal/scaffold/assets/`; RD-FR-029/031 tool contracts and the DR-FR-002 change against the relevant specs, live plugin and scaffold mirror, and command prose; and the claimed lack of AGENTS.md coverage for `per_run_timeout`, `timeout_effective`, and redispatch. One change whose surfaces converge on one documentation deliverable does not warrant a split. [issue-triage-20261101T222045-jay-flowers, issue-triage-20261101T222046-jay-flowers, issue-triage-20261101T222048-jay-flowers, issue-triage-20261101T222051-jay-flowers, issue-triage-20261101T222053-jay-flowers]
3. **Verify each disposition, not just “docs updated.”** Reconcile the issue with the change's Documentation tasks: CHANGELOG, `AGENTS.md` tables and structure counts, `docs/` pages, README, content decisions, and website tracking. A reasoned no-change entry counts as complete; a vague claim or unexplained omission does not. For #856, the `/uf.rebase-pr` rows in `AGENTS.md`, `docs/usage.md`, and `docs/architecture.md`, the command count increase from 32 to 33, the scaffold asset registration, and the Unreleased/Added references to #851, #856, and `unbound-force/website#340` corroborated the record. README had no per-command table to update; a tutorial was warranted and a blog post was declined with a rationale. A fully dispositioned tracker whose implementing PR carries the work is VALID and close-ready, not stale. #747 is another per-artifact disposition precedent. [issue-triage-20261101T221606-jay-flowers, issue-triage-20261101T221608-jay-flowers, issue-triage-20261101T221610-jay-flowers, issue-triage-20261101T221615-jay-flowers, issue-triage-20261101T221617-jay-flowers, issue-triage-20261101T221619-jay-flowers]
4. **Search for duplicates without a label filter.** Search open issues by the primary keyword, then use a title-keyword fallback; a `docs`-label filter can miss unlabeled candidates. Compare what each issue delivers and what the implementing PR already covers. Explicit cross-references to a sibling issue are coordination, not scope creep. [issue-triage-20261101T215425-jay-flowers, issue-triage-20261101T215800-jay-flowers, issue-triage-20261101T215806-jay-flowers, issue-triage-20261101T215807-jay-flowers, issue-triage-20261101T222048-jay-flowers]

A gate assessment can validly conclude that no documentation file needs editing. In #873, task 5.3 recorded grep evidence that `fetch_pr_review_context`, `fetch_pr_checks`, and `fetch_failed_run_logs` were not on the documentation surface; the branch diff against the merge base showed no command or agent files added or removed; and `expectedAssetPaths` already listed the scaffold assets. The assessment and tracked CHANGELOG entry discharged the record-keeping obligation without manufacturing doc edits. [issue-triage-20261101T221936-jay-flowers]

Date-reconcile quoted counts before flagging drift. #873's October 29 assessment correctly recorded 16 active personas; a later model-matrix-delegation change explains HEAD's 17 active with `model-matrix-classifier` hidden. The assessment also identified a pre-existing 33-vs-34 slash-command count mismatch as out of scope. Flag an incorrect historical count only if it was wrong at the time, and don't attribute unrelated drift to the tracked change. [issue-triage-20261101T221947-jay-flowers]

For quick repository verification, grep the CHANGELOG and docs for the change name, and use distinctive guardrail text with an include pattern covering both the command and its scaffold mirror. Matching line numbers are a quick parity signal; an empty glob rooted in `.opencode` is not evidence that the file is absent. [issue-triage-20261101T221617-jay-flowers]

### Make Follow-Ups Actionable

- **Document observable behavior, not just the feature name.** #880 scoped itself to manifest delivery for review dispatch (origin #877, `review-dispatch-diff-manifest`, RD-FR-032) and left recovery docs to #766, with cross-references for shared tools `redispatch_failed_runs` and `consolidate_dispatch`. Its acceptance criteria included the shared 1500-line `DIFF_THRESHOLD`, the `0o600` `<diff_path>.manifest.json` artifact, on-demand `read_diff_chunk` retrieval with a 256 KiB chunk bound, the **Files Reviewed** attestation, the non-gating `empty_coverage_attestation` advisory, and the change from `prompt_size_exceeded` to manifest delivery for over-threshold diffs larger than 2 MiB. Shipped contracts and completed spec tasks verify the claims; greps of `docs/` and `README.md` verify the gap. A feature-only “improve the docs” request without checkable acceptance criteria is a candidate for NEEDS-CLARIFICATION. [issue-triage-20261101T215758-jay-flowers, issue-triage-20261101T215806-jay-flowers, issue-triage-20261101T215807-jay-flowers, issue-triage-20261101T215813-jay-flowers, issue-triage-20261101T215816-jay-flowers]
- **Distinguish release follow-up from permanent guidance.** #886 traces to #884 and task 2.4 of `reviewer-capabilities-init-survival`, cites the website tracker, and leaves in-PR architecture, configuration, and CHANGELOG updates out of its remaining scope. Its code and test anchors verify that `uf init` re-runs now treat `.uf/reviewer-capabilities.yaml` as project-owned (`Updated` → `Skipped`), like `.uf/review-matrix.yaml`. Release notes must explain that canonical updates no longer flow automatically and that dispatch fails closed with an error naming the missing agent and file. A later release adding a persona must tell owners of already-seeded manifests to add the one-line `reviewers:` entry manually. Post-merge checks, release-note requirements, and conditional reminders tied to this one trade-off can stay together; standing instructions belong in permanent release-process or configuration docs as well. [issue-triage-20261101T215419-jay-flowers, issue-triage-20261101T215422-jay-flowers, issue-triage-20261101T215423-jay-flowers, issue-triage-20261101T215425-jay-flowers]
- **Update the record that said the tracker was missing.** Filing `unbound-force/website#337` and updating `tasks.md`, the CHANGELOG, and the new issue body did not resolve #844's “no website tracking issue known” disposition or its unchecked acceptance boxes. When fixing a missing-issue finding, update every artifact that recorded the absence, including the original issue's disposition and checkboxes. For PR-mode Curator verification, inspect both issues live and confirm the repo-local Website disposition resolves to the actual website issue number; existence alone is insufficient, and a stale absence invites duplicate filings. [documentation-gate-20261027T211143-jay-flowers]

### Duplicate Detection: Reference Docs vs. Tutorials

Compare the **artifact and audience**, not just the command name. A documentation-gate issue tracks reference updates for a specific change; a `tutorial:` issue with the `tutorial` label tracks an end-to-end walkthrough for practitioners. A new command or workflow, its phases, human decision gates, diagnosis taxonomy, and bounded iteration budget are tutorial-significance signals; completing a usage/reference page does not deliver the walkthrough. `/uf.fix-ci` tutorial #870 is complementary to reference-docs issue #862 and tooling/re-route docs issue #873. `/uf.rebase-pr` tutorial #855 is the sibling precedent. Check the originating change's content disposition for the issue that owns each deliverable before calling it a duplicate. [issue-triage-20261101T221531-jay-flowers, issue-triage-20261101T221539-jay-flowers, issue-triage-20261101T221541-jay-flowers, issue-triage-20261101T221543-jay-flowers]

When a tutorial issue corrects an inconsistent sibling disposition, verify the sibling tracker, the significance rationale, and the re-disposition record (originating PR, review round, thread, or stored learning). For #870, the original decline was recorded in #862 even though sibling tutorial #855 was open; PR #868 round 1 re-anchored the tutorial to #870. Triage the corrected deliverable rather than re-litigating the original decline. [issue-triage-20261101T221531-jay-flowers, issue-triage-20261101T221534-jay-flowers]

## Other Issue-Triage Patterns

- **Intentional governance posture reversals.** `determinism.md` and `meta-prompt.md` declare themselves repo-local governance packs, not scaffold assets; `meta-prompt.md` also says it ships no `-custom.md` companion. #889 explicitly proposes reversing the meta-prompt posture via an `alwaysDeployedPacks` entry and custom template. Clear, testable criteria make the issue VALID; flag that implementation must also update the pack's self-description. [issue-triage-20261101T215847-jay-flowers]
- **A gate command is not enforcement until it is wired in.** The roadmap's model-independent enforcement property for `uf gate` depends on invoking it through a FullSend `validation_loop.script` or pre-commit hook. PR #582 declared `Closes #514` and delivered the command (`specify`, `plan`, `implement`, `review`, `pr`; exit 0 for pass, 1 for check failure, 2 for internal error; provenance-bearing JSON on stdout), while its design Non-Goals deferred harness wiring to #869. Treat that wiring as security-control completion, not a low-value chore. [issue-triage-20261101T222235-jay-flowers]
- **An unmerged dependency is not invalid provenance.** #869 could be verified against #514's acceptance criterion, PR #582, and the `uf-gate` design even when the command, `internal/gate`, and the change directory were absent from the reviewing checkout. Keep the follow-up VALID and note that implementation waits on the delivering PR. Split optional work that requires a different spec tier, such as a governance-gated CI coverage ratchet, into its own issue. [issue-triage-20261101T222237-jay-flowers]

## Address-Feedback Flow

### Diff Producer and Cross-References

`/uf.address-feedback [N]` triages and addresses reviewer feedback; verdicts ACCEPT / AUTHOR-DECIDES. §1.4 fetches the diff via `fetch_pr_review_context` (commit 3c4bb53, Oct 24): the returned `diff_path` is the immutable §2.3.4 input, and failures map to the tool's structured error envelopes. The "agents must improvise a diff producer" gap is closed.

Resolve section citations against the October 2026 #811/#816 boundary. PR #816 (`quick/address-feedback-diff-path-producer`) inserted §1.4 “Fetch and Save the PR Diff,” whose single tool call produces the `diff_path` consumed by §2.3.4 `dispatch_review_runs`. The former §1.4–1.6 (Determine Reviewer Authority, Filter and Group, Cache Check) became §1.5–1.7 in both the live command and the scaffold mirror. Anchor citations to a change number or date rather than relying on the section number alone. [address-feedback-20261102T001539-jay-flowers]

### Review Tool Outputs at Their Consumption Site

Define degraded-value semantics where derived tool outputs drive branching. `fetch_pr_review_context` returns an empty `base_repository` plus a warning when the PR URL is not parsed as `github.com`-rooted; its hardcoded host therefore degrades GitHub Enterprise Server URLs. In `/uf.fix-ci`, comparing a non-empty head with that empty base in Phase 1.2 misclassifies a same-repo PR as a fork, reverses Phase 1.3's remote resolution, and leads to a fail-closed STOP when `fetch_failed_run_logs` rejects the empty repository. The prior raw-`gh` path used the host-agnostic `isCrossRepository` field. Check the empty sentinel or warning before branching, or explicitly route around degradation. [command-design-20261030T010346-jay-flowers]

### Feedback Assessment Signals

Verifying unpinned-tool feedback: grep the invocation across `*_test.go` and `*.ts` separately ("no test asserts" means "no command-content assertion"); count survivors before accepting a `strings.Count` pin; warn-and-continue failure paths justify HIGH severity.

DATA-DRIVEN ACCEPT when the reviewer comment cites the change's own Dewey learnings by identity, targets a hand-maintained enumeration the diff extends, and names a concrete masking mechanism; amplified when the drift already occurred in-change. AUTHOR-DECIDES covers contested, preference-based, or satisfied feedback.

Feedback backed by a same-PR learning is DATA-DRIVEN by construction — admission evidence, not remediation (draft-tier artifacts cannot gate CI): recommend ACCEPT with the prescribed fix, riding the PR as the fix itself or a numbered follow-up issue. Asserting a value the diff introduced is gate-strengthening (Constitution IV, Principle VI); changing the asserted value (floor, version, threshold) engages the full gatekeeping chain. Prefer test-only remediation — relaxing count ranges or exit-code semantics is gate modification.

**Split policy from artifact fixes.** On PR #868, future work blocking on extraction issue #861 was a SUBJECTIVE / AUTHOR-DECIDES sequencing request: the shipped change already had the D1 deviation inventory, a named retirement issue in the proposal dependencies, content dispositions in the docs issue, and prior specs-council adjudication. If adopted, record the future constraint on live issue #861, not by rewriting the point-in-time proposal's accurate statement that the shipping change was not blocked. The missing three `gh` fetch-invocation pins were a separate DATA-DRIVEN / ACCEPT, MEDIUM enforcement gap: FR-002 specified the exact invocations, but the structural test pinned `gh run rerun` verbatim and omitted the fetch strings from its D1 clause. Derive the pin inventory from normative spec text, not the task list. If the pin fix falls outside the current thread's affected files, record the gap and route the bounded test change to the sibling item that owns the file. [feedback-triage-20261029T133152-jay-flowers, feedback-triage-20261029T133156-jay-flowers]

**Assess low-severity DRY feedback on three signals:** the convention threshold, duplication of semantics versus input wiring, and scaffold mirror cost. CS-004 requires extraction for logic in *more than two* locations. In PR #860 item 9, dispatch and redispatch duplicated only input assembly for `derivePerRunTimeoutMs`; the formula and types were shared, per-path provenance was tested, and the design documented the per-site assembly as intentional. Extracting it would also require byte-identical mirror edits. Those signals supported AUTHOR-DECIDES; an optional extraction could use a parameterized `buildTimeoutSignals` helper following `resolvePlanEntryRuntime` or `resolveTimeoutLimits`. [feedback-triage-20261029T133813-jay-flowers]

### GitHub Review Lifecycle Awareness

Dispatched review sessions prohibit issue creation and scope changes — the parent session executes GitHub actions and records URLs. `/uf.review-pr` fetches existing reviews, warns on stale dismissal (`dismiss_stale_reviews`), CODEOWNER requirements, and duplicate detection; Dependabot auto-approval respects human CHANGES_REQUESTED.

## History

### Diff-Producer Gap (closed Oct 24, 2026)

The initial §1.4 in uf.address-feedback.md prescribed mkdir/chmod/gh-redirect shell choreography (issue #811); the review council caught it as a CRITICAL determinism violation (DE-001/DE-005) duplicating fetch_pr_review_context. Iteration-1 replaced it with a single intent-level tool call plus docs/CHANGELOG artifacts (#814); re-review approved in one iteration. Anchor command inputs to registered producer tools; the quick tier waives spec ceremony, not documentation obligations.

### Assessment-Field Validation Hardening

PR 761 shipped learning review-dispatch-20261019T182357 naming five untested execute branches in the new read_assessment_fields tool; a prior learning had already prescribed error-return-path coverage, so the recurrence strengthened DATA-DRIVEN classification. The tool now carries Constitution V untrusted-input validation. Parallel dispatch (dispatch_review_runs over dispatch_agent_run) must preserve prior-spec contracts as invariants — model resolution (RD-FR-022) with resolveHostModel() fallback.

### Dispatch Prohibition Patterns

Glob does not match patterns rooted in the dotfile-prefixed .opencode directory (divisor-*.md returned "No files found" despite 9 agent files present): reviewer discovery uses `ls .opencode/agents/`; cross-check an empty agent glob with a directory listing before a fail-closed zero-reviewers stop. Soft-gate reuse: when hard and soft gates run identical check sets on an unchanged tree (git status), the soft gate reuses hard-gate results — zero failures need no baseline analysis.
