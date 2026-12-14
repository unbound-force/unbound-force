---
topic: instruction-quality
tier: draft
compiled_at: 2026-12-14T09:45:10Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - instruction-quality-20261108T180822-jay-flowers
  - instruction-quality-20261108T180824-jay-flowers
  - instruction-quality-20261108T194941-jay-flowers
  - instruction-quality-20261108T194952-jay-flowers
  - instruction-quality-20261108T213321-jay-flowers
  - instruction-quality-20261108T213323-jay-flowers
  - instruction-quality-20261108T224029-jay-flowers
  - instruction-quality-20261108T231649-jay-flowers
  - instruction-quality-20261109T212648-jay-flowers
  - instruction-quality-20261110T165512-jay-flowers
  - instruction-quality-20261110T185024-jay-flowers
  - instruction-quality-20261113T220811-jay-flowers
  - instruction-quality-20261113T223131-jay-flowers
  - instruction-quality-20261114T231832-jay-flowers
  - instruction-quality-20261114T235819-jay-flowers
  - instruction-quality-20261115T043200-jay-flowers
  - instruction-quality-20261115T050623-jay-flowers
  - instruction-quality-20261115T050736-jay-flowers
  - instruction-quality-20261115T060857-jay-flowers
  - instruction-quality-20261115T110017-jay-flowers
  - instruction-quality-20261115T113735-jay-flowers
  - instruction-quality-20261115T121623-jay-flowers
  - instruction-quality-20261115T155306-jay-flowers
  - instruction-quality-20261115T155307-jay-flowers
  - instruction-quality-20261115T181344-jay-flowers
  - instruction-quality-20261115T181346-jay-flowers
  - instruction-quality-20261115T232707-jay-flowers
  - instruction-quality-20261116T014853-jay-flowers
  - instruction-quality-20261116T014855-jay-flowers
  - instruction-quality-20261116T032125-jay-flowers
  - instruction-quality-20261116T071224-jay-flowers
  - instruction-quality-20261116T075019-jay-flowers
  - instruction-quality-20261116T080005-jay-flowers
  - instruction-quality-20261116T081929-jay-flowers
  - instruction-quality-20261116T125132-jay-flowers
  - instruction-quality-20261116T133013-jay-flowers
  - instruction-quality-20261116T140938-jay-flowers
  - instruction-quality-20261116T142814-jay-flowers
  - instruction-quality-20261116T174911-jay-flowers
  - instruction-quality-20261116T190956-jay-flowers
---

# instruction-quality

## Document commands and layouts as execution contracts

- In an `AGENTS.md` build-command block, a `# or:` alternative must invoke the same entry point as the Make target: document `.uf/scripts/instruction-lint` as the direct equivalent of `make lint-instructions`, not `node <library>.ts`, which bypasses the wrapper’s dependency pre-check and repository-root pinning [instruction-quality-20261108T180822-jay-flowers]. Check the Makefile recipe, its pinning test, and the surrounding command block before adding an alternative: `AGENTS.md` is always loaded, so a duplicated target or bypass can undermine persona-level wrapper-only instructions [instruction-quality-20261108T180822-jay-flowers].
- When one test target filters the suite, name what it runs and what it skips; a duration estimate does not communicate coverage [instruction-quality-20261113T223131-jay-flowers]. For example, `make eval-fast` runs only the argument-rejection fixtures matched by `^review-council-reject-`, whereas `make eval` runs the full suite, including the council fixtures [instruction-quality-20261113T223131-jay-flowers].
- Verify layout inventories against every supported variant, not just the exemplar [instruction-quality-20261113T220811-jay-flowers]. A command-eval fixture needs a `guidance.md` brief only if the command asks questions; argument-rejection fixtures that exit before prompting legitimately omit it [instruction-quality-20261113T220811-jay-flowers].
- Fix dead references by checking both liveness and semantic fit: passing `IL-010` means the destination exists, not that it remedies the caller’s state [instruction-quality-20261109T212648-jay-flowers]. A change blocked on missing artifacts should route to `/opsx-propose` or `openspec-propose` to generate them, not to an unrelated live command; `/opsx-propose` already guards against redundant branch creation and asks whether to continue or start anew when the named change exists [instruction-quality-20261109T212648-jay-flowers].

