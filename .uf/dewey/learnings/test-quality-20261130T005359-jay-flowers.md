---
tag: test-quality
author: jay-flowers
category: gotcha
created_at: 2026-11-30T00:53:59Z
identity: test-quality-20261130T005359-jay-flowers
tier: draft
as_of: "unbound-force@ef3068514b270f8b000f78ee02b1a4330817f777"
---

Presence-loop contract tests — iterate a list of expected keys and assert each maps correctly — cannot pin removals: shrinking the list after a key is deleted leaves reintroduction of that key silently green. When an acceptance criterion states a removal as a condition ('and no X'), add the symmetric absence assertion (`if _, ok := mapping[X]; ok { t.Errorf(...) }`) or pin the exact key-set cardinality in the same test. The gap matters most when the removed item's violation mode is silent by construction (e.g., a deleted repository secret resolving to empty with a graceful downstream fallback). Precedent: unbound-force internal/homebrew/workflow_test.go already asserts a must-not contract via `len(cask.Hooks) != 0` while its release-secrets loop is presence-only.
