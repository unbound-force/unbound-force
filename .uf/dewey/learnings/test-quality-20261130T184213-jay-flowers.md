---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-11-30T18:42:13Z
identity: test-quality-20261130T184213-jay-flowers
tier: draft
as_of: "unbound-force/unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
evidence:
  - "dewey:internal/scaffold/agent_model_pins_test.go"
  - "dewey:.uf/artifacts/dispatch/07dc996e-e87a-4b92-9522-3ec39a372992.json"
---

When a guard branch is unreachable with real embedded assets (e.g. a template-still-pins guard where no embedded template pins the field), cover it with a three-part triad rather than leaving it uncovered: (1) an injectable FS/readFile seam on the comparison core so the branch becomes constructible with fstest.MapFS fixtures; (2) a drift-detection test pinning the asset state that keeps the branch unreachable (every embedded template resolves known and unpinned), so a future asset change consciously re-evaluates the semantics; (3) a control subtest proving the no-finding assertions are not vacuous — the same fixture against a clean-template FS must report exactly the expected finding. Verify mutation sensitivity: flipping the branch's return values must flip the subtest outcome. For fail-open branch tests generally, place the would-be-reported fixture inside the unreachable scope (e.g. a stale-pinned agent file inside a bad[ glob-error target directory) before asserting zero findings. Precedents: TestFindStaleAgentModelPinsFS_TemplateStillPins, _TemplateSideBranches, and _GlobErrorFailsOpen in unbound-force internal/scaffold/agent_model_pins_test.go (warn-stale-agent-model-pins, SC-FR-017).
