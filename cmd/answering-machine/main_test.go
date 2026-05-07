package main

import (
	"net"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// TestMain_InvalidConfig verifies that main exits with non-zero status when
// SIP_PORT is set to an invalid value.
func TestMain_InvalidConfig(t *testing.T) {
	if os.Getenv("TEST_SUBPROCESS") == "1" {
		_ = os.Setenv("SIP_PORT", "bad")
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestMain_InvalidConfig")
	cmd.Env = append(os.Environ(), "TEST_SUBPROCESS=1", "SIP_PORT=bad")
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected non-zero exit for invalid config, got nil")
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.Success() {
		t.Fatalf("expected non-zero exit, got %v", err)
	}
}

// TestMain_PortOutOfRange verifies that main exits with non-zero status when
// SIP_PORT is set to a value outside the valid range.
func TestMain_PortOutOfRange(t *testing.T) {
	if os.Getenv("TEST_SUBPROCESS") == "1" {
		_ = os.Setenv("SIP_PORT", "99999")
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestMain_PortOutOfRange")
	cmd.Env = append(os.Environ(), "TEST_SUBPROCESS=1", "SIP_PORT=99999")
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected non-zero exit for out-of-range port, got nil")
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.Success() {
		t.Fatalf("expected non-zero exit, got %v", err)
	}
}

// TestMain_CleanShutdown verifies that main exits cleanly (code 0) when
// interrupted via SIGINT. Covers app.New and the successful Run path.
func TestMain_CleanShutdown(t *testing.T) {
	if os.Getenv("TEST_SUBPROCESS") == "1" {
		go func() {
			time.Sleep(200 * time.Millisecond)
			syscall.Kill(os.Getpid(), syscall.SIGINT) //nolint:errcheck
		}()
		main()
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestMain_CleanShutdown")
	cmd.Env = append(os.Environ(), "TEST_SUBPROCESS=1", "SIP_PORT=15097")
	if err := cmd.Run(); err != nil {
		t.Fatalf("expected clean exit after SIGINT, got %v", err)
	}
}

// TestMain_RunError verifies that main exits with non-zero status when the
// SIP server fails to start because the port is already occupied.
func TestMain_RunError(t *testing.T) {
	if os.Getenv("TEST_SUBPROCESS") == "1" {
		main()
		return
	}
	// Hold the port so the subprocess cannot bind it.
	conn, err := net.ListenUDP("udp", &net.UDPAddr{Port: 15098})
	if err != nil {
		t.Skipf("cannot pre-bind test port: %v", err)
	}
	defer conn.Close() //nolint:errcheck

	cmd := exec.Command(os.Args[0], "-test.run=TestMain_RunError")
	cmd.Env = append(os.Environ(), "TEST_SUBPROCESS=1", "SIP_PORT=15098")
	err = cmd.Run()
	if err == nil {
		t.Fatal("expected non-zero exit when port is occupied, got nil")
	}
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.Success() {
		t.Fatalf("expected non-zero exit, got %v", err)
	}
}
