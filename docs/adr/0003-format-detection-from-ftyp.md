# 0003. One MP4 format value, MOV vs MP4 detected from ftyp

- Status: accepted
- Date: 2026-11-28
- Aliases: D-03, D-04 (former decision-registry IDs in the requirements document)

## Context and problem

MP4 and MOV share ISOBMFF but differ in which atoms and conventions apply. Callers rarely know which one they hold (REQ-API-04, REQ-BOX-06).

## Decision drivers

- Callers should not need to know the container dialect
- The parser must still apply MOV-specific rules

## Considered options

### A single `VideoFormat` value; MOV vs MP4 decided internally from the `ftyp` major and compatible brands (chosen)

- Good: Simple API; detection uses the file's own claim.
- Bad: An `ftyp` that lies changes routing.
- Failure modes: A mislabelled file is parsed in the wrong dialect; tags may be missing, never invented.

### Separate MP4 and MOV enum values chosen by the caller

- Good: Explicit.
- Bad: Callers guess, usually from the extension.
- Failure modes: Wrong guesses produce wrong parsing.

## Decision

`Options.VideoFormat` is optional and has one MP4 value; the dialect is auto-detected from `ftyp`.

## Consequences

New container dialects (if ever) are detected, not passed in.

## Confirmation

REQ-API-04 and REQ-BOX-06 tests in `videometa_test.go`.

## Retirement proof

A real file whose dialect cannot be determined from `ftyp` but matters for parsing.

## Reversal plan

Add an override option; existing callers are unaffected.
