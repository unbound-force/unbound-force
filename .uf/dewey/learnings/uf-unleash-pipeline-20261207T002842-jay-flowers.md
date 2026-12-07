---
tag: uf-unleash-pipeline
author: jay-flowers
category: pattern
created_at: 2026-12-07T00:28:42Z
identity: uf-unleash-pipeline-20261207T002842-jay-flowers
tier: draft
as_of: "unbound-force@22050f820f620f335c42d07a1aad04e636fe2335"
---

The opsx/feedback-triage-overlay-symlink pipeline (issue #1401, 2026-12-06) validated two orchestration patterns end-to-end. First, deferred-drift sequencing through the phase-checkpoint fix loop: when a change deliberately defers a change-caused failure to a later task (the scaffold mirror sync sequenced as task 2.1 after the canonical lib edit in task 1.1), the phase gate records verdict "failed" with the failure classified change-caused in its inventory, the build/test fix loop's single delegated fix performs the deferred task's work, and the checkpoint is re-recorded green with only pre-existing/environmental entries carrying forward — the deferred task is then marked complete by work identity, not by a separate delegation. Second, the escalation-gate cycle for APPROVE WITH ADVISORIES in code review: the ESCALATED verdict blocks automated progression, the advisory is presented through the question tool with a recommended remediation, record_human_decision captures the decision_id, the delegated fix eliminates the advisory, and a fresh dispatch (new correlation_id, existing_reviews carrying the iteration-1 context) returns a clean APPROVE — one iteration, no re-planning friction. Both patterns kept every gate enforced (nothing was weakened or bypassed) while avoiding redundant re-verification of unchanged legs.
