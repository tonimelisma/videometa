package videometa

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	qt "github.com/frankban/quicktest"
)

// Validates: REQ-QT-01
func TestDecodeUTF16BE(t *testing.T) {
	c := qt.New(t)

	tests := []struct {
		name   string
		input  []byte
		expect string
	}{
		{"ascii", []byte{0x00, 'H', 0x00, 'i'}, "Hi"},
		{"with null terminator", []byte{0x00, 'A', 0x00, 0x00, 0x00, 'B'}, "A"},
		{"empty", []byte{}, ""},
		{"odd length truncated", []byte{0x00, 'X', 0x00}, "X"},
		{"unicode", []byte{0x00, 0xE9}, "\u00e9"}, // é
	}

	for _, tt := range tests {
		c.Run(tt.name, func(c *qt.C) {
			c.Assert(decodeUTF16BE(tt.input), qt.Equals, tt.expect)
		})
	}
}

// Validates: REQ-QT-01
func TestDecodeLocale(t *testing.T) {
	c := qt.New(t)

	tests := []struct {
		name   string
		locale uint32
		expect string
	}{
		{"zero", 0x00000000, ""},
		{"eng-US", 0x555315c7, "eng-US"},
		{"fra-FR", 0x46521a41, "fra-FR"},
		{"lang only no country", 0x000015c7, "eng"},
		{"undetermined", 0x00000000, ""},
	}

	for _, tt := range tests {
		c.Run(tt.name, func(c *qt.C) {
			c.Assert(decodeLocale(tt.locale), qt.Equals, tt.expect)
		})
	}
}

// Validates: REQ-QT-02, REQ-QT-03
func TestFreeformToTagName(t *testing.T) {
	c := qt.New(t)

	// Known mapping.
	c.Assert(freeformToTagName("com.apple.quicktime", "make"), qt.Equals, "Make")
	c.Assert(freeformToTagName("com.apple.quicktime", "camera.lens_model"), qt.Equals, "LensModel")

	// Unknown key.
	c.Assert(freeformToTagName("com.apple.quicktime", "unknown.key"), qt.Equals, "")

	// Wrong vendor.
	c.Assert(freeformToTagName("com.google.android", "make"), qt.Equals, "")
}

// Validates: REQ-QT-03
func TestMDTAKeyToTagName(t *testing.T) {
	c := qt.New(t)

	c.Assert(mdtaKeyToTagName("com.apple.quicktime.location.ISO6709"), qt.Equals, "GPSCoordinates")
	c.Assert(mdtaKeyToTagName("com.android.manufacturer"), qt.Equals, "AndroidMake")
	c.Assert(mdtaKeyToTagName("com.android.model"), qt.Equals, "AndroidModel")
	c.Assert(mdtaKeyToTagName("com.android.capture.fps"), qt.Equals, "AndroidCaptureFPS")
	c.Assert(mdtaKeyToTagName("SpecialTypeID"), qt.Equals, "SpecialTypeID")
	c.Assert(mdtaKeyToTagName("com.apple.quicktime.unknown.key"), qt.Equals, "")

	// Other unknown keys get exiftool's generated Keys tag names.
	c.Assert(mdtaKeyToTagName("com.panasonic.Semi-Pro.metadata.xml"), qt.Equals, "PanasonicSemi-ProMetadataXml")
	c.Assert(mdtaKeyToTagName("com.android.version"), qt.Equals, "AndroidVersion")
	c.Assert(mdtaKeyToTagName("vendor.some_key"), qt.Equals, "VendorSomeKey")
	c.Assert(mdtaKeyToTagName("abcd/efgh"), qt.Equals, "Abcdefgh")
	c.Assert(mdtaKeyToTagName("x"), qt.Equals, "Tag_X")
	c.Assert(mdtaKeyToTagName("x/y"), qt.Equals, "")
	c.Assert(mdtaKeyToTagName("a_b"), qt.Equals, "A_B")
	c.Assert(mdtaKeyToTagName("A.b c"), qt.Equals, "ABC")
}

// Validates: REQ-QT-07
func TestCleanQTStringKeepsLineBreaks(t *testing.T) {
	c := qt.New(t)
	// exiftool keeps the line structure of multi-line UTF-8 values such as
	// Panasonic's clip XML; only NULs and other control characters go.
	c.Assert(cleanQTString("<a>\n  <b>\r\n\t</b>\x00\x01</a>  "), qt.Equals, "<a>\n  <b>\r\n\t</b></a>  ")
}

type mdtaTestItem struct {
	key      string
	dataType uint32
	payload  []byte
}

// buildMdtaMovie builds a movie whose moov/meta holds the given keys and
// their single-value ilst entries.
func buildMdtaMovie(items ...mdtaTestItem) []byte {
	var keys, ilst bytes.Buffer
	keys.Write([]byte{0, 0, 0, 0})
	_ = binary.Write(&keys, binary.BigEndian, uint32(len(items)))
	for i, item := range items {
		_ = binary.Write(&keys, binary.BigEndian, uint32(8+len(item.key)))
		keys.WriteString("mdta")
		keys.WriteString(item.key)

		var data bytes.Buffer
		_ = binary.Write(&data, binary.BigEndian, item.dataType)
		data.Write([]byte{0, 0, 0, 0}) // locale
		data.Write(item.payload)
		entry := buildBox("data", data.Bytes())
		_ = binary.Write(&ilst, binary.BigEndian, uint32(8+len(entry)))
		_ = binary.Write(&ilst, binary.BigEndian, uint32(i+1))
		ilst.Write(entry)
	}
	meta := buildMetaBox(buildMetaHdlr("mdta", ""), buildBox("keys", keys.Bytes()), buildBox("ilst", ilst.Bytes()))
	return append(buildFTYPBox(), buildBox("moov", append(buildMinimalMvhdPayload(1000, 5000), meta...))...)
}

// Validates: REQ-QT-03, REQ-QT-07
func TestQuickTimeWellKnownNumericTypes(t *testing.T) {
	c := qt.New(t)

	// exiftool's QuickTimeFormat: 21 and 22 are signed and unsigned big-endian
	// integers of 1, 2, 4 or 8 bytes, 23 is float32 and 24 is float64.
	float32Bytes := binary.BigEndian.AppendUint32(nil, math.Float32bits(5))
	float64Bytes := binary.BigEndian.AppendUint64(nil, math.Float64bits(1.5))
	data := buildMdtaMovie(
		mdtaTestItem{key: "test.signed8", dataType: 21, payload: []byte{0xff}},
		mdtaTestItem{key: "test.signed16", dataType: 21, payload: []byte{0xff, 0xfe}},
		mdtaTestItem{key: "test.unsigned16", dataType: 22, payload: []byte{0x01, 0x02}},
		mdtaTestItem{key: "test.float32", dataType: 23, payload: float32Bytes},
		mdtaTestItem{key: "test.float64", dataType: 24, payload: float64Bytes},
	)

	metadata, err := DecodeAll(Options{R: readerSeekerFromBytes(data), Sources: QUICKTIME})
	c.Assert(err, qt.IsNil)
	got := make(map[string]any)
	for _, tag := range metadata.Tags.QuickTime().Namespace("moov/meta/keys").All() {
		got[tag.Tag] = tag.Value
	}
	c.Assert(got, qt.DeepEquals, map[string]any{
		"TestSigned8":    int64(-1),
		"TestSigned16":   int64(-2),
		"TestUnsigned16": uint64(258),
		"TestFloat32":    float64(5),
		"TestFloat64":    1.5,
	})
}
