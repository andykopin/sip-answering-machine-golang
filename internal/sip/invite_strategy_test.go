package sip

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/andykopin/sip-answering-machine-golang/internal/media"
	"github.com/emiago/sipgo/sip"
	"github.com/pion/sdp/v3"
)

// mockSession records Respond calls and controls return values.
type mockSession struct {
	responds   []int // status codes sent via Respond
	respondErr error // returned from every Respond call
	byeErr     error
	state      sip.DialogState
	byeCalled  bool
	ctx        context.Context
}

func (m *mockSession) Respond(statusCode int, _ string, _ []byte, _ ...sip.Header) error {
	m.responds = append(m.responds, statusCode)
	return m.respondErr
}

func (m *mockSession) RespondSDP(_ []byte) error { return nil }

func (m *mockSession) LoadState() sip.DialogState { return m.state }

func (m *mockSession) Bye(_ context.Context) error {
	m.byeCalled = true
	return m.byeErr
}

func (m *mockSession) Context() context.Context {
	if m.ctx != nil {
		return m.ctx
	}
	return context.Background()
}

// helpers

func newInviteRequest(sdpBody []byte) *sip.Request {
	req := sip.NewRequest(sip.INVITE, sip.Uri{Host: "example.com", Port: 5060})
	if len(sdpBody) > 0 {
		req.SetBody(sdpBody)
	}
	return req
}

var validSDP = []byte(`v=0
o=- 12345 1 IN IP4 192.168.1.1
s=Test
c=IN IP4 192.168.1.1
t=0 0
m=audio 49170 RTP/AVP 0 8
a=rtpmap:0 PCMU/8000
a=rtpmap:8 PCMA/8000
a=sendrecv
`)

var pcmaOnlySDP = []byte(`v=0
o=- 12345 1 IN IP4 192.168.1.1
s=Test
c=IN IP4 192.168.1.1
t=0 0
m=audio 49170 RTP/AVP 8
a=rtpmap:8 PCMA/8000
a=sendrecv
`)

var unsupportedSDP = []byte(`v=0
o=- 12345 1 IN IP4 192.168.1.1
s=Test
c=IN IP4 192.168.1.1
t=0 0
m=audio 49170 RTP/AVP 9 18
a=rtpmap:9 G722/8000
a=rtpmap:18 G729/8000
`)

// ────────────────────────────────────────────────
// Establish tests
// ────────────────────────────────────────────────

func TestEstablish_EmptyBody(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	sess := &mockSession{}

	_, err := s.Establish(newInviteRequest(nil), sess)

	if err == nil {
		t.Fatal("expected error for empty body")
	}
	if len(sess.responds) != 1 || sess.responds[0] != sip.StatusBadRequest {
		t.Errorf("expected single 400 response, got %v", sess.responds)
	}
}

func TestEstablish_InvalidSDP(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	sess := &mockSession{}

	_, err := s.Establish(newInviteRequest([]byte("not valid sdp")), sess)

	if err == nil {
		t.Fatal("expected error for invalid SDP")
	}
	if len(sess.responds) != 1 || sess.responds[0] != sip.StatusBadRequest {
		t.Errorf("expected single 400 response, got %v", sess.responds)
	}
}

func TestEstablish_ValidSDP_SendsProvisionals(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	sess := &mockSession{}

	offer, err := s.Establish(newInviteRequest(validSDP), sess)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if offer == nil {
		t.Fatal("expected non-nil offer")
	}
	want := []int{sip.StatusTrying, sip.StatusRinging, sip.StatusSessionInProgress}
	if len(sess.responds) != len(want) {
		t.Fatalf("expected %d responses, got %d: %v", len(want), len(sess.responds), sess.responds)
	}
	for i, code := range want {
		if sess.responds[i] != code {
			t.Errorf("respond[%d]: expected %d, got %d", i, code, sess.responds[i])
		}
	}
}

func TestEstablish_TryingFails(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	sess := &mockSession{respondErr: errors.New("send error")}

	_, err := s.Establish(newInviteRequest(validSDP), sess)

	if err == nil {
		t.Fatal("expected error when Trying response fails")
	}
}

func TestEstablish_RingingFails(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	callCount := 0
	sess := &mockSession{}
	// Override: succeed on Trying (100), fail on Ringing (180).
	sess.respondErr = nil
	// Use a custom mock that fails on the second call.
	custom := &respondOnNthMock{failOn: 2}

	_, err := s.Establish(newInviteRequest(validSDP), custom)
	_ = callCount

	if err == nil {
		t.Fatal("expected error when Ringing response fails")
	}
}

func TestEstablish_SessionProgressFails(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	custom := &respondOnNthMock{failOn: 3}

	_, err := s.Establish(newInviteRequest(validSDP), custom)

	if err == nil {
		t.Fatal("expected error when Session Progress response fails")
	}
}

