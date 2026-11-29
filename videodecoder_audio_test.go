package videometa

import (
	"bytes"
	"encoding/binary"
	"testing"

	qt "github.com/frankban/quicktest"
)

// buildSoundTrackWithChannelLayout builds a moov with one sound track whose
// QuickTime V1 `sowt` sample entry carries a `chan` box with the given payload.
func buildSoundTrackWithChannelLayout(chanPayload []byte) []byte {
	var entry bytes.Buffer
	entry.Write(make([]byte, 6))                           // reserved
	_ = binary.Write(&entry, binary.BigEndian, uint16(1))  // data reference index
	_ = binary.Write(&entry, binary.BigEndian, uint16(1))  // sound description version 1
	entry.Write(make([]byte, 6))                           // revision + vendor
	_ = binary.Write(&entry, binary.BigEndian, uint16(2))  // channels
	_ = binary.Write(&entry, binary.BigEndian, uint16(16)) // sample size
	entry.Write(make([]byte, 4))                           // compression id + packet size
	_ = binary.Write(&entry, binary.BigEndian, uint32(48000<<16))
	entry.Write(make([]byte, 16)) // V1 packet fields
	entry.Write(buildBox("chan", chanPayload))

	var stsd bytes.Buffer
	stsd.Write([]byte{0, 0, 0, 0})
	_ = binary.Write(&stsd, binary.BigEndian, uint32(1))
	stsd.Write(buildBox("sowt", entry.Bytes()))

	stbl := buildBox("stbl", buildBox("stsd", stsd.Bytes()))
	mdia := buildBox("mdia", append(buildMetaHdlr("soun", ""), buildBox("minf", stbl)...))
	moov := buildBox("moov", append(buildMinimalMvhdPayload(1000, 5000), buildBox("trak", mdia)...))
	return append(buildFTYPBox(), moov...)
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
