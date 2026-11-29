package videometa

import (
	"bytes"
	"os"
	"testing"
)

// Validates: REQ-NF-05
func FuzzDecodeMP4(f *testing.F) {
	// Seed corpus from test files.
	seeds := []string{
		"testdata/minimal.mp4",
		"testdata/nonfaststart.mp4",
		"testdata/with_audio.mp4",
		"testdata/with_gps.mp4",
		"testdata/exiftool_quicktime.mov",
		committedSonyFixture,
		committedAppleFixture,
	}
	for _, path := range seeds {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		f.Add(data)
	}
	for _, seed := range syntheticFuzzSeeds() {
		f.Add(seed)
	}
	f.Add([]byte{0, 0, 0, 20, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'})
	f.Add([]byte{0, 0, 0, 8, 'f', 't'})

	f.Fuzz(func(t *testing.T, data []byte) {
		r := bytes.NewReader(data)
		_, err := Decode(Options{
			R:       r,
			Sources: QUICKTIME | VENDOR | CONFIG,
			HandleTag: func(ti TagInfo) error {
				return nil
			},
		})
		if err != nil && !IsInvalidFormat(err) {
			t.Errorf("expected InvalidFormatError, got: %T: %v", err, err)
		}
	})
}

// Validates: REQ-NF-05
func FuzzDecodeAllMP4(f *testing.F) {
	seeds := []string{
		"testdata/minimal.mp4",
		"testdata/nonfaststart.mp4",
		"testdata/with_audio.mp4",
		"testdata/with_gps.mp4",
		"testdata/exiftool_quicktime.mov",
		committedSonyFixture,
		committedAppleFixture,
	}
	for _, path := range seeds {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		f.Add(data)
	}
	for _, seed := range syntheticFuzzSeeds() {
		f.Add(seed)
	}
	f.Add([]byte{0, 0, 0, 20, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm'})
	f.Add([]byte{0, 0, 0, 8, 'f', 't'})

	f.Fuzz(func(t *testing.T, data []byte) {
		r := bytes.NewReader(data)
		_, err := DecodeAll(Options{
			R:       r,
			Sources: QUICKTIME | VENDOR | CONFIG,
		})
		if err != nil && !IsInvalidFormat(err) {
			t.Errorf("expected InvalidFormatError, got: %T: %v", err, err)
		}
	})
}

// syntheticFuzzSeeds covers decoder paths that no committed fixture reaches:
// Canon user data strings with a zero terminator, an audio channel layout, and
// a QuickTime V2 sound description.
func syntheticFuzzSeeds() [][]byte {
	udta := buildBox("udta", append(buildBox("CNMN", []byte("Canon EOS 550D\x00\x00")), 0, 0, 0, 0))
	canon := append(buildFTYPBox(), buildBox("moov", append(buildMinimalMvhdPayload(1000, 5000), udta...))...)
	stereo := buildSoundTrackWithChannelLayout(stereoChannelLayout)
	v2 := buildMovie(buildSoundTrack(2, buildBox("chan", stereoChannelLayout)), buildSoundTrack(0))
	return [][]byte{canon, stereo, v2}
}
