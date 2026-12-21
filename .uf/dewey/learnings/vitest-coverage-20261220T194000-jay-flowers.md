---
tag: vitest-coverage
author: jay-flowers
category: gotcha
created_at: 2026-12-20T19:40:00Z
identity: vitest-coverage-20261220T194000-jay-flowers
tier: draft
as_of: "unbound-force@364894f28205e20e007b71a7f2fa5af3ad86070f"
evidence:
  - "dewey:.opencode/vitest.config.ts"
  - "dewey:.opencode/lib/review-matrix-disabled.ts"
  - "session:specs-038-t008"
---

In the unbound-force plugin suite (.opencode/), vitest's v8 text coverage table omits files whose coverage is exactly 100% — they appear nowhere in the per-file table (while 0%-coverage files do appear when running a scoped subset). A newly added lib file that looks "missing" from the make plugin-test coverage table is therefore fully covered, not skipped. To read a specific file's numbers, re-run vitest with `--coverage --coverage.reporter=json-summary --coverage.reportsDirectory=<temp-dir>` (thresholds will fail on a scoped run since the rest of the suite is at 0% — that is expected) and read the file's entry from coverage-summary.json. Related, already documented in AGENTS.md: make plugin-test's trailing no-package-lock assertion can trip locally when a concurrent opencode host writes a gitignored .opencode/package-lock.json mid-run; remove the stray lock and re-run without touching node_modules.
