# 0007. CONFIG is a request flag; DecodeAll is the convenience API

- Status: accepted
- Date: 2026-11-28
- Aliases: D-13, D-19 (former decision-registry IDs in the requirements document)

## Context and problem

Callers want codec, dimensions, duration and rotation, which are structural facts rather than tags, and many want everything in one call (REQ-API-02, REQ-API-14, REQ-API-20, REQ-API-21, REQ-CFG-01..04).

## Decision drivers

- Keep tags and structural facts separate
- One-call convenience

## Considered options

### `CONFIG` in the `Source` mask requests `DecodeResult.VideoConfig` (codec fourcc plus basic `stsd` parameters); `DecodeAll()` returns `Metadata{Tags, VideoConfig}` and is the only producer of `COMPOSITE` tags (chosen)

- Good: Clear separation; simple common path.
- Bad: Two entry points to document.
- Failure modes: None beyond a caller forgetting to request CONFIG.

### Emit structural facts as ordinary tags

- Good: One mechanism.
- Bad: Mixes exiftool-named tags with derived facts.
- Failure modes: Name clashes with real tags.

## Decision

`CONFIG` is a request flag, not a tag group. `DecodeAll` collects tags and config, and only it emits `COMPOSITE` tags; `Decode` never does.

## Consequences

New structural facts go into `VideoConfig`, not into tags.

## Confirmation

REQ-API-14, REQ-API-20, REQ-API-21 and REQ-CFG tests in `videometa_test.go` and `videometa_fixture_test.go`.

## Retirement proof

Consumers need structural facts in the tag stream.

## Reversal plan

Emit config also as tags under a new source; additive.
