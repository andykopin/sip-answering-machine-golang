package sip

import (
	"context"
	"errors"
	"log"

	"github.com/andykopin/sip-answering-machine-golang/internal/media"
	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
)

// inviteDialogCache is the subset of *sipgo.DialogServerCache used by InviteHandler.
// Extracted as an interface to allow mocking in tests.
type inviteDialogCache interface {
	ReadInvite(req *sip.Request, tx sip.ServerTransaction) (dialogSession, error)
}

// sipgoInviteCache adapts *sipgo.DialogServerCache to inviteDialogCache.
type sipgoInviteCache struct{ cache *sipgo.DialogServerCache }

func (c *sipgoInviteCache) ReadInvite(req *sip.Request, tx sip.ServerTransaction) (dialogSession, error) {
	return c.cache.ReadInvite(req, tx)
}

// InviteHandler returns a sipgo handler for incoming INVITE requests.
// It uses the provided dialog cache to track dialog state and delegates
// call establishment, media negotiation, and session management to strategy.
func InviteHandler(dialogCache *sipgo.DialogServerCache, strategy InviteStrategy) func(*sip.Request, sip.ServerTransaction) {
	return newInviteHandler(&sipgoInviteCache{cache: dialogCache}, strategy)
}

func newInviteHandler(cache inviteDialogCache, strategy InviteStrategy) func(*sip.Request, sip.ServerTransaction) {
	return func(req *sip.Request, tx sip.ServerTransaction) {
		log.Printf("Received INVITE %s from %s", req.Recipient.String(), req.Source())

		session, err := cache.ReadInvite(req, tx)
		if err != nil {
			log.Printf("ReadInvite failed: %v", err)
			return
		}

		offer, err := strategy.Establish(req, session)
		if err != nil {
			log.Printf("Establish failed: %v", err)
			return
		}

		answer, codec, rtpAddr, err := strategy.Negotiate(offer)
		if err != nil {
			log.Printf("Negotiate failed: %v", err)
			if errors.Is(err, media.ErrNoSupportedCodec) {
				if codecError := session.Respond(sip.StatusNotAcceptableHere, "Not Acceptable Here", nil); codecError != nil {
					log.Printf("488 Not Acceptable Here failed: %v", codecError)
				}
			}
			return
		}

		log.Printf("Sending 200 OK with SDP to %s", req.Source())
		if err := session.RespondSDP(answer); err != nil {
			log.Printf("200 OK failed: %v", err)
			return
		}

		go strategy.Handle(context.Background(), session, rtpAddr, codec)
	}
}
