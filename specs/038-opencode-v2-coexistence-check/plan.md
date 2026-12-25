# Implementation Plan: OpenCode v2 coexistence check (spike)

**Branch**: `speckit/038-opencode-v2-coexistence-check` | **Date**: 2026-12-20
**Spec**: [spec.md](spec.md)
**Input**: Feature specification from
`specs/038-opencode-v2-coexistence-check/spec.md`

## Summary

Execute the #798 "Coexistence check" box fully: inside the v2
`opencode-dev` container (unbound-force/containerfile#14), prove where
v2 resolves its paths under XDG overrides, record everything it writes
inside a repo checkout, sweep for fixed ports and shared paths, then —
and only if the container passes — run the pinned wrapper once on this
macOS hub to confirm the same XDG behavior there. Findings gate the
`opencode-v2` wrapper option 4 in #797 and feed the #799 strategic
spec. This change produces the harness script and the findings report;
no plugin port is implemented here.

## Technical Context

**Language/Version**: bash (harness + report); POSIX utilities only
(coreutils, git, find, shasum)
**Primary Dependencies**: existing only — the container runtime on the
executing machine (not this Mac; see Blockers), the v2 `opencode-dev`
image (containerfile#14), git worktrees
**Storage**: none beyond the throwaway worktree and the report
artifact (`specs/038-opencode-v2-coexistence-check/findings.md`)
**Testing**: harness is self-verifying (idempotent snapshot → run →
diff); acceptance is the SC table in the spec, not unit tests
**Target Platform**: Linux container for the authoritative audit;
macOS hub for FR-5 confirmation
**Constraints**: v2 NEVER installed in a v1 environment; v1 and v2
never share a checkout for the A/B loop; all runs XDG-overridden to
disposable dirs; no changes to main-line checkouts — throwaway
worktree only
**Scale/Scope**: one repo (unbound-force), two runtimes, three
sessions maximum

## Constitution Check

| Principle | Assessment | Status |
|---|---|---|
| I. Autonomous Collaboration | Findings are posted as issue comments with provenance (commands, outputs, dates); the wrapper decision is recorded in #797, not in private notes | PASS |
| II. Composability First | The harness is a standalone script usable against any checkout; it does not modify v1 or v2 behavior | PASS |
| III. Observable Quality | Every claim carries command + output + timestamp; the audit is reproducible from the committed script | PASS |
| IV. Testability | The harness is itself the test oracle; re-runnable headlessly; no manual steps beyond invoking it | PASS |
| V. Security by Default | v2 confined to the container/worktree; XDG scratch dirs discarded after the run; no secrets in scope | PASS |
| VI. Deterministic Execution | The snapshot → run → diff procedure is codified in a script, not re-reasoned per run | PASS |

## Workstreams

### A. Harness (`scripts/coexistence-audit.sh`)

Build the deterministic harness first; it is the oracle for everything
after it. Modes:

1. `snapshot <dir>` — write `baseline.tsv` (path, size, sha1, mode)
   for the repo root excluding `.git/`, include `.opencode/` fully and
   any file named `opencode.json*` / `*lockfile*` / `package-lock.json`.
2. `diff <dir>` — compare against the baseline; emit
   create/modify/delete tables.
3. `classify` — tag each delta **v1-relevant** (path matched by
   `.opencode/*`, `opencode.json*`, lockfiles, `.gitignore`d plugin
   deps) vs **v2-only** (e.g. `node_modules` under v2-only names).
4. `report` — render `findings.md` sections R1–R4 with the raw outputs
   embedded.

### B. Container run (authoritative — requires container runtime)

1. `podman run --rm -v <worktree>:/work -e XDG_CONFIG_HOME=/scratch/.config ... <v2-image> bash`
   with the four XDG_* set to `/scratch/*`.
2. Inside: `opencode --version`, `opencode debug paths` (full output
   captured), exercise v2: load the repo's plugin config, then a tiny
   `opencode run` smoke.
3. `snapshot` before, `diff` after; sweep `lsof`/`ss` during a
   concurrent v2 run for fixed ports; scan for fixed paths under
   `/tmp`.
4. Record the R3 fixed-port/path table.

### C. Isolation decision & worktree convention

- If any delta is v1-relevant → v2 A/B runs REQUIRE a dedicated
  worktree; document the layout (sibling `../unbound-force.v2` or a
  `repo.v2` worktree) and the wrapper invocation.
- Else → still default the wrapper to a separate worktree (jflowers'
  stated default); document as "defense in depth, measured-empty today".
- Either way, decide and record the overlay option for Linux CI.

### D. Hub confirmation (macOS — gated on B passing)

1. Build the wrapper per #797 option 4 (`mise exec` pinned v2, own
   `XDG_*`) **outside the repo** (`~/.local/bin/opencode-v2`), never on
   PATH as `opencode`.
2. Run `opencode-v2 debug paths` on this hub; confirm every path
   follows the overrides (macOS defaults are not XDG-shaped — this is
   the run that tells us).
3. Append results to `findings.md`.

### E. Record & gate

1. Post findings to #798 (comment; approval required before posting).
2. Adjust #797 option 4 (comment; approval required before posting) to
   name: the worktree requirement, the hub gate, and the 714/1177
   dependency — citing the findings.
3. Close out: tick the #798 coexistence box in-repo via the findings
   artifact reference, note remaining blockers for #714/#1177.

## Verification

- `scripts/coexistence-audit.sh` runs end-to-end against a scratch
  repo copy with no external dependencies.
- `findings.md` contains R1 path table, R2 write manifest, R3 ports
  table, R4 decision — each with commands and outputs.
- No v1 environment was modified; no v2 binary was installed globally.
- SC-001…SC-005 all checkable from the artifacts alone.

## Risks

- **Container availability**: no podman/docker on this Mac; the
  container leg may need to run on the Linux workers or a builder.
  Mitigation: the harness is machine-agnostic; findings are committed
  after the run wherever it happens.
- **Image drift**: the `opencode-dev` image tag may move; pin by
  digest in the report.
- **False-clean audit**: a too-narrow run (only `--version`) can miss
  writes. Mitigation: the matrix in B exercises config load and one
  real model call.
- **jflowers' gut vs. evidence**: if the audit is write-free, the
  worktree default is still recorded — the spec, not the experiment,
  sets the floor.

## Blockers (as of 2026-12-20)

- No container runtime on this Mac (`podman`/`docker` absent) — the B
  leg is blocked locally; needs the Linux workers, a builder, or Sean's
  container setup.
- v2 binary absent by design on this host; must not be installed here
  until the B gate passes and the D run is explicitly approved.
- `unbound-force/containerfile#14` build status unverified from here.
