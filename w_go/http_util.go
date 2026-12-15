// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// DetectContentType reads the first 512 bytes of sourcefile and returns the
// MIME type (via http.DetectContentType), that buffer, and any open/read error.
func DetectContentType(sourcefile string) (contentType string, buff []byte, err error) {
	file, err := os.Open(sourcefile)
	if err != nil {
		return
	}
	defer file.Close()

	buff = make([]byte, 512)
	_, err = file.Read(buff)
	if err != nil {
		return
	}

	contentType = http.DetectContentType(buff)
	return
}

// HttpGet performs a plain GET (no product-specific headers) and returns the
// response body on HTTP 200. Use this for generic URLs such as distro/site JSON.
func HttpGet(uri string) ([]byte, error) {
	return HttpGetWithTimeout(uri, 0)
}

// HttpGetWithTimeout is like HttpGet but aborts the request if it exceeds timeout.
// A timeout of 0 uses the default HTTP client (no explicit overall timeout).
func HttpGetWithTimeout(uri string, timeout time.Duration) ([]byte, error) {
	client := http.DefaultClient
	if timeout > 0 {
		client = &http.Client{Timeout: timeout}
	}

	resp, err := client.Get(uri)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %s from %s", resp.Status, uri)
	}
	return body, nil
}
