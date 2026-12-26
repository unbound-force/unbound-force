## ADDED Requirements

### Requirement: Sibling Path Confinement

**ID: SE-FR-001** This requirement MUST be satisfied.

A target-root-relative `local_paths`, `clone_path` or
`cache_path` MUST be used only when its realpath is contained
by the project root or by the checkout's own overlay root
`<parent-of-checkout>/.uf/<checkout-name>`. The overlay root
MUST be derived from the checkout layout and MUST NOT be
derived from a symlink's target. When it cannot be resolved,
only the project root MUST be allowed.

#### Scenario: Overlay checkout

- **GIVEN** `.uf` is a symlink into the checkout's own overlay
  root and a sibling declares `clone-on-review`
- **WHEN** evidence is acquired twice
- **THEN** the first call MUST clone and the second MUST fetch
- **AND** both MUST report the sibling as available

#### Scenario: Link leaves both roots

- **GIVEN** a clone or cache path resolves outside both roots,
  including into another checkout's overlay root
- **WHEN** evidence is acquired
- **THEN** the path MUST be rejected
- **AND** no git command MUST run against it

### Requirement: Sibling Origin Verification

**ID: SE-FR-002** This requirement MUST be satisfied.

The origin check MUST use the URL git reports after
`url.<base>.insteadOf` is applied. It MUST accept the declared
GitHub repository in HTTPS form, `git@github.com:` form, or
`ssh://git@github.com/` form with no port or port 22. Any
other host, port, user or repository MUST be rejected.
Declared URLs MUST remain credential-free HTTPS.

#### Scenario: HTTPS rewritten to SSH

- **GIVEN** git rewrites `https://github.com/` to
  `git@github.com:`
- **WHEN** a declared sibling is cloned and verified
- **THEN** the sibling MUST be available

#### Scenario: Rewrite to another host or repository

- **GIVEN** git rewrites the declared URL to another host or
  another GitHub repository
- **WHEN** the clone is verified
- **THEN** the candidate MUST be rejected

## MODIFIED Requirements

None.

## REMOVED Requirements

None.
