# 0010. Timestamps are time.Time with the original zone preserved

- Status: accepted
- Date: 2026-11-28
- Aliases: D-16 (former decision-registry IDs in the requirements document)

## Context and problem

QuickTime `CreationDate` carries a local time with offset, while `mvhd` is UTC. Collapsing them loses the local wall clock (REQ-API-11, REQ-API-12, REQ-QT-08).

## Decision drivers

- Keep the capture-local wall clock
- Make UTC comparison easy

## Considered options

### Go `time.Time` with the original time zone preserved, plus a `GetDateTimeUTC()` convenience (chosen)

- Good: Idiomatic; both views available.
- Bad: Callers must not assume UTC.
- Failure modes: A caller formatting in local time without care shows the wrong zone.

### Normalise everything to UTC

- Good: Uniform.
- Bad: The local wall clock is lost.
- Failure modes: Photos-by-day grouping goes wrong.

## Decision

Timestamps are `time.Time` in their original zone; `GetDateTimeUTC()` normalises.

## Consequences

No decoder may convert a zoned timestamp to UTC before it reaches the caller.

## Confirmation

REQ-API-11, REQ-API-12, REQ-QT-08 tests in `videometa_test.go` and `datetime_test.go`.

## Retirement proof

Go gains a richer timestamp type that callers prefer.

## Reversal plan

Change the getters' return type; a breaking API change.
