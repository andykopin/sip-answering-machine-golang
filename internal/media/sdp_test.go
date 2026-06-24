package media

import (
	"errors"
	"strings"
	"testing"

	"github.com/pion/sdp/v3"
)

var sampleOffer = []byte(`v=0
o=- 12345 1 IN IP4 192.168.1.1
s=Test
c=IN IP4 192.168.1.1
t=0 0
m=audio 49170 RTP/AVP 0 8
a=rtpmap:0 PCMU/8000
a=rtpmap:8 PCMA/8000
a=sendrecv
`)

func TestParseOffer_Valid(t *testing.T) {
	offer, err := ParseOffer(sampleOffer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if offer == nil {
		t.Fatal("expected non-nil offer")
	}
	if offer.Version != 0 {
		t.Errorf("expected version 0, got %d", offer.Version)
	}
	if offer.ConnectionInformation == nil {
		t.Fatal("expected connection information")
	}
	if offer.ConnectionInformation.Address.Address != "192.168.1.1" {
		t.Errorf("expected address 192.168.1.1, got %s", offer.ConnectionInformation.Address.Address)
	}
	if len(offer.MediaDescriptions) != 1 {
		t.Fatalf("expected 1 media description, got %d", len(offer.MediaDescriptions))
	}
}

func TestParseOffer_Invalid(t *testing.T) {
	_, err := ParseOffer([]byte("not valid sdp"))
	if err == nil {
		t.Fatal("expected error for invalid SDP")
	}
}

func TestParseOffer_Empty(t *testing.T) {
	// pion/sdp accepts empty input without error; verify we get a zero-value struct back
	offer, err := ParseOffer([]byte(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if offer == nil {
		t.Fatal("expected non-nil offer")
	}
	if len(offer.MediaDescriptions) != 0 {
		t.Errorf("expected no media descriptions for empty SDP, got %d", len(offer.MediaDescriptions))
	}
}

func makeOffer(ip string, formats []string) *sdp.SessionDescription {
	return &sdp.SessionDescription{
		Version: 0,
		Origin: sdp.Origin{
			Username:       "-",
			NetworkType:    "IN",
			AddressType:    "IP4",
			UnicastAddress: ip,
		},
		SessionName: "Test",
		ConnectionInformation: &sdp.ConnectionInformation{
			NetworkType: "IN",
			AddressType: "IP4",
			Address:     &sdp.Address{Address: ip},
		},
		TimeDescriptions: []sdp.TimeDescription{
			{Timing: sdp.Timing{StartTime: 0, StopTime: 0}},
		},
		MediaDescriptions: []*sdp.MediaDescription{
			{
				MediaName: sdp.MediaName{
					Media:   "audio",
					Port:    sdp.RangedPort{Value: 49170},
					Protos:  []string{"RTP", "AVP"},
					Formats: formats,
				},
			},
		},
	}
}

func TestBuildAnswer_PrefersPCMU(t *testing.T) {
	offer := makeOffer("192.168.1.100", []string{"0", "8"})
	raw, err := BuildAnswer(offer, "0", "0 PCMU/8000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var answer sdp.SessionDescription
	if err := answer.Unmarshal(raw); err != nil {
		t.Fatalf("failed to parse generated answer: %v", err)
	}

	if answer.ConnectionInformation == nil {
		t.Fatal("expected connection information")
	}
	if answer.ConnectionInformation.Address.Address != "192.168.1.100" {
		t.Errorf("expected address 192.168.1.100, got %s", answer.ConnectionInformation.Address.Address)
	}
	if len(answer.MediaDescriptions) != 1 {
		t.Fatalf("expected 1 media description, got %d", len(answer.MediaDescriptions))
	}
	m := answer.MediaDescriptions[0]
	if len(m.MediaName.Formats) != 1 || m.MediaName.Formats[0] != "0" {
		t.Errorf("expected format [0] (PCMU), got %v", m.MediaName.Formats)
	}
	if !strings.Contains(string(raw), "PCMU/8000") {
		t.Error("expected PCMU/8000 in answer")
	}
	if strings.Contains(string(raw), "PCMA") {
		t.Error("unexpected PCMA in answer when PCMU is available")
	}
}

func TestBuildAnswer_FallbackToPCMA(t *testing.T) {
	offer := makeOffer("10.0.0.1", []string{"8"})
	raw, err := BuildAnswer(offer, "8", "8 PCMA/8000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var answer sdp.SessionDescription
	if err := answer.Unmarshal(raw); err != nil {
		t.Fatalf("failed to parse generated answer: %v", err)
	}

	m := answer.MediaDescriptions[0]
	if len(m.MediaName.Formats) != 1 || m.MediaName.Formats[0] != "8" {
		t.Errorf("expected format [8] (PCMA), got %v", m.MediaName.Formats)
	}
	if !strings.Contains(string(raw), "PCMA/8000") {
		t.Error("expected PCMA/8000 in answer")
	}
}

func TestSelectCodec_NoSupportedCodec(t *testing.T) {
	offer := makeOffer("10.0.0.1", []string{"9", "18"}) // G722, G729 — not supported
	_, _, err := SelectCodec(offer)
	if !errors.Is(err, ErrNoSupportedCodec) {
		t.Errorf("expected ErrNoSupportedCodec, got %v", err)
	}
}

func TestSelectCodec_PrefersPCMU(t *testing.T) {
	offer := makeOffer("10.0.0.1", []string{"0", "8"})
	pt, rtpmap, err := SelectCodec(offer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pt != "0" || rtpmap != "0 PCMU/8000" {
		t.Errorf("expected PCMU, got pt=%s rtpmap=%s", pt, rtpmap)
	}
}

func TestSelectCodec_FallbackPCMA(t *testing.T) {
	offer := makeOffer("10.0.0.1", []string{"8"})
	pt, rtpmap, err := SelectCodec(offer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pt != "8" || rtpmap != "8 PCMA/8000" {
		t.Errorf("expected PCMA, got pt=%s rtpmap=%s", pt, rtpmap)
	}
}

func TestBuildAnswer_NoConnectionInfo(t *testing.T) {
	offer := &sdp.SessionDescription{
		MediaDescriptions: []*sdp.MediaDescription{
			{
				MediaName: sdp.MediaName{
					Media:   "audio",
					Protos:  []string{"RTP", "AVP"},
					Formats: []string{"0"},
				},
			},
		},
	}
	raw, err := BuildAnswer(offer, "0", "0 PCMU/8000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(raw), "127.0.0.1") {
		t.Errorf("expected fallback to 127.0.0.1, got:\n%s", string(raw))
	}
}

func TestBuildAnswer_SendrecvPresent(t *testing.T) {
	offer := makeOffer("10.0.0.1", []string{"0"})
	raw, err := BuildAnswer(offer, "0", "0 PCMU/8000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(raw), "sendrecv") {
		t.Error("expected sendrecv attribute in answer")
	}
}

func TestSelectCodec_NonAudioMedia(t *testing.T) {
	offer := &sdp.SessionDescription{
		MediaDescriptions: []*sdp.MediaDescription{
			{
				MediaName: sdp.MediaName{
					Media:   "video",
					Formats: []string{"96"},
				},
			},
		},
	}
	_, _, err := SelectCodec(offer)
	if !errors.Is(err, ErrNoSupportedCodec) {
		t.Errorf("expected ErrNoSupportedCodec for non-audio media, got %v", err)
	}
}

func TestExtractRTPAddr_SessionLevel(t *testing.T) {
	offer := makeOffer("192.168.1.50", []string{"0"})
	addr, err := ExtractRTPAddr(offer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr != "192.168.1.50:49170" {
		t.Errorf("expected 192.168.1.50:49170, got %s", addr)
	}
}

func TestExtractRTPAddr_MediaLevel(t *testing.T) {
	offer := makeOffer("192.168.1.50", []string{"0"})
	offer.MediaDescriptions[0].ConnectionInformation = &sdp.ConnectionInformation{
		NetworkType: "IN",
		AddressType: "IP4",
		Address:     &sdp.Address{Address: "10.0.0.1"},
	}
	addr, err := ExtractRTPAddr(offer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr != "10.0.0.1:49170" {
		t.Errorf("expected 10.0.0.1:49170 (media-level), got %s", addr)
	}
}

func TestExtractRTPAddr_NoAudioMedia(t *testing.T) {
	offer := &sdp.SessionDescription{
		MediaDescriptions: []*sdp.MediaDescription{
			{
				MediaName: sdp.MediaName{
					Media:   "video",
					Formats: []string{"96"},
				},
			},
		},
	}
	_, err := ExtractRTPAddr(offer)
	if err == nil {
		t.Fatal("expected error when no audio media")
	}
}

func TestExtractRTPAddr_NoConnectionInfo(t *testing.T) {
	offer := &sdp.SessionDescription{
		ConnectionInformation: nil,
		MediaDescriptions: []*sdp.MediaDescription{
			{
				MediaName: sdp.MediaName{
					Media:   "audio",
					Port:    sdp.RangedPort{Value: 5004},
					Formats: []string{"0"},
				},
				ConnectionInformation: nil,
			},
		},
	}
	_, err := ExtractRTPAddr(offer)
	if err == nil {
		t.Fatal("expected error when no connection info present")
	}
}

func TestLogOffer_NoConnectionInfo(t *testing.T) {
	offer := &sdp.SessionDescription{
		Version: 0,
		Origin: sdp.Origin{
			Username: "test",
		},
		SessionName:           "test",
		ConnectionInformation: nil,
	}
	// Should not panic
	LogOffer(offer)
}

func TestLogOffer_WithConnectionInfo(t *testing.T) {
	offer, err := ParseOffer(sampleOffer)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should not panic
	LogOffer(offer)
}
