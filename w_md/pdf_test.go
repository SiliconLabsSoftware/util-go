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
}

func TestPdfToMarkdownPageHeadingsOptIn(t *testing.T) {
	path := filepath.Join("testdata", "sample.pdf")
	md, err := PdfToMarkdownWithOptions(path, Options{PageHeadings: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(md, "## Page 1") {
		t.Fatalf("expected page heading when opted in, got:\n%s", md)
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

func TestNormalizePageTextJoinsWordPerLine(t *testing.T) {
	in := "\n \n \nWelcome\n \nto\n \nVilla\n \nBiba\n \nDushi!\n \n \nWelcome\n \nto\n \nAruba,\n \n \n"
	got := normalizePageText(in)
	want := "Welcome to Villa Biba Dushi!\n\nWelcome to Aruba,"
	if got != want {
		t.Fatalf("normalizePageText() = %q, want %q", got, want)
	}
}

func TestNormalizePageTextKeepsParagraphBreaks(t *testing.T) {
	in := "Hello\nworld\n\n\nNext\nparagraph"
	got := normalizePageText(in)
	want := "Hello world\n\nNext paragraph"
	if got != want {
		t.Fatalf("normalizePageText() = %q, want %q", got, want)
	}
}

func TestOutlineTitleLevels(t *testing.T) {
	// Synthetic outline tree is not available without a PDF; test matcher helpers.
	if normalizeHeadingKey("  GENERAL   INFORMATION  ") != "general information" {
		t.Fatal("normalizeHeadingKey failed")
	}
	if !isListItem("● Add Dwight") || !isListItem("1. First") {
		t.Fatal("isListItem failed")
	}
	if isListItem("Just a sentence.") {
		t.Fatal("false positive list item")
	}
}

func TestHeadingLevelUsesFontSize(t *testing.T) {
	body := 12.0
	if headingLevelForLine(textLine{text: "Title", fontSize: 26}, body, nil) != 1 {
		t.Fatal("expected h1 for large font")
	}
	if headingLevelForLine(textLine{text: "Chapter", fontSize: 20}, body, nil) != 2 {
		t.Fatal("expected h2 for chapter-sized font")
	}
	if headingLevelForLine(textLine{text: "Section", fontSize: 16}, body, nil) != 3 {
		t.Fatal("expected h3 for section-sized font")
	}
	if headingLevelForLine(textLine{text: "Body text", fontSize: 12}, body, nil) != 0 {
		t.Fatal("expected body for normal font")
	}
	outline := map[string]int{"check-in procedure": 2}
	if headingLevelForLine(textLine{text: "Check-in procedure", fontSize: 12}, body, outline) != 2 {
		t.Fatal("expected outline match to win")
	}
}
