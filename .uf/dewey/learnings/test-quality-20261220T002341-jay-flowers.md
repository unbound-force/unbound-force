---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-20T00:23:41Z
identity: test-quality-20261220T002341-jay-flowers
tier: draft
as_of: "unbound-force@c6dddad24a0247c722d86d7b3934358c45f6cb10"
---

Fail-open tests through an injected seam can pass vacuously unless the real dependency is asserted first. Pattern shipped in internal/doctor (TestCheckStaleWebsiteRule_FailOpenThroughReadFileSeam, mirroring TestCheckStaleAgentModelPins_FailOpenThroughReadFileSeam): first assert the baseline real-read result over the stale fixture (Warn), then stub opts.ReadFile to fail and assert the observable flip to Pass with the verbatim "not scanned (unreadable)" message. The Warn-to-Pass flip between real and stubbed reads over the same repo is the proof the stub is actually consulted — a check that bypassed the seam would keep reading from disk and stay Warn. Apply this two-phase shape whenever a check's documented behavior is "fails open when the read fails".
