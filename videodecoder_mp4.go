package videometa

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"time"
)

// QuickTime epoch: 1904-01-01T00:00:00Z. Offset from Unix epoch.
const quickTimeEpochOffset = 2082844800

const maxSonyNRTMIDATScan = 1024 * 1024

// UUID constants for extended-type boxes.
var (
	profUUID = [16]byte{
		0x50, 0x52, 0x4F, 0x46, 0x21, 0xD2, 0x4F, 0xCE,
		0xBB, 0x88, 0x69, 0x5C, 0xFA, 0xC9, 0xC7, 0x40,
	}
	usmtUUID = [16]byte{
		0x55, 0x53, 0x4D, 0x54, 0x21, 0xD2, 0x4F, 0xCE,
		0xBB, 0x88, 0x69, 0x5C, 0xFA, 0xC9, 0xC7, 0x40,
	}
)

// Known ftyp brands for MP4/MOV.
var (
	mp4Brands = map[string]bool{
		"isom": true, "iso2": true, "iso3": true, "iso4": true,
		"iso5": true, "iso6": true, "mp41": true, "mp42": true,
		"avc1": true, "hvc1": true, "hev1": true, "av01": true,
		"M4V ": true, "M4A ": true, "f4v ": true, "mmp4": true,
		"MSNV": true, "dash": true, "XAVC": true,
		"3gp4": true, "3gp5": true, "3gp6": true, "3gp7": true,
		"nras": true,
	}
	movBrands = map[string]bool{
		"qt  ": true,
	}
)

// videoDecoderMP4 handles MP4/MOV container parsing and metadata routing.
type videoDecoderMP4 struct {
	*baseDecoder
	isMOV              bool   // True if ftyp brand indicates QuickTime MOV.
	movieTimescale     uint32 // From mvhd, used for tkhd TrackDuration conversion.
	mediaTimescale     uint32 // From mdhd, used for stts frame rate calculation.
	currentHandlerType string // Handler type of current track ("vide", "soun", etc.). Reset per track.
	currentTrackIndex  int    // 1-based track ordinal for namespace disambiguation.
	nextTrackIndex     int
	mdatOffset         int64  // Start offset of mdat box (0 if not seen).
	mdatSize           uint64 // Size of mdat box payload.
	quickTimeNamespace string
}

func (d *videoDecoderMP4) withQuickTimeNamespace(namespace string) func() {
	prev := d.quickTimeNamespace
	d.quickTimeNamespace = namespace
	return func() {
		d.quickTimeNamespace = prev
	}
}

func (d *videoDecoderMP4) emitVendorTag(namespace, name string, value any) {
	d.emitTag(TagInfo{
		Source:    VENDOR,
		Tag:       name,
		Namespace: namespace,
		Value:     value,
	})
}

func (d *videoDecoderMP4) trackNamespace(namespace string) string {
	if d.currentTrackIndex == 0 || !strings.HasPrefix(namespace, "moov/trak") {
		return namespace
	}
	return fmt.Sprintf("moov/trak[%d]%s", d.currentTrackIndex, strings.TrimPrefix(namespace, "moov/trak"))
}

func (d *videoDecoderMP4) decode() error {
	// Iterate top-level boxes.
	for {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		switch boxType.String() {
		case "ftyp":
			if err := d.decodeFtyp(startPos, boxSize); err != nil {
				return err
			}
		case "moov":
			// Files starting with moov (no ftyp) are QuickTime MOV.
			if !d.isMOV && startPos == 0 {
				d.isMOV = true
			}
			if err := d.decodeMoov(startPos, boxSize); err != nil {
				return err
			}
		case "uuid":
			d.decodeUUID(startPos, boxSize)
		case "moof":
			return newInvalidFormatErrorf("fragmented MP4 (moof box) not supported")
		case "meta":
			d.decodeMeta(startPos, boxSize, "meta")
		case "mdat":
			// Record mdat payload position/size for MediaDataOffset/MediaDataSize tags.
			// Exiftool reports the data start offset and data size (excluding header).
			// The current read position is just past the box header, so it's the data start.
			d.mdatOffset = d.pos()
			d.mdatSize = boxSize - uint64(d.pos()-startPos)
			if d.opts.Sources.Has(QUICKTIME) {
				restore := d.withQuickTimeNamespace("mdat")
				d.emitQuickTimeTag("MediaDataSize", d.mdatSize)
				d.emitQuickTimeTag("MediaDataOffset", d.mdatOffset)
				restore()
			}
		case "free", "skip", "wide":
			// Skip padding boxes.
		default:
			// Skip unknown top-level boxes silently.
		}

		d.seekToBoxEnd(startPos, boxSize)
	}

	return nil
}

// readBoxHeader reads an ISOBMFF box header and returns (size, type, isEOF).
// Size includes the header itself. Returns isEOF=true on clean EOF.
func (d *videoDecoderMP4) readBoxHeader() (totalSize uint64, boxType fourCC, isEOF bool) {
	// Read 4-byte size.
	var sizeBuf [4]byte
	n, err := d.r.Read(sizeBuf[:])
	if n == 0 && err != nil {
		return 0, fourCC{}, true
	}
	d.readerOffset += int64(n)
	if n < 4 {
		// Partial read — try to get the rest.
		remaining := sizeBuf[:]
		d.readFull(remaining[n:])
	}

	size := d.byteOrder.Uint32(sizeBuf[:])
	boxType = d.readFourCC()
	totalSize = uint64(size)

	switch size {
	case 1:
		// 64-bit extended size.
		totalSize = d.read8()
	case 0:
		// Box extends to EOF. Use a large sentinel value.
		// This is only valid for the last box (typically mdat).
		totalSize = 1<<63 - 1
	}

	return totalSize, boxType, false
}

// boxEnd computes the end position of a box without overflowing int64.
// When boxSize is the size=0 sentinel (1<<63 - 1), the result saturates at math.MaxInt64.
func boxEnd(startPos int64, boxSize uint64) int64 {
	if boxSize > uint64(math.MaxInt64-startPos) {
		return math.MaxInt64
	}
	return startPos + int64(boxSize)
}

// seekToBoxEnd seeks past the end of a box.
func (d *videoDecoderMP4) seekToBoxEnd(startPos int64, boxSize uint64) {
	endPos := boxEnd(startPos, boxSize)
	currentPos := d.pos()
	if currentPos < endPos {
		d.skip(endPos - currentPos)
	}
}

// decodeFtyp validates the ftyp box, sets isMOV flag, and emits brand tags.
func (d *videoDecoderMP4) decodeFtyp(startPos int64, boxSize uint64) error {
	majorBrand := d.readFourCC()
	minorVersion := d.read4()

	brandStr := majorBrand.String()

	// Read all compatible brands.
	endPos := boxEnd(startPos, boxSize)
	var compatBrands []string
	for d.pos() < endPos {
		compat := d.readFourCC()
		compatBrands = append(compatBrands, compat.String())
	}

	// Validate brand before emitting tags — invalid files should not produce callbacks.
	if movBrands[brandStr] {
		d.isMOV = true
	} else if !mp4Brands[brandStr] {
		found := false
		for _, cb := range compatBrands {
			if movBrands[cb] {
				d.isMOV = true
				found = true
				break
			}
			if mp4Brands[cb] {
				found = true
				break
			}
		}
		if !found {
			return newInvalidFormatErrorf("unrecognized ftyp brand: %q", brandStr)
		}
	}

	// Emit ftyp tags after validation succeeds.
	if d.opts.Sources.Has(QUICKTIME) {
		restore := d.withQuickTimeNamespace("ftyp")
		d.emitQuickTimeTag("MajorBrand", brandStr)
		// MinorVersion: exiftool formats as hex dotted notation.
		d.emitQuickTimeTag("MinorVersion", fmt.Sprintf("%x.%x.%x",
			minorVersion>>16, (minorVersion>>8)&0xFF, minorVersion&0xFF))
		if len(compatBrands) > 0 {
			d.emitQuickTimeTag("CompatibleBrands", compatBrands)
		}
		restore()
	}

	return nil
}

// decodeMoov iterates the moov container's child boxes.
func (d *videoDecoderMP4) decodeMoov(moovStart int64, moovSize uint64) error {
	moovEnd := boxEnd(moovStart, moovSize)
	for d.pos() < moovEnd {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		switch boxType.String() {
		case "mvhd":
			d.decodeMvhd()
		case "trak":
			d.decodeTrak(startPos, boxSize)
		case "udta":
			d.decodeUdta(startPos, boxSize)
		case "meta":
			d.decodeMeta(startPos, boxSize, "moov/meta")
		case "uuid":
			d.decodeUUID(startPos, boxSize)
		}

		d.seekToBoxEnd(startPos, boxSize)
	}
	return nil
}

