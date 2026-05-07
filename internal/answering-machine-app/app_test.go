package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andykopin/sip-answering-machine-golang/internal/config"
)

// mockSIPServer is a controllable sipServer for tests.
type mockSIPServer struct {
	listenErr  error
	closeErr   error
	waitForCtx bool // if true, ListenAndServe blocks until ctx is done, then returns listenErr
}

func (m *mockSIPServer) ListenAndServe(ctx context.Context) error {
	if m.waitForCtx {
		<-ctx.Done()
	}
	return m.listenErr
}

func (m *mockSIPServer) Close() error {
	return m.closeErr
}

func testApp(cfg *config.Config, srv sipServer) *App {
	return &App{
		cfg: cfg,
		newServer: func(*config.Config) (sipServer, error) {
			return srv, nil
		},
	}
}

func testAppWithNewServerErr(cfg *config.Config, err error) *App {
	return &App{
		cfg: cfg,
		newServer: func(*config.Config) (sipServer, error) {
			return nil, err
		},
	}
}

// TestNew verifies that New wires config correctly.
func TestNew(t *testing.T) {
	cfg := &config.Config{SIPPort: 5060}
	a := New(cfg)
	if a.cfg != cfg {
		t.Error("expected cfg to be stored")
	}
	if a.newServer == nil {
		t.Error("expected newServer factory to be set")
	}
}

// TestRun_ServerCreationError verifies that a server creation failure is returned.
func TestRun_ServerCreationError(t *testing.T) {
	cfg := &config.Config{SIPPort: 5060}
	wantErr := errors.New("bind failed")
	a := testAppWithNewServerErr(cfg, wantErr)

	err := a.Run(context.Background())
	if !errors.Is(err, wantErr) {
		t.Errorf("expected bind error, got %v", err)
	}
}

// TestRun_ServerListenError verifies that a listen error is propagated.
func TestRun_ServerListenError(t *testing.T) {
	cfg := &config.Config{SIPPort: 5060}
	wantErr := errors.New("listen error")
	srv := &mockSIPServer{listenErr: wantErr}
	a := testApp(cfg, srv)

	err := a.Run(context.Background())
	if !errors.Is(err, wantErr) {
		t.Errorf("expected listen error, got %v", err)
	}
}

// TestRun_ContextCancellation verifies clean shutdown when context is cancelled.
func TestRun_ContextCancellation(t *testing.T) {
	cfg := &config.Config{SIPPort: 5060}
	srv := &mockSIPServer{waitForCtx: true, listenErr: nil}

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- testApp(cfg, srv).Run(ctx) }()

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("expected nil error on clean shutdown, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return after context cancellation")
	}
}

// TestRun_ShutdownError verifies non-Canceled shutdown errors are surfaced.
func TestRun_ShutdownError(t *testing.T) {
	cfg := &config.Config{SIPPort: 5060}
	shutdownErr := errors.New("dirty shutdown")
	// waitForCtx=true: ListenAndServe blocks until ctx is done, then returns shutdownErr.
	srv := &mockSIPServer{waitForCtx: true, listenErr: shutdownErr}

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- testApp(cfg, srv).Run(ctx) }()

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, shutdownErr) {
			t.Errorf("expected shutdown error, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not return")
	}
}
