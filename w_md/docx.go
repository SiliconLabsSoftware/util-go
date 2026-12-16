// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_md

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const wordMLNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

// DocxToMarkdown opens path and converts a Word .docx document to Markdown
// using DefaultOptions.
func DocxToMarkdown(path string) (string, error) {
	return DocxToMarkdownWithOptions(path, DefaultOptions())
}

// DocxToMarkdownWithOptions opens path and converts a Word .docx using opts.
// PageHeadings is ignored for DOCX.
func DocxToMarkdownWithOptions(path string, opts Options) (string, error) {
	_ = opts
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open docx %s: %w", path, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", fmt.Errorf("stat docx %s: %w", path, err)
	}
	return DocxReaderToMarkdown(f, info.Size())
}

// DocxReaderToMarkdown converts a .docx accessible via ReaderAt.
func DocxReaderToMarkdown(ra io.ReaderAt, size int64) (string, error) {
	zr, err := zip.NewReader(ra, size)
	if err != nil {
		return "", fmt.Errorf("open docx zip: %w", err)
	}
	return docxZipToMarkdown(zr)
}

// DocxFileToMarkdownFile converts src .docx to Markdown and writes dst.
func DocxFileToMarkdownFile(src, dst string) error {
	md, err := DocxToMarkdown(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, []byte(md), 0o644)
}

func zipContainsWordDocument(path string) (bool, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return false, fmt.Errorf("open zip %s: %w", path, err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			return true, nil
		}
	}
	return false, nil
}

func docxZipToMarkdown(zr *zip.Reader) (string, error) {
	var docFile *zip.File
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			docFile = f
			break
		}
	}
	if docFile == nil {
		return "", fmt.Errorf("docx missing word/document.xml")
	}
	rc, err := docFile.Open()
	if err != nil {
		return "", fmt.Errorf("open word/document.xml: %w", err)
	}
	defer rc.Close()

	md, err := documentXMLToMarkdown(rc)
	if err != nil {
		return "", err
	}
	md = strings.TrimSpace(md)
	if md == "" {
		return "", fmt.Errorf("docx produced no extractable text")
	}
	return md + "\n", nil
}

func documentXMLToMarkdown(r io.Reader) (string, error) {
	dec := xml.NewDecoder(r)
	var out strings.Builder
	wroteBlock := false

	writeBlock := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if wroteBlock {
			out.WriteString("\n\n")
		}
		out.WriteString(s)
		wroteBlock = true
	}

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("parse document.xml: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch {
		case isWordElem(se, "p"):
			block, err := readParagraph(dec, se)
			if err != nil {
				return "", err
			}
			writeBlock(block)
		case isWordElem(se, "tbl"):
			table, err := readTable(dec, se)
			if err != nil {
				return "", err
			}
			writeBlock(table)
		case isWordElem(se, "sectPr"):
			if err := skipElement(dec, se); err != nil {
				return "", err
			}
		}
	}
	return out.String(), nil
}

func isWordElem(se xml.StartElement, local string) bool {
	return se.Name.Local == local && (se.Name.Space == wordMLNS || se.Name.Space == "")
}

func readParagraph(dec *xml.Decoder, start xml.StartElement) (string, error) {
	level := 0
	listItem := false
	var text strings.Builder

	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch {
			case isWordElem(t, "pStyle"):
				if v := attrVal(t, "val"); v != "" {
					level = headingLevelFromStyle(v)
				}
			case isWordElem(t, "outlineLvl"):
				if v := attrVal(t, "val"); v != "" {
					if n, err := strconv.Atoi(v); err == nil {
						level = n + 1
						if level < 1 {
							level = 1
						}
						if level > 6 {
							level = 6
						}
					}
				}
			case isWordElem(t, "numPr"):
				listItem = true
			case isWordElem(t, "t"):
				s, err := readCharData(dec, t)
				if err != nil {
					return "", err
				}
				text.WriteString(s)
			case isWordElem(t, "tab"):
				text.WriteByte('\t')
			case isWordElem(t, "br"), isWordElem(t, "cr"):
				text.WriteByte('\n')
			}
		case xml.EndElement:
			if t.Name.Local == start.Name.Local && t.Name.Space == start.Name.Space {
				content := collapseInternalSpace(text.String())
				content = strings.TrimSpace(content)
				if content == "" {
					return "", nil
				}
				if level > 0 {
					return strings.Repeat("#", level) + " " + content, nil
				}
				if listItem {
					return "- " + content, nil
				}
				return content, nil
			}
		}
	}
}

