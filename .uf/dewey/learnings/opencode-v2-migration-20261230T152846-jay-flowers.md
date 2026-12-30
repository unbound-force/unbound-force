---
tag: opencode-v2-migration
author: jay-flowers
category: pattern
created_at: 2026-12-30T15:28:46Z
identity: opencode-v2-migration-20261230T152846-jay-flowers
tier: draft
as_of: "unbound-force@62f854fa189fbfab209eb786953793ce98a1aec7"
evidence:
  - "dewey:.opencode/plugins/uf-workflow/index.ts"
  - "dewey:.opencode/test/plugin-load-check.test.ts"
  - "dewey:.opencode/lib/agent-executor-v2.ts"
  - "session:.uf/artifacts/dispatch/315c63b2-09bf-4e57-9ebf-dbf90c443800.json"
---

The uf-workflow port (62f854fa) validated a factory-as-core variant of the dual-entry pattern for plugins with large tool surfaces: instead of extracting one zod schema per tool, keep the existing v1 tool() factories as the tool cores and register v2-side data-driven from one shared registry descriptor (buildUfWorkflowRegistry(cwd, host) → single 42-tool map), with ONE ctx.tool.transform in setupV2 wrapping every tool (input: z.toJSONSchema(z.object(t.args ?? {})), {output}→{content} envelope adaptation, context.location.directory captured at setup). Parity is pinned by a registration test asserting per-tool name equality, description equality, input-schema JSON parity, wrapper round-trip, fail-closed behavior, and disposal against the registry. The review council (correlation 315c63b2, APPROVE WITH ADVISORIES) accepted this as satisfying FR-007's single-source-of-truth intent (zod stays the sole schema source; the factories are single-sourced) with zero churn in the frozen v1 suite. The v2 session-executor seam lives in .opencode/lib/agent-executor-v2.ts (readChildTranscriptV2, executeAgentSessionV2, resolveHostModelV2, defaultModelLimitsV2, recoverReportV2); an AttemptDeps/AttemptRunner seam plus a probe-client host-binding union ({client} for v1 XOR {session, model} for v2) avoids an import cycle and fails closed with a client_binding_missing refusal when neither binding is present. A todos diagnostic (guarded tool.list() probe at setup, TODO_TOOL_NAMES) threads host capability through as a conditional todos_diagnostic envelope field rather than forking tool schemas. This is the donor pattern for the review-dispatch port (the last and largest of the four, FR-009).
