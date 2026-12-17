---
tag: github-actions-guards
author: jay-flowers
category: gotcha
created_at: 2026-12-17T15:44:39Z
identity: github-actions-guards-20261217T154439-jay-flowers
tier: draft
as_of: "unbound-force@2f57348e539c11d20dc0e35757f5fcb131659fa3"
---

Guard scripts in GitHub Actions run steps fail open in two patterns a reviewer must reject. (1) `if producer | grep -q pattern; then` under `set -o pipefail`: grep -q exits on the first match, the producer can die of SIGPIPE once input exceeds the 64 KiB pipe buffer (large PR bodies reach this), and pipefail promotes that exit 141 to the pipeline status — which the if-condition reads as "no match", so a violating input passes silently. (2) `if git grep ...; then`: git grep exits 0 on match, 1 on no match, >1 on error; the if-condition funnels both 1 and >1 into the clean branch, so a broken scan reports success and the job goes green. The org's house pattern (openspec/changes/skip-ci-learnings-only-prs design D1) is capture-then-test: drop -q and redirect stdout to /dev/null (or capture into a variable) so the scanner consumes the full stream, and treat any exit status other than the documented no-match code as a job failure — guards fail closed (cf. "Fails closed.", ci_local.yml changes job). Observed reviewing quick/name-scrub PR #1563: .github/workflows/name-guard.yml reintroduced both patterns in a newly authored guard despite the documented precedent.