// respondOnNthMock fails on the Nth Respond call.
type respondOnNthMock struct {
	responds []int
	failOn   int
	n        int
	state    sip.DialogState
}

func (m *respondOnNthMock) Respond(statusCode int, _ string, _ []byte, _ ...sip.Header) error {
	m.n++
	m.responds = append(m.responds, statusCode)
	if m.n == m.failOn {
		return errors.New("send error")
	}
	return nil
}

func (m *respondOnNthMock) RespondSDP(_ []byte) error   { return nil }
func (m *respondOnNthMock) LoadState() sip.DialogState  { return m.state }
func (m *respondOnNthMock) Bye(_ context.Context) error { return nil }
func (m *respondOnNthMock) Context() context.Context    { return context.Background() }

// ────────────────────────────────────────────────
// Negotiate tests
// ────────────────────────────────────────────────

func TestNegotiate_PCMU(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	offer, _ := media.ParseOffer(validSDP)

	answer, codec, rtpAddr, err := s.Negotiate(offer)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(answer), "PCMU/8000") {
		t.Error("expected PCMU/8000 in answer")
	}
	if strings.Contains(string(answer), "PCMA") {
		t.Error("unexpected PCMA in answer when PCMU is available")
	}
	if codec != media.CodecPCMU {
		t.Errorf("expected codec PCMU, got %s", codec)
	}
	if rtpAddr == "" {
		t.Error("expected non-empty rtpAddr")
	}
}

func TestNegotiate_PCMA(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	offer, _ := media.ParseOffer(pcmaOnlySDP)

	answer, codec, _, err := s.Negotiate(offer)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(answer), "PCMA/8000") {
		t.Error("expected PCMA/8000 in answer")
	}
	if codec != media.CodecPCMA {
		t.Errorf("expected codec PCMA, got %s", codec)
	}
}

func TestNegotiate_NoSupportedCodec(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	offer, _ := media.ParseOffer(unsupportedSDP)

	_, _, _, err := s.Negotiate(offer)

	if !errors.Is(err, media.ErrNoSupportedCodec) {
		t.Errorf("expected ErrNoSupportedCodec, got %v", err)
	}
}

func TestNegotiate_NilOffer(t *testing.T) {
	s := NewAnsweringMachineStrategy(30*time.Second, nil)
	offer := &sdp.SessionDescription{} // empty, no media descriptions

	_, _, _, err := s.Negotiate(offer)

	if err == nil {
		t.Fatal("expected error for offer with no media")
	}
}

// ────────────────────────────────────────────────
// Handle tests
// ────────────────────────────────────────────────

func TestHandle_SessionAlreadyEnded(t *testing.T) {
	s := &AnsweringMachineStrategy{callDuration: 0}
	sess := &mockSession{state: sip.DialogStateEnded}

	s.Handle(context.Background(), sess, "127.0.0.1:20000", media.CodecPCMU)

	if sess.byeCalled {
		t.Error("expected BYE not to be sent when session already ended")
	}
}

func TestHandle_SendsBYE(t *testing.T) {
	s := &AnsweringMachineStrategy{callDuration: 0}
	sess := &mockSession{state: sip.DialogStateConfirmed}

	s.Handle(context.Background(), sess, "127.0.0.1:20000", media.CodecPCMU)

	if !sess.byeCalled {
		t.Error("expected BYE to be sent for active session")
	}
}

func TestHandle_BYEError_NoPanic(t *testing.T) {
	s := &AnsweringMachineStrategy{callDuration: 0}
	sess := &mockSession{
		state:  sip.DialogStateConfirmed,
		byeErr: errors.New("bye failed"),
	}

	// Must not panic.
	s.Handle(context.Background(), sess, "127.0.0.1:20000", media.CodecPCMU)
}

func TestHandle_EndsOnRemoteBYE(t *testing.T) {
	s := &AnsweringMachineStrategy{callDuration: time.Hour}
	ctx, cancel := context.WithCancel(context.Background())
	sess := &mockSession{state: sip.DialogStateConfirmed, ctx: ctx}

	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	s.Handle(context.Background(), sess, "127.0.0.1:20000", media.CodecPCMU)

	if sess.byeCalled {
		t.Error("expected BYE not to be sent when remote hangs up first")
	}
}

func TestHandle_RespectsCallDuration(t *testing.T) {
	duration := 20 * time.Millisecond
	s := &AnsweringMachineStrategy{callDuration: duration}
	sess := &mockSession{state: sip.DialogStateConfirmed}

	start := time.Now()
	s.Handle(context.Background(), sess, "127.0.0.1:20000", media.CodecPCMU)
	elapsed := time.Since(start)

	if elapsed < duration {
		t.Errorf("Handle returned too early: %v < %v", elapsed, duration)
	}
	if !sess.byeCalled {
		t.Error("expected BYE after duration")
	}
}
