// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_md

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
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

func TestDocxToMarkdownSample(t *testing.T) {
	path := writeSampleDocx(t)
	md, err := DocxToMarkdown(path)
	if err != nil {
		t.Fatal(err)
	}
	checks := []string{
		"# Chapter One",
		"## Section A",
		"Hello world.",
		"- First item",
		"- Second item",
	}
	for _, want := range checks {
		if !strings.Contains(md, want) {
			t.Fatalf("expected %q in:\n%s", want, md)
		}
	}
}

func TestFileToMarkdownDetectsDocx(t *testing.T) {
	path := writeSampleDocx(t)
	md, err := FileToMarkdown(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(md, "# Chapter One") {
		t.Fatalf("expected heading, got:\n%s", md)
	}
}

func TestFileToMarkdownDetectsPdf(t *testing.T) {
	path := filepath.Join("testdata", "sample.pdf")
	md, err := FileToMarkdown(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(md) == "" {
		t.Fatal("expected non-empty markdown")
	}
}

func TestFileToMarkdownFile(t *testing.T) {
	src := writeSampleDocx(t)
	dst := filepath.Join(t.TempDir(), "out.md")
	if err := FileToMarkdownFile(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "## Section A") {
		t.Fatalf("unexpected output:\n%s", got)
	}
}

func TestDetectFormatDocAndUnknown(t *testing.T) {
	_, err := DetectFormat("legacy.doc")
	if err == nil || !strings.Contains(err.Error(), ".docx") {
		t.Fatalf("expected legacy .doc error, got %v", err)
	}
	_, err = DetectFormat("legacy.xls")
	if err == nil || !strings.Contains(err.Error(), ".xlsx") {
		t.Fatalf("expected legacy .xls error, got %v", err)
	}
	_, err = DetectFormat("notes.txt")
	if err == nil {
		t.Fatal("expected unsupported format error")
	}
}

func TestExcelToMarkdownSample(t *testing.T) {
	path := writeSampleXlsx(t)
	md, err := ExcelToMarkdown(path)
	if err != nil {
		t.Fatal(err)
	}
	checks := []string{
		"## Sheet1",
		"| Name | Value |",
		"| --- | --- |",
		"| alpha | 1 |",
		"| beta | 2 |",
		"## Notes",
		"| Note |",
		"| hello |",
	}
	for _, want := range checks {
		if !strings.Contains(md, want) {
			t.Fatalf("expected %q in:\n%s", want, md)
		}
	}
}

func TestFileToMarkdownDetectsXlsx(t *testing.T) {
	path := writeSampleXlsx(t)
	md, err := FileToMarkdown(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(md, "## Sheet1") {
		t.Fatalf("expected sheet heading, got:\n%s", md)
	}
}

func TestDetectFormatXlsxByContent(t *testing.T) {
	dir := t.TempDir()
	xlsxPath := filepath.Join(dir, "book.bin")
	src := writeSampleXlsx(t)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(xlsxPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	format, err := DetectFormat(xlsxPath)
	if err != nil {
		t.Fatal(err)
	}
	if format != FormatXLSX {
		t.Fatalf("got %v, want xlsx", format)
	}
}

func TestExcelFileToMarkdownFile(t *testing.T) {
	src := writeSampleXlsx(t)
	dst := filepath.Join(t.TempDir(), "out.md")
	if err := ExcelFileToMarkdownFile(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "| alpha | 1 |") {
		t.Fatalf("unexpected output:\n%s", got)
	}
}

func TestExcelReaderToMarkdown(t *testing.T) {
	src := writeSampleXlsx(t)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	md, err := ExcelReaderToMarkdown(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(md, "## Notes") {
		t.Fatalf("expected Notes sheet, got:\n%s", md)
	}
}

func TestDetectFormatByContent(t *testing.T) {
	dir := t.TempDir()
	docxPath := filepath.Join(dir, "memo.bin")
	src := writeSampleDocx(t)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(docxPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	format, err := DetectFormat(docxPath)
	if err != nil {
		t.Fatal(err)
	}
	if format != FormatDOCX {
		t.Fatalf("got %v, want docx", format)
	}
}

func writeSampleDocx(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.docx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`,
		"word/document.xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Chapter One</w:t></w:r></w:p>
    <w:p><w:pPr><w:pStyle w:val="Heading2"/></w:pPr><w:r><w:t>Section A</w:t></w:r></w:p>
    <w:p><w:r><w:t>Hello </w:t></w:r><w:r><w:t>world.</w:t></w:r></w:p>
    <w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr><w:r><w:t>First item</w:t></w:r></w:p>
    <w:p><w:pPr><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr></w:pPr><w:r><w:t>Second item</w:t></w:r></w:p>
    <w:sectPr/>
  </w:body>
</w:document>`,
	}
	for name, contents := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeSampleXlsx(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.xlsx")
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := f.SetSheetName("Sheet1", "Sheet1"); err != nil {
		t.Fatal(err)
	}
	sheet1 := [][]any{
		{"Name", "Value"},
		{"alpha", 1},
		{"beta", 2},
	}
	for r, row := range sheet1 {
		for c, val := range row {
			cell, err := excelize.CoordinatesToCellName(c+1, r+1)
			if err != nil {
				t.Fatal(err)
			}
			if err := f.SetCellValue("Sheet1", cell, val); err != nil {
				t.Fatal(err)
			}
		}
	}

	notesIdx, err := f.NewSheet("Notes")
	if err != nil {
		t.Fatal(err)
	}
	_ = notesIdx
	if err := f.SetCellValue("Notes", "A1", "Note"); err != nil {
		t.Fatal(err)
	}
	if err := f.SetCellValue("Notes", "A2", "hello"); err != nil {
		t.Fatal(err)
	}

	if err := f.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	return path
}
