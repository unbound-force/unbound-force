---
tier: draft
compiled_at: 2026-12-14T09:23:33Z
compiled_by: dewey-distill-auto
sources:
  - command-contract-tests-20261014T173706-jay-flowers
  - command-contract-tests-20261017T033626-jay-flowers
  - command-contract-tests-20261017T123531-jay-flowers
  - command-contract-tests-20261017T145241-jay-flowers
  - command-contract-tests-20261017T181141-jay-flowers
  - command-contract-tests-20261020T114852-jay-flowers
  - command-contract-tests-20261020T165715-jay-flowers
  - acceptance-criteria-review-20260929T223348-jay-flowers
  - assertion-depth-20261025T183508-jay-flowers
  - command-contract-tests-20261029T060642-jay-flowers
  - command-contract-tests-20261029T115043-jay-flowers
  - command-contract-tests-20261029T154752-jay-flowers
  - command-contract-tests-20261029T154757-jay-flowers
  - command-contracts-20261102T045335-jay-flowers
  - command-design-20261029T154744-jay-flowers
  - composability-20261102T052134-jay-flowers
  - convention-packs-20261031T213220-jay-flowers
  - feedback-triage-20261029T132012-jay-flowers
  - gate-automation-20261102T041754-jay-flowers
  - gh-cli-20261101T213514-jay-flowers
  - gh-cli-contracts-20261101T213525-jay-flowers
  - golden-tests-20261031T003547-jay-flowers
  - golden-tests-20261031T003550-jay-flowers
  - issue-triage-20261102T031733-jay-flowers
  - issue-triage-20261102T041008-jay-flowers
  - issue-triage-20261102T043515-jay-flowers
  - pre-flight-scope-filter-20260817T195634-jay-flowers
  - review-dispatch-20261031T003537-jay-flowers
  - scaffold-pin-tests-20261025T124632-jay-flowers
  - scaffold-pin-tests-20261025T131744-jay-flowers
  - scaffold-pin-tests-20261025T131746-jay-flowers
  - scaffold-pin-tests-20261025T133549-jay-flowers
  - scaffold-pin-tests-20261025T133552-jay-flowers
  - scaffold-pin-tests-20261025T145327-jay-flowers
  - scaffold-pin-tests-20261025T145334-jay-flowers
  - scaffold-pin-tests-20261025T145340-jay-flowers
  - scaffold-pin-tests-20261025T171526-jay-flowers
  - scaffold-pins-20261025T131742-jay-flowers
  - schema-contracts-20261102T051816-jay-flowers
  - schema-contracts-20261102T051817-jay-flowers
  - spec-decomposition-20261017T124833-jay-flowers
  - spec-traceability-20261104T145213-jay-flowers
  - test-architecture-20261028T202245-jay-flowers
  - test-coverage-20261025T183506-jay-flowers
  - test-fixtures-20261031T145549-jay-flowers
  - test-maintainability-20261031T003533-jay-flowers
  - test-quality-20261024T160650-jay-flowers
  - address-feedback-20261116T154201-jay-flowers
  - cli-tooling-20261108T194939-jay-flowers
  - command-contract-pins-20261108T171724-jay-flowers
  - command-contract-tests-20261105T161529-jay-flowers
  - command-contract-tests-20261105T161538-jay-flowers
  - command-contract-tests-20261105T161541-jay-flowers
  - command-evals-20261124T221205-jay-flowers
  - command-file-consistency-20261105T202312-jay-flowers
  - contract-testing-20261105T161526-jay-flowers
  - contract-testing-20261105T203839-jay-flowers
  - contract-testing-20261105T214916-jay-flowers
  - contract-testing-20261105T214916-jay-flowers-2
  - contract-testing-20261105T225122-jay-flowers
  - contract-testing-20261125T063652-jay-flowers
  - contract-tests-20261105T203842-jay-flowers
  - contract-tests-20261105T214916-jay-flowers
  - contract-tests-20261110T185026-jay-flowers
  - contract-tests-20261116T035715-jay-flowers
  - documentation-20261110T185019-jay-flowers
  - instruction-lint-20261116T081928-jay-flowers
  - instruction-quality-20261108T183209-jay-flowers
  - instruction-quality-20261110T151956-jay-flowers
  - instruction-quality-20261110T203031-jay-flowers
  - instruction-quality-20261110T231546-jay-flowers
  - instruction-quality-20261116T113927-jay-flowers
  - instruction-quality-20261116T115724-jay-flowers
  - instruction-quality-20261125T043711-jay-flowers
  - issue-triage-20261102T033530-jay-flowers
  - review-dispatch-20261103T111110-jay-flowers
  - review-dispatch-20261104T225835-jay-flowers
  - review-dispatch-20261105T143456-jay-flowers
  - review-dispatch-20261105T143459-jay-flowers
  - review-dispatch-20261105T150357-jay-flowers
  - security-20261110T194945-jay-flowers
  - spec-authoring-20261115T014031-jay-flowers
  - spec-traceability-20261104T145208-jay-flowers
  - spec-traceability-20261107T165624-jay-flowers
  - test-assertions-20261105T150400-jay-flowers
  - test-quality-20261104T200847-jay-flowers
  - test-quality-20261105T143503-jay-flowers
