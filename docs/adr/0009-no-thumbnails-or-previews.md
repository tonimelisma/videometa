# 0009. No generated thumbnails or preview extraction

- Status: accepted
- Date: 2026-11-28
- Aliases: D-15 (former decision-registry IDs in the requirements document)

## Context and problem

Thumbnails and previews require decoding media payloads, which a metadata reader should not do.

## Decision drivers

- Stay a metadata reader
- No codec or image dependencies

## Considered options

### No generated thumbnails or preview extraction; cover art carried as embedded metadata stays in scope as a tag (chosen)

- Good: Small, dependency-free package.
- Bad: Callers needing previews use another tool.
- Failure modes: None.

### Extract previews

- Good: Convenient.
- Bad: Decoding and image work outside the package's purpose.
- Failure modes: Dependencies and large reads.

## Decision

videometa never generates thumbnails or extracts preview frames.

## Consequences

Any preview capability lives in a consumer.

## Confirmation

Review rule; no code path decodes media payloads (REQ-NF-01's streaming tests bound reads).

## Retirement proof

A preview need that can be met by reporting a byte range without decoding.

## Reversal plan

Report preview byte ranges as metadata; additive.
