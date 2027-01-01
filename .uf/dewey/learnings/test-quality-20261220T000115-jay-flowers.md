---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-20T00:01:15Z
identity: test-quality-20261220T000115-jay-flowers
tier: draft
as_of: "unbound-force@14680c1532997d9187b2cd5ab974609d52d07cca"
---

When a change narrows a file-scan's scope (excluding a class of files), two test moves keep the suite honest: (1) migrate existing fixtures whose basenames fall into the excluded class to basenames that remain in scope, so each pre-existing test still pins its original property (sorting, parsing, sanitization) rather than silently passing through the new exclusion; (2) add an in-scope control fixture to the new exclusion test, so a wiring bug that skipped every file cannot pass vacuously. Both were applied in agent_model_pins_test.go and doctor_test.go for the shipped-persona exclusion (SC-FR-017/018 narrowing), with comments at each migrated fixture naming which property the test still pins.
