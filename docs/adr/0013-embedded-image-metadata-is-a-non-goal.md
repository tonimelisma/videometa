# 0013. Embedded image metadata is a non-goal

- Status: accepted
- Date: 2026-11-28
- Aliases: D-27 (former decision-registry IDs in the requirements document)

## Context and problem

Early prototypes parsed EXIF/TIFF, XMP/RDF and IPTC-IIM payloads carried inside videos. That made videometa a second image-metadata library (see `docs/research/2026-03-17-project-history.md`).

## Decision drivers

- A coherent package boundary
- Go already has image-metadata libraries

## Considered options

### Do not parse embedded image metadata, and do not route `uuid` EXIF/XMP, `XMP_`, `meta/iloc` image payloads or EXIF `ApplicationNotes` (chosen)

- Good: Small, video-native scope.
- Bad: Callers wanting that data pair videometa with an image library.
- Failure modes: None: those payloads are simply not reported.

### Parse everything exiftool can see

- Good: Broadest output.
- Bad: Duplicates image libraries; huge surface.
- Failure modes: Endless parity work outside video.

## Decision

EXIF/TIFF, XMP/RDF and IPTC-IIM payloads are out of scope, even inside video containers.

## Consequences

No decoder or route for embedded image metadata may be added back.

## Confirmation

`TestRequirementsDeclareEmbeddedImageMetadataNonGoal` (REQ-API-01) and code review.

## Retirement proof

A video-native need that can only be met through an embedded image payload.

## Reversal plan

Add a separate package for embedded payloads; videometa's scope stays.