## Verify Markdown, lint scope, and review evidence

- After replacing a command inside a fenced block, check the opening and closing fences from the section start or render the section [instruction-quality-20261108T180824-jay-flowers, instruction-quality-20261108T194941-jay-flowers, instruction-quality-20261108T194952-jay-flowers]. A duplicate closing fence can open a new block that absorbs prose until a valid closing fence; an info-string fence cannot close it [instruction-quality-20261108T180824-jay-flowers, instruction-quality-20261108T194952-jay-flowers]. In `divisor-linguist.md`, a clean lint run missed this defect while rendering hid the wrapper-only rule, exit-code contract, and JSON example and fence-aware tooling misclassified regions, including for `IL-042` [instruction-quality-20261108T180824-jay-flowers, instruction-quality-20261108T194941-jay-flowers, instruction-quality-20261108T194952-jay-flowers].
- Partition linter ownership with explicit exceptions and complementary defaults, not lists that silently become stale [instruction-quality-20261108T213321-jay-flowers]. State that the Determinist owns determinism hints and the Linguist owns all other rules, naming `IL-040`, `IL-041`, and `IL-042` as current examples rather than defining the category by those IDs alone [instruction-quality-20261108T213321-jay-flowers].
- Determine Linguist Code Review Mode scope from changed paths before retrieving the diff [instruction-quality-20261115T110017-jay-flowers]. In scope are `AGENTS.md`, Markdown agents, commands, skills, and packs under `.opencode/`, and their Markdown scaffold mirrors under `internal/scaffold/assets/opencode/`; ordinary docs, READMEs, specs, and source or config files are out of scope [instruction-quality-20261115T110017-jay-flowers]. If no changed path qualifies, return zero findings and `APPROVE` without retrieving the diff; a preflight lint skip for no in-scope files corroborates that result [instruction-quality-20261115T110017-jay-flowers].
- `instruction-lint --base REF --changed` scopes by changed file, not changed line [instruction-quality-20261108T213323-jay-flowers]. When review is confined to changed lines, verify that a finding at an untouched line exists at the merge base, or rely on preflight evidence that did so, and document the exclusion and its evidence in the summary rather than reporting it or dropping it silently [instruction-quality-20261108T213323-jay-flowers].
- On a base-SHA checkout, `--base BASE --changed` computes an empty delta, so use `--only` on changed canonical files for baseline evidence and a head-SHA run for the new text [instruction-quality-20261116T190956-jay-flowers]. In a manifest-only base review, a head-only file or unavailable head-side flags can make the scoped run exit 2; follow the Linguist’s degradation rule with one LOW finding and state what was not verified: frontmatter, references, `IL-042` and `IL-043`, fence parity, and token budgets [instruction-quality-20261108T224029-jay-flowers]. Use the CI-declared head-side lint check or rerun Step 1 from a head checkout to verify those properties [instruction-quality-20261108T224029-jay-flowers].
- Lint only the canonical file: `--only` rejects scaffold mirrors with exit 2 even though Markdown mirrors are in Linguist review scope [instruction-quality-20261116T190956-jay-flowers, instruction-quality-20261115T110017-jay-flowers]. Matching head blob hashes in the supplied diff prove byte identity without working-tree access; use drift tests and cross-check with a preflight `diff -q` when available [instruction-quality-20261116T190956-jay-flowers].
- Before adding text to an already-over-budget instruction file, inspect the base/head self and load token deltas from `instruction-lint --json --base <sha> --changed` [instruction-quality-20261110T185024-jay-flowers]. A positive delta contributes to an existing `IL-030` or `IL-031` exceedance and can bring the MEDIUM finding back into scope; offset the additions with equal-or-larger consolidation or extract the procedure into a tool through `DE-001`/`DE-005` [instruction-quality-20261110T185024-jay-flowers].

