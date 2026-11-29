package videometa

import (
	"bytes"
	"fmt"
	"testing"

	qt "github.com/frankban/quicktest"
)

// Validates: REQ-VENDOR-01, REQ-VENDOR-02
func TestCanonUserDataStrings(t *testing.T) {
	c := qt.New(t)

	// Canon pads each string to its box size with NULs; text after the first
	// NUL is padding, as exiftool's string format treats it.
	padded := func(s string, size int) []byte {
		return append([]byte(s), bytes.Repeat([]byte{0}, size-len(s))...)
	}
	udta := buildBox("udta", bytes.Join([][]byte{
		buildBox("CNCV", []byte("CanonAVC0002")),
		buildBox("CNMN", padded("Canon EOS 550D", 56)),
		buildBox("CNFV", append(padded("Firmware Version 1.0.8", 30), 'x', 0)),
		buildBox("CNDB", bytes.Repeat([]byte{0x75}, 16)),
	}, nil))
	data := append(buildFTYPBox(), buildBox("moov", append(buildMinimalMvhdPayload(1000, 5000), udta...))...)

	metadata, err := DecodeAll(Options{R: readerSeekerFromBytes(data), Sources: VENDOR})
	c.Assert(err, qt.IsNil)

	c.Assert(metadata.Tags.Vendor().All(), qt.DeepEquals, []TagInfo{
		{Source: VENDOR, Tag: "CompressorVersion", Namespace: "Canon/moov/udta/CNCV", Value: "CanonAVC0002"},
		{Source: VENDOR, Tag: "Model", Namespace: "Canon/moov/udta/CNMN", Value: "Canon EOS 550D"},
		{Source: VENDOR, Tag: "FirmwareVersion", Namespace: "Canon/moov/udta/CNFV", Value: "Firmware Version 1.0.8"},
	})
}

// Validates: REQ-BOX-07
func TestCanonUserDataOversizedBoxWarns(t *testing.T) {
	c := qt.New(t)

	udta := buildBox("udta", buildBox("CNMN", bytes.Repeat([]byte("A"), canonUserDataPayloadLimit+1)))
	data := append(buildFTYPBox(), buildBox("moov", append(buildMinimalMvhdPayload(1000, 5000), udta...))...)

	var warnings []string
	metadata, err := DecodeAll(Options{
		R:       readerSeekerFromBytes(data),
		Sources: VENDOR,
		Warnf:   func(format string, args ...any) { warnings = append(warnings, fmt.Sprintf(format, args...)) },
	})
	c.Assert(err, qt.IsNil)
	c.Assert(metadata.Tags.Vendor().All(), qt.HasLen, 0)
	c.Assert(warnings, qt.DeepEquals, []string{"skip Canon CNMN box: 1025-byte payload exceeds 1024 bytes"})
}

// Validates: REQ-BOX-07, REQ-NF-06
func TestUserDataZeroTerminatorAtEndOfFile(t *testing.T) {
	c := qt.New(t)

	// QuickTime lets a user data list end with a 32-bit zero terminator. Canon
	// writes one, and when udta is the last box in the file fewer than 8 bytes
	// remain, so reading another box header would run past the end.
	udta := buildBox("udta", append(buildBox("CNCV", []byte("CanonAVC0002")), 0, 0, 0, 0))
	data := append(buildFTYPBox(), buildBox("moov", append(buildMinimalMvhdPayload(1000, 5000), udta...))...)

	metadata, err := DecodeAll(Options{R: readerSeekerFromBytes(data), Sources: QUICKTIME | VENDOR})
	c.Assert(err, qt.IsNil)
	compressor := metadata.Tags.Vendor().FindInNamespace("Canon/moov/udta/CNCV", "CompressorVersion")
	c.Assert(compressor, qt.HasLen, 1)
	c.Assert(compressor[0].Value, qt.Equals, "CanonAVC0002")
}
