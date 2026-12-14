---
topic: documentation
tier: draft
compiled_at: 2026-12-14T09:35:28Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-20261105T183327-jay-flowers
  - documentation-20261105T183329-jay-flowers
  - documentation-20261105T183337-jay-flowers
  - documentation-20261109T202714-jay-flowers
  - documentation-20261110T203028-jay-flowers
---

# documentation

## Verify reference ranges against validators

Derive each parameter’s documented range from the validator that enforces it, checking each bound separately rather than inferring it from a default or a sibling parameter [documentation-20261105T183327-jay-flowers, documentation-20261105T183329-jay-flowers, documentation-20261105T183337-jay-flowers].

In PR #950, `docs/configuration.md` incorrectly gave `uf_delegate_command`’s `timeout` the same 60,000 ms floor as `idle_timeout`, even though `timeout` accepts positive integers up to its ceiling and the tests successfully pass `timeout: 5` [documentation-20261105T183327-jay-flowers, documentation-20261105T183329-jay-flowers]. The spec (DT-FR-003) and design doc described ceilings only; the additional floor came from the reference table, not the contract [documentation-20261105T183329-jay-flowers]. When validation is split across clauses, check both the schema ceiling and any kind-dependent refinement; `.positive().max(N)` does not impose a separate minimum like `.min(60_000)` does [documentation-20261105T183337-jay-flowers].

## Refresh tracking references when issues close

When reviewing an unbound-force tool-extraction PR, collect the issues it closes from `originating_issue` in `.openspec.yaml` and closing references in the PR body, then search `docs/` for those issues and update sentences that still describe the work as pending [documentation-20261109T202714-jay-flowers]. Behavioral descriptions can remain accurate even when their tracking references go stale: PR #1002 closed #965, but `docs/usage.md` still said the issue tracked moving the `/uf.address-feedback` checkout into a tested tool [documentation-20261109T202714-jay-flowers].

## Record cross-repo documentation work before merge

For a user-facing contract change in a scaffolded plugin or command, file the `unbound-force/website` documentation issue before merging, as required by the `AGENTS.md` documentation gate and the constitution’s Cross-Repo Documentation rule [documentation-20261110T203028-jay-flowers]. Replace tentative proposal language such as “may also apply” with a concrete documentation task and issue reference, and record the linkage on the user-facing `CHANGELOG` entry as `(Docs: #N, unbound-force/website#M)` so reviewers can verify the gate before merge [documentation-20261110T203028-jay-flowers].
