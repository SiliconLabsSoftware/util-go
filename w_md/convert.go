// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package w_md

import (
	"fmt"
	"os"
)

// FileToMarkdown converts path to Markdown, detecting whether the input is a
// PDF, Word (.docx), or Excel (.xlsx) document.
func FileToMarkdown(path string) (string, error) {
	return FileToMarkdownWithOptions(path, DefaultOptions())
}

// FileToMarkdownWithOptions converts path to Markdown using opts.
// Format-specific options that do not apply are ignored.
func FileToMarkdownWithOptions(path string, opts Options) (string, error) {
	format, err := DetectFormat(path)
	if err != nil {
		return "", err
	}
	switch format {
	case FormatPDF:
		return PdfToMarkdownWithOptions(path, opts)
	case FormatDOCX:
		return DocxToMarkdownWithOptions(path, opts)
	case FormatXLSX:
		return ExcelToMarkdownWithOptions(path, opts)
	default:
		return "", fmt.Errorf("unsupported document format for %s", path)
	}
}

// FileToMarkdownFile converts src to Markdown and writes dst. The input format
// is detected automatically (PDF, Word .docx, or Excel .xlsx).
func FileToMarkdownFile(src, dst string) error {
	md, err := FileToMarkdown(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, []byte(md), 0o644)
}
