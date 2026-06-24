package sip

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/andykopin/sip-answering-machine-golang/internal/media"
	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
)

// Server wraps the sipgo UA, server, client, and dialog cache into a single
// unit that can be started and stopped as a group.
type Server struct {
	server       *sipgo.Server
	client       *sipgo.Client
	dialogCache  *sipgo.DialogServerCache
	addr         string
	network      string
	callDuration time.Duration
}

// New creates a Server that will listen on the given UDP port.
// It initialises the sipgo UA, client, server, dialog cache, and registers
// all SIP method handlers before returning.
func New(port int, callDuration time.Duration) (*Server, error) {
	listenAddr := fmt.Sprintf(":%d", port)
	ua, err := sipgo.NewUA()
	if err != nil {
		return nil, fmt.Errorf("create ua: %w", err)
	}

	client, err := sipgo.NewClient(ua)
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}

	srv, err := sipgo.NewServer(ua)
	if err != nil {
		return nil, fmt.Errorf("create server: %w", err)
	}

	contact := buildContact(listenAddr)
	dialogCache := sipgo.NewDialogServerCache(client, contact)

	s := &Server{
		server:       srv,
		client:       client,
		dialogCache:  dialogCache,
		addr:         listenAddr,
		network:      "udp",
		callDuration: callDuration,
	}

	s.registerHandlers()

	return s, nil
}

func buildContact(listenAddr string) sip.ContactHeader {
	host, portStr, err := net.SplitHostPort(listenAddr)
	if err != nil || host == "" {
		host = "127.0.0.1"
	}
	port, _ := strconv.Atoi(portStr)
	return sip.ContactHeader{
		Address: sip.Uri{
			User: "answering-machine",
			Host: host,
			Port: port,
		},
	}
}

// ListenAndServe starts the underlying sipgo server and blocks until the
// context is cancelled or the server stops.
func (s *Server) ListenAndServe(ctx context.Context) error {
	return s.server.ListenAndServe(ctx, s.network, s.addr)
}

// Close shuts down both the SIP server and the client. All errors are joined
// and returned together so that the caller sees both failures at once.
func (s *Server) Close() error {
	var srvErr, clientErr error
	if err := s.server.Close(); err != nil {
		srvErr = fmt.Errorf("close sip server: %w", err)
	}
	if err := s.client.Close(); err != nil {
		clientErr = fmt.Errorf("close sip client: %w", err)
	}
	return errors.Join(srvErr, clientErr)
}

func (s *Server) registerHandlers() {
	payloads := loadPayloads(media.NewDefaultLoader())
	s.server.OnInvite(InviteHandler(s.dialogCache, NewAnsweringMachineStrategy(s.callDuration, payloads)))
	s.server.OnAck(AckHandler(s.dialogCache))
	s.server.OnBye(ByeHandler(s.dialogCache))
	s.server.OnOptions(OptionsHandler)
	s.server.OnNoRoute(MethodNotImplementedHandler)
}

func loadPayloads(loader media.Loader) media.PayloadMap {
	payloads := make(media.PayloadMap)
	for _, codec := range []media.Codec{media.CodecPCMU, media.CodecPCMA} {
		data, err := loader.Load(codec)
		if err != nil {
			log.Printf("Failed to load audio for codec %s: %v", codec, err)
			continue
		}
		payloads[codec] = data
	}
	return payloads
}
