## Context

`acquire_sibling_evidence` verifies where a sibling repository
lives and where it came from before serving its files. Both
checks were written for a plain checkout and an HTTPS remote.

## Goals / Non-Goals

### Goals

- Make `clone-on-review` work in stealth-overlay checkouts and
  under an HTTPS-to-SSH `insteadOf` rewrite.
- Keep refusing path escapes and foreign origins.

### Non-Goals

- Accepting SSH URLs in `.uf/sibling-repos.yaml`.
- Accepting SSH host aliases, mirrors or credentialed URLs.
- Updating `local_paths` checkouts, which uf never modifies.

## Decisions

### D1: Allow the checkout's own overlay root

The allowed roots are the canonical project root and
`<parent-of-checkout>/.uf/<checkout-name>`. The second is
derived from the layout, never from the symlink's target:
a root taken from the link would let any link approve itself.
A missing or unresolvable overlay root leaves only the project
root. This matches D1 of `feedback-triage-overlay-symlink`.

### D2: Keep verifying the effective origin URL

The check still reads `git remote get-url origin`, the URL git
contacts, and now parses `git@github.com:owner/repo` and
`ssh://git@github.com[:22]/owner/repo`. Reading the configured
URL (`git config remote.origin.url`) would also clear the
rejection, but would no longer notice a rewrite to another
host or repository.

## Risks / Trade-offs

- **R1**: A symlink within the overlay root is accepted. The
  overlay is the operator's own directory and already supplies
  `.uf/sibling-repos.yaml`; links leaving it are refused.
- **R2**: Local checkouts with an SSH origin are now eligible
  as `local_paths`. They must still be clean and match the
  declared repository.
