---
topic: openspec-deltas
tier: draft
compiled_at: 2026-12-27T23:25:52Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - openspec-deltas-20261031T231017-jay-flowers
  - openspec-deltas-20261105T145758-jay-flowers
  - openspec-deltas-20261107T164845-jay-flowers
  - openspec-governance-20261107T191442-jay-flowers
  - openspec-task-planning-20261110T152119-jay-flowers
  - spec-documentation-impact-20261221T011546-jay-flowers
  - spec-governance-20261105T183455-jay-flowers
  - spec-traceability-20261104T145210-jay-flowers
---

# openspec-deltas

## Test precedence and unconditional guarantees together

When a precedence chain determines which call parameter takes effect, add scenarios for every higher- and lower-precedence pair supplied together—model + pack, model + profile, and profile + pack—in configurations both with and without a matrix [openspec-deltas-20261031T231017-jay-flowers]. Use those scenarios to specify not just which parameter wins, but also which supplied parameters must still be validated, which failures must occur before any child session is spawned, and which explicitly supplied directives must render [openspec-deltas-20261031T231017-jay-flowers].

In the model-matrix-delegation review, MM-FR-003 defined precedence while MM-FR-004 and UF-FR-002 made unconditional guarantees about pack validation and rendering [openspec-deltas-20261031T231017-jay-flowers]. Without combined-parameter scenarios, implementations can validate only the parameters reached during resolution, silently dropping those shadowed by higher-precedence inputs; tests can then lock in behavior that makes later spec conformance a breaking change [openspec-deltas-20261031T231017-jay-flowers].

## Audit the full contract when modifying a requirement

For a MODIFIED requirement, diff the new clause list against the predecessor’s full text, not just the clauses tied to the mechanism being replaced [openspec-deltas-20261105T145758-jay-flowers]. When a rewrite narrows a compound MUST—for example, retaining exact version pins but dropping the accompanying license clause—include an MP-013 Previously paragraph so the lost contract surface is visible [openspec-deltas-20261105T145758-jay-flowers].

Treat every deleted assertion as a clue that a contract clause is at risk: preserve the clause on a replacement path, move it to another requirement, or record its deliberate removal in `design.md` [openspec-deltas-20261105T145758-jay-flowers]. In PR #957, license checks disappeared alongside lock assertions in `scaffold_test.go`; the integrity-hash loss was recorded in the Impact section of `proposal.md`, but the license-clause loss was not, and only the undocumented loss drew maintainer feedback [openspec-deltas-20261105T145758-jay-flowers].

Verify that the values quoted in the Previously paragraph come from the predecessor named in the delta header; quoting a value moved by an intermediate unarchived change creates a hidden dependency on that change [spec-governance-20261105T183455-jay-flowers]. In `opsx/stop-shipping-plugin-lock`, the SC-FR-003 Previously paragraph quoted the rollback SHA moved from `b628c764...` to `5ebee4af...` by clarification-marker-superset, while the header named review-council-multi-model-fanout as the amended change [spec-governance-20261105T183455-jay-flowers].

## Reconcile unarchived pins when shipping a security bump

A gatekeeping exception authorizes a dependency security bump, not a contradiction in the spec corpus: reconcile every unarchived delta that names the old pin, and ship the superseded-by annotation or amending delta in the same change [openspec-governance-20261107T191442-jay-flowers]. In unbound-force, the OSV-remediation bump to Zod 4.6.6 updated the changelog, provenance test data, and lockstep Go pin tests, but left the unarchived clarification-marker-superset SC-FR-003 pinning Zod 4.1.8 and specifying a rollback baseline lock SHA [openspec-governance-20261107T191442-jay-flowers]. The fix-triage-issue-dispatch-docs task 5.5 superseded-by annotation and the clarification-marker-superset design D7 record move provide precedents for reconciling the contract [openspec-governance-20261107T191442-jay-flowers].

## Specify what remediation must convey, not its exact wording

An exact-text scenario couples the spec to the implementation: stop-shipping-plugin-lock SC-FR-004 pinned `npm install --ignore-scripts --omit=dev --no-package-lock` to the Go remediation constant, so correcting the message also required amending the scenario within the same open change [openspec-deltas-20261107T164845-jay-flowers]. Specify that the remediation must convey the install command and any applicable runtime requirement, rather than pinning the whole message to a bare command string [openspec-deltas-20261107T164845-jay-flowers]. That lets the guidance stay accurate when the runtime floor changes, such as when targets carrying `devDependencies` require npm 11, without rewriting the scenario [openspec-deltas-20261107T164845-jay-flowers].

When a THEN-clause mandates specific error-message content, apply the same pre-merge enumeration check used for new error codes: grep the test suite for each distinctive content token and verify that a test asserts it; zero matches flag an enforcement gap [spec-traceability-20261104T145210-jay-flowers]. In PR #949, the build-review-prompts delta required the `diff_not_found` message to quote the path and tell users to copy it rather than retype it; production emitted the guidance, but `retype` returned zero matches in `.opencode/test` [spec-traceability-20261104T145210-jay-flowers]. `build-review-prompts.test.ts` checked only `data.code`, and `read-diff-chunk.test.ts` checked path quoting but not the guidance [spec-traceability-20261104T145210-jay-flowers].

## Validate parallel task markers against the delivered files

Check `[P]` markers in `tasks.md` against the delivered file layout and helper dependencies, not just the task descriptions: MP-017 requires parallel tasks to touch different files and not depend on a prior task [openspec-task-planning-20261110T152119-jay-flowers]. In merge-plugin-runtime-deps, tasks 3.1 and 3.2 were both marked `[P]`, but the unit and acceptance tests landed in `internal/scaffold/plugin_manifest_merge_test.go`, and the acceptance test reused the unit-test task’s `loadShippedPluginManifest` and `decodePluginManifest` helpers [openspec-task-planning-20261110T152119-jay-flowers]. Split the tests into separate files to resolve the file overlap and hoist shared helpers into a prerequisite task to resolve the dependency, or remove `[P]` from the dependent task [openspec-task-planning-20261110T152119-jay-flowers].

## Turn every Documentation Impact entry into a task

When a spec has a Documentation Impact section, enumerate every named documentation surface as an explicit task in both `plan.md` and `tasks.md` [spec-documentation-impact-20261221T011546-jay-flowers]. The `specs/038` code-review council found a planning gap: `docs/configuration.md` and `docs/cli-reference.md` were named in the spec but absent from `tasks.md` [spec-documentation-impact-20261221T011546-jay-flowers]. The configuration guide still claimed that plain `uf init` preserved the review matrix byte-for-byte, and the CLI reference omitted init merge reporting and the `uf doctor` Review Matrix group [spec-documentation-impact-20261221T011546-jay-flowers]. The documentation was corrected in commit `89aa2bc6` on `038-merge-shipped-reviewers-into-matrix` [spec-documentation-impact-20261221T011546-jay-flowers].
