---
tag: coverage-strategy
author: jay-flowers
category: gotcha
created_at: 2026-12-06T23:14:15Z
identity: coverage-strategy-20261206T231415-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

When a change implements the same contract twice — a Go internal package and a TypeScript plugin lib — tests on only one twin protect nothing that runs if the other twin is the production path. In unbound-force PR #1402, internal/reviewthreads (Go, 175 test lines) and .opencode/lib/review-threads.ts (TypeScript, 439 untested lines) implemented identical thread-resolution helpers, but only the TypeScript lib executes at runtime via the plugin tools; the Go package had zero importers. The coverage gate reported green coverage for the change while the shipped behavior was untested, and the twins can drift silently since only the untested side executes. Test the twin that runs; treat the non-executing twin as dead code to delete or wire into a real consumer.