// decodeMvhd parses the movie header box (mvhd).
func (d *videoDecoderMP4) decodeMvhd() {
	restore := d.withQuickTimeNamespace("moov/mvhd")
	defer restore()

	version := d.read1()
	_ = d.readBytes(3) // flags

	var creationTime, modificationTime uint64
	var timescale uint32
	var duration uint64

	if version == 1 {
		creationTime = d.read8()
		modificationTime = d.read8()
		timescale = d.read4()
		duration = d.read8()
	} else {
		creationTime = uint64(d.read4())
		modificationTime = uint64(d.read4())
		timescale = d.read4()
		duration = uint64(d.read4())
	}

	// Store movie timescale for tkhd TrackDuration conversion.
	d.movieTimescale = timescale

	// Convert to time.Time and duration.
	if timescale > 0 {
		d.result.VideoConfig.Duration = time.Duration(duration) * time.Second / time.Duration(timescale)
	}

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("MovieHeaderVersion", version)
		d.emitQuickTimeTag("CreateDate", quickTimeToTime(creationTime))
		d.emitQuickTimeTag("ModifyDate", quickTimeToTime(modificationTime))
		d.emitQuickTimeTag("TimeScale", timescale)
		d.emitQuickTimeTag("Duration", durationSeconds(duration, timescale))

		// Read remaining mvhd fields.
		preferredRate := d.read4() // 16.16 fixed point
		preferredVolume := d.read2()
		_ = d.readBytes(10) // reserved

		d.emitQuickTimeTag("PreferredRate", fixedPoint1616ToInt(preferredRate))
		d.emitQuickTimeTag("PreferredVolume", fixedPoint88ToFloat(preferredVolume))

		// Matrix (9 x 4 bytes = 36 bytes).
		var matrix [9]int32
		for i := range matrix {
			matrix[i] = d.read4s()
		}
		d.emitQuickTimeTag("MatrixStructure", formatMatrix(matrix))

		// Preview, poster, selection, current time.
		d.emitQuickTimeTag("PreviewTime", d.read4())
		d.emitQuickTimeTag("PreviewDuration", d.read4())
		d.emitQuickTimeTag("PosterTime", d.read4())
		d.emitQuickTimeTag("SelectionTime", d.read4())
		d.emitQuickTimeTag("SelectionDuration", d.read4())
		d.emitQuickTimeTag("CurrentTime", d.read4())
		d.emitQuickTimeTag("NextTrackID", d.read4())
	}
}

// decodeTrak iterates a track box's children.
func (d *videoDecoderMP4) decodeTrak(trakStart int64, trakSize uint64) {
	// Reset per-track state so audio/video detection starts fresh.
	d.currentHandlerType = ""
	d.nextTrackIndex++
	prevTrackIndex := d.currentTrackIndex
	d.currentTrackIndex = d.nextTrackIndex
	defer func() {
		d.currentTrackIndex = prevTrackIndex
	}()

	trakEnd := boxEnd(trakStart, trakSize)
	for d.pos() < trakEnd {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		switch boxType.String() {
		case "tkhd":
			d.decodeTkhd()
		case "tapt":
			d.decodeTapt(startPos, boxSize)
		case "mdia":
			d.decodeMdia(startPos, boxSize)
		case "tref":
			d.decodeTref(startPos, boxSize)
		case "uuid":
			d.decodeUUID(startPos, boxSize)
		case "meta":
			d.decodeMeta(startPos, boxSize, d.trackNamespace("moov/trak/meta"))
		}

		d.seekToBoxEnd(startPos, boxSize)
	}
}

// decodeTkhd parses the track header box (tkhd).
func (d *videoDecoderMP4) decodeTkhd() {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/tkhd"))
	defer restore()

	version := d.read1()
	_ = d.readBytes(3) // flags

	var creationTime, modificationTime uint64
	var trackID uint32
	var duration uint64

	if version == 1 {
		creationTime = d.read8()
		modificationTime = d.read8()
		trackID = d.read4()
		_ = d.read4() // reserved
		duration = d.read8()
	} else {
		creationTime = uint64(d.read4())
		modificationTime = uint64(d.read4())
		trackID = d.read4()
		_ = d.read4() // reserved
		duration = uint64(d.read4())
	}

	_ = d.readBytes(8) // reserved

	layer := d.read2()
	alternateGroup := d.read2()
	volume := d.read2()
	_ = d.read2() // reserved
	_ = alternateGroup

	// Read transformation matrix (9 x int32 = 36 bytes).
	var matrix [9]int32
	for i := range matrix {
		matrix[i] = d.read4s()
	}

	// Width and height are 16.16 fixed point.
	widthFixed := d.read4()
	heightFixed := d.read4()
	width := int(widthFixed >> 16)
	height := int(heightFixed >> 16)

	// Extract rotation from matrix.
	rotation := matrixToRotation(matrix)

	// Only use dimensions from the first video track.
	if d.result.VideoConfig.Width == 0 && width > 0 {
		d.result.VideoConfig.Width = width
		d.result.VideoConfig.Height = height
		d.result.VideoConfig.Rotation = rotation
	}

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("TrackHeaderVersion", version)
		d.emitQuickTimeTag("TrackCreateDate", quickTimeToTime(creationTime))
		d.emitQuickTimeTag("TrackModifyDate", quickTimeToTime(modificationTime))
		d.emitQuickTimeTag("TrackID", trackID)
		trackTimescale := d.movieTimescale
		if trackTimescale == 0 {
			trackTimescale = 1000
		}
		d.emitQuickTimeTag("TrackDuration", durationSeconds(duration, trackTimescale))
		d.emitQuickTimeTag("TrackLayer", layer)
		d.emitQuickTimeTag("TrackVolume", fixedPoint88ToFloat(volume))
		d.emitQuickTimeTag("MatrixStructure", formatMatrix(matrix))
		if width > 0 {
			d.emitQuickTimeTag("ImageWidth", width)
			d.emitQuickTimeTag("ImageHeight", height)
		}
	}
}

// decodeTapt parses the track aperture mode dimensions container box (QuickTime-specific).
// Contains clef, prof, and enof children for clean, production, and encoded dimensions.
func (d *videoDecoderMP4) decodeTapt(taptStart int64, taptSize uint64) {
	taptEnd := boxEnd(taptStart, taptSize)
	for d.pos() < taptEnd {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		switch boxType.String() {
		case "clef":
			d.decodeTaptDimension("CleanApertureDimensions")
		case "prof":
			d.decodeTaptDimension("ProductionApertureDimensions")
		case "enof":
			d.decodeTaptDimension("EncodedPixelsDimensions")
		}

		d.seekToBoxEnd(startPos, boxSize)
	}
}

// decodeTaptDimension reads a tapt dimension box (clef/prof/enof).
// Layout: version+flags(4), width(4 fixed 16.16), height(4 fixed 16.16).
// Emits as "W H" string matching exiftool format.
func (d *videoDecoderMP4) decodeTaptDimension(tagName string) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/tapt"))
	defer restore()

	_ = d.readBytes(4) // version + flags
	widthFixed := d.read4()
	heightFixed := d.read4()

	width := int(widthFixed >> 16)
	height := int(heightFixed >> 16)

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag(tagName, fmt.Sprintf("%d %d", width, height))
	}
}

// decodeMdia iterates the media container box.
func (d *videoDecoderMP4) decodeMdia(mdiaStart int64, mdiaSize uint64) {
	mdiaEnd := boxEnd(mdiaStart, mdiaSize)
	for d.pos() < mdiaEnd {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		switch boxType.String() {
		case "mdhd":
			d.decodeMdhd()
		case "hdlr":
			d.decodeHdlr(startPos, boxSize, d.trackNamespace("moov/trak/mdia/hdlr"))
		case "minf":
			d.decodeMinf(startPos, boxSize)
		}

		d.seekToBoxEnd(startPos, boxSize)
	}
}

// decodeMdhd parses the media header box.
func (d *videoDecoderMP4) decodeMdhd() {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/mdhd"))
	defer restore()

	version := d.read1()
	_ = d.readBytes(3) // flags

	var creationTime, modificationTime uint64
	var timescale uint32
	var duration uint64

	if version == 1 {
		creationTime = d.read8()
		modificationTime = d.read8()
		timescale = d.read4()
		duration = d.read8()
	} else {
		creationTime = uint64(d.read4())
		modificationTime = uint64(d.read4())
		timescale = d.read4()
		duration = uint64(d.read4())
	}

	// Language code: packed ISO-639-2/T.
	langCode := d.read2()

	// Store for stts frame rate calculation.
	d.mediaTimescale = timescale

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("MediaHeaderVersion", version)
		d.emitQuickTimeTag("MediaCreateDate", quickTimeToTime(creationTime))
		d.emitQuickTimeTag("MediaModifyDate", quickTimeToTime(modificationTime))
		d.emitQuickTimeTag("MediaTimeScale", timescale)
		d.emitQuickTimeTag("MediaDuration", durationSeconds(duration, timescale))
		if mediaLanguageCode, ok := quickTimeMediaLanguageValue(langCode); ok {
			d.emitQuickTimeTag("MediaLanguageCode", mediaLanguageCode)
		}
	}
}

