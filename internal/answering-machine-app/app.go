package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andykopin/sip-answering-machine-golang/internal/config"
	"github.com/andykopin/sip-answering-machine-golang/internal/sip"
)

const shutdownTimeout = 5 * time.Second

type sipServer interface {
	ListenAndServe(ctx context.Context) error
	Close() error
}

// App is the top-level application that owns the SIP server lifecycle.
type App struct {
	cfg       *config.Config
	newServer func(cfg *config.Config) (sipServer, error)
}

// New creates an App with the given configuration.
// The newServer field is injectable for testing; production code uses sip.New.
func New(cfg *config.Config) *App {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	return &App{
		cfg: cfg,
		newServer: func(cfg *config.Config) (sipServer, error) {
			return sip.New(cfg.SIPPort, cfg.CallDuration)
		},
	}
}

// Run starts the SIP server and blocks until ctx is cancelled or the server
// stops on its own. On shutdown it calls Close and waits up to shutdownTimeout
// for the server goroutine to finish.
func (a *App) Run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	server, err := a.newServer(a.cfg)
	if err != nil {
		return fmt.Errorf("create sip server: %w", err)
	}

	log.Printf("SIP Answering Machine starting on port %d", a.cfg.SIPPort)

	errCh := make(chan error, 1)

	go func() {
		errCh <- server.ListenAndServe(ctx)
	}()

	select {
	case err := <-errCh:
		// Server stopped on its own (e.g. listen error).
		if err != nil {
			return fmt.Errorf("sip server stopped: %w", err)
		}
		return nil
	case <-ctx.Done():
		log.Println("Shutting down...")
	}

	if err := server.Close(); err != nil {
		log.Printf("Close error: %v", err)
	}

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("sip server shutdown: %w", err)
		}
	case <-time.After(shutdownTimeout):
		log.Println("Shutdown timed out")
	}

	return nil
}
