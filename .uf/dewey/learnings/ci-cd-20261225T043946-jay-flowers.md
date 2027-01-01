---
tag: ci-cd
author: jay-flowers
category: gotcha
created_at: 2026-12-25T04:39:46Z
identity: ci-cd-20261225T043946-jay-flowers
tier: draft
as_of: "unbound-force@40656c47d0b872176beb16a9c8cd44e206d558fe"
---

In repos that enforce a name-pattern guard over tracked files and PR titles/bodies, a Dependabot pin-bump PR can fail the guard with a completely clean diff: Dependabot composes the PR body from upstream commit subjects verbatim, and the upstream repo's history may carry a name the target repo forbids in any spelling or case. The failure is PR-body-caused — tracked files, file paths, and the base branch are clean. Remedy: a maintainer paraphrases or drops the offending commit-subject lines in the PR body; the guard re-runs on PR edit and goes green. Avoid Dependabot rebase/recreate/squash commands afterward, because they regenerate the body and re-trip the guard. The diff itself never needs to change.
