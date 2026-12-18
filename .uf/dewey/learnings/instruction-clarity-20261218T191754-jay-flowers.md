---
tag: instruction-clarity
author: jay-flowers
category: pattern
created_at: 2026-12-18T19:17:54Z
identity: instruction-clarity-20261218T191754-jay-flowers
tier: draft
as_of: "unbound-force@d787c61117757905d7d3943e377e7e48b8caf0e9"
---

A command step that gains a failure-envelope branch must scope its match key against the emitting tool's full failure-code space and name the fallback for the unhandled codes — a "(failure envelope)" class label with one handled member invites agents to generalize that member's disposition to its siblings. Observed: unbound-force PR #1594 added a CI_POLL_TIMEOUT branch to /uf.finale step 7 while uf_finale_ci_poll emits five failure codes (CI_POLL_TIMEOUT and GH_CLI_ERROR retryable; INVALID_PR_NUMBER, PR_NOT_FOUND, CI_POLL_ERROR not), and the file's own failure-entry grammar for other tools ("**Base sync failure** (`retryable: true`, code `BASE_SYNC_FETCH` or `BASE_SYNC_COUNT`)") names the retryable flag and codes the new entry omits. For GH_CLI_ERROR the check state is unknown, not pending, so generalizing the timeout branch's "proceed to step 8" reports false state; the file-wide guardrail says stop. Match the established grammar and add one fallback clause ("any other failure envelope from this call follows the guardrail: stop with context and options").
