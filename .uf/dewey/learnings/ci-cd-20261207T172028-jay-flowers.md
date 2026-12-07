---
tag: ci-cd
author: jay-flowers
category: pattern
created_at: 2026-12-07T17:20:28Z
identity: ci-cd-20261207T172028-jay-flowers
tier: draft
as_of: "unbound-force@6f20f0b5c8929ed6777ff8311733b668338683c1"
---

A scheduled/trigger workflow that dedupes by selecting the first open labelled issue (`gh issue list --label X --state open --json number --jq '.[0].number'`) does not enforce an asserted "at most one open issue" invariant — it merely picks one and silently ignores duplicates. Count open issues and emit a `::warning::` (or fail) when the count exceeds one so the invariant is enforced observably rather than assumed.
