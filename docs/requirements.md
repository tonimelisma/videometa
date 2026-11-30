# videometa Requirements

Module: `github.com/tonimelisma/videometa`

Current behavior only; future work lives in GitHub issues. Each requirement is one EARS sentence
with a stable `REQ-<AREA>-NN` ID (never reused or renumbered; REQ-API-08 is retired) and ends with
its status: `[verified]` when at least one test carries `// Validates: <ID>`, or `unverified:
<why>`. `script/process-check` enforces that.

A requirement that also carries `[real-fixture]` is a public support claim: at least one of its
validating tests reads a real media fixture, which `requirements_traceability_test.go` enforces.
Synthetic fixtures are regression coverage only and never back a support claim
([ADR 0012](adr/0012-real-fixtures-back-support-claims.md)).

The decisions behind these requirements are ADRs in [adr/](adr/); the old decision-registry IDs
(D-01 ... D-31) are kept as aliases in each ADR.

## Scope

- Read-only metadata extraction from MP4/MOV (ISOBMFF containers).
- Pure Go, no CGo, no external binaries at runtime.
- No writing, no transcoding, no generated thumbnails or preview extraction, no fragmented MP4.
- Explicit non-goal: embedded image metadata payloads such as EXIF/TIFF IFDs, XMP/RDF packets, and
  IPTC-IIM records, including container routes like `uuid`, `XMP_`, `meta/iloc`, and EXIF
  `ApplicationNotes` ([ADR 0013](adr/0013-embedded-image-metadata-is-a-non-goal.md)).

## API

- **REQ-API-01** The package shall expose `Decode(Options) (DecodeResult, error)` as its entry
  point. [real-fixture] [verified]
- **REQ-API-02** The package shall expose `DecodeAll(Options) (Metadata, error)` as a convenience
  wrapper that collects every tag and the video configuration. [real-fixture] [verified]
- **REQ-API-03** The package shall accept an `io.ReadSeeker` in `Options.R`, and where only an
  `io.Reader` is given, it shall decode by reading and discarding forward instead of seeking.
  [real-fixture] [verified]
- **REQ-API-04** Where `Options.VideoFormat` is omitted, the package shall detect MP4 or MOV from
  the `ftyp` brand. [real-fixture] [verified]
- **REQ-API-05** The package shall select tag sources with the `Source` bitmask
  `QUICKTIME | VENDOR | CONFIG | COMPOSITE`. [real-fixture] [verified]
- **REQ-API-06** When a tag is decoded, the package shall call `HandleTag` with
  `TagInfo{Source, Tag, Namespace, Value}`. [real-fixture] [verified]
- **REQ-API-07** The package shall honor `ShouldHandleTag`, `LimitNumTags` and `LimitTagSize` to
  control which tags are emitted and collected. [real-fixture] [verified]
- **REQ-API-09** If a supported metadata payload is malformed, then the package shall report it
  through the `Warnf` callback and continue decoding. [verified]
- **REQ-API-10** If a decode runs longer than `Options.Timeout`, then the package shall stop and
  return a timeout error. [real-fixture] [verified]
- **REQ-API-11** The package shall return from `Tags.GetDateTime()` the best available creation
  time with its original time zone preserved. [real-fixture] [verified]
- **REQ-API-12** The package shall return from `Tags.GetDateTimeUTC()` the same instant normalized
  to UTC. [real-fixture] [verified]
- **REQ-API-13** The package shall return from `Tags.GetLatLong()` the latitude and longitude in
  decimal degrees from supported video metadata. [real-fixture] [verified]
- **REQ-API-14** Where `CONFIG` is requested, the package shall fill `DecodeResult.VideoConfig`
  with width, height, duration, rotation and codec. [real-fixture] [verified]
- **REQ-API-15** When `HandleTag` returns `ErrStopWalking`, the package shall stop decoding and
  return without an error. [real-fixture] [verified]
- **REQ-API-16** The package shall preserve every collected tag by source, namespace, tag and
  decode order, with no lossy flattening in the public API. [real-fixture] [verified]
- **REQ-API-17** If a file has no supported metadata, then the package shall return an empty
  result and no error. [verified]
- **REQ-API-18** If the position of `moov` is unknown, then the package shall decode in a
  best-effort partial mode and return what it reached. [real-fixture] [verified]
- **REQ-API-19** The package shall return from `Tags.All()` an ordered `[]TagInfo`, and per-source
  access shall be namespace-aware through lossless `SourceTags` and `NamespaceTags` views.
  [real-fixture] [verified]
- **REQ-API-20** The package shall treat `CONFIG` as a request flag for `DecodeResult.VideoConfig`,
  never as a tag group. [real-fixture] [verified]
