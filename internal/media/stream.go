package media

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net"
	"time"

	"github.com/pion/rtp"
)

const (
	frameSize   = 160 // 20ms @ 8000 Hz
	frameSizeMs = 20
)

// Stream sends audio data over RTP to a remote endpoint.
type Stream interface {
	// Run streams audio until ctx is canceled, looping data indefinitely.
	Run(ctx context.Context) error
}

// udpStream is a Stream that sends RTP packets over UDP.
type udpStream struct {
	targetAddr  string
	payloadType uint8
	ssrc        uint32
	data        []byte
}

// PayloadMap holds raw PCM audio data keyed by Codec.
type PayloadMap map[Codec][]byte

// NewStream creates a Stream that sends audio for the given codec to targetAddr.
// Returns an error if no payload is available for the codec.
func (p PayloadMap) NewStream(targetAddr string, codec Codec) (Stream, error) {
	data, ok := p[codec]
	if !ok {
		return nil, fmt.Errorf("no payload for codec %s", codec)
	}
	return NewUDPStream(targetAddr, codec, data), nil
}

// NewUDPStream creates a Stream that sends data as RTP packets over UDP to
// targetAddr. data is looped indefinitely until ctx is cancelled.
func NewUDPStream(targetAddr string, codec Codec, data []byte) Stream {
	return &udpStream{
		targetAddr:  targetAddr,
		payloadType: codec.PayloadType(),
		ssrc:        rand.Uint32(),
		data:        data,
	}
}

// Run dials targetAddr and streams RTP packets until ctx is cancelled.
func (s *udpStream) Run(ctx context.Context) error {
	conn, err := net.Dial("udp", s.targetAddr)
	if err != nil {
		return fmt.Errorf("dial %s: %w", s.targetAddr, err)
	}
	defer func() { _ = conn.Close() }()

	return sendFrames(ctx, conn, s.payloadType, s.ssrc, s.data)
}

func sendFrames(ctx context.Context, conn net.Conn, payloadType uint8, ssrc uint32, data []byte) error {
	if len(data) < frameSize {
		return fmt.Errorf("audio data too short: %d bytes, need at least %d", len(data), frameSize)
	}

	var seqNum uint16
	var timestamp uint32

	ticker := time.NewTicker(frameSizeMs * time.Millisecond)
	defer ticker.Stop()

	offset := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}

		if offset+frameSize > len(data) {
			offset = 0 // loop
		}

		pkt := &rtp.Packet{
			Header: rtp.Header{
				Version:        2,
				PayloadType:    payloadType,
				SequenceNumber: seqNum,
				Timestamp:      timestamp,
				SSRC:           ssrc,
			},
			Payload: data[offset : offset+frameSize],
		}

		buf, err := pkt.Marshal()
		if err != nil {
			return fmt.Errorf("marshal rtp: %w", err)
		}
		if _, err = conn.Write(buf); err != nil {
			return fmt.Errorf("write udp: %w", err)
		}

		seqNum++
		timestamp += frameSize
		offset += frameSize
	}
}
