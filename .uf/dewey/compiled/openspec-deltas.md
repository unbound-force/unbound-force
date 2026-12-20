---
topic: openspec-deltas
tier: draft
compiled_at: 2026-12-20T20:34:59Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - openspec-deltas-20261031T231017-jay-flowers
  - openspec-deltas-20261105T145758-jay-flowers
  - openspec-deltas-20261107T164845-jay-flowers
---

# openspec-deltas

## Test precedence and unconditional guarantees together

When a precedence chain determines which call parameter takes effect, add scenarios for every higher- and lower-precedence pair supplied together—model + pack, model + profile, and profile + pack—in configurations both with and without a matrix [openspec-deltas-20261031T231017-jay-flowers]. Use those scenarios to specify not just which parameter wins, but also which supplied parameters must still be validated, which failures must occur before any child session is spawned, and which explicitly supplied directives must render [openspec-deltas-20261031T231017-jay-flowers].

In the model-matrix-delegation review, MM-FR-003 defined precedence while MM-FR-004 and UF-FR-002 made unconditional guarantees about pack validation and rendering [openspec-deltas-20261031T231017-jay-flowers]. Without combined-parameter scenarios, implementations can validate only the parameters reached during resolution, silently dropping those shadowed by higher-precedence inputs; tests can then lock in behavior that makes later spec conformance a breaking change [openspec-deltas-20261031T231017-jay-flowers].

## Audit the full contract when modifying a requirement

For a MODIFIED requirement, diff the new clause list against the predecessor’s full text, not just the clauses tied to the mechanism being replaced [openspec-deltas-20261105T145758-jay-flowers]. When a rewrite narrows a compound MUST—for example, retaining exact version pins but dropping the accompanying license clause—include an MP-013 Previously paragraph so the lost contract surface is visible [openspec-deltas-20261105T145758-jay-flowers].

Treat every deleted assertion as a clue that a contract clause is at risk: preserve the clause on a replacement path, move it to another requirement, or record its deliberate removal in `design.md` [openspec-deltas-20261105T145758-jay-flowers]. In PR #957, license checks disappeared alongside lock assertions in `scaffold_test.go`; the integrity-hash loss was recorded in the Impact section of `proposal.md`, but the license-clause loss was not, and only the undocumented loss drew maintainer feedback [openspec-deltas-20261105T145758-jay-flowers].

## Specify what remediation must convey, not its exact wording

An exact-text scenario couples the spec to the implementation: stop-shipping-plugin-lock SC-FR-004 pinned `npm install --ignore-scripts --omit=dev --no-package-lock` to the Go remediation constant, so correcting the message also required amending the scenario within the same open change [openspec-deltas-20261107T164845-jay-flowers]. Specify that the remediation must convey the install command and any applicable runtime requirement, rather than pinning the whole message to a bare command string [openspec-deltas-20261107T164845-jay-flowers]. That lets the guidance stay accurate when the runtime floor changes, such as when targets carrying `devDependencies` require npm 11, without rewriting the scenario [openspec-deltas-20261107T164845-jay-flowers].
