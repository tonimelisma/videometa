# 0011. QUICKTIME and VENDOR sources; namespaces are stable route identities

- Status: accepted
- Date: 2026-11-28
- Aliases: D-23, D-25 (former decision-registry IDs in the requirements document)

## Context and problem

Tags come from standard QuickTime routes and from vendor-specific container families; callers need to tell them apart and address a route reliably (REQ-API-05, REQ-VENDOR-02).

## Decision drivers

- Stable, addressable routes
- A small, meaningful source taxonomy

## Considered options

### `QUICKTIME` for standard and container-native routes, `VENDOR` for vendor families; namespaces are exact route identities with 1-based track ordinals (`moov/trak[1]/mdia/hdlr`), vendor namespaces `VendorName/route` (`Sony/meta/nrtm`) (chosen)

- Good: Routes are stable API; vendors are visible.
- Bad: Namespace strings become part of the contract.
- Failure modes: A route rename breaks callers; it is a minor bump.

### One source for everything

- Good: Simpler.
- Bad: Vendor data indistinguishable from standard data.
- Failure modes: Callers string-match tag names.

## Decision

Two public tag sources, `QUICKTIME` and `VENDOR`, and namespace strings that are stable route identities.

## Consequences

Changing a namespace string is an API change.

## Confirmation

REQ-API-05 and REQ-VENDOR-02 tests in `videometa_test.go`; golden tests compare namespaces.

## Retirement proof

A third kind of metadata that fits neither source.

## Reversal plan

Add a source bit; additive.
