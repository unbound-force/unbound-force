---
topic: opencode-v2-migration
tier: draft
compiled_at: 2026-12-27T23:25:34Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - opencode-v2-migration-20261102T003406-jay-flowers
  - opencode-v2-migration-20261102T005727-jay-flowers
  - opencode-v2-migration-20261102T005730-jay-flowers
  - upgrade-paths-20261102T005735-jay-flowers
---

# opencode-v2-migration

## Compatibility Before Cutover

Keep the canonical branch on the old-version config shape during the dual-runtime period: OpenCode v2 normalizes it in memory without rewriting source files [opencode-v2-migration-20261102T005730-jay-flowers]. Land new entrypoints incrementally through ordinary short-lived feature branches, with one source exporting both styles, for example `{ ...Plugin.define({ id, setup }), server() }` [opencode-v2-migration-20261102T005730-jay-flowers]. This keeps old-version contributors and downstream scaffold consumers working without a long-lived migration branch, and lets contributors choose when to switch binaries [opencode-v2-migration-20261102T005730-jay-flowers].

Audit unpinned installers before setting the cutover timeline: `uf setup` installs the latest OpenCode unpinned through `internal/setup/setup.go`, so downstream machines can receive the new major immediately [opencode-v2-migration-20261102T003406-jay-flowers, opencode-v2-migration-20261102T005730-jay-flowers]. Land dual-entry compatibility and version-gated scaffold emission before promoting the new major or flipping the installer default, using the existing runtime version probe to select the emitted config [opencode-v2-migration-20261102T003406-jay-flowers, opencode-v2-migration-20261102T005730-jay-flowers].

The migration umbrella issue unbound-force/unbound-force#797 identifies the hard deadline: an unpinned installer distributes OpenCode v2 as soon as upstream ships it, even without a separate installer promotion [upgrade-paths-20261102T005735-jay-flowers]. Audit every install-latest path first and treat it as a sequencing constraint: the plugin port and scaffold dual-emission must land before those paths can deliver the new major [upgrade-paths-20261102T005735-jay-flowers].

## Installer Rollout and Observability

Follow the sequence modeled by unbound-force issue #801: land version-gated dual emission first, then add an explicit opt-in install flag for the new major, and defer the default flip to a later, separately tracked phase [opencode-v2-migration-20261102T003406-jay-flowers]. Have post-install and doctor guidance report which major is installed so version skew is visible [opencode-v2-migration-20261102T003406-jay-flowers]. Apply this sequence to every hero repo with an install path during the org-wide v2 migration [opencode-v2-migration-20261102T003406-jay-flowers].

## Permission Defaults and CI Isolation

OpenCode v2 changes `external_directory` from ask-by-default in v1 to allow-by-default [opencode-v2-migration-20261102T005727-jay-flowers]. The architecture docs for `council-review-action` identify `external_directory: deny`, set through `OPENCODE_CONFIG_CONTENT`, as the layer that confines file reads to the project workspace while CI processes untrusted PR diffs [opencode-v2-migration-20261102T005727-jay-flowers].

Every v2 config emission must set `external_directory` explicitly: `ask` for interactive runtimes and `deny` for the CI sandbox [opencode-v2-migration-20261102T005727-jay-flowers]. Omitting the rule silently falls back to allow-by-default, weakening the sandbox [opencode-v2-migration-20261102T005727-jay-flowers]. Treat permission-default changes as security risks in any agent runtime major upgrade, and trace each changed default to every consumer that relies on it [opencode-v2-migration-20261102T005727-jay-flowers].

## Rollback and Old-Version Support

Keeping the canonical config in the old shape until cutover limits rollback to reverting the config-conversion commits [opencode-v2-migration-20261102T005730-jay-flowers]. At cutover, not before, cut an old-version support branch from the pre-cutover commit, limit it to critical and security fixes, and retire it after 90 days [opencode-v2-migration-20261102T005730-jay-flowers].
