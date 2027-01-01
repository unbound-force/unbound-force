# OSV Transitive Scan for Plugin Suites

This repository (and any hero repository scaffolded by `uf init`) ships
no committed `.opencode/package-lock.json`. Without a lock,
OSV-Scanner and Dependabot lose lock-based transitive dependency
scanning: Dependabot sees no lockfile to watch, and a manifest-only
OSV scan resolves only direct pins.

The `stop-shipping-plugin-lock` change compensates with a
**throwaway-lock scan** in `ci_security.yml` (the
`osv_plugin_transitive` job): a pinned npm builds an ephemeral lock,
osv-scanner reads it, and the lock is discarded. The scan has already
caught vulnerable pins in practice (zod 4.1.8, toml 4.2.0 — both now
pinned to fixed versions with an override forcing the nested
`@opencode-ai/plugin` copy onto the fixed zod).

`uf init` deploys manifests, plugin sources, commands, and agents —
never workflow jobs. Hero repos following the rollout must copy this
job themselves. This page is that copyable recipe. The canonical job
lives in `unbound-force/unbound-force`
`.github/workflows/ci_security.yml`; keep your copy aligned with it
when it changes.

## The job

```yaml
  osv_plugin_transitive:
    name: OSV-Scanner (plugin transitive)
    permissions:
      contents: read
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Code
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1  # v7.0.1

      - name: Set up Go
        uses: actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e  # v7.0.0
        with:
          go-version-file: 'go.mod'

      - name: Set up Node 22
        uses: actions/setup-node@949feb2413d6458794dcd2491c4babbbce0c15c1  # v7.1.0
        with:
          node-version: 22

      - name: Generate throwaway lock
        # npm pin: node 22's bundled npm 10.9.9 crashes in Arborist
        # building the lockless vitest 5 peer graph. If your repo also
        # runs plugin tests through a pinned npm (like Makefile
        # PLUGIN_TEST_NPM in the meta repo), keep the two in sync.
        run: cd .opencode && npx -y npm@11.6.2 install --package-lock-only --ignore-scripts --no-audit --no-fund

      - name: Scan plugin transitive dependencies
        # setup-go v7 pins GOTOOLCHAIN=local (from go.mod), but
        # osv-scanner v2.7.0 requires go >= 1.27.0. The explicit floor
        # pin encodes the pinned scanner's declared toolchain
        # requirement under repo control; bump it in lockstep with the
        # osv-scanner pin below (paired-pin convention, like the npm
        # pin above).
        run: |
          export GOTOOLCHAIN=go1.27.0
          go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.7.0
          "$(go env GOPATH)/bin/osv-scanner" scan source --lockfile=.opencode/package-lock.json
```

## Gotchas

- **Why `--package-lock-only`**: the lock is generated, never
  installed from, and never committed. `.opencode/.gitignore` (kept
  in sync by `uf init`) ignores `package-lock.json`, so the scan
  leaves no residue. Do not "fix" the job by committing the lock.
- **Why the npm pin (`npx -y npm@11.6.2`)**: node 22's bundled npm
  10.9.9 crashes in Arborist resolving the lockless vitest 5 peer
  graph. The pin is a twin of this repository's `Makefile`
  `PLUGIN_TEST_NPM`; if your repo pins npm anywhere else, keep every
  occurrence on the same version.
