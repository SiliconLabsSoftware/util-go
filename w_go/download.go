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
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// Divisors : read as 'Bytes per <converted type>'
// it is expected the compiler convert to >> shifts when needed, since we still use these values for
// double precision division as well for reporting purposes.
const kb int64 = 1024
const mb int64 = 1024 * kb
const gb int64 = 1024 * mb

// effectively intended immutable -- do not modify at runtime. Order to try divisors before reporting which one
// to use. Both slices MUST be the same size for conversion algorithms to operate correctly.
var divOrder = []int64{1, kb, mb, gb}
var divUnits = []string{"Bytes", "KB", "MB", "GB"}

type DownloadOptions struct {
	skipCertCheck   bool
	proxyUrl        *url.URL
	allowHttp       bool
	showPercentage  bool
	overrideOs      string // If "", then no override.
	overrideArch    string // If "", then no override.
	allowSiteErrors bool
	noRedownload    bool
}

// SetProxy func
func (dso *DownloadOptions) SetProxy(proxyS string) error {
	if proxyS == "" {
		dso.proxyUrl = nil
		return nil
	}
	url, err := url.Parse(proxyS)
	if err != nil {
		return err
	}
	dso.proxyUrl = url
	return nil
}

// SetProxyFromEnvVar func
func (dso *DownloadOptions) SetProxyFromEnvVar(envVar string) error {
	proxyStr := os.Getenv(envVar)
	if proxyStr != "" {
		return dso.SetProxy(proxyStr)
	}
	dso.proxyUrl = nil
	return nil
}

// GetProxy func
func (dso *DownloadOptions) GetProxy() string {
	if dso.proxyUrl != nil {
		return dso.proxyUrl.String()
	}
	return ""
}

func (dso *DownloadOptions) SetOverride(overrideOs string, overrideArch string) {
	dso.overrideOs = overrideOs
	dso.overrideArch = overrideArch
}

// Returns the override OS, or "" if none is set.
func (dso *DownloadOptions) GetOverrideOs() string {
	return dso.overrideOs
}

// Returns the override Arch, or "" if none is set.
func (dso *DownloadOptions) GetOverrideArch() string {
	return dso.overrideArch
}
func (dso *DownloadOptions) SetSkipCertCheck(skipCertCheck bool) {
	dso.skipCertCheck = skipCertCheck
}

func (dso *DownloadOptions) SetNoRedownload(noRedownload bool) {
	dso.noRedownload = noRedownload
}

func (dso *DownloadOptions) NoRedownload() bool {
	return dso.noRedownload
}

func (dso *DownloadOptions) SetAllowHttp(allowHttp bool) {
	dso.allowHttp = allowHttp
}

func (dso *DownloadOptions) SetShowPercentage(showPercentage bool) {
	dso.showPercentage = showPercentage
}

func (dso *DownloadOptions) SetAllowSiteErrors(allow bool) {
	dso.allowSiteErrors = allow
}

func (dso *DownloadOptions) GetAllowSiteErrors() bool {
	return dso.allowSiteErrors
}

// Returns the default security options.
func DefaultSecurityOptions() *DownloadOptions {
	s := DownloadOptions{
		skipCertCheck:   false,
		proxyUrl:        nil,
		allowHttp:       false,
		showPercentage:  !IsInsideGithubActions(),
		overrideOs:      "",
		overrideArch:    "",
		allowSiteErrors: false,
		noRedownload:    false,
	}
	return &s
}

type DownloadInstruction struct {
	UrlAsString     string
	DestinationPath string
	Hash            string
}

