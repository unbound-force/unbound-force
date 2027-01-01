## Why

`fetch: clone-on-review` is meant to give every review the
latest declared branch of each sibling. Two checks in
`.opencode/lib/review-dispatch-sibling-evidence.ts` reject
valid setups, so those reviews get no sibling evidence and
only a non-blocking `unavailable` result:

1. In a stealth-overlay checkout `.uf` is a symlink to
   `<parent>/.uf/<checkout>/.uf`. The clone destination
   resolves outside the project root and is refused as
   `clone-path-invalid`.
2. `git remote get-url` applies `url.<base>.insteadOf`. With
   the common HTTPS-to-SSH rewrite, the clone uf has just made
   reports `git@github.com:owner/repo.git`. Only HTTPS origins
   are parsed, so it is refused as `candidate-unverifiable`.

## What Changes

1. Target-root-relative clone, cache and local paths may
   resolve into the project root or the checkout's own overlay
   root, the rule `feedback-triage-overlay-symlink` set for
   artifact writes.
2. The origin check accepts GitHub's SSH forms of the declared
   repository.
3. The scaffold mirror stays byte-identical.

## Capabilities

### New Capabilities
- `sibling-evidence`: path confinement and origin
  verification of sibling candidates.

### Modified Capabilities
- None.

### Removed Capabilities
- None.

## Impact

- **Code**: `.opencode/lib/review-dispatch-sibling-evidence.ts`
  and its scaffold mirror.
- **Tests**: `.opencode/test/sibling-evidence.test.ts`.
- **Docs**: `schemas/sibling-repos/README.md` and its `.uf`
  copy, `CHANGELOG.md`.
- **Unchanged**: the declaration schema (URLs are still
  credential-free HTTPS), result shape, reason codes and
  evidence limits.

## Constitution Alignment

Assessed against the Unbound Force org constitution.

### I. Autonomous Collaboration

**Assessment**: PASS

Evidence keeps its provenance; no runtime coupling is added.

### II. Composability First

**Assessment**: PASS

Sibling evidence works in overlay and plain checkouts with no
new dependency.

### III. Observable Quality

**Assessment**: PASS

Result fields and rejection codes are unchanged.

### IV. Testability

**Assessment**: PASS

Both rules are covered in isolation by the vitest suite.

### V. Security by Default

**Assessment**: PASS

Links that leave both roots are still refused, and the origin
check still inspects the URL git contacts.

### VI. Deterministic Execution

**Assessment**: PASS

Both checks are mechanical and tool-owned.
