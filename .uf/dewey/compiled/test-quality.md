---
topic: test-quality
tier: draft
compiled_at: 2026-12-21T09:40:44Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - test-quality-20261028T231800-jay-flowers
  - test-quality-20261029T155633-jay-flowers
  - test-quality-20261104T144146-jay-flowers
  - review-dispatch-20261104T143122-jay-flowers
  - review-dispatch-20261104T143127-jay-flowers
  - review-dispatch-20261104T144148-jay-flowers
  - review-dispatch-20261105T160430-jay-flowers
  - review-dispatch-20261110T195022-jay-flowers
  - review-dispatch-20261110T195028-jay-flowers
  - review-dispatch-20261110T195035-jay-flowers
  - review-dispatch-20261110T203017-jay-flowers
  - review-dispatch-20261110T203022-jay-flowers
  - review-dispatch-20261110T203033-jay-flowers
  - review-dispatch-20261110T212602-jay-flowers
  - review-dispatch-20261110T212608-jay-flowers
  - review-dispatch-20261110T231518-jay-flowers
  - schema-validation-20261105T161748-jay-flowers
  - test-quality-20261029T115915-jay-flowers
  - test-quality-20261029T152228-jay-flowers
  - test-quality-20261029T155631-jay-flowers
  - test-quality-20261102T150915-yvonne-devlin
  - test-quality-20261102T150915-yvonne-devlin-2
  - test-quality-20261103T111115-jay-flowers
  - test-quality-20261103T111118-jay-flowers
  - test-quality-20261104T224938-jay-flowers
  - test-quality-20261104T225837-jay-flowers
  - test-quality-20261105T154423-jay-flowers
  - test-quality-20261105T154426-jay-flowers
  - test-quality-20261105T154429-jay-flowers
  - test-quality-20261105T160438-jay-flowers
  - test-quality-20261105T161745-jay-flowers
  - test-quality-20261105T170138-jay-flowers
  - test-quality-20261105T170140-jay-flowers
  - test-quality-20261105T174850-jay-flowers
  - test-quality-20261105T183500-jay-flowers
  - test-quality-20261105T195340-jay-flowers
  - test-quality-20261106T180916-jay-flowers
  - test-quality-20261107T160210-jay-flowers
  - test-quality-20261107T160733-jay-flowers
  - test-quality-20261107T160735-jay-flowers
  - test-quality-20261107T180013-jay-flowers
  - test-quality-20261110T152000-jay-flowers
  - test-quality-20261110T152125-jay-flowers
  - test-quality-20261107T195541-jay-flowers
  - test-quality-20261108T231658-jay-flowers
  - test-quality-20261110T212613-jay-flowers
  - test-quality-20261115T003736-jay-flowers
  - test-quality-20261125T182611-jay-flowers
  - test-quality-20261126T163531-jay-flowers
  - test-quality-20261130T184223-jay-flowers
  - test-quality-20261130T193742-jay-flowers
  - test-quality-20261130T193744-jay-flowers
  - test-quality-20261214T003153-jay-flowers
  - test-quality-20261218T213117-jay-flowers
  - test-quality-20261218T215705-jay-flowers
  - test-quality-20261219T233530-jay-flowers
  - test-quality-20261219T233531-jay-flowers
  - test-quality-20261219T235850-jay-flowers
  - test-quality-20261220T000115-jay-flowers
  - test-quality-20261220T002341-jay-flowers
---

# test-quality

## Distinguish rounding modes at boundaries

When a test claims to cover truncation or rounding, use inputs where candidate implementations produce different results, such as `free_bytes + 1023` and `free_bytes + 1024` for whole-KiB flooring [test-quality-20261028T231800-jay-flowers]. Monotonicity checks cannot distinguish `Math.floor`, `Math.round`, and `Math.ceil`, because all three are monotone [test-quality-20261028T231800-jay-flowers].

In `run-timeout.test.ts`, the “whole KiB above the free window” example used 179_200 bytes, leaving 113_664 bytes after subtracting the 65_536-byte free window—exactly 111 KiB [test-quality-20261028T231800-jay-flowers]. All three rounding modes produced 166_500 ms for that input, so a regression to `Math.ceil` passed the entire suite despite the documented flooring contract [test-quality-20261028T231800-jay-flowers].

## Test exact thresholds with deliberate fixtures

