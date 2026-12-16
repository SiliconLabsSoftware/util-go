// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// This package is used to read and write ISD files.

package w_isd

import (
	"bufio"
	"errors"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type IsdInput struct {
	InputFile     string
	TempDir       string
	RealTime      int64
	StackId       int64
	SecurityLevel int8
	DecryptorType string
	Segments      []IsdSegment
}

type IsdSegment struct {
	RealTimeStart    int64
	RealTimeEnd      int64
	MicrosecondStart int64
	MicrosecondEnd   int64
	EventCount       int32
	FileName         string
}

func (ii *IsdInput) TotalEvents() int {
	total := 0
	for _, s := range ii.Segments {
		total += int(s.EventCount)
	}
	return total
}

func createIsdSegment(raw string) (*IsdSegment, error) {
	s := strings.Split(raw, ":")
	if len(s) == 6 {
		rts, err := strconv.ParseInt(s[0], 10, 64)
		if err != nil {
			return nil, errors.New("invalid segment file format, need integer for realTimeStart")
		}
		rte, err := strconv.ParseInt(s[1], 10, 64)
		if err != nil {
			return nil, errors.New("invalid segment file format, need integer for realTimeEnd")
		}
		usecs, err := strconv.ParseInt(s[2], 10, 64)
		if err != nil {
			return nil, errors.New("invalid segment file format, need integer for microsecondStart")
		}
		usece, err := strconv.ParseInt(s[3], 10, 64)
		if err != nil {
			return nil, errors.New("invalid segment file format, need integer for microsecondEnd")
		}
		count, err := strconv.ParseInt(s[4], 10, 32)
		if err != nil {
			return nil, errors.New("invalid segment file format, need integer for count")
		}
		return &IsdSegment{
			RealTimeStart:    rts,
			RealTimeEnd:      rte,
			MicrosecondStart: usecs,
			MicrosecondEnd:   usece,
			EventCount:       int32(count),
			FileName:         s[5],
		}, nil
	} else if len(s) == 4 {
		rts, err := strconv.ParseInt(s[0], 10, 64)
		if err != nil {
			return nil, errors.New("invalid segment file format, need integer for realTimeStart")
		}
		rte, err := strconv.ParseInt(s[1], 10, 64)
		if err != nil {
			return nil, errors.New("invalid segment file format, need integer for realTimeEnd")
		}
		count, err := strconv.ParseInt(s[2], 10, 32)
		if err != nil {
			return nil, errors.New("invalid segment file format, need integer for count")
		}
		return &IsdSegment{
			RealTimeStart:    rts,
			RealTimeEnd:      rte,
			MicrosecondStart: -1,
			MicrosecondEnd:   -1,
			EventCount:       int32(count),
			FileName:         s[3],
		}, nil

	} else {
		return nil, errors.New("invalid segment file format, need 6 tokens per line")
	}
}

func createIsdInput(tempDir string, inputFile string) *IsdInput {
	return &IsdInput{RealTime: 0, Segments: []IsdSegment{}, TempDir: tempDir, InputFile: inputFile}
}

// Create a PCAPNG stream into a file, using buffered writing.
func OpenIsdFile(isdFilePath string) (*IsdInput, error) {

	tempDir, err := os.MkdirTemp("", "isd")
	if err != nil {
		return nil, err
	}

	err = w_go.Unzip(isdFilePath, tempDir)
	if err != nil {
		return nil, err
	}

	// Create the base IsdOnput object.
	isdInput := createIsdInput(tempDir, isdFilePath)

	// Locate segments.file, which is what lists the events.log files.
	segmentFilePath := filepath.Join(tempDir, "segments.file")
	segmentFile, err := os.Open(segmentFilePath)
	if err != nil {
		// We leave an empty segments array. It is what it is.
		isdInput.Segments = []IsdSegment{}
	} else {
		// Parse the segments file into an array of Segments objects.
		defer segmentFile.Close()
		fileScanner := bufio.NewScanner(segmentFile)
		for fileScanner.Scan() {
			line := fileScanner.Text()
			segment, err := createIsdSegment(line)
			if err != nil {
				return nil, err
			}
			isdInput.Segments = append(isdInput.Segments, *segment)
		}
	}

	// Read the info.file
	infoFilePath := filepath.Join(tempDir, "info.file")
	infoFile, err := os.Open(infoFilePath)
	if err != nil {
		// No info.file. We can live withouth it.
	} else {
		// Parse info file.
		defer infoFile.Close()
		infoScanner := bufio.NewScanner(infoFile)
		for infoScanner.Scan() {
			line := infoScanner.Text()
			if strings.HasPrefix(line, "realTime=") {
				realTime, err := strconv.ParseInt(strings.TrimPrefix(line, "realTime="), 10, 64)
				if err == nil {
					isdInput.RealTime = realTime
				}
			} else if strings.HasPrefix(line, "decryptorType=") {
				decryptorType := strings.TrimPrefix(line, "decryptorType=")
				isdInput.DecryptorType = decryptorType
			} else if strings.HasPrefix(line, "securityLevel=") {
				securityLevel, err := strconv.ParseInt((strings.TrimPrefix(line, "securityLevel=")), 10, 8)
				if err == nil {
					isdInput.SecurityLevel = int8(securityLevel)
				}
			} else if strings.HasPrefix(line, "stackId=") {
				stackId, err := strconv.ParseInt(strings.TrimPrefix(line, "StackId="), 10, 64)
				if err == nil {
					isdInput.StackId = stackId
				}
			}
		}
	}

	return isdInput, nil
}

func CloseIsdFile(isdInput *IsdInput) error {
	err := os.RemoveAll(isdInput.TempDir)
	if err != nil {
		return err
	}

	isdInput.TempDir = ""
	return nil
}
