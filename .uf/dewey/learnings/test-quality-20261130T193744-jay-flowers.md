---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-11-30T19:37:44Z
identity: test-quality-20261130T193744-jay-flowers
tier: draft
as_of: "unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
---

When a spec states a numeric bound (e.g., SC-FR-017's "truncated to at most 200 runes"), pin it in each consuming test suite with a local literal rather than importing the implementation constant. PR #1295's doctor suite defines sanitizedModelMaxRunes = 200 locally, deliberately mirroring the spec value: if the scaffold implementation constant drifts from 200, the doctor suite's expected-string assertion fails against the spec-stated bound and flags the divergence. Importing the constant instead would make both suites track the implementation and never catch spec drift.