- **Why `GOTOOLCHAIN=go1.27.0` and not `auto`**: setup-go v7 sets
  `GOTOOLCHAIN=local` from the repo's go.mod, which breaks `go
  install` for any tool whose floor exceeds it. `auto` would silently
  download whatever Go is newest. The explicit floor pin encodes the
  pinned scanner's declared requirement (osv-scanner v2.7.0 declares
  go >= 1.27.0) under repo control. Bump it when you bump the
  osv-scanner pin — they are a pair — and on Go toolchain patch
  security releases. Downloads are verified through
  `sum.golang.org` either way; the pin is about determinism, not
  integrity.
- **Accepted GOTOOLCHAIN staleness window**: the floor pin fails
  closed when the osv-scanner pin raises its Go floor, but nothing
  moves it on a Go patch security release. The meta repo accepts
  that staleness until the next deliberate osv-scanner bump, or
  until a Go security release names a fix that affects building or
  running the scanner, whichever comes first. The toolchain only
  compiles the scanner in an ephemeral `contents: read` runner and
  nothing it builds ships, so no scheduled tripwire is added. Watch
  the Go security announcements and bump the floor on that trigger.
- **`go-version-file` presumes a Go repo.** If your hero repo has no
  go.mod (the scanner is Go-built but your project need not be Go),
  replace it with an explicit floor, e.g. `go-version: '1.27.x'`, and
  drop `GOTOOLCHAIN` or keep it — with a matching setup-go version it
  becomes a no-op belt-and-suspenders.
- **Action pins are SHAs on purpose** (supply-chain posture: tags are
  mutable). Resolve your own trusted SHAs for `actions/checkout`,
  `actions/setup-go`, and `actions/setup-node` through your org's
  normal review rather than trusting this page's copies; the pattern
  to copy is "pin by commit SHA, comment the version".
- **Least privilege**: the job needs only `contents: read`. Do not
  grant `security-events: write` unless you add SARIF upload, and do
  not add SARIF upload without a security-tab retention decision.
- **Exact tool pins**: `osv-scanner@v2.7.0` is a version pin, not a
  mutable branch. Bump it deliberately, with the GOTOOLCHAIN floor,
  and re-review the scan output.
- **What the meta repo's drift tests cover**: the npm runner,
  `GOTOOLCHAIN`, and osv-scanner pins on this page must match the
  canonical job (`TestOsvRecipeDoc_PinsMatchCanonicalJob`). Flags,
  permissions, action SHAs, and step structure on this page are not
  compared, because its comments and guidance differ on purpose.
  The meta repo's two CI copies (`ci_security.yml` and
  `ci_scheduled.yml`) are held to byte-identical steps.

## Running it locally

The same scan, without the CI wrapper:

```bash
(cd .opencode && npx -y npm@11.6.2 install --package-lock-only --ignore-scripts --no-audit --no-fund)
GOTOOLCHAIN=auto go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.7.0
"$(go env GOPATH)/bin/osv-scanner" scan source --lockfile=.opencode/package-lock.json
rm .opencode/package-lock.json
```

(`auto` is fine interactively: your local `go` will resolve the
tool's floor once; CI pins the floor for reproducibility.)

## Scope note

This scan covers the `.opencode/` plugin suite only. Repo-level
dependency scanning (Go modules, GitHub Actions, containers) stays
with whatever your repo already runs — in the meta repo that is the
reusable `vuln_scan` and Scorecards jobs in the same workflow file.
The meta repo also repeats this transitive job on the daily schedule
(`ci_scheduled.yml`), so newly-disclosed advisories surface without
a push; hero repos copying the recipe should wire their copy into
their own scheduled workflow the same way.

## Plugin dependency pins (zod 4.6.6, toml 5.0.1, effect 4.1.0, @opencode/plugin 2.6.6, cross-spawn, glob, minimatch, tar)

The throwaway-lock scan surfaced five HIGH advisories in the review
plugin's dependencies. PR #957 fixed them in the scaffolded
`.opencode/package.json` that `uf init` ships:

| Package | Was | Now | How it is pinned | Advisories |
|---------|-----|-----|------------------|------------|
| `zod` | 4.1.8 | 4.6.6 | `dependencies` and `overrides` | GHSA-mrhx-c7xc-m3w5 |
| `toml` | 4.2.0 | 5.0.1 | `overrides` (transitive only) | GHSA-4qx8-w7c3-pj3p, GHSA-9j65-hcg3-gc64, GHSA-9qmh-m7c6-f92p, GHSA-h895-cgqg-jf52 |

`zod` needs the `overrides` entry as well as the direct pin:
`@opencode-ai/plugin` 1.19.0 declares its own exact `zod` 4.1.8
dependency, so bumping the root pin alone leaves a vulnerable
4.1.8 copy in the install tree. The override forces the plugin's
copy onto 4.6.6 too.

A later Medium advisory (GHSA-chp3-j5qr-2vfr, CVSS 6.3 — cookie
attribute injection in `@effect/platform`'s `makeCookie()`) hit
`effect` 4.0.0-beta.83, an exact transitive of
`@opencode-ai/plugin` 1.19.0. It was pinned the same way, but as of
2026-12-22 the `overrides` entry moves to `4.1.0` — the exact
version `@opencode/plugin` 2.6.6 declares, which the dual v1+v2
plugin port requires. The direct runtime dependency
`@opencode/plugin` 2.6.6 (with its own recorded integrity hash) is
the artifact of that migration; the override now exists to satisfy
it exactly, not merely to force a patched transitive. 4.1.0 is a
later release on the same effect line and carries the
GHSA-chp3-j5qr-2vfr remediation (cookie attribute injection,
fixed in the 4.0.0-beta.103 line); `npm audit` on the installed
plugin tree reports no `effect` advisories as of 2026-12-22. The
transitive findings that ride via `@opencode/util`'s npmcli tree
(`tar`, `glob`, `minimatch`) are covered by their own overrides
below.

Two Windows advisories in `cross-spawn` 7.0.6 followed:
GHSA-ghv9-86vm-4v8m (Critical — command injection when spawning
batch files) and GHSA-m6qr-m48x-3xhh (High — argument injection via
backslashes before a double quote), both fixed in 7.1.0.
`@opencode-ai/sdk` (a dependency of `@opencode-ai/plugin` 1.19.0)
declares `cross-spawn` exactly at 7.0.6, so the `overrides` entry
forces the nested copy onto 7.1.2, the latest 7.1.x patch. Drop the
override once `@opencode-ai/sdk` declares 7.1.0 or later itself;
an override would otherwise pin a newer upstream copy back down.

The `@opencode/plugin` 2.6.6 migration surfaced the npmcli
transitives under `@opencode/util`: it pins `glob` 13.0.5 and
`minimatch` 10.2.5 exactly, and `tar` resolves through pacote's
and node-gyp's `^7.x` ranges — none of which reach the fixed
versions (glob 14.0.6 for GHSA-3g3m-2fjr-6pw4 and
GHSA-qxr8-q827-836c, glob 15.0.14 for GHSA-w4g8-mp59-hhc3 and
GHSA-ph72-6qx5-m2gq, minimatch 11.0.8 for GHSA-c859-jr93-m5j4
and GHSA-g3hv-75wg-m249, tar 8.1.6 for the GHSA-2h56-6pjq-xv8m
cluster among twenty advisories). The `overrides` block forces
`glob` 15.0.20, `minimatch` 11.0.31 and `tar` 8.2.3 — a patched
release of each fixing major — over every copy, the same mechanism
the pins above use; the throwaway-lock scan is red with the
upstream pins and green with these overrides. Drop each override
once its declaring package carries a fixed version in range.

Move `glob` and `minimatch` together: `glob` 15.0.20 is the newest
release that accepts `minimatch` 11.0.31 (15.0.21 needs 11.0.33 or
later).

**Picking up the fix in a hero repository.** Re-running `uf init`
merges the new pins into `.opencode/package.json`: it adds missing
shipped pins and resets drifted ones to uf's version, keeps any
runtime `dependencies` and `devDependencies` your copy adds, and
rewrites the tool-owned `overrides` (a user-added override is
dropped). It then reinstalls the plugin dependencies without a lock.
If that install fails, run
`npm install --ignore-scripts --omit=dev --no-package-lock` in
`.opencode/` and rerun `uf init`.
`uf doctor`'s `manifest-install` check compares each pin uf ships
with the installed version, so packages you add are never reported
as drift. It does not read `overrides`, so confirm the nested copies
with:

```bash
(cd .opencode && npm ls zod toml effect cross-spawn glob minimatch tar @opencode/plugin)
```

Every `zod` entry should read 4.6.6, every `toml` entry 5.0.1,
every `effect` entry 4.1.0, every `@opencode/plugin` entry 2.6.6,
every `cross-spawn` entry 7.1.2, every `glob` entry 15.0.20, every
`minimatch` entry 11.0.31, and every `tar` entry 8.2.3.

**Provenance.** This repository records the verification trail in
`internal/scaffold/testdata/plugin-package-provenance.json`: for each
direct pin its version, license, and registry maintainers (with the
`@opencode/plugin` pin additionally carrying its upstream git head and
npm integrity hash), and for
each security override (`cross-spawn`, `effect`, `glob`,
`minimatch`, `tar`, `toml`, `uuid`, `zod`) its version, upstream
git head, and npm integrity hash, with the date they were verified
(`verified_at`). A scaffold test fails if the shipped pins and that
record drift apart. Rollback is a revert of the pin commit: PR
#957's restores zod 4.1.8 and toml 4.2.0; reverting the effect
override restores effect 4.0.0-beta.103 (its value before the
2.6.6 migration — the pre-migration beta-83 note no longer
applies); reverting the cross-spawn
override restores cross-spawn 7.0.6; reverting the `glob`,
`minimatch` or `tar` override restores the npmcli tree's
vulnerable resolution (glob 13.0.5, minimatch 10.2.5,
tar 7.5.24). Reverting only the move to `glob` 15.0.20 restores
14.0.9, which GHSA-ph72-6qx5-m2gq and GHSA-w4g8-mp59-hhc3 affect.
