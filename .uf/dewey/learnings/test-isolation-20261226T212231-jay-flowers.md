---
tag: test-isolation
author: jay-flowers
category: pattern
created_at: 2026-12-26T21:22:31Z
identity: test-isolation-20261226T212231-jay-flowers
tier: draft
as_of: "unbound-force@f1fd48eb"
evidence:
  - "internal/scaffold/customization_test.go:TestRefreshCustomizations_DeadlineExhaustionChangesNothing"
  - "internal/scaffold/customization_refresh.go:stage"
---

Hermetic no-leak assertions for code that stages into os.MkdirTemp("", prefix): record the temp dir from a fake/closure entry and os.Stat it after the run (precise, race-free), AND scope the temp root per test with t.Setenv("TMPDIR", t.TempDir()) so a filepath.Glob(tmp, prefix+"-*") after the run proves every created dir is gone. The TMPDIR scoping matters because `go test ./...` runs package binaries in parallel and they share the real /tmp — an unscoped glob can see another package's live uf-init-* dir and fail spuriously. The scoped glob also covers directories created before the first observable callback (e.g. a staging dir created before a retry loop's first attempt), which the recorded paths can never see. Order matters: run any earlier setup refreshes BEFORE the Setenv so their temp dirs stay out of the scoped root.
