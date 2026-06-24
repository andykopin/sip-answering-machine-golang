package sip

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/andykopin/sip-answering-machine-golang/internal/media"
	"github.com/emiago/sipgo/sip"
	"github.com/pion/sdp/v3"
)

// ── mocks ─────────────────────────────────────────────────────────────────────

type mockInviteCache struct {
	session dialogSession
	err     error
}

func (m *mockInviteCache) ReadInvite(_ *sip.Request, _ sip.ServerTransaction) (dialogSession, error) {
	return m.session, m.err
}

type mockStrategy struct {
	establishOffer   *sdp.SessionDescription
	establishErr     error
	negotiateAnswer  []byte
	negotiateCodec   media.Codec
	negotiateRTPAddr string
	negotiateErr     error
	handleCalled     chan struct{}
}

func newMockStrategy() *mockStrategy {
	return &mockStrategy{handleCalled: make(chan struct{}, 1)}
}

func (m *mockStrategy) Establish(_ *sip.Request, _ dialogSession) (*sdp.SessionDescription, error) {
	return m.establishOffer, m.establishErr
}

func (m *mockStrategy) Negotiate(_ *sdp.SessionDescription) ([]byte, media.Codec, string, error) {
	return m.negotiateAnswer, m.negotiateCodec, m.negotiateRTPAddr, m.negotiateErr
}

func (m *mockStrategy) Handle(_ context.Context, _ dialogSession, _ string, _ media.Codec) {
	m.handleCalled <- struct{}{}
}

// mockSessionWithRespondSDP extends mockSession with RespondSDP control.
type mockSessionWithRespondSDP struct {
	mockSession
	respondSDPErr    error
	respondSDPCalled bool
}

func (m *mockSessionWithRespondSDP) RespondSDP(_ []byte) error {
	m.respondSDPCalled = true
	return m.respondSDPErr
}

// helper: a pre-built valid offer for use across tests.
var testOffer = &sdp.SessionDescription{
	Version: 0,
	Origin: sdp.Origin{
		Username:       "-",
		NetworkType:    "IN",
		AddressType:    "IP4",
		UnicastAddress: "192.168.1.1",
	},
	SessionName: "Test",
	ConnectionInformation: &sdp.ConnectionInformation{
		NetworkType: "IN",
		AddressType: "IP4",
		Address:     &sdp.Address{Address: "192.168.1.1"},
	},
	TimeDescriptions: []sdp.TimeDescription{
		{Timing: sdp.Timing{}},
	},
	MediaDescriptions: []*sdp.MediaDescription{
		{
			MediaName: sdp.MediaName{
				Media:   "audio",
				Port:    sdp.RangedPort{Value: 49170},
				Protos:  []string{"RTP", "AVP"},
				Formats: []string{"0"},
			},
			Attributes: []sdp.Attribute{
				{Key: "rtpmap", Value: "0 PCMU/8000"},
			},
		},
	},
}

var testAnswer = []byte("v=0\r\n")

func newInviteHandlerReq() *sip.Request {
	return sip.NewRequest(sip.INVITE, sip.Uri{Host: "example.com", Port: 5060})
}

// ── tests ─────────────────────────────────────────────────────────────────────

func TestInviteHandler_ReadInviteFails(t *testing.T) {
	cache := &mockInviteCache{err: errors.New("no dialog")}
	strategy := newMockStrategy()
	handler := newInviteHandler(cache, strategy)

	handler(newInviteHandlerReq(), &mockServerTx{})

	// strategy should not be called at all
	if strategy.establishOffer != nil {
		t.Error("expected Establish not to be called")
	}
}

func TestInviteHandler_EstablishFails(t *testing.T) {
	sess := &mockSessionWithRespondSDP{}
	cache := &mockInviteCache{session: sess}
	strategy := newMockStrategy()
	strategy.establishErr = errors.New("establish error")
	handler := newInviteHandler(cache, strategy)

	handler(newInviteHandlerReq(), &mockServerTx{})

	if sess.respondSDPCalled {
		t.Error("expected RespondSDP not to be called")
	}
}

func TestInviteHandler_NegotiateFails_NoSupportedCodec(t *testing.T) {
	sess := &mockSessionWithRespondSDP{}
	cache := &mockInviteCache{session: sess}
	strategy := newMockStrategy()
	strategy.establishOffer = testOffer
	strategy.negotiateErr = media.ErrNoSupportedCodec
	handler := newInviteHandler(cache, strategy)

	handler(newInviteHandlerReq(), &mockServerTx{})

	// Should send 488
	if len(sess.responds) != 1 || sess.responds[0] != sip.StatusNotAcceptableHere {
		t.Errorf("expected 488 response, got %v", sess.responds)
	}
	if sess.respondSDPCalled {
		t.Error("expected RespondSDP not to be called on codec error")
	}
}

func TestInviteHandler_NegotiateFails_OtherError(t *testing.T) {
	sess := &mockSessionWithRespondSDP{}
	cache := &mockInviteCache{session: sess}
	strategy := newMockStrategy()
	strategy.establishOffer = testOffer
	strategy.negotiateErr = errors.New("generic negotiate error")
	handler := newInviteHandler(cache, strategy)

	handler(newInviteHandlerReq(), &mockServerTx{})

	// No 488 for generic error
	if len(sess.responds) != 0 {
		t.Errorf("expected no Respond calls, got %v", sess.responds)
	}
	if sess.respondSDPCalled {
		t.Error("expected RespondSDP not to be called")
	}
}

func TestInviteHandler_RespondSDPFails(t *testing.T) {
	sess := &mockSessionWithRespondSDP{respondSDPErr: errors.New("sdp send error")}
	cache := &mockInviteCache{session: sess}
	strategy := newMockStrategy()
	strategy.establishOffer = testOffer
	strategy.negotiateAnswer = testAnswer
	handler := newInviteHandler(cache, strategy)

	handler(newInviteHandlerReq(), &mockServerTx{})

	if sess.respondSDPCalled != true {
		t.Error("expected RespondSDP to be called")
	}
	// Handle goroutine must NOT be started
	select {
	case <-strategy.handleCalled:
		t.Error("expected Handle not to be called when RespondSDP fails")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestInviteHandler_HappyPath(t *testing.T) {
	sess := &mockSessionWithRespondSDP{}
	cache := &mockInviteCache{session: sess}
	strategy := newMockStrategy()
	strategy.establishOffer = testOffer
	strategy.negotiateAnswer = testAnswer
	handler := newInviteHandler(cache, strategy)

	handler(newInviteHandlerReq(), &mockServerTx{})

	if !sess.respondSDPCalled {
		t.Error("expected RespondSDP to be called")
	}

	select {
	case <-strategy.handleCalled:
		// OK
	case <-time.After(time.Second):
		t.Error("expected Handle to be called in goroutine")
	}
}

func TestInviteHandler_HappyPath_Concurrent(t *testing.T) {
	// Fire multiple INVITEs concurrently; none should race or panic.
	const n = 10
	var wg sync.WaitGroup

	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sess := &mockSessionWithRespondSDP{}
			cache := &mockInviteCache{session: sess}
			strategy := newMockStrategy()
			strategy.establishOffer = testOffer
			strategy.negotiateAnswer = testAnswer
			handler := newInviteHandler(cache, strategy)
			handler(newInviteHandlerReq(), &mockServerTx{})
		}()
	}

	wg.Wait()
}