// decodeHdlr parses a handler reference box.
// Emits HandlerClass, HandlerType, and HandlerDescription.
func (d *videoDecoderMP4) decodeHdlr(hdlrStart int64, hdlrSize uint64, namespace string) {
	restore := d.withQuickTimeNamespace(namespace)
	defer restore()

	_ = d.readBytes(4) // version + flags

	// pre_defined (Component type in QuickTime) — exiftool calls this HandlerClass.
	handlerClass := d.readFourCC()
	handlerType := d.readFourCC()

	// Track handler type for stsd branching. Only set from media handler types
	// (mdia hdlr), not from data handler references (minf hdlr has "alis" etc.).
	// Data handlers have well-known types like "alis", "url ", "rsrc".
	ht := handlerType.String()
	if ht != "alis" && ht != "url " && ht != "rsrc" {
		d.currentHandlerType = ht
	}

	// Read vendor ID (first 4 bytes of reserved) + remaining reserved (8 bytes).
	vendorID := d.readFourCC()
	_ = d.readBytes(8)

	// Read handler description — rest of box is a null-terminated string.
	endPos := boxEnd(hdlrStart, hdlrSize)
	nameLen := endPos - d.pos()
	var description string
	if nameLen > 0 && nameLen < 256 {
		nameBytes := d.readBytes(int(nameLen))
		description = handlerDescription(nameBytes)
	}

	if d.opts.Sources.Has(QUICKTIME) {
		hc := handlerClass.String()
		if hc != "\x00\x00\x00\x00" {
			d.emitQuickTimeTag("HandlerClass", hc)
		}
		d.emitQuickTimeTag("HandlerType", handlerType.String())
		if isASCIIFourCC(vendorID) {
			d.emitQuickTimeTag("HandlerVendorID", vendorID.String())
		}
		if description != "" {
			d.emitQuickTimeTag("HandlerDescription", description)
		}
	}
}

// decodeMinf iterates the media information box.
func (d *videoDecoderMP4) decodeMinf(minfStart int64, minfSize uint64) {
	minfEnd := boxEnd(minfStart, minfSize)
	for d.pos() < minfEnd {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		switch boxType.String() {
		case "vmhd":
			d.decodeVmhd()
		case "smhd":
			d.decodeSmhd()
		case "hdlr":
			// QuickTime minf contains a data handler reference hdlr (comp_type "dhlr").
			d.decodeHdlr(startPos, boxSize, d.trackNamespace("moov/trak/mdia/minf/hdlr"))
		case "stbl":
			d.decodeStbl(startPos, boxSize)
		case "gmhd":
			d.decodeGmhd(startPos, boxSize)
		}

		d.seekToBoxEnd(startPos, boxSize)
	}
}

// decodeVmhd parses the video media header box.
func (d *videoDecoderMP4) decodeVmhd() {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/vmhd"))
	defer restore()

	_ = d.readBytes(4) // version + flags
	graphicsMode := d.read2()
	r := d.read2()
	g := d.read2()
	b := d.read2()

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("GraphicsMode", graphicsMode)
		d.emitQuickTimeTag("OpColor", fmt.Sprintf("%d %d %d", r, g, b))
	}
}

// decodeSmhd parses the sound media header box.
func (d *videoDecoderMP4) decodeSmhd() {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/smhd"))
	defer restore()

	_ = d.readBytes(4) // version + flags
	balance := d.read2()
	_ = d.read2() // reserved

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("Balance", fixedPoint88ToFloat(balance))
	}
}

// decodeStbl iterates the sample table box.
func (d *videoDecoderMP4) decodeStbl(stblStart int64, stblSize uint64) {
	stblEnd := boxEnd(stblStart, stblSize)
	for d.pos() < stblEnd {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		switch boxType.String() {
		case "stsd":
			d.decodeStsd(startPos, boxSize)
		case "stts":
			d.decodeStts()
		}

		d.seekToBoxEnd(startPos, boxSize)
	}
}

// decodeStts parses the sample-to-time box to derive VideoFrameRate.
func (d *videoDecoderMP4) decodeStts() {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stts"))
	defer restore()

	_ = d.readBytes(4) // version + flags
	entryCount := d.read4()

	if entryCount == 0 || d.mediaTimescale == 0 || d.currentHandlerType != "vide" {
		return
	}

	if entryCount > 10000 {
		return // Sanity check.
	}

	// Read all entries to compute weighted average frame rate.
	var totalSamples uint64
	var totalDuration uint64
	for i := uint32(0); i < entryCount; i++ {
		sampleCount := d.read4()
		sampleDelta := d.read4()
		totalSamples += uint64(sampleCount)
		totalDuration += uint64(sampleCount) * uint64(sampleDelta)
	}

	if totalSamples > 0 && totalDuration > 0 {
		avgDelta := float64(totalDuration) / float64(totalSamples)
		frameRate := float64(d.mediaTimescale) / avgDelta
		if d.opts.Sources.Has(QUICKTIME) {
			d.emitQuickTimeTag("VideoFrameRate", frameRate)
		}
	}
}

// decodeStsd parses the sample description box, branching on handler type
// to parse either visual (video) or audio sample entries.
func (d *videoDecoderMP4) decodeStsd(stsdStart int64, stsdSize uint64) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd"))
	defer restore()

	_ = d.readBytes(4) // version + flags
	entryCount := d.read4()

	if entryCount == 0 {
		return
	}

	// Read first sample entry common header.
	entrySize := d.read4()
	codec := d.readFourCC() // codec fourCC (e.g., "avc1", "hvc1", "mp4a")

	switch d.currentHandlerType {
	case "meta":
		if d.opts.Sources.Has(QUICKTIME) {
			d.emitQuickTimeTag("MetaFormat", codec.String())
		}
		d.decodeMetadataSampleEntry(d.pos()-8, entrySize)
	case "tmcd":
		_ = d.readBytes(6)         // reserved
		_ = d.read2()              // data reference index
		entryStart := d.pos() - 16 // 4 (size) + 4 (type) + 6 (reserved) + 2 (data ref idx)
		if d.opts.Sources.Has(QUICKTIME) {
			d.emitQuickTimeTag("OtherFormat", codec.String())
		}
		d.decodeTimecodeSampleEntry(entryStart, entrySize)
	case "soun":
		_ = d.readBytes(6)         // reserved
		_ = d.read2()              // data reference index
		entryStart := d.pos() - 16 // 4 (size) + 4 (type) + 6 (reserved) + 2 (data ref idx)
		if d.opts.Sources.Has(QUICKTIME) {
			d.emitQuickTimeTag("AudioFormat", codec.String())
		}
		d.decodeAudioSampleEntry(entryStart, entrySize)
	case "vide":
		_ = d.readBytes(6)         // reserved
		_ = d.read2()              // data reference index
		entryStart := d.pos() - 16 // 4 (size) + 4 (type) + 6 (reserved) + 2 (data ref idx)
		// Set codec in VideoConfig (first video track only).
		if d.result.VideoConfig.Codec == "" {
			d.result.VideoConfig.Codec = codec.String()
		}
		if d.opts.Sources.Has(QUICKTIME) {
			d.emitQuickTimeTag("CompressorID", codec.String())
		}
		d.decodeVisualSampleEntry(entryStart, entrySize)
	case "":
		_ = d.readBytes(6)         // reserved
		_ = d.read2()              // data reference index
		entryStart := d.pos() - 16 // 4 (size) + 4 (type) + 6 (reserved) + 2 (data ref idx)
		// No handler seen yet — assume video for backwards compatibility with
		// files where hdlr appears after stsd (non-standard but possible).
		if d.result.VideoConfig.Codec == "" {
			d.result.VideoConfig.Codec = codec.String()
		}
		if d.opts.Sources.Has(QUICKTIME) {
			d.emitQuickTimeTag("CompressorID", codec.String())
		}
		d.decodeVisualSampleEntry(entryStart, entrySize)
	default:
		_ = d.readBytes(6) // reserved
		_ = d.read2()      // data reference index
		// Metadata tracks and other handler types — emit MetaFormat (codec fourCC).
		if d.opts.Sources.Has(QUICKTIME) {
			d.emitQuickTimeTag("MetaFormat", codec.String())
		}
	}
}

