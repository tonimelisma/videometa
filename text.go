package videometa

import (
	"bytes"
	"strings"
)

// asciiControlLimit is the first printable ASCII code point; bytes below it
// are control characters.
const asciiControlLimit = 0x20

// sanitizeMetadataString drops non-printable characters and trims whitespace
// from text extracted out of video metadata payloads.
func sanitizeMetadataString(s string) string {
	return strings.TrimSpace(dropNonPrintable(s))
}

// dropNonPrintable removes control characters and DEL from s.
func dropNonPrintable(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= asciiControlLimit && r != 127 {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// handlerDescription decodes an hdlr name exactly as exiftool's QuickTime
// Handler table does: the field is a C string, and when its first byte is a
// control character smaller than the string's length, that byte is a Pascal
// length prefix. Whitespace is kept because exiftool keeps it (GoPro pads
// "GoPro SOS  " to its declared length).
func handlerDescription(raw []byte) string {
	if end := bytes.IndexByte(raw, 0); end >= 0 {
		raw = raw[:end]
	}
	if len(raw) > 0 && raw[0] < asciiControlLimit && int(raw[0]) < len(raw) {
		raw = raw[1 : 1+int(raw[0])]
	}
	return dropNonPrintable(string(raw))
}

// trimTrailingNulls removes null padding from metadata payload strings.
func trimTrailingNulls(b []byte) []byte {
	for len(b) > 0 && b[len(b)-1] == 0 {
		b = b[:len(b)-1]
	}
	return b
}
