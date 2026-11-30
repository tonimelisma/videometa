# CLAUDE.md

## What this is

`videometa` is a pure-Go library that reads video-native and container-native metadata from
MP4/MOV (ISOBMFF) files: QuickTime metadata, Apple and Android `mdta`, vendor families (Pentax
`TAGS`, Sony UUID-PROF, USMT/MTDT and NRTM, GoPro `udta`/GPMF, Canon `udta` strings) and the
video configuration (dimensions, duration, rotation, codec). It ships as a Go module (`github.com/tonimelisma/videometa`),
tagged `vX.Y.Z`; exiftool is its correctness oracle. It is a companion to
[bep/imagemeta](https://github.com/bep/imagemeta) in spirit; usage is in `README.md`.

## Working style

- When it is clear what is wanted, do it. Ask only for what only the user can do, or for a real
  product choice nobody has made yet.
- Don't end a turn with a summary announcing the next step, an offer to continue, or a list of
  decisions that block nothing: take the next step.
- Stop only when nothing can move forward without the user, or when what blocks you is
  deliberately protected (a permission, a ruleset, a secret). Then say exactly what is needed.
- Still confirm destructive or irreversible actions outside the normal flow (deleting data,
  rewriting history, changing settings); the normal flow (branch, commit, PR, merge, release) is
  not one of them.

## Product invariants

- Zero runtime dependencies; `go build` works with `CGO_ENABLED=0`.
  ([ADR 0001](docs/adr/0001-zero-runtime-dependencies-pure-go.md))
- The public API is lossless: tags keep source, namespace, tag and decode order; nothing flattens
  or overwrites. ([ADR 0002](docs/adr/0002-lossless-namespace-aware-tag-collection.md))
- exiftool is the source of truth: tag names match it character for character and values match
  `exiftool -n`; when in doubt, exiftool wins (study `QuickTime.pm` and the vendor modules for edge
  cases). ([ADR 0004](docs/adr/0004-exiftool-is-the-source-of-truth.md))
- Streaming only: never buffer an entire file or an entire box; `mdat` can be gigabytes. Seek or
  discard through the `streamReader` helpers.
  ([ADR 0005](docs/adr/0005-streaming-readseeker-with-reader-fallback.md))
- Partial failure is first-class: unknown boxes are skipped, a malformed supported payload warns
  through `Warnf` and never aborts unrelated metadata, and nothing panics past `Decode()`.
  ([ADR 0006](docs/adr/0006-best-effort-partial-decoding.md))
- `QUICKTIME` and `VENDOR` are the tag sources; namespace strings are stable route identities and
  part of the API. ([ADR 0011](docs/adr/0011-source-taxonomy-and-namespace-contract.md))
- A support claim needs real-fixture evidence; synthetic media is regression coverage only.
  ([ADR 0012](docs/adr/0012-real-fixtures-back-support-claims.md))
- Owner-recorded fixtures carry no private picture, sound or position: video/audio samples are
  zeroed and GPS rewritten in place to a public landmark before commit.
  ([ADR 0015](docs/adr/0015-owner-recorded-fixtures-are-redacted-in-place.md))
- Embedded image metadata (EXIF/TIFF, XMP/RDF, IPTC-IIM), and container routes whose only purpose
  is carrying it (`uuid` EXIF/XMP, `XMP_`, `meta/iloc` image payloads, EXIF `ApplicationNotes`),
  are out of scope and never added back.
  ([ADR 0013](docs/adr/0013-embedded-image-metadata-is-a-non-goal.md))

## Engineering philosophy

- No compatibility shims. When a structure is wrong, replace it and migrate its callers in the
  same change.
- The smallest correct design. Simplicity first; measure before optimizing, never optimize on a
  hunch.
- One owner per fact, per mutation and per side effect. Two places that know the same thing will
  disagree.
- Abstractions only at real boundaries (a process, a network, a storage format, a platform), not
  in anticipation.
- Don't guess and don't fabricate: an unknown API, path, value or result is looked up, measured or
  reported as unknown.
- You own the repository. Nothing is "pre-existing" or someone else's problem, and red CI is never
  waived: it is fixed first.
- Comments and docs describe current behavior and why it is that way, never its history.
- Pre-1.0 and unlaunched: no backwards compatibility. After a refactor the code shows no trace of
  the old architecture; no module is sacred when a better design appears.

## Engineering practices

- Test first. A change in behavior starts with a test that fails without it.
- Every bug, CI failure and review finding gets a regression test, seen failing before the fix;
  quote its red output in the PR.
- The instrumentation flywheel, every increment:
  - Never guess a bug's cause. If the logs and metrics can't explain it, add the instrumentation
    first, so this occurrence or the next one is diagnosable, then fix.
  - Never guess at performance: measure, keep a baseline, optimize, and report before and after.
  - Even when nothing is blocked, review the instrumentation on every path you touched: add what
    was missing, remove what is noise.
- Tests are hermetic: temporary directories and fixtures, never the developer's real data, config
  or accounts.
- Golden files are the primary correctness mechanism: `go generate ./gen` runs exiftool on the
  fixture allowlist and writes grouped JSON plus ordered occurrence goldens to `testdata/`; tests
  compare against them and CI regenerates and diffs them.
- Every supported decoder path has a fuzz target: no panics, no allocation over 10 MB, and
  `InvalidFormatError` for malformed container input. Benchmarks cover the streaming-sensitive
  paths.
- Internal decoders stop with `panic(errStop)` on EOF or error, recovered at the `Decode()`
  boundary; such panics never escape the public API.
- ISOBMFF is big-endian: use `streamReader`'s byte-order-aware reads; `encoding/binary` only in
  bounded test helpers or isolated vendor payload helpers, with the reason in a comment.
- Assertions use `frankban/quicktest`; table-driven where it helps, with specific assertions.
  Every requirement-validating test carries `// Validates: REQ-...`.
- Go style: comments say why, functions do one thing, accept interfaces and return structs, no
  package-level mutable state, named constants instead of magic numbers, named fields in struct
  literals, unexported by default. Wrap errors as `fmt.Errorf("verb noun: %w", err)`, once per
  boundary; never swallow one — a handled partial failure goes to `Warnf`.
- Fixtures: committed validated fixtures are `testdata/IMG_5179.MOV`, `testdata/google.mp4`,
  `testdata/sony_a6700.mp4` and the GoPro samples `testdata/gopro_hero8.mp4` and
  `testdata/gopro_max_heromode.mp4` (MIT, `testdata/gopro_LICENSE.txt`). The large public Canon,
  DJI and Panasonic samples are gitignored and restored by `script/check-local-fixtures.sh`; their tests
  skip when absent unless `VIDEOMETA_REQUIRE_LOCAL_FIXTURES=1`, which CI sets. Acquisition rules and every
  fixture's source and license are in `docs/fixture-acquisition.md`.

## Commands

```sh
script/verify                       # everything CI checks, in one command (CI runs it; see Increment lifecycle)
CGO_ENABLED=0 go build ./...        # fast compile check
go test -race ./...                 # the whole test suite
go test -run TestName ./...         # one test by name
gofumpt -w . && goimports -local github.com/tonimelisma/videometa -w .   # format
golangci-lint run                   # lint
go generate ./gen                   # regenerate the exiftool goldens (needs exiftool)
script/check-local-fixtures.sh      # verify committed fixtures, download the bootstrap ones
script/setup-exiftool.sh            # install the pinned exiftool
script/process-check                # requirements, tests and doc links agree
script/stage start | pre-merge <PR> | post-merge <PR>
```

## Where docs live

- `docs/index.md` maps every doc. Requirements live in `docs/requirements.md`: stable IDs, one
  EARS sentence each, current behavior only, each `[verified]` by a test tagged
  `Validates: <ID>` or `unverified: <why>`. Future work lives in GitHub issues, not in docs.
- `docs/architecture.md` says how the code is built and why; `docs/adr/NNNN-title.md` records each
  decision (superseded, never deleted); `docs/lessons.md` holds rules learned and open problems,
  and is pruned when they are resolved.
- Update the docs and this file in the same PR as the code they describe.
- Here also: `[real-fixture]` on a requirement marks a public support claim
  (`requirements_traceability_test.go` checks it); `docs/fixture-acquisition.md` holds fixture
  sources; `docs/research/` holds dated background; `docs/releases/` holds optional release notes.

## Increment lifecycle

1. **Start**: `script/stage start`. Anything red on main or in the last scheduled run, and any
   unanswered review comment on recent PRs, is fixed before new work. Read the open issues.
2. **Ready**: write the Definition of Ready in the PR body: the problem, requirement IDs or
   issue, acceptance criteria, what is out of scope.
3. **Test first**, then implement with the instrumentation flywheel.
4. **Verify in CI, once.** Locally run only the tests you wrote or touched (red, then green) and
   the seconds-long checks (format, lint). Never run the full suite or `script/verify` locally as
   a pre-push gate: push, open the PR and let CI run it; do the docs while it runs. Reproduce a CI
   failure locally with only the failing test.
5. **Docs** (requirements, architecture, ADRs, lessons, this file) in the same PR.
6. **Land**: PR, wait for `CI gate`, squash-merge, which releases (see Git, CI and PRs).
7. **Report**: after the merge, one PR comment with the Definition of Done checklist and the final
   increment report (below).

A plan that spans several increments lives in a GitHub tracking issue with a checklist, never in
a file. Never committed: per-PR report or readiness files, session state or resume files, ledgers
of merged PRs. That information belongs in the PR and its comments.

## Git, CI and PRs

- One branch per increment, cut from a fresh `origin/main`, named `feat/`, `fix/`, `docs/`,
  `chore/`, `refactor/` or `perf/` plus a short topic. Never reuse a branch after its PR merged;
  never name a branch for the tool that wrote it.
- Every change lands through a PR whose body fills `.github/pull_request_template.md`. CI checks
  the body, and that a PR titled `fix...` changes a test.
- `CI gate` is the one required check: a job that needs every other job. Wait for it
  (`script/stage pre-merge <PR>`), and fix every failure; never bypass it.
- Squash-merge as soon as `CI gate` is green, without asking, in every session with
  `gh api -X PUT repos/<owner>/<repo>/pulls/<N>/merge -f merge_method=squash -f sha=<head sha>`
  (`script/stage post-merge <PR>` does this). Never `gh pr merge`: it uses GraphQL, which cloud
  sessions can't reach. A PR need not be up to date with main: the push to main tests the merged
  tree again unless it is exactly the tree the PR tested (`script/ci-tested-tree`), and a
  release ships only a main commit whose `CI gate` passed. A red main is fixed before new work.
- CI never tests the same tree twice: slow jobs skip when `script/ci-tested-tree` finds the tree
  already passed (a description edit, a re-run, an up-to-date merge); the weekly run always runs
  everything.
- Merging to main releases; nobody tags or publishes by hand.
- The cloud sessions' GitHub proxy refuses tag pushes, branch deletion and GraphQL: use the REST
  API (`gh api`), and leave branch deletion to GitHub's delete-on-merge and the branch-cleanup
  workflow.
- Commit messages: an imperative subject saying what changed; the body says why.
- CI (`.github/workflows/ci.yml`): `tested` decides whether this tree already passed; `verify`
  (skipped on an already-tested tree) installs the pinned exiftool, restores the bootstrap
  fixtures (cached by `script/fixture_bootstrap.tsv`; a skipped run saves no cache, the next full
  run does) and runs `script/verify` with `VIDEOMETA_REQUIRE_LOCAL_FIXTURES=1`; `process` runs
  `script/process-check`, the `script/ci-tested-tree` self-test and, on PRs, `script/pr-check`;
  `CI gate` needs all three. A new push to a PR cancels its older run; main and scheduled runs
  always finish. It also runs weekly on main (Wednesday 05:37 UTC).
- Release (`.github/workflows/release.yml`, [ADR 0014](docs/adr/0014-release-every-green-main-commit.md)):
  when CI succeeds on a push to main, it tags that commit `v<series>.<next patch>` and publishes
  the GitHub Release, with `docs/releases/<tag>.md` as the body if that file exists at the commit
  and generated notes otherwise. It never re-runs verification and never releases an already
  tagged commit. `VERSION` holds the series (`0.3`); start a new series by editing it in a PR.
  Pre-1.0, an exported API, tag-name, namespace or support-policy change, or a new validated
  metadata family, starts a new minor series; everything else ships as the next patch.

## Privacy review

Before every commit, read your own staged diff (`git diff --cached`) and remove anything private
about the maintainer, their family or their computers: people's names, addresses, personal email
addresses and accounts, hostnames, home-directory paths, IP addresses, tenant, client or vault
IDs, real personal documents or photos. Use neutral stand-ins in tests and examples. There is no
list of private terms to check against: judge the diff.

## Definition of Done

An increment is done when every line holds; the final report marks each ✅ or ❌ with evidence:

- [ ] Start stage clean: main CI, the last scheduled run and recent review comments were green or
      fixed first.
- [ ] Tests first; the regression test's red output before the fix is quoted.
- [ ] The new and changed tests ran red, then green, locally; `CI gate` is green on the final
      commit.
- [ ] Traceability and doc checks (`script/process-check`, `script/pr-check`) are green.
- [ ] Docs and CLAUDE.md are updated in the same PR.
- [ ] Instrumentation reviewed on touched paths: what was added, what removed, or why it is
      adequate.
- [ ] Privacy review done on every commit's staged diff.
- [ ] Every review thread is answered or resolved.
- [ ] Merged; main CI green; the release it produced is linked.
- [ ] Clean up: only main and open PRs' branches remain on the remote; the working tree is clean.

### Final increment report

One PR comment after the merge, with these parts:

1. **Done / not done**: what the increment delivered, and anything left out.
2. **Definition of Ready**: as written, and whether it held.
3. **Requirements, ADRs and docs**: IDs added, changed or retired; ADRs; docs touched.
4. **Design decisions**: each with the alternatives considered and why they lost.
5. **Verification evidence**: commands, CI run links and durations, release link.
6. **Regression test**: name and red output before the fix (or "no bug fixed").
7. **Diagnosis**: for a bug, the root cause and how it was established.
8. **Instrumentation**: added, removed, and gaps still open.
9. **Performance**: before and after numbers, or "not touched".
10. **Privacy review**: done on every commit; anything removed.
11. **Smells**: what looked wrong but was out of scope.
12. **Follow-ups**: each filed as an issue, linked.
13. **Definition of Done**: the checklist above, each line ✅ or ❌ with evidence.
