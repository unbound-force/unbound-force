<!-- change: verify-redispatch-persistence-check
     originating_issue: 771 -->

## Context

#771 asks for verification of replacement-run-file persistence
before reporting `redispatched`. The persistence step is:

```ts
let persisted = false
const activePath = join(dir, runFileName(options.agent, options.sequence))
const tempPath = `${activePath}.${runId}.tmp`
try {
  await mkdir(dir, { recursive: true })
  await writeFile(tempPath, JSON.stringify(runData, null, 2), "utf8")
  await rename(tempPath, activePath)
  persisted = true
} catch {
  await unlink(tempPath).catch(() => {})
}
```

and `redispatch_failed_runs` gates its outcome on the returned
`persisted` flag, with two restore paths (prior file restored from
`superseded/`, or explicit operator-intervention-required error).

This change performs the verification and closes the issue.

## Design decisions

- **D1 — verify, do not re-implement.** The gate exists at HEAD;
  writing a duplicate is a defect, not a fix.
- **D2 — evidence over assertion.** The issue is closed with the
  gate's location, the passing test name, and a CI-cited run, so
  the closure is auditable.
- **D3 — test extension only if a gap is found.** If the
  verification surfaces an untested edge (e.g. rename failing on a
  cross-device filesystem), the change extends
  `dispatch-recovery.test.ts` rather than silently accepting it.
