---
tag: scaffold-drift
author: jay-flowers
category: gotcha
created_at: 2026-12-24T18:41:30Z
identity: scaffold-drift-20261224T184130-jay-flowers
tier: draft
as_of: "unbound-force@13c7371b4e3936427318bff25ae35cd9dc02d193"
---

Editing scaffold-mirrored assets in the unbound-force repo without syncing their byte-identical copies under internal/scaffold/assets/ fails the phase gates: TestEmbeddedAssets_MatchSource and TestSCFR001_CanonicalAssetSurfaceMatchesMirrors enforce byte parity for .opencode/plugins/*/index.ts and .opencode/commands/*.md, and the failing test prints the exact fix command (e.g. cp .opencode/plugins/review-dispatch/index.ts internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts). During the opsx/review-pr-ci-gaze-report change (2026-12-24) the Phase 1 plugin edit tripped this and cost one delegated fix-loop iteration at the phase checkpoint; after that, every per-task delegation that touched a mirrored file carried the mirror-sync instruction plus the drift-test verification command up front, and all later gates stayed green. Files under .opencode/test/ are NOT mirrored and need no sync. The practical rule: when a repo roots internal/scaffold/assets/, any child editing a mirrored asset must be told the cp command explicitly — children do not discover the mirror rule on their own.
