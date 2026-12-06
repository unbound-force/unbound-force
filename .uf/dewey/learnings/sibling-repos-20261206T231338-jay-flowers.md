---
tag: sibling-repos
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:13:38Z
identity: sibling-repos-20261206T231338-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

When instruction prose (AGENTS.md, commands, skills) points at a resource in a sibling repository, verify the repo is actually declared in `.uf/sibling-repos.yaml` before naming it — the sibling-evidence mechanism only serves declared siblings, and out-of-workspace reads are prohibited, so an undeclared repo name is an unresolvable pointer in always-on context. PR #1403's AGENTS.md bullet said "schema in eval-infra", but eval-infra is named only in `.eval/lib/pins.sh` and is not a declared sibling (dewey, gaze, replicator, website are); the same PR shipped an in-repo contract copy at specs/037-review-council-evals/contracts/answer-key.schema.json that the bullet should have pointed at instead.
