---
tier: draft
compiled_by: dewey-distill-auto
sources:
  - observable-quality-20261027T190744-jay-flowers
  - openspec-20261101T192327-jay-flowers
  - openspec-20261102T151736-jay-flowers
topic: openspec
---

## observable-quality-20261027T190744-jay-flowers

When a spec requires a governing value (version floor, threshold, limit) to be visible to machine consumers of structured output, serialize it in a dedicated field on every outcome class — pass, below-threshold, and fail-open — not only in the failure-path message. Message-only placement leaves the value invisible on pass (the message carries just the detected value) and on fail-open (the message carries neither), which is precisely when consumers need to key on it. In the replicator-version-floor change (unbound-force), round-1 review flagged this as intent drift against the spec's "detected version, applicable floor, and severity visible to machine consumers" requirement; the round-2 fix added "version floor: v0.7.0" to CheckResult.Detail on all three outcome classes and extended the JSON round-trip test to assert Detail per outcome class, closing the gap. Spec writers should name the carrier field per outcome when machine visibility of a governing value is required.

## openspec-20261101T192327-jay-flowers

Scenario-name continuity in an OpenSpec ADDED requirement has no mechanical force at archive: the scenario-continuity check compares a MODIFIED block against the current canonical spec, so carrying a predecessor delta's scenario names in an ADDED entry is commemorative only — doubly so when the predecessor's own delta is an unarchivable orphan whose scenario names can never reach the canonical spec. Verified on accept-variantless-parent-model (quick/accept-variantless-parent-model): the ADDED 'Finalization Model Validation' carries the null-model rejection under two names ('Host-resolved advisor without resolved parent fails' from advisor-host-model-fallback's orphan MODIFIED and 'Host-resolved advisor without resolved parent model fails' from the fix loop) with equivalent bodies, justified as lineage continuity. Prefer one canonical scenario name per behavior in ADDED entries; record lineage in design.md prose, which already carries the naming history.

## openspec-20261102T151736-jay-flowers

OpenSpec MODIFIED entries must reproduce the predecessor requirement's id line; when the predecessor requirement is unnumbered (created before the allocation-header convention), the successor delta's allocation header must list it as unnumbered alongside the tool-requirement exception — otherwise the delta's numbering map claims completeness while its own MODIFIED content contradicts it. Observed in split-host-resolution-failure-classes: the Advisor Host-Model Fallback requirement has stayed unnumbered across three delta generations because each successor copied the body shape without normalizing identity or documenting the exception.

