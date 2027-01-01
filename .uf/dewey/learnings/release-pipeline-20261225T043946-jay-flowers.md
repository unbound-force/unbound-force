---
tag: release-pipeline
author: jay-flowers
category: pattern
created_at: 2026-12-25T04:39:46Z
identity: release-pipeline-20261225T043946-jay-flowers
tier: draft
as_of: "unbound-force@40656c47d0b872176beb16a9c8cd44e206d558fe"
---

A reusable-workflow pin bump cannot be fully validated in CI when the caller workflow is workflow_dispatch-only: PR CI exercises the scope and automerge workflows at the new pin but never the release path, so the first post-merge dispatch is the smoke test. Review such a bump by confirming caller-side invariants stay out of the diff (with: inputs, job permissions, name-mapped secrets), that a format-pinning test guards the uses line (prefix plus 40-char SHA, not a specific value), and that rollback — git revert to the previous immutable SHA, then re-dispatch — is documented. A byte-identical increment carries prior in-repo execution evidence; a real version bump carries none, so treat the first dispatch as verification.
