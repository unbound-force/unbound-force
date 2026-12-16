---
tag: ci-dependency-bumps
author: jay-flowers
category: gotcha
created_at: 2026-12-16T04:37:52Z
identity: ci-dependency-bumps-20261216T043752-jay-flowers
tier: draft
as_of: "unbound-force@89eeb2147b1277c6a471261d972c2a003b16aad8"
---

Review-time CI-002 verification of a Dependabot reusable-workflow pin bump can fail closed with no fallback path: acquire_sibling_evidence returns network-failed-no-verified-candidate for all siblings when offline, and the .uf/sibling-clones/gaze clone can be stale — working tree predating the pinned releases (its reusable_gaze_ai_report.yml still carried the v2.7.1 gaze-version default while the bump was 2.8.0→2.9.0), no tags fetched (packed-refs holds only origin/main at a commit matching neither pin), and no FETCH_HEAD. When every verification path (clone, cache, evidence tool, knowledge graph) is exhausted, the reviewer reports the verification gap per CI-002's failure clause, names the prior SHA from the diff as the rollback target, and routes the binding confirmation to the human code-owner approval step — the first post-merge main-push run is the final backstop, since the push-to-main-only job is never exercised by the PR's own green checks. Extends learning/ci-dependency-bumps-20261211T043741-jay-flowers with the offline-verification-failure path.
