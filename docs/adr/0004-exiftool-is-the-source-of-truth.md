# 0004. exiftool is the source of truth for tag names and values

- Status: accepted
- Date: 2026-11-28
- Aliases: D-08, D-09, D-12 (former decision-registry IDs in the requirements document)

## Context and problem

Users compare videometa's output with exiftool, the de facto reference. Tag names are part of the API contract (REQ-QT-03, REQ-QT-07, REQ-NF-04, REQ-VENDOR-04).

## Decision drivers

- A single, external correctness oracle
- Tag names stable and recognisable
- Catching drift when exiftool or the parser changes

## Considered options

### Match exiftool exactly: names character for character, values as `exiftool -n` gives them (GPS in decimal degrees), checked against committed grouped and ordered exiftool goldens regenerated in CI (chosen)

- Good: Objective oracle; drift is caught by a diff.
- Bad: Inherits exiftool's naming quirks.
- Failure modes: An exiftool upgrade that changes output turns CI red until goldens are reviewed.

### Our own naming scheme

- Good: Freedom to design names.
- Bad: No oracle; users must learn a second vocabulary.
- Failure modes: Silent divergence nobody notices.

## Decision

Every supported tag name and value conversion matches exiftool. Grouped `exiftool -n -json -g` and duplicate-preserving `exiftool -a -n -G0 -S` goldens are committed, and CI reruns `go generate ./gen` and diffs them. When in doubt, exiftool wins.

## Consequences

Renaming a tag is an API change and a minor-version bump. exiftool's version is pinned in `script/setup-exiftool.sh`.

## Confirmation

`videometa_golden_test.go`, `videometa_golden_ordered_test.go` (REQ-NF-04, REQ-QT-07, REQ-VENDOR-04) and the golden regeneration diff in `script/verify`.

## Retirement proof

exiftool stops being the reference consumers compare against.

## Reversal plan

Introduce our own names with an exiftool-name alias table; costs a breaking API change.