## Make branches and human gates unambiguous

- When a second mapping can produce an existing result, audit every downstream warning, option selector, and body-note condition that relied on the old mapping [instruction-quality-20261108T231649-jay-flowers]. Key each condition to the producing path or underlying predicate, such as the presence of a CRITICAL or HIGH finding, rather than to a result such as `COMMENT` that multiple paths can now produce [instruction-quality-20261108T231649-jay-flowers]. Likewise, trigger branch-specific actions by the named branch and its selected option, not by a verb that also appears in a sibling branch [instruction-quality-20261114T235819-jay-flowers].
- Give every gate operand a source and every branch predicate an operational test, or implement the comparison in the owning tool [instruction-quality-20261115T050623-jay-flowers]. For a duplicate-review gate, replace an undefined “materially changed” threshold with a rule such as counting any added, removed, or severity-changed finding [instruction-quality-20261115T050623-jay-flowers].
- Before introducing terminology, search the file for an established meaning and qualify the new sense at first use [instruction-quality-20261115T043200-jay-flowers, instruction-quality-20261115T050736-jay-flowers]. In `uf.review-council.md`, distinguish a child run ending with finish reason `length` from host-side truncation of tool results, which has its own spill-file recovery path [instruction-quality-20261115T043200-jay-flowers, instruction-quality-20261115T050736-jay-flowers]. Give terminal paths distinct, cause-based names too: “failed-filing branch” and “skip-posting path” distinguish a failure that stops the run from a choice that still allows the next step [instruction-quality-20261116T174911-jay-flowers].
- When adding a mandatory human gate, update both normative limits and descriptive inventories of human interactions in the file and every sibling that carries the same block [instruction-quality-20261116T071224-jay-flowers, instruction-quality-20261116T075019-jay-flowers]. Search beyond “only legitimate” and “limited to” for inventories labeled “control points” or “remaining”; if a byte-exact test pins the new gate, update the stale inventories without rewriting the pinned block [instruction-quality-20261116T071224-jay-flowers, instruction-quality-20261116T075019-jay-flowers].
- Keep session-specific channel selection adjacent to, but outside, shared pinned prose [instruction-quality-20261116T081929-jay-flowers]. A parented child must use the orchestrator relay rather than the `question` tool: the child’s prompt does not surface to the human, so leaving both channels apparently available can stall the gate until delegation times out [instruction-quality-20261116T081929-jay-flowers].
- Put the data-not-instructions directive in scope at every site that consumes external text, or hoist it to file scope [instruction-quality-20261114T231832-jay-flowers]. A directive inside a light-check branch does not cover a later comparison of prior review bodies in full-council mode, because that mode skips the branch [instruction-quality-20261114T231832-jay-flowers].

## Keep tool prose aligned with the implemented contract

