package videometa

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	qt "github.com/frankban/quicktest"
)

// buildSoundTrack builds a sound `trak` whose `sowt` sample entry uses the
// given QuickTime sound description version and carries the given child boxes.
func buildSoundTrack(version uint16, children ...[]byte) []byte {
	var entry bytes.Buffer
	entry.Write(make([]byte, 6))                           // reserved
	_ = binary.Write(&entry, binary.BigEndian, uint16(1))  // data reference index
	_ = binary.Write(&entry, binary.BigEndian, version)    // sound description version
	entry.Write(make([]byte, 6))                           // revision + vendor
	_ = binary.Write(&entry, binary.BigEndian, uint16(2))  // channels (V2: always 3)
	_ = binary.Write(&entry, binary.BigEndian, uint16(16)) // sample size
	entry.Write(make([]byte, 4))                           // compression id + packet size
	_ = binary.Write(&entry, binary.BigEndian, uint32(48000<<16))
	switch version {
	case 1:
		entry.Write(make([]byte, 16)) // samples/bytes per packet, frame and sample
	case 2:
		// sizeOfStructOnly, float64 sample rate, channels, 0x7F000000, bits per
		// channel, format flags, bytes per packet, frames per packet.
		_ = binary.Write(&entry, binary.BigEndian, uint32(72))
		_ = binary.Write(&entry, binary.BigEndian, math.Float64bits(48000))
		for _, field := range []uint32{4, 0x7F000000, 24, 0x0c, 12, 1} {
			_ = binary.Write(&entry, binary.BigEndian, field)
		}
	}
	for _, child := range children {
		entry.Write(child)
	}

	var stsd bytes.Buffer
	stsd.Write([]byte{0, 0, 0, 0})
	_ = binary.Write(&stsd, binary.BigEndian, uint32(1))
	stsd.Write(buildBox("sowt", entry.Bytes()))

	stbl := buildBox("stbl", buildBox("stsd", stsd.Bytes()))
	mdia := buildBox("mdia", append(buildMetaHdlr("soun", ""), buildBox("minf", stbl)...))
	return buildBox("trak", mdia)
}

// buildMovie wraps tracks in an ftyp + moov file.
func buildMovie(tracks ...[]byte) []byte {
	moov := buildMinimalMvhdPayload(1000, 5000)
	for _, track := range tracks {
		moov = append(moov, track...)
	}
	return append(buildFTYPBox(), buildBox("moov", moov)...)
}

// buildSoundTrackWithChannelLayout builds a movie with one sound track whose
// QuickTime V1 `sowt` sample entry carries a `chan` box with the given payload.
func buildSoundTrackWithChannelLayout(chanPayload []byte) []byte {
	return buildMovie(buildSoundTrack(1, buildBox("chan", chanPayload)))
}

// Validates: REQ-QT-04, REQ-QT-07
func TestAudioChannelLayout(t *testing.T) {
	c := qt.New(t)
	const namespace = "moov/trak[1]/mdia/minf/stbl/stsd/audio/chan"

	tests := []struct {
		name    string
		payload []byte
		want    []TagInfo
	}{
		{
			name:    "layout tag carries the channel count",
			payload: []byte{0, 0, 0, 0, 0x00, 0x65, 0x00, 0x02, 0, 0, 0, 0, 0, 0, 0, 0},
			want: []TagInfo{
				{Source: QUICKTIME, Tag: "LayoutFlags", Namespace: namespace, Value: 101},
				{Source: QUICKTIME, Tag: "AudioChannels", Namespace: namespace, Value: 2},
			},
		},
		{
			name:    "channel descriptions layout has no channel count",
			payload: []byte{0, 0, 0, 0, 0x00, 0x00, 0x00, 0x00, 0, 0, 0, 0, 0, 0, 0, 0},
			want: []TagInfo{
				{Source: QUICKTIME, Tag: "LayoutFlags", Namespace: namespace, Value: 0},
			},
		},
		{
			name:    "truncated payload emits nothing",
			payload: []byte{0, 0, 0, 0, 0x00},
		},
	}
	for _, test := range tests {
		c.Run(test.name, func(c *qt.C) {
			metadata, err := DecodeAll(Options{R: readerSeekerFromBytes(buildSoundTrackWithChannelLayout(test.payload)), Sources: QUICKTIME})
			c.Assert(err, qt.IsNil)
			var got []TagInfo
			for _, tag := range metadata.Tags.QuickTime().All() {
				if tag.Namespace == namespace {
					got = append(got, tag)
				}
			}
			c.Assert(got, qt.DeepEquals, test.want)
		})
	}
}

