package videometa

import "bytes"

// canonUserDataTags maps the Canon `moov/udta` string boxes to the tag names
// exiftool's QuickTime UserData table gives them. CNTH (thumbnail), CNOP and
// CNDB are not decoded: thumbnails and embedded image metadata are non-goals
// (ADR 0009, ADR 0013) and CNDB has no exiftool definition.
var canonUserDataTags = map[string]string{
	"CNCV": "CompressorVersion",
	"CNMN": "Model",
	"CNFV": "FirmwareVersion",
}

// canonUserDataPayloadLimit bounds a Canon string box; real ones are at most
// 64 bytes, so anything larger is malformed and skipped.
const canonUserDataPayloadLimit = 1024

// decodeCanonUserDataString emits one Canon `moov/udta` string box. exiftool
// reads these with its string format: the value ends at the first NUL, which
// drops Canon's fixed-width NUL padding.
func (d *videoDecoderMP4) decodeCanonUserDataString(boxType string, payloadLen int) {
	tag := canonUserDataTags[boxType]
	if payloadLen <= 0 {
		return
	}
	if payloadLen > canonUserDataPayloadLimit {
		if d.opts.Warnf != nil {
			d.opts.Warnf("skip Canon %s box: %d-byte payload exceeds %d bytes", boxType, payloadLen, canonUserDataPayloadLimit)
		}
		return
	}

	raw := d.readBytes(payloadLen)
	if end := bytes.IndexByte(raw, 0); end >= 0 {
		raw = raw[:end]
	}
	value := dropNonPrintable(string(raw))
	if value == "" {
		return
	}
	d.emitVendorTag("Canon/moov/udta/"+boxType, tag, value)
}