func readTable(dec *xml.Decoder, start xml.StartElement) (string, error) {
	var rows [][]string
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if isWordElem(t, "tr") {
				row, err := readTableRow(dec, t)
				if err != nil {
					return "", err
				}
				if len(row) > 0 {
					rows = append(rows, row)
				}
			}
		case xml.EndElement:
			if t.Name.Local == start.Name.Local && t.Name.Space == start.Name.Space {
				return tableToMarkdown(rows), nil
			}
		}
	}
}

func readTableRow(dec *xml.Decoder, start xml.StartElement) ([]string, error) {
	var cells []string
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if isWordElem(t, "tc") {
				cell, err := readTableCell(dec, t)
				if err != nil {
					return nil, err
				}
				cells = append(cells, cell)
			}
		case xml.EndElement:
			if t.Name.Local == start.Name.Local && t.Name.Space == start.Name.Space {
				return cells, nil
			}
		}
	}
}

func readTableCell(dec *xml.Decoder, start xml.StartElement) (string, error) {
	var parts []string
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if isWordElem(t, "p") {
				p, err := readParagraph(dec, t)
				if err != nil {
					return "", err
				}
				p = strings.TrimSpace(p)
				// Strip heading/list markers inside table cells for cleaner tables.
				if strings.HasPrefix(p, "#") {
					if i := strings.IndexByte(p, ' '); i >= 0 {
						p = strings.TrimSpace(p[i+1:])
					}
				}
				p = strings.TrimPrefix(p, "- ")
				if p != "" {
					parts = append(parts, p)
				}
			}
		case xml.EndElement:
			if t.Name.Local == start.Name.Local && t.Name.Space == start.Name.Space {
				return strings.Join(parts, " "), nil
			}
		}
	}
}

func tableToMarkdown(rows [][]string) string {
	if len(rows) == 0 {
		return ""
	}
	cols := 0
	for _, r := range rows {
		if len(r) > cols {
			cols = len(r)
		}
	}
	if cols == 0 {
		return ""
	}
	normalize := func(r []string) []string {
		out := make([]string, cols)
		for i := 0; i < cols; i++ {
			if i < len(r) {
				out[i] = escapeTableCell(r[i])
			}
		}
		return out
	}
	var b strings.Builder
	header := normalize(rows[0])
	b.WriteString("| ")
	b.WriteString(strings.Join(header, " | "))
	b.WriteString(" |")
	b.WriteString("\n| ")
	seps := make([]string, cols)
	for i := range seps {
		seps[i] = "---"
	}
	b.WriteString(strings.Join(seps, " | "))
	b.WriteString(" |")
	for _, row := range rows[1:] {
		b.WriteString("\n| ")
		b.WriteString(strings.Join(normalize(row), " | "))
		b.WriteString(" |")
	}
	return b.String()
}

func escapeTableCell(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", "\\|")
	return strings.TrimSpace(s)
}

func readCharData(dec *xml.Decoder, start xml.StartElement) (string, error) {
	var b strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.EndElement:
			if t.Name.Local == start.Name.Local && t.Name.Space == start.Name.Space {
				return string(b.String()), nil
			}
		}
	}
}

func skipElement(dec *xml.Decoder, start xml.StartElement) error {
	depth := 1
	for depth > 0 {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		switch tok.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		}
	}
	_ = start
	return nil
}

func attrVal(se xml.StartElement, local string) string {
	for _, a := range se.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func headingLevelFromStyle(style string) int {
	s := strings.ToLower(strings.TrimSpace(style))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, "_", "")
	switch s {
	case "title":
		return 1
	case "subtitle":
		return 2
	}
	for i := 1; i <= 6; i++ {
		if s == "heading"+strconv.Itoa(i) || s == "h"+strconv.Itoa(i) {
			return i
		}
	}
	return 0
}
