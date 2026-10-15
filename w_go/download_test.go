/*
Copyright © 2025 Silicon Labs
*/

package w_go

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ---------- Server Setup -----------
// Utility test code for setting up servers for download algorithms

// Returns a new test server configured for download testing. Caller should close.
func startTestHTTPServer() *httptest.Server {
	// a test server handler effectively creates a mini virtual file system of files of differing sizes to download.
	// these files are provided to algorithms at a rate that ensures that all 'loop and show download progress'
	// algorithms have a chance to operate.
	ts := httptest.NewServer(
		http.HandlerFunc(downloadServerHandler),
	)
	return ts
}

func downloadServerHandler(w http.ResponseWriter, r *http.Request) {
	// switchboard test urls to different objects.
	item := r.URL
	if item.Path == "/lyric1k" {
		fmt.Fprint(w, create1KData())
	} else if item.Path == "/lyricLessThan1k" {
		fmt.Fprint(w, createLessThan1KData())
	} else {
		w.WriteHeader(http.StatusNotFound)
	}
}

// Creates an aproximently 1K sized string data for use as a return for a server handler. The actual data is just a constant
// repeat of the same lyrics, so it can be used for equality verification and ordering.
func create1KData() string {
	return createData(true)
}

func createLessThan1KData() string {
	return createData(false)
}

func createData(bytesOrK bool) string {
	// ASCII uses one byte, so if we stick with ASCII we just need >= 1024 * 10 characters for 1K of data.
	lyrics :=
		`The ticktock of time allows me to see
An authent to an echo
New butterfly to a cocoon
The swan to ugly duckling
The lake to an ocean

The deep times awake
As I can calm myself to yesterday
The flower has fallen its petals
Out of the petals a cradle I will

My cradle rocks with the waves of time
The time of beauty will never be the same
Falling again has no man's knowing
Please take me, take me with thee

Now I hear my mother from the deep
Sing me a lullaby of
Eternal Sleep
With thou replant the plaster call
This and silence we seek to reborn

`
	size := len(lyrics)
	// The diff between a bytes download and a K download is a single threshold -- either we go over 1K or slightly under it.
	modifier := 0
	if bytesOrK {
		modifier = 1
	}
	return strings.Repeat(lyrics, (1024/size)+modifier)
}

func newHistoryLineConsumer() *lcHistory {
	hist := lcHistory{lc: nil, history: make([]string, 0)}
	hist.lc = func(s string) {
		hist.history = append(hist.history, s)
	}
	return &hist
}

type lcHistory struct {
	lc      func(string)
	history []string
}

// ---------- Actual Tests ----------

func TestDownloadLine(t *testing.T) {
	workArea := t.TempDir()

	standardTestOptions := DownloadOptions{
		skipCertCheck:  true,
		proxyUrl:       nil,
		allowHttp:      true,
		showPercentage: true,
	}

	// Fire up test server
	ts := startTestHTTPServer()
	defer ts.Close()

	// Individual Test Cases
	tests := []struct {
		// inputs
		url string
		// expected results
		expectedFifties []string
		expectedTotal   string
	}{
		// ----------- 1K download (reports in KB)
		{
			url:             "/lyric1k",
			expectedFifties: []string{"0.54 KB"},
			expectedTotal:   "1.07 KB",
		},
		// ----------- Less than 1K download (reports in bytes)
		{
			url:             "/lyricLessThan1k",
			expectedFifties: []string{"275 Bytes"},
			expectedTotal:   "549 Bytes",
		},
		// ----------- Intentionally omit MB and GB download. If logic for above works and there isn't a stupid mistake
		// this will work, and there is no reason to waste time generating a GB of data over time. More targeted testing
		// will ensure the composite algorithms that make up the byte reporting work.
		// In practise, just adding a 1MB test is extremely taxing, time consuming, and not bloody worth it.
	}

	// Primary Test Runner for all test cases
	for _, caseData := range tests {
		// intercept console print statements so we can actually see what is happening. Always replace
		// the line conusmer so its new history per test.
		downloadLineHistory := newHistoryLineConsumer()
		SetLineConsumer(downloadLineHistory.lc)

		foreverMoments := filepath.Join(workArea, "download.txt")
		err := DownloadFileFromUrl(ts.URL+caseData.url, foreverMoments, &standardTestOptions, "")
		if err != nil {
			t.Errorf("test server handler unexpectedly could not service request: %v", err)
		} else {
			history := downloadLineHistory.history
			// First, there is a "Downloading X from <destination>" that is printed out before any of the download
			// progress starts. make sure THAT gets converted too.
			expectedPreamble := "Downloading " + caseData.expectedTotal + " from " + ts.URL + caseData.url + " ...\n"
			if history[0] != expectedPreamble {
				t.Errorf("Initial download preamble is unexpected. Wanted '%s' but got '%s'", expectedPreamble, history[0])
			}

			// Search for the 50% marker (due to download logic there will always be a printout per percentage)
			// and ensure it matches the math we expect for this download.
			theFiftyPercent, found := findTheFifty(history)
			if !found {
				t.Errorf("no expected 50 percent printout in history: \n%s", strings.Join(history, "\n"))
			} else {
				// If multiple 50% were printed, the actual value may be rounded so multiple potential
				// strings are acceptable.
				var hadProperMath bool
				for _, potential := range caseData.expectedFifties {
					if strings.Contains(theFiftyPercent, potential) {
						hadProperMath = true
						break
					}
				}
				if !hadProperMath {
					t.Errorf("50 percent printout did not contain expected values. We wanted one of %s but got: %s . History: \n%s",
						strings.Join(caseData.expectedFifties, ","), theFiftyPercent, strings.Join(history, "\n"))
				}

				if !strings.Contains(theFiftyPercent, caseData.expectedTotal) {
					t.Errorf("Printout did not accurately represent the total file size. We wanted %s but got %s . History: \n%s",
						caseData.expectedTotal, theFiftyPercent, strings.Join(history, "\n"))
				}
			}
		}
	}
}

