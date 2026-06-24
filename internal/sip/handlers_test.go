package sip

import (
	"errors"
	"testing"

	"github.com/emiago/sipgo"
	"github.com/emiago/sipgo/sip"
)

// mockServerTx is a minimal sip.ServerTransaction for testing.
type mockServerTx struct {
	responded  *sip.Response
	respondErr error
}

func (m *mockServerTx) Respond(res *sip.Response) error {
	m.responded = res
	return m.respondErr
}

func (m *mockServerTx) Terminate()                         {}
func (m *mockServerTx) OnTerminate(sip.FnTxTerminate) bool { return true }
func (m *mockServerTx) Done() <-chan struct{}              { return make(chan struct{}) }
func (m *mockServerTx) Err() error                         { return nil }
func (m *mockServerTx) Acks() <-chan *sip.Request          { return nil }
func (m *mockServerTx) OnCancel(sip.FnTxCancel) bool       { return true }

func newTestRequest(method sip.RequestMethod) *sip.Request {
	return sip.NewRequest(method, sip.Uri{Host: "example.com", Port: 5060})
}

// OptionsHandler tests

func TestOptionsHandler_Responds200(t *testing.T) {
	tx := &mockServerTx{}
	OptionsHandler(newTestRequest(sip.OPTIONS), tx)

	if tx.responded == nil {
		t.Fatal("expected Respond to be called")
	}
	if tx.responded.StatusCode != sip.StatusOK {
		t.Errorf("expected 200, got %d", tx.responded.StatusCode)
	}
}

func TestOptionsHandler_RespondError(t *testing.T) {
	tx := &mockServerTx{respondErr: errors.New("write error")}
	// Should not panic even when Respond fails.
	OptionsHandler(newTestRequest(sip.OPTIONS), tx)
}

// MethodNotImplementedHandler tests

func TestMethodNotImplementedHandler_Responds405(t *testing.T) {
	tx := &mockServerTx{}
	MethodNotImplementedHandler(newTestRequest(sip.SUBSCRIBE), tx)

	if tx.responded == nil {
		t.Fatal("expected Respond to be called")
	}
	if tx.responded.StatusCode != sip.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", tx.responded.StatusCode)
	}
}

func TestMethodNotImplementedHandler_RespondError(t *testing.T) {
	tx := &mockServerTx{respondErr: errors.New("write error")}
	// Should not panic even when Respond fails.
	MethodNotImplementedHandler(newTestRequest(sip.NOTIFY), tx)
}

// AckHandler tests

func TestAckHandler_NoDialog(t *testing.T) {
	// An empty cache has no dialogs; ReadAck will fail and the handler logs the error.
	cache := sipgo.NewDialogServerCache(nil, sip.ContactHeader{})
	handler := AckHandler(cache)

	tx := &mockServerTx{}
	req := newTestRequest(sip.ACK)
	// Must not panic.
	handler(req, tx)
}

// ByeHandler tests

func TestByeHandler_NoDialog(t *testing.T) {
	// An empty cache has no dialogs; ReadBye will fail and the handler logs the error.
	cache := sipgo.NewDialogServerCache(nil, sip.ContactHeader{})
	handler := ByeHandler(cache)

	tx := &mockServerTx{}
	req := newTestRequest(sip.BYE)
	// Must not panic.
	handler(req, tx)
}
