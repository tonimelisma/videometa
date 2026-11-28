# 0006. Best-effort decoding: skip unknown boxes, warn on malformed supported payloads

- Status: accepted
- Date: 2026-11-28
- Aliases: D-11, D-17 (former decision-registry IDs in the requirements document)

## Context and problem

Real files contain unknown boxes, truncated tails and one malformed vendor payload next to good metadata (REQ-BOX-07, REQ-API-09, REQ-API-17, REQ-API-18).

## Decision drivers

- Return every tag that can be read
- Make failures visible without aborting
- Never panic

## Considered options

### Skip unknown boxes silently; warn through `Warnf` and continue on malformed supported payloads; decode partially when `moov` is reachable, return partial results plus an error otherwise (chosen)

- Good: Maximum useful output; failures are reported.
- Bad: Callers must look at warnings and errors.
- Failure modes: A caller ignoring `Warnf` misses that a payload was skipped.

### Fail the whole decode on the first problem

- Good: Simple contract.
- Bad: One bad vendor atom loses all metadata.
- Failure modes: Users see nothing for files exiftool reads fine.

## Decision

Unknown boxes are skipped silently; malformed supported payloads warn and are skipped; a file with no supported metadata returns an empty result and no error; when `moov` cannot be reached the decode returns what it has plus an error.

## Consequences

Partial failure is first-class: one malformed vendor payload must not abort unrelated supported metadata.

## Confirmation

REQ-BOX-07, REQ-API-09, REQ-API-17, REQ-API-18 tests in `videometa_test.go`; fuzz targets (REQ-NF-05).

## Retirement proof

Consumers need a strict mode more than partial results.

## Reversal plan

Add a strict option that turns warnings into errors.