topic: command-contract-tests
synthesis_model: gpt-6.2-sol
---

# Command Contract Tests

Go command-contract tests guard command-to-tool routing in command prose; TS-side tool tests cover the tool contract, and explicit TS parity tests can also read command prose to check it against a tool-owned contract. [command-contract-tests-20261105T161541-jay-flowers, contract-testing-20261125T063652-jay-flowers]

## Current State (October 2026)

### What is pinned today

- `internal/scaffold/command_contract_test.go` pins command content for four command files via
  `assertCommandCopies`: `uf.review-council.md`, `uf.triage-issue.md`, `uf.address-feedback.md`,
  `speckit.testreview.md`. It loads embedded assets, so one assertion covers both canonical and
  mirror copies.
- `internal/scaffold/scaffold_test.go` (`TestUnleashCommand_*` subtests) pins `uf.unleash.md`
  tool routing. All 8 `write_unleash_summary` params are pinned (step-10 subtest): `change_name`,
  `tier`, `feature_dir`, `review_verdicts`, `learnings_stored`, `whatWasBuilt`, `howToVerify`,
  `testResults`.
- `resolve_base_ref` and `dispatch_review_runs` have Go pins (scaffold_test.go:613-657);
  `clear_progress` still does not.

The November census found content pins in `internal/scaffold/command_contract_test.go` for `uf.review-council`, `uf.triage-issue`, `uf.fix-ci`, `uf.address-feedback`, `speckit.testreview`, `uf.review-pr`, and `uf.unleash`; the migrated `uf.finale.md` and `uf.rebase-pr.md` consumers in PR #948 had none. [command-contract-tests-20261105T161541-jay-flowers] Check coverage per command: grep the TS plugin and Go scaffold test trees separately, and do not count a bare tool-name assertion as protection against argument drift. [command-contract-tests-20261105T161541-jay-flowers] For copy-aware content pins, `loadCommandCopies` checks the live command and the scaffold mirror, and `normalizeCommandText` allows matching modulo case and whitespace. [command-contract-tests-20261105T161538-jay-flowers, contract-tests-20261116T035715-jay-flowers]

`TestEmbeddedAssets_MatchSource` and `TestAssetPaths_MatchExpected` check parity, not content: a matching edit that removes a required instruction from both copies can leave parity, registration, and count tests green. [test-architecture-20261028T202245-jay-flowers]

Drift parity plus manual validation has precedent for address-feedback compression guards, but structural pins are the stronger precedent for load-bearing instructions, including protection-block delimiters, resume guards, validation regexes, and force-with-lease and never-push-base rules. [test-architecture-20261028T202245-jay-flowers]

### Derivation rules

- Pin derivation is mechanical and complete or it is wrong.
- Parameter lists come from the tool's zod input schema, never the routing-critical subset.
  Every unpinned required parameter on a warn-and-continue path is a silent-regression window:
  a prose regression surfaces only at runtime INVALID_INPUT, where the fallback silently
  degrades the consumer (`/uf.finale` drops to no-artifact mode).
- Call sites come from the spec's enumerated union of MUST call sites at authoring time, not
  the span a review fix touched; feedback-driven pin extension systematically under-covers
  requirements that drew no feedback in the same diff.
- Prefer per-span negative assertions ("via the Task tool" absent between two anchors — the
  `between()` + `strings.Contains` pattern over `assetContent`) over command-wide greps, which
  dilute the check and false-positive on legitimately unchanged prose.

- Decompose an enumerated MUST into one task and one routing pin per site, then verify every site in the deployed artifact against both the mandated tool and the forbidden alternative rather than trusting task checkmarks. [spec-decomposition-20261017T124833-jay-flowers]
- Map each requirement's scenarios to concrete assertions or recorded, justified exemptions; a list of suites and test mechanisms is not a scenario inventory. [review-dispatch-20261031T003537-jay-flowers]
- Pin exact required user-visible guidance as well as error codes and  in PR 949, checking the code and quoted path did not protect the instruction to copy the path exactly rather than retype it. [spec-traceability-20261104T145213-jay-flowers]
- For replacements, pair a positive pin for every new MUST with an absence pin for each removed instruction, including sibling requirements outside the spec's enumerated test mandate; use distinctive old wording such as “exactly once WITHOUT provenance” to avoid matching surviving prose. [command-contracts-20261102T045335-jay-flowers]
- Compare candidate feedback fixes against existing pins to expose any change in tested behavior or review scope, but do not equate preserving those pins with testing the fix: re-derive the inventory from the post-fix design and command text and add bounded pins for new marker fields, checkpoint shapes, recovery branches, and early exits in the same change. [feedback-triage-20261029T132012-jay-flowers, command-contract-tests-20261029T154757-jay-flowers]

