# 0014. Release every CI-green main commit; VERSION holds the series

- Status: accepted
- Date: 2026-11-28
- Aliases: D-28, D-29, D-30 (former decision-registry IDs in the requirements document)

## Context and problem

Every merge to main used to be release-producing, with `VERSION` holding the exact next tag and every PR bumping it and adding reviewed notes (`release-guard`), and the release workflow re-running the whole verification on main. The per-PR bump made concurrent PRs conflict and duplicated CI work (REQ-NF-12).

## Decision drivers

- Nobody tags or publishes by hand
- No per-PR bookkeeping
- Release only what CI verified, without verifying twice

## Considered options

### `VERSION` holds the series (`MAJOR.MINOR`); a `workflow_run` of `CI`, on success of a push to main, tags that commit with the next patch in the series and publishes a release (notes from `docs/releases/<tag>.md` when present, else generated) (chosen)

- Good: No PR touches the version; one verification; every merge ships.
- Bad: Patch numbers say nothing about the change size within a series.
- Failure modes: A failed release run leaves the commit untagged; re-running it releases the same commit, never a second version.

### Keep the per-PR exact bump and release-guard

- Good: Reviewed version and notes in every PR.
- Bad: Bump conflicts between PRs; a full re-verification on main.
- Failure modes: Merge friction and duplicate CI time.

## Decision

Every push to main that passes CI is released as `v<series>.<next patch>`. A minor or major series starts by editing `VERSION` in a PR (pre-1.0: an exported API, tag-name, namespace or support-policy change bumps the minor). A commit that already has a release tag is skipped.

## Consequences

PRs no longer bump `VERSION` or add notes. The release workflow never re-runs tests; it trusts CI on the same commit.

## Confirmation

The release job's conditions in `.github/workflows/release.yml`; each increment's final report links the release it produced (REQ-NF-12 is unverified for that reason).

## Retirement proof

A consumer needs release contents reviewed before publication.

## Reversal plan

Restore a guard that requires notes per PR; cost is the old friction.
