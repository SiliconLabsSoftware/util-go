// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_md

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ExcelToMarkdown opens path and converts an Excel .xlsx workbook to Markdown
// using DefaultOptions.
func ExcelToMarkdown(path string) (string, error) {
	return ExcelToMarkdownWithOptions(path, DefaultOptions())
}

// ExcelToMarkdownWithOptions opens path and converts an Excel .xlsx using opts.
// PageHeadings is ignored for Excel; each non-empty sheet is emitted as a
// Markdown heading followed by a table.
func ExcelToMarkdownWithOptions(path string, opts Options) (string, error) {
	_ = opts
	f, err := excelize.OpenFile(path)
	if err != nil {
		return "", fmt.Errorf("open xlsx %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()
	return excelFileToMarkdown(f)
}

// ExcelReaderToMarkdown converts an .xlsx accessible via ReaderAt.
func ExcelReaderToMarkdown(ra io.ReaderAt, size int64) (string, error) {
	section := io.NewSectionReader(ra, 0, size)
	f, err := excelize.OpenReader(section)
	if err != nil {
		return "", fmt.Errorf("open xlsx reader: %w", err)
	}
	defer func() { _ = f.Close() }()
	return excelFileToMarkdown(f)
}

// ExcelFileToMarkdownFile converts src .xlsx to Markdown and writes dst.
func ExcelFileToMarkdownFile(src, dst string) error {
	md, err := ExcelToMarkdown(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, []byte(md), 0o644)
}

func zipContainsExcelWorkbook(path string) (bool, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return false, fmt.Errorf("open zip %s: %w", path, err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "xl/workbook.xml" {
			return true, nil
		}
	}
	return false, nil
}

func excelFileToMarkdown(f *excelize.File) (string, error) {
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return "", fmt.Errorf("xlsx has no sheets")
	}

	var out strings.Builder
	wrote := false
	for _, name := range sheets {
		rows, err := f.GetRows(name)
		if err != nil {
			return "", fmt.Errorf("read sheet %q: %w", name, err)
		}
		rows = trimTrailingEmptyRows(rows)
		if len(rows) == 0 {
			continue
		}
		table := tableToMarkdown(rows)
		if table == "" {
			continue
		}
		if wrote {
			out.WriteString("\n\n")
		}
		out.WriteString("## ")
		out.WriteString(escapeMarkdownHeading(name))
		out.WriteString("\n\n")
		out.WriteString(table)
		wrote = true
	}
	if !wrote {
		return "", fmt.Errorf("xlsx produced no extractable cells")
	}
	out.WriteByte('\n')
	return out.String(), nil
}

func trimTrailingEmptyRows(rows [][]string) [][]string {
	end := len(rows)
	for end > 0 {
		if rowHasContent(rows[end-1]) {
			break
		}
		end--
	}
	return rows[:end]
}

func rowHasContent(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return true
		}
	}
	return false
}

func escapeMarkdownHeading(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}