// decodeMetadataSampleEntry parses a metadata sample entry such as mett, which
// stores null-terminated metadata type strings directly after the codec fourCC.
func (d *videoDecoderMP4) decodeMetadataSampleEntry(entryStart int64, entrySize uint32) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/meta"))
	defer restore()

	entryEnd := boxEnd(entryStart, uint64(entrySize))
	remaining := int(entryEnd - d.pos())
	if remaining <= 0 {
		return
	}

	data := d.readBytes(remaining)
	if nul := bytes.IndexByte(data, 0); nul >= 0 {
		data = data[:nul]
	}
	metaType := sanitizeMetadataString(string(data))
	if metaType == "" || !d.opts.Sources.Has(QUICKTIME) {
		return
	}
	d.emitQuickTimeTag("MetaType", metaType)
}

// decodeTimecodeSampleEntry parses a tmcd sample description to extract the
// other format and playback frame rate fields exiftool reports.
func (d *videoDecoderMP4) decodeTimecodeSampleEntry(entryStart int64, entrySize uint32) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/tmcd"))
	defer restore()

	entryEnd := boxEnd(entryStart, uint64(entrySize))
	if entryEnd-d.pos() < 16 {
		return
	}

	_ = d.readBytes(8) // reserved + timecode flags
	frameRateNum := d.read4()
	frameRateDen := d.read4()

	if !d.opts.Sources.Has(QUICKTIME) || frameRateDen == 0 {
		return
	}
	d.emitQuickTimeTag("PlaybackFrameRate", float64(frameRateNum)/float64(frameRateDen))
}

// decodeVisualSampleEntry parses the visual sample entry fields (ISO 14496-12 §12.1.3).
// The first 16 bytes after the common sample entry header are pre_defined/reserved in ISO,
// but in QuickTime they carry version(2), revision(2), vendor(4), temporal_quality(4),
// spatial_quality(4). We read vendor as VendorID for MOV files.
func (d *videoDecoderMP4) decodeVisualSampleEntry(entryStart int64, entrySize uint32) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/video"))
	defer restore()

	_ = d.read2()              // version (pre_defined in ISO)
	_ = d.read2()              // revision (reserved in ISO)
	vendorID := d.readFourCC() // vendor (pre_defined in ISO)
	_ = d.readBytes(8)         // temporal_quality + spatial_quality (pre_defined in ISO)

	width := d.read2()
	height := d.read2()
	horizRes := d.read4() // 16.16 fixed point
	vertRes := d.read4()  // 16.16 fixed point
	_ = d.read4()         // reserved (data size)
	_ = d.read2()         // frame_count

	// CompressorName is a pascal string: first byte is length, then that many chars.
	var compNameBuf [32]byte
	d.readBytesInto(compNameBuf[:])
	nameLen := int(compNameBuf[0])
	compName := ""
	if nameLen > 0 && nameLen <= 31 {
		compName = sanitizeMetadataString(string(compNameBuf[1 : 1+nameLen]))
	}

	bitDepth := d.read2()
	_ = d.read2() // pre_defined

	if d.opts.Sources.Has(QUICKTIME) {
		vid := vendorID.String()
		if vid != "\x00\x00\x00\x00" {
			d.emitQuickTimeTag("VendorID", vid)
		}
		d.emitQuickTimeTag("SourceImageWidth", int(width))
		d.emitQuickTimeTag("SourceImageHeight", int(height))
		d.emitQuickTimeTag("XResolution", fixedPoint1616ToInt(horizRes))
		d.emitQuickTimeTag("YResolution", fixedPoint1616ToInt(vertRes))
		if compName != "" {
			d.emitQuickTimeTag("CompressorName", compName)
		}
		d.emitQuickTimeTag("BitDepth", int(bitDepth))
	}

	entryEnd := boxEnd(entryStart, uint64(entrySize))
	remaining := int(entryEnd - d.pos())
	if remaining <= 0 {
		return
	}

	// Match exiftool's ProcessHybrid behavior: only promote child atoms when the
	// trailing bytes contain a clean atom chain. Some sample descriptions carry
	// vendor tail bytes after the last child atom, and exiftool intentionally
	// ignores those child boxes instead of partially parsing them.
	tail := d.readBytes(remaining)
	childOffset := findHybridChildAtomOffset(tail)
	if childOffset < 0 {
		return
	}
	d.decodeVisualSampleEntryChildren(tail[childOffset:])
}

func (d *videoDecoderMP4) decodeVisualSampleEntryChildren(data []byte) {
	for pos := 0; pos+8 <= len(data); {
		size := int(readBEUintN(data[pos : pos+4]))
		if size < 8 || pos+size > len(data) {
			return
		}

		boxType := string(data[pos+4 : pos+8])
		payload := data[pos+8 : pos+size]

		switch boxType {
		case "btrt":
			d.decodeBtrtBytes(payload)
		case "colr":
			d.decodeColrBytes(payload)
		case "fiel":
			d.decodeFielBytes(payload)
		case "pasp":
			d.decodePaspBytes(payload)
		}

		pos += size
	}
}

func findHybridChildAtomOffset(data []byte) int {
	end := len(data)
	for pos := 0; pos <= end-8; pos++ {
		try := pos
		for try+8 <= end {
			if !wellBehavedHybridTag(data[try+4 : try+8]) {
				break
			}
			size := int(readBEUintN(data[try : try+4]))
			if size+try == end {
				return pos
			}
			if size < 8 || size+try > end-8 {
				break
			}
			try += size
		}
	}
	return -1
}

func wellBehavedHybridTag(tag []byte) bool {
	if len(tag) != 4 {
		return false
	}
	for _, b := range tag {
		switch {
		case b == ' ':
		case b >= '0' && b <= '9':
		case b >= 'A' && b <= 'Z':
		case b == '_':
		case b >= 'a' && b <= 'z':
		default:
			return false
		}
	}
	return true
}

func (d *videoDecoderMP4) decodeFielBytes(data []byte) {
	if !d.opts.Sources.Has(QUICKTIME) || len(data) < 2 {
		return
	}

	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/fiel"))
	defer restore()

	d.emitQuickTimeTag("VideoFieldOrder", fmt.Sprintf("%d %d", data[0], data[1]))
}

func (d *videoDecoderMP4) decodePaspBytes(data []byte) {
	if !d.opts.Sources.Has(QUICKTIME) || len(data) < 8 {
		return
	}

	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/pasp"))
	defer restore()

	hSpacing := readBEUintN(data[0:4])
	vSpacing := readBEUintN(data[4:8])
	d.emitQuickTimeTag("PixelAspectRatio", fmt.Sprintf("%d:%d", hSpacing, vSpacing))
}

func (d *videoDecoderMP4) decodeBtrtBytes(data []byte) {
	if !d.opts.Sources.Has(QUICKTIME) || len(data) < 12 {
		return
	}

	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/btrt"))
	defer restore()

	bufferSize := readBEUintN(data[0:4])
	maxBitrate := readBEUintN(data[4:8])
	avgBitrate := readBEUintN(data[8:12])

	d.emitQuickTimeTag("BufferSize", bufferSize)
	d.emitQuickTimeTag("MaxBitrate", maxBitrate)
	d.emitQuickTimeTag("AverageBitrate", avgBitrate)
}

func (d *videoDecoderMP4) decodeColrBytes(data []byte) {
	if !d.opts.Sources.Has(QUICKTIME) || len(data) < 10 {
		return
	}

	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/colr"))
	defer restore()

	colorType := string(data[0:4])
	if colorType != "nclx" && colorType != "nclc" {
		return
	}

	colorPrimaries := readBEUintN(data[4:6])
	transferCharacteristics := readBEUintN(data[6:8])
	matrixCoefficients := readBEUintN(data[8:10])

	d.emitQuickTimeTag("ColorProfiles", colorType)
	d.emitQuickTimeTag("ColorPrimaries", int(colorPrimaries))
	d.emitQuickTimeTag("TransferCharacteristics", int(transferCharacteristics))
	d.emitQuickTimeTag("MatrixCoefficients", int(matrixCoefficients))
	if colorType == "nclx" && len(data) >= 11 {
		d.emitQuickTimeTag("VideoFullRangeFlag", int((data[10]>>7)&0x1))
	}
}

// QuickTime sound description versions and the bytes each adds after the V0
// fields.
const (
	soundDescriptionV1      = 1
	soundDescriptionV2      = 2
	soundDescriptionV1Extra = 16
	soundDescriptionV2Extra = 36
)

