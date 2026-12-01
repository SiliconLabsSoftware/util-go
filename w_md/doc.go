/*
Copyright © 2026 Silicon Labs
*/

// Package w_md converts documents into Markdown for tooling that needs a
// text-friendly representation.
//
// Call [FileToMarkdown] (or [FileToMarkdownFile]) with an input path; the
// package detects PDF vs Word (.docx) automatically. Format-specific helpers
// such as [PdfToMarkdown] and [DocxToMarkdown] remain available.
//
// PDF chapter/section titles are inferred from the document outline and text
// font sizes. DOCX headings come from Word paragraph styles (Heading 1–6) and
// outline levels. Complex layout, legacy .doc, and scanned/OCR PDFs are out of
// scope for this simple converter.
package w_md
