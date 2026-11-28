# 0005. Streaming reads: io.ReadSeeker preferred, io.Reader fallback

- Status: accepted
- Date: 2026-11-28
- Aliases: D-10 (former decision-registry IDs in the requirements document)

## Context and problem

`mdat` can be gigabytes, and inputs may be pipes or network streams (REQ-API-03, REQ-NF-01, REQ-BOX-05).

## Decision drivers

- Bounded memory regardless of file size
- Works on non-seekable inputs
- Fast on seekable ones

## Considered options

### Prefer `io.ReadSeeker`; with only an `io.Reader`, read and discard forward; never buffer a whole file or box (chosen)

- Good: Bounded memory everywhere; seekable inputs skip `mdat` instantly.
- Bad: Non-seekable inputs with `moov` at the end read the whole file once.
- Failure modes: Slow, never out-of-memory.

### Require `io.ReaderAt` or a file path

- Good: Simpler parser.
- Bad: Excludes streams.
- Failure modes: Callers buffer whole files themselves.

## Decision

`Options.R` accepts an `io.ReadSeeker`; an `io.Reader` works with degraded performance. Parsers seek or discard, never read-and-hold, through the `streamReader` helpers.

## Consequences

No parser may hold a box's payload in memory beyond a bounded size.

## Confirmation

REQ-NF-01 and REQ-API-03 tests in `io_test.go`, `videometa_alloc_test.go` and `videometa_test.go`.

## Retirement proof

A consumer need that cannot be met within bounded memory.

## Reversal plan

Add a buffered path behind an option; cost is a second I/O model to test.
