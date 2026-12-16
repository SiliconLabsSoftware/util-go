// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_isd

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateIsdSegmentSixFields(t *testing.T) {
	seg, err := createIsdSegment("10:20:30:40:2:events.log")
	if err != nil {
		t.Fatal(err)
	}
	if seg.RealTimeStart != 10 || seg.RealTimeEnd != 20 || seg.MicrosecondStart != 30 || seg.MicrosecondEnd != 40 {
		t.Fatalf("times = %+v", seg)
	}
	if seg.EventCount != 2 || seg.FileName != "events.log" {
		t.Fatalf("segment = %+v", seg)
	}
}

func TestCreateIsdSegmentFourFields(t *testing.T) {
	seg, err := createIsdSegment("10:20:2:events.log")
	if err != nil {
		t.Fatal(err)
	}
	if seg.MicrosecondStart != -1 || seg.MicrosecondEnd != -1 {
		t.Fatalf("microseconds = %d %d", seg.MicrosecondStart, seg.MicrosecondEnd)
	}
	if seg.EventCount != 2 || seg.FileName != "events.log" {
		t.Fatalf("segment = %+v", seg)
	}
}

func TestCreateIsdSegmentRejectsBadLines(t *testing.T) {
	if _, err := createIsdSegment("10:20:2"); err == nil || !strings.Contains(err.Error(), "6 tokens") {
		t.Fatalf("short line error = %v", err)
	}
	if _, err := createIsdSegment("nope:20:30:40:2:events.log"); err == nil || !strings.Contains(err.Error(), "realTimeStart") {
		t.Fatalf("bad start error = %v", err)
	}
}

func TestTotalEvents(t *testing.T) {
	in := &IsdInput{Segments: []IsdSegment{{EventCount: 2}, {EventCount: 5}}}
	if got := in.TotalEvents(); got != 7 {
		t.Fatalf("TotalEvents() = %d, want 7", got)
	}
}

func TestOpenAndCloseIsdFile(t *testing.T) {
	zipPath := writeIsdZip(t, map[string]string{
		"segments.file": "10:20:30:40:2:a.log\n100:200:1:b.log\n",
		"info.file":     "realTime=1000\ndecryptorType=aes\nsecurityLevel=3\nstackId=9\n",
	})

	in, err := OpenIsdFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = CloseIsdFile(in) })

	if in.InputFile != zipPath || in.TempDir == "" {
		t.Fatalf("input = %+v", in)
	}
	if in.RealTime != 1000 || in.DecryptorType != "aes" || in.SecurityLevel != 3 {
		t.Fatalf("info = realtime %d decryptor %q level %d", in.RealTime, in.DecryptorType, in.SecurityLevel)
	}
	if len(in.Segments) != 2 || in.TotalEvents() != 3 {
		t.Fatalf("segments = %+v", in.Segments)
	}
	if in.Segments[1].MicrosecondStart != -1 || in.Segments[1].FileName != "b.log" {
		t.Fatalf("second segment = %+v", in.Segments[1])
	}

	temp := in.TempDir
	if err := CloseIsdFile(in); err != nil {
		t.Fatal(err)
	}
	if in.TempDir != "" {
		t.Fatalf("TempDir = %q after close", in.TempDir)
	}
	if _, err := os.Stat(temp); !os.IsNotExist(err) {
		t.Fatalf("temp dir %s still present: %v", temp, err)
	}
}

func TestOpenIsdFileWithoutSegments(t *testing.T) {
	zipPath := writeIsdZip(t, map[string]string{
		"info.file": "realTime=not-a-number\nsecurityLevel=999\n",
	})
	in, err := OpenIsdFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = CloseIsdFile(in) })
	if len(in.Segments) != 0 || in.RealTime != 0 || in.SecurityLevel != 0 {
		t.Fatalf("input = %+v", in)
	}
}

func TestOpenIsdFileRejectsBadSegment(t *testing.T) {
	zipPath := writeIsdZip(t, map[string]string{
		"segments.file": "not-a-segment\n",
	})
	if _, err := OpenIsdFile(zipPath); err == nil {
		t.Fatal("expected segment parse error")
	}
}

func TestOpenIsdFileMissingArchive(t *testing.T) {
	if _, err := OpenIsdFile(filepath.Join(t.TempDir(), "missing.isd")); err == nil {
		t.Fatal("expected error for missing archive")
	}
}

func writeIsdZip(t *testing.T, files map[string]string) string {
	t.Helper()
	zipPath := filepath.Join(t.TempDir(), "sample.isd")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return zipPath
}