Use synthetic fixtures at the exact edge of an inclusive threshold: realistic duplicates and nonduplicates may be far enough apart that changing the comparison or moving the threshold leaves every test green [test-quality-20261104T225837-jay-flowers, test-quality-20261105T154423-jay-flowers, test-quality-20261105T154429-jay-flowers]. For RD-FR-055, two sets of 13 unique non-stop-word tokens sharing exactly 6 must merge: their Jaccard score is 6/20, which rounds to the same IEEE-754 value as the literal 0.3 [test-quality-20261105T154423-jay-flowers, test-quality-20261105T154426-jay-flowers, test-quality-20261105T154429-jay-flowers]. A corresponding pair with one fewer shared token must stay separate [test-quality-20261104T225837-jay-flowers].

Test the minimum token count separately: an exactly-5-token pair with high Jaccard similarity but different token sequences must stay separate, while the existing exactly-6-token tie-break fixture already exercises a merge between different sequences [test-quality-20261105T154423-jay-flowers, test-quality-20261105T154426-jay-flowers, test-quality-20261105T154429-jay-flowers]. Calculate what existing fixtures actually exercise before calling an edge untested, but give contractual edges named tests so unrelated fixture changes cannot silently remove that coverage [test-quality-20261105T154423-jay-flowers, test-quality-20261105T154426-jay-flowers, test-quality-20261105T154429-jay-flowers].

## Assert fallback values, not just warnings

A degradation warning shows that a fallback path was taken, but it does not establish that the helper returned the correct fallback value [test-quality-20261029T155633-jay-flowers]. In review-dispatch, corrupting the review matrix makes `loadPolicies` throw during both limits resolution and per-run loading, so the run exits before persisting the derived window and the 600s fallback `base_ms` is never observable end to end [test-quality-20261029T155633-jay-flowers].

Assert the fallback value directly by exporting the helper for a unit test, or inject a stateful `loadPolicies` double that throws only on the first call so the downstream consumer can still succeed [test-quality-20261029T155633-jay-flowers].

## Check which entries survive truncation

When a cap keeps the first N entries of an ordered collection, asserting `toHaveLength(N)` and counting overflow warnings does not catch `slice(-N)` or other regressions that drop the earliest entries [test-quality-20261104T144146-jay-flowers]. Check the expected order-specific values at `[0]` and `[N-1]` in both the returned payload and the persisted artifact so the test also covers the write path [test-quality-20261104T144146-jay-flowers].

For the 512-proposal payload cap in `consolidate_dispatch` (RD-FR-054), PR 949 verified that 515 distinct 7-token proposals with pairwise Jaccard similarity of about 0.08 produced no deduplication merges, making the checks at `[0]` and `[511]` unambiguous [test-quality-20261104T144146-jay-flowers].

Give entries unique per-index markers and check that the first entry that should be dropped is absent; the findings-overflow tests use this alongside a last-kept marker to pin keep-first behavior [review-dispatch-20261104T144148-jay-flowers].

If either count overflow or per-entry shortening sets a truncation flag, test each trigger in isolation: keep the count within the cap with one over-length entry, then exceed the count cap using only short entries [test-quality-20261110T212613-jay-flowers]. A fixture that triggers both conditions cannot detect the removal of either one [test-quality-20261110T212613-jay-flowers].

## Test each validation surface and the wire format

Test graceful truncation separately from schema rejection: a producer that slices an array before validation cannot detect a missing or drifting maximum in either schema [schema-validation-20261105T161748-jay-flowers, test-quality-20261105T161745-jay-flowers]. For the RD-FR-054 proposal cap of 512, submit 513 individually valid entries directly to the runtime Zod validator and to the registered JSON Schema validator, and assert rejection on each surface [test-quality-20261105T161745-jay-flowers]. Apply the same pattern to the parallel bounds on findings, plan, advisories, and runs [test-quality-20261105T161745-jay-flowers].

A JSON marshal/unmarshal round trip can still pass when both sides use the wrong wire key; assert the raw keys or validate the serialized output against the registered JSON Schema [test-quality-20261102T150915-yvonne-devlin-2].

## Cover pre-read and in-loop size guards separately

