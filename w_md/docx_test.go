/*
Copyright © 2026 Silicon Labs
*/

package w_md

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	_, err = DetectFormat("notes.txt")
	if err == nil {
		t.Fatal("expected unsupported format error")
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