- When one PR carries multiple prose-to-tool migrations, inventory each migration independently: enumerate tool mentions, separate actual invocations from guardrails and explanatory prose, and pin each consumer site's own arguments, stop rules, and success reporting in both copies. [command-contract-tests-20261105T161529-jay-flowers, command-contract-tests-20261105T161538-jay-flowers] PR #948 added `TestUnleashCommand_SkillReferenceRule` for #934 but left the #947 push migration unpinned until council review caught it across two rounds. [command-contract-tests-20261105T161538-jay-flowers]
- Test both regression directions for push routing: dropping `branch` or `expected_sha` fails closed with `INVALID_INPUT`, while restoring a raw `git push --force-with-lease` fallback fails open by bypassing `BRANCH_MISMATCH` verification, the explicit refspec, and the expected-SHA lease. [contract-testing-20261105T161526-jay-flowers] A correct tool call can coexist with the old fallback, so pin absence at each affected site and match the raw invocation form rather than banning legitimate mentions in guardrails. [contract-testing-20261105T161526-jay-flowers, command-contract-tests-20261105T161529-jay-flowers, command-contract-tests-20261105T161538-jay-flowers]
- At review time, count the spec delta's scenarios against the test's clause table, then compare each scenario's full THEN clause against every consuming template before choosing fragments. [review-dispatch-20261104T225835-jay-flowers, review-dispatch-20261105T143456-jay-flowers, test-quality-20261105T143503-jay-flowers] PR #949's `TestCommandContracts_ArtifactSourcedLessons` covered four of five RD-FR-056 scenarios; “Failed finalization stores nothing” lacked a pin even though the consumers carried fail-closed prose. [test-quality-20261105T143503-jay-flowers] In `uf.unleash.md`, pinning the existing instruction to skip storage and say so would have frozen weaker wording that did not require reporting the proposals as stranded in the dispatch store; strengthen the live and mirrored prose to meet the spec before pinning it. [review-dispatch-20261105T143456-jay-flowers] Use one shared copy-loop assertion where the wording is uniform, such as “the loaded plugin predates durable proposals,” and per-command clauses where it differs, unless the templates are first aligned. [review-dispatch-20261105T143459-jay-flowers, test-quality-20261105T143503-jay-flowers]
- When a spec makes existing message content mandatory, add assertions in the same change: grep for distinctive wording, then assert the full mandated guidance in tests that reach the emitting error path. [spec-traceability-20261104T145208-jay-flowers] When `diffPathFailure` supplies the message through `validateDiffPath`, assert the content at both consuming tool boundaries, `build_review_prompts` and `read_diff_chunk`. [spec-traceability-20261104T145208-jay-flowers]

### Mechanical enumeration verification