For a size check that runs before reading, use `fs.truncate` to extend a small valid fixture to one byte over the limit; on sparse-file filesystems this avoids writing the full payload [review-dispatch-20261104T143122-jay-flowers, review-dispatch-20261104T143127-jay-flowers]. The 64 MiB guard in `read_dispatch_artifact` rejects that fixture before reading and returns `{status: "error", code: "invalid_artifact"}` [review-dispatch-20261104T143122-jay-flowers, review-dispatch-20261104T143127-jay-flowers].

A static file cannot isolate the in-loop guard, and appending concurrently makes the test timing-dependent [review-dispatch-20261105T160430-jay-flowers, test-quality-20261105T160438-jay-flowers]. In a separate test file, partially mock `node:fs/promises` with `vi.mock` and `importOriginal`, overriding `open` for one call to return a synthetic handle whose `stat()` reports a small regular file and whose `read()` delivers chunks past the cap [review-dispatch-20261105T160430-jay-flowers, test-quality-20261105T160438-jay-flowers]. Assert the size rejection and evidence that the pre-check passed: for a 64 MiB cap with 64 KiB chunks, 1024 reads land exactly on the cap and the 1025th must trigger the strictly-greater guard [review-dispatch-20261105T160430-jay-flowers, test-quality-20261105T174850-jay-flowers]. Make the mock eventually return EOF so deleting the guard fails the size-error assertion rather than hanging the suite or passing on an unrelated parse error [test-quality-20261105T160438-jay-flowers, test-quality-20261105T174850-jay-flowers].

## Preserve complete records under output budgets

When a tool result previews records a consumer may persist verbatim, copy each record whole or omit it; unlike display-only findings or warnings, a shortened record is corrupted even if it carries a truncation marker [review-dispatch-20261110T195022-jay-flowers, review-dispatch-20261110T203017-jay-flowers, review-dispatch-20261110T231518-jay-flowers]. In PR #955, the consumer ignored both the per-entry marker and the instruction to store from the artifact, so the fix removed partial proposal bodies from every retrieval mode rather than adding another warning [review-dispatch-20261110T195028-jay-flowers, review-dispatch-20261110T212602-jay-flowers]. In PR #1004, `consolidate_dispatch` previews at most 10 complete proposals, marks drops with `proposals_truncated`, and leaves the full records in the durable artifact for `dewey_store_learning` [review-dispatch-20261110T212608-jay-flowers].

Use the same compact JSON UTF-8 byte measure across builders, after assembly and escaping, so character counts cannot hide multibyte or escaped content [review-dispatch-20261110T195022-jay-flowers, review-dispatch-20261110T203017-jay-flowers, review-dispatch-20261110T203022-jay-flowers]. Drop trailing entries whole, stop explicitly when no droppable entries remain, and bound every remaining scalar and array so the result still fits at that point [review-dispatch-20261110T195035-jay-flowers, review-dispatch-20261110T203017-jay-flowers, review-dispatch-20261110T231518-jay-flowers]. State that termination and residual-size argument in the requirement; if the remainder is unbounded, cap it or narrow the guarantee instead of claiming a whole-result limit [review-dispatch-20261110T195035-jay-flowers].

The RD-FR-058 builders enforce the post-assembly 40,960-byte budget by dropping whole proposals, but that alone cannot bound validation-rejected results with an uncapped `errors` array [review-dispatch-20261110T195035-jay-flowers, review-dispatch-20261110T212602-jay-flowers]. Compact finalization therefore also caps errors at 5 entries of 256 characters and marks the loss with `errors_truncated` [review-dispatch-20261110T203033-jay-flowers]. Verify the whole-or-absent contract end to end through the real submit tool and artifact readback [review-dispatch-20261110T203022-jay-flowers].

## Test sanitization stage order at the cut boundary

If the contract says to redact before truncating, place a synthetic credential so the length limit cuts inside its value and assert that the result contains the redaction marker but neither the raw value nor its tail fragment [test-quality-20261125T182611-jay-flowers]. Redaction tests using short inputs and truncation tests using clean inputs can both pass after the stages are swapped, even though the retained credential fragment no longer matches the redaction regex [test-quality-20261125T182611-jay-flowers]. In PR #1206, `boundFinalText` documented this ordering in `.opencode/lib/report-recovery.ts` without a test that pinned it [test-quality-20261125T182611-jay-flowers].

## Test requirements, not coverage percentages

