// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_go

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// ChunkDownloadResult represents the result of downloading a chunk
type ChunkDownloadResult struct {
	Index      int
	StartByte  int64
	EndByte    int64
	Size       int64
	Downloaded int64
	Error      error
}

const (
	// DefaultNumWorkers is the default number of parallel download workers
	DefaultNumWorkers = 4
	// MinChunkSize is the minimum size of a chunk in bytes (1MB)
	MinChunkSize = 1 * 1024 * 1024
	// MaxNumWorkers is the maximum number of workers regardless of file size
	MaxNumWorkers = 16
	// ProgressReportInterval is how frequently to report download progress
	ProgressReportInterval = 500 * time.Millisecond
)

// ConcurentDownloadFileFromUrl downloads a file from a given URL in parallel chunks
// and writes it to the destination path.
// It automatically determines optimal number of workers based on file size.
func ConcurentDownloadFileFromUrl(urlAsString string, destinationPath string) error {
	return ConcurentDownloadFileFromUrlWithOptions(urlAsString, destinationPath, nil, "")
}

// ConcurentDownloadFileFromUrlWithOptions downloads a file from a given URL in parallel chunks
// and writes it to the destination path, with custom security options and hash verification.
func ConcurentDownloadFileFromUrlWithOptions(urlAsString string, destinationPath string, sec *DownloadOptions, hash string) error {
	if sec == nil {
		sec = DefaultSecurityOptions()
	}

	// Validate URL
	u, err := url.Parse(urlAsString)
	if err != nil {
		return fmt.Errorf("invalid url for file download: %v", err)
	}

	// Security check for HTTP
	if !sec.allowHttp && u.Scheme == "http" {
		return fmt.Errorf("only secure encrypted HTTPS protocol is allowed. Downloads via HTTP are blocked: %v", urlAsString)
	}

	// Create HTTP client with appropriate security settings
	client := createHTTPClient(sec)

	// Get file size using HEAD request
	fileSize, err := getFileSize(client, urlAsString)
	if err != nil {
		return err
	}

	// If file size is unknown, fallback to regular download
	if fileSize <= 0 {
		DoPrint("File size unknown, falling back to sequential download...\n")
		return DownloadFileFromUrl(urlAsString, destinationPath, sec, hash)
	}

	// Calculate optimal number of workers and chunk size
	numWorkers := calculateOptimalWorkers(fileSize)
	chunkSize := fileSize / int64(numWorkers)

	// For reporting
	divisor, unit := conversionDivisor(fileSize)
	fileSizeConverted := float64(fileSize) / float64(divisor)
	DoPrint(fmt.Sprintf("Downloading "+precisionFormatterForDivisor(divisor)+" %s from %v using %d workers...\n",
		fileSizeConverted, unit, urlAsString, numWorkers))

	// Create destination file
	destFile, err := os.Create(destinationPath)
	if err != nil {
		return fmt.Errorf("cannot create destination file: %v", err)
	}
	defer destFile.Close()

	// Pre-allocate the file to avoid fragmentation (if possible)
	err = destFile.Truncate(fileSize)
	if err != nil {
		DoPrint("Warning: Could not pre-allocate file size\n")
	}

	// Channel to collect results from worker goroutines
	resultsChan := make(chan ChunkDownloadResult, numWorkers)
	errorsChan := make(chan error, numWorkers)
	var wg sync.WaitGroup

	// Variable to track total downloaded bytes for progress reporting
	var totalDownloaded int64

	// Start a goroutine for reporting download progress
	progressDone := make(chan struct{})
	go reportDownloadProgress(fileSize, &totalDownloaded, divisor, unit, sec.showPercentage, progressDone)

	// Start worker goroutines for each chunk
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		startByte := int64(i) * chunkSize
		endByte := startByte + chunkSize - 1

		// Adjust the last chunk to include any remaining bytes
		if i == numWorkers-1 {
			endByte = fileSize - 1
		}

		go downloadChunk(client, urlAsString, destinationPath, i, startByte, endByte, resultsChan, errorsChan, &wg)
	}

	// Wait for all downloads to finish in a separate goroutine
	go func() {
		wg.Wait()
		close(resultsChan)
		close(errorsChan)
	}()

	// Process results and handle any errors
	for result := range resultsChan {
		if result.Error != nil {
			// Signal progress reporting to stop
			close(progressDone)

			// Clean up destination file
			destFile.Close()
			os.Remove(destinationPath)

			return fmt.Errorf("chunk %d download failed: %v", result.Index, result.Error)
		}

		atomic.AddInt64(&totalDownloaded, result.Downloaded)
	}

	// Check for errors in the error channel
	if len(errorsChan) > 0 {
		err := <-errorsChan

		// Signal progress reporting to stop
		close(progressDone)

		// Clean up destination file
		destFile.Close()
		os.Remove(destinationPath)

		return err
	}

	// Signal progress reporting to stop
	close(progressDone)

	// Ensure final progress report shows 100%
	printout, _ := calculateProgressDownload(fileSize, fileSizeConverted, fileSize, divisor, unit, sec.showPercentage, true)
	DoPrint(printout)

	// Verify hash if specified
	if hash != "" {
		matches, err := HashFileMatches(destinationPath, hash)
		if err != nil {
			return fmt.Errorf("hashing error: %v", err)
		}
		if !matches {
			return fmt.Errorf("hash mismatch for downloaded file")
		}
	}

	return nil
}

