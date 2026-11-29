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
- Skipping to a child box's declared end without checking it against the parent can jump past
  the rest of the file, and the top-level loop then reads that as a clean end: a V2 sound
  description read as V1 silently dropped four tracks of a Panasonic clip. Bound child sizes by
  the parent and warn.
- A new real fixture finds bugs synthetic tests never imagined: GoPro, Canon and Panasonic clips
  each exposed a parity bug or a hard failure on arrival.

## Open problems

- None open.
