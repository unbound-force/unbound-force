# Data Model: Scaffold v2 Dual-Emission

<!-- change: scaffold-v2-dual-emission
     originating_issue: 801
     Defines the data entities this change introduces or
     extends. Requirement references: SC-FR-025,
     SC-FR-026, SC-FR-027, SETUP-FR-002. Strategic
     alignment: specs/039-opencode-v2-migration
     (FR-013 pin-bump re-check list, data-model.md). -->

## ADDED Entities

### ask_rule_excerpt

The golden `external_directory` ask-rule entry captured
from the verified `@opencode/cli@2.6.6` permissions
surface. SC-FR-025 requires every v2 emission to carry a
`permissions` array entry that byte-matches this excerpt.

| Property | Type | Constraints | Description |
| ----- | ----- | ----- | ----- |
| name | `string` | fixed: `ask_rule_excerpt` | Entity identity |
| captured_from | `string` | exact pin identity | `@opencode/cli@2.6.6`, the pinned v2 runtime named by SC-FR-026 |
| shape | `JSON object` | a single `permissions` array entry of type `ask` covering paths outside the project directory | The emitted `opencode.json` entry MUST byte-match this shape |
| storage | `file path` | `internal/scaffold/testdata/` (tracked) | Golden excerpt file read by the scaffold drift tests |
| captured_by | `procedure` | read from the verified pinned binary's permissions surface (e.g. `opencode debug config`), recorded next to the file | Captured once per pin; the capture procedure is mechanical, never hand-authored |
| asserted_by | `test` | scaffold drift tests per SC-FR-027 | Byte-match asserted in every v2 emission; a v2 emission omitting the entry fails the drift test |
| drift_ownership | `owner` | scaffold drift tests | Excerpt/emission mismatch fails SC-FR-027; a changed permissions surface on a new pin is surfaced by re-capture |
| lifecycle | `state machine` | captured → asserted → re-captured | Re-captured on every `2.x` pin bump as part of the FR-013 / Gatekeeping re-check list before the bump lands |

#### Scenario: Excerpt asserted in every v2 emission

- **GIVEN** the stored `ask_rule_excerpt` for
  `@opencode/cli@2.6.6`
- **WHEN** the drift tests run a v2 emission
- **THEN** the emission's `permissions` entry MUST
  byte-match the stored excerpt and the test MUST fail on
  any omission or divergence

#### Scenario: Pin bump re-captures the excerpt

- **GIVEN** a planned bump of the pinned v2 runtime
- **WHEN** the FR-013 / Gatekeeping re-check list runs
  before the bump lands
- **THEN** the excerpt MUST be re-captured from the new
  verified permissions surface, committed with the bump,
  and the drift tests MUST pass against the new excerpt

## EXTENDED Entities

### plugin_package_provenance

SC-FR-026 extends the existing provenance record at
`internal/scaffold/testdata/plugin-package-provenance.json`
with the `@opencode/plugin@2.6.6` pin. The entity's shape,
lifecycle, and drift ownership are unchanged from the
existing convention: the file lists the exact runtime pin
set with a `VerifiedAt` timestamp, asserted by the
existing provenance tests.

| Property | Type | Constraints | Description |
| ----- | ----- | ----- | ----- |
| packages | `map<string, string>` | exact pins only | `@opencode-ai/plugin@1.19.0`, `@opencode/plugin@2.6.6`, `zod@4.6.6` |
| VerifiedAt | `date` | on or after merge date | Re-verified on every pin bump |
| drift_ownership | `test` | existing provenance tests | A pin-set or timestamp mismatch fails the provenance suite |

### Relationships

- `ask_rule_excerpt` is consumed by SC-FR-025 (emission)
  and asserted by SC-FR-027 (drift).
- `ask_rule_excerpt.captured_from` and
  `plugin_package_provenance.packages` name the same pin
  (`2.6.6`); both re-verify on bump via the FR-013
  re-check list.
- The installer's recorded sha512 `dist.integrity` for
  `@opencode/cli@2.6.6` (SETUP-FR-002) is the transport
  companion of `ask_rule_excerpt.captured_from`: the same
  pin that is installed is the pin the excerpt was
  captured from.
