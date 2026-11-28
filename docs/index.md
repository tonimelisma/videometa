# Docs

- [Requirements](requirements.md): what the package does today, each line with its tests;
  `[real-fixture]` marks a public support claim.
- [Architecture](architecture.md): how it is built — data flow, file layout, box parser and
  routing table, decoders, `streamReader`, errors, testing, release.
- [Decisions](adr/): one ADR per decision that shapes the code (0001-0014); each lists the old
  decision-registry IDs (D-01 ... D-31) it replaces.
- [Lessons](lessons.md): rules learned the hard way, and problems still open.
- [Fixture acquisition](fixture-acquisition.md): where each real fixture comes from, the gaps, and
  how to add one.
- [Research](research/): dated background — the demand notes and the project's scope history.
- [Release notes](releases/): optional per-release bodies, `docs/releases/<tag>.md`.

## Which doc governs which file

| When modifying... | Read first | Also consult |
|---|---|---|
| `videometa.go` | requirements, API | architecture §1 (Data Flow) |
| `videodecoder_mp4.go` | architecture §3 (Box Parser) | requirements: ISOBMFF, QuickTime, vendor |
| `metadecoder_quicktime*.go`, `metadecoder_sony_nrtm.go` | architecture §4 (Decoders) | requirements: QuickTime, vendor |
| `io.go` | architecture §5 (streamReader) | requirements: REQ-NF-01, REQ-API-03 |
| `errors.go`, `datetime.go`, `gps.go`, `text.go`, `value.go` | architecture §4, §6 | requirements: API, non-functional |
| `gen/`, `testdata/` | architecture §7 (Testing) | requirements: test corpus; fixture acquisition |
| `.github/workflows/`, `script/` | architecture §7-§8 | requirements: REQ-NF-10..13; ADR 0014 |
