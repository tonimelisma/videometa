# 0012. Real fixtures back every support claim; bootstrap fixtures are required in CI

- Status: accepted
- Date: 2026-11-28
- Aliases: D-24, D-31 (former decision-registry IDs in the requirements document)

## Context and problem

Synthetic files prove the parser handles what we imagined, not what cameras write. Large public samples cannot be committed (REQ-NF-11, REQ-TEST-*).

## Decision drivers

- Support claims must reflect real camera output
- Large fixtures cannot live in git
- Local development without downloads stays possible

## Considered options

### A support claim (`[real-fixture]` in requirements) needs a validating test on a real media fixture; synthetic tests are regression coverage only. Bootstrap-downloadable fixtures may skip locally but fail hard with `VIDEOMETA_REQUIRE_LOCAL_FIXTURES=1`, which CI sets after restoring them (chosen)

- Good: Claims are honest; CI checks the full corpus.
- Bad: CI downloads and caches about 1.8 GB.
- Failure modes: A vanished download source turns CI red, as the GoPro share did (#40).

### Count synthetic tests as validation

- Good: Cheap.
- Bad: Claims drift from real files.
- Failure modes: Users hit files we claimed to support and do not.

## Decision

Only real-fixture evidence validates a support claim, enforced by `requirements_traceability_test.go`. CI restores the bootstrap fixtures and requires them; small redistributable fixtures are committed so no claim depends on a third-party link.

## Consequences

A requirement cannot be a support claim on synthetic evidence alone.

## Confirmation

`TestRealFixtureClaimsUseRealFixtureEvidence` in `requirements_traceability_test.go`; `script/check-local-fixtures.sh` and `requireBootstrappedFixture` in CI.

## Retirement proof

A format whose real files cannot be obtained at all, where a synthetic fixture is the only evidence possible.

## Reversal plan

Allow a documented synthetic-evidence class; costs weaker claims.