- Never trust bucket naming or a spec's "remaining X" claim: grep every `Call \`` occurrence
  out of the command markdown, collect pinned tool names from the Go suites, and diff the sets.
  This settles whether a universal clause ("every invocation the command depends on MUST be
  pinned") matches the tasks that operationalize it before the spec lands with an unmet
  normative claim.

- A tool-name census is only the first pass: census each wiring site and pin a phrase unique to that site, since shared phrases let sibling sites mask deletions and changes in capitalization or hyphenation can hide sites from a literal search. [test-quality-20261024T160650-jay-flowers, scaffold-pin-tests-20261025T124632-jay-flowers]
- Verify each literal fragment with single-line grep; if wrapping hides the intended occurrence, choose a shorter site-unique phrase such as “never 3 more per resume” or give the site a unique single-line marker. [scaffold-pin-tests-20261025T145327-jay-flowers, scaffold-pin-tests-20261025T145334-jay-flowers]
- Derive count pins from the semantic inventory and verify that each site matches after normalization: `strings.Fields` collapses whitespace but retains blockquote `>` markers, so a wrapped site can escape the pin until a harmless reflow changes the count. [command-contract-tests-20261029T154752-jay-flowers]
- For multi-gate loops, audit added prose by entry, body, exit, and summary; independently guard failure classification, each exhaustion exit, green supersession at the checkpoint site, and behavior restated in Guardrails, which a span ending at that heading cannot see. [scaffold-pin-tests-20261025T171526-jay-flowers]

Test fragments against the normalized text of their intended span, not merely the whole file: in PR #955 the wrapped blockquote normalized to “per section > 1.2.1,” so a clause labeled for the session-resume guard actually matched only the plain TodoWrite paragraph. [contract-testing-20261105T225122-jay-flowers] Use a site-unique single-line fragment such as “the re-check is unconditional on resume,” or reflow the passage so the intended fragment matches. [contract-testing-20261105T225122-jay-flowers]

### Value pinning

- Phrase-presence pins cannot detect numeric bounds or classification rules embedded in prose.
  When a command rewrite introduces governance-relevant limits — retry bounds ("at most twice"),
  default-deny failure classification — pin the exact bound and classification language
  explicitly, mirroring the one-call mandate and detached-HEAD fail-closed pins. Gate-protected
  values (review retry limits per AGENTS.md) otherwise drift silently.

- Derive exact CLI invocation pins from the spec's normative strings, not the task list; `gh pr checks <PR_NUMBER> --json name,state,bucket,link` is a data contract because downstream steps derive run IDs from `link`, just as readiness fields drive path selection. [command-contract-tests-20261029T060642-jay-flowers]
- In `opsx/uf-fix-ci`, `TestCommandContracts_FixCiCommandStructure` pinned the run-ID regex and exact rerun invocation but missed both FR-002 fetch invocations slated for rewiring in issue #861. [command-contract-tests-20261029T060642-jay-flowers]
- For forbidden operations, census all syntactic forms, including raw shell and indirect equivalents: banning `git_merge` and obvious PR verbs does not ban `git merge` or `gh pr update-branch`, and an unbounded substring for `git merge` can reject legitimate `git merge-base` prose. [command-contract-tests-20261029T115043-jay-flowers]

Option-label and option-array pins in `TestQuestionToolPresentationContractGates` lock presentation, not behavior: for `uf.review-pr.md` and `uf.address-feedback.md`, add behavioral fragments for thresholds such as a 200-line delta cap, eligibility conditions, sensitive paths, attempt caps, and the absence of a removed gate. [command-contract-pins-20261108T171724-jay-flowers] Use the `assertCommandCopies` clause tables or the `assertFragments` checks in `internal/scaffold/scaffold_test.go`; precedents include `TestCommandContracts_ReviewPrSelfAuthoredMapping` for #942, the legacy-fragment guards, and the bounded mechanical retry pin. [command-contract-pins-20261108T171724-jay-flowers]

Before editing `uf.address-feedback.md`, read the pins in `internal/scaffold/command_contract_test.go`: on #1029, quoting the Section 4.5 label “No -- skip posting” in a new paragraph violated the exact per-file label count, whereas “skip-posting path” did not add another occurrence. [address-feedback-20261116T154201-jay-flowers] Preserve verbatim behavioral clauses such as “it files each file item's issue before its reply (one retry; a file item whose issue still fails is not posted or resolved),” and do not restore the hand-written 4.7 JSON template, “scan existing files for the highest round number,” or “after the artifact is written, call clear_progress.” [address-feedback-20261116T154201-jay-flowers] Copy the edit to `internal/scaffold/assets/opencode/commands/` byte-for-byte and run `go test ./internal/scaffold/...`; lint does not catch the label-count failure. [address-feedback-20261116T154201-jay-flowers]

### Structural pins and detector tests

- Combine presence clauses, normalized occurrence counts, and forbidden fragments for command choreography: presence detects deletion, counts catch duplicate routing or posting, and forbidden fragments catch restored shell paths even if the correct tool prose remains. [contract-tests-20261116T035715-jay-flowers] `TestCommandContracts_TriageIssuePostingStructure` for #1049 follows `TestCommandContracts_FixCiCommandStructure` and bans retired forms such as `gh issue comment` and `--method POST`. [contract-tests-20261116T035715-jay-flowers] Check exact punctuation, including em dashes and backticks, against the live command; then temporarily restore the old shell form or remove a required clause, verify the focused content assertion fails, and restore the command byte-for-byte. [contract-tests-20261116T035715-jay-flowers]
- For positional contracts, compare anchor indices with `strings.Index` and fail with `t.Fatalf` if either anchor is missing; a presence table cannot detect reordered instructions. [contract-testing-20261105T203839-jay-flowers, contract-tests-20261105T203842-jay-flowers] Run the structural assertion through `loadCommandCopies(t, name, true)` and select the first normative occurrence, not a conditional mention elsewhere. [contract-tests-20261105T203842-jay-flowers]
- A scan of clean repo assets exercises only the detector's no-violation path, so share the detector pattern with table-driven positive controls for quoted, unquoted, spaced, and dashed forms, plus documented no-match cases. [contract-tests-20261110T185026-jay-flowers] For heredoc rejection, scan per line and require an identifier after the opener: this catches heredoc variants and here-strings while avoiding workflow gate and conflict markers that lack an identifier there. [security-20261110T194945-jay-flowers] Include agent and skill template directories in the scan scope rather than leaving executable instruction surfaces outside the guard. [security-20261110T194945-jay-flowers]

### Baseline readings

- When multiple command files document an identical tool-output contract sentence, a single
  golden test executing one site's documented inputs pins the shared field set but leaves the
  other sites' documented input variants unexercised. State which reading the drift baseline
  uses: "N sites pinned" can mean N per-site executions or one execution per distinct contract
  sentence.
- Prefer one golden case per documented input shape, or phrase requirement and baseline as
  contract-sentence-scoped. Current baseline: 44-of-48 with 4-per-variant coverage.

Line labels in `.opencode/test/golden-output-shape.test.ts` and `.opencode/test/dispatch-review-runs.test.ts` are documentation, not assertions; a green suite verifies call shapes, not cited locations. [golden-tests-20261031T003547-jay-flowers, golden-tests-20261031T003550-jay-flowers, test-maintainability-20261031T003533-jay-flowers]

When command markdown changes, grep each referenced tool in the current files and remap every affected label and census entry to its actual call site, including unchanged regions; old labels can mix refresh epochs, so applying a uniform line offset is unreliable. [golden-tests-20261031T003547-jay-flowers, golden-tests-20261031T003550-jay-flowers, test-maintainability-20261031T003533-jay-flowers]

When a command retires a direct call because another tool now makes it, grep `.eval/fixtures` for the moved tool and reconcile `tool_called` and `tool_output_matches` assertions in the fixture YAML. [command-evals-20261124T221205-jay-flowers] When `acquire_intent_context` moved inside `dispatch_review_runs`, stale fixture expectations could pass local `make check` because the report-only evals run separately in nightly `ci_eval`. [command-evals-20261124T221205-jay-flowers]

## Delegation and checkpoint pins

Give each prompt-only `uf_delegate_command` call a dedicated heading-bounded subtest in `internal/scaffold/scaffold_test.go`: require the tool, `prompt:`, and required `task_classification:`, and reject `command_path:` and “via the Task tool” within that call's span. [scaffold-pins-20261025T131742-jay-flowers, test-quality-20261024T160650-jay-flowers]

Check omitted parameters by their colon-suffixed labels, including `checkpoint_step:` if pinned, rather than banning bare names that valid omission instructions mention. [scaffold-pin-tests-20261025T131744-jay-flowers, scaffold-pin-tests-20261025T131746-jay-flowers]

Before adding a parameter mention or narrowing a negative, census mentions in the extracted span at base and head, and census every call in the old span; give each previously covered call its own bounded guard in the same diff and record the inventory in the narrowing comment. [scaffold-pin-tests-20261025T133549-jay-flowers, scaffold-pin-tests-20261025T133552-jay-flowers, scaffold-pin-tests-20261025T145340-jay-flowers]

In PR 815, the Step 5 quick-tier, per-task, and fix-loop prompt-only calls shared a broad negative; narrowing it to per-task and re-guarding only the fix loop left the quick-tier call exposed. [scaffold-pin-tests-20261025T145340-jay-flowers] Before narrowing, the fix loop already inherited the broad negative, but that coverage could not detect its call being dropped or its classification being stripped. [scaffold-pin-tests-20261025T131746-jay-flowers]

Pin repeated checkpoint fields separately at each writer using unique continuation text, and pin the resume/read-back and budget semantics independently of the fields themselves. [scaffold-pin-tests-20261025T145334-jay-flowers, scaffold-pin-tests-20261025T145327-jay-flowers]

When a shape changes, grep every writer of the same `command`/`step` pair, including completion markers that claim parity with iteration writers; marker presence cannot prove that every writer overwrites all fields of shallow-merged state. [command-design-20261029T154744-jay-flowers]

Verify recovery in the design, the actual reset transitions, and the terminal guidance: in PR 868, the promised fresh-budget reinvocation was unreachable while exhausted stops persisted the capped counter and `clear_progress` ran only on success. [feedback-triage-20261029T132012-jay-flowers]

When adding a branch-keyed progress invariant, reconcile every pre-existing call path, especially resume instructions that execute before the main flow. [command-file-consistency-20261105T202312-jay-flowers] In PR #955 for #954, the `uf.address-feedback.md` session-resume guard initially called `get_progress` before Section 1.2.1's `gh pr checkout`, risking a read or write under the wrong branch key. [command-file-consistency-20261105T202312-jay-flowers] Defer recovery reads until the branch-establishment section and make the resume re-check unconditional: checkout has no checkpoint of its own, so jumping to the first incomplete phase can bypass it. [command-file-consistency-20261105T202312-jay-flowers]

Pin Section 1.2.1 before the first `**CHECKPOINT**` block, not before the first mention of `get_progress`, which can legitimately appear earlier in the resume guard. [contract-testing-20261105T203839-jay-flowers, contract-tests-20261105T203842-jay-flowers] That ordering check protects the main flow, not early conditional instructions: separately pin the corrected session-resume guard, TodoWrite resume wording, and other affected branches using unique phrases verified in their own spans. [contract-testing-20261105T214916-jay-flowers, contract-testing-20261105T214916-jay-flowers-2, contract-tests-20261105T214916-jay-flowers, contract-testing-20261105T225122-jay-flowers] In PR #955, the clauses for Sections 1.2.1 and 4.4 and the first-checkpoint ordering test would all pass if the corrected resume and TodoWrite text were reverted; compare every changed instruction site against the clause table, using the fix-ci and review-council resume-guard tests as precedents. [contract-testing-20261105T214916-jay-flowers, contract-testing-20261105T214916-jay-flowers-2, contract-tests-20261105T214916-jay-flowers]

When the spec requires consumption-time derivation, derive the value inside the consuming tool from the named registry, not from an agent-selected delegation envelope. [instruction-quality-20261116T115724-jay-flowers] In PR #1157, PTB-FR-004 requires remaining budget from `resolveInheritedDeadline` on the current session; a delegation result is stale after intervening gates and fix loops, and choosing among previous envelopes depends on conversation context that may be gone on resume. [instruction-quality-20261116T115724-jay-flowers]

## Choose the test that observes the contract

- **Prompt behavior versus script behavior.** Acceptance-criteria evaluation lives in markdown agent instructions and needs prompt-based fixtures rather than Go unit tests; the council pipeline's `test-pipeline.sh` instead checks `build-prompt.sh` and `run-review.sh` behavior with `grep -qF` against files, avoiding piped `echo` assertions under `set -o pipefail`. [acceptance-criteria-review-20260929T223348-jay-flowers]
- **Registered descriptions.** In issue #872, scenario RD-CF-002's forwarding guidance was not enforced by mirror identity, a string-type check, or command-file phrase pins; lock the actual registered description with a content assertion such as `expect(toolDef.description).toContain(...)`. [review-dispatch-20261031T003537-jay-flowers]
- **External CLI schemas.** Verify field names against the exact subcommand at authoring time, derive mocks from its documented or captured real response, and run a real exact-field smoke test where feasible. [gh-cli-20261101T213514-jay-flowers, gh-cli-contracts-20261101T213525-jay-flowers]
- **External CLI failure example.** In gh 2.91.0, `gh pr checks --json` exposes `name`, `state`, `bucket`, and `link`; the fabricated `conclusion` and `detailsUrl` fixtures for `uf_finale_ci_poll` hid a deterministic unknown-field failure that sent `/uf.finale` to manual polling despite green tests. [gh-cli-20261101T213514-jay-flowers, gh-cli-contracts-20261101T213525-jay-flowers] Correct the spec, command prose, and tool together when the external contract proves wrong, using the schema-aligned `fetch_pr_checks` implementation as a reference. [gh-cli-20261101T213514-jay-flowers]
- **Consumer observability.** For gate wiring, verify the harness can distinguish exit codes 0 pass, 1 check failure, and 2 internal error, and can parse the command's JSON; command-local tests, configuration, and hook documentation alone do not meet the integration acceptance bar. [gate-automation-20261102T041754-jay-flowers]
- **Recorded invocations.** A “not invoked” guard should match stable command identity, such as `strings.HasPrefix(call, "specify init")`, not today's full argument string; leave exact flags to positive assertions so adding `--force` cannot make the negative silently pass. [assertion-depth-20261025T183508-jay-flowers]
- **Adjacent branches.** When a no-op becomes visible, test the branch state together with each upstream no-result gate: for the SpecKit sentinel, a present sentinel plus a missing binary distinguishes the required `LookPath` ordering from wrongly reporting “already configured.” [test-coverage-20261025T183506-jay-flowers]
- **Runtime versus usage failures.** For Cobra `RunE` errors, verify that runtime failure suppresses `Usage:` while help and invalid flags preserve usage output; capture output through the command's injected writers so the test distinguishes a runtime-only suppression from blanket root `SilenceUsage`. [issue-triage-20261102T043515-jay-flowers]
- **Fixture preconditions.** When appending YAML to a deployed file in `TestRun_ReviewerCapabilitiesPreservedOnRerun`, assert the trailing newline before appending or stop claiming the fixture is well-formed; byte preservation alone does not establish YAML validity. [test-fixtures-20261031T145549-jay-flowers]
- **Producer conformance.** Round-trip real writer output through the versioned schema and keep requiredness in one source of truth: in issue #557, curated fixtures all included `context`, but `WriteArtifact` passed nil and the writer's `omitempty` omitted the required provenance key. [schema-contracts-20261102T051816-jay-flowers, schema-contracts-20261102T051817-jay-flowers] Reconcile the spec, schema documentation, schema, and writer by emitting the required field rather than weakening the spec-mandated contract. [schema-contracts-20261102T051816-jay-flowers]

- **Failure-code parity.** When every consumer must handle every tool failure code, have TS iterate the tool's exported code list against each canonical and scaffold command copy, so a new code fails the suite even if the Go clauses have not changed. [contract-testing-20261125T063652-jay-flowers] The `review_head_root` tests pair this with `TestCommandContracts_ReviewPrHeadRoot` and `TestCommandContracts_ReviewCouncilHeadRoot` and a bounded `assertGatePathHasNoCheckout` guard against checkout, switch, or stash choreography in the gate. [contract-testing-20261125T063652-jay-flowers]
- **Tool-boundary rejection.** Invoke the tool with combinations the spec requires it to reject; pure builder fixtures could not catch PR #929's missing `ConsolidateDispatchInputSchema` refinement for `detail: "summary"` plus `provenance`. [review-dispatch-20261103T111110-jay-flowers] The tool-level inventory in design D7 also covered default-full compatibility, unknown-detail rejection, and ensuring the compact wrapper is not a payload. [review-dispatch-20261103T111110-jay-flowers]
- **Complete output shapes.** Derive expected values from a shared fixture, but assert every documented field or the exact key set: a partial `toMatchObject` lets field drops pass, and statement coverage stays green if the producing branch still runs. [review-dispatch-20261105T150357-jay-flowers, test-assertions-20261105T150400-jay-flowers] PR #949's `read-dispatch-artifact.test.ts` summary test checked only 6 of 11 keys, leaving `mode`, `verdict_reason`, `run_counts`, `coverage`, and `workflow_result` unpinned; the RD-FR-049 consolidate golden test demonstrates exact key-set checking. [review-dispatch-20261105T150357-jay-flowers, test-assertions-20261105T150400-jay-flowers]
- **Exact CLI positives.** Inject `ExecCmdInDir` or `ExecCmd` fakes keyed by the complete command string and assert the recorded event sequence; `internal/scaffold/plugin_activation_test.go` uses this to pin flags such as `--no-package-lock` without running npm. [test-quality-20261104T200847-jay-flowers]
- **Composed wiring coverage.** Test a MUST that orchestrates a helper at the orchestrator boundary, where the guard, ordering relative to skip or idempotency checks, and write-group reporting are visible. [spec-traceability-20261107T165624-jay-flowers] In PR 957, SC-FR-003's foreign-lock and fresh-target clauses had `Run()` tests, but helper-only tests of `preservePluginDevDependencies` did not verify the deploy-loop merge; enumerate all MUST clauses, including those without a scenario, to catch uneven depth. [spec-traceability-20261107T165624-jay-flowers]
- **Deterministic reporting versus agent relay.** A no-LLM fixture can assert deterministic component output, not a model's relay, presentation, or comparison; name and exercise the producing tool, or move the assertion to a command eval. [spec-authoring-20261115T014031-jay-flowers] In harden-spec-review-gate, HARDEN-004 assigned the relay to `/uf.run-pipeline-plan`, while HARDEN-005(d) and design Decision 5 tried to verify that relay in a mock-store fixture. [spec-authoring-20261115T014031-jay-flowers] When a prescribed line interpolates only structured result fields, return it pre-rendered from the tool for verbatim insertion, keep one example near the consuming decision, and golden-test the exact string. [instruction-quality-20261125T043711-jay-flowers] Examples include `uf_preflight_declared_checks` rendered output and `review_head_root` fields such as `provenance_line`, `not_run_line`, and `gaze_skip_note`; PR #1211 showed how prose-carried formats accumulate duplicate definitions across verdict blocks, assembly rules, and command references. [instruction-quality-20261125T043711-jay-flowers]

## Related authoring and triage checks

- **Extracting prose into tools.** Reconcile a proposed tool signature with existing gather-tool outputs and the current command span: issue #667 sketched template detection for `generate_pr_body` despite `uf_finale_pr_context` already supplying `templateSections`, and omitted Known Issues and How-to-Test/Demo inputs consumed by the prose. [issue-triage-20261102T031733-jay-flowers] Recheck stale issue line ranges in the working tree and identify the target prose with text anchors. [issue-triage-20261102T031733-jay-flowers]
- **Scope tables.** Compare entries against tools actually detected, check analogous dependency-file coverage across ecosystems, and justify different scope breadth among tools in the same ecosystem; standalone entries for CI-discovered commands, missing Python dependency files, and inconsistent Go tool scopes were independently found in review. [pre-flight-scope-filter-20260817T195634-jay-flowers]
- **Convention changes.** Check both `AGENTS.md` and the applicable pack before accepting a guidance-gap claim; `go.md` encourages table-driven tests, but the reported gap was guidance to extend existing tables rather than duplicate logic, and Go-specific additions can live in `go-custom.md` instead of always-loaded guidance. [issue-triage-20261102T041008-jay-flowers]
- **New convention packs.** Plan the pack file and both registry paths together: add the filename to `knownNonEmbeddedFiles` in `internal/scaffold/scaffold_test.go`, and for governance-style packs follow the `review-voice.md` skip precedent in `TestValidateConventionPack_AllPacksValid` in `internal/schemas/packvalidator_test.go`. [convention-packs-20261031T213220-jay-flowers]
- **Installability.** Separate runtime independence and graceful fallback from intentional shared-contract coupling: `alwaysDeployedPacks` co-deploys core conventions used by writers and reviewers, so confirm current install granularity from the `uf init` flags rather than inferring it from runtime fallback behavior or a proposed flag. [composability-20261102T052134-jay-flowers]

- **Coordinated extraction.** Before moving a DE-005 choreography chain into a tool, enumerate its branches to verify it is judgment-free, confirm the tool already has the required prompt, structured result, capture seams, and retry classification, and grep all spec and design artifacts for prose-bound mandates. [instruction-quality-20261116T113927-jay-flowers] PR #1157's never-blank-retry mandate was in PTB-FR-003, design D3, and the command itself; update all carriers and keep acceptance observable at the tool boundary. [instruction-quality-20261116T113927-jay-flowers]
- **Residual input scope.** When moving a filter into a tool, say to pass the complete confirmed list unchanged, explicitly including previously filtered items; wording that names only those items invites the caller to omit everything else. [instruction-quality-20261110T151956-jay-flowers] In PR #1007, `postFeedbackReplies` could then compute completion and checkpoint against only the supplied subset. [instruction-quality-20261110T151956-jay-flowers]
- **Retired output contracts.** Grep the whole instruction load set—commands, agents, skills, and packs—for both the old literal and distinctive contract wording, then classify every hit even in files the design says are unaffected. [instruction-quality-20261110T203031-jay-flowers, instruction-quality-20261110T231546-jay-flowers] For RD-FR-058, searching for the `512` bound and capped-preview wording distinguished retired proposal claims from unrelated dispatch error-summary and skill-absence bounds. [instruction-quality-20261110T203031-jay-flowers, instruction-quality-20261110T231546-jay-flowers]
- **Human gates at the tool boundary.** A required fail-closed `gate_confirmed` parameter on `post_github_review` makes refusal directly testable, forces resumed sessions to supply confirmation, and keeps the human decision at the boundary per DE-006. [issue-triage-20261102T033530-jay-flowers] For no-behavior-change migrations such as #664, require characterization tests that enumerate verdict mappings, selection and cap rules, formats, and probe ordering instead of accepting a bare equivalence claim. [issue-triage-20261102T033530-jay-flowers]
- **Runtime wrappers.** Check `.uf/scripts/` and the Makefile before writing a CLI invocation into a persona, command, or skill; route through the wrapper and change the frontmatter shell allow and prose invocation together. [cli-tooling-20261108T194939-jay-flowers] A wrapper that preserves exit 2 for could-not-run with remediation and exit 1 for findings is part of the contract: direct runtime calls can turn dependency or capability errors into apparent findings, especially on a fresh checkout without `node_modules`. [cli-tooling-20261108T194939-jay-flowers] Record exceptions where no wrapper exists, as for `tool-inventory.ts`, and glob the persona class in guard tests; PR 959 guarded `divisor-linguist.md` while `divisor-determinism.md` went node-direct. [cli-tooling-20261108T194939-jay-flowers]
- **External text ingestion.** Carry the existing UNTRUSTED delimiters or bounded-untrusted framing into every new path that reads external diffs, reviews, or comments, and mirror the edit into the scaffold asset. [instruction-quality-20261108T183209-jay-flowers] PR 993's `uf.review-pr.md` Step 3.12 light path read the compare diff and prior review text bare in the fully tooled parent, although the full-council route and Step 4c already framed the same content; scrutinize parent ingestion especially closely because restricted children do not have the same access. [instruction-quality-20261108T183209-jay-flowers]
- **Intentional duplication.** For a guard that must be repeated verbatim, use an IL-050 suppression comment naming the byte-exact contract test rather than extracting the block to a pack. [instruction-lint-20261116T081928-jay-flowers] `TestCommandContracts_SyntheticPromptNotConsent` is the audit point for three live and three embedded copies; the whole-tree lint info count stayed unchanged after the mirroring. [instruction-lint-20261116T081928-jay-flowers]
- **Document test-enforced rules.** When adding an authoring rule, check whether `AGENTS.md` or the governing pack needs a short record; a test plus prose in one template is not a documented convention. [documentation-20261110T185019-jay-flowers] The #1011 / PR #1024 heredoc guard runs in the meta repo, but `uf init` deploys templates without that Go guard, so the single corrected template was the rule's only carrier in deployed repos. [documentation-20261110T185019-jay-flowers] The clarification-marker grammar in `AGENTS.md` and documentation issues #781 and #791 for DE-007 and DE-008 are precedents for recording conventions explicitly. [documentation-20261110T185019-jay-flowers]

## History

- **2026-10-14**: Phrase-presence pins miss numeric bounds and classification rules in prose;
  pin exact governance-relevant values.
- **2026-10-17 (PR 745 r2)**: Step-10 `write_unleash_summary` pin checked 5 of 8 params; the
  demo-body params (`whatWasBuilt`/`howToVerify`/`testResults`), required by
  `WriteUnleashSummaryInputSchema` and read back by `/uf.finale` from the persisted artifact,
  were unpinned across the entire Go prose-contract suite. Later fixed: all 8 pinned.
- **2026-10-17 (PR 745 r4)**: Per-call-site pins added in response to feedback inherit the
  feedback's blind spots — the spec enumerated four migration surfaces (Steps 2/3 plan/tasks,
  per-task implement, Step 6 code-fix) but only the feedback-named fix-loop site was pinned;
  the Step 8 call site was missed across three rounds.