Map every enumerated fail-closed condition in a MUST clause to a named test, even when the accompanying scenario omits it: RD-FR-057’s reader scenario omitted the 64 MiB ceiling, and the suite’s aggregate coverage floors did not flag that single missing branch [review-dispatch-20261104T143122-jay-flowers, review-dispatch-20261104T143127-jay-flowers]. When multiple failures produce the same message, use separate fixtures for the distinct causes, such as malformed JSON, an empty field, and an injected read error, or name the test only for the cause it actually exercises [test-quality-20261105T183500-jay-flowers].

For a new input mode, invoke the real tool boundary with the valid mode and assert rejection of invalid values; helper tests and a passing coverage floor did not show that anyone had invoked `consolidate_dispatch` with `detail: "summary"` [test-quality-20261103T111115-jay-flowers]. For a requirement that enumerates a finite decision set, table-test every member and plausible exclusion, including relevant combinations such as a reply decision on an unresolved thread; statement coverage does not prove that the membership predicate was tested with each value [test-quality-20261110T152000-jay-flowers]. Assert specification literals for fixed budgets and caps, such as RD-FR-049’s 40,960-byte budget and 15/15/10/5 caps, rather than importing the production constants whose drift the test should detect [test-quality-20261103T111118-jay-flowers].

When a bug fix introduces a pure enum selector, add parameterized fixtures for every mapped value and an empty-input case, not just the verdict that exposed the bug [test-quality-20261115T003736-jay-flowers]. The test for `VERDICT_STATE_MAP` exercised `REQUEST_CHANGES` but left `APPROVE` and `COMMENT` unverified despite line coverage [test-quality-20261115T003736-jay-flowers].

Pin a numeric bound independently in each consuming suite so that implementation drift cannot move the expectation along with it [test-quality-20261130T193744-jay-flowers]. In PR #1295, the doctor suite defines `sanitizedModelMaxRunes` locally as 200 to check its expected string against SC-FR-017 rather than against the scaffold implementation constant [test-quality-20261130T193744-jay-flowers].

## Pin command contracts and consumer membership

A hardcoded list of command consumers verifies the wording in known files but cannot detect a new consumer [test-quality-20261107T195541-jay-flowers]. For a breaking tool-contract migration, pair positive phrase pins with a directory scan: every canonical and embedded command copy whose normalized text mentions the tool must belong to the census, and no copy outside the migrated set may retain the forbidden raw form [test-quality-20261107T195541-jay-flowers]. PR #948’s `TestCommandContracts_PushToolInvocationPins` illustrates why the push-tool migration needs both checks [test-quality-20261107T195541-jay-flowers].

Derive prose pins from the full Given/When/Then scenarios in the spec delta, not just visible edits such as table rows: extract each bullet and AND-clause and check that each has a matching assertion [test-quality-20261108T231658-jay-flowers]. In PR #990, the obligation to retain advisories as inline comments whichever event is used landed without a pin, and the self-authored paragraph’s existing `TestCommandContracts_ReviewPrSelfAuthoredMapping` pin did not cover the new sentence clarifying that an advisory verdict can map to `APPROVE` [test-quality-20261108T231658-jay-flowers]. Assert that retired conflicting prose is absent when the normalized fragment cannot also match its replacement, as with the old `| APPROVE WITH ADVISORIES | `​`COMMENT`​` |` row after `normalizeCommandText` [test-quality-20261108T231658-jay-flowers].

For removal scenarios, assert both that every specified fragment is gone and that every enumerated survivor remains; checking only the anchor that motivated the change covers neither the other removed fragments nor the surviving content [test-quality-20261219T235850-jay-flowers]. In `TestScaffoldOutput_NoWebsiteRuleReferences`, the anchor check covered embedded, deployed, and repository copies of the constitution, but SC-FR-001 also required eight surviving Development Workflow bullets and the absence of the removed bullet’s bold lead and exemption sentence [test-quality-20261219T235850-jay-flowers]. Drift detection skips `specify/` assets, and the doctor advisory scans only for the anchor, so neither covered the missing clauses [test-quality-20261219T235850-jay-flowers]. Pin each surviving bullet by its lead rather than freezing the entire document in a golden file, and assemble forbidden fragments by concatenation so the test source does not contain the literal text it bans [test-quality-20261219T235850-jay-flowers].

