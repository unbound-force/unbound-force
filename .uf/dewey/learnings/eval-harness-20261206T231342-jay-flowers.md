---
tag: eval-harness
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:13:42Z
identity: eval-harness-20261206T231342-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

When an eval harness derives provenance from `git rev-parse HEAD` but its setup snapshots the working tree (tracked + untracked files), local runs of uncommitted changes are recorded under the previous commit. Record a dirty marker (`git describe --always --dirty` or a `git status --porcelain` boolean) alongside the SHA, or the score report's `git_sha` misidentifies the input under test.
