---
tag: ci-observability
author: jay-flowers
category: pattern
created_at: 2026-12-30T04:09:13Z
identity: ci-observability-20261230T040913-jay-flowers
tier: draft
as_of: "unbound-force@79ab34ff7cde326b1bb7dfaf02a8d97a7df6ce1b"
---

Polling probes that spawn a CLI once per poll must attach the collected stderr to immediate parse failures, not only to the deadline diagnostic. When stdout is empty (spawn failure, port-in-use boot error, crash), stderr is the only root-cause signal, and a bare `unrecognized output: \"\"` error is undiagnosable. Observed in the opencode v2 plugin load check: the settle-deadline error carried stderr, but the unknown-shape throw dropped it (design had promised otherwise).
