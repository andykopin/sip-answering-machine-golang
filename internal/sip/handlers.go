package sip

import (
	"log"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
)

// AckHandler returns a sipgo handler that forwards ACK requests to the dialog
// cache so that the associated dialog is moved to the confirmed state.
func AckHandler(dialogCache *sipgo.DialogServerCache) func(*sip.Request, sip.ServerTransaction) {
	return func(req *sip.Request, tx sip.ServerTransaction) {
		log.Printf("Received ACK from %s", req.Source())
		if err := dialogCache.ReadAck(req, tx); err != nil {
			log.Printf("ReadAck failed: %v", err)
		}
	}
}

// ByeHandler returns a sipgo handler that forwards BYE requests to the dialog
// cache so that the associated dialog is terminated.
func ByeHandler(dialogCache *sipgo.DialogServerCache) func(*sip.Request, sip.ServerTransaction) {
	return func(req *sip.Request, tx sip.ServerTransaction) {
		log.Printf("Received BYE %s from %s", req.Recipient.String(), req.Source())
		if err := dialogCache.ReadBye(req, tx); err != nil {
			log.Printf("ReadBye failed: %v", err)
		}
	}
}

// OptionsHandler responds to SIP OPTIONS requests with 200 OK.
// It is used by peers to probe server availability and capability.
func OptionsHandler(req *sip.Request, tx sip.ServerTransaction) {
	res := sip.NewResponseFromRequest(req, sip.StatusOK, "OK", nil)
	if err := tx.Respond(res); err != nil {
		log.Println(err)
	}
}

// MethodNotImplementedHandler is the catch-all (OnNoRoute) handler.
// It responds with 405 Method Not Allowed for any SIP method that has no
// dedicated handler registered on the server.
func MethodNotImplementedHandler(req *sip.Request, tx sip.ServerTransaction) {
	log.Printf(
		"Method not implemented: %s %s from %s",
		req.Method,
		req.Recipient.String(),
		req.Source(),
	)
	res := sip.NewResponseFromRequest(req, sip.StatusMethodNotAllowed, "Method not implemented", nil)
	if err := tx.Respond(res); err != nil {
		log.Println(err)
	}
}