// Find the 50% printout (first if there are multiple) and returns the string for it.
func findTheFifty(history []string) (string, bool) {
	for _, line := range history {
		if strings.Contains(line, "50%") {
			return line, true
		}
	}

	return "", false
}

// Tests the progress printer per line in isolation. This cannot test that the downloader is sending the right inputs
// as the download test does, but it can test with a larger variety of inputs that is not feasible to test in the
// download tests (such as file sizes above 1K, which would take too long to test with)
func TestPrintProgressDownload(t *testing.T) {
	tests := []struct {
		// Input (excluding what can be calculated that is only injected for performance reasons to avoid unecessary recalculations)
		lenContent           int64
		totalDownloadedBytes int64
		divisor              int64
		unit                 string
		showPercentage       bool
		done                 bool

		// Expected result
		printout    string
		shouldPrint bool
	}{
		// ----------- Megabyte rendering
		{
			// +4 is a slight modifier to tip it over the edge without affecting percentage that much.
			lenContent:           ((1024 * 1024) + 4),
			totalDownloadedBytes: (1024 * 512),
			divisor:              (1024 * 1024),
			unit:                 "MB",
			showPercentage:       true,
			done:                 false,

			printout:    "49%: Downloaded 0.50 MB out of 1.00 MB...\r",
			shouldPrint: true,
		},
		// ---------- Gigabyte rendering
		{
			lenContent:           ((1024 * 1024 * 1024) + 4),
			totalDownloadedBytes: (1024 * 1024 * 512),
			divisor:              (1024 * 1024 * 1024),
			unit:                 "GB",
			showPercentage:       true,
			done:                 false,

			printout:    "49%: Downloaded 0.50 GB out of 1.00 GB...\r",
			shouldPrint: true,
		},
		// ---------- Final Download Rendering
		{
			lenContent:           420,
			totalDownloadedBytes: 420,
			divisor:              1,
			unit:                 "Bytes",
			showPercentage:       true,
			done:                 true,

			printout:    "100%: Downloaded 420 Bytes out of 420 Bytes. Done!\n",
			shouldPrint: true,
		},
		// ---------- Final Download Rendering even if not showing percentage
		{
			lenContent:           420,
			totalDownloadedBytes: 420,
			divisor:              1,
			unit:                 "Bytes",
			showPercentage:       false,
			done:                 true,

			printout:    "100%: Downloaded 420 Bytes out of 420 Bytes. Done!\n",
			shouldPrint: true,
		},
		// ---------- Render nothing is not showing percentage nor not done downloading
		{
			lenContent:           420,
			totalDownloadedBytes: 210,
			divisor:              1,
			unit:                 "Bytes",
			showPercentage:       false,
			done:                 false,

			printout:    "",
			shouldPrint: false,
		},
	}

	for _, testCase := range tests {
		convertedDecimal := float64(testCase.lenContent) / float64(testCase.divisor)
		printout, shouldPrint := calculateProgressDownload(testCase.lenContent, convertedDecimal, testCase.totalDownloadedBytes,
			testCase.divisor, testCase.unit, testCase.showPercentage, testCase.done)

		if shouldPrint != testCase.shouldPrint {
			t.Errorf("Result disagrees whether it should print or not: expected %t but was %t. Test Case: %+v",
				testCase.shouldPrint, shouldPrint, testCase)
		} else if printout != testCase.printout {
			t.Errorf("Incorret printout: expected '%s' but was '%s' . Test Case: %+v", testCase.printout, printout, testCase)
		}
	}

}

func TestDownloadOptions(t *testing.T) {
	const proxyEnvVar = "HTTPS_PROXY_TEST"
	const proxyValue = "my.proxyvalu.com:1234"

	defer func() {
		os.Unsetenv(proxyEnvVar)
	}()

	err := os.Setenv(proxyEnvVar, proxyValue)
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}

	options := DefaultSecurityOptions()
	err = options.SetProxyFromEnvVar(proxyEnvVar)
	assert.Nil(t, err)
	assert.Equal(t, proxyValue, options.GetProxy())

	err = options.SetProxy("")
	assert.Nil(t, err)
	assert.Equal(t, "", options.GetProxy())

	err = options.SetProxy("0x454$$$http:\\blah")
	assert.NotNil(t, err)

	err = os.Setenv(proxyEnvVar, "")
	if err != nil {
		fmt.Println(err)
		os.Exit(-1)
	}
	err = options.SetProxyFromEnvVar(proxyEnvVar)
	assert.Nil(t, err)
	assert.Equal(t, "", options.GetProxy())
}
