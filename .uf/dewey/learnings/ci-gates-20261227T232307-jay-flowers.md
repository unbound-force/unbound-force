---
tag: ci-gates
author: jay-flowers
category: pattern
created_at: 2026-12-27T23:23:07Z
identity: ci-gates-20261227T232307-jay-flowers
tier: draft
as_of: "unbound-force@0311f60d751df07f2c0322d44c39ad09a8de0c9a"
---

When a quality gate's threshold values must appear in more than one file (Make variables for the local/CI gate, workflow `with:` inputs for a second enforcement point, a spec delta for the requirement), comment-only synchronization ("keep equal to...") drifts silently: a PR that edits one copy passes review with no signal, and the divergence surfaces later as a red push-to-main run or a weaker-than-intended PR gate. Workflow `with:` inputs cannot read Make variables, so the duplication itself is unavoidable — but the equality can be pinned mechanically: a test or make target that parses both files and compares the values, the same shape-pinning pattern this repo already uses for policy mirrors (projectOwnedPolicyMirrors) and shipped spec files (make check-shipped). Rules of thumb: the louder the failure mode of divergence (required check vs post-merge report disagreement), the less comment-sync is acceptable; and when a CI job pins a tool version that must match a sibling job's pinned reusable-workflow default, that pair needs the same mechanical check.