var stereoChannelLayout = []byte{0, 0, 0, 0, 0x00, 0x65, 0x00, 0x02, 0, 0, 0, 0, 0, 0, 0, 0}

// Validates: REQ-QT-04, REQ-CFG-04
func TestAudioSampleEntryV2(t *testing.T) {
	c := qt.New(t)

	// A V2 sound description has 36 more bytes than V1; read as V1 they were
	// parsed as child boxes. The second track proves decoding goes on after it.
	data := buildMovie(buildSoundTrack(2, buildBox("chan", stereoChannelLayout)), buildSoundTrack(0))

	metadata, err := DecodeAll(Options{R: readerSeekerFromBytes(data), Sources: QUICKTIME})
	c.Assert(err, qt.IsNil)
	layout := metadata.Tags.QuickTime().FindInNamespace("moov/trak[1]/mdia/minf/stbl/stsd/audio/chan", "LayoutFlags")
	c.Assert(layout, qt.HasLen, 1)
	c.Assert(layout[0].Value, qt.Equals, 101)
	c.Assert(metadata.Tags.QuickTime().FindInNamespace("moov/trak[2]/mdia/minf/stbl/stsd", "AudioFormat"), qt.HasLen, 1)
}

// Validates: REQ-BOX-07, REQ-NF-06
func TestAudioSampleEntryChildOverrunWarns(t *testing.T) {
	c := qt.New(t)

	// A child box claiming more bytes than its sample entry holds must not
	// send the decoder past the rest of the file without a word.
	overrun := []byte{0, 0, 0x10, 0, 'z', 'z', 'z', 'z'}
	data := buildMovie(buildSoundTrack(0, overrun), buildSoundTrack(0))

	var warnings []string
	metadata, err := DecodeAll(Options{
		R:       readerSeekerFromBytes(data),
		Sources: QUICKTIME,
		Warnf:   func(format string, args ...any) { warnings = append(warnings, fmt.Sprintf(format, args...)) },
	})
	c.Assert(err, qt.IsNil)
	c.Assert(warnings, qt.DeepEquals, []string{"skip rest of audio sample entry: zzzz box size 4096 overruns the entry by 4088 bytes"})
	c.Assert(metadata.Tags.QuickTime().FindInNamespace("moov/trak[2]/mdia/minf/stbl/stsd", "AudioFormat"), qt.HasLen, 1)
}

// Validates: REQ-QT-04, REQ-QT-07
func TestTimecodeEmptyFontName(t *testing.T) {
	c := qt.New(t)

	// tcmi: version/flags, font, face, size, reserved, text and background
	// colors, then a Pascal font name; Panasonic writes a zero-length one,
	// which exiftool reports as an empty FontName.
	tcmi := make([]byte, 25)
	tcmi[9] = 12 // text size
	minf := buildBox("minf", buildBox("gmhd", buildBox("tmcd", buildBox("tcmi", tcmi))))
	data := buildMovie(buildBox("trak", buildBox("mdia", append(buildMetaHdlr("tmcd", ""), minf...))))

	metadata, err := DecodeAll(Options{R: readerSeekerFromBytes(data), Sources: QUICKTIME})
	c.Assert(err, qt.IsNil)
	fontNames := metadata.Tags.QuickTime().FindInNamespace("moov/trak[1]/mdia/minf/gmhd/tmcd/tcmi", "FontName")
	c.Assert(fontNames, qt.HasLen, 1)
	c.Assert(fontNames[0].Value, qt.Equals, "")
	sizes := metadata.Tags.QuickTime().FindInNamespace("moov/trak[1]/mdia/minf/gmhd/tmcd/tcmi", "TextSize")
	c.Assert(sizes, qt.HasLen, 1)
	c.Assert(sizes[0].Value, qt.Equals, 12)
}
