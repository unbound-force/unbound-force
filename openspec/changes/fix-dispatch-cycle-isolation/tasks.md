<!--
  [P] marks tasks eligible for parallel execution.
  Tasks without [P] run sequentially.
-->

## 1. Verification (read-only)

- [ ] 1.1 Confirm every `dispatchSessionDir(` call site and the
      exact directory layout (run files, `session-metadata.json`,
      `superseded/`); confirm no other caller relies on the
      session-map default besides the paths in D2
      (`.opencode/plugins/review-dispatch/index.ts`).
- [ ] 1.2 Confirm `consolidate_dispatch` resolves `correlation_id`
      against exactly the same directory layout (no drift between
      produce/consolidate paths); record the finding inline.
- [ ] 1.3 Confirm no scaffold mirror drift surface beyond
      `internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts`.

## 2. Input Schema & Resolution (DCI-FR-001)

All tasks in this group modify
`.opencode/plugins/review-dispatch/index.ts` — sequential.

- [ ] 2.1 Add `correlation_id` to `DispatchAgentRunInputSchema`:
      optional string, pattern-validated
      (`^[A-Za-z0-9][A-Za-z0-9._-]{7,127}$`); over-length, path
      separators, `..`, and leading hyphen are `invalid_input`.
- [ ] 2.2 Thread the discriminator into the correlation resolution
      at line ~4197: validated discriminator wins; otherwise the
      session-map fallback (D2) runs unchanged.
- [ ] 2.3 Fail before any file is created when validation fails
      (validation order mirrors the timeout check).

## 3. Tests (DCI-FR-001, DCI-FR-002)

Same file as group 2.

- [ ] 3.1 New suite `describe("dispatch cycle isolation")`:
      - two explicit IDs in one parent session produce two disjoint
        directories with no shared run files;
      - consolidation of each named cycle succeeds independently;
      - re-dispatch within one named cycle keeps one directory;
      - omitted discriminator preserves session-scoped behavior;
      - invalid discriminator rejected with no filesystem writes.
- [ ] 3.2 Assert sibling-evidence reuse still works across runs of
      one named cycle (regression guard against over-isolation).
- [ ] 3.3 `consolidate_dispatch` named-cycle test: two cycles in one
      session, both finalize, payloads name only their own runs.

## 4. Call Sites & Docs (DCI-FR-003)

- [ ] 4.1 `.opencode/commands/uf.address-feedback.md` §2.3: instruct
      callers to pass `correlation_id: "address-feedback-<n>"` per
      Tier 2 item.
- [ ] 4.2 `.opencode/commands/uf.unleash.md`: spec-review dispatch
      passes `correlation_id: "spec-review"`, code-review dispatch
      passes `"code-review"`.
- [ ] 4.3 Scaffold mirror sync: byte-identical copy of
      `review-dispatch/index.ts` to
      `internal/scaffold/assets/opencode/plugins/review-dispatch/index.ts`;
      adjust any embedded-asset tests that pin paths.
- [ ] 4.4 `make plugin-test` green; drift tests green (SC-FR-001).

## 5. Cross-References

- [ ] 5.1 Note in `#760`/`#746` comment summarizing the change and
      the call-site discriminators (for whoever implements and for
      the reviewer).
