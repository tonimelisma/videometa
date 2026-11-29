# Fixture Acquisition

This document tracks the local real-video fixtures already in use plus the remaining fixture gaps and how to obtain them.

The rules are:

- Real validation fixtures must be original `.mp4` or `.mov` files.
- Committed validated fixtures stay in git when they are publishable and repo-sized.
- Bootstrap-downloadable validated fixtures stay in `testdata/` and are gitignored.
- Synthetic or generated media can exist for parser regression tests, but they do not count as validation evidence.
- Do not transcode, rewrap, or export through photo/video apps before copying the file into `testdata/`.
- Because embedded image metadata is an explicit non-goal, we do **not** track fixtures whose only purpose is EXIF/XMP/IPTC-in-video validation.

## Quick Start

Run the bootstrap script to download every fixture that currently has a verified official direct-download URL:

```bash
./script/bootstrap-fixtures.sh
```

The script is intentionally full-service, but it downloads smaller fixtures first so commonly used validation assets come back quickly instead of blocking on multi-hundred-megabyte DJI samples.

Today that means:

- `testdata/canon_eos_550d.mov`
- `testdata/dji_inspire3_car_4k120_rec709.mov`
- `testdata/dji_ronin4d_4k_prores4444_25fps.mov`

If you need the full validated corpus in a checkout, use:

```bash
./script/check-local-fixtures.sh
```

That script verifies the committed validated fixtures, bootstraps the downloadable fixtures, and hard-fails if the required release corpus is still incomplete.

## Acquired Local Fixtures