// decodeAudioSampleEntry parses the audio sample entry fields (ISO 14496-12 §12.2.3).
// Handles QuickTime V0, V1 and V2 audio sample entries.
// Emits AudioChannels, AudioBitsPerSample, and AudioSampleRate.
func (d *videoDecoderMP4) decodeAudioSampleEntry(entryStart int64, entrySize uint32) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/audio"))
	defer restore()

	// QuickTime audio sample entry: version(2)+revision(2)+vendor(4) = 8 bytes.
	version := d.read2()
	_ = d.read2() // revision
	_ = d.read4() // vendor

	channelCount := d.read2()
	sampleSize := d.read2()
	_ = d.read2() // compression_id
	_ = d.read2() // packet_size

	// Sample rate is 16.16 fixed point.
	sampleRateFixed := d.read4()
	sampleRate := int(sampleRateFixed >> 16)

	// V1 adds four uint32 packet fields; V2 replaces them with 36 bytes (struct
	// size, float64 sample rate, channel count, bit depth, format flags and
	// packet sizes). exiftool reports only the V0 fields, so both are skipped.
	switch version {
	case soundDescriptionV1:
		d.skip(soundDescriptionV1Extra)
	case soundDescriptionV2:
		d.skip(soundDescriptionV2Extra)
	}

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("AudioChannels", int(channelCount))
		d.emitQuickTimeTag("AudioBitsPerSample", int(sampleSize))
		d.emitQuickTimeTag("AudioSampleRate", sampleRate)
	}

	// Parse sub-boxes (wave, esds, etc.) within the audio sample entry.
	entryEnd := boxEnd(entryStart, uint64(entrySize))
	for d.pos()+8 <= entryEnd {
		subStart := d.pos()
		subSize, subType, isEOF := d.readBoxHeader()
		if isEOF || subSize < 8 {
			break
		}
		if room := uint64(entryEnd - subStart); subSize > room {
			// Following the size would seek past the rest of the file and end
			// decoding without a trace; stop at the entry instead.
			if d.opts.Warnf != nil {
				d.opts.Warnf("skip rest of audio sample entry: %s box size %d overruns the entry by %d bytes",
					subType.String(), subSize, subSize-room)
			}
			break
		}
		switch subType.String() {
		case "wave":
			d.decodeWave(subStart, subSize)
		case "btrt":
			d.decodeBtrt()
		case "chan":
			d.decodeChannelLayout(subSize - 8)
		}
		d.seekToBoxEnd(subStart, subSize)
	}
}

// Audio channel layout (`chan`) payload limits and the layout values that
// describe channels individually instead of carrying a channel count.
const (
	maxChannelLayoutPayload         = 64 * 1024
	channelLayoutUseDescriptions    = 0
	channelLayoutUseChannelBitmap   = 1
	channelLayoutFlagsOffset        = 4
	channelLayoutChannelCountOffset = 6
)

// decodeChannelLayout parses the AudioChannelLayout box the way exiftool's
// QuickTime ChannelLayout table does: after version and flags, the 32-bit
// layout tag is read as two 16-bit fields, LayoutFlags and, unless the layout
// uses channel descriptions or a channel bitmap, AudioChannels. The bitmap and
// per-channel descriptions are not decoded.
func (d *videoDecoderMP4) decodeChannelLayout(payloadLen uint64) {
	if payloadLen > maxChannelLayoutPayload {
		if d.opts.Warnf != nil {
			d.opts.Warnf("skip chan box: %d-byte payload exceeds %d bytes", payloadLen, maxChannelLayoutPayload)
		}
		return
	}
	if !d.opts.Sources.Has(QUICKTIME) || payloadLen < channelLayoutChannelCountOffset {
		return
	}
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/audio/chan"))
	defer restore()

	data := d.readBytes(int(payloadLen))
	layoutFlags := int(readBEUintN(data[channelLayoutFlagsOffset:channelLayoutChannelCountOffset]))
	d.emitQuickTimeTag("LayoutFlags", layoutFlags)
	if len(data) >= channelLayoutChannelCountOffset+2 &&
		layoutFlags != channelLayoutUseDescriptions && layoutFlags != channelLayoutUseChannelBitmap {
		d.emitQuickTimeTag("AudioChannels", int(readBEUintN(data[channelLayoutChannelCountOffset:channelLayoutChannelCountOffset+2])))
	}
}

// decodeWave parses the wave (sound data format) box inside audio sample entries.
// Extracts PurchaseFileFormat from the frma (original format) sub-box.
func (d *videoDecoderMP4) decodeWave(waveStart int64, waveSize uint64) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/audio/wave"))
	defer restore()

	waveEnd := boxEnd(waveStart, waveSize)
	for d.pos()+8 <= waveEnd {
		subStart := d.pos()
		subSize, subType, isEOF := d.readBoxHeader()
		if isEOF || subSize < 8 {
			break
		}
		if subType.String() == "frma" && subSize >= 12 {
			format := d.readFourCC()
			if d.opts.Sources.Has(QUICKTIME) {
				d.emitQuickTimeTag("PurchaseFileFormat", format.String())
			}
		}
		d.seekToBoxEnd(subStart, subSize)
	}
}

// decodeBtrt parses the bitrate box.
func (d *videoDecoderMP4) decodeBtrt() {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/stbl/stsd/btrt"))
	defer restore()

	bufferSize := d.read4()
	maxBitrate := d.read4()
	avgBitrate := d.read4()
	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("BufferSize", bufferSize)
		d.emitQuickTimeTag("MaxBitrate", maxBitrate)
		d.emitQuickTimeTag("AverageBitrate", avgBitrate)
	}
}

// userDataBoxHeaderSize is the smallest box header: 32-bit size plus fourcc.
const userDataBoxHeaderSize = 8

// decodeUdta iterates the user data box.
// Handles meta containers, old-style QuickTime text atoms (©xxx), vendor atoms
// (Pentax TAGS, GoPro, Canon strings), and UUID boxes.
func (d *videoDecoderMP4) decodeUdta(udtaStart int64, udtaSize uint64) {
	restore := d.withQuickTimeNamespace("moov/udta")
	defer restore()

	udtaEnd := boxEnd(udtaStart, udtaSize)
	// A user data list may end with a 32-bit zero terminator (Canon writes
	// one), so stop when no full box header fits; reading one would run past
	// the end of the file when udta is the last box.
	for udtaEnd-d.pos() >= userDataBoxHeaderSize {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		boxTypeStr := boxType.String()
		switch {
		case boxTypeStr == "meta":
			d.decodeMeta(startPos, boxSize, "moov/udta/meta")
		case boxTypeStr == "TAGS":
			if d.opts.Sources.Has(VENDOR) {
				dataLen := int(boxSize) - 8
				if dataLen > 0 && dataLen < 1024*1024 {
					data := d.readBytes(dataLen)
					d.decodePentaxTAGS(data)
				}
			}
		case boxTypeStr == "FIRM":
			if d.opts.Sources.Has(VENDOR) {
				d.decodeGoProStringBox("GoPro/moov/udta/FIRM", "FirmwareVersion", int(boxSize)-8)
			}
		case boxTypeStr == "LENS":
			if d.opts.Sources.Has(VENDOR) {
				d.decodeGoProStringBox("GoPro/moov/udta/LENS", "LensSerialNumber", int(boxSize)-8)
			}
		case boxTypeStr == "CAME":
			if d.opts.Sources.Has(VENDOR) {
				d.decodeGoProHexBox("GoPro/moov/udta/CAME", "SerialNumberHash", int(boxSize)-8)
			}
		case boxTypeStr == "MUID":
			if d.opts.Sources.Has(VENDOR) {
				d.decodeGoProHexBox("GoPro/moov/udta/MUID", "MediaUID", int(boxSize)-8)
			}
		case boxTypeStr == "GPMF":
			if d.opts.Sources.Has(VENDOR) {
				dataLen := int(boxSize) - 8
				if dataLen > 0 && dataLen < 1024*1024 {
					d.decodeGoProGPMF(d.readBytes(dataLen))
				}
			}
		case canonUserDataTags[boxTypeStr] != "":
			if d.opts.Sources.Has(VENDOR) {
				d.decodeCanonUserDataString(boxTypeStr, int(boxSize)-8)
			}
		case boxTypeStr == "uuid":
			d.decodeUUID(startPos, boxSize)
		case len(boxTypeStr) > 0 && boxTypeStr[0] == '\xa9':
			// Old-style QuickTime text atom: 2-byte text_size, 2-byte language, then text.
			// These appear in udta with types like ©fmt, ©inf, etc.
			if d.opts.Sources.Has(QUICKTIME) {
				dataLen := int(boxSize) - 8
				if dataLen >= 4 {
					textSize := int(d.read2())
					_ = d.read2() // language code
					if textSize > 0 && textSize <= dataLen-4 {
						text := decodeQuickTimeUserDataText(d.readBytes(textSize))
						tagName := ilstAtomToTagName(boxTypeStr)
						if tagName != "" {
							d.emitQuickTimeTag(tagName, text)
						}
					}
				}
			}
		}

		d.seekToBoxEnd(startPos, boxSize)
	}
}

