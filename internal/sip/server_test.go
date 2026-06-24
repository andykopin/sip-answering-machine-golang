package sip

import (
	"testing"
	"time"
)

// TestBuildContact verifies the contact header is built from the listen address.
func TestBuildContact_NormalAddress(t *testing.T) {
	c := buildContact("192.168.1.1:5060")
	if c.Address.Host != "192.168.1.1" {
		t.Errorf("expected host 192.168.1.1, got %s", c.Address.Host)
	}
	if c.Address.Port != 5060 {
		t.Errorf("expected port 5060, got %d", c.Address.Port)
	}
	if c.Address.User != "answering-machine" {
		t.Errorf("expected user answering-machine, got %s", c.Address.User)
	}
}

func TestBuildContact_EmptyHost(t *testing.T) {
	// ":5060" — host is empty, should fall back to 127.0.0.1
	c := buildContact(":5060")
	if c.Address.Host != "127.0.0.1" {
		t.Errorf("expected fallback host 127.0.0.1, got %s", c.Address.Host)
	}
	if c.Address.Port != 5060 {
		t.Errorf("expected port 5060, got %d", c.Address.Port)
	}
}

func TestBuildContact_InvalidAddress(t *testing.T) {
	// Malformed address — SplitHostPort fails, host falls back to 127.0.0.1.
	c := buildContact("not-an-address")
	if c.Address.Host != "127.0.0.1" {
		t.Errorf("expected fallback host 127.0.0.1, got %s", c.Address.Host)
	}
}

func TestBuildContact_SetsUser(t *testing.T) {
	c := buildContact("10.0.0.1:5080")
	if c.Address.User != "answering-machine" {
		t.Errorf("expected user answering-machine, got %s", c.Address.User)
	}
}

// TestNew verifies that a Server is created without error given a valid port.
func TestNew_Valid(t *testing.T) {
	s, err := New(5060, 30*time.Second)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if s == nil {
		t.Fatal("expected non-nil server")
	}
	_ = s.Close()
}

// TestNew_Fields verifies all internal fields are initialised.
func TestNew_Fields(t *testing.T) {
	s, err := New(5060, 30*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer s.Close() //nolint:errcheck

	if s.server == nil {
		t.Error("server field is nil")
	}
	if s.client == nil {
		t.Error("client field is nil")
	}
	if s.dialogCache == nil {
		t.Error("dialogCache field is nil")
	}
}

// TestClose verifies that Close returns nil for a freshly created server.
func TestClose_ReturnsNil(t *testing.T) {
	s, err := New(5062, 30*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Errorf("expected nil from Close, got %v", err)
	}
}

// TestClose_Idempotent verifies that calling Close twice does not panic.
func TestClose_Idempotent(t *testing.T) {
	s, err := New(5063, 30*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = s.Close()
	// Second close should not panic even if it returns an error.
	_ = s.Close()
}

// TestBuildContact_ContactHeaderType verifies the returned type is sip.ContactHeader.
func TestBuildContact_Type(t *testing.T) {
	_ = buildContact("127.0.0.1:5060")
}