| Local filename | Why it matters | Acquisition mode | Current source |
|---|---|---|---|
| `testdata/IMG_5179.MOV` | Apple / iPhone MOV fixture | Committed in repo | iPhone 15 Pro original recording |
| `testdata/google.mp4` | Android phone clip with real smartphone metadata and GPS behavior | Committed in repo | Pixel 9 Pro original recording |
| `testdata/gopro_hero8.mp4` | GoPro HERO8 Black clip with real GoPro `udta`/GPMF metadata | Committed in repo | [gopro/gpmf-parser `samples/hero8.mp4`](https://github.com/gopro/gpmf-parser/blob/40a3826be167b7683a1500d68ef8faad560e7148/samples/hero8.mp4), MIT (see [GoPro samples](#gopro-samples)) |
| `testdata/gopro_max_heromode.mp4` | GoPro MAX (HERO mode) clip with repeated GPMF device entries and GPS | Committed in repo | [gopro/gpmf-parser `samples/max-heromode.mp4`](https://github.com/gopro/gpmf-parser/blob/40a3826be167b7683a1500d68ef8faad560e7148/samples/max-heromode.mp4), MIT (see [GoPro samples](#gopro-samples)) |
| `testdata/canon_eos_550d.mov` | Canon EOS camera MOV with Canon `moov/udta` strings and a QuickTime V1 sound entry with `chan` | Scriptable now, downloaded locally | [Internet Archive mirror of Flickr video 5561286486](https://archive.org/details/Flickr-5561286486), CC BY 2.0 (see [Canon EOS 550D](#canon-eos-550d)) |
| `testdata/dji_inspire3_car_4k120_rec709.mov` | DJI drone fixture | Scriptable now, downloaded locally | [DJI Inspire 3 Samples](https://www.dji.com/inspire-3/samples) |
| `testdata/dji_ronin4d_4k_prores4444_25fps.mov` | Professional camera fixture beyond the existing Sony A6700 sample | Scriptable now, downloaded locally | [DJI Ronin 4D Samples](https://www.dji.com/ronin-4d/samples) |
| `testdata/sony_a6700.mp4` | Sony professional-camera fixture | Committed in repo | Sony A6700 original recording |
| `testdata/box64_extended_size.mp4` | Synthetic parser fixture for `size=1` 64-bit box sizes (regression coverage, not a support claim) | Committed in repo | Crafted from `testdata/minimal.mp4`, see [Crafted fixtures](#crafted-fixtures) |

## Remaining Fixture Gaps

Tracked in [#41](https://github.com/tonimelisma/videometa/issues/41) (Panasonic) and
[#43](https://github.com/tonimelisma/videometa/issues/43). A Canon Cinema EOS clip (C70, R5 C) would
still add coverage beyond the EOS 550D, but no freely licensed original was found.

| Local filename | Why we need it | Acquisition mode | Current source |
|---|---|---|---|
| `testdata/panasonic_pro_camera.mov` | Panasonic/LUMIX professional camera fixture | Manual only | [LUMIX Cinema](https://shop.panasonic.com/pages/lumix-cinema), [GH5 Video Gallery](https://www.panasonic.com/global/consumer/lumix-index/gh/gh5_video.html), [GH5S Video Gallery](https://www.panasonic.com/global/consumer/lumix-index/gh/gh5s_video.html) |

## Committed Third-Party Fixtures

### GoPro samples

- Local paths: `testdata/gopro_hero8.mp4` (4,402,730 bytes, SHA-256
  `0e068f543ebf59bccb4228e7b5950a4f681753d2bbbf1c838ae60336bc75c1bd`) and
  `testdata/gopro_max_heromode.mp4` (3,680,760 bytes, SHA-256
  `8e8fa98887f86119be1b886762b1080a92afb6cc146db719a238bdcba908277b`).
- Source: GoPro's own [gpmf-parser](https://github.com/gopro/gpmf-parser) repository, `samples/` at
  commit `40a3826be167b7683a1500d68ef8faad560e7148`, copied byte for byte.
- License: that repository is dual-licensed Apache-2.0 or MIT; the files are redistributed under
  MIT, whose notice is in `testdata/gopro_LICENSE.txt`.
- They are committed rather than downloaded because they are small and redistributable, so CI
  never depends on a third-party link again (the earlier HERO12 share-page fixture lost its source).

## Scriptable Fixtures

### Canon EOS 550D

- Local path: `testdata/canon_eos_550d.mov` (72,944,852 bytes, SHA-256
  `b252254fee8e027fce854f6aed16169baea071221d9bf208855a93e1b1e53599`)
- Work: "MVI_0963" by Flickr user [25797459@N06](https://www.flickr.com/photos/25797459@N06/),
  [original on Flickr](https://www.flickr.com/photos/25797459@N06/5561286486), licensed
  [CC BY 2.0](https://creativecommons.org/licenses/by/2.0/). Unmodified original camera file.
- Download: the Internet Archive's copy of the Flickr original,
  [archive.org/details/Flickr-5561286486](https://archive.org/details/Flickr-5561286486); direct
  asset URL in `script/fixture_bootstrap.tsv`.
- It is an EOS 550D (Rebel T2i) MOV: `ftyp`, `mdat`, then `moov`, with `CNCV`, `CNMN`, `CNFV` and
  `CNDB` in `moov/udta` and the QuickTime user-data zero terminator.

### DJI Inspire 3

- Local path: `testdata/dji_inspire3_car_4k120_rec709.mov`
- Official page: [DJI Inspire 3 Samples](https://www.dji.com/inspire-3/samples)
- Verified direct asset URL: embedded in `script/fixture_bootstrap.tsv`

### DJI Ronin 4D

- Local path: `testdata/dji_ronin4d_4k_prores4444_25fps.mov`
- Official page: [DJI Ronin 4D Samples](https://www.dji.com/ronin-4d/samples)
- Verified direct asset URL: embedded in `script/fixture_bootstrap.tsv`

## Crafted Fixtures

### 64-bit box sizes

- Local path: `testdata/box64_extended_size.mp4`
- Recipe: copy `testdata/minimal.mp4`, rewrite the `moov` and `mdat` box headers in the extended
  form (32-bit size `1`, the fourcc, then a 64-bit size 8 bytes larger than the original box), and
  add 16 to each `stco` chunk offset because the media data moved by two 8-byte header extensions.
  Nothing else changes; `exiftool -validate` reports `OK` and the clip still decodes.
- It is synthetic, so it is regression coverage only (ADR 0012); a real clip over 4 GB is not
  needed for the parser path.

## Manual-Only Fixtures

### Panasonic / LUMIX professional camera clip

Target path: `testdata/panasonic_pro_camera.mov`

Recommended acquisition:

1. Start from an original LUMIX `.mov` or `.mp4` camera file.
2. Prefer a short clip copied directly from the camera card.
3. Save it as `testdata/panasonic_pro_camera.mov`.

## After Downloading or Copying a Fixture

1. Place the original file at the exact target path in `testdata/`.
2. If the fixture is intended to be committed, add it to git. If it is intended to remain bootstrap-only, confirm it stays gitignored with `git status --short`.
3. Inspect the file with:

   ```bash
   exiftool -n -json -g testdata/<fixture-name>
   ```

4. If the fixture should participate in the validated corpus, refresh the local grouped and ordered goldens with:

   ```bash
   go generate ./gen
   ```

5. Add or update the corresponding golden test. Use conditional skips only for bootstrap-downloadable fixtures.

For CI, also make sure the fixture participates in `script/check-local-fixtures.sh` so verification restores or enforces it instead of skipping it.

## Extending the Bootstrap Script

When you find a new official direct-download URL:

1. Add a row to `script/fixture_bootstrap.tsv`.
2. Add the local target path to `.gitignore`.
3. Keep the target filename stable and descriptive.
4. Prefer original camera files, not re-encodes or social exports.

The script intentionally needs no arguments. It downloads every verified fixture in the manifest.