// decodeMeta parses the metadata container box (FullBox: has version+flags).
func (d *videoDecoderMP4) decodeMeta(metaStart int64, metaSize uint64, metaPath string) {
	// The meta box is supposed to be a FullBox (4 bytes version+flags), but some
	// encoders omit the FullBox header. Detect by peeking at the first 8 bytes:
	// if they form a valid box header (reasonable size + ASCII fourcc), skip the
	// FullBox header; otherwise consume 4 bytes as version+flags.
	if d.canSeek {
		peekPos := d.pos()
		firstFour := d.read4()
		nextFour := d.readFourCC()
		d.seek(peekPos)

		isValidBox := firstFour > 0 && firstFour < uint32(metaSize) && isASCIIFourCC(nextFour)
		if !isValidBox {
			_ = d.readBytes(4) // Standard FullBox — consume version+flags.
		}
	} else {
		// Non-seekable: assume FullBox (most common case).
		_ = d.readBytes(4)
	}

	metaEnd := boxEnd(metaStart, metaSize)

	// Track the handler type and keys for mdta-style metadata.
	var handlerType string
	var keysTable []string

	for d.pos() < metaEnd {
		startPos := d.pos()
		boxSize, boxType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}

		switch boxType.String() {
		case "hdlr":
			handlerType = d.decodeMetaHdlrReturn(startPos, boxSize, metaPath+"/hdlr")
		case "keys":
			keysTable = d.decodeKeysBox(startPos, boxSize)
		case "ilst":
			if d.opts.Sources.Has(QUICKTIME) {
				if handlerType == "mdta" && len(keysTable) > 0 {
					d.decodeIlstMdta(startPos, boxSize, keysTable, metaPath+"/keys")
				} else {
					d.decodeIlst(startPos, boxSize, metaPath+"/ilst")
				}
			}
		case "idat":
			idatSize := boxSize - uint64(d.pos()-startPos)
			shouldScanNRTMIDAT := handlerType == "nrtm" &&
				d.opts.Sources.Has(VENDOR) &&
				idatSize > 0 &&
				idatSize < maxSonyNRTMIDATScan
			// Sony NRTM XML may be embedded in idat within the meta box.
			if shouldScanNRTMIDAT {
				data := d.readBytes(int(idatSize))
				if len(data) > 0 {
					xmlData := scanForXMLInMeta(data)
					if xmlData != nil {
						d.decodeSonyNRTM(bytes.NewReader(xmlData), "Sony/"+metaPath+"/nrtm")
					}
				}
			}
		case "xml ":
			// XML sub-box (FullBox): version+flags(4) + XML data.
			if handlerType == "nrtm" && d.opts.Sources.Has(VENDOR) {
				_ = d.readBytes(4) // version + flags
				dataLen := int(boxSize) - 12
				if dataLen > 0 && dataLen < 1024*1024 {
					data := d.readBytes(dataLen)
					xmlData := scanForXMLInMeta(data)
					if xmlData != nil {
						d.decodeSonyNRTM(bytes.NewReader(xmlData), "Sony/"+metaPath+"/nrtm")
					}
				}
			}
		}

		d.seekToBoxEnd(startPos, boxSize)
	}
}

// decodeMetaHdlrReturn parses the handler box inside meta and returns the handler type.
func (d *videoDecoderMP4) decodeMetaHdlrReturn(hdlrStart int64, hdlrSize uint64, namespace string) string {
	restore := d.withQuickTimeNamespace(namespace)
	defer restore()

	_ = d.readBytes(4) // version + flags
	_ = d.read4()      // pre_defined
	handlerType := d.readFourCC()

	// Read vendor ID (first 4 bytes of reserved).
	vendorID := d.readFourCC()
	_ = d.readBytes(8) // remaining reserved

	// Read handler description (name) — rest of box is a null-terminated string.
	endPos := boxEnd(hdlrStart, hdlrSize)
	nameLen := endPos - d.pos()
	var description string
	if nameLen > 0 && nameLen < 256 {
		nameBytes := d.readBytes(int(nameLen))
		description = handlerDescription(nameBytes)
	}

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("HandlerType", handlerType.String())
		// Only emit HandlerVendorID when it's a printable non-null FourCC.
		if isASCIIFourCC(vendorID) {
			d.emitQuickTimeTag("HandlerVendorID", vendorID.String())
		}
		if description != "" {
			d.emitQuickTimeTag("HandlerDescription", description)
		}
	}

	return handlerType.String()
}

// decodeKeysBox parses the keys box (mdta-style metadata key definitions).
// Returns a 1-indexed slice of key names (index 0 is unused).
func (d *videoDecoderMP4) decodeKeysBox(keysStart int64, keysSize uint64) []string {
	_ = d.readBytes(4) // version + flags
	entryCount := d.read4()

	if entryCount > 10000 {
		return nil // Sanity check.
	}

	// Index 0 is unused — keys are 1-indexed.
	keys := make([]string, entryCount+1)
	for i := uint32(1); i <= entryCount; i++ {
		keySize := d.read4()        // Size including this 4 bytes + namespace(4) + key string.
		namespace := d.readFourCC() // e.g., "mdta"
		_ = namespace
		nameLen := int(keySize) - 8
		if nameLen <= 0 || nameLen > 1024 {
			break
		}
		keys[i] = string(d.readBytes(nameLen))
	}
	return keys
}

// decodeIlstMdta parses an ilst box where entries reference a keys table by 1-based index.
func (d *videoDecoderMP4) decodeIlstMdta(ilstStart int64, ilstSize uint64, keys []string, namespace string) {
	restore := d.withQuickTimeNamespace(namespace)
	defer restore()

	ilstEnd := boxEnd(ilstStart, ilstSize)
	for d.pos() < ilstEnd {
		atomStart := d.pos()
		atomSize, atomType, isEOF := d.readBoxHeader()
		if isEOF {
			break
		}
		atomEnd := boxEnd(atomStart, atomSize)

		// The atom type is a big-endian uint32 index into the keys table.
		keyIndex := uint32(atomType[0])<<24 | uint32(atomType[1])<<16 | uint32(atomType[2])<<8 | uint32(atomType[3])
		if keyIndex > 0 && int(keyIndex) < len(keys) {
			keyName := keys[keyIndex]
			tagName := mdtaKeyToTagName(keyName)
			if tagName != "" {
				d.decodeIlstAtomData(atomStart, atomSize, tagName)
			}
		}

		if d.pos() < atomEnd {
			d.skip(atomEnd - d.pos())
		}
	}
}

// mdtaKeyToTagName maps a metadata item key to the exiftool tag name that
// appears in the flattened QuickTime group.
func mdtaKeyToTagName(key string) string {
	const prefix = "com.apple.quicktime."
	if len(key) > len(prefix) && key[:len(prefix)] == prefix {
		shortName := key[len(prefix):]
		if tagName, ok := freeformTagNames[shortName]; ok {
			return tagName
		}
		return ""
	}
	if tagName, ok := mdtaTagNames[key]; ok {
		return tagName
	}
	return generatedKeysTagName(strings.TrimPrefix(key, "com."))
}

// generatedKeysTagName names an unknown metadata key exactly as exiftool's
// ProcessKeys does: only "reasonable" keys (word characters, '-', '.' and
// spaces, or any run of four word characters) get a name, built by
// capitalizing the first letter and each letter after '.' or ' ', dropping
// other characters, and joining "a_B" into "aB".
func generatedKeysTagName(key string) string {
	if !reasonableKeysID(key) {
		return ""
	}
	var kept []byte
	for i := 0; i < len(key); i++ {
		if ch := key[i]; isASCIIWordByte(ch) || ch == '-' || ch == '.' || ch == ' ' {
			kept = append(kept, ch)
		}
	}
	if len(kept) > 0 {
		kept[0] = asciiUpper(kept[0])
	}

	var name []byte
	for i := 0; i < len(kept); i++ {
		if kept[i] != '.' && kept[i] != ' ' {
			name = append(name, kept[i])
			continue
		}
		for i+1 < len(kept) && (kept[i+1] == '.' || kept[i+1] == ' ') {
			i++
		}
		if i+1 < len(kept) {
			i++
			name = append(name, asciiUpper(kept[i]))
		}
	}
	for i := 0; i+1 < len(name); i++ {
		if name[i] == '_' && name[i+1] >= 'a' && name[i+1] <= 'z' {
			name[i+1] = asciiUpper(name[i+1])
		}
	}
	joined := make([]byte, 0, len(name))
	for i := 0; i < len(name); i++ {
		if name[i] == '_' && i > 0 && name[i-1] >= 'a' && name[i-1] <= 'z' &&
			i+1 < len(name) && name[i+1] >= 'A' && name[i+1] <= 'Z' {
			continue
		}
		joined = append(joined, name[i])
	}
	if len(joined) < 2 {
		return "Tag_" + string(joined)
	}
	return string(joined)
}

// reasonableKeysID reports whether exiftool would name a key: it is made only
// of word characters, '-', '.' and spaces, or it contains four word
// characters in a row.
func reasonableKeysID(key string) bool {
	plain, run := true, 0
	for i := 0; i < len(key); i++ {
		ch := key[i]
		if isASCIIWordByte(ch) {
			run++
			if run >= 4 {
				return true
			}
			continue
		}
		run = 0
		if ch != '-' && ch != '.' && ch != ' ' {
			plain = false
		}
	}
	return plain && key != ""
}