- **REQ-API-21** The package shall emit `COMPOSITE` tags only from `DecodeAll`; `Decode` shall
  never emit them. [real-fixture] [verified]
- **REQ-API-22** The package shall keep repeated tags within one namespace queryable in decode
  order through `SourceTags.FindInNamespace()` and `NamespaceTags.Find()`. [real-fixture]
  [verified]

## ISOBMFF navigation

- **REQ-BOX-01** The package shall parse standard box headers (4-byte size and 4-byte fourcc).
  [real-fixture] [verified]
- **REQ-BOX-02** When a box declares `size=1`, the package shall read its 64-bit extended size.
  [verified]
- **REQ-BOX-03** When a box declares `size=0`, the package shall treat it as extending to the end
  of the file. [verified]
- **REQ-BOX-04** The package shall parse FullBox headers for the supported containers (`meta`,
  `mvhd`, `tkhd` and the like). [real-fixture] [verified]
- **REQ-BOX-05** When `moov` follows `mdat`, the package shall reach it by seeking, or by reading
  and discarding past `mdat`. [real-fixture] [verified]
- **REQ-BOX-06** The package shall validate the `ftyp` brand for MP4/MOV compatibility.
  [real-fixture] [verified]
- **REQ-BOX-07** The package shall skip unknown boxes silently and warn only for malformed
  supported metadata payloads. [verified]
- **REQ-BOX-08** If a `moof` box is found, then the package shall return a fragmented-MP4 error.
  [verified]

## QuickTime and container metadata

- **REQ-QT-01** The package shall decode `moov/udta/meta/ilst` iTunes-style atoms. [real-fixture]
  [verified]
- **REQ-QT-02** The package shall decode freeform `----` atoms (`mean`/`name`/`data`).
  [real-fixture] [verified]
- **REQ-QT-03** The package shall decode the validated `mdta`, freeform and container-native tag
  mappings with exactly the names exiftool gives them. [real-fixture] [verified]
- **REQ-QT-04** The package shall parse `mvhd` timestamps and duration, and the other validated
  structural QuickTime tags, exactly as exiftool emits them. [real-fixture] [verified]
- **REQ-QT-05** The package shall parse `tkhd` dimensions and the rotation matrix. [real-fixture]
  [verified]
- **REQ-QT-06** The package shall parse ISO 6709 GPS coordinates into decimal degrees.
  [real-fixture] [verified]
- **REQ-QT-07** The package shall match exiftool's tag names and value formatting exactly.
  [real-fixture] [verified]
- **REQ-QT-08** The package shall preserve the time zone of a QuickTime `CreationDate`.
  [real-fixture] [verified]

## Vendor container metadata

- **REQ-VENDOR-01** The package shall decode the validated vendor container metadata families:
  Pentax `moov/udta/TAGS`, Sony UUID-PROF, Sony UUID-USMT/MTDT, Sony NRTM, GoPro
  `udta`/GPMF, and the Canon `moov/udta` strings `CNCV`, `CNMN` and `CNFV`. [real-fixture]
  [verified]
- **REQ-VENDOR-02** The package shall emit vendor tags with `Source=VENDOR` and namespaces of the
  form `VendorName/route`. [real-fixture] [verified]
- **REQ-VENDOR-03** The package shall keep repeated vendor tags lossless and queryable in decode
  order. [verified]
- **REQ-VENDOR-04** For the validated vendor real fixtures, the package shall match exiftool
  exactly for emitted tag names, values and repeated-tag occurrence order. [real-fixture]
  [verified]

## Video configuration

- **REQ-CFG-01** Where `CONFIG` is requested, the package shall report width and height from the
  validated visual track metadata. [real-fixture] [verified]
- **REQ-CFG-02** Where `CONFIG` is requested, the package shall report the duration from `mvhd`,
  adjusted by its timescale. [real-fixture] [verified]
- **REQ-CFG-03** Where `CONFIG` is requested, the package shall report the rotation from the
  `tkhd` transformation matrix. [real-fixture] [verified]
- **REQ-CFG-04** Where `CONFIG` is requested, the package shall report the codec fourcc and the
  validated sample-description parameters from `stsd`. [real-fixture] [verified]

## Non-functional

- **REQ-NF-01** The package shall stream: it shall never load an entire file, or an entire box,
  into memory. [verified]
- **REQ-NF-02** The package shall decode a typical smartphone MP4 in under 500 µs.
  [real-fixture] [verified]
- **REQ-NF-03** The test suite shall include benchmarks for the streaming-sensitive paths.
  [verified]
- **REQ-NF-04** The real-file golden validation shall compare against both grouped
  `exiftool -n -json -g` output and duplicate-preserving ordered `exiftool -a -n -G0 -S` output.
  [real-fixture] [verified]
