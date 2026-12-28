---
tag: ci-dependency-bumps
author: jay-flowers
category: gotcha
created_at: 2026-12-28T04:53:08Z
identity: ci-dependency-bumps-20261228T045308-jay-flowers
tier: draft
as_of: "unbound-force@6a03d7c43464a66d12596a4db289b9418dc35243"
---

Bumping the reusable_gaze_ai_report.yml pin in ci_local.yml is never a one-line change: the crap-gate job's GAZE_VERSION env (ci_local.yml:192) deliberately mirrors the pin's baked-in gaze-version default under the comment 'Same gaze release ... so both score alike' (lines 190-191), and the go-version comment at line 202 cites the same release's Go floor. Dependabot updates only the `uses:` pin, so every pin bump must ship a companion GAZE_VERSION bump (plus comment updates) in the same PR, or the required CRAP gate (v2.9.0) and the push-to-main Gaze AI report (the new pin's default) score the same 30/12/55 thresholds with different gaze releases - red main-push signal that `make crap-gate` cannot reproduce and numbers that no longer compare across the two jobs. Verified for v2.10.0: gaze's go.mod floor stays go 1.27.5, so go-version: '1.27' keeps working.