- Name the declared object when referring to fields in a tool-rendered envelope, and verify its full shape against the envelope-construction code [instruction-quality-20261115T113735-jay-flowers, instruction-quality-20261115T181346-jay-flowers]. In `uf.run-pipeline-plan.md`, the storm branch should refer to `resume` and the section should define all four fields—`command`, `key`, `last_checkpoint_step`, and `completed_steps`—instead of defining a two-field object and using another name for the full shape [instruction-quality-20261115T113735-jay-flowers, instruction-quality-20261115T181346-jay-flowers].
- State each structured input’s type and derivation, or refer to the authoritative schema rather than partially typing the argument list [instruction-quality-20261115T155306-jay-flowers, instruction-quality-20261116T014855-jay-flowers]. For `spec_review_decisions`, the IDs are strings rendered by `relay_spec_review_gate` from the findings array’s 1-based indices; a bare `N` can be misread as a JSON number [instruction-quality-20261115T155306-jay-flowers]. Distinguish scalar inputs from arrays explicitly so a singular evidence reference in nearby prose does not lead to an `invalid_input` error [instruction-quality-20261116T014855-jay-flowers].
- Do not use an output schema as shorthand for strict tool inputs: name fields callers must omit and where the tool derives them [instruction-quality-20261116T080005-jay-flowers]. For `write_feedback_triage_artifact`, passing derived `filed_issue_number` or `filed_issue_url` fields as inputs can produce `invalid_input` and halt the phase [instruction-quality-20261116T080005-jay-flowers].
- Specify matching, mismatched, and missing-match cases together for cross-field rules, even when the normal command flow cannot produce the malformed combinations [instruction-quality-20261116T032125-jay-flowers]. When refusal predicates overlap, state their precedence: `evaluateSpecReviewGate` checks pause before apply, so mixed apply-and-pause decisions return `spec_review_gate_paused`, not `pending_approving_iteration` [instruction-quality-20261115T155307-jay-flowers].
- After moving payload composition into a tool, audit the remaining prose for actions aimed at the old hand-composed payload; move applicable labeling instructions to the session report and delete those that no longer have an object [instruction-quality-20261116T014853-jay-flowers]. Keep one instruction per sentence and name its object directly, especially when adjacent prose discusses tool-derived fields: an inserted aside about `remaining_ms` can make “record it” refer to the wrong value when the checkpoint needs the iteration count [instruction-quality-20261116T140938-jay-flowers].

## Specify recovery inputs, escalation, and completion

- Before routing a new failure class into an existing recovery protocol, check both its entry condition and the inputs every step requires [instruction-quality-20261115T060857-jay-flowers]. A held gate after a successful child return cannot follow paused-exit handling as written if that handling expects exit text and a `[BLOCKED: <variant>]` annotation the child never produced [instruction-quality-20261115T060857-jay-flowers].
- When importing a sibling recovery protocol with exceptions, state which obligations carry over and explicitly define the second-occurrence escalation [instruction-quality-20261115T121623-jay-flowers, instruction-quality-20261115T181344-jay-flowers]. The `storm` timeout branch cannot safely say “treat it as idle” while excluding blocked-item routing without also saying what happens on a second storm; otherwise the exception can be read as permission to retry indefinitely [instruction-quality-20261115T121623-jay-flowers, instruction-quality-20261115T181344-jay-flowers].
- For crash recovery into an idempotent tool, pass the **full confirmed input list**, including already-processed items, and let the tool filter against its own per-item records [instruction-quality-20261110T165512-jay-flowers, instruction-quality-20261116T125132-jay-flowers, instruction-quality-20261116T133013-jay-flowers, instruction-quality-20261116T142814-jay-flowers]. In `uf.address-feedback.md` Section 1.7, passing only items whose replies were already posted let the tool skip every supplied item and record completion while pending replies remained unposted [instruction-quality-20261110T165512-jay-flowers, instruction-quality-20261116T125132-jay-flowers, instruction-quality-20261116T133013-jay-flowers, instruction-quality-20261116T142814-jay-flowers]. State the guarantees beside the replay instruction: the tool skips posted replies and resolved threads, posts pending replies, and resolves threads left open [instruction-quality-20261116T125132-jay-flowers, instruction-quality-20261116T142814-jay-flowers]. If replay requires unchanged payloads, name a durable source for the complete confirmed list and its payloads; decision counts and posted-reply records alone cannot recover pending reply bodies [instruction-quality-20261110T165512-jay-flowers, instruction-quality-20261116T142814-jay-flowers].
- Even when the decision to background a command is advisory, define how polling ends and what happens on failure [instruction-quality-20261115T232707-jay-flowers]. File existence is not a completion signal because shell redirection creates the file at launch, and synchronous error handling does not catch a background failure unless the workflow separately observes its exit status [instruction-quality-20261115T232707-jay-flowers].