func downloadFileInternal(instruction DownloadInstruction, sec *DownloadOptions, printer func(string)) error {
	if sec == nil {
		sec = DefaultSecurityOptions()
	}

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

	client := &http.Client{Transport: tr}

	u, err := url.Parse(instruction.UrlAsString)
	if err != nil {
		return fmt.Errorf("invalid url for file download: %v", err)
	}

	if !sec.allowHttp && u.Scheme == "http" {
		return fmt.Errorf("only secure encrypted HTTPS protocol is allowed. Downloads via HTTP are blocked: %v", instruction.UrlAsString)
	}

	response, err := client.Get(instruction.UrlAsString)
	if err != nil {
		return fmt.Errorf("failed GET request to download file: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("URL %s; HTTP error: %v", instruction.UrlAsString, response.StatusCode)
	}
	defer response.Body.Close()
	lenContent := response.ContentLength

	divisor := int64(1)
	unit := "Bytes"
	var lenContentConvertedDecimal float64

	switch lenContent {
	case -1:
		printer(fmt.Sprintf("Downloading file from %v (unknown size)...\n", instruction.UrlAsString))
	case 0:
		return fmt.Errorf("downloaded file %v has zero length", instruction.UrlAsString)
	default:
		divisor, unit = conversionDivisor(lenContent)
		lenContentConvertedDecimal = float64(lenContent) / float64(divisor)
		printer(fmt.Sprintf("Downloading "+precisionFormatterForDivisor(divisor)+" %s from %v ...\n",
			lenContentConvertedDecimal, unit, instruction.UrlAsString))
	}

	output, err := os.Create(instruction.DestinationPath)
	if err != nil {
		return fmt.Errorf("downloader cannot create destination: %v", err)
	}
	defer output.Close()
	var chunk int64
	if lenContent == -1 {
		chunk = 8192
	} else if lenContent > 100 {
		chunk = lenContent / 100
	} else {
		chunk = lenContent
	}

	cnt := 0
	var totalDownloaded int64
	for {
		if GetCancelToken() {
			printer("Download cancelled.\n")
			output.Close()
			return os.Remove(instruction.DestinationPath)
		}
		written, err := io.CopyN(output, response.Body, chunk)
		totalDownloaded += written

		if err == io.EOF {
			printout, makeAPrint := calculateProgressDownload(lenContent, lenContentConvertedDecimal, totalDownloaded, divisor, unit, sec.showPercentage, true)
			if makeAPrint {
				printer(printout)
			}

			break
		} else if err != nil {
			return fmt.Errorf("downloading content encountered an issue: %v", err)
		} else {
			printout, makeAPrint := calculateProgressDownload(lenContent, lenContentConvertedDecimal, totalDownloaded, divisor, unit, sec.showPercentage, false)
			if makeAPrint {
				printer(printout)
			}
			cnt++
		}
	}

	if instruction.Hash != "" {
		matches, err := HashFileMatches(instruction.DestinationPath, instruction.Hash)
		if err != nil {
			return fmt.Errorf("hashing error: %v", err)
		}
		if !matches {
			return fmt.Errorf("hash mismatch for downloaded file")
		}
	}
	return nil
}

// DownloadFile downloads a file described by the given DownloadInstruction.
// Hash inside DownloadInstruction should be in a format described by crypto.go file in this directory.
// If hash is an empty string, then no check is performed.
func DownloadFile(instruction DownloadInstruction, sec *DownloadOptions) error {
	return downloadFileInternal(instruction, sec, DoPrint)
}

// DownloadMultipleFiles downloads all given files in parallel using goroutines.
// Progress is displayed on a single line, showing how many files are complete
// and the latest progress from the active downloads.
func DownloadMultipleFiles(instructions []DownloadInstruction, sec *DownloadOptions) error {
	if len(instructions) == 0 {
		return nil
	}
	if sec == nil {
		sec = DefaultSecurityOptions()
	}

	n := len(instructions)

	type progressUpdate struct {
		index   int
		message string
		done    bool
	}

	progressCh := make(chan progressUpdate, n*10)
	errs := make([]error, n)
	var wg sync.WaitGroup

	displayDone := make(chan struct{})
	go func() {
		defer close(displayDone)
		completed := 0
		for update := range progressCh {
			if update.done {
				completed++
			}
			label := filepath.Base(instructions[update.index].DestinationPath)
			fmt.Printf("\r\033[K[%d/%d done] %s: %s", completed, n, label, update.message)
		}
		fmt.Println()
	}()

	for i, inst := range instructions {
		wg.Add(1)
		go func(idx int, instruction DownloadInstruction) {
			defer wg.Done()
			printer := func(s string) {
				s = strings.TrimRight(s, "\r\n")
				if strings.HasPrefix(s, "Downloading ") {
					return
				}
				progressCh <- progressUpdate{index: idx, message: s}
			}
			errs[idx] = downloadFileInternal(instruction, sec, printer)
			if errs[idx] != nil {
				progressCh <- progressUpdate{index: idx, message: fmt.Sprintf("Error: %v", errs[idx]), done: true}
			} else {
				progressCh <- progressUpdate{index: idx, message: "Done!", done: true}
			}
		}(i, inst)
	}

	wg.Wait()
	close(progressCh)
	<-displayDone

	var errMsgs []string
	for i, err := range errs {
		if err != nil {
			errMsgs = append(errMsgs, fmt.Sprintf("%s: %v", instructions[i].UrlAsString, err))
		}
	}
	if len(errMsgs) > 0 {
		return fmt.Errorf("failed to download %d file(s):\n%s", len(errMsgs), strings.Join(errMsgs, "\n"))
	}
	return nil
}

// DownloadFileFromUrl function downloads a file from a given URL and puts it into the
// destination path.
// destinationPath should be a file name, not just a folder.
// hash should be in a format described by crypto.go file in this directory.
// if you pass in empty string, then no check is performed.
func DownloadFileFromUrl(urlAsString string,
	destinationPath string,
	sec *DownloadOptions,
	hash string) error {
	return DownloadFile(DownloadInstruction{
		UrlAsString:     urlAsString,
		DestinationPath: destinationPath,
		Hash:            hash,
	}, sec)
}

// returns a format string for a floating point whose decimal value is sane with regards to the given
// divisor. For instance, a download in only Bytes doesn't require irrelevant decimal points.
func precisionFormatterForDivisor(divisor int64) string {
	if divisor == 1 {
		return "%.0f"
	} else {
		return "%.2f"
	}
}

// returns the string to print for download progress, doing any necessary formatting based on the unit of measurement and the
// actual floating point values of download and total length.
// returns as second true if a print should occur, false if no print is needed.
func calculateProgressDownload(lenContent int64, lenContentConvertedDecimal float64,
	totalDownloadedBytes int64, divisor int64, unit string,
	showPercentage bool, done bool) (string, bool) {

	if done || showPercentage { // don't bother calculating anything if we aren't even going to print something.

		totalDownloadConverted := float64(totalDownloadedBytes) / float64(divisor)

		// Formatting: Precision is based on unit
		// Bytes get integer precision.
		// KB, MB and GB get floating point to 2 decimal places.
		// TB and above will just be represented by GB, but if there ever exists a package in the TB range
		// then I think the packager may have severely misunderstood the purpose of breaking things into
		// packages in the first place. I will await ten years from now when 400K isn't enough for everyone
		// and am proven wrong.
		precisionFormat := precisionFormatterForDivisor(divisor)

		var preamble string
		if lenContent == -1 {
			// For unknown content length, just show how much we've downloaded so far
			preamble = fmt.Sprintf("Downloaded "+precisionFormat+" %s (unknown total size).",
				totalDownloadConverted, unit)
		} else {
			percentage := (100 * totalDownloadedBytes) / lenContent
			preamble = fmt.Sprintf("%v%%: Downloaded "+precisionFormat+" %s out of "+precisionFormat+" %s.",
				percentage, totalDownloadConverted, unit, lenContentConvertedDecimal, unit)
		}

		if done {
			return preamble + " Done!\n", true
		} else {
			return preamble + "..\r", true
		}
	}

	return "", false
}

// returns a divisor to use for reporting download progress. This will return the best-fit divisor
// for the size indicated. The divisor may either be
// 1(B), 1024 (KB), 1024 * 1024 (MB), or 1024 * 1024 * 1024 (GB).
// The divisor consists of an actual integer divider, and the unit it would represent.
func conversionDivisor(totalBytes int64) (int64, string) {
	for i, div := range divOrder {
		converted := totalBytes / div
		if converted < 1024 {
			return div, divUnits[i]
		}
	}

	// else the size is so big that it's beyond the next unit. Just show the latest unit in that case.
	lastSizeIndex := len(divOrder) - 1
	return divOrder[lastSizeIndex], divUnits[lastSizeIndex]
}

var cancelToken atomic.Bool

// SetCancelToken func - sets cancelToken to true or false
// if true - current operation will be cancelled
func SetCancelToken(cancel bool) {
	cancelToken.Store(cancel)
}

// GetCancelToken func
func GetCancelToken() bool {
	return cancelToken.Load()
}
