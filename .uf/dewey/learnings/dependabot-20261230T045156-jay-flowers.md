---
tag: dependabot
author: jay-flowers
category: gotcha
created_at: 2026-12-30T04:51:56Z
identity: dependabot-20261230T045156-jay-flowers
tier: draft
as_of: "unbound-force@a799fd189242acd42bf6e3bfc5b1dda7308979a9"
---

Dependabot group bumps of jflowers/ship reusable workflows can leave the Name guard signal red on a PR whose code diff is completely clean: the generated PR body quotes upstream ship commit subjects verbatim, and those subjects can name an internal tool the org forbids naming. The guard's file-content and file-path legs pass and required CI stays green, so the deps-automerge job could merge with the barred text still in the body — the guard is a signal, not a required check. Remedy: a maintainer edits the PR body before approval (paraphrase or drop the quoted subjects); the guard re-runs on PR edited events, so the edit is self-verifying and needs no code change. Avoid asking Dependabot to rebase or recreate the PR before merge — both regenerate the body and re-trip the guard. Expect the same red signal on every org repo receiving the same ship wave (observed on the v0.14.2 wave in unbound-force PR 1863; replicator recorded the same on its v0.14.1 wave).
