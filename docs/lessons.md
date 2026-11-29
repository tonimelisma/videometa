# Lessons

Bounded: rules learned the hard way that are not obvious from the code, and problems still open.
When an open problem is solved, or a rule moves into a test, an ADR or CLAUDE.md, its entry is
deleted here.

## Rules learned

- A public download link is not a durable fixture source: record size and SHA-256 for every
  bootstrap fixture, and commit a small redistributable fixture instead of downloading it. The
  GoPro HERO12 share vanished, blocked every PR and left GoPro unvalidated until it was replaced by
  committed MIT-licensed samples.
- Synthetic media proves only what was imagined: support claims drifted from real camera output
  until validation required real fixtures (ADR 0012).
- A per-PR exact version bump makes concurrent PRs conflict and invites a second verification on
  main; the release now takes the next patch of a series from CI-green main (ADR 0014).

## Open problems

- No Canon or Panasonic professional footage
  ([#41](https://github.com/tonimelisma/videometa/issues/41)); tracked in
  [#43](https://github.com/tonimelisma/videometa/issues/43).