func isASCIIWordByte(ch byte) bool {
	return ch == '_' || ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
}

func asciiUpper(ch byte) byte {
	if ch >= 'a' && ch <= 'z' {
		return ch - 'a' + 'A'
	}
	return ch
}

// decodeUUID handles UUID extended-type boxes for supported vendor metadata
// families.
func (d *videoDecoderMP4) decodeUUID(startPos int64, boxSize uint64) {
	// The UUID is the first 16 bytes after the standard 8-byte box header.
	var uuid [16]byte
	d.readBytesInto(uuid[:])

	// Remaining data length = box size - 8 (header) - 16 (UUID).
	dataLen := int64(boxSize) - 24
	if dataLen <= 0 {
		return
	}

	switch uuid {
	case profUUID:
		if d.opts.Sources.Has(VENDOR) {
			d.decodePROFUUID(dataLen)
		}
	case usmtUUID:
		if d.opts.Sources.Has(VENDOR) {
			d.decodeUSMTUUID(dataLen)
		}
	default:
		// Unknown UUID — silently skip.
	}
}

// emitQuickTimeTag sends a QuickTime source tag via the centralized emitTag.
func (d *videoDecoderMP4) emitQuickTimeTag(name string, value any) {
	// Convert GPSCoordinates from ISO6709 to exiftool's space-separated decimal format.
	if name == "GPSCoordinates" {
		if s, ok := value.(string); ok {
			value = formatISO6709ForExiftool(s)
		}
	}
	// Convert ISO 8601 date strings to exiftool format (YYYY:MM:DD HH:MM:SS±HH:MM).
	if name == "CreationDate" || name == "ContentCreateDate" {
		if s, ok := value.(string); ok {
			if converted := formatVideoMetadataTimeForExiftool(s); converted != "" {
				value = converted
			}
		}
	}
	namespace := d.quickTimeNamespace
	if namespace == "" {
		namespace = "QuickTime"
	}
	d.emitTag(TagInfo{
		Source:    QUICKTIME,
		Tag:       name,
		Namespace: namespace,
		Value:     value,
	})
}

// quickTimeToTime converts a QuickTime timestamp (seconds since 1904-01-01) to time.Time.
func quickTimeToTime(qtTime uint64) time.Time {
	if qtTime == 0 {
		return time.Time{}
	}
	unixSeconds := int64(qtTime) - quickTimeEpochOffset
	return time.Unix(unixSeconds, 0).UTC()
}

// durationSeconds converts a duration in timescale units to a float64 seconds value.
func durationSeconds(duration uint64, timescale uint32) float64 {
	if timescale == 0 {
		return 0
	}
	return float64(duration) / float64(timescale)
}

// fixedPoint1616ToInt converts a 16.16 fixed-point value to an integer.
func fixedPoint1616ToInt(v uint32) int {
	return int(v >> 16)
}

// fixedPoint88ToFloat converts an 8.8 fixed-point value to float64.
func fixedPoint88ToFloat(v uint16) float64 {
	return float64(v) / 256.0
}

// matrixToRotation extracts rotation degrees from a transformation matrix.
// The matrix is [a b u c d v x y w] in 16.16 fixed point (u,v,w are 2.30).
func matrixToRotation(m [9]int32) int {
	a := m[0]
	b := m[1]
	c := m[3]
	d := m[4]

	// Standard rotation matrices (16.16 fixed point where 1.0 = 0x10000):
	switch {
	case a == 0x10000 && b == 0 && c == 0 && d == 0x10000:
		return 0 // Identity
	case a == 0 && b == 0x10000 && c == -0x10000 && d == 0:
		return 90
	case a == -0x10000 && b == 0 && c == 0 && d == -0x10000:
		return 180
	case a == 0 && b == -0x10000 && c == 0x10000 && d == 0:
		return 270
	default:
		return 0
	}
}

// formatMatrix formats a 3x3 matrix as a space-delimited string matching exiftool.
// Elements [0..5] are 16.16 fixed point (>>16 for integer).
// Elements [6..8] are 2.30 fixed point (>>30 for integer).
func formatMatrix(m [9]int32) string {
	return fmt.Sprintf("%d %d %d %d %d %d %d %d %d",
		m[0]>>16, m[1]>>16, m[2]>>16,
		m[3]>>16, m[4]>>16, m[5]>>16,
		m[6]>>30, m[7]>>30, m[8]>>30,
	)
}

// decodeISO639 decodes a packed ISO-639-2/T language code.
func decodeISO639(packed uint16) string {
	// Each character is 5 bits, offset by 0x60.
	c1 := byte((packed>>10)&0x1F) + 0x60
	c2 := byte((packed>>5)&0x1F) + 0x60
	c3 := byte(packed&0x1F) + 0x60

	s := string([]byte{c1, c2, c3})
	if s == "\x60\x60\x60" {
		return "und" // undetermined
	}
	return s
}

func quickTimeMediaLanguageValue(langCode uint16) (any, bool) {
	if langCode == 0 {
		return nil, false
	}
	if langCode == 0x7fff {
		return int(langCode), true
	}

	lang := decodeISO639(langCode)
	if lang == "" {
		return nil, false
	}
	return lang, true
}

// isASCIIFourCC returns true if all 4 bytes are printable ASCII (0x20-0x7E).
func isASCIIFourCC(fcc fourCC) bool {
	for _, b := range fcc {
		if b < 0x20 || b > 0x7E {
			return false
		}
	}
	return true
}

// decodePROFUUID parses the Sony XAVC UUID-PROF box containing file, video,
// and audio profile sub-boxes (FPRF, VPRF, APRF).
func (d *videoDecoderMP4) decodePROFUUID(dataLen int64) {
	restore := d.withQuickTimeNamespace("Sony/uuid/PROF")
	defer restore()

	endPos := d.pos() + dataLen
	_ = d.read4() // version
	_ = d.read4() // profile count

	for d.pos()+8 <= endPos {
		subStart := d.pos()
		subSize, subType, isEOF := d.readBoxHeader()
		if isEOF || subSize < 8 {
			break
		}

		switch subType.String() {
		case "FPRF":
			d.decodeFPRF()
		case "VPRF":
			d.decodeVPRF()
		case "APRF":
			d.decodeAPRF()
		}

		d.seekToBoxEnd(subStart, subSize)
	}
}

// decodeFPRF parses the file profile sub-box of UUID-PROF.
func (d *videoDecoderMP4) decodeFPRF() {
	_ = d.read4() // version
	flags := d.read4()
	_ = d.read4() // reserved
	d.emitVendorTag("Sony/uuid/PROF", "FileFunctionFlags", flags)
}

// decodeVPRF parses the video profile sub-box of UUID-PROF.
// Layout: version(4) + trackID(4) + codec(4) + unknown(4) + attributes(4) +
// avgBitrate(4) + maxBitrate(4) + avgFrameRate(4) + maxFrameRate(4) +
// size(2+2) + pixelAspect(2+2).
func (d *videoDecoderMP4) decodeVPRF() {
	_ = d.read4() // version
	trackID := d.read4()
	codec := d.readFourCC()
	_ = d.read4() // codec info (unknown)
	attributes := d.read4()
	avgBitrate := d.read4()
	maxBitrate := d.read4()
	avgFrameRateFixed := d.read4()
	maxFrameRateFixed := d.read4()

	// VideoSize: 2 × uint16 packed in 4 bytes.
	w := d.read2()
	h := d.read2()
	// PixelAspectRatio: 2 × uint16.
	parH := d.read2()
	parV := d.read2()

	d.emitVendorTag("Sony/uuid/PROF", "VideoTrackID", trackID)
	d.emitVendorTag("Sony/uuid/PROF", "VideoCodec", codec.String())
	d.emitVendorTag("Sony/uuid/PROF", "VideoAttributes", attributes)
	// Bitrates are stored in kbps; exiftool multiplies by 1000 for bps.
	d.emitVendorTag("Sony/uuid/PROF", "VideoAvgBitrate", int(avgBitrate)*1000)
	d.emitVendorTag("Sony/uuid/PROF", "VideoMaxBitrate", int(maxBitrate)*1000)
	// Frame rates are fixed-point 16.16.
	d.emitVendorTag("Sony/uuid/PROF", "VideoAvgFrameRate", float64(avgFrameRateFixed)/65536.0)
	d.emitVendorTag("Sony/uuid/PROF", "VideoMaxFrameRate", float64(maxFrameRateFixed)/65536.0)
	d.emitVendorTag("Sony/uuid/PROF", "VideoSize", fmt.Sprintf("%d %d", w, h))
	d.emitVendorTag("Sony/uuid/PROF", "PixelAspectRatio", fmt.Sprintf("%d %d", parH, parV))
}

