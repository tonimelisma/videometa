package videometa

import (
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
