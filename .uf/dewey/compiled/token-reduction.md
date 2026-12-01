---
tier: draft
compiled_at: 2026-12-01T21:41:54Z
compiled_by: dewey-distill-auto
sources:
  - token-reduction-20261013T021613-jay-flowers
  - token-reduction-20261014T110708-jay-flowers
  - issue-triage-20261102T030014-jay-flowers
topic: token-reduction
synthesis_model: gpt-6.2-sol
---

# token-reduction

## Current State

- The token-reduction arc (epic #659, culminating in the uf.unleash audit of issue #716) established that behavioral guards—compression-hardening re-read rules and demo-output-fidelity emit-time re-reads—mitigate prompt drift but cannot cure its root cause: prescribed procedures and output formats embedded as conversation-content prose.
- The structural cure is to execute deterministic logic in plugin tools. Tool-rendered output cannot drift after context compression, and extracting mechanical instructions (parsing, existence probes, git choreography, and template rendering) from command markdown saves tokens and eliminates re-reasoning errors.
- When triaging a proposal to move LLM-parsed prose into configuration, prefer a deterministic lookup tool if it can remove the LLM from the lookup entirely. Unbound-force issue #672 records this shift by striking through “extract to YAML” in favor of “create `resolve_domain_owner` plugin tool”: YAML alone still leaves the LLM reading and interpreting configuration on every use, whereas the tool advances Constitution Principle VI (DE-001 tool extraction). [issue-triage-20261102T030014-jay-flowers]
- Have the lookup tool read the authoritative `.uf/reviewer-capabilities.yaml` manifest at runtime. The manifest has been a project-owned extension point since unbound-force issue #884, and reading it preserves custom reviewer registrations that hardcoded constants would silently override. Record quantified token deltas in issue bodies (e.g., ~250 tokens) so efficiency claims remain verifiable under DE-004. [issue-triage-20261102T030014-jay-flowers]
- When extracting deterministic procedures from LLM command templates into plugin tools, keep one or two brief examples of tool output near the decision points that consume it. The LLM needs to know the shape of the data it will receive—for example, what `normalizedModel` looks like when generating a commit message. Keep the full algorithm in the tool; examples at the point of use cost few tokens and prevent misinterpretation.
- For review steps, direct dispatch (`resolve_base_ref` → diff capture → `plan_review_dispatch` → `dispatch_review_runs` → `consolidate_dispatch`) eliminates the worker “driver” layer. The review agents spawned by dispatch perform the review; the driver was a token-expensive intermediary that read a 1,100-line command to call tools the parent could call directly.
- The uf.unleash audit surfaced two latent defects: (1) `uf_finale_pr_context` reads `.uf/artifacts/unleash-summary/<slug>.json`, but no tool writes it, so `/uf.finale` context is always null; (2) uf.unleash’s “auto-fix LOW/MEDIUM” step contradicts review-council’s mandatory human-confirmation gate for spec edits. Direct dispatch forces the calling command to own the fix policy explicitly.
