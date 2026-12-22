## ADDED Requirements

### Requirement: Council eval time limits

Each council eval scenario under `.eval/council/` MUST set
`timeout_seconds` to 9000 (150 minutes), which keeps spec 037's
FR-026 floor of 90 minutes. The `run` job of
`.github/workflows/ci_eval_council.yml` MUST set
`timeout-minutes` to 180, so a run the driver stops at its limit
is still stored, scored and uploaded.


#### Scenario: A multi-round council run finishes

- **GIVEN** a council eval run whose review loop needs three or
  four rounds and between 90 and 150 minutes
- **WHEN** the `run` job executes it
- **THEN** the driver lets the run finish instead of stopping it
  at 90 minutes
- **AND** the run is stored as a success, not a timeout

#### Scenario: A driver timeout is still uploaded

- **GIVEN** a council eval run that exceeds 150 minutes
- **WHEN** the driver stops it at its limit
- **THEN** the run is stored and its artifact uploaded before
  the job reaches 180 minutes