For a multi-line workflow input, assert every command in the block; use exact-value assertions for single-value inputs [test-quality-20261126T163531-jay-flowers]. In `internal/homebrew/workflow_test.go`, checking only `test -L` in `tap_install_check` left the `--version` invocation unprotected, while `go_install_check` already had an exact-value pin [test-quality-20261126T163531-jay-flowers].

When extracting a value from a command template, anchor to a marker unique to the target section, such as its “DELEGATE with” occurrence, or match the full distinguishing shape of the target sentence against whitespace-normalized text [test-quality-20261218T213117-jay-flowers, test-quality-20261218T215705-jay-flowers]. A first-occurrence slice can start in the Description list rather than the detail section, letting the first regex match capture a neighboring section’s budget [test-quality-20261218T213117-jay-flowers, test-quality-20261218T215705-jay-flowers]. In PR #1594 (issue #1577), `finale-delegation-budget.test.ts` read the preceding delegation’s 14400000 instead of the finale’s 1500000, so its wall-clock assertion still passed when the finale timeout was reverted to 600000 [test-quality-20261218T215705-jay-flowers]. Matching the sentence that specifies both a timeout in minutes and an `idle_timeout` distinguishes it from the preceding command-path ceiling [test-quality-20261218T213117-jay-flowers, test-quality-20261218T215705-jay-flowers]. Before landing a regression pin, temporarily revert the guarded value and confirm that the new test itself fails, rather than relying on an unrelated presence check that can catch a bare revert but miss a coordinated undersized retune [test-quality-20261218T213117-jay-flowers, test-quality-20261218T215705-jay-flowers].

## Verify wiring and downstream effects

A shared helper prevents formula drift, not argument-wiring drift: give each caller a non-default configuration and assert what that path does with it [test-quality-20261029T152228-jay-flowers]. Redispatch lacked a `per_run_timeout_tiers` test even though dispatch already had a 1200 s non-default case, so verify helper extraction and per-path tests independently [test-quality-20261029T152228-jay-flowers]. When invocation input and configuration both provide a same-named value with the same default, make them diverge and assert both provenance and effect; invocation `max_parallel_runs` of 2 versus a matrix cap of 4 distinguishes a multiplier of 1.15 from 1.45 [test-quality-20261029T155631-jay-flowers].

For a clamped timeout, advance fake timers past the effective window but not the requested timeout, then assert termination with kind `wall_clock`, the clamped `effective_ms`, and `budget_clamped` set; a correct calculation does not prove the deadline was registered and the timer armed with that value [test-quality-20261105T170138-jay-flowers]. For an idle watchdog, an all-failures sequence cannot distinguish ignoring failed probes from resetting the clock on each failure; show progress first, insert failures, then return a successful unchanged probe and assert the idle timeout is measured from the last actual progress [test-quality-20261105T170140-jay-flowers].

## Make negative assertions capable of failing

For a “MUST NOT report” requirement, put the excluded entity in the state that would trigger a report if it were included [test-quality-20261110T152125-jay-flowers]. A correctly installed user-added dependency cannot distinguish a shipped-only drift check from one that checks every dependency; use a mismatched or absent install and assert that the check still passes without naming it [test-quality-20261110T152125-jay-flowers].

When narrowing a file scan, put an in-scope control of the same shape alongside the excluded fixture in the same repository; assert that the excluded name is absent and the control name appears with its exact value, so skipping every file cannot pass [test-quality-20261219T233530-jay-flowers, test-quality-20261220T000115-jay-flowers]. The shipped-persona exclusion tests use a user-owned agent with a stale model pin as that control [test-quality-20261219T233530-jay-flowers]. Move existing fixtures off newly excluded basenames and comment on which original behavior each new basename isolates, so sorting, fail-open, sanitization, and no-pin tests do not pass merely because their files were skipped [test-quality-20261219T233531-jay-flowers, test-quality-20261220T000115-jay-flowers]. The SC-FR-017/018 narrowing relocated nine fixtures in `agent_model_pins_test.go` and `doctor_test.go` [test-quality-20261219T233531-jay-flowers].

Before asserting that every recorded command has a flag or argument, assert that the recorder is nonempty so a skipped command path cannot pass vacuously [test-quality-20261105T195340-jay-flowers]. Assert a success envelope explicitly before checking a false-valued field: a short-circuiting boolean can turn an error envelope into the expected false, and an unguarded conditional can skip its assertions entirely [test-quality-20261107T160210-jay-flowers]. Prefer comparison with the complete success envelope when the whole result is contractual [test-quality-20261107T160210-jay-flowers].

