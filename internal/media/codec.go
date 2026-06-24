package media

import "strconv"

// Codec represents an RTP audio codec by its payload type string.
type Codec string

const (
	// CodecPCMU is G.711 µ-law (RTP payload type 0).
	CodecPCMU Codec = "0"
	// CodecPCMA is G.711 A-law (RTP payload type 8).
	CodecPCMA Codec = "8"
)

// PayloadType returns the numeric RTP payload type for this codec.
func (c Codec) PayloadType() uint8 {
	pt, _ := strconv.ParseUint(string(c), 10, 8)
	return uint8(pt)
}
