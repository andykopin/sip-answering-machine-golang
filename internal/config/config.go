package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

const defaultSIPPort = 5060
const defaultCallDurationSecs = 30

// Config holds application configuration loaded from the environment.
type Config struct {
	// SIPPort is the UDP port the SIP server listens on. Defaults to 5060.
	SIPPort int
	// CallDuration is how long the answering machine stays on the line. Defaults to 30s.
	CallDuration time.Duration
}

// Load reads configuration from environment variables.
// Returns an error if a variable is set but has an invalid value.
func Load() (*Config, error) {
	sipPort, err := envInt("SIP_PORT", defaultSIPPort)
	if err != nil {
		return nil, err
	}
	if sipPort < 1 || sipPort > 65535 {
		return nil, fmt.Errorf("SIP_PORT out of range: %d", sipPort)
	}

	callDurationSecs, err := envInt("CALL_DURATION_SECS", defaultCallDurationSecs)
	if err != nil {
		return nil, err
	}
	if callDurationSecs < 1 {
		return nil, fmt.Errorf("CALL_DURATION_SECS must be positive, got %d", callDurationSecs)
	}

	return &Config{
		SIPPort:      sipPort,
		CallDuration: time.Duration(callDurationSecs) * time.Second,
	}, nil
}

func envInt(key string, def int) (int, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s=%q: %w", key, raw, errors.Unwrap(err))
	}
	return v, nil
}
