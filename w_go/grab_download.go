// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/cavaliergopher/grab/v3"
)

const maxAttemptCount = 5

// GrabDownloadFileFromUrl downloads a file from the given URL using the grab library.
// It supports resumable downloads, progress reporting, and hash verification.
func GrabDownloadFileFromUrl(urlAsString string, destinationPath string, sec *DownloadOptions, hash string) error {
	// Use default security options if none provided
	if sec == nil {
		sec = DefaultSecurityOptions()
	}

	// Configure TLS settings (optionally skip cert check)
	tlsConfig := &tls.Config{}
	if sec.skipCertCheck {
		tlsConfig.InsecureSkipVerify = sec.skipCertCheck // WARNING: disables certificate verification
	}

	// Set up HTTP transport with TLS and proxy
	tr := &http.Transport{
		TLSClientConfig: tlsConfig,
	}
	if sec.proxyUrl != nil {
		tr.Proxy = http.ProxyURL(sec.proxyUrl)
	}

	// Parse and validate the URL
	u, err := url.Parse(urlAsString)
	if err != nil {
		return fmt.Errorf("invalid url for file download: %v", err)
	}

	// Enforce HTTPS if not allowed to use HTTP
	if !sec.allowHttp && u.Scheme == "http" {
		return fmt.Errorf("only secure encrypted HTTPS protocol is allowed. Downloads via HTTP are blocked: %v", urlAsString)
	}

	// Use a temporary file for download, to avoid partial file issues
	dest := destinationPath + ".dat"

	httpClient := &http.Client{
		Transport: tr,
		Timeout:   0, // No timeout for large downloads, set as needed
	}

	// Context for cancellation support
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create grab client and request
	client := grab.NewClient()
	client.HTTPClient = httpClient

	// Create a new grab request for the destination file and URL
	req, err := grab.NewRequest(dest, urlAsString)
	if err != nil {
		return fmt.Errorf("Failed to create request %s: %w", urlAsString, err)
	}
	req = req.WithContext(ctx)

	// Print start message
	DoPrint(fmt.Sprintf("downloading %v...\n", req.URL()))

	attemptCount := 0 // Track retry attempts

	// Start downloading with retry logic
	for {
		resp := client.Do(req)
		if resp == nil {
			return fmt.Errorf("failed to start download: grab client was not created")
		}

		// Get content length and set up progress reporting
		lenContent := resp.Size()
		divisor := int64(1)
		unit := "Bytes"
		var lenContentConvertedDecimal float64

		if lenContent == -1 {
			// Unknown file size
			DoPrint(fmt.Sprintf("Downloading file from %v (unknown size)...\n", urlAsString))
		} else if lenContent == 0 {
			// Zero-length file is an error
			return fmt.Errorf("downloaded file %v has zero length", urlAsString)
		} else {
			// Convert size for human-readable progress
			divisor, unit = conversionDivisor(lenContent)
			lenContentConvertedDecimal = float64(lenContent) / float64(divisor)
			DoPrint(fmt.Sprintf("Downloading "+precisionFormatterForDivisor(divisor)+" %s from %v ...\n",
				lenContentConvertedDecimal, unit, urlAsString))
		}

		// Progress loop: print progress every second until download is complete or cancelled
		for !resp.IsComplete() {
			if GetCancelToken() {
				DoPrint("Download cancelled.\n")
				cancel() // Cancel the context
				break    // Exit progress loop immediately
			}

			printout, makeAPrint := calculateProgressDownload(lenContent, lenContentConvertedDecimal, resp.BytesComplete(), divisor, unit, sec.showPercentage, false)
			if makeAPrint {
				DoPrint(printout)
			}
			time.Sleep(1 * time.Second)
		}

		// Check for errors after download attempt
		err := resp.Err()
		if err != nil {
			DoPrint(fmt.Sprintf("Error during download: %v\n", err))
			// Retry if the error is considered resumable
			if isResumableError(err, attemptCount) {
				attemptCount++
				sleepTime := time.Duration(attemptCount) * time.Second
				DoPrint(fmt.Sprintf("Download retry, attempt %d out of %d, sleep time secs: %v \n", attemptCount, maxAttemptCount, sleepTime))
				time.Sleep(sleepTime)
			} else {
				DoPrint("Download aborted\n")
				return err
			}
		} else {
			// Final progress printout on success
			printout, makeAPrint := calculateProgressDownload(lenContent, lenContentConvertedDecimal, resp.BytesComplete(), divisor, unit, sec.showPercentage, true)
			if makeAPrint {
				DoPrint(printout)
			}
			break
		}
	}

	// Rename the temporary file to the final destination
	if err := os.Rename(dest, destinationPath); err != nil {
		return fmt.Errorf("failed to rename %s to %s: %w", dest, destinationPath, err)
	}

	DoPrint(fmt.Sprintf("Downloaded file: %s\n", destinationPath))

	// Optional: verify file hash if provided
	if hash != "" {
		matches, err := HashFileMatches(destinationPath, hash)
		if err != nil {
			return fmt.Errorf("hashing error: %w", err)
		}
		if !matches {
			return fmt.Errorf("hash mismatch for downloaded file")
		}
	}
	return nil
}

// isResumableError determines if an error is considered resumable (i.e., should trigger a retry)
// based on error type, error message, and attempt count.
func isResumableError(err error, attemptCount int) bool {
	if err == nil {
		return false
	}
	// List of substrings that indicate a resumable network error
	resumableErrorsText := []string{
		"connection reset",
		"broken pipe",
		"connection attempt failed",
		"wsarecv",
		"timeout",
		"temporarily unavailable",
		"connection refused",
		"connection aborted",
		"unreachable",
		"unexpected eof",
		"bad record mac",
	}
	// Helper function to check if error string contains any known resumable error substring
	checkErrorText := func(errStr string) bool {
		for _, text := range resumableErrorsText {
			if strings.Contains(errStr, text) && attemptCount <= maxAttemptCount {
				return true
			}
		}
		return false
	}

	// Check for specific IO errors that are typically resumable
	if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.ErrClosedPipe) {
		return true && attemptCount <= maxAttemptCount
	}

	// Check for network timeout errors
	var nerr net.Error
	if errors.As(err, &nerr) {
		if nerr.Timeout() {
			return true && attemptCount <= maxAttemptCount
		}
	}

	// Check for known error substrings
	if checkErrorText(strings.ToLower(err.Error())) && attemptCount <= maxAttemptCount {
		return true
	}

	return false
}
