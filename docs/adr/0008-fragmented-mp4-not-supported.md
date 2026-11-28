# 0008. Fragmented MP4 is not supported

- Status: accepted
- Date: 2026-11-28
- Aliases: D-14 (former decision-registry IDs in the requirements document)

## Context and problem

Fragmented MP4 (`moof`) spreads track data across fragments; the validated corpus has no fragmented camera originals (REQ-BOX-08).

## Decision drivers

- Scope limited to camera and phone originals
- Honest failure instead of wrong output

## Considered options

### Return an error when `moof` is detected (chosen)

- Good: Callers learn immediately the file is out of scope.
- Bad: Fragmented files yield nothing.
- Failure modes: A clear error, never wrong values.

### Parse fragments

- Good: Broader coverage.
- Bad: Large new surface with no real fixtures to validate it.
- Failure modes: Unvalidated output.

## Decision

A `moof` box makes the decode return a fragmented-MP4 error.

## Consequences

Supporting fragmented MP4 needs real fixtures and a new decision.

## Confirmation

REQ-BOX-08 test in `videometa_test.go`.

## Retirement proof

A real consumer needs fragmented MP4 and real fixtures exist to validate it.

## Reversal plan

Implement fragment traversal; additive, no API break.
