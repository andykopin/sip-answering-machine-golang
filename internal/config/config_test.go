package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Run("default value", func(t *testing.T) {
		if _, ok := os.LookupEnv("SIP_PORT"); ok {
			t.Setenv("SIP_PORT", "")
		}
		if _, ok := os.LookupEnv("CALL_DURATION_SECS"); ok {
			t.Setenv("CALL_DURATION_SECS", "")
		}
		cfg, _ := Load()
		if cfg.SIPPort != 5060 {
			t.Errorf("expected default SIPPort to be 5060, got %d", cfg.SIPPort)
		}
		if cfg.CallDuration != 30*time.Second {
			t.Errorf("expected default CallDuration to be 30s, got %v", cfg.CallDuration)
		}
	})

	t.Run("custom value from env", func(t *testing.T) {
		t.Setenv("SIP_PORT", "5061")
		cfg, _ := Load()
		if cfg.SIPPort != 5061 {
			t.Errorf("expected SIPPort to be 5061, got %d", cfg.SIPPort)
		}
	})

	t.Run("invalid non-integer value", func(t *testing.T) {
		t.Setenv("SIP_PORT", "abc")
		cfg, err := Load()
		if err == nil {
			t.Error("expected error for non-integer SIP_PORT")
		}
		if cfg != nil {
			t.Error("expected nil config on error")
		}
	})

	t.Run("port zero is out of range", func(t *testing.T) {
		t.Setenv("SIP_PORT", "0")
		_, err := Load()
		if err == nil {
			t.Error("expected error for SIP_PORT=0")
		}
	})

	t.Run("port negative is out of range", func(t *testing.T) {
		t.Setenv("SIP_PORT", "-1")
		_, err := Load()
		if err == nil {
			t.Error("expected error for SIP_PORT=-1")
		}
	})

	t.Run("port 65536 is out of range", func(t *testing.T) {
		t.Setenv("SIP_PORT", "65536")
		_, err := Load()
		if err == nil {
			t.Error("expected error for SIP_PORT=65536")
		}
	})

	t.Run("port 1 is valid lower bound", func(t *testing.T) {
		t.Setenv("SIP_PORT", "1")
		cfg, err := Load()
		if err != nil {
			t.Errorf("unexpected error for SIP_PORT=1: %v", err)
		}
		if cfg.SIPPort != 1 {
			t.Errorf("expected SIPPort 1, got %d", cfg.SIPPort)
		}
	})

	t.Run("port 65535 is valid upper bound", func(t *testing.T) {
		t.Setenv("SIP_PORT", "65535")
		cfg, err := Load()
		if err != nil {
			t.Errorf("unexpected error for SIP_PORT=65535: %v", err)
		}
		if cfg.SIPPort != 65535 {
			t.Errorf("expected SIPPort 65535, got %d", cfg.SIPPort)
		}
	})

	t.Run("custom call duration from env", func(t *testing.T) {
		t.Setenv("CALL_DURATION_SECS", "60")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.CallDuration != 60*time.Second {
			t.Errorf("expected CallDuration 60s, got %v", cfg.CallDuration)
		}
	})

	t.Run("call duration zero is invalid", func(t *testing.T) {
		t.Setenv("CALL_DURATION_SECS", "0")
		_, err := Load()
		if err == nil {
			t.Error("expected error for CALL_DURATION_SECS=0")
		}
	})

	t.Run("call duration negative is invalid", func(t *testing.T) {
		t.Setenv("CALL_DURATION_SECS", "-5")
		_, err := Load()
		if err == nil {
			t.Error("expected error for CALL_DURATION_SECS=-5")
		}
	})

	t.Run("call duration invalid non-integer", func(t *testing.T) {
		t.Setenv("CALL_DURATION_SECS", "abc")
		_, err := Load()
		if err == nil {
			t.Error("expected error for CALL_DURATION_SECS=abc")
		}
	})
}
