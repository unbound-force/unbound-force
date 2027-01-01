---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-19T23:35:31Z
identity: test-quality-20261219T233531-jay-flowers
tier: draft
as_of: "unbound-force@ff647b4097095a6fa71f88f3fadc57f4e26a9de2"
evidence:
  - "dewey:internal/scaffold/agent_model_pins_test.go"
  - "dewey:internal/doctor/doctor_test.go"
---

When a filter change narrows which fixtures a scan visits (e.g. shipped divisor-* personas excluded from the stale-model-pin scan), relocate pre-existing fixtures off the newly-excluded basenames onto ones the filter still visits, and comment which behavior the basename choice isolates ("so the sorting — not the persona exclusion — is what the test pins"). Each pre-existing test then keeps pinning its original concern (sorting, fail-open, sanitization, no-pin pass) instead of silently passing through the new exclusion. Nine fixtures were relocated this way in agent_model_pins_test.go and doctor_test.go during the SC-FR-017/018 narrowing. Observed on branch opsx/uf-init-update-divisor-personas (issue #1617) on 2026-12-19.
