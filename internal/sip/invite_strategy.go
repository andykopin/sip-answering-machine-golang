package sip

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/andykopin/sip-answering-machine-golang/internal/media"
	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
	"github.com/pion/sdp/v3"
)

// dialogSession is the subset of sipgo.DialogServerSession used by InviteStrategy.
// Extracted as an interface to allow mocking in tests.
type dialogSession interface {
	Respond(statusCode int, reason string, body []byte, headers ...sip.Header) error
	RespondSDP(sdp []byte) error
	LoadState() sip.DialogState
	Bye(ctx context.Context) error
	Context() context.Context
}

// InviteStrategy defines how an incoming INVITE call is handled.
// Establish handles SIP signaling: validates the request, sends provisional responses,
// and returns the parsed SDP offer for negotiation.
// Negotiate handles media negotiation: selects codec, extracts the remote RTP address,
// and builds the SDP answer.
// Handle manages the active session lifecycle after 200 OK, streaming audio to rtpAddr
// using the negotiated codec.
type InviteStrategy interface {
	Establish(req *sip.Request, session dialogSession) (offer *sdp.SessionDescription, err error)
	Negotiate(offer *sdp.SessionDescription) (answer []byte, codec media.Codec, rtpAddr string, err error)
	Handle(ctx context.Context, session dialogSession, rtpAddr string, codec media.Codec)
}

// AnsweringMachineStrategy implements InviteStrategy with a fixed call duration.
// After the call is answered it streams audio from payloads and waits for callDuration,
// then sends BYE, simulating an answering machine that picks up and records a message.
type AnsweringMachineStrategy struct {
	callDuration time.Duration
	payloads     media.PayloadMap
}

// NewAnsweringMachineStrategy returns an AnsweringMachineStrategy with the given call duration
// and audio payloads. payloads maps each supported Codec to its raw PCM data.
func NewAnsweringMachineStrategy(callDuration time.Duration, payloads media.PayloadMap) *AnsweringMachineStrategy {
	return &AnsweringMachineStrategy{callDuration: callDuration, payloads: payloads}
}

// Establish validates the INVITE body, sends 100/180/183 provisional responses,
// and returns the parsed SDP offer. Returns an error if the body is missing or
// cannot be parsed, after responding with 400 Bad Request.
func (s *AnsweringMachineStrategy) Establish(req *sip.Request, session dialogSession) (*sdp.SessionDescription, error) {
	body := req.Body()
	if len(body) == 0 {
		log.Println("INVITE has no body")
		if err := session.Respond(sip.StatusBadRequest, "Missing SDP", nil); err != nil {
			log.Printf("400 Bad Request failed: %v", err)
		}
		return nil, errors.New("missing SDP")
	}

	offer, err := media.ParseOffer(body)
	if err != nil {
		log.Printf("Failed to parse SDP: %v", err)
		if err := session.Respond(sip.StatusBadRequest, "Invalid SDP", nil); err != nil {
			log.Printf("400 Bad Request failed: %v", err)
		}
		return nil, errors.New("invalid SDP")
	}
	media.LogOffer(offer)

	log.Printf("Sending 100 Trying to %s", req.Source())
	if err := session.Respond(sip.StatusTrying, "Trying", nil); err != nil {
		return nil, err
	}

	log.Printf("Sending 180 Ringing to %s", req.Source())
	if err := session.Respond(sip.StatusRinging, "Ringing", nil); err != nil {
		return nil, err
	}

	log.Printf("Sending 183 Session Progress to %s", req.Source())
	if err := session.Respond(sip.StatusSessionInProgress, "Session Progress", nil); err != nil {
		return nil, err
	}

	return offer, nil
}

// Negotiate selects a supported audio codec from the SDP offer, extracts the remote
// RTP address, and builds an SDP answer.
// Returns media.ErrNoSupportedCodec if neither PCMU nor PCMA is offered.
func (s *AnsweringMachineStrategy) Negotiate(offer *sdp.SessionDescription) ([]byte, media.Codec, string, error) {
	pt, rtpmap, err := media.SelectCodec(offer)
	if err != nil {
		return nil, "", "", err
	}
	log.Printf("Selected codec: %s", rtpmap)

	rtpAddr, err := media.ExtractRTPAddr(offer)
	if err != nil {
		log.Printf("ExtractRTPAddr failed: %v", err)
		return nil, "", "", err
	}

	answer, err := media.BuildAnswer(offer, pt, rtpmap)
	if err != nil {
		log.Printf("BuildAnswer failed: %v", err)
		return nil, "", "", err
	}
	return answer, media.Codec(pt), rtpAddr, nil
}

// Handle manages the active call session. It streams audio to rtpAddr using codec,
// waits for callDuration, then sends BYE, or exits early if the remote side hangs up.
func (s *AnsweringMachineStrategy) Handle(ctx context.Context, session dialogSession, rtpAddr string, codec media.Codec) {
	streamCtx, stopStream := context.WithCancel(ctx)
	defer stopStream()

	stream, err := s.payloads.NewStream(rtpAddr, codec)
	if err != nil {
		log.Printf("No stream available: %v", err)
	} else {
		go func() {
			if err := stream.Run(streamCtx); err != nil {
				log.Printf("Stream error: %v", err)
			}
		}()
	}

	select {
	case <-time.After(s.callDuration):
		if session.LoadState() == sip.DialogStateEnded {
			log.Println("Session already ended, skipping BYE")
			return
		}
		log.Println("Sending BYE")
		if err := session.Bye(ctx); err != nil {
			log.Printf("BYE failed: %v", err)
		}
	case <-session.Context().Done():
		log.Println("Session ended by remote")
	}
}

// inviteHandlerSession wraps *sipgo.DialogServerSession to satisfy dialogSession.
// This is needed because InviteHandler receives the concrete type from sipgo.
var _ dialogSession = (*sipgo.DialogServerSession)(nil)
