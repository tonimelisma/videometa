# 0002. Lossless, namespace-aware tag collection

- Status: accepted
- Date: 2026-11-28
- Aliases: D-02, D-26 (former decision-registry IDs in the requirements document)

## Context and problem

Video files repeat tags (per track, per vendor route, per locale), and the same tag name can appear from several routes. A flat map would silently overwrite them (REQ-API-16, REQ-API-19, REQ-API-22).

## Decision drivers

- No silent data loss
- Callers can still ask simple questions
- exiftool parity on repeated tags

## Considered options

### Preserve every tag by source + namespace + tag + occurrence order, with `SourceTags` and `NamespaceTags` views (chosen)

- Good: Lossless; repeated tags queryable in order; matches exiftool's ordered output.
- Bad: A richer API than a map.
- Failure modes: A caller that wants one value must pick it; `Find` returns them in decode order.

### Flat `map[string]any` per source

- Good: Simplest API.
- Bad: Last write wins; repeated tags vanish.
- Failure modes: Wrong values with no error.

## Decision

Collected tags keep source, namespace, tag and decode order. `SourceTags.Namespace(name)` returns a lossless `NamespaceTags` view, and repeated tags stay queryable via `Find`.

## Consequences

No public view may flatten or deduplicate. Convenience getters (`GetDateTime`, `GetLatLong`) choose from the full set.

## Confirmation

REQ-API-16, REQ-API-19 and REQ-API-22 tests in `videometa_test.go`; ordered goldens (`videometa_golden_ordered_test.go`) catch lost repeats.

## Retirement proof

No consumer ever needs a repeated or route-specific tag, shown across the validated corpus.

## Reversal plan

Add a flattening view on top; the lossless store stays, so the cost is only API surface.
