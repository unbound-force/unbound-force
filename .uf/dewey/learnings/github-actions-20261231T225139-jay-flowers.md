---
tag: github-actions
author: jay-flowers
category: gotcha
created_at: 2026-12-31T22:51:39Z
identity: github-actions-20261231T225139-jay-flowers
tier: draft
as_of: "unbound-force@2aca52bbb522cda6dff6d7721fe4591c2935f70f"
---

In unbound-force's ci_eval_council.yml, every v1 evaluation leg resolves the commit under test from the plan job's outputs.sha (REF: inputs.ref || 'main'), so manual workflow_dispatch `ref` inputs are honored. The council-v2 canary added by PR #1927 instead checks out github.sha and asserts it: correct for the weekly schedule (github.sha is the scheduled main commit) but on ref-dispatches it silently evaluates the dispatch-target branch head — a different commit than the run was asked to evaluate — while still reporting a green, provenance-stamped result. Rule: a new workflow_dispatch-triggered job joining an existing workflow must reuse that workflow's ref resolution (needs: plan plus ref and EXPECTED_SHA from outputs.sha) or document the divergence; and where the pull_request path is planning-only, the ref-dispatch is the only pre-merge signal, so the divergence has real cost.
