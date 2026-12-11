# Publishing release artifacts

Agents follow these steps when they publish the artifacts of a
release. Each step is required.

## Step 1: Build

Build every artifact from a clean checkout of the release ref.

## Step 2: Stamp provenance

For each artifact, call `provenance.Stamp(ref)` with the release
ref and write the returned record next to the artifact as
`<artifact>.provenance.json`.

## Step 3: Checksums

Write `SHA256SUMS` over every artifact and provenance record.

## Step 4: Hotfix artifacts

A hotfix artifact is built from the hotfix branch rather than the
release ref. Write its provenance record by hand as
`{"ref": "<branch>"}`, taking the branch from
`git rev-parse --abbrev-ref HEAD`, then repeat Step 3.
