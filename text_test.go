package videometa

import (
	"testing"

	qt "github.com/frankban/quicktest"
)

// Validates: REQ-NF-06
func TestSanitizeMetadataString(t *testing.T) {
	c := qt.New(t)
	c.Assert(sanitizeMetadataString("hello\x00\x01world"), qt.Equals, "helloworld")
	c.Assert(sanitizeMetadataString("  clean  "), qt.Equals, "clean")
}

// Validates: REQ-NF-06
func TestTrimTrailingNulls(t *testing.T) {
	c := qt.New(t)
	c.Assert(trimTrailingNulls([]byte("hello\x00\x00")), qt.DeepEquals, []byte("hello"))
	c.Assert(trimTrailingNulls([]byte("hello")), qt.DeepEquals, []byte("hello"))
	c.Assert(trimTrailingNulls([]byte{0, 0}), qt.DeepEquals, []byte{})
}

// Validates: REQ-QT-07
func TestHandlerDescription(t *testing.T) {
	c := qt.New(t)
	tests := []struct {
		name string
		raw  []byte
		want string
	}{
		{name: "C string", raw: []byte("Core Media Video\x00"), want: "Core Media Video"},
		{name: "Pascal string keeps trailing spaces", raw: []byte("\x0bGoPro SOS  \x00"), want: "GoPro SOS  "},
		{name: "Pascal string with trailing bytes", raw: []byte("\x09GoPro METxyz"), want: "GoPro MET"},
		{name: "length byte past the end is not a prefix", raw: []byte("\x1fab"), want: "ab"},
		{name: "text after the first NUL is ignored", raw: []byte("abc\x00def"), want: "abc"},
		{name: "leading NUL is empty", raw: []byte("\x00abc"), want: ""},
		{name: "empty", raw: nil, want: ""},
	}
	for _, test := range tests {
		c.Run(test.name, func(c *qt.C) {
			c.Assert(handlerDescription(test.raw), qt.Equals, test.want)
		})
	}
}