// createHTTPClient creates an HTTP client with the specified security options
func createHTTPClient(sec *DownloadOptions) *http.Client {
	tlsConfig := &tls.Config{}
	if sec.skipCertCheck {
		tlsConfig.InsecureSkipVerify = sec.skipCertCheck
	}

	tr := &http.Transport{
		TLSClientConfig: tlsConfig,
	}

	if sec.proxyUrl != nil {
		tr.Proxy = http.ProxyURL(sec.proxyUrl)
	}

	return &http.Client{Transport: tr}
}

// getFileSize sends a HEAD request to determine the file size
func getFileSize(client *http.Client, url string) (int64, error) {
	resp, err := client.Head(url)
	if err != nil {
		return -1, fmt.Errorf("HEAD request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return -1, fmt.Errorf("HEAD request failed with status: %d", resp.StatusCode)
	}

	return resp.ContentLength, nil
}

// calculateOptimalWorkers determines the optimal number of workers based on file size
func calculateOptimalWorkers(fileSize int64) int {
	if fileSize < MinChunkSize*2 {
		// For files smaller than 2MB, use just one worker
		return 1
	}

	// For larger files, calculate based on size but cap at max workers
	numWorkers := int(fileSize / MinChunkSize)
	if numWorkers > MaxNumWorkers {
		numWorkers = MaxNumWorkers
	}
	if numWorkers < DefaultNumWorkers {
		numWorkers = DefaultNumWorkers
	}

	return numWorkers
}

// downloadChunk downloads a specific byte range of the file and writes it to the destination
func downloadChunk(client *http.Client, urlAsString, destinationPath string, index int, startByte, endByte int64, resultsChan chan<- ChunkDownloadResult, errorsChan chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()

	result := ChunkDownloadResult{
		Index:     index,
		StartByte: startByte,
		EndByte:   endByte,
		Size:      endByte - startByte + 1,
	}

	// Create request with Range header
	req, err := http.NewRequest("GET", urlAsString, nil)
	if err != nil {
		result.Error = fmt.Errorf("failed to create request: %v", err)
		resultsChan <- result
		return
	}

	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", startByte, endByte))

	// Execute the request
	resp, err := client.Do(req)
	if err != nil {
		result.Error = fmt.Errorf("failed to execute request: %v", err)
		resultsChan <- result
		return
	}
	defer resp.Body.Close()

	// Check if the server supports range requests
	if resp.StatusCode != http.StatusPartialContent {
		result.Error = fmt.Errorf("server does not support range requests, status: %d", resp.StatusCode)
		resultsChan <- result
		return
	}

	// Open destination file for this chunk
	file, err := os.OpenFile(destinationPath, os.O_WRONLY, 0644)
	if err != nil {
		result.Error = fmt.Errorf("failed to open destination file: %v", err)
		resultsChan <- result
		return
	}
	defer file.Close()

	// Seek to the correct position in the file
	_, err = file.Seek(startByte, io.SeekStart)
	if err != nil {
		result.Error = fmt.Errorf("failed to seek in file: %v", err)
		resultsChan <- result
		return
	}

	// Read the response body in chunks and write to file
	buffer := make([]byte, 32*1024) // 32KB buffer
	var downloaded int64

	for {
		if GetCancelToken() {
			result.Error = fmt.Errorf("download cancelled by user")
			errorsChan <- result.Error
			return
		}

		n, err := resp.Body.Read(buffer)
		if n > 0 {
			// Write the bytes to the file
			written, writeErr := file.Write(buffer[:n])
			if writeErr != nil {
				result.Error = fmt.Errorf("failed to write to file: %v", writeErr)
				resultsChan <- result
				return
			}

			if written != n {
				result.Error = fmt.Errorf("written bytes (%d) doesn't match read bytes (%d)", written, n)
				resultsChan <- result
				return
			}

			downloaded += int64(written)
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			result.Error = fmt.Errorf("error reading response: %v", err)
			resultsChan <- result
			return
		}
	}

	result.Downloaded = downloaded
	resultsChan <- result
}

// reportDownloadProgress periodically reports the download progress
func reportDownloadProgress(totalSize int64, downloadedBytes *int64, divisor int64, unit string, showPercentage bool, done chan struct{}) {
	if !showPercentage {
		return
	}

	totalSizeConverted := float64(totalSize) / float64(divisor)
	ticker := time.NewTicker(ProgressReportInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			downloaded := atomic.LoadInt64(downloadedBytes)
			printout, makeAPrint := calculateProgressDownload(totalSize, totalSizeConverted, downloaded, divisor, unit, showPercentage, false)
			if makeAPrint {
				DoPrint(printout)
			}
		case <-done:
			return
		}
	}
}

