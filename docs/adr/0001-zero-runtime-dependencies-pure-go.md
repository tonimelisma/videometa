# 0001. Zero runtime dependencies, pure Go, no CGo

- Status: accepted
- Date: 2026-11-28
- Aliases: D-01 (former decision-registry IDs in the requirements document)

## Context and problem

Consumers want a video-metadata reader they can cross-compile and ship without Perl, exiftool or a C toolchain (REQ-NF-07, REQ-NF-08). Every runtime dependency is also a supply-chain and licensing surface for a small library.

## Decision drivers

- Deployability: `CGO_ENABLED=0` builds on every target
- Supply-chain and license surface
- Effort to write parsers by hand

## Considered options

### Standard library only, hand-written ISOBMFF and vendor parsers (chosen)

- Good: Builds anywhere, nothing to audit beyond the module itself.
- Bad: Every parser is ours to write and fuzz.
- Failure modes: A parser bug is ours alone to find; fuzzing and real-fixture goldens exist for that.

### Wrap exiftool or a C library

- Good: Instant breadth of formats.
- Bad: Runtime binary or CGo, which defeats the package's reason to exist.
- Failure modes: Missing binary or ABI mismatch at runtime, seen only by the deployer.

## Decision

Standard library only at runtime; test-only dependencies (`frankban/quicktest`, `google/go-cmp`) are allowed. `go build` must work with `CGO_ENABLED=0`.

## Consequences

Every format and vendor family costs hand-written, fuzzed parsing. A dependency that is not test-only is forbidden.

## Confirmation

CI builds with `CGO_ENABLED=0` (`script/verify`); a PR that adds a non-test `require` to `go.mod` is rejected in review (REQ-NF-08 is unverified for that reason).

## Retirement proof

A capability that cannot reasonably be written in pure Go becomes a hard requirement of a real consumer, and that consumer accepts the cost.

## Reversal plan

Add the dependency behind an internal interface; cost is a new supply-chain surface and possibly CGo for every consumer.
