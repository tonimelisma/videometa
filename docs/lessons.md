# Lessons

Bounded: rules learned the hard way that are not obvious from the code, and problems still open.
When an open problem is solved, or a rule moves into a test, an ADR or CLAUDE.md, its entry is
deleted here.

## Rules learned

- A public download link is not a durable fixture source: record size and SHA-256 for every
  bootstrap fixture, and when a source disappears mark the fixture sourceless (it skips) rather
  than leaving CI red. The GoPro HERO12 share vanished and blocked every PR until it was marked.
- Synthetic media proves only what was imagined: support claims drifted from real camera output
  until validation required real fixtures (ADR 0012).
- A per-PR exact version bump makes concurrent PRs conflict and invites a second verification on
  main; the release now takes the next patch of a series from CI-green main (ADR 0014).

## Open problems

- GoPro metadata has no real-file validation in CI until a new public source exists
  ([#40](https://github.com/tonimelisma/videometa/issues/40)).
- No Canon or Panasonic professional footage, and no file-level 64-bit box-size fixture
  ([#41](https://github.com/tonimelisma/videometa/issues/41),
  [#42](https://github.com/tonimelisma/videometa/issues/42)); tracked in
  [#43](https://github.com/tonimelisma/videometa/issues/43).
