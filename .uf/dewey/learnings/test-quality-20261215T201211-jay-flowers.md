---
tag: test-quality
author: jay-flowers
category: pattern
created_at: 2026-12-15T20:12:11Z
identity: test-quality-20261215T201211-jay-flowers
tier: draft
as_of: "unbound-force@bfa73c9dea870109378e65c4626e87e334536582"
---

Sending a signal to the test binary's own process (proc.Signal(syscall.SIGINT)) is only safe after the code under test has registered its handler; a fixed sleep before the signal is not synchronization. If the signal lands before signal.NotifyContext runs — or after Start has returned and defer sigStop() unregistered the handler — Go's default handler kills the test binary, producing "signal: interrupt" with no --- FAIL line, so the real failure is masked. Replace the sleep with a readiness probe that observes an effect the handler registration causally precedes: dial the server port until the TCP handshake succeeds (the kernel completes it against the bound socket even before accept), and check the Start error channel inside the poll loop so an early Start failure surfaces with its actual error instead of the masked kill. Precedent: waitForGatewayListening in internal/gateway/gateway_test.go (PR #1554, flake first seen on #1499 CI): Start registers NotifyContext at gateway.go:475 before spawning ListenAndServe at :495, so dial success proves the handler is live. Residual risk: the handler-before-bind ordering is load-bearing but enforced only by a comment; reordering Start silently reintroduces the flake.