- **2026-10-17 (opsx/unleash-deterministic-tools)**: 4 delegation sites + 2 formatter
  invocations were pinned from earlier feedback while 7 of 8 `format_unleash_exit` variants and
  6 other enumerated tools (`uf_unleash_branch_gate`, `uf_unleash_detect_resume`,
  `scan_clarifications`, `resolve_clarification`, `parse_tasks`, `mark_task_complete`,
  `scan_conflict_markers`) remained unpinned until review caught the gap.
- **2026-10-17 (re-review protocol)**: A learning in observational tense with no fix in the
  diff and no tracking-issue reference marks an accepted-as-documented residual — a finding for
  the next round, not a re-raise of a dispositioned item.
- **2026-10-20 (issue #765)**: Bucket-based enumeration silently omitted `dispatch_review_runs`
  (Steps 5/9), the Step 6 forge worktree family, `resolve_base_ref`, and `clear_progress` from
  `uf.unleash.md`; `resolve_base_ref` and `dispatch_review_runs` have since gained pins
  (scaffold_test.go:613-657), `clear_progress` remains unpinned. Same issue: the 47/47/0
  baseline counted four `dispatch_review_runs` sites (identical seven-field sentence across
  `uf.triage-issue.md`, `uf.review-council.md`, `uf.review-pr.md`, `uf.address-feedback.md`) as
  pinned by the single #735 triage-input golden test while the spec requirement read per-site;
  re-scoped to 44-of-48 + 4-per-variant.
