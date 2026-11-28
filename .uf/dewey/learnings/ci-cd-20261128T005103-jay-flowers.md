---
tag: ci-cd
author: jay-flowers
category: decision
created_at: 2026-11-28T00:51:03Z
identity: ci-cd-20261128T005103-jay-flowers
tier: draft
as_of: "unbound-force@994686e518aee1a8ed8420429a246ed2d2c3d915"
---

Suppressing a pinact finding for an untagged SHA-pinned reusable workflow via `.pinact.yaml` is the mechanism the project's own fix-pinact-gaze-pin change rejected as supply-chain gate weakening ('ignoring the action via .pinact.yaml weakens the supply-chain gate'). A new change that adopts an untagged pin and adds a `.pinact.yaml` ignore rule therefore reverses a recorded governance decision and should either wait for a tagged release containing the workflow or carry an explicit spec/decision amendment documenting rollback and verification evidence. The SHA-keyed exemption is also brittle: any bump makes the condition stop matching and re-fails pinact.
