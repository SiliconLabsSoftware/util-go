/*
Copyright © 2026 Silicon Labs
*/

package w_md

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPdfToMarkdownSample(t *testing.T) {
	path := filepath.Join("testdata", "sample.pdf")
	md, err := PdfToMarkdown(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(md) == "" {
		t.Fatal("expected non-empty markdown")
	}
	if !strings.Contains(md, "## Page 1") {
		t.Fatalf("expected page heading, got:\n%s", md)
	}
}

func TestPdfToMarkdownWithoutHeadings(t *testing.T) {
	path := filepath.Join("testdata", "sample.pdf")
	md, err := PdfToMarkdownWithOptions(path, Options{PageHeadings: false})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(md, "## Page ") {
		t.Fatalf("did not expect page headings, got:\n%s", md)
	}
	if strings.TrimSpace(md) == "" {
		t.Fatal("expected non-empty markdown")
	}
}

func TestPdfReaderToMarkdown(t *testing.T) {
	path := filepath.Join("testdata", "sample.pdf")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = PdfReaderToMarkdown(bytes.NewReader(nil), 0)
	if err == nil {
		t.Fatal("expected error for empty pdf")
	}

	md, err := PdfReaderToMarkdown(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(md) == "" {
		t.Fatal("expected non-empty markdown")
	}
}

func TestPdfFileToMarkdownFile(t *testing.T) {
	src := filepath.Join("testdata", "sample.pdf")
	dst := filepath.Join(t.TempDir(), "out.md")
	if err := PdfFileToMarkdownFile(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) == "" {
		t.Fatal("expected non-empty output file")
	}
}

func TestPdfToMarkdownMissingFile(t *testing.T) {
	_, err := PdfToMarkdown(filepath.Join("testdata", "missing.pdf"))
	if err == nil {
		t.Fatal("expected error")
	}
}
