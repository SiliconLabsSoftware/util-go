// Created by GitHub Copilot
// Unit tests for grab_download.go
// These tests avoid any real network access and focus on logic that can be tested in isolation.

package w_go

import (
	"errors"
	"io"
	"net"
	"testing"
)

func TestIsResumableError_KnownResumableErrors(t *testing.T) {
	testCases := []struct {
		name    string
		err     error
		attempt int
		expect  bool
	}{
		{"connection reset", errors.New("connection reset by peer"), 1, true},
		{"broken pipe", errors.New("broken pipe"), 2, true},
		{"timeout", errors.New("timeout occurred"), 3, true},
		{"connection refused", errors.New("connection refused"), 4, true},
		{"unexpected eof", errors.New("unexpected eof"), 5, true},
		{"not resumable", errors.New("some other error"), 1, false},
		{"over max attempts", errors.New("connection reset by peer"), 6, false},
		{"bad record MAC", errors.New("tls: bad record MAC"), 3, true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := isResumableError(tc.err, tc.attempt)
			if result != tc.expect {
				t.Errorf("expected %v, got %v", tc.expect, result)
			}
		})
	}
}

func TestIsResumableError_IOErrors(t *testing.T) {
	// io.ErrUnexpectedEOF and io.ErrClosedPipe should be resumable
	if !isResumableError(io.ErrUnexpectedEOF, 1) {
		t.Error("io.ErrUnexpectedEOF should be resumable")
	}
	if !isResumableError(io.ErrClosedPipe, 1) {
		t.Error("io.ErrClosedPipe should be resumable")
	}
}

func TestIsResumableError_NetTimeout(t *testing.T) {
	timeoutErr := &net.DNSError{IsTimeout: true, Err: "i/o timeout"}
	if !isResumableError(timeoutErr, 1) {
		t.Error("net.Error with Timeout() true should be resumable")
	}
}

func TestIsResumableError_NilError(t *testing.T) {
	if isResumableError(nil, 1) {
		t.Error("nil error should not be resumable")
	}
}

func TestIsResumableError_AttemptLimit(t *testing.T) {
	err := errors.New("connection reset by peer")
	if isResumableError(err, maxAttemptCount+1) {
		t.Errorf("error should not be resumable after max attempts")
	}
}

// Note: GrabDownloadFileFromUrl cannot be tested without network access, so is skipped here.
