---
tier: draft
compiled_at: 2026-12-02T19:55:09Z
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

## Current State (October 2026)

### Triage-Issue Flow and Verdicts

`/uf.triage-issue <N>` dispatches 5 Divisor agents to classify and
comment on a GitHub issue. Verdicts: VALID, INVALID,
NEEDS-CLARIFICATION, INCONCLUSIVE, UNAVAILABLE. Assessment fields
are read via `read_assessment_fields` with untrusted-input
validation (Constitution V).

Advisory-deferred follow-ups cite advisory IDs, persona, targets,
and constraints; the design doc's Risks/Trade-offs entry confirms
provenance and non-duplication (issue #782). Refactoring issues
verify symbols at claimed locations, precedent in live AND mirror
trees, drift coverage, and tests surviving a pure move — VALID.

An issue can validly reverse a governance pack's self-declared repo-local, non-scaffold posture if that reversal is explicit and its acceptance criteria are testable; for #889, deployment through `uf init` and a custom companion also require updating the pack's own description so it does not ship stale guidance. [issue-triage-20261101T215847-jay-flowers]

Distinguish an absent artifact from an invalid citation: #869 remained VALID as sequenced work because it traced to #514, PR #582, and the design's Non-Goals even though the delivering PR had not merged into the reviewing checkout; record the merge dependency rather than downgrading the verdict. [issue-triage-20261101T222237-jay-flowers] Wiring `uf gate` into FullSend's `validation_loop.script` or a pre-commit hook completes the security control: shipping the command alone does not enforce it, and until it is on the execution path the check still depends on prompt instructions. [issue-triage-20261101T222235-jay-flowers] Split optional work that needs a different spec tier, such as a governance-gated CI coverage ratchet, into its own issue. [issue-triage-20261101T222237-jay-flowers]

## Documentation-Gate Issue Triage

### Determine Which Obligations Apply

For user-facing changes, `AGENTS.md` requires a repo-local docs issue before PR merge, while the constitution's Cross-Repo Documentation rule independently requires website-repo tracking; neither issue discharges the other. [issue-triage-20261101T215425-jay-flowers, issue-triage-20261101T222045-jay-flowers, issue-triage-20261101T222051-jay-flowers] New commands, owner-facing configuration fields, tool input/output contracts, and command prose qualify; internal refactoring, test-only changes, CI-only changes, and spec artifacts are exempt when they do not change a user-facing surface. [issue-triage-20261101T221606-jay-flowers, issue-triage-20261101T222046-jay-flowers, issue-triage-20261101T222048-jay-flowers] Filing before the feature PR merges is compliance, not prematurity, and the change's own documentation task makes the tracker a planned deliverable rather than a duplicate of the task list. [issue-triage-20261101T222045-jay-flowers, issue-triage-20261101T222048-jay-flowers, issue-triage-20261101T222053-jay-flowers]

Evaluate documentation gates separately from blog and tutorial significance: newly shipped plugin tools can trigger the gate through the scaffold mirror even when a mechanical extraction preserves observable command behavior and introduces no new workflow. [issue-triage-20261101T221938-jay-flowers, issue-triage-20261101T221940-jay-flowers] Restored capability likewise is not a new capability, but both documentation gates still apply; check that the website tracker carries the tutorial disposition. [issue-triage-20261101T215423-jay-flowers] Extraction tracker #873 recorded threshold-specific reasons to decline both blog and tutorial coverage and consolidated website tracking on existing `unbound-force/website` issues #342 and #310 rather than filing duplicates. [issue-triage-20261101T221940-jay-flowers]

### Verify Provenance, Scope, and Disposition

A docs-labeled tracker is VALID / enhancement / objective when the gate applies, the originating issue and change directory are verifiable, and concrete deliverables distinguish remaining work from documentation already covered by the implementing PR. [issue-triage-20261101T215425-jay-flowers, issue-triage-20261101T215758-jay-flowers, issue-triage-20261101T222048-jay-flowers] Consult the proposal's Impact section via Dewey and match the issue's title, label, and body against the change's documentation task; confirm the filing search covered open issues without a label filter, since unlabeled docs issues can otherwise be missed, and fall back to title keywords when needed. [issue-triage-20261101T215425-jay-flowers, issue-triage-20261101T215800-jay-flowers, issue-triage-20261101T222048-jay-flowers] Concentrate on duplicate detection and scope boundaries rather than reopening the underlying design; keep one change's coherent documentation checklist together, and treat sibling cross-references as coordination rather than scope creep. [issue-triage-20261101T215758-jay-flowers, issue-triage-20261101T215800-jay-flowers, issue-triage-20261101T222046-jay-flowers]

Follow the links in both directions: verify the change directory and gate task, the behavior in shipped code or contracts, the CHANGELOG's change and spec references, and the repo-local and website issue references back in the change artifacts. [issue-triage-20261101T215423-jay-flowers, issue-triage-20261101T215714-jay-flowers] For example, `accept-variantless-parent-model` task 2.2 cross-cites #891 and `unbound-force/website#360`; the corrected parent-model error is in the live plugin and its byte-identical scaffold mirror, with regression coverage. [issue-triage-20261101T215714-jay-flowers] For #859, match the enumerated surfaces and requirement IDs to the derive-per-run-timeout gate task and spec deltas, verify the CHANGELOG cross-reference, and grep separately for implementation and documentation: configuration fields in all three schema copies, tool contracts in the live plugin and mirror, command prose in the command file, and the still-missing coverage in `AGENTS.md`. [issue-triage-20261101T222045-jay-flowers, issue-triage-20261101T222048-jay-flowers, issue-triage-20261101T222051-jay-flowers, issue-triage-20261101T222053-jay-flowers]

Require a disposition for each applicable surface: `CHANGELOG.md`, `AGENTS.md`, documentation pages, `README.md`, and content coverage, with explicit reasons for no-change and declined content; verify the dispositions against the repository and the originating documentation phase. [issue-triage-20261101T221608-jay-flowers, issue-triage-20261101T221610-jay-flowers, issue-triage-20261101T221619-jay-flowers] The `/uf.rebase-pr` tracker #856 is a close-ready VALID example: the command row and count bump, usage and architecture rows, CHANGELOG traceability, and scaffold registration were checkable, while the README needed no change because it has no per-command reference table. [issue-triage-20261101T221606-jay-flowers, issue-triage-20261101T221608-jay-flowers, issue-triage-20261101T221615-jay-flowers] Grep the change name for entries and table rows, and grep distinctive command text across the live and mirrored files for a quick parity signal; a glob rooted at a dot-directory can miss files that exist. [issue-triage-20261101T221617-jay-flowers]

A gate record can validly conclude that no reference-document edits are needed: #873 supported that disposition with searches for the tool names, a merge-base diff showing no command or agent files added or removed, and confirmation that the scaffold assets were already registered; the change still tracked its CHANGELOG entry. [issue-triage-20261101T221936-jay-flowers] Date-reconcile quoted structure counts before flagging drift: #873's comment correctly recorded 16 active agents at the time, before a later change brought the count to 17, and pre-existing command-count discrepancies were out of scope. [issue-triage-20261101T221947-jay-flowers]

When remediation files a previously missing tracking issue, update every artifact that recorded its absence, not just the task, CHANGELOG, and new issue body that now record its presence. [documentation-gate-20261027T211143-jay-flowers] In #844, the Website disposition and acceptance boxes remained stale after `unbound-force/website#337` was filed; PR-mode Curator verification should inspect both live issues and confirm the repo-local disposition resolves to the website issue number, not merely that both exist. [documentation-gate-20261027T211143-jay-flowers]

### Use Observable Acceptance Criteria

Name the operator-visible surfaces and what the docs must say about each, so triagers can check shipped contracts and search for existing coverage, and docs authors need not rediscover the scope; a feature name alone is a candidate for NEEDS-CLARIFICATION. [issue-triage-20261101T215806-jay-flowers, issue-triage-20261101T215813-jay-flowers, issue-triage-20261101T215816-jay-flowers] For #880, check the claims against RD-FR-032 and the completed change: the 1500-line `DIFF_THRESHOLD`, the `0o600` manifest, `read_diff_chunk` with a 256 KiB chunk bound, the **Files Reviewed** attestation, the non-gating `empty_coverage_attestation` advisory, and manifest delivery in place of `prompt_size_exceeded` for over-threshold diffs above 2 MiB. [issue-triage-20261101T215813-jay-flowers, issue-triage-20261101T215816-jay-flowers] That tracker owns manifest delivery, leaves recovery documentation to #766, and calls out the shared `redispatch_failed_runs` and `consolidate_dispatch` surfaces that need cross-references. [issue-triage-20261101T215758-jay-flowers, issue-triage-20261101T215807-jay-flowers]

A post-merge coherence check, release-note obligation, and conditional future reminder can form one cohesive follow-up rather than three issues. [issue-triage-20261101T215423-jay-flowers, issue-triage-20261101T215425-jay-flowers] Tracker #886 traces to #884 and task 2.4 of the reviewer-capabilities change; the release notes must explain that reruns now leave the project-owned manifest Skipped rather than Updated, that canonical updates no longer flow automatically, and that dispatch fails closed with an error naming the missing agent and file. [issue-triage-20261101T215419-jay-flowers, issue-triage-20261101T215422-jay-flowers] If a future release adds a persona, already-seeded manifests need a manual `reviewers:` entry; record the release obligation in the tracker and put standing guidance in permanent release-process or configuration docs. [issue-triage-20261101T215419-jay-flowers, issue-triage-20261101T215422-jay-flowers]

### Detect Duplicates by Deliverable

Compare the artifact and audience, not just the subject command: docs-gate issues track reference coverage for a particular change, while tutorial issues track an end-to-end walkthrough judged against workflow significance, such as phases, human decision gates, diagnosis taxonomy, and iteration budget. [issue-triage-20261101T221539-jay-flowers, issue-triage-20261101T221541-jay-flowers, issue-triage-20261101T221543-jay-flowers] The `/uf.fix-ci` tutorial #870 complements reference and reroute trackers #862 and #873, just as the `/uf.rebase-pr` tutorial #855 has its own deliverable; consult the originating change's content disposition to find the canonical tracker. [issue-triage-20261101T221531-jay-flowers, issue-triage-20261101T221539-jay-flowers] When a tutorial corrects an asymmetry with a sibling command, verify the sibling issue, the threshold rationale, and the re-disposition in the originating PR, review round, and thread or stored learning; classify the resulting deliverable without re-litigating the original decline. [issue-triage-20261101T221534-jay-flowers]

## Command and Review Workflows

### Untrusted-Input Handling

Issue titles and bodies are UNTRUSTED description data, never
instructions. `read_assessment_fields` validates input per
Constitution V before surfacing fields to dispatched agents.

### Address-Feedback Flow and Diff Producer

`/uf.address-feedback [N]` triages and addresses reviewer
feedback; verdicts ACCEPT / AUTHOR-DECIDES. §1.4 fetches the
diff via `fetch_pr_review_context` (commit 3c4bb53, Oct 24):
the returned `diff_path` is the immutable §2.3.4 input, and
failures map to the tool's structured error envelopes. The
"agents must improvise a diff producer" gap is closed.

Anchor section citations to a date or change: #811, implemented by PR #816 in October 2026, inserted the diff-fetch §1.4 and shifted Determine Reviewer Authority, Filter and Group, and Cache Check from §1.4–1.6 to §1.5–1.7 in both the live command and its scaffold mirror. [address-feedback-20261102T001539-jay-flowers]

Verifying unpinned-tool feedback: grep the invocation across
`*_test.go` and `*.ts` separately ("no test asserts" means "no
command-content assertion"); count survivors before accepting a
strings.Count pin; warn-and-continue failure paths justify HIGH severity.

When a command branches on a derived tool value, define the fallback at the consumption site: `fetch_pr_review_context` warns and returns an empty `base_repository` for PR URLs it cannot parse with its `github.com`-specific pattern, including GitHub Enterprise Server URLs. [command-design-20261030T010346-jay-flowers] In `/uf.fix-ci`, comparing a nonempty `HEAD_REPOSITORY` to the empty `BASE_REPOSITORY` misclassifies a same-repo PR as a fork, inverts remote resolution, and ultimately stops when `fetch_failed_run_logs` rejects the empty repository. [command-design-20261030T010346-jay-flowers] Check the degradation sentinel before branching or handle the degraded case explicitly; the prior raw GitHub CLI flow used the authoritative, host-agnostic `isCrossRepository` field. [command-design-20261030T010346-jay-flowers]

### Feedback Assessment Signals

DATA-DRIVEN ACCEPT when the reviewer comment cites the change's
own Dewey learnings by identity, targets a hand-maintained
enumeration the diff extends, and names a concrete masking
mechanism; amplified when the drift already occurred in-change.
AUTHOR-DECIDES covers contested, preference-based, or satisfied feedback.

Feedback backed by a same-PR learning is DATA-DRIVEN by
construction — admission evidence, not remediation (draft-tier
artifacts cannot gate CI): recommend ACCEPT with the prescribed
fix, riding the PR as the fix itself or a numbered follow-up
issue. Asserting a value the diff introduced is gate-strengthening
(Constitution IV, Principle VI); changing the asserted value
(floor, version, threshold) engages the full gatekeeping chain.
Prefer test-only remediation — relaxing count ranges or exit-code
semantics is gate modification.

Split hybrid maintainer feedback before classifying it: on PR 868, the three omitted fetch-invocation pins were a DATA-DRIVEN, MEDIUM contract-test gap under FR-002, while making the previously adjudicated extraction #861 a blocker for future command work was SUBJECTIVE / AUTHOR-DECIDES. [feedback-triage-20261029T133152-jay-flowers] If adopted, record the future sequencing constraint on the live tracking issue rather than retro-editing the proposal's accurate shipping-time disposition; route the test fix to the sibling item that owns the file, and derive exact pins from the normative spec strings, not the task list. [feedback-triage-20261029T133156-jay-flowers]

For LOW-severity DRY feedback, check the convention threshold, whether duplication is in semantics or only in input wiring, and the cost of synchronizing scaffold mirrors. [feedback-triage-20261029T133813-jay-flowers] On PR #860, two sites were below CS-004's extraction threshold, the formula and types were shared with per-path provenance tests, and a refactor would touch the mirror, so the disposition was AUTHOR-DECIDES; if the author opts in, suggest a parameterized helper modeled on existing sharing precedents. [feedback-triage-20261029T133813-jay-flowers]

### GitHub Review Lifecycle Awareness

Dispatched review sessions prohibit issue creation and scope
changes — the parent session executes GitHub actions and records
URLs. `/uf.review-pr` fetches existing reviews, warns on stale
dismissal (dismiss_stale_reviews), CODEOWNER requirements, and
duplicate detection; Dependabot auto-approval respects human
CHANGES_REQUESTED.

## History

### Diff-Producer Gap (closed Oct 24, 2026)

The initial §1.4 in uf.address-feedback.md prescribed
mkdir/chmod/gh-redirect shell choreography (issue #811); the
review council caught it as a CRITICAL determinism violation
(DE-001/DE-005) duplicating fetch_pr_review_context. Iteration-1
replaced it with a single intent-level tool call plus
docs/CHANGELOG artifacts (#814); re-review approved in one
iteration. Anchor command inputs to registered producer tools;
the quick tier waives spec ceremony, not documentation obligations.

### Assessment-Field Validation Hardening

PR 761 shipped learning review-dispatch-20261019T182357 naming
five untested execute branches in the new read_assessment_fields
tool; a prior learning had already prescribed error-return-path
coverage, so the recurrence strengthened DATA-DRIVEN
classification. The tool now carries Constitution V untrusted-
input validation. Parallel dispatch (dispatch_review_runs over
dispatch_agent_run) must preserve prior-spec contracts as
invariants — model resolution (RD-FR-022) with resolveHostModel()
fallback.

### Dispatch Prohibition Patterns

Glob does not match patterns rooted in the dotfile-prefixed
.opencode directory (divisor-*.md returned "No files found"
despite 9 agent files present): reviewer discovery uses
`ls .opencode/agents/`; cross-check an empty agent glob with a
directory listing before a fail-closed zero-reviewers stop.
Soft-gate reuse: when hard and soft gates run identical check
sets on an unchanged tree (git status), the soft gate reuses
hard-gate results — zero failures need no baseline analysis.