// decodeAPRF parses the audio profile sub-box of UUID-PROF.
func (d *videoDecoderMP4) decodeAPRF() {
	_ = d.read4() // version
	trackID := d.read4()
	codec := d.readFourCC()
	_ = d.read4() // codec info (unknown)
	attributes := d.read4()
	avgBitrate := d.read4()
	maxBitrate := d.read4()
	sampleRate := d.read4()
	channels := d.read4()

	d.emitVendorTag("Sony/uuid/PROF", "AudioTrackID", trackID)
	d.emitVendorTag("Sony/uuid/PROF", "AudioCodec", codec.String())
	d.emitVendorTag("Sony/uuid/PROF", "AudioAttributes", attributes)
	d.emitVendorTag("Sony/uuid/PROF", "AudioAvgBitrate", int(avgBitrate)*1000)
	d.emitVendorTag("Sony/uuid/PROF", "AudioMaxBitrate", int(maxBitrate)*1000)
	d.emitVendorTag("Sony/uuid/PROF", "AudioSampleRate", sampleRate)
	d.emitVendorTag("Sony/uuid/PROF", "AudioChannels", channels)
}

// decodeUSMTUUID parses the Sony UUID-USMT box containing MTDT metadata entries.
func (d *videoDecoderMP4) decodeUSMTUUID(dataLen int64) {
	restore := d.withQuickTimeNamespace("Sony/uuid/USMT")
	defer restore()

	endPos := d.pos() + dataLen
	for d.pos()+8 <= endPos {
		subStart := d.pos()
		subSize, subType, isEOF := d.readBoxHeader()
		if isEOF || subSize < 8 {
			break
		}
		if subType.String() == "MTDT" {
			d.decodeMTDT(int(subSize) - 8)
		}
		d.seekToBoxEnd(subStart, subSize)
	}
}

// decodeMTDT parses a Sony MTDT (MetaData) box.
// Format: entry_count(2), per entry: data_size(2) + data_type(4) + language(2) + encoding(2) + data(N).
func (d *videoDecoderMP4) decodeMTDT(payloadLen int) {
	if payloadLen < 2 {
		return
	}
	entryCount := d.read2()
	for i := 0; i < int(entryCount); i++ {
		dataSize := d.read2()
		if dataSize < 10 {
			break
		}
		dataType := d.read4()
		_ = d.read2() // language
		_ = d.read2() // encoding (1=UTF-16BE, 0=binary)

		valueLen := int(dataSize) - 10
		if valueLen <= 0 {
			continue
		}

		switch dataType {
		case 0x000a:
			// TrackProperty: 8 bytes — uint32 + uint16 + uint16 (space-separated).
			if valueLen >= 8 {
				propData := d.readBytes(8)
				d.emitVendorTag("Sony/uuid/USMT", "TrackProperty", fmt.Sprintf("%d %d %d",
					binary.BigEndian.Uint32(propData[0:4]),
					binary.BigEndian.Uint16(propData[4:6]),
					binary.BigEndian.Uint16(propData[6:8])))
				if valueLen > 8 {
					d.skip(int64(valueLen - 8))
				}
			} else {
				d.skip(int64(valueLen))
			}
		case 0x000b:
			// TimeZone: 2-byte signed integer (minutes offset from UTC).
			if valueLen >= 2 {
				tz := int16(d.read2())
				d.emitVendorTag("Sony/uuid/USMT", "TimeZone", int(tz))
				if valueLen > 2 {
					d.skip(int64(valueLen - 2))
				}
			} else {
				d.skip(int64(valueLen))
			}
		default:
			d.skip(int64(valueLen))
		}
	}
}

// decodeTref iterates the track reference box, handling cdsc (content describes).
func (d *videoDecoderMP4) decodeTref(trefStart int64, trefSize uint64) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/tref"))
	defer restore()

	trefEnd := boxEnd(trefStart, trefSize)
	for d.pos() < trefEnd {
		subStart := d.pos()
		subSize, subType, isEOF := d.readBoxHeader()
		if isEOF || subSize < 8 {
			break
		}
		switch subType.String() {
		case "cdsc":
			// cdsc contains one or more track IDs that this track describes.
			if subSize >= 12 {
				trackID := d.read4()
				if d.opts.Sources.Has(QUICKTIME) {
					d.emitQuickTimeTag("ContentDescribes", trackID)
				}
			}
		case "tmcd":
			if subSize >= 12 && d.opts.Sources.Has(QUICKTIME) {
				d.emitQuickTimeTag("TimecodeTrack", d.read4())
			}
		}
		d.seekToBoxEnd(subStart, subSize)
	}
}

// decodeGmhd parses the generic media header container (QuickTime-specific).
func (d *videoDecoderMP4) decodeGmhd(gmhdStart int64, gmhdSize uint64) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/gmhd"))
	defer restore()

	gmhdEnd := boxEnd(gmhdStart, gmhdSize)
	for d.pos() < gmhdEnd {
		subStart := d.pos()
		subSize, subType, isEOF := d.readBoxHeader()
		if isEOF || subSize < 8 {
			break
		}
		switch subType.String() {
		case "gmin":
			d.decodeGmin()
		case "tmcd":
			d.decodeTmcdMediaInfo(subStart, subSize)
		}
		d.seekToBoxEnd(subStart, subSize)
	}
}

// decodeGmin parses the generic media information header (gmin) box.
func (d *videoDecoderMP4) decodeGmin() {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/gmhd/gmin"))
	defer restore()

	version := d.read1()
	flags := d.readBytes(3)
	graphicsMode := d.read2()
	r := d.read2()
	g := d.read2()
	b := d.read2()
	balance := d.read2()
	_ = d.read2() // reserved

	if d.opts.Sources.Has(QUICKTIME) {
		d.emitQuickTimeTag("GenMediaVersion", int(version))
		d.emitQuickTimeTag("GenFlags", fmt.Sprintf("%d %d %d", flags[0], flags[1], flags[2]))
		d.emitQuickTimeTag("GenGraphicsMode", int(graphicsMode))
		d.emitQuickTimeTag("GenOpColor", fmt.Sprintf("%d %d %d", r, g, b))
		d.emitQuickTimeTag("GenBalance", fixedPoint88ToFloat(balance))
	}
}

// decodeTmcdMediaInfo parses the QuickTime timecode media-info container.
func (d *videoDecoderMP4) decodeTmcdMediaInfo(tmcdStart int64, tmcdSize uint64) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/gmhd/tmcd"))
	defer restore()

	tmcdEnd := boxEnd(tmcdStart, tmcdSize)
	for d.pos() < tmcdEnd {
		subStart := d.pos()
		subSize, subType, isEOF := d.readBoxHeader()
		if isEOF || subSize < 8 {
			break
		}
		if subType.String() == "tcmi" {
			d.decodeTcmi(int(subSize) - 8)
		}
		d.seekToBoxEnd(subStart, subSize)
	}
}

// decodeTcmi parses the timecode media-info payload for font and color fields.
func (d *videoDecoderMP4) decodeTcmi(payloadLen int) {
	restore := d.withQuickTimeNamespace(d.trackNamespace("moov/trak/mdia/minf/gmhd/tmcd/tcmi"))
	defer restore()

	if payloadLen < 25 {
		d.skip(int64(payloadLen))
		return
	}

	_ = d.read4() // reserved
	textFont := d.read2()
	textFace := d.read2()
	textSize := d.read2()
	_ = d.read2() // reserved
	textR := d.read2()
	textG := d.read2()
	textB := d.read2()
	bgR := d.read2()
	bgG := d.read2()
	bgB := d.read2()
	fontNameLen := int(d.read1())

	fontName := ""
	if remaining := payloadLen - 25; fontNameLen > 0 && remaining > 0 {
		if fontNameLen > remaining {
			fontNameLen = remaining
		}
		fontName = sanitizeMetadataString(string(d.readBytes(fontNameLen)))
		remaining -= fontNameLen
		if remaining > 0 {
			d.skip(int64(remaining))
		}
	} else if payloadLen > 25 {
		d.skip(int64(payloadLen - 25))
	}

	if !d.opts.Sources.Has(QUICKTIME) {
		return
	}
	d.emitQuickTimeTag("TextFont", int(textFont))
	d.emitQuickTimeTag("TextFace", int(textFace))
	d.emitQuickTimeTag("TextSize", int(textSize))
	d.emitQuickTimeTag("TextColor", fmt.Sprintf("%d %d %d", textR, textG, textB))
	d.emitQuickTimeTag("BackgroundColor", fmt.Sprintf("%d %d %d", bgR, bgG, bgB))
	// exiftool reports a zero-length font name as an empty FontName.
	d.emitQuickTimeTag("FontName", fontName)
}
