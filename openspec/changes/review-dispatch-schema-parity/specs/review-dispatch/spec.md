## ADDED Requirements

### Requirement: Review Dispatch Schema Model Parity

The published review-dispatch payload schema MUST accept every
run and plan model shape that the review-dispatch plugin's
runtime validation accepts. Model names MUST allow `@` in every
segment after the provider, and `model_id` MUST allow `@`. A run
with `source: advisor` and null `requested_model` MUST validate
with null `provider`, `model_id` and `variant` and a resolved
parent model. A drift test MUST pin these rules to the plugin.

#### Scenario: Model name with @ validates

- **GIVEN** a dispatch payload whose run has
  `requested_model: google-vertex-anthropic/claude-opus-4-6@default`,
  `provider: google-vertex-anthropic` and
  `model_id: claude-opus-4-6@default`, and whose plan entry has
  the same `model`
- **WHEN** the payload is validated against the schema
- **THEN** validation succeeds

#### Scenario: @ in the provider segment is rejected

- **GIVEN** a dispatch payload whose run has
  `requested_model: google@vertex/claude-opus-4-6`
- **WHEN** the payload is validated against the schema
- **THEN** validation fails, as the plugin's `ModelSchema` does

#### Scenario: Host-resolved advisor run validates

- **GIVEN** a successful run with `source: advisor`, null
  `requested_model`, `provider`, `model_id` and `variant`, and a
  non-null `resolved_parent_model`
- **WHEN** the payload is validated against the schema
- **THEN** validation succeeds

#### Scenario: Host-resolved advisor run with a provider is rejected

- **GIVEN** a run with `source: advisor`, null `requested_model`
  and a non-null `provider`
- **WHEN** the payload is validated against the schema
- **THEN** validation fails

#### Scenario: Explicit run still requires request provenance

- **GIVEN** a run with `source: explicit` and null
  `requested_model`
- **WHEN** the payload is validated against the schema
- **THEN** validation fails

#### Scenario: Schema drift from the plugin is detected

- **GIVEN** the schema's model or `model_id` pattern differs from
  the plugin's runtime regex
- **WHEN** the Go test suite runs
- **THEN** the drift test fails and names both patterns
