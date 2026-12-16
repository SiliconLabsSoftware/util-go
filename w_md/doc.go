// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

// Package w_md converts documents into Markdown for tooling that needs a
// text-friendly representation.
//
// Call [FileToMarkdown] (or [FileToMarkdownFile]) with an input path; the
// package detects PDF, Word (.docx), and Excel (.xlsx) automatically.
// Format-specific helpers such as [PdfToMarkdown], [DocxToMarkdown], and
// [ExcelToMarkdown] remain available.
//
// PDF chapter/section titles are inferred from the document outline and text
// font sizes. DOCX headings come from Word paragraph styles (Heading 1–6) and
// outline levels. Excel workbooks become per-sheet Markdown tables. Complex
// layout, legacy .doc/.xls, charts, and scanned/OCR PDFs are out of scope for
// this simple converter.
package w_md
