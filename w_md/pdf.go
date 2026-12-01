/*
Copyright © 2026 Silicon Labs
*/

package w_md

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ledongthuc/pdf"
)

// Options controls PDF → Markdown conversion.
type Options struct {
	// PageHeadings inserts a "## Page N" heading before each non-empty page.
	// When false, pages are separated by a blank line only.
	PageHeadings bool
}

// DefaultOptions returns the default conversion options (page headings on).
func DefaultOptions() Options {
	return Options{PageHeadings: true}
}

// PdfToMarkdown opens path and converts the PDF to a Markdown string using
// DefaultOptions.
func PdfToMarkdown(path string) (string, error) {
	return PdfToMarkdownWithOptions(path, DefaultOptions())
}

// PdfToMarkdownWithOptions opens path and converts the PDF using opts.
func PdfToMarkdownWithOptions(path string, opts Options) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", fmt.Errorf("open pdf %s: %w", path, err)
	}
	defer f.Close()
	return readerToMarkdown(r, opts)
}

// PdfReaderToMarkdown converts a PDF accessible via ReaderAt (for example a
// bytes.Reader over an in-memory PDF) using DefaultOptions.
func PdfReaderToMarkdown(ra io.ReaderAt, size int64) (string, error) {
	return PdfReaderToMarkdownWithOptions(ra, size, DefaultOptions())
}

// PdfReaderToMarkdownWithOptions converts a PDF accessible via ReaderAt using opts.
func PdfReaderToMarkdownWithOptions(ra io.ReaderAt, size int64, opts Options) (string, error) {
	r, err := pdf.NewReader(ra, size)
	if err != nil {
		return "", fmt.Errorf("read pdf: %w", err)
	}
	return readerToMarkdown(r, opts)
}

// PdfFileToMarkdownFile converts src PDF to Markdown and writes dst.
func PdfFileToMarkdownFile(src, dst string) error {
	md, err := PdfToMarkdown(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, []byte(md), 0o644)
}

func readerToMarkdown(r *pdf.Reader, opts Options) (string, error) {
	n := r.NumPage()
	if n <= 0 {
		return "", fmt.Errorf("pdf has no pages")
	}

	var out strings.Builder
	wrote := false
	for i := 1; i <= n; i++ {
		page := r.Page(i)
		text, err := page.GetPlainText(nil)
		if err != nil {
			return "", fmt.Errorf("page %d: %w", i, err)
		}
		text = normalizePageText(text)
		if text == "" {
			continue
		}
		if wrote {
			out.WriteString("\n\n")
		}
		if opts.PageHeadings {
			fmt.Fprintf(&out, "## Page %d\n\n", i)
		}
		out.WriteString(text)
		wrote = true
	}
	if !wrote {
		// Fall back to whole-document plain text when per-page extraction is empty.
		plain, err := r.GetPlainText()
		if err != nil {
			return "", err
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(plain); err != nil {
			return "", err
		}
		text := normalizePageText(buf.String())
		if text == "" {
			return "", fmt.Errorf("pdf produced no extractable text")
		}
		return text + "\n", nil
	}
	out.WriteByte('\n')
	return out.String(), nil
}

func normalizePageText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " \t")
	}
	s = strings.Join(lines, "\n")
	s = strings.TrimSpace(s)
	return s
}
