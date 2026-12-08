---
tag: address-feedback
author: jay-flowers
category: gotcha
created_at: 2026-12-07T22:38:11Z
identity: address-feedback-20261207T223811-jay-flowers
tier: draft
as_of: "unbound-force@c1f8768753a30b66b8588be4874ed4f02447837b"
---

A coverage-negative reviewer claim ("no test drives X end-to-end", "dropping this check passes every current test") must be verified by enumerating the suite's actual test names before ACCEPT. In PR #1402 round 3, both the reviewer's item and the fresh triage data asserted no end-to-end stateful-fake test existed for resolve_accepted_review_threads, while .opencode/test/review-threads.test.ts contained statefulGh and a handler test ("round-trips a write→read seam: the resolve mutation updates the state the count query reads") matching the requested description nearly verbatim — other-reviewer thread stays open, own thread resolves. Verify coverage negatives by naming the tests that were ruled out; a triage "verified on the working tree" claim that cannot name the tests it checked is an impression, not evidence.
