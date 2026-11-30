---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-11-30T19:37:42Z
identity: test-quality-20261130T193742-jay-flowers
tier: draft
as_of: "unbound-force@d49274ef66e1ad99510dcb57d7df9bd1b37498fc"
---

When a test asserts the absence of findings through an injectable seam (stubbed readFile or injected template FS), include a positive control proving the seam is actually consulted — otherwise a wiring mistake that makes every injection miss can pass the fail-open test vacuously. Two shapes work: (a) a baseline run under the real dependency asserting the finding appears, before the stubbed run asserts it disappears (TestCheckStaleAgentModelPins_FailOpenThroughReadFileSeam in PR #1295's doctor suite), or (b) a control subtest with an inverted expectation against a fixture that must produce the finding (TestFindStaleAgentModelPinsFS_TemplateStillPins's clean-template control).
