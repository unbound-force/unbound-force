<!-- change: fix-dispatch-cycle-isolation
     originating_issue: 760 -->

## Context

Issues #760 and #746 are one defect in the dispatch tool contract.

Current resolution at `dispatch_agent_run` (line ~4197 of
`.opencode/plugins/review-dispatch/index.ts`):

```ts
let correlationId = sessionCorrelationMap.get(context.sessionID)
const isFirstCall = correlationId === undefined
if (isFirstCall) {
  correlationId = randomUUID()
  sessionCorrelationMap.set(context.sessionID, correlationId)
}
```

`dispatchSessionDir(correlationId)` then keys the working directory on
that shared ID, and every run file is written
`run-divisor-<agent>.json` inside it. In a `/uf.unleash` session the
two mandatory review dispatches (spec-review gate, code-review gate)
therefore share `.uf/artifacts/dispatch/<shared-id>/` — the second
dispatch's runs and metadata overwrite the first's, and the first
dispatch's `consolidate_dispatch` fails closed.

The recovery change (`fix-review-dispatch-recovery`, #751) fixed one
half — `session-metadata.json` became replace-with-latest — but that
only made single-dispatch-with-redispatch work. Two *different*
dispatches still co-mingle run files, and the finalizer for either
fails on runs it does not recognize.

## Design decisions

- **D1 — caller-supplied discriminator, validated.** `correlation_id`
  is optional on input; when present it MUST match
  `^[A-Za-z0-9][A-Za-z0-9._-]{7,127}$` (8–128 chars, printable,
  kebab/snake-friendly, no path separators, no `..`, no leading
  hyphen). It is then used verbatim as the directory key. A
  non-conforming value is an `invalid_input` error, never a
  sanitized-and-accepted transformation — the directory key is the
  audit trail, and silent rewriting would corrupt it.
- **D2 — fall back to session-scoped when omitted.** Absent the
  discriminator, the existing behavior is kept byte-for-byte: a
  per-parent-session UUID, so current callers (council re-review,
  single unleash runs) behave identically.
- **D3 — one discriminator per named cycle.** Callers that mandate
  multiple cycles in one conversation (unleash spec/code review,
  address-feedback Tier 2 items) pass distinct discriminators
  (`spec-review`, `code-review`, `address-feedback-3`). The contract
  becomes explicit rather than implicit in conversation identity.
- **D4 — consolidate_dispatch unchanged.** It already resolves a
  named `correlation_id`; the fix is to produce those IDs at the
  dispatch site. No provenance or finalizer changes.
- **D5 — validation happens before any directory is touched.** The
  discriminator is validated at the same point the timeout is
  validated; no file is created for an invalid discriminator.

## Verification note (2026-12-23)

All command-file call sites were checked at HEAD: `/uf.unleash`
(spec-review and code-review gates) and `/uf.address-feedback` (§2.3
per Tier 2 item) both dispatch exclusively through `dispatch_review_runs`,
which mints a FRESH correlation id per invocation (design D1,
fix-dispatch-correlation-release, issue #794, closed). The
per-conversation sharing lamented in #760/#746 therefore only bites
for direct `dispatch_agent_run` callers — none of which exist in the
in-repo command files today. Those issues are superseded at HEAD; this
change hardens the remaining direct path by accepting an optional
caller-supplied discriminator (DCI-FR-001). No command-file edits are
made or needed; DCI-FR-003 (mandatory call-site discriminators) is
superseded by #794's fresh-mint semantics, and is recorded here with
the evidence rather than implemented as prose in command files.

## Rejected alternatives

- **Auto-generate a fresh ID per dispatch_agent_run call** — breaks
  the "one dispatch = one session directory" invariant that sibling
  evidence rides on; separate runs must share the cycle's directory
  or the sibling-evidence embedding cannot be shared.
- **Derive the discriminator from session_metadata fields** (mode,
  phase) — implicit coupling, breaks the moment a caller emits a
  new metadata shape, and violates explicitness for an audit key.
- **Force every caller to pass a discriminator** — breaks the
  un-updated `review-council` flow used today; the discriminator is
  optional and backward compatible.