// downloadChunkV2 downloads a specific byte range of the file using io.CopyN with 1KB chunks
// and writes it to the destination file at the correct offset
func downloadChunkV2(client *http.Client, urlAsString, destinationPath string, index int, startByte, endByte int64, resultsChan chan<- ChunkDownloadResult, errorsChan chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()

	result := ChunkDownloadResult{
		Index:     index,
		StartByte: startByte,
		EndByte:   endByte,
		Size:      endByte - startByte + 1,
	}

	// Create request with Range header
	req, err := http.NewRequest("GET", urlAsString, nil)
	if err != nil {
		result.Error = fmt.Errorf("failed to create request: %v", err)
		resultsChan <- result
		return
	}

	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", startByte, endByte))

	// Execute the request
	resp, err := client.Do(req)
	if err != nil {
		result.Error = fmt.Errorf("failed to execute request: %v", err)
		resultsChan <- result
		return
	}
	defer resp.Body.Close()

	// Check if the server supports range requests
	if resp.StatusCode != http.StatusPartialContent {
		result.Error = fmt.Errorf("server does not support range requests, status: %d", resp.StatusCode)
		resultsChan <- result
		return
	}

	// Open destination file for this chunk
	file, err := os.OpenFile(destinationPath, os.O_WRONLY, 0644)
	if err != nil {
		result.Error = fmt.Errorf("failed to open destination file: %v", err)
		resultsChan <- result
		return
	}
	defer file.Close()

	// Seek to the correct position in the file
	_, err = file.Seek(startByte, io.SeekStart)
	if err != nil {
		result.Error = fmt.Errorf("failed to seek in file: %v", err)
		resultsChan <- result
		return
	}
	// Define buffer and chunk size for copying
	buffer := make([]byte, 1024) // 1KB buffer size
	var downloaded int64

	// Download the content in 1KB chunks
	chunkSize := int64(1024)
	remainingBytes := result.Size
	currentOffset := startByte

	for remainingBytes > 0 {
		// Check for cancellation
		if GetCancelToken() {
			result.Error = fmt.Errorf("download cancelled by user")
			errorsChan <- result.Error
			return
		}

		// Determine chunk size for this iteration (might be less than 1KB for last chunk)
		bytesToRead := chunkSize
		if remainingBytes < chunkSize {
			bytesToRead = remainingBytes
		}

		// Read chunk from response body into buffer
		n, err := io.ReadFull(resp.Body, buffer[:bytesToRead])
		if n > 0 {
			// Write buffer to file
			written, writeErr := file.Write(buffer[:n])
			if writeErr != nil {
				result.Error = fmt.Errorf("failed to write to file: %v", writeErr)
				resultsChan <- result
				return
			}

			if int64(written) != int64(n) {
				result.Error = fmt.Errorf("written bytes (%d) doesn't match read bytes (%d)", written, n)
				resultsChan <- result
				return
			}

			downloaded += int64(n)
			remainingBytes -= int64(n)
			currentOffset += int64(n)
		}

		// Handle read errors
		if err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				// EOF is expected when we reach the end
				break
			}
			result.Error = fmt.Errorf("error reading response: %v", err)
			resultsChan <- result
			return
		}
	}

	// Ensure we downloaded the expected amount of data
	if downloaded != result.Size {
		result.Error = fmt.Errorf("expected to download %d bytes, but got %d bytes", result.Size, downloaded)
		resultsChan <- result
		return
	}

	result.Downloaded = downloaded
	resultsChan <- result
}
