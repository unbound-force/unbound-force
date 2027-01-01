---
tag: spec-review-gate
author: jay-flowers
category: gotcha
created_at: 2026-12-20T20:33:41Z
identity: spec-review-gate-20261220T203341-jay-flowers
tier: draft
as_of: "unbound-force/unbound-force@c72fb94142573395244ff63de8b00ba293dacf1c"
evidence:
  - "dispatch_review_runs refusal: spec_review_iteration_cap_exceeded (2026-12-20)"
  - "relay_spec_review_gate: gate_paused=false, undecided_finding_ids=[], verdict REQUEST CHANGES, correlation 7a90b2cf-3c53-40a0-b3de-55138c1e6c71"
  - "uf.unleash progress state: spec-review iterations 1-4 recorded on branch 038-merge-shipped-reviewers-into-matrix"
  - "commit c72fb941 carries the ten adjudicated iteration-4 fixes"
---

During the 038-merge-shipped-reviewers-into-matrix /uf.unleash run (2026-12-20), the spec-review gate exhausted its iteration budget: the dispatch layer enforces a hard cap of 4 iterations per gate session (initial review plus 3 fix iterations), and per-finding apply decisions only complete the gate when a subsequent APPROVE iteration is recorded. Iterations 1-4 were all consumed (REQUEST CHANGES, APPROVE WITH ADVISORIES, REQUEST CHANGES, REQUEST CHANGES) — two fix iterations went to re-reviewing spec amendments made after implementation had already started — so after the human adjudicated iteration 4's ten findings as apply and the fixes were committed (c72fb941), the verifying re-dispatch was refused non-retryably with spec_review_iteration_cap_exceeded. relay_spec_review_gate then reported gate_paused=false with zero undecided findings, yet the gate could never close because the approving iteration the apply decisions require is un-dispatchable. Gotcha: a spec-review gate that spends its fix iterations on mid-implementation amendments strands later adjudicated fixes unverified; the correct exit is the tool-rendered spec-review pause (format_unleash_exit variant spec-review), and closure requires the human to re-adjudicate as overrides (an all-override decision set completes the gate without a fresh iteration), change the review limit through governance, or verify manually. Never reset, delete, or bypass the iteration registry or the dispatch store — it is a review-limit gate, and tampering with it is a CRITICAL violation.
