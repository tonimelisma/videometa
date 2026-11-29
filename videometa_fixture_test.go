package videometa

import (
	"os"
	"testing"

	qt "github.com/frankban/quicktest"
)

// Validates: REQ-TEST-06
func TestCommittedGoogleFixtureAvailable(t *testing.T) {
	c := qt.New(t)
	assertFixtureAvailable(c, committedGoogleFixture)
}

// Validates: REQ-TEST-07
func TestCommittedGoProFixturesAvailable(t *testing.T) {
	c := qt.New(t)
	assertFixtureAvailable(c, committedGoProHero8)
	assertFixtureAvailable(c, committedGoProMax)
}

// Validates: REQ-TEST-11
func TestBootstrappedCanon550DFixtureAvailable(t *testing.T) {
	c := qt.New(t)
	assertBootstrappedFixtureAvailable(c, bootstrappedCanon550DFixture)
}

// Validates: REQ-TEST-12
func TestBootstrappedPanasonicFixtureAvailable(t *testing.T) {
	c := qt.New(t)
	assertBootstrappedFixtureAvailable(c, bootstrappedPanasonicFixture)
}

// Validates: REQ-TEST-08
func TestBootstrappedDJIInspire3FixtureAvailable(t *testing.T) {
	c := qt.New(t)
	assertBootstrappedFixtureAvailable(c, bootstrappedDJIInspireFixture)
}

// Validates: REQ-TEST-09
func TestBootstrappedDJIRonin4DFixtureAvailable(t *testing.T) {
	c := qt.New(t)
	assertBootstrappedFixtureAvailable(c, bootstrappedDJIRoninFixture)
}

// Validates: REQ-QT-04, REQ-CFG-04
func TestGoogleMP4ColorProfileTags(t *testing.T) {
	c := qt.New(t)

	f, err := os.Open(committedGoogleFixture)
	c.Assert(err, qt.IsNil)
	defer func() { _ = f.Close() }()

	metadata, err := DecodeAll(Options{R: f, Sources: QUICKTIME})
	c.Assert(err, qt.IsNil)

	colorProfile, ok := firstTagInNamespace(metadata.Tags.QuickTime(), "moov/trak[3]/mdia/minf/stbl/stsd/colr", "ColorProfiles")
	c.Assert(ok, qt.IsTrue)
	c.Assert(colorProfile.Value, qt.Equals, "nclx")

	colorPrimaries, ok := firstTagInNamespace(metadata.Tags.QuickTime(), "moov/trak[3]/mdia/minf/stbl/stsd/colr", "ColorPrimaries")
	c.Assert(ok, qt.IsTrue)
	c.Assert(colorPrimaries.Value, qt.Equals, 9)

	transferCharacteristics, ok := firstTagInNamespace(metadata.Tags.QuickTime(), "moov/trak[3]/mdia/minf/stbl/stsd/colr", "TransferCharacteristics")
	c.Assert(ok, qt.IsTrue)
	c.Assert(transferCharacteristics.Value, qt.Equals, 18)

	matrixCoefficients, ok := firstTagInNamespace(metadata.Tags.QuickTime(), "moov/trak[3]/mdia/minf/stbl/stsd/colr", "MatrixCoefficients")
	c.Assert(ok, qt.IsTrue)
	c.Assert(matrixCoefficients.Value, qt.Equals, 9)

	fullRangeFlag, ok := firstTagInNamespace(metadata.Tags.QuickTime(), "moov/trak[3]/mdia/minf/stbl/stsd/colr", "VideoFullRangeFlag")
	c.Assert(ok, qt.IsTrue)
	c.Assert(fullRangeFlag.Value, qt.Equals, 0)
}

// Validates: REQ-VENDOR-03, REQ-TEST-07
func TestGoProMP4RepeatedVendorTags(t *testing.T) {
	c := qt.New(t)

	f, err := os.Open(committedGoProMax)
	c.Assert(err, qt.IsNil)
	defer func() { _ = f.Close() }()

	metadata, err := DecodeAll(Options{R: f, Sources: QUICKTIME | VENDOR})
	c.Assert(err, qt.IsNil)

	deviceNames := metadata.Tags.Vendor().FindInNamespace("GoPro/moov/udta/GPMF", "DeviceName")
	got := make([]any, 0, len(deviceNames))
	for _, tag := range deviceNames {
		got = append(got, tag.Value)
	}
	c.Assert(got, qt.DeepEquals, []any{
		"Global Settings", "Geometry Calibrations", "Back Lens", "Front Lens", "Highlights",
	})

	models := metadata.Tags.Vendor().FindInNamespace("GoPro/moov/udta/GPMF", "Model")
	c.Assert(models, qt.HasLen, 1)
	c.Assert(models[0].Value, qt.Equals, "GoPro Max")
}

// Validates: REQ-API-13, REQ-TEST-07
func TestGoProMaxLatLong(t *testing.T) {
	c := qt.New(t)

	f, err := os.Open(committedGoProMax)
	c.Assert(err, qt.IsNil)
	defer func() { _ = f.Close() }()

	metadata, err := DecodeAll(Options{R: f, Sources: QUICKTIME | VENDOR})
	c.Assert(err, qt.IsNil)

	lat, lon, err := metadata.Tags.GetLatLong()
	c.Assert(err, qt.IsNil)
	c.Assert(lat, qt.Equals, 33.1268)
	c.Assert(lon, qt.Equals, -117.3273)
}

func assertFixtureAvailable(c *qt.C, mediaPath string) {
	c.Helper()

	f, err := os.Open(mediaPath)
	c.Assert(err, qt.IsNil)
	defer func() { _ = f.Close() }()

	metadata, err := DecodeAll(Options{R: f, Sources: QUICKTIME | VENDOR | CONFIG})
	c.Assert(err, qt.IsNil)
	c.Assert(len(metadata.Tags.All()) > 0, qt.IsTrue)
}

func assertBootstrappedFixtureAvailable(c *qt.C, mediaPath string) {
	c.Helper()

	f := openBootstrappedFixture(c, mediaPath)
	defer func() { _ = f.Close() }()

	metadata, err := DecodeAll(Options{R: f, Sources: QUICKTIME | VENDOR | CONFIG})
	c.Assert(err, qt.IsNil)
	c.Assert(len(metadata.Tags.All()) > 0, qt.IsTrue)
}