- **REQ-NF-05** The test suite shall include a fuzz target for every supported decoder path.
  [verified]
- **REQ-NF-06** If the input is malformed, then the package shall not panic and shall return an
  `InvalidFormatError`. [verified]
- **REQ-NF-07** The module shall build with Go 1.25 or later.
  unverified: stated by the `go` directive in `go.mod`, which the Go toolchain enforces; CI builds
  with that version.
- **REQ-NF-08** The module shall have zero runtime dependencies.
  unverified: `go.mod` requires only test libraries; reviewed in each PR that changes `go.mod`.
- **REQ-NF-09** The package shall be distributed under the MIT license, with the bep/imagemeta
  notice for the adapted parts.
  unverified: a legal property of `LICENSE`, not testable behavior.
- **REQ-NF-10** When a pull request is opened or updated, or main changes, CI shall run
  formatting, lint, a CGO-free build, the race-enabled tests with coverage, the exiftool-backed
  golden regeneration diff, and the traceability checks, unless that exact tree already passed
  `CI gate` in an earlier run (a scheduled or manual run always runs them), and `CI gate` shall
  pass only when all of them passed or were skipped that way.
  unverified: the workflow is the behavior itself (`.github/workflows/ci.yml`); every PR exercises
  it, and the gate was seen red when a job failed.
- **REQ-NF-11** CI shall restore the bootstrap-downloadable validated fixtures and, with
  `VIDEOMETA_REQUIRE_LOCAL_FIXTURES=1`, fail when one of them is missing.
  unverified: the hard-fail switch lives in `testhelpers_test.go` and `script/check-local-fixtures.sh`
  and is exercised only by CI's restored corpus; no test removes a fixture to see it fail.
- **REQ-NF-12** When CI passes on a push to main, the release workflow shall tag that commit with
  the next patch version of the series in `VERSION` and publish a GitHub Release, and it shall
  never release a commit that already carries a release tag.
  unverified: runs only on GitHub after a merge; each release run is checked in the increment's
  final report ([ADR 0014](adr/0014-release-every-green-main-commit.md)).
- **REQ-NF-13** The main branch shall accept changes only through squash-merged pull requests whose
  `CI gate` check passed, with no force-push, deletion or bypass.
  unverified: a GitHub ruleset on the repository, not code; checked with
  `gh api repos/tonimelisma/videometa/rulesets`.

## Test corpus

- **REQ-TEST-01** The validated corpus shall include an iPhone H.264 MP4 with GPS, the committed
  `testdata/with_gps.mp4`. [real-fixture] [verified]
- **REQ-TEST-02** The validated corpus shall include an iPhone HEVC MOV, the committed
  `testdata/IMG_5179.MOV`. [real-fixture] [verified]
- **REQ-TEST-03** The corpus shall include a minimal MP4, the committed synthetic
  `testdata/minimal.mp4`. [real-fixture] [verified]
- **REQ-TEST-04** The tests shall include crafted malformed byte sequences as regression inputs.
  [verified]
- **REQ-TEST-05** The corpus shall include a non-fast-start MP4 (`moov` at the end), the committed
  synthetic `testdata/nonfaststart.mp4`. [real-fixture] [verified]
- **REQ-TEST-06** The validated corpus shall include an Android MP4, the committed
  `testdata/google.mp4`. [real-fixture] [verified]
- **REQ-TEST-07** The validated corpus shall include GoPro clips, the committed
  `testdata/gopro_hero8.mp4` (HERO8 Black) and `testdata/gopro_max_heromode.mp4` (MAX).
  [real-fixture] [verified]
- **REQ-TEST-08** The validated corpus shall include a DJI drone MOV, the bootstrap-downloadable
  `testdata/dji_inspire3_car_4k120_rec709.mov`. [real-fixture] [verified]
- **REQ-TEST-09** The validated corpus shall include professional-camera clips: the committed
  `testdata/sony_a6700.mp4` and the bootstrap-downloadable
  `testdata/dji_ronin4d_4k_prores4444_25fps.mov`. [real-fixture] [verified]
- **REQ-TEST-10** The tests shall cover 64-bit box sizes with crafted inputs: inline bytes and the
  committed synthetic `testdata/box64_extended_size.mp4`, whose `moov` and `mdat` use `size=1`.
  [verified]
- **REQ-TEST-11** The validated corpus shall include a Canon camera MOV, the
  bootstrap-downloadable `testdata/canon_eos_550d.mov` (EOS 550D). [real-fixture] [verified]
- **REQ-TEST-12** The validated corpus shall include a Panasonic LUMIX camera MOV, the
  bootstrap-downloadable `testdata/panasonic_s5m2x.mov` (DC-S5M2X). [real-fixture] [verified]
