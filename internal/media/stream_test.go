package media

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/pion/rtp"
)

// minAudioData returns PCM data with exactly n frames of silence.
func minAudioData(frames int) []byte {
	return make([]byte, frames*frameSize)
}

func TestNewUDPStream_implementsStream(t *testing.T) {
	_ = NewUDPStream("127.0.0.1:9000", CodecPCMU, minAudioData(10))
}

func TestUDPStream_stopOnContextCancel(t *testing.T) {
	ln, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	addr := ln.LocalAddr().String()
	data := minAudioData(100)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		s := NewUDPStream(addr, CodecPCMU, data)
		done <- s.Run(ctx)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run returned unexpected error: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Run did not stop after context cancel")
	}
}

func TestUDPStream_sendsRTPPackets(t *testing.T) {
	ln, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	addr := ln.LocalAddr().String()
	data := minAudioData(20)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	go func() {
		s := NewUDPStream(addr, CodecPCMU, data)
		_ = s.Run(ctx)
	}()

	// Collect a few packets.
	var packets []*rtp.Packet
	_ = ln.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	buf := make([]byte, 1500)
	for {
		n, _, err := ln.ReadFrom(buf)
		if err != nil {
			break
		}
		pkt := &rtp.Packet{}
		if err := pkt.Unmarshal(buf[:n]); err != nil {
			t.Errorf("received invalid RTP packet: %v", err)
			continue
		}
		packets = append(packets, pkt)
	}

	if len(packets) == 0 {
		t.Fatal("no RTP packets received")
	}

	// Verify payload type and sequence monotonicity.
	for i, pkt := range packets {
		if pkt.PayloadType != CodecPCMU.PayloadType() {
			t.Errorf("packet %d: unexpected payload type %d", i, pkt.PayloadType)
		}
		if len(pkt.Payload) != frameSize {
			t.Errorf("packet %d: unexpected payload size %d", i, len(pkt.Payload))
		}
	}
	for i := 1; i < len(packets); i++ {
		if packets[i].SequenceNumber != packets[i-1].SequenceNumber+1 {
			t.Errorf("sequence gap between packet %d and %d", i-1, i)
		}
	}
}

func TestUDPStream_loopsAudio(t *testing.T) {
	// Only 1 frame of data - stream must loop rather than stop.
	ln, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	addr := ln.LocalAddr().String()
	data := minAudioData(1) // exactly one frame

	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()

	go func() {
		s := NewUDPStream(addr, CodecPCMU, data)
		_ = s.Run(ctx)
	}()

	count := 0
	_ = ln.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	buf := make([]byte, 1500)
	for {
		_, _, err := ln.ReadFrom(buf)
		if err != nil {
			break
		}
		count++
	}

	// In 80ms we expect ~4 packets (one per 20ms), confirming loop.
	if count < 2 {
		t.Errorf("expected at least 2 looped packets, got %d", count)
	}
}

func TestUDPStream_tooShortData(t *testing.T) {
	ln, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	addr := ln.LocalAddr().String()
	data := make([]byte, frameSize-1) // one byte short

	s := NewUDPStream(addr, CodecPCMU, data)
	err = s.Run(context.Background())
	if err == nil {
		t.Fatal("expected error for too-short data, got nil")
	}
}

func TestPayloadMap_NewStream_ValidCodec(t *testing.T) {
	pm := PayloadMap{CodecPCMU: minAudioData(10)}
	s, err := pm.NewStream("127.0.0.1:9000", CodecPCMU)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s == nil {
		t.Fatal("expected non-nil stream")
	}
}

func TestPayloadMap_NewStream_MissingCodec(t *testing.T) {
	pm := PayloadMap{}
	_, err := pm.NewStream("127.0.0.1:9000", CodecPCMU)
	if err == nil {
		t.Fatal("expected error for codec not in PayloadMap")
	}
}

func TestUDPStream_dialError(t *testing.T) {
	s := NewUDPStream("256.0.0.1:9999", CodecPCMU, minAudioData(10))
	err := s.Run(context.Background())
	if err == nil {
		t.Fatal("expected dial error for invalid address")
	}
}

func TestUDPStream_pcmaPayloadType(t *testing.T) {
	ln, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()

	addr := ln.LocalAddr().String()
	data := minAudioData(10)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	go func() {
		s := NewUDPStream(addr, CodecPCMA, data)
		_ = s.Run(ctx)
	}()

	_ = ln.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	buf := make([]byte, 1500)
	n, _, err := ln.ReadFrom(buf)
	if err != nil {
		t.Fatal("no packet received")
	}
	pkt := &rtp.Packet{}
	if err := pkt.Unmarshal(buf[:n]); err != nil {
		t.Fatal(err)
	}
	if pkt.PayloadType != CodecPCMA.PayloadType() {
		t.Errorf("expected payload type %d (PCMA), got %d", CodecPCMA.PayloadType(), pkt.PayloadType)
	}
}
