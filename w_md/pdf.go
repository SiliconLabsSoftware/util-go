// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_md

import (
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

// Options controls PDF → Markdown conversion.
type Options struct {
	// PageHeadings inserts a synthetic "## Page N" heading before each
	// non-empty page. Disabled by default; real chapter/section titles are
	// inferred from PDF text styles (and the document outline when present).
	PageHeadings bool
}

// DefaultOptions returns the default conversion options.
func DefaultOptions() Options {
	return Options{PageHeadings: false}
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
// Prefer [FileToMarkdownFile] when the input format may vary.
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

	outlineLevels := outlineTitleLevels(r.Outline())
	bodySize := estimateBodyFontSize(r)

	var out strings.Builder
	wrote := false
	for i := 1; i <= n; i++ {
		page := r.Page(i)
		text := pageToMarkdown(page, bodySize, outlineLevels)
		text = strings.TrimSpace(text)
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
		return "", fmt.Errorf("pdf produced no extractable text")
	}
	out.WriteByte('\n')
	return out.String(), nil
}

type textLine struct {
	text     string
	fontSize float64
	font     string
	y        float64
}

func pageToMarkdown(p pdf.Page, bodySize float64, outlineLevels map[string]int) string {
	lines := extractPageLines(p)
	if len(lines) == 0 {
		plain, err := p.GetPlainText(nil)
		if err != nil || strings.TrimSpace(plain) == "" {
			return ""
		}
		return normalizePageText(plain)
	}

	var out strings.Builder
	var body []string
	flushBody := func() {
		if len(body) == 0 {
			return
		}
		if out.Len() > 0 {
			out.WriteString("\n\n")
		}
		out.WriteString(strings.Join(body, " "))
		body = nil
	}

	for _, line := range lines {
		text := strings.TrimSpace(line.text)
		if text == "" {
			continue
		}
		if level := headingLevelForLine(line, bodySize, outlineLevels); level > 0 {
			flushBody()
			if out.Len() > 0 {
				out.WriteString("\n\n")
			}
			out.WriteString(strings.Repeat("#", level))
			out.WriteByte(' ')
			out.WriteString(text)
			continue
		}
		if isListItem(text) {
			flushBody()
			if out.Len() > 0 {
				out.WriteString("\n\n")
			}
			out.WriteString(text)
			continue
		}
		body = append(body, text)
	}
	flushBody()
	return out.String()
}

func extractPageLines(p pdf.Page) []textLine {
	if p.V.IsNull() {
		return nil
	}
	content := p.Content()
	if len(content.Text) == 0 {
		return nil
	}

	byY := map[int][]pdf.Text{}
	for _, t := range content.Text {
		y := int(math.Round(t.Y))
		byY[y] = append(byY[y], t)
	}
	ys := make([]int, 0, len(byY))
	for y := range byY {
		ys = append(ys, y)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ys)))

	lines := make([]textLine, 0, len(ys))
	for _, y := range ys {
		frags := byY[y]
		sort.Slice(frags, func(i, j int) bool { return frags[i].X < frags[j].X })
		var b strings.Builder
		maxSize := 0.0
		font := ""
		for _, t := range frags {
			b.WriteString(t.S)
			if t.FontSize > maxSize {
				maxSize = t.FontSize
				font = t.Font
			}
		}
		text := collapseInternalSpace(b.String())
		if strings.TrimSpace(text) == "" {
			continue
		}
		lines = append(lines, textLine{
			text:     text,
			fontSize: maxSize,
			font:     font,
			y:        float64(y),
		})
	}
	return lines
}

func estimateBodyFontSize(r *pdf.Reader) float64 {
	counts := map[int]int{}
	pages := r.NumPage()
	if pages > 8 {
		pages = 8
	}
	for i := 1; i <= pages; i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		for _, t := range p.Content().Text {
			if strings.TrimSpace(t.S) == "" {
				continue
			}
			size := int(math.Round(t.FontSize))
			if size > 0 {
				counts[size]++
			}
		}
	}
	bestSize, bestCount := 12, 0
	for size, n := range counts {
		if n > bestCount {
			bestSize, bestCount = size, n
		}
	}
	if bestCount == 0 {
		return 12
	}
	return float64(bestSize)
}

func headingLevelForLine(line textLine, bodySize float64, outlineLevels map[string]int) int {
	text := strings.TrimSpace(line.text)
	if text == "" || isListItem(text) {
		return 0
	}
	if level, ok := outlineLevels[normalizeHeadingKey(text)]; ok {
		return level
	}
	size := line.fontSize
	switch {
	case size >= bodySize+12:
		return 1
	case size >= bodySize+6:
		return 2
	case size >= bodySize+3:
		return 3
	default:
		return 0
	}
}

func outlineTitleLevels(root pdf.Outline) map[string]int {
	out := map[string]int{}
	var walk func(o pdf.Outline, depth int)
	walk = func(o pdf.Outline, depth int) {
		title := strings.TrimSpace(o.Title)
		childDepth := depth
		if title != "" {
			level := depth
			if level < 1 {
				level = 1
			}
			if level > 6 {
				level = 6
			}
			key := normalizeHeadingKey(title)
			if _, exists := out[key]; !exists {
				out[key] = level
			}
			childDepth = depth + 1
		}
		for _, c := range o.Child {
			walk(c, childDepth)
		}
	}
	walk(root, 1)
	return out
}

func normalizeHeadingKey(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Join(strings.Fields(s), " ")
	return strings.ToLower(s)
}

func isListItem(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	switch []rune(s)[0] {
	case '•', '●', '○', '■', '▪', '▫', '-', '*':
		return true
	}
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i > 0 && i < len(s) && (s[i] == '.' || s[i] == ')') {
		return true
	}
	return false
}

func collapseInternalSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// normalizePageText turns PDF plain-text extraction into readable paragraphs.
//
// Many PDFs emit each word (or a single space) as its own "line" because each
// glyph run is a separate text object. A single blank/whitespace line between
// content is treated as a word separator; two or more consecutive blank lines
// start a new paragraph.
func normalizePageText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	raw := strings.Split(s, "\n")

	var paragraphs []string
	var words []string
	emptyRun := 0

	flush := func() {
		if len(words) == 0 {
			return
		}
		paragraphs = append(paragraphs, strings.Join(words, " "))
		words = nil
	}

	for _, line := range raw {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			emptyRun++
			if emptyRun >= 2 {
				flush()
			}
			continue
		}
		emptyRun = 0
		words = append(words, trimmed)
	}
	flush()

	return strings.Join(paragraphs, "\n\n")
}