When an injected dependency makes a finding disappear, prove the test actually exercises that dependency by showing that the same fixture produces the finding with real reads [test-quality-20261130T184223-jay-flowers, test-quality-20261130T193742-jay-flowers]. In `TestCheckStaleAgentModelPins_FailOpenThroughReadFileSeam`, the stale-pinned fixture yields Warn with real reads and Pass with “no stale pins” when the injected reader returns `os.ErrNotExist`; bypassing the seam would leave the result at Warn [test-quality-20261130T184223-jay-flowers]. Alternatively, add a control subtest that requires a finding from a fixture known to produce one, as in `TestFindStaleAgentModelPinsFS_TemplateStillPins` [test-quality-20261130T193742-jay-flowers].

Use the same two-phase shape whenever a check is documented to fail open on a read error: `TestCheckStaleWebsiteRule_FailOpenThroughReadFileSeam` first asserts Warn with real reads, then makes `opts.ReadFile` fail and asserts Pass with the verbatim “not scanned (unreadable)” message in the same repository [test-quality-20261220T002341-jay-flowers].

## Exercise CLI scope and exit behavior at the boundary

Every artifact-scanning check needs branch-aware resolution and its own multi-change regression test [test-quality-20261102T150915-yvonne-devlin]. For a report-only scope such as `--only PATH`, have a scoped file reference a valid artifact outside the scope and assert that it is resolved; a fixture with only missing references cannot distinguish filtering findings after whole-repository analysis from filtering discovery before it [test-quality-20261107T160733-jay-flowers].

Test the could-not-run exit code by spawning the real entry point and provoking a failure inside it, for example with a dangling symlink where it reads a file [test-quality-20261107T160735-jay-flowers]. Assert exit 2 and a could-not-run message on stderr, distinct from findings exit 1, and separately exercise the wrapper’s missing-entry, missing-dependencies, and partial-install paths [test-quality-20261107T160735-jay-flowers].

## Keep review evidence and fixtures tied to shipped behavior

Treat retrospective notes committed in a PR as claims to verify against the shipped diff, not evidence that the proposed fixes landed [test-quality-20261029T115915-jay-flowers]. PR #860 recorded fixes for prompt-byte measurement, redispatch degradation wiring, and whole-KiB flooring tests that did not appear in the shipped source or tests [test-quality-20261029T115915-jay-flowers].

When deleting a shipped artifact, search for hashes, testdata mirrors, and inline expectations that pin it; once the artifact is gone, a test comparing two leftover copies only detects disagreement between those copies [test-quality-20261104T224938-jay-flowers]. If a fixture claims to mirror a canonical artifact, derive it from or compare it against that source; otherwise describe only the shape being exercised, since a partially updated fixture can remain internally consistent while its values drift [test-quality-20261107T180013-jay-flowers]. When a drift test changes from expecting a byte copy to expecting a transformed asset, update its failure message to explain the transformation rather than recommending a copy that reproduces the failure [test-quality-20261106T180916-jay-flowers].

Byte parity between a Go constant and a file generated from it cannot catch a missing mandated entry or a duplicate that appears on both sides; supplement parity with independent checks that name required entries and match complete lines [test-quality-20261214T003153-jay-flowers]. Match the test’s scope to the requirement: for SC-FR-013 in PR #1467, managed-region parity cannot see the unmanaged head or tail of `.gitignore`, so assert the unmanaged rule separately by checking exact-line overlap with the managed entries [test-quality-20261214T003153-jay-flowers]. Exact-line comparison needs no wildcard exemption because `*.log` is not the same line as `.uf/dewey/dewey.log` [test-quality-20261214T003153-jay-flowers].

## Open Conflicts

- One account of issue #969 says 12 council learnings were stored with bodies cut mid-word [review-dispatch-20261110T195022-jay-flowers].
- Other accounts say 11 of the 12 council learnings were cut mid-word [review-dispatch-20261110T203017-jay-flowers, review-dispatch-20261110T203022-jay-flowers, review-dispatch-20261110T203033-jay-flowers, review-dispatch-20261110T212602-jay-flowers, review-dispatch-20261110T231518-jay-flowers].
